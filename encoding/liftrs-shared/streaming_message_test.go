package liftrs

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestStreamingPackedMessage(t *testing.T) {
	for s := 2; s <= 20; s++ {
		t.Run(fmt.Sprint(s), func(t *testing.T) {
			values := make([]uint32, 37)
			for j := range values {
				values[j] = uint32(j+1) * 0x9e3779b9 & ((1 << uint(s)) - 1)
			}
			path := filepath.Join(t.TempDir(), "packed")
			raw := canonicalPackedOracle(values, s) // Independent bit-address writer.
			if err := os.WriteFile(path, raw, 0600); err != nil {
				t.Fatal(err)
			}
			f, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			r, err := newPackedMessageReader(f, uint64(len(values)), s, 7, 128)
			if err != nil {
				t.Fatal(err)
			}
			for first := range values {
				for count := 1; count <= min(7, len(values)-first); count++ {
					out := make([]byte, 4*count)
					n, e := r.ReadAt(out, int64(4*first))
					if e != nil || n != len(out) {
						t.Fatal(n, e)
					}
					for j := 0; j < count; j++ {
						if binary.LittleEndian.Uint32(out[4*j:]) != values[first+j] {
							t.Fatal("value", s, first, count, j)
						}
					}
				}
			}
			for _, bad := range []struct {
				n      int
				offset int64
			}{{4, -1}, {4, 1}, {3, 0}, {32, 0}, {4, 4 * 37}} {
				if _, err = r.ReadAt(make([]byte, bad.n), bad.offset); err == nil {
					t.Fatal("bad extent")
				}
			}
			if _, err = newPackedMessageReader(f, uint64(len(values)), s, 7, 1); err == nil {
				t.Fatal("unadmitted staging")
			}
			if r.ReadBytes == 0 || r.ReadCalls == 0 {
				t.Fatal("missing physical counters")
			}
		})
	}
}
func TestStreamingPackedMessageMutation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input")
	if err := os.WriteFile(path, []byte{0x41, 0}, 0600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err = newPackedMessageReader(f, 3, 3, 3, 16); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, []byte{0x41, 0x80}, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = newPackedMessageReader(f, 3, 3, 3, 16); err == nil {
		t.Fatal("nonzero padding")
	}
	if err = os.WriteFile(path, []byte{0x41, 0}, 0600); err != nil {
		t.Fatal(err)
	}
	r, err := newPackedMessageReader(f, 3, 3, 3, 16)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Truncate(path, 1); err != nil {
		t.Fatal(err)
	}
	if _, err = r.ReadAt(make([]byte, 4), 0); err == nil {
		t.Fatal("mutated input")
	}
	if _, err = newPackedMessageReader(f, 3, 3, 3, 16); err == nil {
		t.Fatal("short source")
	}
}

// Test-only conversion from raw fixture slots; production clients already have
// a packed message and never create this expanded fixture array/file.
func writePackedMessageFixture(t *testing.T, path string, raw []byte, s int) []byte {
	t.Helper()
	values := make([]uint32, len(raw)/4)
	for j := range values {
		values[j] = binary.LittleEndian.Uint32(raw[j*4:])
	}
	packed := canonicalPackedOracle(values, s)
	if err := os.WriteFile(path, packed, 0600); err != nil {
		t.Fatal(err)
	}
	return packed
}
