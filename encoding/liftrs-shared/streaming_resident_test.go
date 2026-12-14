package liftrs

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestStreamingResidentExtent(t *testing.T) {
	original := make([]byte, 80)
	for j := range original {
		original[j] = byte(j)
	}
	backing := &vectorReadMemory{data: append([]byte(nil), original...)}
	r, err := newResidentExtent(backing, 13, 40, 17, nil)
	if err != nil {
		t.Fatal(err)
	}
	replacement := bytes.Repeat([]byte{199}, 25)
	if n, err := r.WriteAt(replacement, 18); n != 25 || err != nil {
		t.Fatal(n, err)
	}
	if !bytes.Equal(backing.data[13:30], original[13:30]) || !bytes.Equal(backing.data[30:43], replacement[12:]) {
		t.Fatal("cache versus backing split")
	}
	out := make([]byte, 40)
	if n, err := r.ReadAt(out, 13); n != 40 || err != nil {
		t.Fatal(n, err)
	}
	want := append([]byte(nil), original[13:53]...)
	copy(want[5:], replacement)
	if !bytes.Equal(out, want) {
		t.Fatal("mixed read")
	}
	before := r.snapshot()
	if _, err := r.WriteAt([]byte{1}, 12); err == nil {
		t.Fatal("lower bound")
	}
	if _, err := r.ReadAt(make([]byte, 41), 13); err == nil {
		t.Fatal("upper bound")
	}
	if r.snapshot() != before {
		t.Fatal("invalid I/O changed counters")
	}
	if err := r.flush(nil); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(backing.data[13:53], want) || !bytes.Equal(backing.data[:13], original[:13]) || !bytes.Equal(backing.data[53:], original[53:]) {
		t.Fatal("flush/sibling bounds")
	}
	stats := r.snapshot()
	if stats.LoadBytes != 17 || stats.FlushBytes != 17 || stats.CachedWriteBytes != 12 || stats.CachedReadBytes != 17 || stats.ReadBytes != 40 || stats.WriteBytes != 30 {
		t.Fatal("resident I/O accounting", stats)
	}
	if err := r.flush(nil); err != nil || r.snapshot() != stats {
		t.Fatal("clean flush writes again")
	}
}

func TestStreamingResidentFailures(t *testing.T) {
	memory := &vectorReadMemory{data: make([]byte, 32)}
	if _, err := newResidentExtent(memory, 0, 40, 40, nil); err == nil {
		t.Fatal("short preload accepted")
	}
	for _, bad := range []uint64{0, 33} {
		if _, err := newResidentExtent(memory, 0, 32, bad, nil); err == nil {
			t.Fatal("capacity accepted")
		}
	}
	r, err := newResidentExtent(memory, 0, 32, 32, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.WriteAt([]byte{7}, 0); err != nil {
		t.Fatal(err)
	}
	sentinel := errors.New("write failed")
	memory.writeError = sentinel
	if err := r.flush(nil); !errors.Is(err, sentinel) {
		t.Fatal("flush failure hidden", err)
	}
	memory.writeError = nil
	if err := r.flush(nil); err != nil || memory.data[0] != 7 {
		t.Fatal("dirty state lost", err)
	}
}

func TestStreamingResidentFlushError(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "input")
	if err := os.WriteFile(path, make([]byte, 256), 0600); err != nil {
		t.Fatal(err)
	}
	first, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := os.Create(filepath.Join(directory, "scratch"))
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	for _, ahead := range []bool{false, true} {
		p, err := newFileFFTPlan(fileFFTOptions{Elements: 64, Width: 4, TileBytes: 128, TransposeEdge: 2, HostLimit: 4096, InPlace: true, ResidentBytes: 256, VectorReadAhead: ahead})
		if err != nil {
			t.Fatal(err)
		}
		backend := fileFFTBackend[uint32]{Degrees: func(int) ([]uint64, error) { return nil, nil }, Vectors: func([]uint32, bool, bool, uint64, uint64) error { return nil }, Window: func([]uint32, int, bool, uint64, uint64, uint64) error { return nil }}
		stats, err := applyFileFFT(p, first, second, false, backend, nil)
		if err == nil || stats.Resident == nil || stats.Resident.WriteCalls == 0 {
			t.Fatal("deferred flush error/stats missing", err, stats)
		}
	}
}

func TestStreamingResidentAdmission(t *testing.T) {
	o := fileFFTOptions{Elements: 64, Width: 8, FieldBits: 36, TileBytes: 128, TransposeEdge: 2, HostLimit: 4096, InPlace: true}
	base, err := newFileFFTPlan(o)
	if err != nil {
		t.Fatal(err)
	}
	o.ResidentBytes = 9999
	p, err := newFileFFTPlan(o)
	if err != nil || p.ResidentBytes != 64*5 || p.HostPayloadBytes != base.HostPayloadBytes+64*5 {
		t.Fatal("clamped serialized capacity", p, err)
	}
	o.HostLimit = p.HostPayloadBytes - 1
	if _, err := newFileFFTPlan(o); err == nil {
		t.Fatal("over-budget retention")
	}
	o.HostLimit = 4096
	o.InPlace = false
	if _, err := newFileFFTPlan(o); err == nil {
		t.Fatal("unsupported two-file retention")
	}
	var sum fileFFTStats
	addFileFFTStats(&sum, fileFFTStats{Resident: &ResidentIOStats{ResidentBytes: 20, ReadBytes: 100}})
	addFileFFTStats(&sum, fileFFTStats{Resident: &ResidentIOStats{ResidentBytes: 10, ReadBytes: 50}})
	if sum.Resident.ResidentBytes != 20 || sum.Resident.ReadBytes != 150 {
		t.Fatal("peak versus aggregate")
	}
}

func TestStreamingResidentPackedRegion(t *testing.T) {
	values := make([]uint64, 16)
	for j := range values {
		values[j] = uint64(j)<<17 | uint64(j+1)
	}
	packed := make([]byte, 80)
	if err := encodeField40Go(packed, values, 36); err != nil {
		t.Fatal(err)
	}
	original := append(append(bytes.Repeat([]byte{77}, 5), packed...), bytes.Repeat([]byte{88}, 9)...)
	path := filepath.Join(t.TempDir(), "packed")
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(path, os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	region, err := newFieldRegion(file, 5, 128, 36)
	if err != nil {
		t.Fatal(err)
	}
	region.resident, err = newResidentExtent(file, 5, 80, 7, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := validateFileRegion(region); err != nil {
		t.Fatal(err)
	}
	var stats fileFFTStats
	store := fileWordStore[uint64]{file: region, raw: make([]byte, 128), width: 8, stats: &stats}
	got := make([]uint64, 16)
	if err := store.Read(0, got); err != nil {
		t.Fatal(err)
	}
	for j := range got {
		if got[j] != values[j] {
			t.Fatal("packed read")
		}
		values[j] ^= 1 << 35
	}
	if err := store.Write(0, values); err != nil {
		t.Fatal(err)
	}
	if err := store.Read(0, got); err != nil {
		t.Fatal(err)
	}
	for j := range got {
		if got[j] != values[j] {
			t.Fatal("packed cached write")
		}
	}
	if err := region.resident.flush(nil); err != nil {
		t.Fatal(err)
	}
	final, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(final[:5], original[:5]) || !bytes.Equal(final[85:], original[85:]) {
		t.Fatal("packed siblings changed")
	}
	bad := region
	bad.offset++
	if err := validateFileRegion(bad); err == nil {
		t.Fatal("cache ownership not validated")
	}
}
