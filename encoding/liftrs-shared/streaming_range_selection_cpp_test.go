//go:build liftrs_cpp && cgo

package liftrs

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStreamingRangeConfigSelectionCPU(t *testing.T) {
	checkRangeConfigSelectionEncoding(t, "cpu", "", t.TempDir())
}

func checkRangeConfigSelectionEncoding(t *testing.T, backend, library, directory string) map[string]any {
	t.Helper()
	code, input, _ := rangeClientFixture(t, 4)
	_, _, _, oracle := coefficientFileFixture(t, 4)
	expected := packedCoefficientOracle(t, code.header, oracle)
	small := rangeSelectionFixture(t, code, input, backend, library, 384)
	large := rangeSelectionFixture(t, code, input, backend, library, 1024)
	budget := large.Budget
	budget.Memory.TotalBytes, budget.Memory.HeadroomBytes, budget.TransportBytes = 32<<20, 4<<20, 1<<20
	began := time.Now()
	client, ranked, err := SelectStreamingRangeClient(code, input, []StreamingRangeClientConfig{large, small}, budget, small.Environment)
	if err != nil || ranked.Choices[0].Configuration != 1 || ranked.Choices[0].Plan.Numerical.ResidentPoolBytes != 384 {
		t.Fatal("selection encoding admission", backend, err)
	}
	selectionSeconds := time.Since(began).Seconds()
	var work [2]*os.File
	for i, name := range []string{"work-0", "work-1"} {
		work[i], err = os.Create(filepath.Join(directory, name))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { work[i].Close() })
	}
	upload := &rangeTestUpload{}
	result, err := client.Encode(code, input, work, upload, func(phase string, done, total uint64) {
		if done == 0 || done == total {
			streamTileEvent("selected-"+backend+"-"+phase, "progress", done, total, "phase-work", nil)
		}
	})
	if err != nil || !result.Result.Committed || upload.commits != 1 || upload.aborts != 0 || !bytes.Equal(upload.Bytes(), expected) {
		t.Fatal("selected streamed output", backend, err)
	}
	if result.Result.Plan != ranked.Choices[0].Plan || result.Selection.Estimate != ranked.Choices[0].Estimate {
		t.Fatal("encoding changed selected cap/model", backend)
	}
	digest := sha256.Sum256(upload.Bytes())
	return map[string]any{"backend": backend, "selected_configuration": 1,
		"selected_pool_bytes": result.Result.Plan.Numerical.ResidentPoolBytes,
		"selection_seconds":   selectionSeconds, "api_seconds": result.TotalSeconds,
		"encoding_seconds":   result.Result.Encoding.TotalSeconds,
		"owned_device_bytes": result.Result.BackendOwnedDeviceBytes,
		"owned_host_bytes":   result.Result.BackendOwnedHostBytes,
		"committed":          result.Result.Committed, "canonical_matches": true,
		"sha256": hex.EncodeToString(digest[:])}
}
