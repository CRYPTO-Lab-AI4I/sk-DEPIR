package liftrs

import (
	"fmt"
	"os"
)

// coefficientMemory specifies private RAM capacity and its value representation.
type coefficientMemory struct {
	borrow bool
	bytes  uint64
	format string
}

// coefficientWorkspace owns one cache for private coefficient storage. Prefix
// operands are disjoint views of this same physical file; promotion changes the
// view, not the allocation. Preparation writes both prefix operands before any
// read, then promotion writes the entire remaining tail before the full FFT.
// This write-before-read invariant permits zero initial backing-file loads.
// Output ordering starts only after finish has flushed the final coefficients.
type coefficientWorkspace struct {
	// The full executor owns this codec until finish returns; nil retains Go conversion.
	codec      *fieldWordCodec
	borrow     bool
	format     string
	width      uint64
	fieldBits  int
	flushWords uint64
	native     *nativeWorkspace
	capacity   uint64
	resident   *residentExtent
}

func (w *coefficientWorkspace) prepare(file *os.File, bytes uint64) error {
	if w == nil || w.capacity == 0 {
		return nil
	}
	if w.resident != nil || w.native != nil {
		return fmt.Errorf("coefficient workspace already initialized")
	}
	if w.format == "native" {
		r, err := newNativeWorkspace(file, bytes, w.capacity, w.width, w.fieldBits, w.flushWords)
		if err != nil {
			return err
		}
		r.borrow = w.borrow
		w.native = r
		return nil
	}
	r, err := allocateResidentExtent(file, 0, bytes, w.capacity)
	if err != nil {
		return err
	}
	w.resident = r
	return nil
}

func (w *coefficientWorkspace) bind(region fileRegion) fileRegion {
	if w != nil {
		region.resident = w.resident
		region.native = w.native
	}
	return region
}

// finish also runs on numerical failure. A failed flush must remain an error;
// the private file is diagnostic partial work, never a valid restart checkpoint.
func (w *coefficientWorkspace) finish(stats *fileFFTStats, notice func(string, uint64, uint64)) error {
	if w == nil || (w.resident == nil && w.native == nil) {
		return nil
	}
	if w.native != nil {
		err := w.native.finish(w.codec, notice)
		view := w.native.snapshot()
		addFileFFTStats(stats, fileFFTStats{Resident: &view})
		return err
	}
	err := w.resident.flush(notice)
	view := w.resident.snapshot()
	addFileFFTStats(stats, fileFFTStats{Resident: &view})
	return err
}
