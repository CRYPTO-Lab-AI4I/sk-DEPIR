package liftrs

import (
	"bytes"
	"io"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestStreamingFileRegions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "work")
	raw := bytes.Repeat([]byte{79}, 128)
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(path, os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	left, err := newFileRegion(file, 7, 32)
	if err != nil {
		t.Fatal(err)
	}
	right, err := newFileRegion(file, 39, 32)
	if err != nil {
		t.Fatal(err)
	}
	if err = checkFileRegions(left, right); err != nil {
		t.Fatal("adjacent regions", err)
	}
	overlap, _ := newFileRegion(file, 38, 32)
	if err = checkFileRegions(left, overlap); err == nil {
		t.Fatal("overlap")
	}
	if _, err = left.WriteAt([]byte{1, 2, 3}, 31); err != io.ErrShortWrite {
		t.Fatal("write outside region", err)
	}
	if _, err = left.ReadAt(make([]byte, 3), -1); err != io.ErrUnexpectedEOF {
		t.Fatal("negative offset", err)
	}
	if _, err = left.ReadAt(make([]byte, 3), 31); err != io.ErrUnexpectedEOF {
		t.Fatal("read past region", err)
	}
	for _, extent := range [][2]uint64{{0, 0}, {120, 9}, {math.MaxUint64, 1}, {math.MaxInt64, 1}} {
		if _, err = newFileRegion(file, extent[0], extent[1]); err == nil {
			t.Fatal("bad extent", extent)
		}
	}
	if _, err = left.WriteAt([]byte{1, 2, 3}, 0); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	copy(raw[7:10], []byte{1, 2, 3})
	if !bytes.Equal(got, raw) {
		t.Fatal("region damaged sibling/guard bytes")
	}
	if err = file.Truncate(40); err != nil {
		t.Fatal(err)
	}
	if err = checkFileRegions(left, right); err == nil {
		t.Fatal("truncated backing")
	}
}
