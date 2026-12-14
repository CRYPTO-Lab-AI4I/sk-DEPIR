//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"encoding/json"
	"fmt"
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
	measureResidentCurve[uint64](t, 18, 22, out, cache, &rows)
}

// A wider domain and both arithmetic widths check whether the first cost curve
// generalizes before using it to rank client memory schedules.
func TestStreamingResidentWidthProfile(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit resident width comparison")
	}
	var rows []map[string]any
	measureResidentCurve[uint32](t, 16, 24, out, cache, &rows)
	measureResidentCurve[uint64](t, 18, 24, out, cache, &rows)
}

func measureResidentCurve[Word transposeWord](t *testing.T, s, dimension int, out, cache string, rows *[]map[string]any) {
	t.Helper()
	extent := (uint64(1) << uint(dimension)) * uint64((2*s+7)/8)
	for _, retained := range []uint64{0, extent / 4, extent / 2, extent} {
		cfg := fileFFTIntegrationConfig{ReuseDirectory: true, FieldPacking: true, InPlace: true, GPUBlocks: true, ProfileCallbacks: true,
			ReadMode: "coalesced", HostLimit: 256 << 20, TileWords: 1 << 20, VectorWords: 1 << 20, Edge: 512, Fused: 5, ResidentBytes: retained}
		row := measureFileFFTIntegration[Word](t, s, dimension, cache, cfg)
		row["label"] = fmt.Sprintf("s%d-byte", s)
		*rows = append(*rows, row)
		raw, err := json.MarshalIndent(*rows, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(out, "cases.json"), append(raw, '\n'), 0600); err != nil {
			t.Fatal(err)
		}
	}
}
