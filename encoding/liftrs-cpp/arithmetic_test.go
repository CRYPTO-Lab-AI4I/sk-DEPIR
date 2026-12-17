//go:build liftrs_cpp && cgo

package liftrscpp

import (
	"slices"
	"testing"
)

func TestCPUArithmeticOwners(t *testing.T) {
	if CPUArithmeticAvailable("invalid") {
		t.Fatal("unknown policy")
	}
	for _, s := range []int{16, 17, 18, 20} {
		poly, _ := wideTestField(t, s)
		portable, e := NewWideMatrixWithArithmetic(s, poly, 8, 4, "portable")
		if e != nil {
			t.Fatal(e)
		}
		input := make([]uint64, 256)
		for j := range input {
			input[j] = uint64(j+1) * 0x9e3779b97f4a7c15 & ((uint64(1) << uint(2*s)) - 1)
		}
		scratch := make([]uint64, len(input))
		want := slices.Clone(input)
		if _, e = portable.Apply(want, scratch, 4, false); e != nil {
			t.Fatal(e)
		}
		if !CPUArithmeticAvailable("clmul") {
			if m, e := NewWideMatrixWithArithmetic(s, poly, 8, 4, "clmul"); e == nil || m != nil {
				t.Fatal("unsupported policy admitted")
			}
			portable.Close()
			continue
		}
		fast, e := NewWideMatrixWithArithmetic(s, poly, 8, 4, "clmul")
		if e != nil {
			t.Fatal(e)
		}
		got := slices.Clone(input)
		if _, e = fast.Apply(got, scratch, 4, false); e != nil || !slices.Equal(got, want) {
			t.Fatal("mixed owners", s, e)
		}
		fast.Close()
		if _, e = portable.Apply(want, scratch, 4, true); e != nil || !slices.Equal(want, input) {
			t.Fatal("portable owner changed", s, e)
		}
		portable.Close()
	}
	poly, _, omega := canonicalOmega(t, 4)
	p, e := NewCanonicalTaggerWithArithmetic(4, poly, omega, "portable")
	if e != nil {
		t.Fatal(e)
	}
	defer p.Close()
	if CPUArithmeticAvailable("clmul") {
		f, e := NewCanonicalTaggerWithArithmetic(4, poly, omega, "clmul")
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		input := []uint64{1, 2, 3, 7}
		a, b := make([]uint64, 4), make([]uint64, 4)
		x, e := p.Tags64(input, a, 19, 4)
		if e != nil {
			t.Fatal(e)
		}
		y, e := f.Tags64(input, b, 19, 4)
		if e != nil || x != y || !slices.Equal(a, b) {
			t.Fatal("tagger policies", e)
		}
	}
}
