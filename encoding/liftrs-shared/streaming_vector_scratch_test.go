package liftrs

import (
	"errors"
	"reflect"
	"testing"
)

func TestStreamingVectorScratch(t *testing.T) {
	checkVectorScratch[uint32](t)
	checkVectorScratch[uint64](t)
}

func checkVectorScratch[Word transposeWord](t *testing.T) {
	t.Helper()
	const vectors, length, capacity = uint64(7), uint64(3), uint64(8)
	input := make([]Word, vectors*length)
	for j := range input {
		input[j] = Word(j + 1)
	}
	callback := func(data []Word, columns, inverse bool, first, count uint64) error {
		if !columns || inverse {
			t.Fatal("vector flags changed")
		}
		for j := range data {
			data[j] ^= Word(first + count + uint64(j))
		}
		return nil
	}
	layout := func(in, out []Word, rows, columns uint64) error {
		for i := uint64(0); i < rows; i++ {
			for j := uint64(0); j < columns; j++ {
				out[j*rows+i] = in[i*columns+j]
			}
		}
		return nil
	}
	for _, native := range []bool{false, true} {
		var arrange func([]Word, []Word, uint64, uint64) error
		if native {
			arrange = layout
		}
		old := append([]Word(nil), input...)
		got := append([]Word(nil), input...)
		scratch := make([]Word, capacity)
		for j := range scratch {
			scratch[j] = 999
		}
		if err := rankVectorRowsLayout(old, 5, vectors, length, capacity, true, false, callback, arrange, nil); err != nil {
			t.Fatal(err)
		}
		if err := rankVectorRowsLayoutScratch(got, 5, vectors, length, capacity, true, false, callback, arrange, scratch, nil); err != nil || !reflect.DeepEqual(old, got) {
			t.Fatal("reused packing differs", err, got)
		}
		got = append([]Word(nil), input...)
		if err := rankVectorRowsLayoutScratch(got, 5, vectors, length, capacity, true, false, callback, arrange, scratch[:5], nil); err == nil || !reflect.DeepEqual(got, input) {
			t.Fatal("short scratch mutated data", err)
		}
		sentinel := errors.New("backend error")
		if err := rankVectorRowsLayoutScratch(got, 5, vectors, length, capacity, true, false, func([]Word, bool, bool, uint64, uint64) error { return sentinel }, arrange, scratch, nil); !errors.Is(err, sentinel) {
			t.Fatal("lost callback error", err)
		}
	}
	// Isolate packing allocations: one persistent caller-owned tile replaces an
	// allocation for every storage batch. No native/GPU timing is implied here.
	data := make([]Word, capacity)
	scratch := make([]Word, capacity)
	nop := func([]Word, bool, bool, uint64, uint64) error { return nil }
	count := func(reuse bool) float64 {
		return testing.AllocsPerRun(5, func() {
			for j := 0; j < 16; j++ {
				var supplied []Word
				if reuse {
					supplied = scratch
				}
				if err := rankVectorRowsLayoutScratch(data, 0, 2, 4, capacity, false, false, nop, nil, supplied, nil); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
	old, new := count(false), count(true)
	t.Logf("word width %d bytes: sixteen packing calls, transient %.0f allocations versus reused %.0f", nativeWordWidth[Word](), old, new)
	if old < 16 || new != 0 {
		t.Fatal("packing allocation regression", old, new)
	}
}
