package liftrs

import (
	"errors"
	"fmt"
	"io"
	"math"
	"math/bits"
	"os"
	"time"
)

// Internal storage plan, not an encoding/code authenticator. Callback metadata
// must describe this exact canonical binary domain. Four native tiles cover two live
// storage tiles plus transpose workspace; optional Taylor staging is admitted
// separately. Byte fields reserve a fifth conversion tile. CPU/device scratch is extra.
type fileFFTOptions struct {
	TransposeReaders                                     int  `json:",omitempty"` // Zero/one serial;2..16 explicit bounded concurrent tile-row reads for in-place storage.
	VectorReadAhead                                      bool `json:",omitempty"` // Experimental two-buffer vector reads; reserves two additional native tiles.
	FieldBits                                            int  `json:",omitempty"` // Optional byte storage; width/tile capacity remains native.
	Elements, Width, TileBytes, TransposeEdge, HostLimit uint64
	InPlace                                              bool `json:",omitempty"` // Explicit disk-saving storage; arithmetic callbacks stay shared.
	FuseLevels                                           int
	ResidentBytes                                        uint64 `json:",omitempty"` // Serialized private extent retained across FFT stages; zero keeps file I/O.
	VectorWords                                          uint64 `json:",omitempty"` // Vector compute/packing batch, independent of the file tile; zero uses full tile.
	TaylorWords                                          uint64 `json:",omitempty"` // Zero preserves the validated one-million-word default.
	TaylorSnapshot                                       string `json:",omitempty"` // Explicit union uses existing staging admission;empty/packed unchanged.
	TaylorReads                                          string // Empty/packed preserves per-term reads; coalesced uses extra bounded staging.
}
type fileFFTPlan struct {
	Options                                    fileFFTOptions
	Rows, Columns, TileWords, HostPayloadBytes uint64
	TaylorScratchBytes, ResidentBytes          uint64
	TransposeReadBytes                         uint64
	Forward, Backward                          fileTransposePlan
}

func newFileFFTPlan(o fileFFTOptions) (fileFFTPlan, error) {
	var p fileFFTPlan
	if o.TransposeReaders < 0 || o.TransposeReaders > 16 || (o.TransposeReaders > 1 && !o.InPlace) {
		return p, fmt.Errorf("transpose readers require in-place storage and count0..16")
	}
	n := o.Elements
	if n < 4 || n > 1<<40 || n&(n-1) != 0 || (o.Width != 4 && o.Width != 8) || o.TileBytes == 0 || o.TileBytes%o.Width != 0 || o.TransposeEdge == 0 {
		return p, fmt.Errorf("file FFT shape/width/tile")
	}
	if o.FieldBits != 0 {
		layout, e := newFieldByteLayout(o.FieldBits)
		if e != nil || layout.native != o.Width {
			return p, fmt.Errorf("file FFT field storage/native width")
		}
	}
	dim := bits.Len64(n) - 1
	columns := uint64(1) << uint(dim/2)
	rows := n / columns
	tile := min(o.TileBytes/o.Width, n)
	levels := dim - dim/2
	if tile < max(rows, columns) || tile > uint64(^uint(0)>>1)/o.Width || o.FuseLevels < 0 || o.FuseLevels > levels || (o.FuseLevels > 0 && columns<<uint(o.FuseLevels) > tile) {
		return p, fmt.Errorf("file FFT vector/fused block capacity")
	}
	if o.VectorWords != 0 && (o.VectorWords < max(rows, columns) || o.VectorWords > tile) {
		return p, fmt.Errorf("vector batch exceeds tile or cannot hold a complete vector")
	}
	if o.TaylorReads != "" && o.TaylorReads != "packed" && o.TaylorReads != "coalesced" {
		return p, fmt.Errorf("file FFT Taylor read mode")
	}
	if o.TaylorSnapshot != "" && o.TaylorSnapshot != "packed" && o.TaylorSnapshot != "union" {
		return p, fmt.Errorf("file FFT Taylor snapshot mode")
	}
	if o.TaylorSnapshot == "union" && o.TaylorReads != "coalesced" {
		return p, fmt.Errorf("union Taylor snapshots require coalesced reads")
	}
	scratch := uint64(0)
	if o.TaylorReads == "coalesced" {
		scratch = min(tile, 1<<20) * o.Width
	}
	if o.TaylorWords > min(tile, uint64(maxLocalTaylorWords)) || (o.TaylorReads == "coalesced" && o.TaylorWords > scratch/o.Width) {
		return p, fmt.Errorf("Taylor batch exceeds admitted tile/staging")
	}
	tileBytes := tile * o.Width
	if tileBytes > math.MaxUint64/4 || 4*tileBytes > o.HostLimit || scratch > o.HostLimit-4*tileBytes {
		return p, fmt.Errorf("file FFT host buffer cap")
	}
	edge := o.TransposeEdge
	if o.InPlace && edge&(edge-1) != 0 {
		return p, fmt.Errorf("in-place transpose edge must be a power of two")
	}
	flags := uint64(0)
	if o.InPlace && rows != columns {
		flags = 2 * columns
	}
	conversion := uint64(0)
	if o.FieldBits != 0 {
		conversion = tileBytes
	}
	if conversion > o.HostLimit-4*tileBytes-scratch || flags > o.HostLimit-4*tileBytes-scratch-conversion {
		return p, fmt.Errorf("file FFT conversion/row flags exceed host cap")
	}
	readAhead := uint64(0)
	if o.VectorReadAhead {
		readAhead = 2 * tileBytes // Second word tile plus private reader byte staging.
	}
	if readAhead > o.HostLimit-4*tileBytes-scratch-conversion-flags {
		return p, fmt.Errorf("file FFT vector read-ahead exceeds host cap")
	}
	resident := min(o.ResidentBytes, n*o.storedWidth())
	if resident != 0 && !o.InPlace {
		return p, fmt.Errorf("resident storage currently requires in-place FFT")
	}
	readBytes := transposeReaderBytes(rows, columns, edge, o.Width, o.FieldBits, o.TransposeReaders)
	if readBytes > o.HostLimit-4*tileBytes-scratch-conversion-flags-readAhead {
		return p, fmt.Errorf("transpose readers exceed host cap")
	}
	baseHost := 4*tileBytes + scratch + flags + conversion + readAhead + readBytes
	if resident > o.HostLimit-baseHost || resident > uint64(^uint(0)>>1) {
		return p, fmt.Errorf("resident extent exceeds host cap")
	}
	forward, err := newFileTransposePlan(rows, columns, o.Width, min(rows, edge), min(columns, edge), 2*tileBytes)
	if err != nil {
		return p, err
	}
	back, err := newFileTransposePlan(columns, rows, o.Width, min(columns, edge), min(rows, edge), 2*tileBytes)
	if err != nil {
		return p, err
	}
	return fileFFTPlan{Options: o, Rows: rows, Columns: columns, TileWords: tile, HostPayloadBytes: baseHost + resident, TaylorScratchBytes: scratch, ResidentBytes: resident, TransposeReadBytes: readBytes, Forward: forward, Backward: back}, nil
}

type fileFFTBackend[Word transposeWord] struct {
	FieldCodec     *fieldWordCodec                            // Nil keeps scalar private five-byte conversion.
	SelectiveClear bool                                       // Experimental file-only padding initialization; false keeps full clear.
	Layout         func([]Word, []Word, uint64, uint64) error // Nil keeps scalar vector packing; no extra buffer.
	Degrees        func(int) ([]uint64, error)
	Vectors        rankVectorApply[Word]
	UnionWindow    rankTaylorApply[Word] // Optional compact snapshot callback;required only by explicit union plans.
	Window         rankTaylorApply[Word]
	Blocks         func([]Word, int, int, bool) error // Required only for explicit FuseLevels>0.
}

// StreamingTransformTime identifies a complete FFT invocation, including any
// resident preload/flush. Non-FFT work remains outside these component clocks.
type StreamingTransformTime struct {
	Phase   string
	Seconds float64
}

// StreamingIOStats counts logical file calls/bytes and phase durations. Packed
// input uses separate counters; durations exclude backend setup. Byte counts
// include serialized payload after optional field conversion, not filesystem metadata.
type StreamingIOStats struct {
	ReadCalls, WriteCalls, ReadBytes, WriteBytes uint64
	Resident                                     *ResidentIOStats         `json:",omitempty"`
	Transforms                                   []StreamingTransformTime `json:",omitempty"`
	Taylor, Rows, Columns, Transpose, Pointwise  time.Duration
}

type fileFFTStats = StreamingIOStats

type wordFile interface {
	io.ReaderAt
	io.WriterAt
}

type fileWordStore[Word transposeWord] struct {
	file  wordFile
	raw   []byte
	width uint64
	stats *fileFFTStats
	codec *fieldWordCodec
}

func (s *fileWordStore[Word]) Read(offset uint64, target []Word) error {
	if offset > math.MaxInt64/s.width {
		return fmt.Errorf("file word read offset")
	}
	return s.readAt(s.file, offset*s.width, target)
}

// readAt uses byte offsets so verified artifact sections need not start on a
// slot-aligned file address. The caller admits addition of the section offset.
func (s *fileWordStore[Word]) readAt(source io.ReaderAt, byteOffset uint64, target []Word) error {
	size := uint64(len(target)) * s.width
	if byteOffset > math.MaxInt64 || size > uint64(len(s.raw)) || size > math.MaxInt64-byteOffset {
		return fmt.Errorf("file word read extent")
	}
	if region, ok := source.(fileRegion); ok && region.native != nil {
		if region.native.width != s.width {
			return fmt.Errorf("native store word width")
		}
		n, err := readNativeWords(region, byteOffset, target, s.raw, s.codec)
		s.stats.ReadCalls++
		s.stats.ReadBytes += storedTransferBytes(source, n)
		return err
	}
	// A compact private region can decode directly into words using the existing
	// staging buffer, avoiding an allocated packed buffer and a native-byte pass.
	if region, ok := source.(fileRegion); ok && region.fieldBits > 32 && s.width == 8 {
		if words, ok := any(target).([]uint64); ok {
			n, err := region.readFieldWordsCodec(words, s.raw, byteOffset, s.codec)
			s.stats.ReadCalls++
			s.stats.ReadBytes += storedTransferBytes(source, n)
			return err
		}
	}
	raw := s.raw[:size]
	n, err := source.ReadAt(raw, int64(byteOffset))
	s.stats.ReadCalls++
	s.stats.ReadBytes += storedTransferBytes(source, n)
	if n != len(raw) || (err != nil && err != io.EOF) {
		if err == nil {
			err = io.ErrUnexpectedEOF
		}
		return err
	}
	decodeFileWords(target, raw, streamingLittleEndian)
	return nil
}
func (s *fileWordStore[Word]) Write(offset uint64, source []Word) error {
	size := uint64(len(source)) * s.width
	if offset > math.MaxInt64/s.width || size > uint64(len(s.raw)) || size > math.MaxInt64-offset*s.width {
		return fmt.Errorf("file word write extent")
	}
	if region, ok := s.file.(fileRegion); ok && region.native != nil {
		if region.native.width != s.width {
			return fmt.Errorf("native store word width")
		}
		n, err := writeNativeWords(region, offset*s.width, source, s.raw, s.codec)
		s.stats.WriteCalls++
		s.stats.WriteBytes += storedTransferBytes(s.file, n)
		return err
	}
	if region, ok := s.file.(fileRegion); ok && region.fieldBits > 32 && s.width == 8 {
		if words, ok := any(source).([]uint64); ok {
			n, err := region.writeFieldWordsCodec(words, s.raw, offset*s.width, s.codec)
			s.stats.WriteCalls++
			s.stats.WriteBytes += storedTransferBytes(s.file, n)
			return err
		}
	}
	raw := encodeFileWords(source, s.raw[:size], streamingLittleEndian)
	n, err := s.file.WriteAt(raw, int64(offset*s.width))
	s.stats.WriteCalls++
	s.stats.WriteBytes += storedTransferBytes(s.file, n)
	if n != len(raw) && err == nil {
		err = io.ErrShortWrite
	}
	return err
}

type fileTaylorStorage[Word transposeWord] struct {
	union          bool
	unionWords     uint64 // Live prefix from the immediately preceding successful local snapshot.
	selectiveClear bool
	store          *fileWordStore[Word]
	apply          rankTaylorApply[Word]
	staging        []Word
}

// File Snapshot overwrites every active input after preparation; errors abort
// before Apply. Only inactive source padding needs zeroing in the candidate.
func (s *fileTaylorStorage[Word]) PrepareSnapshot(p rankTaylorPlan, t taylorTicket, half uint64, snapshot []Word) {
	if s.union {
		// Every compact live word is overwritten;unused tail is never sent.
		s.unionWords = 0
		return
	}
	if s.selectiveClear {
		clearTaylorFilePadding(p, t, half, snapshot)
	} else {
		clear(snapshot)
	}
}

func (s *fileTaylorStorage[Word]) Snapshot(p rankTaylorPlan, t taylorTicket, first, half uint64, snapshot []Word) error {
	if s.union {
		s.unionWords = 0
		used, err := readTaylorUnionSnapshot(p, t, first, half, snapshot, s.store.Read)
		if err == nil {
			s.unionWords = used
		}
		return err
	}
	if s.staging != nil {
		return readCoalescedTaylorSnapshot(p, t, first, half, snapshot, s.staging, s.store.Read)
	}
	return readTaylorSnapshot(p, t, first, half, snapshot, s.store.Read)
}
func (s *fileTaylorStorage[Word]) Send(int, taylorPacket, uint64, uint64, taylorLink[Word]) error {
	return fmt.Errorf("file Taylor is single client")
}
func (s *fileTaylorStorage[Word]) Apply(p rankTaylorPlan, t taylorTicket, offset uint64, snapshot []Word) error {
	if s.union {
		if s.unionWords < t.Count || s.unionWords > uint64(len(snapshot)) {
			return fmt.Errorf("Taylor union missing snapshot")
		}
		snapshot = snapshot[:s.unionWords]
		s.unionWords = 0 // One snapshot authorizes one update;errors cannot replay stale payloads.
	}
	if err := s.apply(snapshot, p.Level, p.Quotient, t.Block, t.First, t.Count); err != nil {
		return err
	}
	return s.store.Write(offset, snapshot[:t.Count])
}

type fileTaylorLink[Word transposeWord] struct{}

func (fileTaylorLink[Word]) Barrier() {}
func (fileTaylorLink[Word]) SendWindow(int, taylorPacket, []Word) error {
	return fmt.Errorf("unexpected file Taylor send")
}
func (fileTaylorLink[Word]) ReceiveWindow(int, taylorPacket, []Word) error {
	return fmt.Errorf("unexpected file Taylor receive")
}

// applyFileFFT consumes two private work files. Input/output canonical row order
// is always in first; second is reusable transpose scratch (empty for InPlace).
// They must be distinct
// regular files, never reusable code artifacts. Errors leave work partial; no
// publication or restart claim. Final file sync is the caller's responsibility.
// This shares Taylor/pass and separable stage order with resident/distributed
// paths. Arithmetic selection is explicit in the callbacks; no fallback occurs.
func applyFileFFT[Word transposeWord](p fileFFTPlan, first, second *os.File, inverse bool, backend fileFFTBackend[Word], notice func(string, uint64, uint64)) (fileFFTStats, error) {
	return applyFileFFTWithRows(p, first, second, inverse, backend, notice, true)
}

// Omitting the canonical row pass is internal to a composed spectrum product:
// its tile operator must supply the forward/inverse rows at that same boundary.
// Such intermediate files are not completed FFT outputs or reusable artifacts.
func applyFileFFTWithRows[Word transposeWord](p fileFFTPlan, first, second *os.File, inverse bool, backend fileFFTBackend[Word], notice func(string, uint64, uint64), rows bool) (fileFFTStats, error) {
	var stats fileFFTStats
	checked, err := newFileFFTPlan(p.Options)
	var zero Word
	width := uint64(8)
	if _, ok := any(zero).(uint32); ok {
		width = 4
	}
	if err != nil || p != checked || width != p.Options.Width || first == nil || second == nil || backend.Degrees == nil || backend.Vectors == nil || backend.Window == nil || (p.Options.FuseLevels > 0 && backend.Blocks == nil) || (p.Options.TaylorSnapshot == "union" && backend.UnionWindow == nil) {
		return stats, fmt.Errorf("file FFT plan/width/callbacks")
	}
	a, err := first.Stat()
	if err != nil {
		return stats, err
	}
	b, err := second.Stat()
	if err != nil {
		return stats, err
	}
	if !a.Mode().IsRegular() || !b.Mode().IsRegular() || os.SameFile(a, b) || a.Size() != int64(p.Options.Elements*p.Options.storedWidth()) {
		return stats, fmt.Errorf("file FFT work files/extent/alias")
	}
	if _, err = fileFFTDegrees(p, backend); err != nil {
		return stats, err
	}
	scratchBytes := p.Options.Elements * p.Options.storedWidth()
	if p.Options.InPlace {
		scratchBytes = 0
	}
	if err = second.Truncate(int64(scratchBytes)); err != nil {
		return stats, err
	}
	input, e := newFieldRegion(first, 0, p.Options.Elements*width, p.Options.FieldBits)
	if e != nil {
		return stats, e
	}
	scratch := input
	if !p.Options.InPlace {
		scratch, e = newFieldRegion(second, 0, p.Options.Elements*width, p.Options.FieldBits)
	}
	if e != nil {
		return stats, e
	}
	return applyFileFFTRegionsWithRows(p, input, scratch, inverse, backend, notice, rows)
}

// applyFileFFTRegions shares the same transform body with whole-file execution.
// It checks disjoint extents (or the identical region for explicit InPlace),
// never truncates an owning file, and preserves bytes
// outside both admitted regions. Prefix siblings therefore survive scratch use.
func applyFileFFTRegions[Word transposeWord](p fileFFTPlan, first, second fileRegion, inverse bool, backend fileFFTBackend[Word], notice func(string, uint64, uint64)) (fileFFTStats, error) {
	return applyFileFFTRegionsWithRows(p, first, second, inverse, backend, notice, true)
}

func applyFileFFTRegionsWithRows[Word transposeWord](p fileFFTPlan, first, second fileRegion, inverse bool, backend fileFFTBackend[Word], notice func(string, uint64, uint64), rows bool) (stats fileFFTStats, err error) {
	checked, err := newFileFFTPlan(p.Options)
	width := uint64(8)
	var zero Word
	if _, ok := any(zero).(uint32); ok {
		width = 4
	}
	if err != nil || p != checked || width != p.Options.Width || first.bytes != p.Options.Elements*width || second.bytes != first.bytes || first.fieldBits != p.Options.FieldBits || second.fieldBits != p.Options.FieldBits || backend.Degrees == nil || backend.Vectors == nil || backend.Window == nil || (p.Options.FuseLevels > 0 && backend.Blocks == nil) || (p.Options.TaylorSnapshot == "union" && backend.UnionWindow == nil) {
		return stats, fmt.Errorf("file FFT region plan/callback/width")
	}
	if p.Options.InPlace {
		if first != second {
			return stats, fmt.Errorf("in-place FFT requires identical region")
		}
		err = validateFileRegion(first)
	} else {
		err = checkFileRegions(first, second)
	}
	if err != nil {
		return stats, err
	}
	degrees, err := fileFFTDegrees(p, backend)
	if err != nil {
		return stats, err
	}
	if p.ResidentBytes != 0 {
		if first.resident != nil || second.resident != nil {
			return stats, fmt.Errorf("nested resident FFT scope")
		}
		resident, e := newResidentExtent(first.file, first.offset, first.storedBytes(first.bytes), p.ResidentBytes, notice)
		if e != nil {
			return stats, e
		}
		first.resident = resident
		second = first
		defer func() {
			flushError := resident.flush(notice)
			view := resident.snapshot()
			stats.Resident = &view
			if err == nil {
				err = flushError
			} else if flushError != nil {
				err = errors.Join(err, flushError)
			}
		}()
	}
	values := make([]Word, p.TileWords)
	store := fileWordStore[Word]{file: first, raw: make([]byte, p.TileWords*width), width: width, stats: &stats, codec: backend.FieldCodec}
	notify := func(phase string, done, total uint64) {
		if notice != nil {
			notice(phase, done, total)
		}
	}
	taylor := func() error {
		began := time.Now()
		defer func() { stats.Taylor += time.Since(began) }()
		var staging []Word
		if p.TaylorScratchBytes != 0 {
			staging = make([]Word, p.TaylorScratchBytes/width)
		}
		base := rankTaylorPlan{Operation: 1, Domain: p.Options.Elements, Columns: p.Columns, Capacity: p.taylorCapacity(), Rank: 0, Ranks: 1}
		return rankTaylorConversion(base, inverse, func(level int) ([]uint64, error) { return degrees[level], nil }, func(pass rankTaylorPlan, progress func(string, uint64, uint64)) error {
			fused := p.Options.FuseLevels
			if pass.Level < fused {
				trigger := pass.Level == fused-1 && pass.Quotient
				if inverse {
					trigger = pass.Level == 0 && !pass.Quotient
				}
				if !trigger {
					return nil
				}
				block := p.Columns << uint(fused)
				batch := (p.TileWords / block) * block
				notify("file-Taylor-fused", 0, p.Options.Elements)
				for offset := uint64(0); offset < p.Options.Elements; {
					take := min(batch, p.Options.Elements-offset)
					data := values[:take]
					if e := store.update(offset, data, func(tile []Word) error {
						return backend.Blocks(tile, 0, fused, inverse)
					}); e != nil {
						return e
					}
					offset += take
					notify("file-Taylor-fused", offset, p.Options.Elements)
				}
				return nil
			}
			apply := backend.Window
			union := p.Options.TaylorSnapshot == "union"
			if union {
				apply = backend.UnionWindow
			}
			return rankTaylorStoredPass(pass, values, &fileTaylorStorage[Word]{union: union, store: &store, apply: apply, staging: staging, selectiveClear: backend.SelectiveClear}, fileTaylorLink[Word]{}, progress)
		}, notice)
	}
	vectors := func(file fileRegion, columns bool) error {
		began := time.Now()
		defer func() {
			if columns {
				stats.Columns += time.Since(began)
			} else {
				stats.Rows += time.Since(began)
			}
		}()
		store.file = file
		defer func() { store.file = first }()
		length, total := p.Columns, p.Rows
		phase := "file-rows"
		if columns {
			length, total = p.Rows, p.Columns
			phase = "file-columns"
		}
		notify(phase, 0, total)
		return fileVectorBatches(&store, values, length, total, columns, inverse, backend, p.Options.VectorReadAhead, p.vectorCapacity(),
			func(done uint64) { notify(phase, done, total) })
	}
	transpose := func(plan fileTransposePlan, source, destination fileRegion, phase string) error {
		began := time.Now()
		defer func() { stats.Transpose += time.Since(began) }()
		var current fileTransposeStats
		var e error
		progress := func(done, total uint64) { notify(phase, done, total) }
		if p.Options.InPlace {
			current, e = transposeFileInPlaceReaders(plan, source, progress, false, p.Options.TransposeReaders)
		} else {
			current, e = transposeWordFile(plan, source, destination, progress)
		}
		stats.ReadCalls += current.ReadCalls
		stats.WriteCalls += current.WriteCalls
		stats.ReadBytes += current.ReadBytes
		stats.WriteBytes += current.WriteBytes
		return e
	}
	err = rankAdditiveSchedule(inverse, taylor, func() error {
		return rankSeparableSchedule(inverse, func() error {
			if !rows {
				return nil
			}
			return vectors(first, false)
		},
			func() error { return transpose(p.Forward, first, second, "file-transpose-columns") },
			func() error { return vectors(second, true) },
			func() error { return transpose(p.Backward, second, first, "file-transpose-rows") })
	})
	return stats, err
}

// Explicit larger packed snapshots reuse the already admitted tile. Zero keeps
// the validated one-million-word limit. Coalesced reads also need staging: keep
// their capacity within the separately planned scratch, without adding buffers.
func (p fileFFTPlan) taylorCapacity() uint64 {
	limit := p.Options.TaylorWords
	if limit == 0 {
		limit = 1 << 20
	}
	capacity := min(p.TileWords, limit)
	if p.Options.TaylorReads == "coalesced" {
		capacity = min(capacity, p.TaylorScratchBytes/p.Options.Width)
	}
	return capacity
}

// Metadata is small and rechecked for whole-file and region callers before
// either can mutate private scratch. It never loads a domain payload.
func fileFFTDegrees[Word transposeWord](p fileFFTPlan, backend fileFFTBackend[Word]) ([][]uint64, error) {
	levels := bits.Len64(p.Rows) - 1
	degrees := make([][]uint64, levels)
	for level := range degrees {
		terms, e := backend.Degrees(level)
		if e != nil {
			return nil, e
		}
		probe := rankTaylorPlan{Operation: 1, Domain: p.Options.Elements, Columns: p.Columns, Capacity: p.taylorCapacity(), Rank: 0, Ranks: 1, Level: level, Degrees: terms}
		if _, _, _, _, e = probe.validate(); e != nil {
			return nil, e
		}
		degrees[level] = append([]uint64(nil), terms...)
	}
	return degrees, nil
}

// Storage/fusion tiles may grow without enlarging the vector packing working set.
func (p fileFFTPlan) vectorCapacity() uint64 {
	if p.Options.VectorWords != 0 {
		return p.Options.VectorWords
	}
	return p.TileWords
}
