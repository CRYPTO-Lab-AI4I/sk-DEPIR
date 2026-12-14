package liftrs

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func spectrumRowsBytes[Word transposeWord](t *testing.T, values []Word) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := binary.Write(&out, binary.LittleEndian, values); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// A nontrivial row operator and an independent expected value expose row-origin,
// ordering and stored-I/O errors without requiring CUDA or native arithmetic.
func checkSpectrumRowsFusion[Word transposeWord](t *testing.T, width uint64, fieldBits int, inPlace bool, n, vectorWords uint64) {
	t.Helper()
	p, err := newFileFFTPlan(fileFFTOptions{Elements: n, Width: width, FieldBits: fieldBits, TileBytes: 64 * width, TransposeEdge: 4, HostLimit: 8192, InPlace: inPlace, VectorWords: vectorWords})
	if err != nil {
		t.Fatal(err)
	}
	values, source, want := make([]Word, n), make([]Word, n), make([]Word, n)
	high := Word(1) << 15
	if width == 8 {
		high = Word(1) << 35
	}
	for j := range values {
		values[j] = Word(j+1) | high
		source[j] = Word(j*3 + 7)
		want[j] = values[j] ^ source[j]
	}
	mask := func(row uint64) Word { return Word((row + 1) * 193) }
	backend := fileFFTBackend[Word]{Degrees: func(int) ([]uint64, error) { return nil, nil },
		Window: func([]Word, int, bool, uint64, uint64, uint64) error { return nil },
		Vectors: func(data []Word, columns, inverse bool, first, count uint64) error {
			if !columns {
				for row := uint64(0); row < count; row++ {
					for col := uint64(0); col < p.Columns; col++ {
						data[col*count+row] ^= mask(first + row)
					}
				}
			}
			return nil
		}}
	var previous fileSpectrumProductStats
	for _, fused := range []bool{false, true} {
		directory := t.TempDir()
		path := filepath.Join(directory, "work")
		if err = writeFieldFFTFixture(path, spectrumRowsBytes(t, values), fieldBits); err != nil {
			t.Fatal(err)
		}
		work, e := os.OpenFile(path, os.O_RDWR, 0600)
		if e != nil {
			t.Fatal(e)
		}
		scratch, e := os.OpenFile(filepath.Join(directory, "scratch"), os.O_CREATE|os.O_RDWR, 0600)
		if e != nil {
			t.Fatal(e)
		}
		raw := append(make([]byte, 53), spectrumRowsBytes(t, source)...)
		var offset uint64
		product := func(left, right []Word) error {
			for j := range left {
				index := offset + uint64(j)
				if left[j] != values[index]^mask(index/p.Columns) || right[j] != source[index] {
					return fmt.Errorf("row origin/product order at %d", index)
				}
				left[j] ^= right[j]
			}
			offset += uint64(len(left))
			return nil
		}
		stats, e := fileSpectrumProduct(p, work, scratch, bytes.NewReader(raw), 53, backend, product, nil, fused)
		work.Close()
		scratch.Close()
		if e != nil || offset != n {
			t.Fatal(fused, e, offset)
		}
		got, e := readFieldFFTFixture(path, n*width, fieldBits)
		if e != nil || !bytes.Equal(got, spectrumRowsBytes(t, want)) {
			t.Fatal("independent product", fused, e)
		}
		if fused {
			if stats.Forward.Rows != 0 || stats.Inverse.Rows != 0 {
				t.Fatal("duplicate row phase")
			}
			oldRead := previous.Forward.ReadBytes + previous.Product.ReadBytes + previous.Inverse.ReadBytes
			newRead := stats.Forward.ReadBytes + stats.Product.ReadBytes + stats.Inverse.ReadBytes
			oldWrite := previous.Forward.WriteBytes + previous.Product.WriteBytes + previous.Inverse.WriteBytes
			newWrite := stats.Forward.WriteBytes + stats.Product.WriteBytes + stats.Inverse.WriteBytes
			saved := 2 * n * p.Options.storedWidth()
			if oldRead-newRead != saved || oldWrite-newWrite != saved {
				t.Fatal("exact boundary savings", oldRead, newRead, oldWrite, newWrite, saved)
			}
		}
		previous = stats
	}
}

func TestStreamingSpectrumRowsFusion(t *testing.T) {
	for _, n := range []uint64{128, 256} {
		for _, inPlace := range []bool{false, true} {
			for _, limit := range []uint64{0, 16} {
				checkSpectrumRowsFusion[uint32](t, 4, 0, inPlace, n, limit)
				checkSpectrumRowsFusion[uint64](t, 8, 0, inPlace, n, limit)
				checkSpectrumRowsFusion[uint64](t, 8, 36, inPlace, n, limit)
			}
		}
	}
}

func TestStreamingSpectrumRowsErrors(t *testing.T) {
	p, err := newFileFFTPlan(fileFFTOptions{Elements: 64, Width: 8, TileBytes: 256, TransposeEdge: 4, HostLimit: 2048})
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	path := filepath.Join(directory, "work")
	original := make([]byte, 64*8)
	if err = os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	work, err := os.OpenFile(path, os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer work.Close()
	scratch, err := os.OpenFile(filepath.Join(directory, "scratch"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer scratch.Close()
	sentinel := errors.New("row failure")
	backend := fileFFTBackend[uint64]{Degrees: func(int) ([]uint64, error) { return nil, nil }, Window: func([]uint64, int, bool, uint64, uint64, uint64) error { return nil },
		Vectors: func(_ []uint64, columns, _ bool, _, _ uint64) error {
			if !columns {
				return sentinel
			}
			return nil
		}}
	calls := 0
	product := func([]uint64, []uint64) error { calls++; return nil }
	if _, err = fileSpectrumProduct(p, work, scratch, work, 0, backend, product, nil, true); err == nil {
		t.Fatal("source alias")
	}
	if _, err = fileSpectrumProduct(p, work, scratch, bytes.NewReader(original[:1]), 0, backend, product, nil, true); err == nil {
		t.Fatal("short source")
	}
	stats, err := fileSpectrumProduct(p, work, scratch, bytes.NewReader(original), 0, backend, product, nil, true)
	if !errors.Is(err, sentinel) || calls != 0 || stats.Product.WriteCalls != 0 {
		t.Fatal("failed row committed product", err, calls, stats)
	}
	got, _ := os.ReadFile(path)
	if !bytes.Equal(got, original) {
		t.Fatal("failed tile changed input")
	}
}

func TestStreamingSpectrumRowsPlan(t *testing.T) {
	for _, bits := range []int{32, 36} {
		width := uint64(4)
		if bits > 32 {
			width = 8
		}
		for _, packed := range []bool{false, true} {
			fieldBits := 0
			if packed {
				fieldBits = bits
			}
			p, err := newFileFFTPlan(fileFFTOptions{Elements: 1 << 20, Width: width, FieldBits: fieldBits, TileBytes: (1 << 16) * width, TransposeEdge: 128, HostLimit: 4 << 20, FuseLevels: 5, InPlace: true})
			tiles := uint64(4)
			if packed {
				tiles++
			}
			if err != nil || p.Columns != 1024 || p.TileWords != 1<<16 || p.HostPayloadBytes != tiles*(1<<16)*width {
				t.Fatal("composed suite resource geometry", p, err)
			}
		}
	}
}
