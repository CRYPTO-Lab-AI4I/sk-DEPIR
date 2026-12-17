package liftrs

import (
	"fmt"
	"io"
	"math"
)

// Optional per-executor codec. Nil callbacks keep the Go reference; errors must
// precede destination mutation on decode and backing-file writes on encode.
// Read-ahead adapters must support independent concurrent buffers.
type fieldWordCodec struct {
	Decode func([]uint64, []byte, int) error
	Encode func([]byte, []uint64, int) error
}

// Codec policy changes execution only,never private/canonical representation.
// Native kernels operate on wide five-byte fields; narrower byte fields use the
// generic reader/writer. Planning validates the choice without loading native code.
func validateFieldCodec(mode, packing string) error {
	switch mode {
	case "", "go":
		return nil
	case "native", "native-decode":
		if packing != "byte" {
			return fmt.Errorf("native field codec requires byte private fields")
		}
		return nil
	default:
		return fmt.Errorf("field codec must be go,native or native-decode")
	}
}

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
	return r.readFieldWordsCodec(words, staging, offset, nil)
}

func (r fileRegion) readFieldWordsCodec(words []uint64, staging []byte, offset uint64, codec *fieldWordCodec) (int, error) {
	size := uint64(len(words)) * 8
	if offset > r.bytes || size > r.bytes-offset {
		return 0, io.ErrUnexpectedEOF
	}
	p, raw, physical, err := r.fieldWordBuffer(offset, len(words), staging)
	if err != nil {
		return 0, err
	}
	n, err := r.readPhysical(raw, physical)
	if n != len(raw) || (err != nil && err != io.EOF) {
		if err == nil {
			err = io.ErrUnexpectedEOF
		}
		return 0, err
	}
	decode := decodeField40Go
	if codec != nil && codec.Decode != nil {
		decode = codec.Decode
	}
	if err = decode(words, raw, p.bits); err != nil {
		return 0, err
	}
	return int(size), nil
}

// writeFieldWords encodes and validates the whole tile before touching backing
// storage. This preserves rejection without disk mutation on invalid values.
func (r fileRegion) writeFieldWords(words []uint64, staging []byte, offset uint64) (int, error) {
	return r.writeFieldWordsCodec(words, staging, offset, nil)
}

func (r fileRegion) writeFieldWordsCodec(words []uint64, staging []byte, offset uint64, codec *fieldWordCodec) (int, error) {
	size := uint64(len(words)) * 8
	if offset > r.bytes || size > r.bytes-offset {
		return 0, io.ErrShortWrite
	}
	p, raw, physical, err := r.fieldWordBuffer(offset, len(words), staging)
	if err != nil {
		return 0, err
	}
	encode := encodeField40Go
	if codec != nil && codec.Encode != nil {
		encode = codec.Encode
	}
	if err = encode(raw, words, p.bits); err != nil {
		return 0, err
	}

	n, err := r.writePhysical(raw, physical)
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

// These scalar kernels are the production Go reference and the matched benchmark
// control. Region admission checks exact extents/bits before calling either.
func decodeField40Go(words []uint64, raw []byte, bits int) error {
	if bits < 40 {
		limit := byte(1 << uint(bits-32))
		for j := 4; j < len(raw); j += 5 {
			if raw[j] >= limit {
				return fmt.Errorf("field nonzero padding bits")
			}
		}
	}
	for j := range words {
		words[j] = fieldUint40LE(raw)
		raw = raw[5:]
	}
	return nil
}
func encodeField40Go(raw []byte, words []uint64, bits int) error {
	limit := uint64(1) << uint(bits)
	for _, value := range words {
		if value >= limit {
			return fmt.Errorf("field value exceeds storage bits")
		}
		putFieldUint40LE(raw, value)
		raw = raw[5:]
	}
	return nil
}
