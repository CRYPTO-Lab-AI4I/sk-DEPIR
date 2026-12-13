//go:build liftrs_cpp && cgo

package liftrscpp

import (
	"reflect"
	"testing"
)

func checkNativeTranspose[Word uint32 | uint64](t *testing.T) {
	for _, shape := range [][2]uint64{{1, 73}, {77, 1}, {3, 7}, {63, 65}, {129, 131}} {
		r, c := shape[0], shape[1]
		input := make([]Word, r*c)
		for j := range input {
			input[j] = Word(uint64(j)*0x9e3779b97f4a7c15 + 1)
		}
		for _, workers := range []int{1, 4} {
			out, back := make([]Word, len(input)), make([]Word, len(input))
			if err := transposeWords(input, out, r, c, workers); err != nil {
				t.Fatal(err)
			}
			for row := uint64(0); row < r; row++ {
				for col := uint64(0); col < c; col++ {
					if out[col*r+row] != input[row*c+col] {
						t.Fatal("transpose coordinates", shape, workers)
					}
				}
			}
			if err := transposeWords(out, back, c, r, workers); err != nil || !reflect.DeepEqual(input, back) {
				t.Fatal("transpose inverse", err)
			}
		}
	}
	input := []Word{1, 2, 3, 4, 5}
	original := append([]Word(nil), input...)
	for _, err := range []error{
		transposeWords(input[:4], input[1:], 2, 2, 4),
		transposeWords(input[:4], input[:4], 2, 2, 4),
		transposeWords(input[:4], make([]Word, 3), 2, 2, 4),
		transposeWords(input, make([]Word, 5), ^uint64(0), 2, 4),
		transposeWords(input, make([]Word, 5), 1, 5, 0),
		transposeWords(input, make([]Word, 5), 1, 5, 65),
	} {
		if err == nil || !reflect.DeepEqual(input, original) {
			t.Fatal("invalid transpose mutated source or succeeded", err)
		}
	}
}

func TestNativeTranspose(t *testing.T) {
	checkNativeTranspose[uint32](t)
	checkNativeTranspose[uint64](t)
}
