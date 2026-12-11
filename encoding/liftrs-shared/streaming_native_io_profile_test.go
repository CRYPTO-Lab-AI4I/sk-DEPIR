//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// The exact fixture is injected into the baseline. Only the production native
// byte adapter differs; arithmetic, file traffic and compact-field control match.
func TestStreamingNativeIOProfile(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit bounded native I/O comparison")
	}
	var rows []map[string]any
	for _, c := range []struct {
		s, fused int
		packed   bool
		label    string
	}{
		{16, 8, false, "s16-native"}, {18, 5, false, "s18-native"}, {18, 5, true, "s18-byte"},
	} {
		directory := filepath.Join(cache, c.label)
		if err := os.Mkdir(directory, 0700); err != nil {
			t.Fatal(err)
		}
		cfg := fileFFTIntegrationConfig{InPlace: true, FieldPacking: c.packed, ProfileCallbacks: true,
			HostLimit: 64 << 20, ReadMode: "packed", TileWords: 1 << 20, Edge: 512, Fused: c.fused}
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
