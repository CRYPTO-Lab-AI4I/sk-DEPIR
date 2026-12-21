//go:build liftrs_cpp && cgo

package liftrscpp

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"unsafe"
)

func TestField40Codec(t *testing.T) {
	for bits := 33; bits <= 40; bits++ {
		mask := uint64(1)<<uint(bits) - 1
		words := make([]uint64, 257)
		for j := range words {
			words[j] = uint64(j) * 0x9e3779b97f4a7c15 & mask
		}
		words[0] = mask
		want := make([]byte, 5*len(words))
		for j, v := range words {
			for b := 0; b < 5; b++ {
				want[5*j+b] = byte(v >> uint(8*b))
			}
		}
		raw := bytes.Repeat([]byte{0xaa}, len(want))
		if err := EncodeField40(raw, words, bits); err != nil || !bytes.Equal(raw, want) {
			t.Fatal("encode", bits, err)
		}
		decoded := make([]uint64, len(words))
		if err := DecodeField40(decoded, raw, bits); err != nil || !slices.Equal(decoded, words) {
			t.Fatal("decode", bits, err)
		}
		if bits < 40 {
			bad := append([]byte(nil), raw...)
			bad[len(bad)-1] |= 0x80
			before := append([]uint64(nil), decoded...)
			if err := DecodeField40(decoded, bad, bits); err == nil || !slices.Equal(before, decoded) {
				t.Fatal("padding must fail before mutation")
			}
		}
		bad := append([]uint64(nil), words...)
		bad[len(bad)-1] = uint64(1) << uint(bits)
		before := append([]byte(nil), raw...)
		if err := EncodeField40(raw, bad, bits); err == nil || !bytes.Equal(raw, before) {
			t.Fatal("range must fail before mutation")
		}
	}
	if err := DecodeField40(nil, nil, 34); err != nil {
		t.Fatal(err)
	}
	if err := EncodeField40(nil, nil, 36); err != nil {
		t.Fatal(err)
	}
	words := []uint64{1, 2}
	raw := make([]byte, 10)
	for _, err := range []error{DecodeField40(words, raw[:9], 34), EncodeField40(raw, words, 32), DecodeField40(words, raw, 41)} {
		if err == nil {
			t.Fatal("accepted invalid codec dimensions/bits")
		}
	}
	alias := unsafe.Slice((*byte)(unsafe.Pointer(&words[0])), 10)
	before := append([]uint64(nil), words...)
	if err := EncodeField40(alias, words, 34); err == nil || !slices.Equal(words, before) {
		t.Fatal("encode alias", err)
	}
	if err := DecodeField40(words, alias, 34); err == nil || !slices.Equal(words, before) {
		t.Fatal("decode alias", err)
	}
}

// Success is common in every host tile on both arithmetic backends; error detail
// must not require a heap buffer until validation actually fails.
func TestField40CodecAllocations(t *testing.T) {
	words := []uint64{1, 1 << 35, 17}
	raw := make([]byte, 15)
	got := make([]uint64, 3)
	allocations := testing.AllocsPerRun(25, func() {
		if err := EncodeField40(raw, words, 36); err != nil {
			t.Fatal(err)
		}
		if err := DecodeField40(got, raw, 36); err != nil {
			t.Fatal(err)
		}
	})
	if allocations != 0 {
		t.Fatal("successful conversion allocated", allocations)
	}
	bad := slices.Clone(words)
	bad[2] = 1 << 36
	before := slices.Clone(raw)
	if err := EncodeField40(raw, bad, 36); err == nil || !strings.Contains(err.Error(), "field value exceeds storage bits") || !bytes.Equal(raw, before) {
		t.Fatal("encoding diagnostic/mutation", err)
	}
	raw[4] |= 0x80
	original := slices.Clone(got)
	if err := DecodeField40(got, raw, 36); err == nil || !strings.Contains(err.Error(), "field nonzero padding bits") || !slices.Equal(got, original) {
		t.Fatal("decoding diagnostic/mutation", err)
	}
}
