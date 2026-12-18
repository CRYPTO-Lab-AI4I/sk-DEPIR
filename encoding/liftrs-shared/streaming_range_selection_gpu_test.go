//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestStreamingRangeConfigSelectionGate(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit configuration selection CPU/GPU gate")
	}
	var rows []map[string]any
	for _, backend := range []string{"cpu", "cuda"} {
		dir := filepath.Join(cache, backend)
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		streamTileEvent("config-selection-"+backend, "started", uint64(len(rows)), 2, "backends", nil)
		rows = append(rows, checkRangeConfigSelectionEncoding(t, backend, os.Getenv("PIR_GPU_PREPARATION_LIBRARY"), dir))
		raw, err := json.MarshalIndent(rows, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(out, "cases.json"), append(raw, '\n'), 0600); err != nil {
			t.Fatal(err)
		}
		streamTileEvent("config-selection-"+backend, "verified", uint64(len(rows)), 2, "backends", nil)
	}
}
