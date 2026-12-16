package liftrs

import (
	"encoding/binary"
	"fmt"
	"io"
	"math/bits"
	"os"
	"time"
)

// filePrefixProduct computes H=(P*M) mod X^K in the first work file and promotes
// it to a zero-padded full-domain coefficient array. Both P and message are
// streamed base-field uint32 slots (a packedMessageReader can decode the message).
// Transport adapters and verified code provenance belong upstream. P[0] must be1. P's coefficientK
// does not affect H and is not read. No full-size host or third work file exists.
// First file holds P and M in disjoint prefix regions; second is reusable scratch.
// Existing files must be private/different regular stores. On failure retain them
// as partial work, never publish H or imply a valid restart checkpoint.
func filePrefixProduct[Word transposeWord](prefix fileFFTPlan, fullElements, k uint64, s int, first, second *os.File, pSource, message io.ReaderAt, backend fileFFTBackend[Word], product func([]Word, []Word) error, notice func(string, uint64, uint64)) (fileFFTStats, error) {
	return filePrefixProductWorkspace(prefix, fullElements, k, s, first, second, pSource, message, backend, product, notice, nil)
}

func filePrefixProductWorkspace[Word transposeWord](prefix fileFFTPlan, fullElements, k uint64, s int, first, second *os.File, pSource, message io.ReaderAt, backend fileFFTBackend[Word], product func([]Word, []Word) error, notice func(string, uint64, uint64), workspace *coefficientWorkspace) (fileFFTStats, error) {
	var stats fileFFTStats
	width := prefix.Options.Width
	storedWidth := prefix.Options.storedWidth()
	l := prefix.Options.Elements
	var zero Word
	storageWidth := uint64(8)
	if _, ok := any(zero).(uint32); ok {
		storageWidth = 4
	}
	expectedWidth := uint64(4)
	if s > 16 {
		expectedWidth = 8
	}
	expected := uint64(0)
	if k > 1 && k <= 1<<39 {
		expected = uint64(1) << uint(bits.Len64(2*k-2))
	}
	if k < 2 || expected != l || fullElements < 2*l || fullElements > 1<<40 || fullElements&(fullElements-1) != 0 || s < 2 || s > 20 || fullElements > uint64(1)<<uint(2*s) || width != expectedWidth || storageWidth != width || (prefix.Options.FieldBits != 0 && prefix.Options.FieldBits != 2*s) || first == nil || second == nil || pSource == nil || message == nil || product == nil || backend.Degrees == nil || backend.Vectors == nil || backend.Window == nil || (prefix.Options.FuseLevels > 0 && backend.Blocks == nil) {
		return stats, fmt.Errorf("prefix count/domain/source/backend/width")
	}
	checked, err := newFileFFTPlan(prefix.Options)
	if err != nil || checked != prefix {
		return stats, fmt.Errorf("prefix FFT plan")
	}
	a, err := first.Stat()
	if err != nil {
		return stats, err
	}
	b, err := second.Stat()
	if err != nil {
		return stats, err
	}
	if !a.Mode().IsRegular() || !b.Mode().IsRegular() || os.SameFile(a, b) {
		return stats, fmt.Errorf("prefix work files/alias")
	}
	for _, source := range []io.ReaderAt{pSource, message} {
		file, _ := source.(*os.File)
		required := k * 4
		if packed, ok := source.(*packedMessageReader); ok {
			if packed == nil || (packed.file == nil && packed.source == nil) || packed.bits != s || packed.elements != k {
				return stats, fmt.Errorf("packed message differs from code")
			}
			// A range-backed message has no inode to inspect; its upstream
			// adapter owns digest checks and source/work separation. Local
			// messages retain the file alias/extent checks below.
			file, required = packed.file, packed.packedBytes
		}
		if file != nil {
			info, e := file.Stat()
			if e != nil {
				return stats, e
			}
			if os.SameFile(a, info) || os.SameFile(b, info) || info.Size() < int64(required) {
				return stats, fmt.Errorf("prefix source alias/truncation")
			}
		}
	}
	if _, err = fileFFTDegrees(prefix, backend); err != nil {
		return stats, err
	}
	if err = first.Truncate(int64(fullElements * storedWidth)); err != nil {
		return stats, err
	}
	scratchBytes := fullElements * storedWidth
	if prefix.Options.InPlace {
		scratchBytes = 0
	}
	if err = second.Truncate(int64(scratchBytes)); err != nil {
		return stats, err
	}
	if err = workspace.prepare(first, fullElements*storedWidth); err != nil {
		return stats, err
	}
	left, err := newFieldRegion(first, 0, l*width, prefix.Options.FieldBits)
	if err != nil {
		return stats, err
	}
	right, err := newFieldRegion(first, l*storedWidth, l*width, prefix.Options.FieldBits)
	if err != nil {
		return stats, err
	}
	scratch := left
	if !prefix.Options.InPlace {
		scratch, err = newFieldRegion(second, 0, l*width, prefix.Options.FieldBits)
	}
	if err != nil {
		return stats, err
	}
	left, right = workspace.bind(left), workspace.bind(right)
	if prefix.Options.InPlace {
		scratch = left
	}
	if err = checkFileRegions(left, right); err != nil {
		return stats, err
	}
	values := make([]Word, prefix.TileWords)
	store := fileWordStore[Word]{file: left, raw: make([]byte, prefix.TileWords*width), width: width, stats: &stats}
	input := make([]byte, prefix.TileWords*4) // At most a third tile, dead before FFTs.
	notify := func(phase string, done, total uint64) {
		if notice != nil {
			notice(phase, done, total)
		}
	}
	prepare := func(region fileRegion, source io.ReaderAt, phase string, normalized bool) error {
		store.file = region
		notify(phase, 0, l)
		for offset := uint64(0); offset < l; {
			take := min(prefix.TileWords, l-offset)
			data := values[:take]
			clear(data)
			count := uint64(0)
			if offset < k {
				count = min(take, k-offset)
			}
			if count > 0 {
				raw := input[:count*4]
				n, e := source.ReadAt(raw, int64(offset*4))
				stats.ReadCalls++
				stats.ReadBytes += uint64(n)
				if n != len(raw) || (e != nil && e != io.EOF) {
					if e == nil {
						e = io.ErrUnexpectedEOF
					}
					return e
				}
				for j := uint64(0); j < count; j++ {
					v := binary.LittleEndian.Uint32(raw[j*4:])
					if uint64(v) >= uint64(1)<<uint(s) {
						return fmt.Errorf("prefix base-field input")
					}
					if normalized && offset+j == 0 && v != 1 {
						return fmt.Errorf("prefix P normalization")
					}
					data[j] = Word(v)
				}
			}
			if e := store.Write(offset, data); e != nil {
				return e
			}
			offset += take
			notify(phase, offset, l)
		}
		return nil
	}
	if err = prepare(left, pSource, "prefix-P-prepare", true); err != nil {
		return stats, err
	}
	if err = prepare(right, message, "prefix-message-prepare", false); err != nil {
		return stats, err
	}
	// Allow preparation buffers to die before FFT storage allocation. Runtime heap
	// retention is extra to the phase payload ledger and remains process-guarded.
	values, input = nil, nil
	store.raw = nil
	run := func(region fileRegion, inverse bool, phase string) error {
		temporary := scratch
		if prefix.Options.InPlace {
			temporary = region
		}
		return recordFileFFT(&stats, phase, func() (fileFFTStats, error) {
			return applyFileFFTRegions(prefix, region, temporary, inverse, backend, func(stage string, done, total uint64) { notify(phase+"-"+stage, done, total) })
		})
	}
	if err = run(left, false, "prefix-P-forward"); err != nil {
		return stats, err
	}
	if err = run(right, false, "prefix-message-forward"); err != nil {
		return stats, err
	}
	point, err := pointwiseFileRegion(left, right, 0, l, min(prefix.TileWords, l), prefix.Options.HostLimit, product, func(done, total uint64) { notify("prefix-product", done, total) })
	addFileFFTStats(&stats, point)
	if err != nil {
		return stats, err
	}
	if err = run(left, true, "prefix-inverse"); err != nil {
		return stats, err
	}
	// Retain only K base-field coefficients; overwrite the sibling operand/dead
	// prefix tail, then the remaining full-domain tail, with bounded zero writes.
	promoted, err := newFieldRegion(first, 0, fullElements*width, prefix.Options.FieldBits)
	if err != nil {
		return stats, err
	}
	promoted = workspace.bind(promoted)
	values = make([]Word, prefix.TileWords)
	store = fileWordStore[Word]{file: promoted, raw: make([]byte, prefix.TileWords*width), width: width, stats: &stats}
	notify("prefix-promote", 0, fullElements)
	for offset := uint64(0); offset < fullElements; {
		take := min(prefix.TileWords, fullElements-offset)
		data := values[:take]
		clear(data)
		keep := uint64(0)
		if offset < k {
			keep = min(take, k-offset)
		}
		if keep > 0 {
			if err = store.Read(offset, data[:keep]); err != nil {
				return stats, err
			}
			for _, v := range data[:keep] {
				if uint64(v) >= uint64(1)<<uint(s) {
					return stats, fmt.Errorf("prefix product escaped base field")
				}
			}
		}
		if err = store.Write(offset, data); err != nil {
			return stats, err
		}
		offset += take
		notify("prefix-promote", offset, fullElements)
	}
	return stats, nil
}

// One shared component boundary for prefix/full transforms, including deferred
// resident flush. Preserve failed-call timing and normal numerical error identity.
func recordFileFFT(total *fileFFTStats, phase string, run func() (fileFFTStats, error)) error {
	started := time.Now()
	current, err := run()
	seconds := time.Since(started).Seconds()
	addFileFFTStats(total, current)
	total.Transforms = append(total.Transforms, StreamingTransformTime{Phase: phase, Seconds: seconds})
	return err
}

func addFileFFTStats(total *fileFFTStats, current fileFFTStats) {
	total.Transforms = append(total.Transforms, current.Transforms...)
	if current.Resident != nil {
		if total.Resident == nil {
			total.Resident = &ResidentIOStats{}
		}
		a, b := total.Resident, current.Resident
		a.ResidentBytes = max(a.ResidentBytes, b.ResidentBytes)
		a.ReadCalls += b.ReadCalls
		a.ReadBytes += b.ReadBytes
		a.WriteCalls += b.WriteCalls
		a.WriteBytes += b.WriteBytes
		a.BorrowedCalls += b.BorrowedCalls
		a.BorrowedValues += b.BorrowedValues
		a.CachedReadBytes += b.CachedReadBytes
		a.CachedWriteBytes += b.CachedWriteBytes
		a.LoadBytes += b.LoadBytes
		a.FlushBytes += b.FlushBytes
		a.Load += b.Load
		a.Flush += b.Flush
	}

	total.ReadCalls += current.ReadCalls
	total.WriteCalls += current.WriteCalls
	total.ReadBytes += current.ReadBytes
	total.WriteBytes += current.WriteBytes
	total.Taylor += current.Taylor
	total.Rows += current.Rows
	total.Columns += current.Columns
	total.Transpose += current.Transpose
	total.Pointwise += current.Pointwise
}
