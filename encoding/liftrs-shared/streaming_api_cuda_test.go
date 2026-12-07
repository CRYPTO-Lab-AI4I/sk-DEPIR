//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStreamingPublicClientIntegration(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_OUTPUT_OUT"), os.Getenv("PIR_STREAM_OUTPUT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit public CPU/CUDA managed API integration")
	}
	_, raw, message, want := coefficientFileFixture(t, 6)
	codePath, inputPath := filepath.Join(cache, "online.bin"), filepath.Join(cache, "message-packed.bin")
	if err := os.WriteFile(codePath, raw, 0600); err != nil {
		t.Fatal(err)
	}
	writePackedMessageFixture(t, inputPath, message, 6)
	var rows []publicClientEvidence
	for _, backend := range []string{"cpu", "cuda"} {
		files := StreamingClientFiles{CodePath: codePath, CodeSHA256: codeDigest(raw), MessagePath: inputPath, Directory: filepath.Join(cache, backend+"-session"), Revision: os.Getenv("PIR_STREAM_CLIENT_REVISION"), CodeLimits: ScalingCodeLimits{4096, 1 << 20}}
		options := smallPublicClientOptions(backend, os.Getenv("PIR_GPU_PREPARATION_LIBRARY"))
		last := time.Now()
		notice := func(phase string, done, total uint64) {
			if done == 0 || done == total || time.Since(last) >= 30*time.Second {
				streamTileEvent("public-"+backend+"-"+phase, "progress", done, total, "phase-work", nil)
				last = time.Now()
			}
		}
		initial, e := EncodeStreamingClient(files, options, notice)
		if e != nil {
			t.Fatal(e)
		}
		hash, e := checkFileFFTSaved(initial.OutputPath, packedCoefficientOracle(t, initial.Plan.Header, want))
		if e != nil || hash != initial.SHA256 {
			t.Fatal("public packed oracle", e)
		}
		saveCanonicalEvidence(t, "public-"+backend+"-encoded.json", initial)
		files.Resume = true
		recovered, e := EncodeStreamingClient(files, options, notice)
		if e != nil || !recovered.Recovered || recovered.SHA256 != hash || recovered.BackendSetupSeconds != 0 {
			t.Fatal(recovered, e)
		}
		rows = append(rows, publicClientEvidence{Backend: backend, Files: files, Initial: initial, Recovery: recovered, OracleMatches: true})
		data, e := json.MarshalIndent(rows, "", "  ")
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(out, "cases.json"), append(data, '\n'), 0600); e != nil {
			t.Fatal(e)
		}
	}
}
