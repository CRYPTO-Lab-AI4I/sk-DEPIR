//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Private preparation experiments retain one shared transform fixture and
// candidate read/GPU-block schedule, with independent CPU-only controls.
func TestStreamingNativeLayoutProfile(t *testing.T) {
	measureFilePreparationProfile(t, "native_layout")
}

func TestStreamingVectorReadAheadProfile(t *testing.T) {
	measureFilePreparationProfile(t, "vector_read_ahead")
}

func TestStreamingSnapshotClearProfile(t *testing.T) {
	measureFilePreparationProfile(t, "selective_clear")
}

// Both experiments share exact shapes/oracles; only one private switch varies.
func measureFilePreparationProfile(t *testing.T, option string) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit bounded native layout comparison")
	}
	var rows []map[string]any
	for _, candidate := range []bool{false, true} {
		mode := "baseline"
		if candidate {
			mode = option
		}
		for _, c := range []struct {
			s, fused int
			compact  bool
			label    string
		}{
			{16, 8, false, "s16-native"}, {18, 5, true, "s18-byte"},
		} {
			dir := filepath.Join(cache, mode+"-"+c.label)
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			cfg := fileFFTIntegrationConfig{VectorReadAhead: candidate && option == "vector_read_ahead", NativeLayout: candidate && option == "native_layout", SelectiveClear: candidate && option == "selective_clear", GPUBlocks: true, ProfileCallbacks: true,
				FieldPacking: c.compact, InPlace: true, ReadMode: "coalesced", HostLimit: 64 << 20,
				TileWords: 1 << 20, Edge: 512, Fused: c.fused}
			var row map[string]any
			if c.s == 16 {
				row = measureFileFFTIntegration[uint32](t, c.s, 22, dir, cfg)
			} else {
				row = measureFileFFTIntegration[uint64](t, c.s, 22, dir, cfg)
			}
			row["label"], row[option] = c.label, candidate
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
