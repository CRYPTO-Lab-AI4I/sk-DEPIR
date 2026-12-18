package liftrs

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
)

// fieldByteLayout is temporary extension-field storage, independent of native
// arithmetic words and immutable preprocessing. Values use exactly 2s bits;
// byte rounding leaves padding that is checked, never silently masked.
type fieldByteLayout struct {
	bits           int
	native, stored uint64
}

// Five-byte slots hold 34..40 significant bits. Callers validate the field
// range before storing and after loading; these helpers only move slot bytes.
func fieldUint40LE(raw []byte) uint64 {
	raw = raw[:5]
	return uint64(binary.LittleEndian.Uint32(raw[:4])) | uint64(raw[4])<<32
}
func putFieldUint40LE(raw []byte, value uint64) {
	raw = raw[:5]
	binary.LittleEndian.PutUint32(raw[:4], uint32(value))
	raw[4] = byte(value >> 32)
}

func newFieldByteLayout(bits int) (fieldByteLayout, error) {
	if bits < 4 || bits > 40 || bits%2 != 0 {
		return fieldByteLayout{}, fmt.Errorf("field storage bits")
	}
	width := uint64(4)
	if bits > 32 {
		width = 8
	}
	return fieldByteLayout{bits, width, uint64((bits + 7) / 8)}, nil
}
func (p fieldByteLayout) encode(native, stored []byte) error {
	if uint64(len(native))%p.native != 0 || uint64(len(stored)) != uint64(len(native))/p.native*p.stored {
		return fmt.Errorf("field encode extent")
	}
	if p.stored == p.native {
		copy(stored, native)
		return nil
	} // Full-width slots have no padding to validate.
	// The large-domain compact view uses five-byte slots. Move the low
	// four bytes together instead of looping over five individual bytes.
	if p.native == 8 && p.stored == 5 {
		limit := uint64(1) << uint(p.bits)
		for len(native) > 0 {
			value := binary.LittleEndian.Uint64(native[:8])
			if value >= limit {
				return fmt.Errorf("field value exceeds storage bits")
			}
			putFieldUint40LE(stored, value)
			native, stored = native[8:], stored[5:]
		}
		return nil
	}
	for j := uint64(0); j < uint64(len(native))/p.native; j++ {
		var value uint64
		if p.native == 4 {
			value = uint64(binary.LittleEndian.Uint32(native[j*p.native:]))
		} else {
			value = binary.LittleEndian.Uint64(native[j*p.native:])
		}
		if value >= uint64(1)<<uint(p.bits) {
			return fmt.Errorf("field value exceeds storage bits")
		}
		for k := uint64(0); k < p.stored; k++ {
			stored[j*p.stored+k] = byte(value)
			value >>= 8
		}
	}
	return nil
}
func (p fieldByteLayout) decode(stored, native []byte) error {
	if uint64(len(native))%p.native != 0 || uint64(len(stored)) != uint64(len(native))/p.native*p.stored {
		return fmt.Errorf("field decode extent")
	}
	if p.stored == p.native {
		copy(native, stored)
		return nil
	}
	if p.native == 8 && p.stored == 5 {
		limit := uint64(1) << uint(p.bits)
		for len(native) > 0 {
			value := fieldUint40LE(stored)
			if value >= limit {
				return fmt.Errorf("field nonzero padding bits")
			}
			binary.LittleEndian.PutUint64(native[:8], value)
			native, stored = native[8:], stored[5:]
		}
		return nil
	}
	for j := uint64(0); j < uint64(len(native))/p.native; j++ {
		var value uint64
		for k := p.stored; k > 0; k-- {
			value = value<<8 | uint64(stored[j*p.stored+k-1])
		}
		if value >= uint64(1)<<uint(p.bits) {
			return fmt.Errorf("field nonzero padding bits")
		}
		if p.native == 4 {
			binary.LittleEndian.PutUint32(native[j*p.native:], uint32(value))
		} else {
			binary.LittleEndian.PutUint64(native[j*p.native:], value)
		}
	}
	return nil
}

// newFieldRegion presents native-byte offsets over compact physical slots.
// Offset is physical; bytes is logical. The region stays comparable so existing
// plan/alias/sibling checks remain shared. Zero bits retains the original view.
func newFieldRegion(file *os.File, offset, bytes uint64, bits int) (fileRegion, error) {
	if bytes > math.MaxInt64 {
		return fileRegion{}, fmt.Errorf("field logical extent")
	}
	if bits == 0 {
		return newFileRegion(file, offset, bytes)
	}
	layout, e := newFieldByteLayout(bits)
	if e != nil {
		return fileRegion{}, e
	}
	if bytes%layout.native != 0 {
		return fileRegion{}, fmt.Errorf("field region alignment")
	}
	r, e := newFileRegion(file, offset, bytes/layout.native*layout.stored)
	if e != nil {
		return r, e
	}
	r.bytes = bytes
	r.fieldBits = bits
	return r, nil
}
func validateFileRegion(r fileRegion) error {
	checked, e := newFieldRegion(r.file, r.offset, r.bytes, r.fieldBits)
	if r.native != nil {
		if !r.native.contains(r) {
			return fmt.Errorf("native workspace ownership/extent")
		}
		checked.native = r.native
	}
	if r.resident != nil {
		if r.resident.file != r.file || r.offset < r.resident.offset || r.offset-r.resident.offset > r.resident.length || r.storedBytes(r.bytes) > r.resident.length-(r.offset-r.resident.offset) {
			return fmt.Errorf("resident region ownership/extent")
		}
		checked.resident = r.resident
	}
	if e != nil || checked != r {
		return fmt.Errorf("invalid file region")
	}
	return nil
}
func (r fileRegion) storedBytes(bytes uint64) uint64 {
	if r.fieldBits == 0 {
		return bytes
	}
	p, e := newFieldByteLayout(r.fieldBits)
	if e != nil {
		return 0
	} // Invalid views return an error before transferring payload.
	return bytes / p.native * p.stored
}
func (r fileRegion) readFields(native []byte, offset int64) (int, error) {
	return r.readFieldsBuffer(native, offset, nil)
}

// A supplied buffer must be disjoint from native and is borrowed synchronously.
// Nil retains the existing allocation policy. Padding and error checks are
// shared, so buffer reuse cannot weaken field validation or change file offsets.
func (r fileRegion) readFieldsBuffer(native []byte, offset int64, buffer []byte) (int, error) {
	if offset < 0 || uint64(offset) > r.bytes || uint64(len(native)) > r.bytes-uint64(offset) {
		return 0, io.ErrUnexpectedEOF
	}

	p, e := newFieldByteLayout(r.fieldBits)
	if e != nil {
		return 0, e
	}
	if uint64(offset)%p.native != 0 || uint64(len(native))%p.native != 0 {
		return 0, fmt.Errorf("field read alignment")
	}
	size := r.storedBytes(uint64(len(native)))
	if buffer == nil {
		buffer = make([]byte, size)
	}
	if uint64(len(buffer)) < size {
		return 0, fmt.Errorf("field conversion buffer too small")
	}
	raw := buffer[:size]
	n, e := r.readPhysical(raw, int64(r.offset+r.storedBytes(uint64(offset))))
	if n != len(raw) || (e != nil && e != io.EOF) {
		if e == nil {
			e = io.ErrUnexpectedEOF
		}
		return 0, e
	}
	if e = p.decode(raw, native); e != nil {
		return 0, e
	}
	return len(native), nil
}
func (r fileRegion) writeFields(native []byte, offset int64) (int, error) {
	return r.writeFieldsBuffer(native, offset, nil)
}

// The full source is encoded and validated before the first backing write,
// including on a reused buffer. Invalid values never mutate the private file.
func (r fileRegion) writeFieldsBuffer(native []byte, offset int64, buffer []byte) (int, error) {
	if offset < 0 || uint64(offset) > r.bytes || uint64(len(native)) > r.bytes-uint64(offset) {
		return 0, io.ErrShortWrite
	}

	p, e := newFieldByteLayout(r.fieldBits)
	if e != nil {
		return 0, e
	}
	if uint64(offset)%p.native != 0 || uint64(len(native))%p.native != 0 {
		return 0, fmt.Errorf("field write alignment")
	}
	size := r.storedBytes(uint64(len(native)))
	if buffer == nil {
		buffer = make([]byte, size)
	}
	if uint64(len(buffer)) < size {
		return 0, fmt.Errorf("field conversion buffer too small")
	}
	raw := buffer[:size]
	if e = p.encode(native, raw); e != nil {
		return 0, e
	} // Validate entire tile before mutating its private backing.
	n, e := r.writePhysical(raw, int64(r.offset+r.storedBytes(uint64(offset))))
	if n != len(raw) {
		if e == nil {
			e = io.ErrShortWrite
		}
		return 0, e
	}
	if e != nil {
		return 0, e
	}
	return len(native), nil
}

// Successful byte counters describe serialized file payload, not the native
// bytes returned by a decoding view. Calls are still logical, not physical IOPS.
func storedTransferBytes(file any, n int) uint64 {
	if r, ok := file.(fileRegion); ok {
		return r.storedBytes(uint64(n))
	}
	return uint64(n)
}
func (o fileFFTOptions) storedWidth() uint64 {
	if o.FieldBits == 0 {
		return o.Width
	}
	return uint64((o.FieldBits + 7) / 8)
}
