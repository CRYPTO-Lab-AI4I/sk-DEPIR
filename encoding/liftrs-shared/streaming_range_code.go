package liftrs

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

// StreamingCodeRanges borrows digest-checked preprocessing ranges. Its trusted
// manifest must be generated from verified preprocessing; checksums do not prove
// polynomial identities. Field values are checked on use, without a full download.
type StreamingCodeRanges struct {
	source *StreamingRangeReader
	header ScalingCodeHeader
}

// OpenStreamingCodeRanges validates the canonical header, resource limits and P's
// constant through verified chunks. Only accessed chunks are fetched; it does not
// scan the whole artifact or establish a polynomial identity. Caller retains source.
func OpenStreamingCodeRanges(source *StreamingRangeReader, limits ScalingCodeLimits) (*StreamingCodeRanges, error) {
	if source == nil {
		return nil, fmt.Errorf("nil code range source")
	}
	h, err := ReadScalingCodeHeader(io.NewSectionReader(source, 0, int64(source.size)))
	if err != nil {
		return nil, err
	}
	if err = scalingCodeAdmission(h, limits, false); err != nil {
		return nil, err
	}
	if h.Bytes != source.size {
		return nil, fmt.Errorf("code range extent")
	}
	var first [4]byte
	if _, err = source.ReadAt(first[:], int64(h.POffset)); err != nil {
		return nil, err
	}
	if binary.LittleEndian.Uint32(first[:]) != 1 {
		return nil, fmt.Errorf("invalid P constant")
	}
	return &StreamingCodeRanges{source: source, header: h}, nil
}

// Header returns immutable checked metadata, not resident code arrays.
func (c *StreamingCodeRanges) Header() ScalingCodeHeader { return c.header }

func (c *StreamingCodeRanges) useSections(a, b *os.File, run func(ScalingCodeHeader, io.ReaderAt, io.ReaderAt) error) error {
	if c == nil || c.source == nil || a == nil || b == nil || run == nil {
		return fmt.Errorf("range code/private files/callback")
	}
	ai, err := a.Stat()
	if err != nil {
		return err
	}
	bi, err := b.Stat()
	if err != nil {
		return err
	}
	if !ai.Mode().IsRegular() || !bi.Mode().IsRegular() || os.SameFile(ai, bi) {
		return fmt.Errorf("distinct regular private files required")
	}
	// Generic transports cannot expose local inode aliases. Callers must keep the
	// source disjoint from work; chunk digests still reject any changed input bytes.
	h := c.header
	return run(h, checkedCodeRange{io.NewSectionReader(c.source, int64(h.POffset), int64(4*(h.K+1))), 4, h.Spec.FieldDegree}, checkedCodeRange{io.NewSectionReader(c.source, int64(h.SpectrumOffset), int64(h.N*uint64(h.ExtensionBytes))), uint64(h.ExtensionBytes), 2 * h.Spec.FieldDegree})
}

type checkedCodeRange struct {
	source io.ReaderAt
	width  uint64
	bits   int
}

func (r checkedCodeRange) ReadAt(data []byte, offset int64) (int, error) {
	if offset < 0 || uint64(offset)%r.width != 0 || uint64(len(data))%r.width != 0 {
		return 0, fmt.Errorf("code range field alignment")
	}
	n, err := r.source.ReadAt(data, offset)
	if err != nil {
		return n, err
	}
	limit := uint64(1) << uint(r.bits)
	for i := uint64(0); i < uint64(len(data)); i += r.width {
		var value uint64
		if r.width == 4 {
			value = uint64(binary.LittleEndian.Uint32(data[i:]))
		} else {
			value = binary.LittleEndian.Uint64(data[i:])
		}
		if value >= limit {
			return 0, fmt.Errorf("code range field value")
		}
	}
	return n, nil
}
