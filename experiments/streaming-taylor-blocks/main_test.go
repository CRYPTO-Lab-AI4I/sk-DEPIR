//go:build liftrs_cpp && cgo

package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Cheap file/worker preflight exercises the same four-level grouping and inverse
// validation before admitting real s16/s18 buffers in a scheduled allocation.
func TestTaylorFileWorker(t *testing.T) {
	cache := t.TempDir()
	row, err := measure[uint32](8, cache)
	if err != nil {
		t.Fatal(err)
	}
	samples := row["samples"].([]map[string]any)
	if len(samples) != 4 {
		t.Fatal("missing file samples")
	}
	for _, sample := range samples {
		path := filepath.Join(cache, "s8", fmt.Sprintf("%s-%d.bin", sample["mode"], sample["repeat"]))
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if len(data) != row["tile_bytes"].(int) || fmt.Sprintf("%x", sha256.Sum256(data)) != sample["output_sha256"] {
			t.Fatal("retained file differs from worker hash")
		}
	}
	if _, err = measure[uint32](8, cache); err == nil {
		t.Fatal("overwrote prior run")
	}
}
