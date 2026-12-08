package liftrs

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"testing"
)

type transposeMemory []byte

func (m transposeMemory) ReadAt(p []byte, offset int64) (int, error) {
	if offset < 0 || offset >= int64(len(m)) {
		return 0, io.EOF
	}
	n := copy(p, m[offset:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}
func (m transposeMemory) WriteAt(p []byte, offset int64) (int, error) {
	if offset < 0 || offset >= int64(len(m)) {
		return 0, io.ErrShortWrite
	}
	n := copy(m[offset:], p)
	if n < len(p) {
		return n, io.ErrShortWrite
	}
	return n, nil
}

func TestStreamingFileTranspose(t *testing.T) {
	for _, width := range []uint64{4, 8} {
		for _, shape := range [][4]uint64{{1, 1, 1, 1}, {1, 73, 1, 32}, {77, 1, 32, 1}, {31, 33, 7, 11}, {65, 97, 32, 64}, {31, 33, 7, 33}, {31, 33, 31, 11}, {31, 33, 31, 33}} {
			rows, columns := shape[0], shape[1]
			p, err := newFileTransposePlan(rows, columns, width, shape[2], shape[3], 64<<20)
			if err != nil {
				t.Fatal(err)
			}
			// Independent call expectations cover full spans and partial tail bands.
			readCalls, writeCalls := rows*((columns+shape[3]-1)/shape[3]), columns*((rows+shape[2]-1)/shape[2])
			if shape[3] == columns {
				readCalls = (rows + shape[2] - 1) / shape[2]
			}
			if shape[2] == rows {
				writeCalls = (columns + shape[3] - 1) / shape[3]
			}
			if p.ReadCalls != readCalls || p.WriteCalls != writeCalls {
				t.Fatal("coalesced I/O plan", shape, p)
			}
			input, output := make(transposeMemory, p.Bytes), make(transposeMemory, p.Bytes)
			for j := range input {
				input[j] = byte(j*179 + 73)
			}
			var previous uint64
			stats, err := transposeWordFile(p, input, output, func(done, total uint64) {
				if done < previous || done > total || total != rows*columns {
					t.Fatal("progress")
				}
				previous = done
			})
			if err != nil || previous != rows*columns || stats.ReadCalls != p.ReadCalls || stats.WriteCalls != p.WriteCalls || stats.ReadBytes != p.Bytes || stats.WriteBytes != p.Bytes {
				t.Fatal("transpose/traffic", shape, stats, err)
			}
			for r := uint64(0); r < rows; r++ {
				for c := uint64(0); c < columns; c++ {
					a, b := (r*columns+c)*width, (c*rows+r)*width
					if !bytes.Equal(input[a:a+width], output[b:b+width]) {
						t.Fatal("coordinate bytes differ", shape, r, c)
					}
				}
			}
			back, _ := newFileTransposePlan(columns, rows, width, shape[3], shape[2], 64<<20)
			recovered := make(transposeMemory, p.Bytes)
			if _, err = transposeWordFile(back, output, recovered, nil); err != nil || !bytes.Equal(input, recovered) {
				t.Fatal("inverse", err)
			}
		}
	}
}

type failingTransposeIO struct{ err error }

func (f failingTransposeIO) ReadAt(p []byte, offset int64) (int, error)  { return 0, f.err }
func (f failingTransposeIO) WriteAt(p []byte, offset int64) (int, error) { return 0, f.err }

func TestStreamingFileTransposeAdmission(t *testing.T) {
	for _, args := range [][6]uint64{{0, 2, 4, 1, 1, 8}, {2, 2, 3, 1, 1, 8}, {2, 2, 4, 0, 1, 8}, {2, 2, 4, 3, 1, 64}, {2, 2, 4, 2, 2, 31}, {math.MaxUint64, 2, 8, 1, 1, 16}} {
		if _, err := newFileTransposePlan(args[0], args[1], args[2], args[3], args[4], args[5]); err == nil {
			t.Fatal("bad plan", args)
		}
	}
	p, _ := newFileTransposePlan(2, 2, 8, 1, 1, 16)
	output := make(transposeMemory, p.Bytes)
	sentinel := errors.New("injected I/O error")
	for _, edge := range []uint64{1, 2} {
		p, _ := newFileTransposePlan(2, 2, 8, edge, edge, 64)
		for _, failure := range []error{nil, sentinel} {
			if _, err := transposeWordFile(p, failingTransposeIO{failure}, output, nil); err == nil || (failure != nil && !errors.Is(err, sentinel)) {
				t.Fatal("read failure lost", err)
			}
			if _, err := transposeWordFile(p, make(transposeMemory, p.Bytes), failingTransposeIO{failure}, nil); err == nil || (failure != nil && !errors.Is(err, sentinel)) {
				t.Fatal("write failure lost", err)
			}
		}
	}
	bad := p
	bad.ReadCalls++
	if _, err := transposeWordFile(bad, make(transposeMemory, p.Bytes), output, nil); err == nil {
		t.Fatal("mutated plan accepted")
	}
	path := filepath.Join(t.TempDir(), "source")
	if err := os.WriteFile(path, bytes.Repeat([]byte{79}, int(p.Bytes)), 0600); err != nil {
		t.Fatal(err)
	}
	source, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	same, err := os.OpenFile(path, os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer same.Close()
	if _, err = transposeWordFile(p, source, same, nil); err == nil {
		t.Fatal("inode alias accepted")
	}
	if err = same.Truncate(int64(p.Bytes) - 1); err != nil {
		t.Fatal(err)
	}
	if _, err = transposeWordFile(p, source, output, nil); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal("truncated file", err)
	}
}

// Abort after one real access beyond4 GiB without allocating a sparse giant
// file. Distinct fake stores derive/check each word from its full64-bit offset.
type virtualTranspose struct {
	t    *testing.T
	p    fileTransposePlan
	high bool
}

var transposeHighOffset = errors.New("high offset checked")

func (v *virtualTranspose) ReadAt(data []byte, offset int64) (int, error) {
	if offset > 1<<32 {
		v.high = true
		return 0, transposeHighOffset
	}
	for j := 0; j < len(data); j += 8 {
		binary.LittleEndian.PutUint64(data[j:], uint64(offset)/8+uint64(j)/8)
	}
	return len(data), nil
}
func (v *virtualTranspose) WriteAt(data []byte, offset int64) (int, error) {
	for j := 0; j < len(data); j += 8 {
		index := uint64(offset)/8 + uint64(j)/8
		column, row := index/v.p.Rows, index%v.p.Rows
		if binary.LittleEndian.Uint64(data[j:]) != row*v.p.Columns+column {
			v.t.Fatal("wide file coordinate")
		}
	}
	if offset > 1<<32 {
		v.high = true
		return 0, transposeHighOffset
	}
	return len(data), nil
}
func TestStreamingFileTransposeWideOffsets(t *testing.T) {
	p, err := newFileTransposePlan(1<<20, 1<<10, 8, 32, 32, 16<<10)
	if err != nil {
		t.Fatal(err)
	}
	v := &virtualTranspose{t: t, p: p}
	// Put the first tile at a destination column whose row band crosses4 GiB.
	// A skinny huge row count makes that happen in the first few hundred tiles.
	_, err = transposeWordFile(p, v, v, nil)
	if !errors.Is(err, transposeHighOffset) || !v.high {
		t.Fatal("missing wide offset", err)
	}
}

// ReaderAt permits EOF with a complete read, including at the final byte.
type fullEOFTransposeReader struct{ transposeMemory }

func (r fullEOFTransposeReader) ReadAt(p []byte, offset int64) (int, error) {
	n, err := r.transposeMemory.ReadAt(p, offset)
	if n == len(p) {
		return n, io.EOF
	}
	return n, err
}
func TestStreamingFileTransposeCompleteEOF(t *testing.T) {
	p, _ := newFileTransposePlan(2, 2, 4, 2, 2, 32)
	input := transposeMemory{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	output := make(transposeMemory, p.Bytes)
	if _, err := transposeWordFile(p, fullEOFTransposeReader{input}, output, nil); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(output, []byte{1, 2, 3, 4, 9, 10, 11, 12, 5, 6, 7, 8, 13, 14, 15, 16}) {
		t.Fatal("complete EOF layout")
	}
}
