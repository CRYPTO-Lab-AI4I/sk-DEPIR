package liftrs

import (
	"bytes"
	"encoding/binary"
	"math/rand"
	"testing"
)

// The scalar byte oracle fixes the on-disk format independently of the
// five-byte word-load path, including every supported padding boundary.
func TestStreamingFieldCodecFiveBytes(t *testing.T) {
	for _, bits := range []int{34, 36, 38, 40} {
		layout, err := newFieldByteLayout(bits)
		if err != nil {
			t.Fatal(err)
		}
		for _, count := range []int{0, 1, 17, 8193} {
			random := rand.New(rand.NewSource(int64(bits)))
			native, want := make([]byte, count*8), make([]byte, count*5)
			limit := uint64(1) << uint(bits)
			for j := 0; j < count; j++ {
				value := random.Uint64() & (limit - 1)
				if j == 0 {
					value = limit - 1
				}
				if j == 1 {
					value = 0
				}
				binary.LittleEndian.PutUint64(native[j*8:], value)
				for k := 0; k < 5; k++ {
					want[j*5+k] = byte(value >> uint(8*k))
				}
			}
			packed, decoded := make([]byte, len(want)), make([]byte, len(native))
			if err = layout.encode(native, packed); err != nil || !bytes.Equal(packed, want) {
				t.Fatal("encode", bits, count, err)
			}
			if err = layout.decode(want, decoded); err != nil || !bytes.Equal(native, decoded) {
				t.Fatal("decode", bits, count, err)
			}
			if count == 0 {
				continue
			}
			bad := bytes.Clone(native)
			binary.LittleEndian.PutUint64(bad[len(bad)-8:], limit)
			if err = layout.encode(bad, packed); err == nil {
				t.Fatal("overflow admitted", bits)
			}
			if bits < 40 {
				corrupt := bytes.Clone(want)
				corrupt[len(corrupt)-1] |= byte(1 << uint(bits-32))
				if err = layout.decode(corrupt, decoded); err == nil {
					t.Fatal("padding admitted", bits)
				}
			}
			if layout.encode(native, packed[:len(packed)-1]) == nil || layout.decode(want[:len(want)-1], decoded) == nil {
				t.Fatal("bad extent admitted", bits)
			}
		}
	}
}
