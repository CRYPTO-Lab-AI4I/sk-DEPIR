package liftrs

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func outputTestPlan(t *testing.T, mode string) fileOutputPlan {
	t.Helper()
	h, _, err := canonicalScalingCodeHeader(4, 4, 17, 256)
	if err != nil {
		t.Fatal(err)
	}
	p, err := newFileOutputPlan(h, fileOutputOptions{Mode: mode, BucketBits: 4, TagBytes: 128, BucketBytes: 32, ChunkBytes: 13, HostLimit: 4096})
	if err != nil {
		t.Fatal(err)
	}
	return p
}
func outputTestTag(input []uint32, tags []uint64, first uint64) (uint32, error) {
	var parity uint32
	// Reverse nonzero canonical coordinates is a bijection that is deliberately
	// unrelated to native field stepping, isolating ordering/packing correctness.
	for j, v := range input {
		if v >= 16 {
			return 0, errors.New("bad coefficient")
		}
		tags[j] = ((255 - first - uint64(j)) << 4) | uint64(v)
		parity ^= v
	}
	return parity, nil
}
func outputTestFiles(t *testing.T) (*os.File, *os.File, []uint32) {
	t.Helper()
	directory := t.TempDir()
	values := make([]uint32, 256)
	raw := make([]byte, 1024)
	for j := range values {
		values[j] = uint32(j*7+3) & 15
		binary.LittleEndian.PutUint32(raw[j*4:], values[j])
	}
	aPath := filepath.Join(directory, "a")
	if err := os.WriteFile(aPath, raw, 0600); err != nil {
		t.Fatal(err)
	}
	a, err := os.OpenFile(aPath, os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.OpenFile(filepath.Join(directory, "b"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Close(); b.Close() })
	return a, b, values
}
func TestStreamingCanonicalOutput(t *testing.T) {
	for _, mode := range []string{"radix", "bucket"} {
		a, b, values := outputTestFiles(t)
		p := outputTestPlan(t, mode)
		var sink bytes.Buffer
		stats, err := fileCanonicalPacked(p, a, b, &sink, outputTestTag, nil)
		if err != nil {
			t.Fatal(mode, err)
		}
		word := make([]uint32, 256)
		for j, v := range values[:255] {
			word[255-j] = v
			word[0] ^= v
		}
		expected := make([]byte, 128)
		for j := range expected {
			expected[j] = byte(word[2*j] | word[2*j+1]<<4)
		}
		if !bytes.Equal(sink.Bytes(), expected) || stats.PackedBytes != 128 || stats.ReadBytes != p.ReadBytes || stats.WriteBytes != p.WriteBytes {
			t.Fatal("canonical bytes/traffic", mode, stats)
		}
	}
}

type failingPackedSink struct{}

func (failingPackedSink) Write(p []byte) (int, error) { return len(p) - 1, nil }
func TestStreamingCanonicalFailures(t *testing.T) {
	for _, mode := range []string{"radix", "bucket"} {
		p := outputTestPlan(t, mode)
		a, b, _ := outputTestFiles(t)
		if _, err := fileCanonicalPacked(p, a, a, io.Discard, outputTestTag, nil); err == nil {
			t.Fatal("work alias")
		}
		if _, err := fileCanonicalPacked(p, a, b, a, outputTestTag, nil); err == nil {
			t.Fatal("sink alias")
		}
		bad := func(input []uint32, tags []uint64, first uint64) (uint32, error) {
			sum, _ := outputTestTag(input, tags, first)
			for j := range tags {
				tags[j] &= 15
			}
			return sum, nil
		}
		if _, err := fileCanonicalPacked(p, a, b, io.Discard, bad, nil); err == nil {
			t.Fatal("duplicate keys")
		}
		a, b, _ = outputTestFiles(t)
		balanced := func(input []uint32, tags []uint64, first uint64) (uint32, error) {
			sum, e := outputTestTag(input, tags, first)
			for j, record := range tags {
				key := record >> 4
				key = (key >> 4) * 17
				tags[j] = (key << 4) | (record & 15)
			}
			return sum, e
		}
		if _, err := fileCanonicalPacked(p, a, b, io.Discard, balanced, nil); err == nil {
			t.Fatal("balanced digit counts hid duplicate keys")
		}
		a, b, _ = outputTestFiles(t)
		if _, err := fileCanonicalPacked(p, a, b, failingPackedSink{}, outputTestTag, nil); !errors.Is(err, io.ErrShortWrite) {
			t.Fatal("sink short write", err)
		}
	}
	p := outputTestPlan(t, "radix")
	for _, mutate := range []func(*fileOutputOptions){func(o *fileOutputOptions) { o.Mode = "auto" }, func(o *fileOutputOptions) { o.BucketBits = 13 }, func(o *fileOutputOptions) { o.TagBytes = 7 }, func(o *fileOutputOptions) { o.ChunkBytes = 0 }, func(o *fileOutputOptions) { o.HostLimit = 1 }} {
		o := p.Options
		mutate(&o)
		if _, err := newFileOutputPlan(p.Header, o); err == nil {
			t.Fatal("bad ordering admission")
		}
	}
}
func TestStreamingOutputCapacity(t *testing.T) {
	h, _, err := canonicalScalingCodeHeader(18, 5, 1<<33, 1<<36)
	if err != nil {
		t.Fatal(err)
	}
	o := fileOutputOptions{Mode: "radix", BucketBits: 8, TagBytes: 64 << 20, BucketBytes: 64 << 10, ChunkBytes: 64 << 10, HostLimit: 4 << 30}
	radix, err := newFileOutputPlan(h, o)
	if err != nil {
		t.Fatal(err)
	}
	o.Mode = "bucket"
	bucket, err := newFileOutputPlan(h, o)
	if err != nil {
		t.Fatal(err)
	}
	if radix.Passes != 5 || radix.HostPayloadBytes != 256<<20 || bucket.HostPayloadBytes != (1088<<20)+(64<<10) || radix.ReadBytes+radix.WriteBytes-bucket.ReadBytes-bucket.WriteBytes != 4<<40 {
		t.Fatal("s18 ordering model", radix, bucket)
	}
	o.HostLimit = 1 << 30
	if _, err = newFileOutputPlan(h, o); err == nil {
		t.Fatal("bucket peak omitted")
	}
}

// Bit-addressed reference differs from the streaming byte accumulator. It is
// deliberately only a small test oracle, never the bounded production sink.
func canonicalPackedOracle(values []uint32, s int) []byte {
	raw := make([]byte, (len(values)*s+7)/8)
	for j, v := range values {
		for bit := 0; bit < s; bit++ {
			position := j*s + bit
			raw[position/8] |= byte((v>>uint(bit))&1) << uint(position%8)
		}
	}
	return raw
}

func TestStreamingPackedWidths(t *testing.T) {
	for _, s := range []int{2, 4, 6, 16, 17, 18, 19, 20} {
		values := make([]uint32, 24)
		mask := uint32(1)<<uint(s) - 1
		for j := range values {
			values[j] = uint32(j+1) * 0x9e3779b9 & mask
		}
		values[0] = mask
		var sink bytes.Buffer
		stats := fileOutputStats{}
		hash := sha256.New()
		packed := packedFileSink{writer: &sink, buffer: make([]byte, 7), stats: &stats, hash: hash, s: uint(s)}
		for _, v := range values {
			if err := packed.value(v); err != nil {
				t.Fatal(err)
			}
		}
		if packed.bits != 0 {
			t.Fatal("whole-byte output carry", s)
		}
		if err := packed.flush(); err != nil {
			t.Fatal(err)
		}
		expected := canonicalPackedOracle(values, s)
		if !bytes.Equal(sink.Bytes(), expected) || stats.PackedBytes != uint64(len(expected)) {
			t.Fatal("wide bit packing", s)
		}
		if err := packed.value(mask + 1); err == nil {
			t.Fatal("base-field range", s)
		}
	}
}
