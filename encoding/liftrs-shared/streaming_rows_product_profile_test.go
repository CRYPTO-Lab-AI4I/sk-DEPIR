//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Both schedules use the same source, scalar-convolution oracle and callbacks.
// This validates a composed product, not an isolated transform boundary.
func TestStreamingRowsProductProfile(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit bounded row/product fusion comparison")
	}
	var rows []map[string]any
	for _, fused := range []bool{false, true} {
		mode := "separate"
		if fused {
			mode = "fused"
		}
		modeCache := filepath.Join(cache, mode)
		if err := os.Mkdir(modeCache, 0700); err != nil {
			t.Fatal(err)
		}
		for _, c := range []struct {
			s      int
			packed bool
			label  string
		}{{16, false, "s16-native"}, {18, false, "s18-native"}, {18, true, "s18-byte"}} {
			directory := filepath.Join(modeCache, c.label)
			if err := os.Mkdir(directory, 0700); err != nil {
				t.Fatal(err)
			}
			cfg := fileProductIntegrationOptions{FuseRows: fused, InPlace: true, FieldPacking: c.packed, ProfileCallbacks: true, TileWords: 1 << 16, Edge: 128, Fused: 5}
			var row map[string]any
			if c.s == 16 {
				row = measureStreamingFileProduct[uint32](t, c.s, 20, directory, cfg)
			} else {
				row = measureStreamingFileProduct[uint64](t, c.s, 20, directory, cfg)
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
