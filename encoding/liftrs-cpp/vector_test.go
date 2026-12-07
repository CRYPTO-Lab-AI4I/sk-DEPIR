//go:build liftrs_cpp && cgo

package liftrscpp

import (
	field "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-shared/field"
	"reflect"
	"testing"
)

// Independently construct the column-subspace basis with scalar Go field
// arithmetic; the native matrix prepares its own sparse metadata.
func vectorBasis(f field.QuadraticField, dim int, columns bool) []uint64 {
	split := dim / 2
	basis := make([]uint64, split)
	for k := range basis {
		basis[k] = uint64(1) << uint(k)
	}
	if !columns {
		return basis
	}
	evaluate := func(p []uint64, x uint64) uint64 {
		var out uint64
		for _, c := range p {
			out ^= wideTestMul(f, c, x)
			x = wideTestMul(f, x, x)
		}
		return out
	}
	p := []uint64{1}
	for _, x := range basis {
		d := evaluate(p, x)
		next := make([]uint64, len(p)+1)
		for j, c := range p {
			next[j+1] ^= wideTestMul(f, c, c)
			next[j] ^= wideTestMul(f, d, c)
		}
		p = next
	}
	basis = make([]uint64, dim-split)
	for j := range basis {
		basis[j] = evaluate(p, uint64(1)<<uint(split+j))
	}
	return basis
}

func checkVectorBatch(t *testing.T, s, dim int, columns bool) {
	t.Helper()
	poly, f := wideTestField(t, s)
	m, err := NewWideMatrix(s, poly, dim, dim/2)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	basis := vectorBasis(f, dim, columns)
	length, count := 1<<uint(len(basis)), 2
	jobs := (uint64(1) << uint(dim)) / uint64(length)
	first := jobs - uint64(count)
	input, want := make([]uint64, count*length), make([]uint64, count*length)
	mask := uint64(1)<<uint(2*s) - 1
	for j := 0; j < count; j++ {
		coefficients := []uint64{uint64(j+1) * 173 & mask, mask, uint64(j + 3), 9}
		for k := 0; k < length; k++ {
			if k < len(coefficients) {
				input[k*count+j] = coefficients[k]
			}
			var point uint64
			if !columns {
				point = (first + uint64(j)) * uint64(length)
			}
			for bit, b := range basis {
				if k&(1<<uint(bit)) != 0 {
					point ^= b
				}
			}
			want[k*count+j] = wideTestEvaluate(f, coefficients, point)
		}
	}
	data := append([]uint64(nil), input...)
	scratch := make([]uint64, count*length)
	for _, workers := range []int{1, 4} {
		copy(data, input)
		if _, err = m.ApplyVectors64(data, scratch, workers, columns, false, first, uint64(count)); err != nil || !reflect.DeepEqual(data, want) {
			t.Fatal("wide vector/Horner mismatch", s, dim, columns, err)
		}
		if _, err = m.ApplyVectors64(data, scratch, workers, columns, true, first, uint64(count)); err != nil || !reflect.DeepEqual(data, input) {
			t.Fatal("wide vector inverse", s, dim, columns, err)
		}
	}
	if s <= 16 {
		narrow := make([]uint32, len(input))
		for j, v := range input {
			narrow[j] = uint32(v)
		}
		if _, err = m.ApplyVectors32(narrow, scratch, 4, columns, false, first, uint64(count)); err != nil {
			t.Fatal(err)
		}
		for j, v := range want {
			if uint64(narrow[j]) != v {
				t.Fatal("narrow vector differs from Horner")
			}
		}
		if _, err = m.ApplyVectors32(narrow, scratch, 4, columns, true, first, uint64(count)); err != nil {
			t.Fatal(err)
		}
		for j, v := range input {
			if uint64(narrow[j]) != v {
				t.Fatal("narrow inverse")
			}
		}
	}
}

func TestBoundedCPUVectors(t *testing.T) {
	for _, s := range []int{4, 16, 18} {
		dimensions := []int{8, 9}
		if s == 4 {
			dimensions = []int{4, 5, 8}
		}
		for _, dim := range dimensions {
			for _, columns := range []bool{false, true} {
				checkVectorBatch(t, s, dim, columns)
			}
		}
	}
}

func TestBoundedCPUVectorHighOrigins(t *testing.T) {
	// Real s18 vector lengths and tail-row affine origins above2^32, not a
	// cardinality-sized domain. Two workers need only two bounded scratch rows.
	checkVectorBatch(t, 18, 36, false)
}

func TestBoundedCPUVectorAdmission(t *testing.T) {
	poly, _ := wideTestField(t, 18)
	m, err := NewWideMatrix(18, poly, 8, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	data, scratch := make([]uint64, 32), make([]uint64, 32)
	for j := range data {
		data[j] = uint64(j)
	}
	original := append([]uint64(nil), data...)
	for _, call := range []func() error{
		func() error { _, e := m.ApplyVectors64(data, scratch[:31], 4, false, false, 1, 2); return e },
		func() error { _, e := m.ApplyVectors64(data[:31], scratch, 4, false, false, 1, 2); return e },
		func() error { _, e := m.ApplyVectors64(data, scratch, 0, false, false, 1, 2); return e },
		func() error { _, e := m.ApplyVectors64(data, scratch, 65, false, false, 1, 2); return e },
		func() error { _, e := m.ApplyVectors64(data, scratch, 4, false, false, 16, 2); return e },
		func() error { _, e := m.ApplyVectors64(data, scratch, 4, false, false, 1, ^uint64(0)); return e },
		func() error { _, e := m.ApplyVectors64(data, data, 4, false, false, 1, 2); return e },
		func() error { _, e := m.ApplyVectors32(make([]uint32, 32), scratch, 4, false, false, 1, 2); return e },
	} {
		if err := call(); err == nil || !reflect.DeepEqual(data, original) {
			t.Fatal("invalid vector request accepted or mutated data", err)
		}
	}
	data[31] = 1 << 36
	before := append([]uint64(nil), data...)
	if _, err = m.ApplyVectors64(data, scratch, 4, false, false, 1, 2); err == nil || !reflect.DeepEqual(data, before) {
		t.Fatal("canonical-value rejection must precede mutation")
	}
	m.Close()
	if _, err = m.ApplyVectors64(data, scratch, 4, false, false, 1, 2); err == nil {
		t.Fatal("closed matrix")
	}
}
