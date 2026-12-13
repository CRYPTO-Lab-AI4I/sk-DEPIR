package liftrs

import (
	"fmt"
	"io"
	"math"
	"os"
	"time"
)

// filePointwise multiplies a mutable work file by an exact read-only canonical
// spectrum section. The section must already have verified provenance/checksums
// and field identifiers; this helper checks extents only, never authenticity.
// Source may be remote ReaderAt, but backing must not alias mutable work. Real
// file aliases/truncation are checked before writes. Other adapters must enforce
// immutability/disjoint backing. Final fsync/publication belongs to the caller.
// Three native tiles (two values, one serialized) are explicit; a byte field
// view additionally admits one conversion tile. Backend buffers,
// runtime, source caches/queues and OS cache are additional admission costs.
// Errors leave private work partial and must never publish an encoded result.
func filePointwise[Word transposeWord](work *os.File, source io.ReaderAt, sectionOffset, elements, tileWords, hostLimit uint64, apply func([]Word, []Word) error, notice func(uint64, uint64), fieldBits ...int) (stats fileFFTStats, err error) {
	var zero Word
	width := uint64(8)
	if _, ok := any(zero).(uint32); ok {
		width = 4
	}
	if work == nil || source == nil || apply == nil || elements == 0 || elements > math.MaxInt64/width || tileWords == 0 || tileWords > elements || tileWords > uint64(^uint(0)>>1)/width || tileWords > hostLimit/3/width || sectionOffset > math.MaxInt64-elements*width {
		return stats, fmt.Errorf("file pointwise extent/offset/buffer cap/callback")
	}
	bits := 0
	if len(fieldBits) > 0 {
		bits = fieldBits[0]
	}
	stored := width
	if bits != 0 {
		layout, e := newFieldByteLayout(bits)
		if e != nil || layout.native != width {
			return stats, fmt.Errorf("file product field storage")
		}
		stored = layout.stored
	}
	info, err := work.Stat()
	if err != nil {
		return stats, err
	}
	if !info.Mode().IsRegular() || info.Size() != int64(elements*stored) {
		return stats, fmt.Errorf("file pointwise work extent")
	}
	if file, ok := source.(*os.File); ok {
		other, e := file.Stat()
		if e != nil {
			return stats, e
		}
		if os.SameFile(info, other) || other.Size() < int64(sectionOffset+elements*width) {
			return stats, fmt.Errorf("file pointwise source alias/truncation")
		}
	}

	region, e := newFieldRegion(work, 0, elements*width, bits)
	if e != nil {
		return stats, e
	}
	return pointwiseFileRegion(region, source, sectionOffset, elements, tileWords, hostLimit, apply, notice)
}

func pointwiseFileRegion[Word transposeWord](work fileRegion, source io.ReaderAt, sectionOffset, elements, tileWords, hostLimit uint64, apply func([]Word, []Word) error, notice func(uint64, uint64)) (stats fileFFTStats, err error) {
	var zero Word
	width := uint64(8)
	if _, ok := any(zero).(uint32); ok {
		width = 4
	}
	if work.fieldBits != 0 {
		layout, e := newFieldByteLayout(work.fieldBits)
		if e != nil || layout.native != width {
			return stats, fmt.Errorf("product field view/native width")
		}
	}
	if source == nil || apply == nil || elements == 0 || elements > math.MaxInt64/width || tileWords == 0 || tileWords > elements || tileWords > uint64(^uint(0)>>1)/width || tileWords > hostLimit/3/width || sectionOffset > math.MaxInt64-elements*width || work.bytes != elements*width {
		return stats, fmt.Errorf("file product region extent/cap")
	}
	e := validateFileRegion(work)
	if e != nil {
		return stats, fmt.Errorf("file product region backing")
	}
	packedSource := false
	if r, ok := source.(fileRegion); ok {
		packedSource = r.fieldBits != 0
	}
	if (work.fieldBits != 0 || packedSource) && tileWords > hostLimit/4/width {
		return stats, fmt.Errorf("field product conversion cap")
	}
	if region, ok := source.(fileRegion); ok {
		if region.fieldBits != 0 {
			layout, e := newFieldByteLayout(region.fieldBits)
			if e != nil || layout.native != width {
				return stats, fmt.Errorf("product source view/native width")
			}
		}
		if sectionOffset > region.bytes || elements*width > region.bytes-sectionOffset {
			return stats, fmt.Errorf("file product source region extent")
		}
		if region.fieldBits != 0 && sectionOffset%width != 0 {
			return stats, fmt.Errorf("field product source alignment")
		}
		region.offset += region.storedBytes(sectionOffset)
		region.bytes = elements * width
		if e = checkFileRegions(work, region); e != nil {
			return stats, e
		}
	}
	began := time.Now()
	defer func() { stats.Pointwise = time.Since(began) }()
	left, right := make([]Word, tileWords), make([]Word, tileWords)
	store := fileWordStore[Word]{file: work, raw: make([]byte, tileWords*width), width: width, stats: &stats}
	if notice != nil {
		notice(0, elements)
	}
	for first := uint64(0); first < elements; {
		take := min(tileWords, elements-first)
		if err = store.Read(first, left[:take]); err != nil {
			return stats, err
		}
		if err = store.readAt(source, sectionOffset+first*width, right[:take]); err != nil {
			return stats, err
		}
		if err = apply(left[:take], right[:take]); err != nil {
			return stats, err
		}
		if err = store.Write(first, left[:take]); err != nil {
			return stats, err
		}
		first += take
		if notice != nil {
			notice(first, elements)
		}
	}
	return stats, nil
}
