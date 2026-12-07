//go:build liftrs_cpp && cgo

package liftrscpp

import (
	field "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-shared/field"
	"reflect"
	"testing"
)

// Multiply (X+root) independently in scalar Go, rather than importing native
// sparse metadata. The complete-block reference uses serial polynomial division.
func referenceTaylor(f field.QuadraticField, data []uint64, split, first, end int, inverse bool) {
	h := []uint64{1}
	for root := 0; root < 1<<uint(split); root++ {
		next := make([]uint64, len(h)+1)
		for j, c := range h {
			next[j] ^= wideTestMul(f, c, uint64(root))
			next[j+1] ^= c
		}
		h = next
	}
	for step := first; step < end; step++ {
		level := end - 1 - (step - first)
		if inverse {
			level = step
		}
		half := 1 << uint(split+level)
		for block := 0; block < len(data); block += 2 * half {
			for k := 0; k < half; k++ {
				i := 2*half - 1 - k
				if inverse {
					i = half + k
				}
				z := data[block+i]
				for d, c := range h[:len(h)-1] {
					if c == 0 {
						continue
					}
					for j := 0; j < level; j++ {
						c = wideTestMul(f, c, c)
					}
					data[block+i-half+(d<<uint(level))] ^= wideTestMul(f, c, z)
				}
			}
		}
	}
}

func TestBoundedCPUTaylor(t *testing.T) {
	for _, s := range []int{4, 16, 18} {
		poly, f := wideTestField(t, s)
		m, err := NewWideMatrix(s, poly, 8, 4)
		if err != nil {
			t.Fatal(err)
		}
		for _, first := range []int{0, 1, 2} {
			input := make([]uint64, 256)
			mask := uint64(1)<<uint(2*s) - 1
			for j := range input {
				input[j] = uint64(j+1) * 0x9e3779b97f4a7c15 & mask
			}
			want := append([]uint64(nil), input...)
			referenceTaylor(f, want, 4, first, 3, false)
			for _, workers := range []int{1, 4} {
				data := append([]uint64(nil), input...)
				if _, err = m.ApplyTaylorBlocks64(data, workers, first, 3, false); err != nil || !reflect.DeepEqual(data, want) {
					t.Fatal("Taylor independent polynomial division", s, first, workers, err)
				}
				if _, err = m.ApplyTaylorBlocks64(data, workers, first, 3, true); err != nil || !reflect.DeepEqual(data, input) {
					t.Fatal("Taylor inverse", err)
				}
			}
			if s <= 16 {
				data := make([]uint32, len(input))
				for j, v := range input {
					data[j] = uint32(v)
				}
				if _, err = m.ApplyTaylorBlocks32(data, 4, first, 3, false); err != nil {
					t.Fatal(err)
				}
				for j, v := range want {
					if uint64(data[j]) != v {
						t.Fatal("narrow Taylor")
					}
				}
				if _, err = m.ApplyTaylorBlocks32(data, 4, first, 3, true); err != nil {
					t.Fatal(err)
				}
				for j, v := range input {
					if uint64(data[j]) != v {
						t.Fatal("narrow inverse")
					}
				}
			}
		}
		m.Close()
	}
}

func TestBoundedCPUTaylorAdmission(t *testing.T) {
	poly, _ := wideTestField(t, 18)
	m, err := NewWideMatrix(18, poly, 8, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	data := make([]uint64, 256)
	for j := range data {
		data[j] = uint64(j)
	}
	before := append([]uint64(nil), data...)
	for _, p := range [][4]int{{0, 0, 3, 256}, {65, 0, 3, 256}, {4, -1, 3, 256}, {4, 3, 3, 256}, {4, 0, 5, 256}, {4, 0, 3, 255}, {4, 0, 3, 0}, {4, 0, 3, 128 + 1}} {
		if _, err = m.ApplyTaylorBlocks64(data[:p[3]], p[0], p[1], p[2], false); err == nil || !reflect.DeepEqual(data, before) {
			t.Fatal("invalid Taylor mutated/admitted", p, err)
		}
	}
	if _, err = m.ApplyTaylorBlocks32(make([]uint32, 256), 4, 0, 3, false); err == nil {
		t.Fatal("wide field in narrow slot")
	}
	data[255] = 1 << 36
	before = append([]uint64(nil), data...)
	if _, err = m.ApplyTaylorBlocks64(data, 4, 0, 3, false); err == nil || !reflect.DeepEqual(data, before) {
		t.Fatal("invalid field mutated/admitted")
	}
	m.Close()
	if _, err = m.ApplyTaylorBlocks64(data, 4, 0, 3, false); err == nil {
		t.Fatal("closed matrix")
	}
}

func TestBoundedCPUTaylorJoinedPasses(t *testing.T) {
	poly, _ := wideTestField(t, 16)
	m, err := NewWideMatrix(16, poly, 20, 10)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	input := make([]uint32, 65536) // Four complete blocks; gather branch uses eight workers.
	for j := range input {
		input[j] = uint32(j+1) * 0x9e3779b9
	}
	serial, parallel := append([]uint32(nil), input...), append([]uint32(nil), input...)
	if _, err = m.ApplyTaylorBlocks32(serial, 1, 1, 4, false); err != nil {
		t.Fatal(err)
	}
	if _, err = m.ApplyTaylorBlocks32(parallel, 8, 1, 4, false); err != nil || !reflect.DeepEqual(serial, parallel) {
		t.Fatal("joined Taylor pass differs", err)
	}
	// Persisting between levels must not alter their mathematical ordering.
	staged := append([]uint32(nil), input...)
	for level := 3; level >= 1; level-- {
		if _, err = m.ApplyTaylorBlocks32(staged, 8, level, level+1, false); err != nil {
			t.Fatal(err)
		}
	}
	if !reflect.DeepEqual(serial, staged) {
		t.Fatal("fused/per-level Taylor differ")
	}
	if _, err = m.ApplyTaylorBlocks32(parallel, 8, 1, 4, true); err != nil || !reflect.DeepEqual(parallel, input) {
		t.Fatal("joined inverse differs", err)
	}
}

func TestBoundedCPUTaylorWindowAdmission(t *testing.T) {
	poly, _ := wideTestField(t, 18)
	m, err := NewWideMatrix(18, poly, 8, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	terms, err := m.TaylorDegrees(0)
	if err != nil || len(terms) == 0 {
		t.Fatal("degree metadata", err)
	}
	tile := TaylorWindow{Level: 0, Quotient: true, Count: 1}
	data := make([]uint64, len(terms)+1)
	for j := range data {
		data[j] = uint64(j + 1)
	}
	before := append([]uint64(nil), data...)
	for _, bad := range []TaylorWindow{{Level: -1, Count: 1}, {Level: 4, Count: 1}, {Level: 0, Quotient: true, Block: 1, Count: 1}, {Level: 0, Quotient: true, Block: 256, Count: 1}, {Level: 0, Quotient: true, First: 16, Count: 1}, {Level: 0, Count: 1}, {Level: 0, Quotient: true, Count: ^uint64(0)}} {
		if _, err = m.ApplyTaylorWindow64(data, 4, bad); err == nil || !reflect.DeepEqual(data, before) {
			t.Fatal("window admission mutated/accepted", bad, err)
		}
	}
	if _, err = m.ApplyTaylorWindow64(data[:len(data)-1], 4, tile); err == nil {
		t.Fatal("window snapshot extent")
	}
	data[len(data)-1] = 1 << 36
	before = append([]uint64(nil), data...)
	if _, err = m.ApplyTaylorWindow64(data, 4, tile); err == nil || !reflect.DeepEqual(data, before) {
		t.Fatal("window field value")
	}
	if _, err = m.ApplyTaylorWindow32(make([]uint32, len(data)), 4, tile); err == nil {
		t.Fatal("window narrow slot")
	}
	if _, err = m.TaylorDegrees(4); err == nil {
		t.Fatal("bad degree level")
	}
	m.Close()
	if _, err = m.TaylorDegrees(0); err == nil {
		t.Fatal("closed degree owner")
	}
}

func TestBoundedCPUTaylorWindowHighBlock(t *testing.T) {
	poly, _ := wideTestField(t, 18)
	m, err := NewWideMatrix(18, poly, 36, 18)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	terms, err := m.TaylorDegrees(0)
	if err != nil || !reflect.DeepEqual(terms, []uint64{1}) {
		t.Fatal("full base-subspace degree", terms, err)
	}
	// X^(2^18)+X has coefficient1. Identical block-local inputs must produce
	// the same target at an aligned global block above2^32, without truncation.
	data := []uint64{0x123456789, 0x765432101}
	source := data[1]
	if _, err = m.ApplyTaylorWindow64(data, 4, TaylorWindow{Level: 0, Quotient: true, Block: 1 << 35, Count: 1}); err != nil || data[0] != 0x123456789^source || data[1] != source {
		t.Fatal("high Taylor block", data, err)
	}
}
