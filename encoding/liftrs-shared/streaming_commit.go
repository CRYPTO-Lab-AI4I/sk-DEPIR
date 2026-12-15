package liftrs

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"time"
)

// Internal v1 output recovery format. This binds completed encoded bytes, NOT
// unfinished numerical work or authenticity against malicious metadata rewriting.
type clientSourceBinding struct {
	Version                             int
	Revision, CodeSHA256, MessageSHA256 string
	Plan                                fileClientPlan
}
type clientOutputCommit struct {
	Version                    int
	SourceSHA256, OutputSHA256 string
	Bytes                      uint64
	Stats                      fileClientStats
}

const managedClientHostReserve uint64 = 1 << 20
const managedClientMetadataBytes uint64 = 6 * 65536

type managedClientResult struct {
	HostReserveBytes, MetadataDiskBytes                               uint64
	Path                                                              string
	Recovered                                                         bool
	Stats                                                             fileClientStats
	BindingSeconds, RecoverySeconds, PublicationSeconds, TotalSeconds float64
	RepairedCommitMetadata                                            bool
}

// Hash only the admitted extent, with bounded progress. Identity checks assume
// caller-owned immutable regular files, as do the existing source adapters.
func hashClientFile(file *os.File, identity os.FileInfo, size uint64, phase string, notice func(string, uint64, uint64)) (string, error) {
	before, err := file.Stat()
	if err != nil {
		return "", err
	}
	if !before.Mode().IsRegular() || before.Size() != int64(size) || !sameCodeFile(identity, before) {
		return "", fmt.Errorf("client checksum source changed/extent")
	}
	h := sha256.New()
	buffer := make([]byte, 65536)
	reader := io.NewSectionReader(file, 0, int64(size))
	done := uint64(0)
	last := time.Now()
	if notice != nil {
		notice(phase, 0, size)
	}
	for done < size {
		count := min(uint64(len(buffer)), size-done)
		n, e := io.ReadFull(reader, buffer[:count])
		if e != nil {
			return "", e
		}
		h.Write(buffer[:n])
		done += uint64(n)
		if notice != nil && (done == size || time.Since(last) >= 30*time.Second) {
			notice(phase, done, size)
			last = time.Now()
		}
	}
	after, err := file.Stat()
	if err != nil {
		return "", err
	}
	if !sameCodeFile(identity, after) {
		return "", fmt.Errorf("client checksum source changed during read")
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func readClientRecord[T any](directory, name string) (out T, err error) {
	path := filepath.Join(directory, name)
	info, err := os.Lstat(path)
	if err != nil {
		return out, err
	}
	if !info.Mode().IsRegular() {
		return out, fmt.Errorf("client metadata must be regular")
	}
	raw, err := readBoundedPilotFile(path, 65536)
	if err != nil {
		return out, err
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&out); err != nil {
		return out, err
	}
	var extra any
	if err = decoder.Decode(&extra); err != io.EOF {
		return out, fmt.Errorf("client metadata trailing bytes")
	}
	return out, nil
}
func writeClientRecord(directory, name string, record any) error {
	raw, err := json.Marshal(record)
	if err != nil {
		return err
	}
	return writeWorkflowMetadata(directory, name, raw)
}
func clientPathAbsent(directory, name string) bool {
	_, err := os.Lstat(filepath.Join(directory, name))
	return os.IsNotExist(err)
}

func checkClientCode(code *streamingCodeFile) error {
	code.mu.Lock()
	defer code.mu.Unlock()
	if code.file == nil {
		return fmt.Errorf("managed client code closed")
	}
	info, err := code.file.Stat()
	if err != nil {
		return err
	}
	if !sameCodeFile(code.identity, info) {
		return fmt.Errorf("managed client code changed")
	}
	return nil
}

// manageClientOutput publishes only after durable output-ready metadata and
// commits metadata last. Recovery trusts neither uncommitted payload names nor
// stored hashes alone: it rehashes the complete file before reuse. No recovery
// from an interrupted encoder is attempted. Keep old partials for inspection;
// a fresh admitted namespace is required if no output-ready record exists.
// The encode callback must run the checked shared client with these exact sources
// and options. Workfile ownership stays with that caller. No callback is invoked
// on recovery, so backend creation can be deferred by a future public runner.
func manageClientOutput(p fileClientPlan, code *streamingCodeFile, message *packedMessageReader, directory, revision string, resume bool, encode func(*os.File) (fileClientStats, error), notice func(string, uint64, uint64)) (result managedClientResult, err error) {
	began := time.Now()
	defer func() { result.TotalSeconds = time.Since(began).Seconds() }()
	checked, e := newFileClientPlan(p.Header, p.Options)
	if e != nil || checked != p || code == nil || message == nil || message.file == nil || code.header != p.Header || message.elements != p.Header.K || message.bits != p.Header.Spec.FieldDegree {
		return result, fmt.Errorf("managed client plan/sources")
	}
	if managedClientHostReserve > p.Options.HostLimit-p.HostPayloadBytes {
		return result, fmt.Errorf("managed checksum/metadata host headroom")
	}
	result.HostReserveBytes, result.MetadataDiskBytes = managedClientHostReserve, managedClientMetadataBytes
	if _, err = expectedDigest(code.digest); err != nil {
		return result, err
	}
	if err = checkClientCode(code); err != nil {
		return result, err
	}
	if decoded, e := hex.DecodeString(revision); e != nil || (len(decoded) != 20 && len(decoded) != 32) {
		return result, fmt.Errorf("managed implementation revision required")
	}
	if !resume {
		if encode == nil {
			return result, fmt.Errorf("managed encoder callback required")
		}
		if err = os.Mkdir(directory, 0700); err != nil {
			return result, err
		}
		if err = syncWorkflowDirectory(filepath.Dir(directory)); err != nil {
			return result, err
		}
	}
	dir, e := os.Lstat(directory)
	if e != nil {
		return result, e
	}
	if !dir.IsDir() || dir.Mode()&os.ModeSymlink != 0 || dir.Mode().Perm()&0077 != 0 {
		return result, fmt.Errorf("managed client private directory required")
	}
	unlock, e := lockClientDirectory(directory)
	if e != nil {
		return result, e
	}
	defer unlock()
	var saved clientSourceBinding
	if resume {
		saved, e = readClientRecord[clientSourceBinding](directory, "source.json")
		if e != nil {
			return result, e
		}
		if saved.Version != 1 || saved.Revision != revision || saved.CodeSHA256 != code.digest || saved.Plan != p {
			return result, fmt.Errorf("managed source/options binding mismatch")
		}
	}
	bindingStart := time.Now()
	message.mu.Lock()
	messageDigest, e := hashClientFile(message.file, message.identity, message.packedBytes, "client-bind-input", notice)
	message.mu.Unlock()
	if e != nil {
		return result, e
	}
	binding := clientSourceBinding{Version: 1, Revision: revision, CodeSHA256: code.digest, MessageSHA256: messageDigest, Plan: p}
	raw, e := json.Marshal(binding)
	if e != nil {
		return result, e
	}
	bindingSHA := fmt.Sprintf("%x", sha256.Sum256(raw))
	result.BindingSeconds = time.Since(bindingStart).Seconds()
	var record clientOutputCommit
	readyPartial := false
	if resume {
		recovery := time.Now()
		if saved != binding {
			return result, fmt.Errorf("managed source/options binding mismatch")
		}
		record, e = readClientRecord[clientOutputCommit](directory, "output-ready.json")
		if os.IsNotExist(e) {
			record, e = readClientRecord[clientOutputCommit](directory, "output-ready.json.partial")
			readyPartial = e == nil
		}
		if e != nil {
			return result, fmt.Errorf("no complete output checkpoint; unfinished numerical work cannot resume: %w", e)
		}
		if record.Version != 1 || record.SourceSHA256 != bindingSHA || record.Bytes != p.PackedOutputBytes || record.OutputSHA256 != record.Stats.SHA256 || record.Stats.Output.SHA256 != record.OutputSHA256 || record.Stats.Output.PackedBytes != record.Bytes {
			return result, fmt.Errorf("managed output checkpoint binding")
		}
		if _, e = expectedDigest(record.OutputSHA256); e != nil {
			return result, e
		}
		committed := !clientPathAbsent(directory, "commit.json")
		if committed {
			final, e := readClientRecord[clientOutputCommit](directory, "commit.json")
			if e != nil || !reflect.DeepEqual(final, record) {
				return result, fmt.Errorf("managed commit differs from output checkpoint")
			}
		}
		name := "encoded.partial"
		if !clientPathAbsent(directory, "encoded.bin") {
			name = "encoded.bin"
		}
		if committed && name != "encoded.bin" {
			return result, fmt.Errorf("committed output missing")
		}
		path := filepath.Join(directory, name)
		info, e := os.Lstat(path)
		if e != nil || !info.Mode().IsRegular() {
			return result, fmt.Errorf("managed output missing/not regular")
		}
		file, e := os.Open(path)
		if e != nil {
			return result, e
		}
		digest, e := hashClientFile(file, info, record.Bytes, "client-recover-output", notice)
		ce := file.Close()
		if e != nil {
			return result, e
		}
		if ce != nil {
			return result, ce
		}
		if digest != record.OutputSHA256 {
			return result, fmt.Errorf("managed output checksum mismatch")
		}
		result.RecoverySeconds = time.Since(recovery).Seconds()
		result.Recovered = true
	} else {
		if err = writeClientRecord(directory, "source.json", binding); err != nil {
			return result, err
		}
		sink, e := os.OpenFile(filepath.Join(directory, "encoded.partial"), os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
		if e != nil {
			return result, e
		}
		stats, e := encode(sink)
		if e == nil {
			e = sink.Sync()
		}
		extent, se := sink.Stat()
		ce := sink.Close()
		if e != nil {
			return result, e
		}
		if se != nil {
			return result, se
		}
		if ce != nil {
			return result, ce
		}
		if extent.Size() != int64(p.PackedOutputBytes) || stats.Output.PackedBytes != p.PackedOutputBytes || stats.SHA256 != stats.Output.SHA256 {
			return result, fmt.Errorf("managed encoder output differs from plan")
		}
		if _, e = expectedDigest(stats.SHA256); e != nil {
			return result, e
		}
		if _, e = message.ReadAt(nil, 0); e != nil {
			return result, e
		}
		record = clientOutputCommit{1, bindingSHA, stats.SHA256, p.PackedOutputBytes, stats}
		if err = writeClientRecord(directory, "output-ready.json", record); err != nil {
			return result, err
		}
	}
	if _, err = message.ReadAt(nil, 0); err != nil {
		return result, err
	}
	if err = checkClientCode(code); err != nil {
		return result, err
	}
	if !resume && (!clientPathAbsent(directory, "encoded.bin") || !clientPathAbsent(directory, "commit.json")) {
		return result, fmt.Errorf("managed namespace changed during encoding")
	}
	publication := time.Now()
	defer func() { result.PublicationSeconds = time.Since(publication).Seconds() }()
	if readyPartial {
		// Rehash succeeded above; make a fully written ready record durable before
		// promoting it. Truncated/invalid records never reach this point.
		file, e := os.OpenFile(filepath.Join(directory, "output-ready.json.partial"), os.O_RDWR, 0)
		if e != nil {
			return result, e
		}
		e = file.Sync()
		ce := file.Close()
		if e != nil {
			return result, e
		}
		if ce != nil {
			return result, ce
		}
		if err = os.Rename(filepath.Join(directory, "output-ready.json.partial"), filepath.Join(directory, "output-ready.json")); err != nil {
			return result, err
		}
		if err = syncWorkflowDirectory(directory); err != nil {
			return result, err
		}
	}
	// No overwrite: the namespace lock protects this check/rename sequence.
	if clientPathAbsent(directory, "encoded.bin") {
		if err = os.Rename(filepath.Join(directory, "encoded.partial"), filepath.Join(directory, "encoded.bin")); err != nil {
			return result, err
		}
		if err = syncWorkflowDirectory(directory); err != nil {
			return result, err
		}
	}
	if clientPathAbsent(directory, "commit.json") {
		partial := filepath.Join(directory, "commit.json.partial")
		if info, e := os.Lstat(partial); e == nil {
			if !resume || !info.Mode().IsRegular() || info.Size() > 65536 {
				return result, fmt.Errorf("unexpected commit temporary file")
			}
			// Only incomplete final metadata is discarded. Its exact contents
			// are regenerated from the verified ready record and full payload.
			if err = os.Remove(partial); err != nil {
				return result, err
			}
			result.RepairedCommitMetadata = true
			if notice != nil {
				notice("client-repair-commit-metadata", 1, 1)
			}
		} else if !os.IsNotExist(e) {
			return result, e
		}
		if err = writeClientRecord(directory, "commit.json", record); err != nil {
			return result, err
		}
	}
	result.Path = filepath.Join(directory, "encoded.bin")
	result.Stats = record.Stats
	return result, nil
}
