package liftrs

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func writeFieldFFTFixture(path string, raw []byte, bits int) error {
	if bits == 0 {
		return os.WriteFile(path, raw, 0600)
	}
	p, e := newFieldByteLayout(bits)
	if e != nil {
		return e
	}
	packed := make([]byte, uint64(len(raw))/p.native*p.stored)
	if e = p.encode(raw, packed); e != nil {
		return e
	}
	return os.WriteFile(path, packed, 0600)
}
func readFieldFFTFixture(path string, nativeBytes uint64, bits int) ([]byte, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	r, e := newFieldRegion(f, 0, nativeBytes, bits)
	if e != nil {
		return nil, e
	}
	raw := make([]byte, nativeBytes)
	_, e = r.ReadAt(raw, 0)
	return raw, e
}

func TestStreamingByteFieldsView(t *testing.T) {
	for _, bits := range []int{4, 20, 32, 34, 36, 40} {
		p, e := newFieldByteLayout(bits)
		if e != nil {
			t.Fatal(e)
		}
		raw := make([]byte, 16*p.native)
		for j := uint64(0); j < 16; j++ {
			value := (j * 0x9e3779b97f4a7c15) & ((uint64(1) << uint(bits)) - 1)
			if j == 0 {
				value = (uint64(1) << uint(bits)) - 1
			}
			if p.native == 4 {
				binary.LittleEndian.PutUint32(raw[j*p.native:], uint32(value))
			} else {
				binary.LittleEndian.PutUint64(raw[j*p.native:], value)
			}
		}
		packed := make([]byte, 16*p.stored)
		if e = p.encode(raw, packed); e != nil {
			t.Fatal(e)
		}
		guard := bytes.Repeat([]byte{231}, 17)
		contents := append(append(append(append([]byte{}, guard...), packed...), packed...), guard...)
		path := filepath.Join(t.TempDir(), "fields")
		if e = os.WriteFile(path, contents, 0600); e != nil {
			t.Fatal(e)
		}
		f, e := os.OpenFile(path, os.O_RDWR, 0600)
		if e != nil {
			t.Fatal(e)
		}
		a, e := newFieldRegion(f, 17, uint64(len(raw)), bits)
		if e != nil {
			t.Fatal(e)
		}
		b, e := newFieldRegion(f, 17+uint64(len(packed)), uint64(len(raw)), bits)
		if e != nil {
			t.Fatal(e)
		}
		if e = checkFileRegions(a, b); e != nil {
			t.Fatal("physical adjacency", bits, e)
		}
		overlap := b
		overlap.offset--
		if e = checkFileRegions(a, overlap); e == nil {
			t.Fatal("physical overlap admitted")
		}
		decoded := make([]byte, len(raw))
		if _, e = a.ReadAt(decoded, 0); e != nil || !bytes.Equal(raw, decoded) {
			t.Fatal("decode", bits, e)
		}
		if a.storedBytes(uint64(len(raw))) != uint64(len(packed)) {
			t.Fatal("physical accounting")
		}
		if _, e = a.ReadAt(decoded, 1); e == nil {
			t.Fatal("unaligned logical read")
		}
		if _, e = a.WriteAt(raw, 0); e != nil {
			t.Fatal(e)
		}
		same, e := os.ReadFile(path)
		if e != nil || !bytes.Equal(same, contents) {
			t.Fatal("sibling/guard changed", e)
		}
		if bits < int(8*p.native) {
			bad := bytes.Clone(raw)
			if p.native == 4 {
				binary.LittleEndian.PutUint32(bad, uint32(1)<<uint(bits))
			} else {
				binary.LittleEndian.PutUint64(bad, uint64(1)<<uint(bits))
			}
			if _, e = a.WriteAt(bad, 0); e == nil {
				t.Fatal("overflow admitted")
			}
			same, _ = os.ReadFile(path)
			if !bytes.Equal(same, contents) {
				t.Fatal("invalid write mutated backing")
			}
		}
		if bits%8 != 0 {
			if _, e = f.WriteAt([]byte{255}, 17+int64(p.stored)-1); e != nil {
				t.Fatal(e)
			}
			if _, e = a.ReadAt(decoded, 0); e == nil {
				t.Fatal("nonzero padding admitted")
			}
		}
		f.Close()
	}
}

func TestStreamingByteFieldsCapacity(t *testing.T) {
	for _, s := range []int{16, 17, 18} {
		h := streamingFixture(s)
		h.Version = 2
		if s > 16 {
			h.Version = 3
		}
		scalingCodeLayout(&h)
		o := clientFixtureOptions(h, "cpu")
		o.DiskMode = "reuse"
		o.FieldPacking = "byte"
		o.Prefix.InPlace = true
		o.Full.InPlace = true
		o.Prefix.FieldBits = 2 * s
		o.Full.FieldBits = 2 * s
		o.Output.Consume = true
		o.Output.RecordPacking = "byte"
		o.Output.FieldBits = 2 * s
		o.Output.BucketBits = 12
		p, e := newFileClientPlan(h, o)
		want := uint64(5)
		if s == 18 {
			want = 6
		}
		if e != nil || p.WorkspaceBytes != want*h.N {
			t.Fatal("packed full plan", s, p, e)
		}
		// Native in-memory transpose tile ledger plus a conversion tile, not packed RAM.
		if p.Full.HostPayloadBytes != 5*p.Full.TileWords*uint64(h.ExtensionBytes) {
			t.Fatal("conversion scratch omitted")
		}
		o.Full.FieldBits = 0
		if _, e = newFileClientPlan(h, o); e == nil {
			t.Fatal("inconsistent field views")
		}
	}
}

// Only a fresh job-owned directory is eligible for explicit schedule reuse.
// Each call rewrites the same deterministic input/oracle before measurement.
func prepareFileFFTDirectory(directory string, reuse bool) error {
	if reuse {
		return os.MkdirAll(directory, 0700)
	}
	return os.Mkdir(directory, 0700)
}

func TestStreamingMemoryFixtureDirectory(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "owned")
	if err := prepareFileFFTDirectory(directory, false); err != nil {
		t.Fatal(err)
	}
	if err := prepareFileFFTDirectory(directory, false); err == nil {
		t.Fatal("unexpected reuse")
	}
	if err := prepareFileFFTDirectory(directory, true); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(directory, "not-a-directory")
	if err := os.WriteFile(file, []byte{1}, 0600); err != nil {
		t.Fatal(err)
	}
	if err := prepareFileFFTDirectory(file, true); err == nil {
		t.Fatal("non-directory accepted")
	}
}
