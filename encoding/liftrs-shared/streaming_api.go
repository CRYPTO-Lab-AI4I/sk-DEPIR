package liftrs

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// StreamingTileOptions selects bounded storage scheduling, independent of code
// parameters. TaylorReads is explicitly "packed" or "coalesced"; FuseLevels
// selects local Taylor stages. Larger tiles/fusion can trade memory for speed.
// TaylorWords=0 retains the validated min(tile, 2^20) snapshot limit. An explicit
// larger value is experimental tuning within the admitted tile/staging budget.
// ResidentBytes retains serialized in-place intermediates across transform stages;
// its RAM, preload and final flush are separately accounted, zero keeps disk I/O.
type StreamingTileOptions struct {
	TransposeReaders         int `json:",omitempty"` // Zero/one keeps serial reads;2..16 explicitly adds admitted per-reader staging/queues for in-place transpose.
	TileBytes, TransposeEdge uint64
	FuseLevels               int
	TaylorReads              string
	TaylorSnapshot           string `json:",omitempty"` // Empty/packed keeps padded term slots;union is an explicit coalesced-source native CPU/GPU alternative.
	TaylorWords              uint64 `json:",omitempty"`
	ResidentBytes            uint64 `json:",omitempty"` // Serialized in-place intermediate retained across FFT stages; setup/flush and extra RAM are explicit.
	VectorWords              uint64 `json:",omitempty"` // Zero uses the storage tile; explicit smaller batches bound vector packing/kernel calls.
}

// StreamingOutputOptions explicitly chooses "radix" or "bucket" ordering.
// TagBytes, per-bucket BucketBytes and packed ChunkBytes all count in the host cap.
// Bucket mode can save I/O using more RAM; no mode is chosen automatically.
type StreamingOutputOptions struct {
	RecordPacking                     string `json:",omitempty"` // Optional byte suffixes require DiskMode=reuse; native remains default.
	Mode                              string
	BucketBits                        int
	TagBytes, BucketBytes, ChunkBytes uint64
}

// StreamingClientOptions admits one local mathematical file encoding. CPU uses
// the portable native backend; CUDA is an explicit single-GPU/CPU hybrid. Both
// consume the same verified code. Ordinary builds need neither native nor CUDA
// libraries for planning or completed-output recovery. Metadata reserves are
// estimates checked against reported owned bytes after bounded setup; they are
// not hard RSS limits. Allow runtime, allocator, heap, OS cache and GPU context
// headroom beyond principal buffers. No fallback or automatic slower mode.
type StreamingClientOptions struct {
	FieldCodec     string `json:",omitempty"` // Empty/go keeps Go;native/native-decode selects host conversion of five-byte private FFT words. Requires byte packing; narrower fields retain generic conversion.
	CPUArithmetic  string `json:",omitempty"` // Empty preserves build policy;portable/clmul explicitly select per-owner native arithmetic. Hardware availability is checked at execution,not planning.
	ResidentBorrow bool   `json:",omitempty"` // Explicit synchronous kernel access to fully cached native tiles; otherwise copy staging.

	ResidentFormat                                                        string `json:",omitempty"` // Native retains arithmetic words; requires pipeline scope and changes cached coverage per byte.
	ResidentScope                                                         string `json:",omitempty"` // Empty/transform caches one FFT; pipeline retains one shared private workspace across coefficients.
	VectorLayout                                                          string `json:",omitempty"` // Empty/scalar keeps Go packing; native explicitly uses checked C++ transpose on existing tiles.
	GPUBlocks                                                             bool   `json:",omitempty"` // Explicit CUDA fused Taylor blocks; adds tile uploads/downloads. CPU blocks remain default.
	FieldPacking                                                          string `json:",omitempty"` // Optional byte temporary fields; native arithmetic/artifacts stay unchanged.
	DiskMode                                                              string `json:",omitempty"` // Empty/standard keeps current path; reuse requires bucket output.
	Backend                                                               string
	Workers                                                               int
	Prefix, Full                                                          StreamingTileOptions
	Output                                                                StreamingOutputOptions
	HostBufferLimit, BackendHostReserve, DeviceMemoryLimit, DeviceReserve uint64
	CUDAPath                                                              string // Explicit trusted plugin path for cuda, empty for cpu.
	CUDADevice                                                            int
}

// StreamingClientPlan is an allocation-free complete principal-resource ledger.
// ManagedHostReserveBytes is additional to EncodingHostBytes. LocalFileBytes
// includes both retained workfiles, cache, packed input/output and bounded commit
// metadata, excluding existing unrelated files and storage margin. Planning does
// not verify code data, load a backend or establish measured large-size support.
type StreamingClientPlan struct {
	TransposeReadBytes                                                                                                 uint64 `json:",omitempty"` // Peak dedicated reader storage,reserved within EncodingHostBytes;not extra to that total.
	ResidentPoolBytes                                                                                                  uint64 `json:",omitempty"` // Shared coefficient workspace capacity, included in host admission.
	Header                                                                                                             ScalingCodeHeader
	Options                                                                                                            StreamingClientOptions
	EncodingHostBytes, ManagedHostReserveBytes, CPUVectorScratchBytes, InputStagingBytes                               uint64
	DeviceBytes, WorkspaceBytes, ArtifactBytes, PackedInputBytes, PackedOutputBytes, MetadataDiskBytes, LocalFileBytes uint64
	internal                                                                                                           fileClientPlan
}

// PlanStreamingClient validates explicit scheduling and principal capacity from a
// checked header, without opening files, allocating payloads or initializing CUDA.
// CPU arithmetic admits s2..20; the optional CUDA tile constructor admits through
// s18. Planning alone does not establish full-size performance or validation.
func PlanStreamingClient(h ScalingCodeHeader, o StreamingClientOptions) (StreamingClientPlan, error) {
	if o.CPUArithmetic != "" && o.CPUArithmetic != "portable" && o.CPUArithmetic != "clmul" {
		return StreamingClientPlan{}, fmt.Errorf("CPU arithmetic must be portable or clmul")
	}

	var out StreamingClientPlan
	if o.Prefix.TaylorReads != "packed" && o.Prefix.TaylorReads != "coalesced" || o.Full.TaylorReads != "packed" && o.Full.TaylorReads != "coalesced" {
		return out, fmt.Errorf("explicit packed/coalesced Taylor reads required")
	}
	if o.Backend == "cuda" && (h.Spec.FieldDegree > 18 || o.CUDAPath == "" || o.CUDADevice < 0) {
		return out, fmt.Errorf("CUDA client requires explicit plugin/device and s<=18")
	}
	if o.Backend == "cuda" {
		var err error
		o.CUDAPath, err = filepath.Abs(o.CUDAPath)
		if err != nil {
			return out, err
		}
	}
	// The existing shape validator safely derives the prefix length.
	base, err := PlanStreamingEncoding(h, StreamingPlanOptions{Backend: "cpu", Workers: o.Workers, TileBytes: o.Full.TileBytes, HostBufferLimit: o.HostBufferLimit})
	if err != nil {
		return out, err
	}
	fieldBits := 0
	if o.FieldPacking == "byte" {
		fieldBits = 2 * h.Spec.FieldDegree
	}
	tile := func(t StreamingTileOptions, n uint64) fileFFTOptions {
		return fileFFTOptions{TransposeReaders: t.TransposeReaders, FieldBits: fieldBits, InPlace: o.DiskMode == "reuse", Elements: n, Width: uint64(h.ExtensionBytes), TileBytes: t.TileBytes, TransposeEdge: t.TransposeEdge, FuseLevels: t.FuseLevels, TaylorSnapshot: t.TaylorSnapshot, TaylorReads: t.TaylorReads, TaylorWords: t.TaylorWords, VectorWords: t.VectorWords, ResidentBytes: t.ResidentBytes, HostLimit: o.HostBufferLimit}
	}
	p, err := newFileClientPlan(h, fileClientOptions{FieldCodec: o.FieldCodec, CPUArithmetic: o.CPUArithmetic, ResidentBorrow: o.ResidentBorrow, ResidentFormat: o.ResidentFormat, ResidentScope: o.ResidentScope, VectorLayout: o.VectorLayout, GPUBlocks: o.GPUBlocks, FieldPacking: o.FieldPacking, DiskMode: o.DiskMode, Backend: o.Backend, Workers: o.Workers, CUDAPath: o.CUDAPath, CUDADevice: o.CUDADevice, Prefix: tile(o.Prefix, base.PrefixElements), Full: tile(o.Full, h.N), Output: fileOutputOptions{FieldBits: fieldBits, RecordPacking: o.Output.RecordPacking, Consume: o.DiskMode == "reuse", Mode: o.Output.Mode, BucketBits: o.Output.BucketBits, TagBytes: o.Output.TagBytes, BucketBytes: o.Output.BucketBytes, ChunkBytes: o.Output.ChunkBytes, HostLimit: o.HostBufferLimit}, HostLimit: o.HostBufferLimit, BackendHostReserve: o.BackendHostReserve, DeviceLimit: o.DeviceMemoryLimit, DeviceReserve: o.DeviceReserve})
	if err != nil {
		return out, err
	}
	if managedClientHostReserve > o.HostBufferLimit-p.HostPayloadBytes {
		return out, fmt.Errorf("managed client host reserve exceeds cap")
	}
	return StreamingClientPlan{TransposeReadBytes: max(p.Prefix.TransposeReadBytes, p.Full.TransposeReadBytes), ResidentPoolBytes: p.ResidentPoolBytes, Header: h, Options: o, EncodingHostBytes: p.HostPayloadBytes, ManagedHostReserveBytes: managedClientHostReserve, CPUVectorScratchBytes: p.CPUVectorScratchBytes, InputStagingBytes: p.InputStagingBytes, DeviceBytes: p.DevicePayloadBytes, WorkspaceBytes: p.WorkspaceBytes, ArtifactBytes: p.ArtifactBytes, PackedInputBytes: p.PackedInputBytes, PackedOutputBytes: p.PackedOutputBytes, MetadataDiskBytes: managedClientMetadataBytes, LocalFileBytes: p.LocalFileBytes + managedClientMetadataBytes, internal: p}, nil
}

// StreamingClientFiles identifies immutable local sources and one new private
// destination namespace. CodeSHA256 must come from trusted preprocessing; checksums
// do not prove polynomial identities or production security. Revision is the
// caller-supplied 40/64-hex implementation revision, not detected automatically.
// Resume verifies completed output only; unfinished numerical work is retained
// and refused. This local-file API does not download/upload or apply secret
// permutation/masking. EncodeStreamingRanges supplies generic transport I/O.
// The destination parent must exist; existing fresh runs fail.
type StreamingClientFiles struct {
	CodePath, CodeSHA256, MessagePath, Directory, Revision string
	CodeLimits                                             ScalingCodeLimits
	Resume                                                 bool
}

// StreamingClientResult is valid only on success. Encoding stats in a recovered
// result describe the original run; TotalSeconds measures this invocation. Work
// names are retained on fresh completion, but are not numerical checkpoints and
// need not exist for completed-output recovery. Setup excludes source verification.
type StreamingClientResult struct {
	Plan                                                                StreamingClientPlan
	OutputPath, SHA256                                                  string
	WorkspacePaths                                                      [2]string
	Recovered                                                           bool
	Encoding                                                            StreamingClientStats
	BackendOwnedHostBytes, BackendOwnedDeviceBytes                      uint64
	CodeVerificationSeconds, InputAdmissionSeconds, BackendSetupSeconds float64
	BindingSeconds, RecoverySeconds, PublicationSeconds, TotalSeconds   float64
}

// EncodeStreamingClient verifies local code/input, creates and retains two private
// workfiles only during fresh encoding, then publishes packed output with a final
// commit. CPU needs liftrs_cpp+cgo; cuda needs liftrs_cpp,liftrs_cuda+cgo and its
// trusted plugin. Completed-output recovery initializes neither backend and works
// in ordinary builds on supported locking platforms. Progress reports counted
// phases; callbacks must be lightweight and must not mutate inputs/namespace.
// Errors retain partial files and never authorize publication. There is no
// in-process cancellation, remote adapter or unfinished-transform resume here.
func EncodeStreamingClient(files StreamingClientFiles, options StreamingClientOptions, notice func(string, uint64, uint64)) (result StreamingClientResult, err error) {
	began := time.Now()
	defer func() { result.TotalSeconds = time.Since(began).Seconds() }()
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		return result, fmt.Errorf("managed local client currently requires Linux or macOS")
	}
	if _, err = expectedDigest(files.CodeSHA256); err != nil {
		return result, err
	}
	if rev, e := hex.DecodeString(files.Revision); e != nil || (len(rev) != 20 && len(rev) != 32) {
		return result, fmt.Errorf("implementation revision required")
	}
	if files.Directory == "" || files.CodePath == "" || files.MessagePath == "" {
		return result, fmt.Errorf("local code/message/destination paths required")
	}
	if !files.Resume {
		parent, e := os.Stat(filepath.Dir(files.Directory))
		if e != nil {
			return result, e
		}
		if !parent.IsDir() {
			return result, fmt.Errorf("client destination parent must exist")
		}
		if !clientPathAbsent(filepath.Dir(files.Directory), filepath.Base(files.Directory)) {
			return result, fmt.Errorf("fresh client namespace already exists")
		}
		if err = streamingBackendAdmission(options.Backend); err != nil {
			return result, err
		}
	}
	for _, path := range []string{files.CodePath, files.MessagePath} {
		info, e := os.Stat(path)
		if e != nil {
			return result, e
		}
		if !info.Mode().IsRegular() {
			return result, fmt.Errorf("client sources must be regular local files")
		}
	}
	// Cheap header/input/cap checks precede the full code checksum scan.
	headerFile, e := os.Open(files.CodePath)
	if e != nil {
		return result, e
	}
	h, e := ReadScalingCodeHeader(headerFile)
	ce := headerFile.Close()
	if e != nil {
		return result, e
	}
	if ce != nil {
		return result, ce
	}
	if err = scalingCodeAdmission(h, files.CodeLimits, false); err != nil {
		return result, err
	}
	result.Plan, err = PlanStreamingClient(h, options)
	if err != nil {
		return result, err
	}
	if !files.Resume && options.Backend == "cuda" {
		plugin, e := os.Stat(result.Plan.Options.CUDAPath)
		if e != nil {
			return result, e
		}
		if !plugin.Mode().IsRegular() {
			return result, fmt.Errorf("explicit CUDA plugin must be a regular file")
		}
	}
	inputStart := time.Now()
	input, e := os.Open(files.MessagePath)
	if e != nil {
		return result, e
	}
	defer input.Close()
	message, e := newPackedMessageReader(input, h.K, h.Spec.FieldDegree, result.Plan.internal.Prefix.TileWords, result.Plan.InputStagingBytes)
	if e != nil {
		return result, e
	}
	result.InputAdmissionSeconds = time.Since(inputStart).Seconds()
	verify := time.Now()
	code, e := openStreamingCode(files.CodePath, files.CodeSHA256, files.CodeLimits, func(done, total uint64) {
		if notice != nil {
			notice("client-verify-code", done, total)
		}
	})
	if e != nil {
		return result, e
	}
	defer code.Close()
	result.CodeVerificationSeconds = time.Since(verify).Seconds()
	if code.header != h {
		return result, fmt.Errorf("code header changed during admission")
	}
	result.WorkspacePaths = [2]string{filepath.Join(files.Directory, "work-first.bin"), filepath.Join(files.Directory, "work-second.bin")}
	if h.ExtensionBytes == 4 {
		return encodeStreamingClientTyped[uint32](files, result, code, message, notice)
	}
	return encodeStreamingClientTyped[uint64](files, result, code, message, notice)
}

type streamingBackendOwner[Word transposeWord] struct {
	backend   fileClientBackend[Word]
	close     func()
	hostBytes uint64 // Reported principal metadata/setup-table capacities, not scratch/RSS.
}

func encodeStreamingClientTyped[Word transposeWord](files StreamingClientFiles, result StreamingClientResult, code *streamingCodeFile, message *packedMessageReader, notice func(string, uint64, uint64)) (StreamingClientResult, error) {
	encode := func(sink *os.File) (fileClientStats, error) {
		setup := time.Now()
		owner, err := makeStreamingBackend[Word](result.Plan.internal)
		result.BackendSetupSeconds = time.Since(setup).Seconds()
		if err != nil {
			return fileClientStats{}, err
		}
		defer owner.close()
		result.BackendOwnedHostBytes = owner.hostBytes
		if owner.hostBytes > result.Plan.Options.BackendHostReserve {
			return fileClientStats{}, fmt.Errorf("backend metadata exceeds admitted host reserve")
		}
		first, err := os.OpenFile(result.WorkspacePaths[0], os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
		if err != nil {
			return fileClientStats{}, err
		}
		defer first.Close()
		second, err := os.OpenFile(result.WorkspacePaths[1], os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
		if err != nil {
			return fileClientStats{}, err
		}
		defer second.Close()
		stats, err := runFileClient(result.Plan.internal, code, message, first, second, sink, owner.backend, notice)
		firstErr, secondErr := first.Close(), second.Close()
		if err == nil {
			if firstErr != nil {
				err = firstErr
			} else if secondErr != nil {
				err = secondErr
			}
		}
		result.BackendOwnedDeviceBytes = owner.backend.OwnedDeviceBytes()
		return stats, err
	}
	managed, err := manageClientOutput(result.Plan.internal, code, message, files.Directory, files.Revision, files.Resume, encode, notice)
	if err != nil {
		return result, err
	}
	result.OutputPath, result.SHA256, result.Recovered, result.Encoding = managed.Path, managed.Stats.SHA256, managed.Recovered, managed.Stats
	result.BindingSeconds, result.RecoverySeconds, result.PublicationSeconds = managed.BindingSeconds, managed.RecoverySeconds, managed.PublicationSeconds
	return result, nil
}
func streamingBackendAdmission(name string) error {
	if name != "cpu" && name != "cuda" {
		return fmt.Errorf("explicit cpu/cuda streaming backend required")
	}
	if !nativeStreamingAvailable() {
		return fmt.Errorf("fresh streaming encoding requires liftrs_cpp and cgo")
	}
	if name == "cuda" && !cudaStreamingAvailable() {
		return fmt.Errorf("CUDA streaming requires liftrs_cpp,liftrs_cuda and cgo")
	}
	return nil
}
func makeStreamingBackend[Word transposeWord](p fileClientPlan) (streamingBackendOwner[Word], error) {
	if err := streamingBackendAdmission(p.Options.Backend); err != nil {
		return streamingBackendOwner[Word]{}, err
	}
	owner, err := newCPUStreamingBackend[Word](p)
	if err != nil {
		return owner, err
	}
	if p.Options.Backend == "cuda" {
		return newCUDAStreamingBackend(p, owner)
	}
	return owner, nil
}

// StreamingCPUArithmeticAvailable reports local native support for an explicit
// portable/clmul variant without plan allocation,source I/O or CUDA loading.
// Planning remains hardware independent;applications should omit unavailable
// variants from trusted runtime models. Unsupported builds return false.
func StreamingCPUArithmeticAvailable(mode string) bool { return nativeCPUArithmeticAvailable(mode) }
