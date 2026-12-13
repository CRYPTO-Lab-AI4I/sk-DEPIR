//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Compare existing read modes in one current binary; storage staging is the only
// extra buffer. Snapshot arithmetic, batching and GPU transfers stay identical.
func TestStreamingTaylorSourceProfile(t *testing.T) {
	measureTaylorSourceProfile(t, false)
}

// The wide four-way comparison uses the GPU-block path selected by full s17.
func TestStreamingCompactReadProfile(t *testing.T) {
	measureTaylorSourceProfile(t, true)
}

func measureTaylorSourceProfile(t *testing.T, gpuBlocks bool) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit bounded Taylor source-read comparison")
	}
	var rows []map[string]any
	for _, mode := range []string{"packed", "coalesced"} {
		modeCache := filepath.Join(cache, mode)
		if err := os.Mkdir(modeCache, 0700); err != nil {
			t.Fatal(err)
		}
		for _, c := range []struct {
			s, fused int
			packed   bool
			label    string
		}{
			{16, 8, false, "s16-native"}, {18, 5, false, "s18-native"}, {18, 5, true, "s18-byte"},
		} {
			if gpuBlocks && c.s == 16 {
				continue
			}
			directory := filepath.Join(modeCache, c.label)
			if err := os.Mkdir(directory, 0700); err != nil {
				t.Fatal(err)
			}
			cfg := fileFFTIntegrationConfig{InPlace: true, FieldPacking: c.packed, ProfileCallbacks: true,
				GPUBlocks: gpuBlocks, HostLimit: 64 << 20, ReadMode: mode, TileWords: 1 << 20, Edge: 512, Fused: c.fused}
			var row map[string]any
			if c.s == 16 {
				row = measureFileFFTIntegration[uint32](t, c.s, 22, directory, cfg)
			} else {
				row = measureFileFFTIntegration[uint64](t, c.s, 22, directory, cfg)
			}
			row["label"] = c.label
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
}
