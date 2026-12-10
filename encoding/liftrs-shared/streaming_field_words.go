package liftrs

import (
	"fmt"
	"io"
	"math"
)

// fieldWordBuffer maps a native-byte offset to five-byte private field slots.
// Storage is borrowed from the word executor, not allocated per transfer. Region
// bounds are checked by read/write separately to preserve their I/O error types.
func (r fileRegion) fieldWordBuffer(offset uint64, words int, staging []byte) (fieldByteLayout, []byte, int64, error) {
	p, err := newFieldByteLayout(r.fieldBits)
	if err != nil {
		return p, nil, 0, err
	}
	if p.native != 8 || p.stored != 5 || offset%8 != 0 || uint64(words) > uint64(len(staging))/5 {
		return p, nil, 0, fmt.Errorf("field word alignment/staging/width")
	}
	size := uint64(words) * 5
	if r.offset > math.MaxInt64 || offset/8 > (math.MaxInt64-r.offset)/5 {
		return p, nil, 0, fmt.Errorf("field word physical offset")
	}
	physical := r.offset + (offset/8)*5
	if size > math.MaxInt64-physical {
		return p, nil, 0, fmt.Errorf("field word physical extent")
	}
	return p, staging[:size], int64(physical), nil
}

// readFieldWords retains logical/native byte counts for the shared counter
// adapter. Padding errors and short reads return zero, as the byte view does.
func (r fileRegion) readFieldWords(words []uint64, staging []byte, offset uint64) (int, error) {
	size := uint64(len(words)) * 8
	if offset > r.bytes || size > r.bytes-offset {
		return 0, io.ErrUnexpectedEOF
	}
	p, raw, physical, err := r.fieldWordBuffer(offset, len(words), staging)
	if err != nil {
		return 0, err
	}
	n, err := r.file.ReadAt(raw, physical)
	if n != len(raw) || (err != nil && err != io.EOF) {
		if err == nil {
			err = io.ErrUnexpectedEOF
		}
		return 0, err
	}
	// Validate all padding before changing the destination, as the original
	// byte-view plus word-copy path did. Only the fifth byte can contain padding.
	if p.bits < 40 {
		limit := byte(1 << uint(p.bits-32))
		for j := 4; j < len(raw); j += 5 {
			if raw[j] >= limit {
				return 0, fmt.Errorf("field nonzero padding bits")
			}
		}
	}
	for j := range words {
		words[j] = fieldUint40LE(raw)
		raw = raw[5:]
	}
	return int(size), nil
}

// writeFieldWords encodes and validates the whole tile before touching backing
// storage. This preserves rejection without disk mutation on invalid values.
func (r fileRegion) writeFieldWords(words []uint64, staging []byte, offset uint64) (int, error) {
	size := uint64(len(words)) * 8
	if offset > r.bytes || size > r.bytes-offset {
		return 0, io.ErrShortWrite
	}
	p, raw, physical, err := r.fieldWordBuffer(offset, len(words), staging)
	if err != nil {
		return 0, err
	}
	limit := uint64(1) << uint(p.bits)
	remaining := raw
	for _, value := range words {
		if value >= limit {
			return 0, fmt.Errorf("field value exceeds storage bits")
		}
		putFieldUint40LE(remaining, value)
		remaining = remaining[5:]
	}
	n, err := r.file.WriteAt(raw, physical)
	if n != len(raw) {
		if err == nil {
			err = io.ErrShortWrite
		}
		return 0, err
	}
	if err != nil {
		return 0, err
	}
	return int(size), nil
}
