package liftrs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStreamingTransposeReaders(t *testing.T) {
	for _, bits := range []int{0, 14, 36} {
		width := uint64(4)
		if bits == 36 {
			width = 8
		}
		for _, readers := range []int{0, 4, 16} {
			rows, columns := uint64(32), uint64(64)
			file, err := os.Create(filepath.Join(t.TempDir(), "matrix"))
			if err != nil {
				t.Fatal(err)
			}
			region, err := newFieldRegion(file, 0, rows*columns*width, bits)
			if err == nil {
				t.Fatal("unsized region")
			}
			stored := width
			if bits != 0 {
				stored = uint64((bits + 7) / 8)
			}
			if err = file.Truncate(int64(rows * columns * stored)); err != nil {
				t.Fatal(err)
			}
			region, err = newFieldRegion(file, 0, rows*columns*width, bits)
			if err != nil {
				t.Fatal(err)
			}
			input := make([]byte, rows*columns*width)
			for j := uint64(0); j < rows*columns; j++ {
				input[j*width] = byte(j % 251)
			}
			if _, err = region.WriteAt(input, 0); err != nil {
				t.Fatal(err)
			}
			plan, err := newFileTransposePlan(rows, columns, width, 8, 8, 2*8*8*width)
			if err != nil {
				t.Fatal(err)
			}
			stats, err := transposeFileInPlaceReaders(plan, region, nil, false, readers)
			if err != nil {
				t.Fatal(err)
			}
			got := make([]byte, len(input))
			if _, err = region.ReadAt(got, 0); err != nil {
				t.Fatal(err)
			}
			for row := uint64(0); row < rows; row++ {
				for col := uint64(0); col < columns; col++ {
					for b := uint64(0); b < width; b++ {
						if got[(col*rows+row)*width+b] != input[(row*columns+col)*width+b] {
							t.Fatal("row result", bits, readers, row, col)
						}
					}
				}
			}
			if stats.ReadBytes != 2*rows*columns*stored || stats.WriteBytes != stats.ReadBytes {
				t.Fatal("I/O changed", stats)
			}
			back, _ := newFileTransposePlan(columns, rows, width, 8, 8, 2*8*8*width)
			if _, err = transposeFileInPlaceReaders(back, region, nil, false, readers); err != nil {
				t.Fatal(err)
			}
			if _, err = region.ReadAt(got, 0); err != nil {
				t.Fatal(err)
			}
			for j := range got {
				if got[j] != input[j] {
					t.Fatal("inverse")
				}
			}
			file.Close()
		}
	}
}

func TestStreamingTransposeReaderAdmission(t *testing.T) {
	base := fileFFTOptions{Elements: 1 << 18, Width: 8, FieldBits: 36, TileBytes: 1 << 20, TransposeEdge: 128, HostLimit: 32 << 20, InPlace: true}
	serial, e := newFileFFTPlan(base)
	if e != nil {
		t.Fatal(e)
	}
	base.TransposeReaders = 16
	parallel, e := newFileFFTPlan(base)
	if e != nil {
		t.Fatal(e)
	}
	want := uint64(16*128*5 + 64*128 + 16*(16<<10))
	if parallel.TransposeReadBytes != want || parallel.HostPayloadBytes != serial.HostPayloadBytes+want {
		t.Fatal("reader reserve", parallel, want)
	}
	base.HostLimit = parallel.HostPayloadBytes - 1
	if _, e = newFileFFTPlan(base); e == nil {
		t.Fatal("tight reader cap admitted")
	}
	base.HostLimit = 32 << 20
	base.InPlace = false
	if _, e = newFileFFTPlan(base); e == nil {
		t.Fatal("out-of-place reader option ignored")
	}
	base.InPlace = true
	base.TransposeReaders = 17
	if _, e = newFileFFTPlan(base); e == nil {
		t.Fatal("unbounded readers")
	}
}

func TestStreamingTransposeReaderErrorJoin(t *testing.T) {
	f, e := os.Create(filepath.Join(t.TempDir(), "failed"))
	if e != nil {
		t.Fatal(e)
	}
	f.Truncate(512)
	region, e := newFileRegion(f, 0, 512)
	if e != nil {
		t.Fatal(e)
	}
	f.Close()
	pool := newTransposeReadPool(region, 4, 8, 16)
	if _, e = pool.read(make([]byte, 4*4*8), 0, 8*8, 8); e == nil {
		t.Fatal("closed file accepted")
	}
	pool.close()
}

func TestStreamingTransposeReaderCostKey(t *testing.T) {
	var options StreamingClientOptions
	before := rangeModelKey(ScalingCodeHeader{}, options, 4096, 4096)
	options.Full.TransposeReaders = 4
	if before == rangeModelKey(ScalingCodeHeader{}, options, 4096, 4096) {
		t.Fatal("reader count missing from range cost identity")
	}
}
