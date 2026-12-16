package liftrs

import (
	"fmt"
	"os"
)

// coefficientWorkspace owns one cache for private coefficient storage. Prefix
// operands are disjoint views of this same physical file; promotion changes the
// view, not the allocation. Preparation writes both prefix operands before any
// read, then promotion writes the entire remaining tail before the full FFT.
// This write-before-read invariant permits zero initial backing-file loads.
// Output ordering starts only after finish has flushed the final coefficients.
type coefficientWorkspace struct {
	capacity uint64
	resident *residentExtent
}

func (w *coefficientWorkspace) prepare(file *os.File, bytes uint64) error {
	if w == nil || w.capacity == 0 {
		return nil
	}
	if w.resident != nil {
		return fmt.Errorf("coefficient workspace already initialized")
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
	}
	return region
}

// finish also runs on numerical failure. A failed flush must remain an error;
// the private file is diagnostic partial work, never a valid restart checkpoint.
func (w *coefficientWorkspace) finish(stats *fileFFTStats, notice func(string, uint64, uint64)) error {
	if w == nil || w.resident == nil {
		return nil
	}
	err := w.resident.flush(notice)
	view := w.resident.snapshot()
	addFileFFTStats(stats, fileFFTStats{Resident: &view})
	return err
}
