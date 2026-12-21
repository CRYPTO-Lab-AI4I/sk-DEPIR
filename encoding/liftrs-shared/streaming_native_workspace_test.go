package liftrs

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
)

func TestStreamingNativeWorkspace(t *testing.T) {
	checkNativeWorkspace[uint32](t, 0)
	checkNativeWorkspace[uint32](t, 20)
	checkNativeWorkspace[uint64](t, 0)
	checkNativeWorkspace[uint64](t, 36)
}

func checkNativeWorkspace[Word transposeWord](t *testing.T, bits int) {
	t.Helper()
	width := nativeWordWidth[Word]()
	stored := width
	if bits != 0 {
		stored = uint64((bits + 7) / 8)
	}
	path := filepath.Join(t.TempDir(), "work")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err = file.Truncate(int64(16 * stored)); err != nil {
		t.Fatal(err)
	}
	cache, err := newNativeWorkspace(file, 16*stored, 3*width, width, bits, 2)
	if err != nil {
		t.Fatal(err)
	}
	r, err := newFieldRegion(file, 0, 16*width, bits)
	if err != nil {
		t.Fatal(err)
	}
	r.native = cache
	if err = validateFileRegion(r); err != nil {
		t.Fatal(err)
	}
	values := make([]Word, 16)
	for j := range values {
		values[j] = Word(j*123 + 17)
	}
	var stats fileFFTStats
	store := fileWordStore[Word]{file: r, raw: make([]byte, 16*width), width: width, stats: &stats}
	if err = store.Write(0, values); err != nil {
		t.Fatal(err)
	}
	got := make([]Word, 16)
	if err = store.Read(0, got); err != nil || !reflect.DeepEqual(got, values) {
		t.Fatal("typed mixed read", width, bits, err, got)
	}
	// Whole-value reads fully beyond the cache must not index a zero-length
	// cached slice at an out-of-range global index.
	if err = store.Read(9, got[:3]); err != nil || !reflect.DeepEqual(got[:3], values[9:12]) {
		t.Fatal("uncached suffix", err)
	}
	byteView := make([]byte, 4*width)
	if _, err = r.ReadAt(byteView, int64(2*width)); err != nil {
		t.Fatal(err)
	}
	expected := encodeFileWords(values[2:6], make([]byte, 4*width), streamingLittleEndian)
	if !bytes.Equal(byteView, expected) {
		t.Fatal("native byte view")
	}
	for j := 2; j < 6; j++ {
		values[j] ^= 3
	}
	encoded := encodeFileWords(values[2:6], make([]byte, 4*width), streamingLittleEndian)
	beforeInput := append([]byte(nil), encoded...)
	if _, err = r.WriteAt(encoded, int64(2*width)); err != nil || !bytes.Equal(encoded, beforeInput) {
		t.Fatal("byte write source mutated", err)
	}
	if err = store.Read(0, got); err != nil || !reflect.DeepEqual(got, values) {
		t.Fatal("byte/word view coherence", err)
	}
	before := cache.snapshot()
	if bits != 0 {
		invalid := append([]Word(nil), values...)
		invalid[15] = Word(uint64(1) << uint(bits))
		if err = store.Write(0, invalid); err == nil || cache.snapshot() != before {
			t.Fatal("invalid typed value mutated storage")
		}
		invalidBytes := encodeFileWords(invalid, make([]byte, 16*width), streamingLittleEndian)
		if _, err = r.WriteAt(invalidBytes, 0); err == nil || cache.snapshot() != before {
			t.Fatal("invalid byte value mutated storage")
		}
	}
	if _, err = r.ReadAt(make([]byte, width), 1); err == nil {
		t.Fatal("unaligned native value")
	}
	if _, err = r.readPhysical(make([]byte, stored), 0); err == nil {
		t.Fatal("raw codec bypassed native cache")
	}
	if err = cache.finish(nil, nil); err != nil {
		t.Fatal(err)
	}
	observed := cache.snapshot()
	if observed.ResidentBytes != 3*width || observed.FlushBytes != 3*stored || observed.LoadBytes != 0 {
		t.Fatal("native versus serialized counters", observed)
	}
	r.native = nil
	if err = storeReadRegion(r, got, width); err != nil || !reflect.DeepEqual(got, values) {
		t.Fatal("final serialized file", err, got)
	}
	// Failed uncached decoding must leave the entire typed destination alone,
	// including the part that otherwise would have been copied from RAM.
	r.native = cache
	if bits != 0 && uint(bits)%8 != 0 {
		if _, err = file.WriteAt([]byte{255}, int64(15*stored+stored-1)); err != nil {
			t.Fatal(err)
		}
		for j := range got {
			got[j] = 999
		}
		unchanged := append([]Word(nil), got...)
		store.file = r
		if err = store.Read(0, got); err == nil || !reflect.DeepEqual(got, unchanged) {
			t.Fatal("padding error changed typed output", err)
		}
	}
	if err = file.Truncate(0); err != nil {
		t.Fatal(err)
	}
	for j := range got {
		got[j] = 777
	}
	unchanged := append([]Word(nil), got...)
	store.file = r
	if err = store.Read(0, got); err == nil || !reflect.DeepEqual(got, unchanged) {
		t.Fatal("short read changed typed output", err)
	}
}

func storeReadRegion[Word transposeWord](r fileRegion, got []Word, width uint64) error {
	store := fileWordStore[Word]{file: r, raw: make([]byte, uint64(len(got))*width), width: width, stats: &fileFFTStats{}}
	return store.Read(0, got)
}

func TestStreamingNativeWorkspaceAdmission(t *testing.T) {
	_, raw, _, _ := coefficientFileFixture(t, 4)
	h, err := ReadScalingCodeHeader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	for _, backend := range []string{"cpu", "cuda"} {
		o := smallPublicClientOptions(backend, "/trusted/plugin.so")
		o.DiskMode = "reuse"
		o.FieldPacking = "byte"
		o.ResidentScope = "pipeline"
		o.ResidentFormat = "native"
		o.Prefix.ResidentBytes = 19
		o.Full.ResidentBytes = 23
		p, err := PlanStreamingClient(h, o)
		if err != nil || p.ResidentPoolBytes != 20 {
			t.Fatal("whole native value capacity", p.ResidentPoolBytes, err)
		}
		o.Prefix.ResidentBytes, o.Full.ResidentBytes = 1, 1
		p, err = PlanStreamingClient(h, o)
		if err != nil || p.ResidentPoolBytes != 0 {
			t.Fatal("sub-word budget", err)
		}
		o.Prefix.ResidentBytes, o.Full.ResidentBytes = 1<<20, 1<<20
		p, err = PlanStreamingClient(h, o)
		if err != nil || p.ResidentPoolBytes != h.N*4 {
			t.Fatal("native domain cap", err)
		}
		o.ResidentScope = "transform"
		if _, err = PlanStreamingClient(h, o); err == nil {
			t.Fatal("native transform-scoped cache admitted")
		}
	}
}

func TestStreamingNativeWorkspaceRace(t *testing.T) {
	file, err := os.Create(filepath.Join(t.TempDir(), "work"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err = file.Truncate(24); err != nil {
		t.Fatal(err)
	}
	cache, err := newNativeWorkspace(file, 24, 32, 4, 20, 4)
	if err != nil {
		t.Fatal(err)
	}
	r, err := newFieldRegion(file, 0, 32, 20)
	if err != nil {
		t.Fatal(err)
	}
	r.native = cache
	cache.borrow = true
	values := []uint32{1, 2, 3, 4, 5, 6, 7, 8}
	store := fileWordStore[uint32]{file: r, raw: make([]byte, 32), width: 4, stats: &fileFFTStats{}}
	if err = store.Write(0, values); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	failures := make(chan error, 2)
	wg.Add(2)
	go func() {
		defer wg.Done()
		s := fileWordStore[uint32]{file: r, raw: make([]byte, 16), width: 4, stats: &fileFFTStats{}}
		data := make([]uint32, 4)
		for j := 0; j < 100; j++ {
			if e := s.Read(0, data); e != nil {
				failures <- e
				return
			}
		}
	}()
	go func() {
		defer wg.Done()
		s := fileWordStore[uint32]{file: r, raw: make([]byte, 16), width: 4, stats: &fileFFTStats{}}
		data := []uint32{9, 10, 11, 12}
		for j := 0; j < 100; j++ {
			if e := s.update(4, data, func(words []uint32) error { copy(words, data); return nil }); e != nil {
				failures <- e
				return
			}
		}
	}()
	wg.Wait()
	close(failures)
	for err = range failures {
		t.Fatal(err)
	}
	if err = cache.finish(nil, nil); err != nil {
		t.Fatal(err)
	}
}

func TestStreamingNativeWorkspaceFlushFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "work")
	if err := os.WriteFile(path, make([]byte, 24), 0600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	cache, err := newNativeWorkspace(file, 24, 32, 4, 20, 4)
	if err != nil {
		t.Fatal(err)
	}
	r, err := newFieldRegion(file, 0, 32, 20)
	if err != nil {
		t.Fatal(err)
	}
	r.native = cache
	store := fileWordStore[uint32]{file: r, raw: make([]byte, 32), width: 4, stats: &fileFFTStats{}}
	if err = store.Write(0, []uint32{1, 2, 3, 4, 5, 6, 7, 8}); err != nil {
		t.Fatal(err)
	}
	if err = cache.finish(nil, nil); err == nil || !cache.dirty || cache.snapshot().WriteCalls == 0 {
		t.Fatal("native flush error/dirty state lost", err)
	}
}
