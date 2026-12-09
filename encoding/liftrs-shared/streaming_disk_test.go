package liftrs

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestStreamingDiskReuseTranspose(t *testing.T) {
	for _, width := range []uint64{4, 8} {
		for _, shape := range [][2]uint64{{4, 4}, {8, 4}, {4, 8}, {16, 16}, {32, 16}, {16, 32}} {
			rows, cols := shape[0], shape[1]
			n := rows * cols
			input := make([]byte, n*width)
			for j := uint64(0); j < n; j++ {
				if width == 4 {
					binary.LittleEndian.PutUint32(input[j*width:], uint32(j*97+3))
				} else {
					binary.LittleEndian.PutUint64(input[j*width:], j*0x9e3779b97f4a7c15+3)
				}
			}
			guard := bytes.Repeat([]byte{231}, 37)
			path := filepath.Join(t.TempDir(), "matrix")
			original := append(append(append([]byte{}, guard...), input...), guard...)
			if err := os.WriteFile(path, original, 0600); err != nil {
				t.Fatal(err)
			}
			f, err := os.OpenFile(path, os.O_RDWR, 0600)
			if err != nil {
				t.Fatal(err)
			}
			region, err := newFileRegion(f, uint64(len(guard)), n*width)
			if err != nil {
				t.Fatal(err)
			}
			p, err := newFileTransposePlan(rows, cols, width, 4, 4, 4096)
			if err != nil {
				t.Fatal(err)
			}
			stats, err := transposeFileInPlace(p, region, nil)
			if err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			for r := uint64(0); r < rows; r++ {
				for c := uint64(0); c < cols; c++ {
					if !bytes.Equal(got[uint64(len(guard))+(c*rows+r)*width:][:width], input[(r*cols+c)*width:][:width]) {
						t.Fatal("transpose coordinates", shape, width)
					}
				}
			}
			passes := uint64(1)
			if rows != cols {
				passes = 2
			}
			if min(rows, cols) == 4 {
				calls := uint64(1)
				if rows != cols {
					calls = 10
				}
				if stats.ReadCalls != calls || stats.WriteCalls != calls {
					t.Fatal("whole square was split into row calls", stats)
				}
			}
			if stats.ReadBytes != passes*n*width || stats.WriteBytes != passes*n*width {
				t.Fatal("transpose traffic", stats)
			}
			back, _ := newFileTransposePlan(cols, rows, width, 4, 4, 4096)
			if _, err = transposeFileInPlace(back, region, nil); err != nil {
				t.Fatal(err)
			}
			got, err = os.ReadFile(path)
			if err != nil || !bytes.Equal(got, original) {
				t.Fatal("inverse/sibling guard", err)
			}
			f.Close()
		}
	}
}

func checkStreamingDiskReuseOutput(t *testing.T, packing string) {
	o := outputTestPlan(t, "bucket").Options
	o.Consume = true
	o.RecordPacking = packing
	o.HostLimit = 32768
	p, err := newFileOutputPlan(outputTestPlan(t, "bucket").Header, o)
	if err != nil {
		t.Fatal(err)
	}
	a, b, values := outputTestFiles(t)
	var sink bytes.Buffer
	stats, err := fileCanonicalPacked(p, a, b, &sink, outputTestTag, nil)
	if err != nil {
		t.Fatal(err)
	}
	word := make([]uint32, 256)
	for j, v := range values[:255] {
		word[255-j] = v
		word[0] ^= v
	}
	if !bytes.Equal(sink.Bytes(), canonicalPackedOracle(word, 4)) || stats.SHA256 == "" {
		t.Fatal("consuming packed bytes")
	}
	if stats.PeakWorkBytes > 8*p.Header.N || stats.PeakWorkAndOutputBytes > 8*p.Header.N || stats.ChunkRelocationBytes == 0 {
		t.Fatal("peak/reclamation ledger", stats)
	}
	for _, f := range []*os.File{a, b} {
		info, err := f.Stat()
		if err != nil || info.Size() != 0 {
			t.Fatal("consumed file", err)
		}
	}
	for _, kind := range []string{"duplicate", "checksum", "sink"} {
		a, b, _ = outputTestFiles(t)
		tag := outputTestTag
		if kind == "duplicate" {
			tag = func(v []uint32, tags []uint64, first uint64) (uint32, error) {
				parity, e := outputTestTag(v, tags, first)
				for j, r := range tags {
					key := r >> 4
					tags[j] = ((key &^ 15) << 4) | (r & 15)
				}
				return parity, e
			}
		}
		corrupt := false
		notice := func(phase string, done, total uint64) {
			if kind == "checksum" && phase == "canonical-consume-pack" && done == 0 {
				raw := []byte{0}
				if _, e := b.ReadAt(raw, 0); e != nil {
					t.Fatal(e)
				}
				raw[0] ^= 1
				if _, e := b.WriteAt(raw, 0); e != nil {
					t.Fatal(e)
				}
				corrupt = true
			}
		}
		var destination io.Writer = io.Discard
		if kind == "sink" {
			destination = failingPackedSink{}
		}
		bad, e := fileCanonicalPacked(p, a, b, destination, tag, notice)
		if e == nil || bad.SHA256 != "" {
			t.Fatal("failure published digest", kind, e)
		}
		if kind == "checksum" && !corrupt {
			t.Fatal("corruption not exercised")
		}
		if kind == "sink" && !errors.Is(e, io.ErrShortWrite) {
			t.Fatal(e)
		}
	}
}

// Default source bindings must keep the original JSON bytes: adding a false
// option must not invalidate previously committed output on recovery.
func TestStreamingDiskReuseLegacyJSON(t *testing.T) {
	h := streamingFixture(16)
	h.Version = 2
	scalingCodeLayout(&h)
	p, e := newFileClientPlan(h, clientFixtureOptions(h, "cpu"))
	if e != nil {
		t.Fatal(e)
	}
	raw, e := json.Marshal(p)
	if e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"DiskMode", "InPlace", "Consume", "RecordPacking", "FieldPacking", "FieldBits"} {
		if bytes.Contains(raw, []byte(`"`+name+`"`)) {
			t.Fatal("default binding gained field", name)
		}
	}
}

func TestStreamingDiskReuseOutput(t *testing.T)   { checkStreamingDiskReuseOutput(t, "") }
func TestStreamingByteRecordsOutput(t *testing.T) { checkStreamingDiskReuseOutput(t, "byte") }
