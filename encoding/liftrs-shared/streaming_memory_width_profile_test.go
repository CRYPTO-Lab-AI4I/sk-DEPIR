//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type memoryWidthChoice struct {
	label   string
	tile    uint64
	fused   int
	vectors uint64
}

func TestStreamingMemoryWidthProfile(t *testing.T) {
	measureMemoryWidthProfiles(t, []memoryWidthChoice{{"baseline", 64 << 20, 5, 0}, {"tile", 128 << 20, 5, 0}, {"fused", 128 << 20, 6, 0}})
}

func TestStreamingMemoryVectorProfile(t *testing.T) {
	measureMemoryWidthProfiles(t, []memoryWidthChoice{{"baseline", 64 << 20, 5, 0}, {"large", 128 << 20, 6, 0}, {"limited", 128 << 20, 6, 8 << 20}})
}

// Keep one final cache of identical synthetic data; save every schedule's checks.
func measureMemoryWidthProfiles(t *testing.T, choices []memoryWidthChoice) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit wide memory comparison")
	}
	var rows []map[string]any
	for _, choice := range choices {
		cfg := fileFFTIntegrationConfig{ReuseDirectory: true, FieldPacking: true, InPlace: true, GPUBlocks: true, ProfileCallbacks: true,
			ReadMode: "coalesced", HostLimit: 2 << 30, TileWords: choice.tile / 8, Edge: 2048, Fused: choice.fused, VectorWords: choice.vectors}
		row := measureFileFFTIntegration[uint64](t, 18, 25, cache, cfg)
		row["label"], row["memory_schedule"] = "s18-byte", choice.label
		row["synthetic_cache_reused"] = true
		rows = append(rows, row)
		raw, err := json.MarshalIndent(rows, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(out, "cases.json"), append(raw, '\n'), 0600); err != nil {
			t.Fatal(err)
		}
	}
}
