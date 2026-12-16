//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Host storage is common to both arithmetic backends. Isolate wide-field packing
// at realistic word counts without generating a full s18 database/code artifact.
func measureNativeFieldStores(t *testing.T) {
	out, cache := os.Getenv("PIR_WORKSPACE_OUT"), os.Getenv("PIR_WORKSPACE_CACHE")
	if out == "" || cache == "" {
		return
	}
	rows := measureNativeFieldStore[uint32](t, 16, cache)
	rows = append(rows, measureNativeFieldStore[uint64](t, 18, cache)...)
	raw, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(out, "host-cases.json"), append(raw, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}

func measureNativeFieldStore[Word transposeWord](t *testing.T, s int, cache string) []map[string]any {
	t.Helper()
	const n = 1 << 20
	const tile = 1 << 16
	width, stored := nativeWordWidth[Word](), uint64((2*s+7)/8)
	values, buffer := make([]Word, n), make([]Word, tile)
	for j := range values {
		values[j] = Word(uint64(j+1) * 0x9e3779b97f4a7c15 & ((uint64(1) << uint(2*s)) - 1))
	}
	cases := []struct {
		name, format string
		capacity     uint64
	}{{"serialized-full", "serialized", n * stored}, {"native-budget", "native", n * stored}}
	if width != stored {
		cases = append(cases, struct {
			name, format string
			capacity     uint64
		}{"native-coverage", "native", n * width})
	}
	var rows []map[string]any
	for _, choice := range cases {
		file, err := os.Create(filepath.Join(cache, fmt.Sprintf("host-s%d-%s.bin", s, choice.name)))
		if err != nil {
			t.Fatal(err)
		}
		if err = file.Truncate(int64(n * stored)); err != nil {
			t.Fatal(err)
		}
		w := &coefficientWorkspace{capacity: choice.capacity, format: choice.format, width: width, fieldBits: 2 * s, flushWords: tile}
		if err = w.prepare(file, n*stored); err != nil {
			t.Fatal(err)
		}
		r, err := newFieldRegion(file, 0, n*width, 2*s)
		if err != nil {
			t.Fatal(err)
		}
		r = w.bind(r)
		stats := fileFFTStats{}
		store := fileWordStore[Word]{file: r, raw: make([]byte, n*width), width: width, stats: &stats}
		if err = store.Write(0, values); err != nil {
			t.Fatal(err)
		}
		started := time.Now()
		last := time.Now()
		for pass := 0; pass < 32; pass++ {
			for first := uint64(0); first < n; first += tile {
				if err = store.Read(first, buffer); err != nil {
					t.Fatal(err)
				}
				for j := range buffer {
					buffer[j] ^= 1
				}
				if err = store.Write(first, buffer); err != nil {
					t.Fatal(err)
				}
			}
			if pass == 0 || pass == 31 || time.Since(last) >= 30*time.Second {
				streamTileEvent(fmt.Sprintf("host-s%d-%s", s, choice.name), "progress", uint64(pass+1), 32, "passes", nil)
				last = time.Now()
			}
		}
		passes := time.Since(started).Seconds()
		if err = w.finish(&stats, nil); err != nil {
			t.Fatal(err)
		}
		if err = file.Sync(); err != nil {
			t.Fatal(err)
		}
		total := time.Since(started).Seconds()
		got := make([]Word, n)
		r.native, r.resident = nil, nil
		if err = storeReadRegion(r, got, width); err != nil {
			t.Fatal(err)
		}
		for j := range got {
			if got[j] != values[j] {
				t.Fatal("host field storage round trip", s, choice.name, j)
			}
		}
		rows = append(rows, map[string]any{"s": s, "case": choice.name, "elements": n, "passes": 32, "native_width": width, "stored_width": stored, "RAM_bytes": choice.capacity, "cached_values": choice.capacity / width, "passes_seconds": passes, "total_seconds": total, "resident": stats.Resident})
		if choice.format == "serialized" {
			rows[len(rows)-1]["cached_values"] = choice.capacity / stored
		}
		file.Close()
	}
	return rows
}
