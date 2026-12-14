package liftrs

import (
	"fmt"
	"io"
	"math"
	"os"
)

// fileSpectrumProductStats keeps the experimental boundary clock explicit.
// Product.Pointwise includes both row callbacks when FuseRows is selected; it
// must then be labeled rows/product, not compared to plain pointwise arithmetic.
type fileSpectrumProductStats struct{ Forward, Product, Inverse fileFFTStats }

// fileSpectrumProduct composes forward FFT, immutable canonical-spectrum
// multiplication and inverse FFT. Explicit fuseRows
// moves the final forward and first inverse row passes inside the product tile:
// read left/right, forward rows, multiply, inverse rows, write left once.
// This saves 2*N stored reads and writes with unchanged arithmetic/transfers.
// Product payload grows from three to four native tiles (five for compact fields),
// matching the already admitted FFT peak; heap retention still needs measurement.
// It is an internal prototype; existing client encoding retains its old path.
// Source provenance/immutability belongs upstream. All regular-file, alias,
// region and short-I/O guards remain in the shared FFT/product implementations.
// Errors leave private work partial and must never publish an encoded result.
func fileSpectrumProduct[Word transposeWord](p fileFFTPlan, work, scratch *os.File, source io.ReaderAt, sectionOffset uint64, backend fileFFTBackend[Word], product func([]Word, []Word) error, notice func(string, uint64, uint64), fuseRows bool) (stats fileSpectrumProductStats, err error) {
	checked, err := newFileFFTPlan(p.Options)
	if err != nil || checked != p || product == nil || source == nil || work == nil || scratch == nil || sectionOffset > math.MaxInt64-p.Options.Elements*p.Options.Width {
		return stats, fmt.Errorf("spectrum product plan/source/callback")
	}
	if file, ok := source.(*os.File); ok {
		a, e := work.Stat()
		if e != nil {
			return stats, e
		}
		b, e := file.Stat()
		if e != nil {
			return stats, e
		}
		if os.SameFile(a, b) || b.Size() < int64(sectionOffset+p.Options.Elements*p.Options.Width) {
			return stats, fmt.Errorf("spectrum product source alias/truncation")
		}
	}
	phase := func(name string) func(string, uint64, uint64) {
		return func(stage string, done, total uint64) {
			if notice != nil {
				notice(name+"-"+stage, done, total)
			}
		}
	}
	forwardName, inverseName, productName := "forward", "inverse", "pointwise"
	if fuseRows {
		forwardName, inverseName, productName = "forward-interior", "inverse-interior", "fused-rows-product"
	}
	stats.Forward, err = applyFileFFTWithRows(p, work, scratch, false, backend, phase(forwardName), !fuseRows)
	if err != nil {
		return stats, err
	}
	apply := product
	if fuseRows {
		// pointwise visits disjoint row-aligned tiles in increasing order. Advance
		// only after all three callbacks succeed, preserving each global row origin.
		var offset uint64
		apply = func(left, right []Word) error {
			count := uint64(len(left))
			rows := func(inverse bool) error {
				return rankVectorRowsLayout(left, offset/p.Columns, count/p.Columns, p.Columns, p.vectorCapacity(), false, inverse, backend.Vectors, backend.Layout, nil)
			}
			if e := rows(false); e != nil {
				return e
			}
			if e := product(left, right); e != nil {
				return e
			}
			if e := rows(true); e != nil {
				return e
			}
			offset += count
			return nil
		}
	}
	stats.Product, err = filePointwise(work, source, sectionOffset, p.Options.Elements, p.TileWords, p.Options.HostLimit, apply, func(done, total uint64) {
		if notice != nil {
			notice(productName, done, total)
		}
	}, p.Options.FieldBits)
	if err != nil {
		return stats, err
	}
	stats.Inverse, err = applyFileFFTWithRows(p, work, scratch, true, backend, phase(inverseName), !fuseRows)
	return stats, err
}
