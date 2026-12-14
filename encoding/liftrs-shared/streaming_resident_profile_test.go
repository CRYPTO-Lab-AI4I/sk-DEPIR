//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Fixed arithmetic/tiles isolate RAM retention, not batch-size tuning. The same
// deterministic final cache is retained once, with every point's checks saved.
func TestStreamingResidentProfile(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit resident-memory comparison")
	}
	var rows []map[string]any
	for _, retained := range []uint64{0, 5 << 20, 10 << 20, 20 << 20} {
		cfg := fileFFTIntegrationConfig{ReuseDirectory: true, FieldPacking: true, InPlace: true, GPUBlocks: true, ProfileCallbacks: true,
			ReadMode: "coalesced", HostLimit: 256 << 20, TileWords: 1 << 20, VectorWords: 1 << 20, Edge: 512, Fused: 5, ResidentBytes: retained}
		row := measureFileFFTIntegration[uint64](t, 18, 22, cache, cfg)
		row["label"] = "s18-byte"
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
