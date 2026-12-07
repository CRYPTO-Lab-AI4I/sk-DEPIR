//go:build liftrs_cpp && cgo

package liftrs

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	cpp "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cpp"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// Adapter-only test helper: the shared schedule imports neither native backend.
// Production callbacks must admit this explicit scratch in addition to storage.
func cpuFileFFTBackend[Word transposeWord](m *cpp.WideMatrix, p fileFFTPlan, workers int) fileFFTBackend[Word] {
	scratch := make([]uint64, max(min(uint64(workers), p.TileWords/p.Rows)*p.Rows, min(uint64(workers), p.TileWords/p.Columns)*p.Columns))
	return fileFFTBackend[Word]{Degrees: m.TaylorDegrees,
		Vectors: func(data []Word, columns, inverse bool, first, count uint64) error {
			var err error
			switch v := any(data).(type) {
			case []uint32:
				_, err = m.ApplyVectors32(v, scratch, workers, columns, inverse, first, count)
			case []uint64:
				_, err = m.ApplyVectors64(v, scratch, workers, columns, inverse, first, count)
			}
			return err
		},
		Window: func(data []Word, level int, q bool, block, first, count uint64) error {
			tile := cpp.TaylorWindow{Level: level, Quotient: q, Block: block, First: first, Count: count}
			var err error
			switch v := any(data).(type) {
			case []uint32:
				_, err = m.ApplyTaylorWindow32(v, workers, tile)
			case []uint64:
				_, err = m.ApplyTaylorWindow64(v, workers, tile)
			}
			return err
		},
		Blocks: func(data []Word, first, end int, inverse bool) error {
			var err error
			switch v := any(data).(type) {
			case []uint32:
				_, err = m.ApplyTaylorBlocks32(v, workers, first, end, inverse)
			case []uint64:
				_, err = m.ApplyTaylorBlocks64(v, workers, first, end, inverse)
			}
			return err
		},
	}
}

func fileFFTWordBytes[Word transposeWord](values []Word, width uint64) []byte {
	raw := make([]byte, uint64(len(values))*width)
	for j, v := range values {
		if width == 4 {
			binary.LittleEndian.PutUint32(raw[uint64(j)*width:], uint32(v))
		} else {
			binary.LittleEndian.PutUint64(raw[uint64(j)*width:], uint64(v))
		}
	}
	return raw
}

func checkFileFFTCPU[Word transposeWord](t *testing.T, s, dim int) {
	t.Helper()
	poly, err := BinaryPolynomial(s)
	if err != nil {
		t.Fatal(err)
	}
	field, err := newWideOrbitField(s, poly)
	if err != nil {
		t.Fatal(err)
	}
	n := uint64(1) << uint(dim)
	width := uint64(4)
	if s > 16 {
		width = 8
	}
	m, err := cpp.NewWideMatrix(s, poly, dim, dim/2)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	input, want := make([]Word, n), make([]Word, n)
	mask := uint64(1)<<uint(2*s) - 1
	for j := range input {
		input[j] = Word(uint64(j+1) * 0x9e3779b97f4a7c15 & mask)
	}
	// Independent scalar Horner evaluates all canonical points; no native
	// metadata or FFT is used to establish expected forward values.
	for j := range want {
		var out uint64
		for k := len(input) - 1; k >= 0; k-- {
			out = field.mul(out, uint64(j)) ^ uint64(input[k])
		}
		want[j] = Word(out)
	}
	for _, reads := range []string{"packed", "coalesced"} {
		for _, fused := range []int{0, 1, 2} {
			p, err := newFileFFTPlan(fileFFTOptions{Elements: n, Width: width, TileBytes: 64 * width, TransposeEdge: 4, HostLimit: 4096, FuseLevels: fused, TaylorReads: reads})
			if err != nil {
				t.Fatal(err)
			}
			directory := t.TempDir()
			aPath, bPath := filepath.Join(directory, "first"), filepath.Join(directory, "second")
			if err = os.WriteFile(aPath, fileFFTWordBytes(input, width), 0600); err != nil {
				t.Fatal(err)
			}
			a, err := os.OpenFile(aPath, os.O_RDWR, 0600)
			if err != nil {
				t.Fatal(err)
			}
			b, err := os.OpenFile(bPath, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
			if err != nil {
				t.Fatal(err)
			}
			backend := cpuFileFFTBackend[Word](m, p, 4)
			phases := map[string]bool{}
			for _, inverse := range []bool{false, true} {
				stats, e := applyFileFFT(p, a, b, inverse, backend, func(phase string, done, total uint64) {
					phases[phase] = true
					if done > total {
						t.Fatal("progress")
					}
				})
				if e != nil {
					t.Fatal("file FFT", s, dim, fused, inverse, e)
				}
				raw, e := os.ReadFile(aPath)
				if e != nil {
					t.Fatal(e)
				}
				expected := want
				if inverse {
					expected = input
				}
				if !reflect.DeepEqual(raw, fileFFTWordBytes(expected, width)) {
					t.Fatal("file FFT/Horner/inverse mismatch", s, dim, fused, inverse)
				}
				if stats.ReadBytes < 4*n*width || stats.WriteBytes < 4*n*width {
					t.Fatal("missing file stages", stats)
				}
			}
			if !phases["file-columns"] || !phases["file-rows"] || !phases["file-transpose-columns"] || (fused > 0 && !phases["file-Taylor-fused"]) {
				t.Fatal("missing stages", phases)
			}
			if _, err = applyFileFFT(p, a, a, false, backend, nil); err == nil {
				t.Fatal("aliased files")
			}
			a.Close()
			b.Close()
		}
	}
}
func TestStreamingFileFFTCPU(t *testing.T) {
	for _, tc := range [][2]int{{4, 8}, {6, 7}, {16, 8}} {
		t.Run(fmt.Sprint(tc), func(t *testing.T) { checkFileFFTCPU[uint32](t, tc[0], tc[1]) })
	}
	checkFileFFTCPU[uint64](t, 18, 8)
}

func checkFileFFTSaved(path string, expected []byte) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if !reflect.DeepEqual(raw, expected) {
		return "", fmt.Errorf("file FFT saved bytes differ: %s", path)
	}
	return fmt.Sprintf("%x", sha256.Sum256(raw)), nil
}
