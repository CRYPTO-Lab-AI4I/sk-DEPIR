package liftrs

import (
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// The stage probe needs only canonical field metadata, not a domain-sized cache.
// CPU polynomial arithmetic supplies independent transform outputs in the probe.
func TestGPUVectorStageFixtures(t *testing.T) {
	writeGPUVectorFields(t, "PIR_GPU_VECTOR_FIELDS", []int{4, 17})
}

// Client tile probes reuse the same public field metadata at narrow/wide widths.
func TestStreamingGPUVectorFixtures(t *testing.T) {
	writeGPUVectorFields(t, "PIR_STREAM_GPU_FIELDS", []int{4, 16, 18})
}

func writeGPUVectorFields(t *testing.T, environment string, degrees []int) {
	t.Helper()
	path := os.Getenv(environment)
	if path == "" {
		t.Skip("explicit GPU vector-stage metadata fixture")
	}
	writeGPUVectorFieldFile(t, path, degrees)
}

func writeGPUVectorFieldFile(t *testing.T, path string, degrees []int) {
	t.Helper()
	out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	put := func(value any) {
		t.Helper()
		if err := binary.Write(out, binary.LittleEndian, value); err != nil {
			t.Fatal(err)
		}
	}
	put(uint32(len(degrees)))
	for _, s := range degrees {
		h, _, err := canonicalScalingCodeHeader(s, 3, 1, 1<<uint(2*s))
		if err != nil {
			t.Fatal(err)
		}
		field, err := NewBinaryField(s, h.Polynomial)
		if err != nil {
			t.Fatal(err)
		}
		// This explicit GPU fixture includes s18; ordinary lookup policy stays17.
		tables := newBoundedPreparationProducts(field, 18)
		if tables == nil {
			t.Fatalf("GPU vector field tables unavailable at s%d", s)
		}
		for _, value := range []any{uint32(s), h.Polynomial, h.Delta, h.Omega, uint32(len(tables.log)), tables.log, uint32(len(tables.powers)), tables.powers} {
			put(value)
		}
	}
	if err := out.Sync(); err != nil {
		t.Fatal(err)
	}
}

// Always exercise fixture generation in ordinary CPU tests. The opt-in GPU
// entrypoints intentionally skip without output paths, so they cannot protect
// admission boundaries unless this generation/readback regression also runs.
func TestStreamingGPUFieldFixtureRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fields.bin")
	degrees := []int{4, 16, 18}
	writeGPUVectorFieldFile(t, path, degrees)
	in, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	read := func(value any) {
		t.Helper()
		if err := binary.Read(in, binary.LittleEndian, value); err != nil {
			t.Fatal(err)
		}
	}
	var count uint32
	read(&count)
	if count != uint32(len(degrees)) {
		t.Fatal("fixture field count")
	}
	for _, s := range degrees {
		var degree, polynomial, delta, logs, powers uint32
		var omega uint64
		read(&degree)
		read(&polynomial)
		read(&delta)
		read(&omega)
		h, _, err := canonicalScalingCodeHeader(s, 3, 1, 1<<uint(2*s))
		if err != nil {
			t.Fatal(err)
		}
		if degree != uint32(s) || polynomial != h.Polynomial || delta != h.Delta || omega != h.Omega {
			t.Fatal("fixture field metadata", s)
		}
		read(&logs)
		if logs != 1<<uint(s) {
			t.Fatal("fixture log extent", s)
		}
		log := make([]uint32, logs)
		read(log)
		read(&powers)
		if powers != 2*(logs-1) {
			t.Fatal("fixture powers extent", s)
		}
		power := make([]uint32, powers)
		read(power)
		for x := uint32(1); x < logs; x++ {
			if log[x] >= logs-1 || power[log[x]] != x || power[log[x]+logs-1] != x {
				t.Fatal("fixture logarithm/power identity", s, x)
			}
		}
	}
	var extra [1]byte
	if n, err := in.Read(extra[:]); n != 0 || err != io.EOF {
		t.Fatal("unexpected fixture trailing bytes", n, err)
	}
	base, err := NewBinaryField(18, 262273)
	if err != nil {
		t.Fatal(err)
	}
	if newPreparationProducts(base) != nil {
		t.Fatal("ordinary lookup admission changed")
	}
}
