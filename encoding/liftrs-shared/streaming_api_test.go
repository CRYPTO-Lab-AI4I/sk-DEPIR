package liftrs

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func smallPublicClientOptions(backend, plugin string) StreamingClientOptions {
	o := StreamingClientOptions{Backend: backend, Workers: 4, Prefix: StreamingTileOptions{TileBytes: 1024, TransposeEdge: 16, FuseLevels: 1, TaylorReads: "packed"}, Full: StreamingTileOptions{TileBytes: 2048, TransposeEdge: 16, FuseLevels: 1, TaylorReads: "packed"}, Output: StreamingOutputOptions{Mode: "bucket", BucketBits: 4, TagBytes: 4096, BucketBytes: 256, ChunkBytes: 257}, HostBufferLimit: 32 << 20, BackendHostReserve: 8 << 20}
	if backend == "cuda" {
		o.CUDAPath = plugin
		o.DeviceMemoryLimit = 512 << 20
		o.DeviceReserve = 64 << 20
	}
	return o
}
func TestStreamingPublicPlan(t *testing.T) {
	for _, s := range []int{16, 17, 18} {
		h := streamingFixture(s)
		h.Version = 2
		if s > 16 {
			h.Version = 3
		}
		scalingCodeLayout(&h)
		for _, backend := range []string{"cpu", "cuda"} {
			o := smallPublicClientOptions(backend, "/trusted/plugin.so")
			o.Prefix.TileBytes = 64 << 20
			o.Full.TileBytes = 64 << 20
			o.HostBufferLimit = 4 << 30
			o.BackendHostReserve = 128 << 20
			o.Output = StreamingOutputOptions{Mode: "bucket", BucketBits: 8, TagBytes: 64 << 20, BucketBytes: 64 << 10, ChunkBytes: 64 << 10}
			p, err := PlanStreamingClient(h, o)
			if err != nil {
				t.Fatal(s, backend, err)
			}
			if p.EncodingHostBytes+p.ManagedHostReserveBytes > o.HostBufferLimit || p.LocalFileBytes != p.internal.LocalFileBytes+managedClientMetadataBytes {
				t.Fatal(p)
			}
			o.Full.TaylorReads = ""
			if _, err = PlanStreamingClient(h, o); err == nil {
				t.Fatal("implicit read mode")
			}
		}
	}
}

// A pure-Go oracle creates committed fixture output; public recovery must not
// need native/CUDA code even in CGO_ENABLED=0 builds. This is not a native timing.
func checkStreamingPublicRecovery(t *testing.T, vectorWords, residentBytes uint64, scope, format string, codecs ...string) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("managed locking platforms")
	}
	_, raw, message, want := coefficientFileFixture(t, 4)
	root := t.TempDir()
	codePath, inputPath := filepath.Join(root, "code"), filepath.Join(root, "input")
	if err := os.WriteFile(codePath, raw, 0600); err != nil {
		t.Fatal(err)
	}
	writePackedMessageFixture(t, inputPath, message, 4)
	h, err := ReadScalingCodeHeader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	options := smallPublicClientOptions("cpu", "")
	if len(codecs) > 0 {
		options.FieldCodec = codecs[0]
		options.FieldPacking = "byte"
		options.DiskMode = "reuse"
		options.Output.RecordPacking = "byte"
	}
	options.ResidentScope = scope
	options.ResidentFormat = format
	options.ResidentBorrow = format == "native"
	options.Prefix.VectorWords, options.Full.VectorWords = vectorWords, vectorWords
	if residentBytes != 0 {
		options.DiskMode = "reuse"
		options.Prefix.ResidentBytes, options.Full.ResidentBytes = residentBytes, residentBytes
	}
	plan, err := PlanStreamingClient(h, options)
	if err != nil {
		t.Fatal(err)
	}
	code, err := openStreamingCode(codePath, codeDigest(raw), ScalingCodeLimits{h.N, h.Bytes}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer code.Close()
	file, err := os.Open(inputPath)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, err := newPackedMessageReader(file, h.K, 4, plan.internal.Prefix.TileWords, plan.InputStagingBytes)
	if err != nil {
		t.Fatal(err)
	}
	expected := packedCoefficientOracle(t, h, want)
	digest := fmt.Sprintf("%x", sha256.Sum256(expected))
	directory := filepath.Join(root, "session")
	revision := "0000000000000000000000000000000000000000"
	_, err = manageClientOutput(plan.internal, code, reader, directory, revision, false, func(sink *os.File) (fileClientStats, error) {
		_, e := sink.Write(expected)
		return fileClientStats{SHA256: digest, Coefficients: fileFFTStats{Resident: &ResidentIOStats{ReadBytes: 11}, Transforms: []StreamingTransformTime{{Phase: "fixture-FFT", Seconds: 1}}}, Output: fileOutputStats{SHA256: digest, PackedBytes: uint64(len(expected))}}, e
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	result, err := EncodeStreamingClient(StreamingClientFiles{CodePath: codePath, CodeSHA256: codeDigest(raw), MessagePath: inputPath, Directory: directory, Revision: revision, CodeLimits: ScalingCodeLimits{h.N, h.Bytes}, Resume: true}, options, nil)
	if err != nil || !result.Recovered || result.SHA256 != digest || result.BackendSetupSeconds != 0 || result.BackendOwnedDeviceBytes != 0 {
		t.Fatal(result, err)
	}
	if len(codecs) > 0 {
		changed := options
		changed.FieldCodec = "native"
		if changed.FieldCodec == options.FieldCodec {
			changed.FieldCodec = "go"
		}
		if _, err := EncodeStreamingClient(StreamingClientFiles{CodePath: codePath, CodeSHA256: codeDigest(raw), MessagePath: inputPath, Directory: directory, Revision: revision, CodeLimits: ScalingCodeLimits{h.N, h.Bytes}, Resume: true}, changed, nil); err == nil {
			t.Fatal("changed codec reused incompatible source metadata")
		}
	}
	if vectorWords != 0 {
		changed := options
		changed.Full.VectorWords = 0
		if _, err := EncodeStreamingClient(StreamingClientFiles{CodePath: codePath, CodeSHA256: codeDigest(raw), MessagePath: inputPath, Directory: directory, Revision: revision, CodeLimits: ScalingCodeLimits{h.N, h.Bytes}, Resume: true}, changed, nil); err == nil {
			t.Fatal("changed vector option recovered incompatible source")
		}
	}
	if residentBytes != 0 {
		changed := options
		changed.Full.ResidentBytes = 0
		if _, err := EncodeStreamingClient(StreamingClientFiles{CodePath: codePath, CodeSHA256: codeDigest(raw), MessagePath: inputPath, Directory: directory, Revision: revision, CodeLimits: ScalingCodeLimits{h.N, h.Bytes}, Resume: true}, changed, nil); err == nil {
			t.Fatal("changed resident option recovered incompatible source")
		}
	}
	for _, path := range result.WorkspacePaths {
		if _, e := os.Lstat(path); !os.IsNotExist(e) {
			t.Fatal("recovery created workspace")
		}
	}
	// Separate JSON reads must compare pointed/sliced metadata by value, and a
	// changed nested value must still invalidate the checkpoint.
	commitPath := filepath.Join(directory, "commit.json")
	commit, e := readClientRecord[clientOutputCommit](directory, "commit.json")
	if e != nil {
		t.Fatal(e)
	}
	commit.Stats.Coefficients.Resident.ReadBytes++
	rawCommit, e := json.Marshal(commit)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(commitPath, rawCommit, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = EncodeStreamingClient(StreamingClientFiles{CodePath: codePath, CodeSHA256: codeDigest(raw), MessagePath: inputPath, Directory: directory, Revision: revision, CodeLimits: ScalingCodeLimits{h.N, h.Bytes}, Resume: true}, options, nil); e == nil {
		t.Fatal("altered nested checkpoint metadata recovered")
	}
}

func TestStreamingPublicRecovery(t *testing.T) {
	for _, limit := range []uint64{0, 32} {
		for _, resident := range []uint64{0, 512} {
			checkStreamingPublicRecovery(t, limit, resident, "", "")
			if resident != 0 {
				checkStreamingPublicRecovery(t, limit, resident, "pipeline", "")
				checkStreamingPublicRecovery(t, limit, resident, "pipeline", "native")
			}
		}
	}
}

func TestStreamingPublicBackendAdmission(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("managed platforms")
	}
	if _, err := PlanStreamingClient(streamingFixture(18), StreamingClientOptions{}); err == nil {
		t.Fatal("implicit client options")
	}
	if !cudaStreamingAvailable() {
		root := t.TempDir()
		files := StreamingClientFiles{CodePath: filepath.Join(root, "missing"), MessagePath: filepath.Join(root, "missing-input"), Directory: filepath.Join(root, "new"), CodeSHA256: fmt.Sprintf("%064d", 0), Revision: "0000000000000000000000000000000000000000"}
		_, err := EncodeStreamingClient(files, smallPublicClientOptions("cuda", "/missing/plugin"), nil)
		if err == nil || !strings.Contains(err.Error(), "requires") {
			t.Fatal("unavailable CUDA selected", err)
		}
		if _, e := os.Lstat(files.Directory); !os.IsNotExist(e) {
			t.Fatal("failed backend created namespace")
		}
	}
}

func TestStreamingPublicTaylorWords(t *testing.T) {
	h := streamingFixture(16)
	h.Version = 2
	scalingCodeLayout(&h)
	for _, backend := range []string{"cpu", "cuda"} {
		o := smallPublicClientOptions(backend, "/trusted/plugin.so")
		o.Prefix.TileBytes, o.Full.TileBytes = 64<<20, 64<<20
		o.HostBufferLimit = 4 << 30
		old, err := PlanStreamingClient(h, o)
		if err != nil {
			t.Fatal(err)
		}
		o.Prefix.TaylorWords, o.Full.TaylorWords = 1<<24, 1<<24
		p, err := PlanStreamingClient(h, o)
		if err != nil {
			t.Fatal(err)
		}
		if p.internal.Prefix.taylorCapacity() != 1<<24 || p.EncodingHostBytes != old.EncodingHostBytes || p.DeviceBytes != old.DeviceBytes || p.WorkspaceBytes != old.WorkspaceBytes {
			t.Fatal("public tuning/allocation mismatch", backend)
		}
		o.Full.TaylorWords++
		if _, err = PlanStreamingClient(h, o); err == nil {
			t.Fatal("invalid public batch admitted")
		}
	}
}

func TestStreamingPublicGPUBlocks(t *testing.T) {
	h := streamingFixture(16)
	h.Version = 2
	scalingCodeLayout(&h)
	o := smallPublicClientOptions("cuda", "/trusted/plugin.so")
	o.Prefix.TileBytes, o.Full.TileBytes = 64<<20, 64<<20
	o.HostBufferLimit = 4 << 30
	before, err := PlanStreamingClient(h, o)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(o)
	if err != nil || bytes.Contains(raw, []byte("GPUBlocks")) {
		t.Fatal("default recipe compatibility", err)
	}
	o.GPUBlocks = true
	after, err := PlanStreamingClient(h, o)
	if err != nil || !after.Options.GPUBlocks || !after.internal.Options.GPUBlocks {
		t.Fatal("explicit blocks lost", after, err)
	}
	if after.EncodingHostBytes != before.EncodingHostBytes || after.DeviceBytes != before.DeviceBytes || after.WorkspaceBytes != before.WorkspaceBytes {
		t.Fatal("block execution changed buffers/storage")
	}
	raw, err = json.Marshal(o)
	if err != nil {
		t.Fatal(err)
	}
	var decoded StreamingClientOptions
	if err = json.Unmarshal(raw, &decoded); err != nil || !decoded.GPUBlocks {
		t.Fatal("GPU block recipe", err)
	}
	cpu := smallPublicClientOptions("cpu", "")
	cpu.GPUBlocks = true
	if _, err = PlanStreamingClient(h, cpu); err == nil {
		t.Fatal("GPU blocks accepted by CPU backend")
	}
}

func TestStreamingPublicVectorLayout(t *testing.T) {
	_, rawCode, _, _ := coefficientFileFixture(t, 4)
	h, err := ReadScalingCodeHeader(bytes.NewReader(rawCode))
	if err != nil {
		t.Fatal(err)
	}
	for _, backend := range []string{"cpu", "cuda"} {
		o := smallPublicClientOptions(backend, "")
		if backend == "cuda" {
			o.CUDAPath = "/trusted/plugin.so"
		}
		before, err := PlanStreamingClient(h, o)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := json.Marshal(o)
		if err != nil || bytes.Contains(raw, []byte("VectorLayout")) {
			t.Fatal("default layout recipe changed", err)
		}
		o.VectorLayout = "native"
		after, err := PlanStreamingClient(h, o)
		if err != nil || after.Options.VectorLayout != "native" || after.internal.Options.VectorLayout != "native" {
			t.Fatal("explicit layout lost", err)
		}
		if before.EncodingHostBytes != after.EncodingHostBytes || before.DeviceBytes != after.DeviceBytes || before.WorkspaceBytes != after.WorkspaceBytes {
			t.Fatal("layout changed principal buffers")
		}
		o.VectorLayout = "invalid"
		if _, err = PlanStreamingClient(h, o); err == nil {
			t.Fatal("invalid layout accepted")
		}
	}
}

func TestStreamingPublicVectorWords(t *testing.T) {
	_, raw, _, _ := coefficientFileFixture(t, 4)
	h, err := ReadScalingCodeHeader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	for _, backend := range []string{"cpu", "cuda"} {
		o := smallPublicClientOptions(backend, "/trusted/plugin.so")
		base, err := PlanStreamingClient(h, o)
		if err != nil {
			t.Fatal(err)
		}
		encoded, err := json.Marshal(o)
		if err != nil || bytes.Contains(encoded, []byte("VectorWords")) {
			t.Fatal("default recipe identity")
		}
		o.Prefix.VectorWords, o.Full.VectorWords = 32, 32
		p, err := PlanStreamingClient(h, o)
		if err != nil {
			t.Fatal(err)
		}
		if p.internal.Prefix.vectorCapacity() != 32 || p.internal.Full.vectorCapacity() != 32 || p.EncodingHostBytes != base.EncodingHostBytes || p.DeviceBytes != base.DeviceBytes || p.WorkspaceBytes != base.WorkspaceBytes {
			t.Fatal("vector limit propagation/buffers")
		}
		for _, bad := range []uint64{1, 257} {
			o.Full.VectorWords = bad
			if _, err := PlanStreamingClient(h, o); err == nil {
				t.Fatal("invalid vector cap")
			}
		}
	}
}

func TestStreamingPublicResident(t *testing.T) {
	_, raw, _, _ := coefficientFileFixture(t, 4)
	h, err := ReadScalingCodeHeader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	for _, backend := range []string{"cpu", "cuda"} {
		o := smallPublicClientOptions(backend, "/trusted/plugin.so")
		encoded, err := json.Marshal(o)
		if err != nil || bytes.Contains(encoded, []byte("ResidentBytes")) {
			t.Fatal("default source identity")
		}
		o.DiskMode = "reuse"
		base, err := PlanStreamingClient(h, o)
		if err != nil {
			t.Fatal(err)
		}
		o.Prefix.ResidentBytes, o.Full.ResidentBytes = 512, 512
		p, err := PlanStreamingClient(h, o)
		if err != nil {
			t.Fatal(err)
		}
		if p.internal.Prefix.ResidentBytes != 256 || p.internal.Full.ResidentBytes != 512 || p.internal.Full.HostPayloadBytes != base.internal.Full.HostPayloadBytes+512 || p.DeviceBytes != base.DeviceBytes || p.WorkspaceBytes != base.WorkspaceBytes {
			t.Fatal("resident plan propagation")
		}
	}
}

func TestStreamingCPUArithmeticPlan(t *testing.T) {
	h := streamingFixture(17)
	h.Version = 3
	scalingCodeLayout(&h)
	for _, backend := range []string{"cpu", "cuda"} {
		o := smallPublicClientOptions(backend, "/trusted/plugin.so")
		o.Prefix.TileBytes = 64 << 20
		o.Full.TileBytes = 64 << 20
		o.HostBufferLimit = 4 << 30
		o.Output = StreamingOutputOptions{Mode: "bucket", BucketBits: 8, TagBytes: 64 << 20, BucketBytes: 64 << 10, ChunkBytes: 64 << 10}
		for _, mode := range []string{"portable", "clmul"} {
			o.CPUArithmetic = mode
			p, e := PlanStreamingClient(h, o)
			if e != nil || p.Options.CPUArithmetic != mode || p.internal.Options.CPUArithmetic != mode {
				t.Fatal("arithmetic plan", backend, mode, e)
			}
		}
		o.CPUArithmetic = "invalid"
		if _, e := PlanStreamingClient(h, o); e == nil {
			t.Fatal("unknown CPU arithmetic")
		}
	}
}
