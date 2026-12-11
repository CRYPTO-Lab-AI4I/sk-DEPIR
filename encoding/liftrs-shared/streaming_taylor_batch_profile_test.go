//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Both source revisions use this exact fixture. Subdomains expose >1M-word
// snapshots while checking whole forward/inverse CPU/GPU outputs and file I/O.
func TestStreamingTaylorBatchProfile(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit bounded Taylor batch experiment")
	}
	var rows []map[string]any
	for _, c := range []struct {
		s      int
		packed bool
		label  string
	}{{16, false, "s16-native"}, {17, false, "s17-native"}, {17, true, "s17-byte"}} {
		directory := filepath.Join(cache, c.label)
		if err := os.Mkdir(directory, 0700); err != nil {
			t.Fatal(err)
		}
		cfg := fileFFTIntegrationConfig{InPlace: true, FieldPacking: c.packed, ProfileCallbacks: true, HostLimit: 256 << 20, ReadMode: "packed", TileWords: 1 << 22, Edge: 512, Fused: 8}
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
