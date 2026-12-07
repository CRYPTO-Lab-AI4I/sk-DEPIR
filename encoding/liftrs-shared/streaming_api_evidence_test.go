package liftrs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type publicClientEvidence struct {
	Backend           string
	Files             StreamingClientFiles
	Initial, Recovery StreamingClientResult
	OracleMatches     bool
}

// A separately built CGO_ENABLED=0 binary proves recovery has no native/CUDA
// dependency. It consumes only already validated committed experiment fixtures.
func TestStreamingPublicOrdinaryRecovery(t *testing.T) {
	path := os.Getenv("PIR_STREAM_PUBLIC_CASES")
	if path == "" {
		t.Skip("explicit public API recovery evidence")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var rows []publicClientEvidence
	if err = json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	var results []StreamingClientResult
	for _, row := range rows {
		files := row.Files
		files.Resume = true
		last := time.Now()
		result, e := EncodeStreamingClient(files, row.Initial.Plan.Options, func(phase string, done, total uint64) {
			if done == 0 || done == total || time.Since(last) >= 30*time.Second {
				streamTileEvent("ordinary-"+row.Backend+"-"+phase, "progress", done, total, "phase-work", nil)
				last = time.Now()
			}
		})
		if e != nil || !result.Recovered || result.SHA256 != row.Initial.SHA256 || result.BackendSetupSeconds != 0 || result.BackendOwnedDeviceBytes != 0 {
			t.Fatal(result, e)
		}
		results = append(results, result)
	}
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(filepath.Dir(path), "ordinary-recovery.json"), append(data, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}
