//go:build liftrs_cpp && cgo

package liftrscpp

import (
	field "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-shared/field"
	"reflect"
	"testing"
)

func canonicalOmega(t *testing.T, s int) (uint32, field.QuadraticField, uint64) {
	poly, f := wideTestField(t, s)
	q := uint64(1) << uint(2*s)
	pow := func(x, n uint64) uint64 {
		v := uint64(1)
		for n > 0 {
			if n&1 != 0 {
				v = wideTestMul(f, v, x)
			}
			x = wideTestMul(f, x, x)
			n >>= 1
		}
		return v
	}
	var factors []uint64
	n := q - 1
	for d := uint64(2); d <= n/d; d++ {
		if n%d == 0 {
			factors = append(factors, d)
			for n%d == 0 {
				n /= d
			}
		}
	}
	if n > 1 {
		factors = append(factors, n)
	}
	for x := uint64(2); x < q; x++ {
		primitive := true
		for _, p := range factors {
			if pow(x, (q-1)/p) == 1 {
				primitive = false
				break
			}
		}
		if primitive {
			return poly, f, x
		}
	}
	t.Fatal("no primitive generator")
	return 0, f, 0
}
func TestCanonicalTagger(t *testing.T) {
	for _, s := range []int{4, 16, 18} {
		poly, f, omega := canonicalOmega(t, s)
		owner, err := NewCanonicalTagger(s, poly, omega)
		if err != nil {
			t.Fatal(err)
		}
		if owner.OwnedBytes() == 0 {
			t.Fatal("missing metadata accounting")
		}
		first := uint64(7)
		if s == 18 {
			first = 1 << 34
		}
		input, tags := make([]uint64, 173), make([]uint64, 173)
		mask := uint64(1)<<uint(s) - 1
		var parity uint32
		for j := range input {
			input[j] = uint64(j*13+3) & mask
			parity ^= uint32(input[j])
		}
		got, e := owner.Tags64(input, tags, first, 4)
		if e != nil || got != parity {
			t.Fatal("parity", e)
		}
		point := uint64(1)
		x, n := omega, first+1
		for n > 0 {
			if n&1 != 0 {
				point = wideTestMul(f, point, x)
			}
			x = wideTestMul(f, x, x)
			n >>= 1
		}
		for j, v := range tags {
			if v != (point<<uint(s))|input[j] {
				t.Fatal("independent coordinate", s, j)
			}
			point = wideTestMul(f, point, omega)
		}
		if s <= 16 {
			narrow := make([]uint32, len(input))
			for j, v := range input {
				narrow[j] = uint32(v)
			}
			other := make([]uint64, len(tags))
			if _, e = owner.Tags32(narrow, other, first, 4); e != nil || !reflect.DeepEqual(tags, other) {
				t.Fatal("narrow tags", e)
			}
		}
		before := append([]uint64(nil), tags...)
		if _, e = owner.Tags64(input, tags, (uint64(1)<<uint(2*s))-2, 4); e == nil || !reflect.DeepEqual(before, tags) {
			t.Fatal("invalid extent writes")
		}
		if _, e = owner.Tags64(input, input, first, 4); e == nil {
			t.Fatal("alias")
		}
		input[len(input)-1] = uint64(1) << uint(s)
		if _, e = owner.Tags64(input, tags, first, 4); e == nil || !reflect.DeepEqual(before, tags) {
			t.Fatal("invalid coefficient writes")
		}
		owner.Close()
		if owner.OwnedBytes() != 0 {
			t.Fatal("closed metadata accounting")
		}
		if _, e = owner.Tags64(input, tags, first, 4); e == nil {
			t.Fatal("closed owner")
		}
		if _, e = NewCanonicalTagger(s, poly, 1); e == nil {
			t.Fatal("nonprimitive generator")
		}
	}
}

func TestCanonicalTaggerJoined(t *testing.T) {
	poly, _, omega := canonicalOmega(t, 8)
	owner, err := NewCanonicalTagger(8, poly, omega)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	input := make([]uint32, 20000)
	a, b := make([]uint64, len(input)), make([]uint64, len(input))
	var expected uint32
	for j := range input {
		input[j] = uint32(j*7+1) & 255
		expected ^= input[j]
	}
	serial, e := owner.Tags32(input, a, 501, 1)
	if e != nil {
		t.Fatal(e)
	}
	parallel, e := owner.Tags32(input, b, 501, 4)
	if e != nil || serial != expected || parallel != expected || !reflect.DeepEqual(a, b) {
		t.Fatal("joined tag coordinate/parity", e)
	}
}
