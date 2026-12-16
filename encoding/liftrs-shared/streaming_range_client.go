package liftrs

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

// StreamingUpload receives provisional canonical packed output synchronously.
// Commit must durably publish only the exact byte count/digest and binding below.
// On Commit error, publication can be ambiguous: caller must reconcile/retry by
// commit identity; the client deliberately does not Abort after attempting Commit.
// Abort discards an unpublished attempt and must never publish. Methods must not
// mutate sources/work, retain borrowed Write slices, or alias local workfiles.
type StreamingUpload interface {
	io.Writer
	Commit(StreamingUploadCommit) error
	Abort() error
}

// StreamingUploadCommit binds canonical bytes to trusted input manifests, code
// parameters, options and implementation revision. It is not secret-key masking,
// an authenticity signature, or an unfinished-transform restart record.
type StreamingUploadCommit struct {
	ID                                                                string // SHA256 of this versioned record with ID empty, for idempotent reconciliation.
	Version                                                           int
	CodeManifestSHA256, MessageManifestSHA256, Revision, OutputSHA256 string
	Header                                                            ScalingCodeHeader
	Options                                                           StreamingClientOptions
	Bytes                                                             uint64
}

// StreamingRangePlan separates private local work from streamed inputs/output.
// Numerical retains the local API ledger for comparison; only LocalFileBytes
// below describes this path. HostBytes includes both range caches/digest metadata
// and the existing conservative managed reserve; transport/manifest memory and
// runtime/OS/GPU context overhead require caller headroom. It is not hard RSS.
type StreamingRangePlan struct {
	CodeChunkBytes, MessageChunkBytes                            uint64 // Verification chunk shapes bind transport predictions.
	Numerical                                                    StreamingClientPlan
	HostBytes, CodeRangeBytes, MessageRangeBytes, LocalFileBytes uint64
}

// PlanStreamingRangeClient admits already constructed verified range readers.
// Each reader has one chunk cache; caller-owned transport buffers are extra.
func PlanStreamingRangeClient(code *StreamingCodeRanges, message *StreamingRangeReader, options StreamingClientOptions) (StreamingRangePlan, error) {
	var out StreamingRangePlan
	if code == nil || code.source == nil || message == nil {
		return out, fmt.Errorf("range client sources")
	}
	p, err := PlanStreamingClient(code.header, options)
	if err != nil {
		return out, err
	}
	if message.size != p.PackedInputBytes {
		return out, fmt.Errorf("packed range message extent")
	}
	host := p.EncodingHostBytes + p.ManagedHostReserveBytes
	for _, extra := range []uint64{code.source.ResourceBytes(), message.ResourceBytes()} {
		if host > options.HostBufferLimit || extra > options.HostBufferLimit-host {
			return out, fmt.Errorf("range caches exceed client host cap")
		}
		host += extra
	}
	return StreamingRangePlan{CodeChunkBytes: code.source.chunkBytes, MessageChunkBytes: message.chunkBytes, Numerical: p, HostBytes: host, CodeRangeBytes: code.source.ResourceBytes(), MessageRangeBytes: message.ResourceBytes(), LocalFileBytes: p.WorkspaceBytes}, nil
}

// StreamingRangeResult contains successful numerical/upload measurements. A
// returned error never authorizes publication; Committed is set only after Commit
// succeeds. Reader transport/verification time is included in encoding stages.
type StreamingRangeResult struct {
	InputFetchSeconds, ProvisionalWriteSeconds       float64             // Per-call fetch+chunk-hash and synchronous upload Write time; overlap is not introduced.
	CodeSourceStats, MessageSourceStats              StreamingRangeStats // Cumulative source-reader counters at return, including construction.
	Plan                                             StreamingRangePlan
	Encoding                                         StreamingClientStats
	Commit                                           StreamingUploadCommit
	Committed                                        bool
	BackendSetupSeconds, CommitSeconds, TotalSeconds float64
	BackendOwnedHostBytes, BackendOwnedDeviceBytes   uint64
}

// EncodeStreamingRanges runs the same CPU/optional-GPU client schedule with
// verified range inputs and provisional streamed output. work must be two distinct
// empty regular caller-owned files, disjoint from all sources/transport/sink.
// No full local code/input/output copy is retained; work still needs random access.
// No unfinished-work resume, storage-specific upload, automatic retry or masking is added.
// Source construction/manifest generation are separate and must be budgeted.
func EncodeStreamingRanges(code *StreamingCodeRanges, message *StreamingRangeReader, work [2]*os.File, upload StreamingUpload, revision string, options StreamingClientOptions, notice func(string, uint64, uint64)) (result StreamingRangeResult, err error) {
	began := time.Now()
	var codeBefore, inputBefore time.Duration
	if code != nil && code.source != nil {
		codeBefore = code.source.Stats().FetchTime
	}
	if message != nil {
		inputBefore = message.Stats().FetchTime
	}
	defer func() {
		result.TotalSeconds = time.Since(began).Seconds()
		if code != nil && code.source != nil {
			result.CodeSourceStats = code.source.Stats()
			result.InputFetchSeconds += (result.CodeSourceStats.FetchTime - codeBefore).Seconds()
		}
		if message != nil {
			result.MessageSourceStats = message.Stats()
			result.InputFetchSeconds += (result.MessageSourceStats.FetchTime - inputBefore).Seconds()
		}
	}()
	if upload == nil {
		return result, fmt.Errorf("provisional upload required")
	}
	attempted := false
	defer func() {
		if err != nil && !attempted {
			err = errors.Join(err, upload.Abort())
		}
	}()
	rev, e := hex.DecodeString(revision)
	if e != nil || (len(rev) != 20 && len(rev) != 32) {
		return result, fmt.Errorf("implementation revision required")
	}
	result.Plan, err = PlanStreamingRangeClient(code, message, options)
	if err != nil {
		return result, err
	}
	for _, file := range work {
		if file == nil {
			return result, fmt.Errorf("private range-client files required")
		}
		info, e := file.Stat()
		if e != nil {
			return result, e
		}
		if !info.Mode().IsRegular() || info.Size() != 0 {
			return result, fmt.Errorf("private files must be empty regular files")
		}
	}
	a, e := work[0].Stat()
	if e != nil {
		return result, e
	}
	b, e := work[1].Stat()
	if e != nil {
		return result, e
	}
	if os.SameFile(a, b) {
		return result, fmt.Errorf("private files alias")
	}
	if err = streamingBackendAdmission(options.Backend); err != nil {
		return result, err
	}
	if code.header.ExtensionBytes == 4 {
		err = encodeStreamingRangesTyped[uint32](code, message, work, upload, &result, notice)
	} else {
		err = encodeStreamingRangesTyped[uint64](code, message, work, upload, &result, notice)
	}
	if err != nil {
		return result, err
	}
	result.Commit = StreamingUploadCommit{Version: 1, CodeManifestSHA256: code.source.manifestID, MessageManifestSHA256: message.manifestID, Revision: revision, OutputSHA256: result.Encoding.SHA256, Header: code.header, Options: result.Plan.Numerical.Options, Bytes: result.Plan.Numerical.PackedOutputBytes}
	raw, e := json.Marshal(result.Commit)
	if e != nil {
		return result, e
	}
	result.Commit.ID = fmt.Sprintf("%x", sha256.Sum256(raw))
	attempted = true
	started := time.Now()
	err = upload.Commit(result.Commit)
	result.CommitSeconds = time.Since(started).Seconds()
	result.Committed = err == nil
	return result, err
}

func encodeStreamingRangesTyped[Word transposeWord](code *StreamingCodeRanges, source *StreamingRangeReader, work [2]*os.File, upload StreamingUpload, result *StreamingRangeResult, notice func(string, uint64, uint64)) error {
	p := result.Plan.Numerical.internal
	message, err := newPackedMessageSource(source, source.size, p.Header.K, p.Header.Spec.FieldDegree, p.Prefix.TileWords, p.InputStagingBytes)
	if err != nil {
		return err
	}
	setup := time.Now()
	owner, err := makeStreamingBackend[Word](p)
	result.BackendSetupSeconds = time.Since(setup).Seconds()
	if err != nil {
		return err
	}
	defer owner.close()
	result.BackendOwnedHostBytes = owner.hostBytes
	if owner.hostBytes > p.Options.BackendHostReserve {
		return fmt.Errorf("backend metadata exceeds admitted reserve")
	}
	if owned := owner.backend.OwnedDeviceBytes(); owned > p.DevicePayloadBytes || (p.Options.Backend == "cpu" && owned != 0) {
		return fmt.Errorf("range backend initial device cap")
	}
	bounded := &rangeUploadWriter{target: upload, limit: p.PackedOutputBytes}
	result.Encoding, err = runClientStages(p, code, message, work[0], work[1], bounded, owner.backend, notice)
	result.BackendOwnedDeviceBytes = owner.backend.OwnedDeviceBytes()
	result.ProvisionalWriteSeconds = bounded.elapsed.Seconds()
	if err != nil {
		return err
	}
	if bounded.written != p.PackedOutputBytes || result.Encoding.Output.PackedBytes != p.PackedOutputBytes {
		return fmt.Errorf("range upload packed extent")
	}
	if result.BackendOwnedDeviceBytes > p.DevicePayloadBytes {
		return fmt.Errorf("range backend device cap")
	}
	return nil
}

type rangeUploadWriter struct {
	elapsed        time.Duration
	target         io.Writer
	limit, written uint64
}

func (w *rangeUploadWriter) Write(data []byte) (int, error) {
	if uint64(len(data)) > w.limit-w.written {
		return 0, fmt.Errorf("upload exceeds packed extent")
	}
	started := time.Now()
	n, err := w.target.Write(data)
	w.elapsed += time.Since(started)
	if n < 0 || n > len(data) {
		return 0, fmt.Errorf("invalid upload count")
	}
	w.written += uint64(n)
	if n != len(data) && err == nil {
		err = io.ErrShortWrite
	}
	return n, err
}
