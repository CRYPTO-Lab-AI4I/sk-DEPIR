package liftrs

import (
	"fmt"
	"io"
	"os"
	"time"
)

// Internal complete-file prototype. The public transform-only planner remains
// unchanged. Reserves admit backend metadata; runtime/allocator/OS cache/context
// overhead still needs process/job headroom. Neither plan establishes availability.
type fileClientOptions struct {
	FieldCodec    string `json:",omitempty"`
	CPUArithmetic string

	ResidentBorrow bool `json:",omitempty"`

	ResidentFormat                                            string `json:",omitempty"` // Empty/serialized or explicit native arithmetic words.
	ResidentScope                                             string `json:",omitempty"` // Empty/transform or explicit pipeline cache lifetime.
	VectorLayout                                              string `json:",omitempty"`
	GPUBlocks                                                 bool   `json:",omitempty"`
	FieldPacking                                              string `json:",omitempty"` // Native default or explicit byte field storage, requiring reuse.
	DiskMode                                                  string `json:",omitempty"` // Empty/standard or explicit reuse; never auto-selected.
	Backend                                                   string
	Workers                                                   int
	CUDADevice                                                int
	CUDAPath                                                  string
	Prefix, Full                                              fileFFTOptions
	Output                                                    fileOutputOptions
	HostLimit, BackendHostReserve, DeviceLimit, DeviceReserve uint64
}
type fileClientPlan struct {
	ResidentPoolBytes                                                                  uint64
	Header                                                                             ScalingCodeHeader
	Options                                                                            fileClientOptions
	Prefix, Full                                                                       fileFFTPlan
	Output                                                                             fileOutputPlan
	InputStagingBytes, CPUVectorScratchBytes, HostPayloadBytes, DevicePayloadBytes     uint64
	WorkspaceBytes, PackedInputBytes, PackedOutputBytes, ArtifactBytes, LocalFileBytes uint64
}

// newFileClientPlan admits all simultaneously retained backend scratch/metadata
// and input staging plus the maximum phase payload. It allocates no size-K/N data,
// creates no file and initializes no backend. FFT traffic is not inferred from
// ordering traffic; exact complete I/O comes from execution counters.
func newFileClientPlan(h ScalingCodeHeader, o fileClientOptions) (fileClientPlan, error) {
	var p fileClientPlan
	if o.Workers < 1 || o.Workers > 64 || o.BackendHostReserve == 0 || o.HostLimit == 0 {
		return p, fmt.Errorf("client workers/host reserve/cap")
	}
	if o.DiskMode != "" && o.DiskMode != "standard" && o.DiskMode != "reuse" {
		return p, fmt.Errorf("explicit standard/reuse disk mode")
	}
	if o.FieldPacking != "" && o.FieldPacking != "native" && o.FieldPacking != "byte" {
		return p, fmt.Errorf("explicit native/byte field packing")
	}
	if err := validateFieldCodec(o.FieldCodec, o.FieldPacking); err != nil {
		return p, err
	}
	fieldBits := 0
	if o.FieldPacking == "byte" {
		fieldBits = 2 * h.Spec.FieldDegree
	}
	if (fieldBits != 0 && o.DiskMode != "reuse") || o.Prefix.FieldBits != fieldBits || o.Full.FieldBits != fieldBits || o.Output.FieldBits != fieldBits {
		return p, fmt.Errorf("client field storage differs from phase options")
	}
	reuse := o.DiskMode == "reuse"
	if o.Prefix.InPlace != reuse || o.Full.InPlace != reuse || o.Output.Consume != reuse {
		return p, fmt.Errorf("client disk mode differs from phase options")
	}
	if o.Backend != "cpu" && o.Backend != "cuda" {
		return p, fmt.Errorf("explicit client cpu/cuda backend required")
	}
	if o.VectorLayout != "" && o.VectorLayout != "scalar" && o.VectorLayout != "native" {
		return p, fmt.Errorf("client vector layout must be scalar or native")
	}
	if o.GPUBlocks && o.Backend != "cuda" {
		return p, fmt.Errorf("GPU blocks require explicit CUDA backend")
	}
	if o.Backend == "cpu" && (o.DeviceLimit != 0 || o.DeviceReserve != 0 || o.CUDAPath != "" || o.CUDADevice != 0) {
		return p, fmt.Errorf("CPU client device options")
	}
	if o.Prefix.HostLimit > o.HostLimit || o.Full.HostLimit > o.HostLimit || o.Output.HostLimit > o.HostLimit {
		return p, fmt.Errorf("client phase caps exceed host cap")
	}
	// Reuse canonical cardinality validation before forming products or shifts.
	base, err := PlanStreamingEncoding(h, StreamingPlanOptions{Backend: "cpu", Workers: o.Workers, TileBytes: o.Full.TileBytes, HostBufferLimit: o.HostLimit})
	if err != nil {
		return p, err
	}
	if o.Prefix.Elements != base.PrefixElements || o.Full.Elements != h.N || o.Prefix.Width != uint64(h.ExtensionBytes) || o.Full.Width != o.Prefix.Width {
		return p, fmt.Errorf("client transform/code shape")
	}
	layout := h
	scalingCodeLayout(&layout)
	if layout != h || h.Version < 1 || h.Version > 3 {
		return p, fmt.Errorf("client code layout")
	}
	if o.ResidentScope != "" && o.ResidentScope != "transform" && o.ResidentScope != "pipeline" {
		return p, fmt.Errorf("explicit transform/pipeline resident scope")
	}
	if o.ResidentFormat != "" && o.ResidentFormat != "serialized" && o.ResidentFormat != "native" {
		return p, fmt.Errorf("explicit serialized/native resident format")
	}
	if o.ResidentFormat == "native" && o.ResidentScope != "pipeline" {
		return p, fmt.Errorf("native resident values require pipeline lifetime")
	}
	if o.ResidentBorrow && o.ResidentFormat != "native" {
		return p, fmt.Errorf("resident borrowing requires native pipeline values")
	}
	poolBytes := uint64(0)
	prefixOptions, fullOptions := o.Prefix, o.Full
	if o.ResidentScope == "pipeline" {
		if !reuse {
			return p, fmt.Errorf("pipeline resident scope requires disk reuse")
		}
		width := o.Full.storedWidth()
		if o.ResidentFormat == "native" {
			width = uint64(h.ExtensionBytes)
		}
		poolBytes = min(max(o.Prefix.ResidentBytes, o.Full.ResidentBytes), h.N*width)
		if o.ResidentFormat == "native" {
			poolBytes -= poolBytes % width
		}
		prefixOptions.ResidentBytes, fullOptions.ResidentBytes = 0, 0
	}
	if poolBytes > uint64(^uint(0)>>1) {
		return p, fmt.Errorf("resident pool exceeds allocator extent")
	}
	prefix, err := newFileFFTPlan(prefixOptions)
	if err != nil {
		return p, err
	}
	full, err := newFileFFTPlan(fullOptions)
	if err != nil {
		return p, err
	}
	output, err := newFileOutputPlan(h, o.Output)
	if err != nil {
		return p, err
	}
	p = fileClientPlan{ResidentPoolBytes: poolBytes, Header: h, Options: o, Prefix: prefix, Full: full, Output: output, InputStagingBytes: (min(prefix.TileWords, h.K)*uint64(h.Spec.FieldDegree)+7)/8 + 1, WorkspaceBytes: 16 * h.N, PackedInputBytes: base.MessagePackedBytes, PackedOutputBytes: output.PackedBytes, ArtifactBytes: h.Bytes}
	if reuse {
		layout, e := newOutputRecordLayout(h.Spec.FieldDegree, o.Output.BucketBits, o.Output.RecordPacking)
		if e != nil {
			return fileClientPlan{}, e
		}
		p.WorkspaceBytes = max(full.Options.storedWidth(), layout.width) * h.N
	}
	// The explicit hybrid retains CPU callbacks for fused local Taylor work.
	// Inventory their existing vector scratch too, even when GPU vectors use none.
	for _, plan := range []fileFFTPlan{prefix, full} {
		p.CPUVectorScratchBytes += 8 * max(min(uint64(o.Workers), plan.TileWords/plan.Rows)*plan.Rows, min(uint64(o.Workers), plan.TileWords/plan.Columns)*plan.Columns)
	}
	phase := max(prefix.HostPayloadBytes, full.HostPayloadBytes, output.HostPayloadBytes, uint64(65536))
	remaining := o.HostLimit
	for _, bytes := range []uint64{p.InputStagingBytes, p.CPUVectorScratchBytes, o.BackendHostReserve, phase, poolBytes} {
		if bytes > remaining {
			return fileClientPlan{}, fmt.Errorf("complete client host cap")
		}
		remaining -= bytes
	}
	p.HostPayloadBytes = o.HostLimit - remaining
	if o.Backend == "cuda" {
		if o.CUDADevice < 0 {
			return fileClientPlan{}, fmt.Errorf("client CUDA device index")
		}
		// Prefix and full owners coexist, each with two lazy device tiles. Reserves
		// cover tables/plans; no pinned staging is used by these synchronous callbacks.
		tiles := 2 * (prefix.TileWords + full.TileWords) * uint64(h.ExtensionBytes)
		if o.DeviceReserve == 0 || o.DeviceReserve > o.DeviceLimit || tiles > o.DeviceLimit-o.DeviceReserve {
			return fileClientPlan{}, fmt.Errorf("complete client device cap")
		}
		p.DevicePayloadBytes = tiles + o.DeviceReserve
	}
	p.LocalFileBytes = p.WorkspaceBytes + p.PackedInputBytes + p.PackedOutputBytes + p.ArtifactBytes
	return p, nil
}

type fileClientBackend[Word transposeWord] struct {
	Name                       string
	Prefix, Full               fileFFTBackend[Word]
	PrefixProduct, FullProduct func([]Word, []Word) error
	Tags                       canonicalTagApply[Word]
	OwnedDeviceBytes           func() uint64
}

// StreamingClientStats describes one mathematical encoding. Complete times are
// seconds; nested phase times are Go durations. PackedInputReadBytes replaces
// the logical decoded input bytes in Coefficients, rather than adding to them.
// Setup and source checksum verification are separate. SHA256 is valid on success.
type StreamingClientStats struct {
	Coefficients                                    fileFFTStats
	Output                                          fileOutputStats
	PackedInputReadCalls, PackedInputReadBytes      uint64
	CoefficientSeconds, OutputSeconds, TotalSeconds float64
	SHA256                                          string // Valid only after successful source/output checks; local output also requires fsync.
}

type fileClientStats = StreamingClientStats

// runFileClient borrows private work/sink files and admitted, explicitly selected
// callbacks. It never restores coefficients from fixtures between stages. Source
// caches and output/work must be distinct. A failed sink may contain a provisional
// prefix: the caller must never publish it. Fsync success is NOT path publication
// or a restart checkpoint; managed names/commit/recovery remain a separate layer.
// Calls are sequential and owners must not be closed/mutated concurrently.
func runFileClient[Word transposeWord](p fileClientPlan, code *streamingCodeFile, message *packedMessageReader, first, second, sink *os.File, backend fileClientBackend[Word], notice func(string, uint64, uint64)) (stats fileClientStats, err error) {
	began := time.Now()
	defer func() { stats.TotalSeconds = time.Since(began).Seconds() }()
	checked, e := newFileClientPlan(p.Header, p.Options)
	if e != nil || checked != p || code == nil || message == nil || code.header != p.Header || message.elements != p.Header.K || message.bits != p.Header.Spec.FieldDegree || backend.Name != p.Options.Backend || backend.Tags == nil || backend.OwnedDeviceBytes == nil {
		return stats, fmt.Errorf("client plan/source/backend")
	}
	admitDevice := func() error {
		owned := backend.OwnedDeviceBytes()
		if owned > p.DevicePayloadBytes || (p.Options.Backend == "cpu" && owned != 0) {
			return fmt.Errorf("client backend owned-device admission")
		}
		return nil
	}
	if uint64(len(message.scratch)) != p.InputStagingBytes || message.maxWords != min(p.Prefix.TileWords, p.Header.K) {
		return stats, fmt.Errorf("client input staging differs from plan")
	}
	if err = admitDevice(); err != nil {
		return stats, err
	}
	if first == nil || second == nil || sink == nil {
		return stats, fmt.Errorf("client private files required")
	}
	out, e := sink.Stat()
	if e != nil {
		return stats, e
	}
	if !out.Mode().IsRegular() || out.Size() != 0 {
		return stats, fmt.Errorf("client sink must be empty regular file")
	}
	position, e := sink.Seek(0, io.SeekCurrent)
	if e != nil || position != 0 {
		return stats, fmt.Errorf("client sink position")
	}
	for _, file := range []*os.File{first, second, message.file} {
		if file == nil {
			return stats, fmt.Errorf("client source file")
		}
		info, e := file.Stat()
		if e != nil {
			return stats, e
		}
		if os.SameFile(out, info) {
			return stats, fmt.Errorf("client sink aliases source/work")
		}
	}
	if os.SameFile(out, code.identity) {
		return stats, fmt.Errorf("client sink aliases code")
	}
	stats, err = runClientStages(p, code, message, first, second, sink, backend, notice)
	if err != nil {
		return stats, err
	}
	finalStage := time.Now()
	final, e := sink.Stat()
	if e != nil {
		return stats, e
	}
	if uint64(final.Size()) != p.PackedOutputBytes {
		return stats, fmt.Errorf("client packed sink extent")
	}
	if err = sink.Sync(); err != nil {
		return stats, err
	}
	stats.OutputSeconds += time.Since(finalStage).Seconds()
	stats.SHA256 = stats.Output.SHA256
	return stats, nil
}

// runClientStages is the shared numerical/output schedule. Local callers add
// inode/position/fsync/publication checks; range callers add digest-bound sources
// and provisional upload commit. Both keep the same backend and workfiles.
func runClientStages[Word transposeWord](p fileClientPlan, code streamingCodeSections, message *packedMessageReader, first, second *os.File, sink io.Writer, backend fileClientBackend[Word], notice func(string, uint64, uint64)) (stats fileClientStats, err error) {
	began := time.Now()
	defer func() { stats.TotalSeconds = time.Since(began).Seconds() }()
	readCalls, readBytes := message.ReadCalls, message.ReadBytes
	stage := time.Now()
	stats.Coefficients, err = fileCyclicCoefficientsWorkspace(code, p.Prefix, p.Full, first, second, message, backend.Prefix, backend.Full, backend.PrefixProduct, backend.FullProduct, notice, coefficientMemory{bytes: p.ResidentPoolBytes, format: p.Options.ResidentFormat, borrow: p.Options.ResidentBorrow})
	stats.CoefficientSeconds = time.Since(stage).Seconds()
	stats.PackedInputReadCalls, stats.PackedInputReadBytes = message.ReadCalls-readCalls, message.ReadBytes-readBytes
	if err != nil {
		return stats, err
	}
	if owned := backend.OwnedDeviceBytes(); owned > p.DevicePayloadBytes || (p.Options.Backend == "cpu" && owned != 0) {
		err = fmt.Errorf("client backend owned-device admission")
		return stats, err
	}
	stage = time.Now()
	stats.Output, err = fileCanonicalPacked(p.Output, first, second, sink, backend.Tags, notice)
	if err != nil {
		return stats, err
	}
	// Recheck immutable owners after all work, before declaring packed output valid.
	if _, err = message.ReadAt(nil, 0); err != nil {
		return stats, err
	}
	if err = code.useSections(first, second, func(ScalingCodeHeader, io.ReaderAt, io.ReaderAt) error { return nil }); err != nil {
		return stats, err
	}
	stats.OutputSeconds = time.Since(stage).Seconds()
	stats.SHA256 = stats.Output.SHA256
	return stats, nil
}
