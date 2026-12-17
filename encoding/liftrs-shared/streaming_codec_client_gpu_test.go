//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Integration/resource evidence only: performance was measured by96926. Tiny
// canonical output (narrow fields) and real five-byte private coefficient paths
// complement each other; neither alone proves full-size client performance.
func TestStreamingCodecClientGate(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit client codec integration gate")
	}
	plugin := os.Getenv("PIR_GPU_PREPARATION_LIBRARY")
	var rows []map[string]any
	for _, backend := range []string{"cpu", "cuda"} {
		for _, codec := range []string{"go", "native", "native-decode"} {
			label := backend + "-" + codec
			streamTileEvent("codec-client-"+label, "started", uint64(len(rows)), 6, "backend-policy-checks", nil)
			began := time.Now()
			directory := filepath.Join(cache, label)
			if e := os.Mkdir(directory, 0700); e != nil {
				t.Fatal(e)
			}
			t.Setenv("PIR_CODEC_CLIENT_RETAIN_ROOT", filepath.Join(directory, "canonical"))
			canonical := checkStreamingTaylorSnapshotClient(t, backend, plugin, codec)
			t.Setenv("PIR_COUPLED_FIELD_CODEC", codec)
			wide := checkStreamingUnionCoefficients(t, backend, directory)
			rows = append(rows, map[string]any{"backend": backend, "codec": codec, "canonical": canonical, "wide": wide, "seconds": time.Since(began).Seconds(), "scope": "Tiny client output/recovery plus wide private-I/O/callback proofs;not a full-size latency benchmark."})
			raw, e := json.MarshalIndent(rows, "", "  ")
			if e != nil {
				t.Fatal(e)
			}
			if e = os.WriteFile(filepath.Join(out, "cases.json"), append(raw, '\n'), 0600); e != nil {
				t.Fatal(e)
			}
			streamTileEvent(fmt.Sprintf("codec-client-%s", label), "verified", uint64(len(rows)), 6, "backend-policy-checks", nil)
		}
	}
}
