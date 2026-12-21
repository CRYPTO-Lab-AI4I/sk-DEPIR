package liftrs

// Explicit experiment harness for the shared streaming API. These entry points
// skip ordinary tests and never infer authorization from a field parameter.
// Storage is read-only bounded ReaderAt over HPC NFS;the sink is sequential NFS
// publication. Neither adapter adds protocol arithmetic or stages client inputs.
import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type fullStreamSpec struct {
	CodePath, CodeSHA, Common, Workspace, Output, Config, Revision, Backend string
}
type fullStreamInputs struct {
	Header        ScalingCodeHeader
	Code, Message StreamingRangeManifest
	CodeSize      int64
	CodeModTime   int64
}

func fullJSON(path string, value any) error {
	data, e := json.MarshalIndent(value, "", "  ")
	if e != nil {
		return e
	}
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	if _, e = f.Write(append(data, '\n')); e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e != nil {
		return e
	}
	return closeErr
}
func readFullJSON(path string, value any) error {
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	decoder := json.NewDecoder(io.LimitReader(f, 32<<20))
	decoder.DisallowUnknownFields()
	if e = decoder.Decode(value); e != nil {
		return e
	}
	var tail any
	if e = decoder.Decode(&tail); e != io.EOF {
		return fmt.Errorf("metadata trailing data:%v", e)
	}
	return nil
}
func fullNotice() func(string, uint64, uint64) {
	began, last := time.Now(), time.Time{}
	previous := ""
	return func(phase string, done, total uint64) {
		if phase != previous || done == 0 || done == total || time.Since(last) >= 30*time.Second {
			_ = json.NewEncoder(os.Stdout).Encode(map[string]any{"utc": time.Now().UTC().Format(time.RFC3339), "phase": phase, "completed": done, "total": total, "elapsed_seconds": time.Since(began).Seconds()})
			last, previous = time.Now(), phase
		}
	}
}
func fullSpec(t *testing.T) fullStreamSpec {
	t.Helper()
	path := os.Getenv("PIR_FULL_STREAM_SPEC")
	if path == "" {
		t.Skip("explicit admitted full streaming experiment")
	}
	var spec fullStreamSpec
	if e := readFullJSON(path, &spec); e != nil {
		t.Fatal(e)
	}
	return spec
}
func fullCodeShape(h ScalingCodeHeader) bool {
	return h.Spec == (Spec{18, 2, 5}) && h.K == 16300262095 && h.N == 1<<36 && h.Bytes == 614956862325
}

func TestStreamingFullPrepare(t *testing.T) {
	s := fullSpec(t)
	notice := fullNotice()
	code, e := os.Open(s.CodePath)
	if e != nil {
		t.Fatal(e)
	}
	defer code.Close()
	before, e := code.Stat()
	if e != nil {
		t.Fatal(e)
	}
	h, e := ReadScalingCodeHeader(code)
	if e != nil || !fullCodeShape(h) || before.Size() != int64(h.Bytes) {
		t.Fatal("s18 code shape", e)
	}
	if _, e = code.Seek(0, 0); e != nil {
		t.Fatal(e)
	}
	started := time.Now()
	manifest, e := BuildStreamingRangeManifest(code, "verified-s18-code-sha256:"+s.CodeSHA, h.Bytes, 4<<20, s.CodeSHA, 64<<20, func(d, n uint64) { notice("prepare-code-manifest", d, n) })
	if e != nil {
		t.Fatal(e)
	}
	after, e := code.Stat()
	if e != nil || after.Size() != before.Size() || after.ModTime() != before.ModTime() {
		t.Fatal("code mutated", e)
	}
	if e = fullJSON(filepath.Join(s.Common, "code-ranges.json"), manifest); e != nil {
		t.Fatal(e)
	}
	if e = fullJSON(filepath.Join(s.Output, "code-phase.json"), map[string]any{"seconds": time.Since(started).Seconds(), "sha256": manifest.SHA256}); e != nil {
		t.Fatal(e)
	}
	messagePath := filepath.Join(s.Common, "message-packed.bin")
	message, e := os.OpenFile(messagePath, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if e != nil {
		t.Fatal(e)
	}
	defer message.Close()
	started = time.Now()
	count, digest, e := writeSeededPackedFixture(message, 18, h.K, 71, func(d, n uint64) { notice("prepare-seed71-input", d, n) })
	if e != nil {
		t.Fatal(e)
	}
	if e = message.Sync(); e != nil {
		t.Fatal(e)
	}
	if _, e = message.Seek(0, 0); e != nil {
		t.Fatal(e)
	}
	packed, e := BuildStreamingRangeManifest(message, "synthetic-seed71-s18-k16300262095-sha256:"+digest, count, 4<<20, digest, 64<<20, func(d, n uint64) { notice("prepare-input-manifest", d, n) })
	if e != nil {
		t.Fatal(e)
	}
	if e = fullJSON(filepath.Join(s.Common, "message-ranges.json"), packed); e != nil {
		t.Fatal(e)
	}
	// This ready marker is written last. Dependents verify its shape and both full
	// digests;their readers recheck every fetched chunk before numerical use.
	inputs := fullStreamInputs{h, manifest, packed, before.Size(), before.ModTime().UnixNano()}
	if e = fullJSON(filepath.Join(s.Common, "ready.json"), inputs); e != nil {
		t.Fatal(e)
	}
	if e = fullJSON(filepath.Join(s.Output, "message-phase.json"), map[string]any{"seconds": time.Since(started).Seconds(), "bytes": count, "sha256": digest, "seed": 71}); e != nil {
		t.Fatal(e)
	}
}

// The benchmark sink retains output on shared storage outside the client's SSD.
// A durable commit marker is publication;an error after Commit starts is ambiguous.
// Abort retains failed provisional data for diagnosis and never creates that marker.
type fullStreamUpload struct {
	file            *os.File
	path            string
	digest          hash.Hash
	count, expected uint64
	committed       bool
}

func newFullStreamUpload(dir string, expected uint64) (*fullStreamUpload, error) {
	f, e := os.OpenFile(filepath.Join(dir, "provisional.bin"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return nil, e
	}
	return &fullStreamUpload{file: f, path: dir, digest: sha256.New(), expected: expected}, nil
}
func (u *fullStreamUpload) Write(data []byte) (int, error) {
	if u.file == nil || uint64(len(data)) > u.expected-u.count {
		return 0, fmt.Errorf("provisional upload state/extent")
	}
	n, e := u.file.Write(data)
	u.digest.Write(data[:n])
	u.count += uint64(n)
	return n, e
}
func (u *fullStreamUpload) Commit(c StreamingUploadCommit) error {
	if u.file == nil || u.count != u.expected || c.Bytes != u.count || c.OutputSHA256 != hex.EncodeToString(u.digest.Sum(nil)) || c.ID == "" {
		return fmt.Errorf("commit extent/digest/binding")
	}
	if e := u.file.Sync(); e != nil {
		return e
	}
	if e := u.file.Close(); e != nil {
		return e
	}
	u.file = nil
	if e := os.Rename(filepath.Join(u.path, "provisional.bin"), filepath.Join(u.path, "packed.bin")); e != nil {
		return e
	}
	if e := fullJSON(filepath.Join(u.path, "commit.json"), c); e != nil {
		return e
	}
	dir, e := os.Open(u.path)
	if e != nil {
		return e
	}
	defer dir.Close()
	if e = dir.Sync(); e != nil {
		return e
	}
	u.committed = true
	return nil
}
func (u *fullStreamUpload) Abort() error {
	if u.file != nil {
		e := u.file.Close()
		u.file = nil
		return e
	}
	return nil
}

func TestStreamingFullRun(t *testing.T) {
	clientBegan := time.Now()
	s := fullSpec(t)
	notice := fullNotice()
	var inputs fullStreamInputs
	if e := readFullJSON(filepath.Join(s.Common, "ready.json"), &inputs); e != nil {
		t.Fatal(e)
	}
	if !fullCodeShape(inputs.Header) || inputs.Code.SHA256 != s.CodeSHA || inputs.Code.Bytes != inputs.Header.Bytes || inputs.Message.Bytes != (inputs.Header.K*18+7)/8 {
		t.Fatal("prepared source binding")
	}
	var codeManifest, messageManifest StreamingRangeManifest
	if e := readFullJSON(filepath.Join(s.Common, "code-ranges.json"), &codeManifest); e != nil {
		t.Fatal(e)
	}
	if e := readFullJSON(filepath.Join(s.Common, "message-ranges.json"), &messageManifest); e != nil {
		t.Fatal(e)
	}
	// The ready marker contains the same manifests,so caller mutation cannot change
	// chunk identities between production and dependent admission unnoticed.
	a, _ := json.Marshal(inputs.Code)
	b, _ := json.Marshal(codeManifest)
	if string(a) != string(b) {
		t.Fatal("code manifest binding")
	}
	a, _ = json.Marshal(inputs.Message)
	b, _ = json.Marshal(messageManifest)
	if string(a) != string(b) {
		t.Fatal("message manifest binding")
	}
	code, e := os.Open(s.CodePath)
	if e != nil {
		t.Fatal(e)
	}
	defer code.Close()
	info, e := code.Stat()
	if e != nil || info.Size() != inputs.CodeSize || info.ModTime().UnixNano() != inputs.CodeModTime {
		t.Fatal("code identity", e)
	}
	message, e := os.Open(filepath.Join(s.Common, "message-packed.bin"))
	if e != nil {
		t.Fatal(e)
	}
	defer message.Close()
	messageInfo, e := message.Stat()
	if e != nil || !messageInfo.Mode().IsRegular() || messageInfo.Size() != int64(messageManifest.Bytes) {
		t.Fatal("message source extent", e)
	}
	source, e := NewStreamingRangeReader(code, codeManifest, 64<<20)
	if e != nil {
		t.Fatal(e)
	}
	ranges, e := OpenStreamingCodeRanges(source, ScalingCodeLimits{inputs.Header.N, inputs.Header.Bytes})
	if e != nil || ranges.Header() != inputs.Header {
		t.Fatal("code range header", e)
	}
	plaintext, e := NewStreamingRangeReader(message, messageManifest, 64<<20)
	if e != nil {
		t.Fatal(e)
	}
	var config StreamingRangeClientConfig
	if e = readFullJSON(s.Config, &config); e != nil {
		t.Fatal(e)
	}
	if config.Revision != s.Revision {
		t.Fatal("config implementation revision")
	}
	workers := 16
	if s.Backend == "cuda" {
		workers = 4
	}
	for _, o := range config.Variants {
		if o.Backend != s.Backend || o.Workers != workers || o.ResidentScope != "" || o.HostBufferLimit > 2<<30 {
			t.Fatal("explicit backend/host/cache configuration")
		}
	}
	upload, e := newFullStreamUpload(s.Output, (inputs.Header.N*18+7)/8)
	if e != nil {
		t.Fatal(e)
	}
	defer upload.Abort()
	request := StreamingEncodingRequest{Code: ranges, Message: plaintext, Configurations: []StreamingRangeClientConfig{config}, Environment: config.Environment,
		Budget: config.Budget, Compute: StreamingComputeAvailability{MaxCPUWorkers: workers, CUDA: s.Backend == "cuda", CUDADeviceBytes: 512 << 20}, Directory: s.Workspace, Upload: upload, Notice: notice,
		OnSelected: func(choice StreamingEncodingSelection) error {
			return fullJSON(filepath.Join(s.Output, "selection.json"), choice)
		}}
	began := time.Now()
	result, e := RunStreamingEncoding(request)
	report := map[string]any{"result": result, "error": fmt.Sprint(e), "seconds": time.Since(began).Seconds(), "client_total_seconds": time.Since(clientBegan).Seconds(), "source_admission_seconds": began.Sub(clientBegan).Seconds(), "source": "NFS verified range input;no full client input copy", "sink": "NFS streamed provisional output;outside SSD workspace", "resume": "unfinished transforms cannot resume"}
	if saveErr := fullJSON(filepath.Join(s.Output, "encoding.json"), report); saveErr != nil {
		t.Fatal(saveErr)
	}
	if e != nil || !result.Encoding.Result.Committed || !upload.committed {
		t.Fatal("encoding/publication", e)
	}
	// Independent complete readback is a separate validation clock;it does not
	// inflate the measured encoder/commit latency. CPU/GPU agreement is checked
	// once both registered jobs complete;shared algorithm independence is limited.
	began = time.Now()
	packed, e := os.Open(filepath.Join(s.Output, "packed.bin"))
	if e != nil {
		t.Fatal(e)
	}
	defer packed.Close()
	hash := sha256.New()
	buffer := make([]byte, 4<<20)
	var done uint64
	notice("output-independent-readback", 0, upload.expected)
	for {
		n, readErr := packed.Read(buffer)
		if n > 0 {
			hash.Write(buffer[:n])
			done += uint64(n)
			notice("output-independent-readback", done, upload.expected)
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			t.Fatal(readErr)
		}
	}
	digest := hex.EncodeToString(hash.Sum(nil))
	if done != upload.expected || digest != result.Encoding.Result.Commit.OutputSHA256 {
		t.Fatal("published readback mismatch")
	}
	if e = fullJSON(filepath.Join(s.Output, "readback.json"), map[string]any{"bytes": done, "sha256": digest, "seconds": time.Since(began).Seconds()}); e != nil {
		t.Fatal(e)
	}
}

func TestStreamingFullUpload(t *testing.T) {
	// Exercise the new storage adapter without numerical work or external inputs.
	dir := t.TempDir()
	u, e := newFullStreamUpload(dir, 3)
	if e != nil {
		t.Fatal(e)
	}
	defer u.Abort()
	if _, e = u.Write([]byte("abc")); e != nil {
		t.Fatal(e)
	}
	bad := StreamingUploadCommit{ID: "test", Bytes: 3, OutputSHA256: "wrong"}
	if e = u.Commit(bad); e == nil {
		t.Fatal("bad digest published")
	}
	if _, e = os.Stat(filepath.Join(dir, "commit.json")); !os.IsNotExist(e) {
		t.Fatal("premature publication")
	}
	sum := sha256.Sum256([]byte("abc"))
	bad.OutputSHA256 = hex.EncodeToString(sum[:])
	if e = u.Commit(bad); e != nil {
		t.Fatal(e)
	}
	data, e := os.ReadFile(filepath.Join(dir, "packed.bin"))
	if e != nil || string(data) != "abc" || !u.committed {
		t.Fatal("published bytes", e)
	}
}

func TestStreamingFullConfiguration(t *testing.T) {
	path := os.Getenv("PIR_FULL_STREAM_CONFIG")
	if path == "" {
		t.Skip("explicit full-run metadata configuration")
	}
	var config StreamingRangeClientConfig
	if e := readFullJSON(path, &config); e != nil {
		t.Fatal(e)
	}
	if len(config.Model.Cases) == 0 || !fullCodeShape(config.Model.Cases[0].Header) {
		t.Fatal("full header missing")
	}
	code, message := completeForecastReaders(t, config.Model.Cases[0].Header)
	backend := config.Variants[0].Backend
	workers := 16
	if backend == "cuda" {
		workers = 4
	}
	result, e := RunStreamingEncoding(StreamingEncodingRequest{Code: code, Message: message, Configurations: []StreamingRangeClientConfig{config},
		Budget: config.Budget, Environment: config.Environment, Preview: true,
		Compute: StreamingComputeAvailability{MaxCPUWorkers: workers, CUDA: backend == "cuda", CUDADeviceBytes: 512 << 20}})
	if e != nil || !result.Selected {
		t.Fatal("full metadata admission", e)
	}
	plan := result.Selection.Choice.Plan
	if plan.HostBytes > 2<<30 || plan.LocalFileBytes != 384<<30 || plan.Numerical.Options.Backend != backend || plan.Numerical.Options.Workers != workers {
		t.Fatal("selected full limits", plan)
	}
	if output := os.Getenv("PIR_FULL_STREAM_PREVIEW"); output != "" {
		if e = fullJSON(output, result); e != nil {
			t.Fatal(e)
		}
	}
}
