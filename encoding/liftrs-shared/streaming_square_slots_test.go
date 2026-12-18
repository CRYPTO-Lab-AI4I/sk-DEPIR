package liftrs

import (
	"bytes"
	"fmt"
	"testing"
)

// Exact earlier byte-wise loop, retained only as an independent comparison and
// benchmark control. Experiment builds substitute this single local operation;
// production never selects it via global state or an environment variable.
func referenceSquareSlots(raw []byte, edge, width uint64) {
	for r := uint64(0); r < edge; r++ {
		for c := r + 1; c < edge; c++ {
			x, y := (r*edge+c)*width, (c*edge+r)*width
			for j := uint64(0); j < width; j++ {
				raw[x+j], raw[y+j] = raw[y+j], raw[x+j]
			}
		}
	}
}

func TestStreamingSquareSlots(t *testing.T) {
	for _, width := range []uint64{4, 8} {
		for _, edge := range []uint64{1, 7, 31, 32, 33, 65, 128, 256} {
			input := make([]byte, edge*edge*width)
			for i := range input {
				input[i] = byte(i*31 + i/253)
			}
			got, want := bytes.Clone(input), make([]byte, len(input))
			for r := uint64(0); r < edge; r++ {
				for c := uint64(0); c < edge; c++ {
					copy(want[(c*edge+r)*width:(c*edge+r+1)*width], input[(r*edge+c)*width:(r*edge+c+1)*width])
				}
			}
			transposeSquareSlots(got, edge, width)
			if !bytes.Equal(got, want) {
				t.Fatal("blocked transpose", edge, width)
			}
			transposeSquareSlots(got, edge, width)
			if !bytes.Equal(got, input) {
				t.Fatal("inverse", edge, width)
			}
			referenceSquareSlots(got, edge, width)
			if !bytes.Equal(got, want) {
				t.Fatal("reference", edge, width)
			}
		}
	}
}

func BenchmarkStreamingSquareSlots(b *testing.B) {
	for _, width := range []uint64{4, 8} {
		for _, edge := range []uint64{256, 2048} {
			for _, mode := range []string{"reference", "blocked"} {
				b.Run(fmt.Sprintf("%s/width%d/edge%d", mode, width, edge), func(b *testing.B) {
					raw := make([]byte, edge*edge*width)
					b.SetBytes(int64(len(raw)))
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						if mode == "reference" {
							referenceSquareSlots(raw, edge, width)
						} else {
							transposeSquareSlots(raw, edge, width)
						}
					}
				})
			}
		}
	}
}
