package liftrs

import (
	"encoding/binary"
	"fmt"
)

// outputRecordLayout separates canonical full tags from temporary storage.
// A byte record omits the bucket's common high coordinate bits, retaining all
// value bits and the remaining position bits. Arithmetic/artifact widths do not
// change. Hash full tags BEFORE encoding; decode the prefix before checking SHA.
type outputRecordLayout struct {
	s, low, bits uint
	width        uint64
	compact      bool
}

func newOutputRecordLayout(s, b int, mode string) (outputRecordLayout, error) {
	if s < 2 || s > 20 || b < 1 || b > 12 || b > 2*s {
		return outputRecordLayout{}, fmt.Errorf("record field/bucket shape")
	}
	p := outputRecordLayout{s: uint(s), low: uint(2*s - b), bits: uint(3*s - b), width: 8}
	switch mode {
	case "", "native":
	case "byte":
		p.compact = true
		p.width = uint64((p.bits + 7) / 8)
	default:
		return p, fmt.Errorf("explicit native/byte record packing required")
	}
	return p, nil
}

func (p outputRecordLayout) encode(full, packed []byte, bucket uint64) error {
	if !p.compact || len(full)%8 != 0 || uint64(len(packed)) != uint64(len(full)/8)*p.width {
		return fmt.Errorf("record encode extent/mode")
	}
	mask := (uint64(1) << p.bits) - 1
	for j := 0; j < len(full)/8; j++ {
		tag := binary.LittleEndian.Uint64(full[j*8:])
		key := tag >> p.s
		if key >= uint64(1)<<(2*p.s) || key>>p.low != bucket {
			return fmt.Errorf("record encode bucket/range")
		}
		value := tag & mask
		for k := uint64(0); k < p.width; k++ {
			packed[uint64(j)*p.width+k] = byte(value)
			value >>= 8
		}
	}
	return nil
}

func (p outputRecordLayout) decode(packed, full []byte, bucket uint64) error {
	if !p.compact || len(full)%8 != 0 || uint64(len(packed)) != uint64(len(full)/8)*p.width || bucket >= uint64(1)<<(2*p.s-p.low) {
		return fmt.Errorf("record decode extent/bucket/mode")
	}
	prefix := bucket << p.bits
	for j := 0; j < len(full)/8; j++ {
		var short uint64
		for k := p.width; k > 0; k-- {
			short = short<<8 | uint64(packed[uint64(j)*p.width+k-1])
		}
		if short >= uint64(1)<<p.bits {
			return fmt.Errorf("record nonzero padding bits")
		}
		binary.LittleEndian.PutUint64(full[j*8:], prefix|short)
	}
	return nil
}
