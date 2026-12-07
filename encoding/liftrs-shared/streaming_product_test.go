package liftrs

import (
	"bytes"
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestStreamingFilePointwise(t *testing.T) {
	for _, width := range []int{4, 8} {
		directory := t.TempDir()
		path := filepath.Join(directory, "work")
		original := bytes.Repeat([]byte{7}, 17*width)
		if err := os.WriteFile(path, original, 0600); err != nil {
			t.Fatal(err)
		}
		work, err := os.OpenFile(path, os.O_RDWR, 0600)
		if err != nil {
			t.Fatal(err)
		}
		source := bytes.NewReader(append([]byte{1, 2, 3}, bytes.Repeat([]byte{3}, 17*width)...))
		var progress uint64
		if width == 4 {
			stats, e := filePointwise[uint32](work, source, 3, 17, 5, 60, func(a, b []uint32) error {
				for j := range a {
					a[j] ^= b[j]
				}
				return nil
			}, func(done, total uint64) {
				progress = done
				if total != 17 {
					t.Fatal("total")
				}
			})
			if e != nil || stats.ReadCalls != 8 || stats.WriteCalls != 4 || stats.ReadBytes != 136 || stats.WriteBytes != 68 || stats.Pointwise <= 0 {
				t.Fatal("narrow product I/O", stats, e)
			}
		} else {
			stats, e := filePointwise[uint64](work, source, 3, 17, 5, 120, func(a, b []uint64) error {
				for j := range a {
					a[j] ^= b[j]
				}
				return nil
			}, func(done, total uint64) { progress = done })
			if e != nil || stats.ReadCalls != 8 || stats.WriteCalls != 4 || stats.ReadBytes != 272 || stats.WriteBytes != 136 {
				t.Fatal("wide product I/O", stats, e)
			}
		}
		if progress != 17 {
			t.Fatal("progress")
		}
		work.Close()
		got, e := os.ReadFile(path)
		if e != nil || !bytes.Equal(got, bytes.Repeat([]byte{4}, 17*width)) {
			t.Fatal("unaligned section/tail", e)
		}
	}
}
func TestStreamingFilePointwiseAdmission(t *testing.T) {
	path := filepath.Join(t.TempDir(), "work")
	original := bytes.Repeat([]byte{7}, 64)
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	work, err := os.OpenFile(path, os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer work.Close()
	apply := func(a, b []uint64) error { t.Fatal("bad input reached kernel"); return nil }
	for _, args := range [][4]uint64{{0, 8, 3, 71}, {math.MaxUint64, 8, 3, 72}, {0, 0, 3, 72}, {0, 8, 0, 72}, {0, 8, 9, 216}, {0, 9, 3, 72}} {
		if _, err = filePointwise[uint64](work, bytes.NewReader(original), args[0], args[1], args[2], args[3], apply, nil); err == nil {
			t.Fatal("bad section/cap/shape", args)
		}
	}
	if _, err = filePointwise[uint64](work, work, 0, 8, 3, 72, apply, nil); err == nil {
		t.Fatal("alias")
	}
	sentinel := errors.New("kernel failure")
	stats, err := filePointwise[uint64](work, bytes.NewReader(original), 0, 8, 3, 72, func(a, b []uint64) error { return sentinel }, nil)
	if !errors.Is(err, sentinel) || stats.WriteCalls != 0 {
		t.Fatal("callback error wrote output", stats, err)
	}
	if _, err = filePointwise[uint64](work, bytes.NewReader(original[:1]), 0, 8, 3, 72, apply, nil); err == nil {
		t.Fatal("short source")
	}
	got, _ := os.ReadFile(path)
	if !bytes.Equal(got, original) {
		t.Fatal("failed pre-write validation changed input")
	}
}
