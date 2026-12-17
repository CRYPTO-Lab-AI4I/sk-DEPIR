//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"os"
	"path/filepath"
	"testing"
)

// Tiny complete-output correctness,not a full-size latency benchmark.
func TestStreamingArithmeticBackends(t *testing.T) {
	if !StreamingCPUArithmeticAvailable("clmul") {
		t.Skip("CPU carryless support unavailable")
	}
	_, raw, message, want := coefficientFileFixture(t, 4)
	root := t.TempDir()
	code, input := filepath.Join(root, "code"), filepath.Join(root, "message")
	if e := os.WriteFile(code, raw, 0600); e != nil {
		t.Fatal(e)
	}
	writePackedMessageFixture(t, input, message, 4)
	for _, backend := range []string{"cpu", "cuda"} {
		files := StreamingClientFiles{CodePath: code, CodeSHA256: codeDigest(raw), MessagePath: input, Directory: filepath.Join(root, backend), Revision: "0000000000000000000000000000000000000000", CodeLimits: ScalingCodeLimits{256, 1 << 20}}
		o := smallPublicClientOptions(backend, os.Getenv("PIR_GPU_PREPARATION_LIBRARY"))
		o.CPUArithmetic = "clmul"
		o.DiskMode = "reuse"
		o.FieldPacking = "byte"
		o.Output.RecordPacking = "byte"
		r, e := EncodeStreamingClient(files, o, nil)
		if e != nil {
			t.Fatal(backend, e)
		}
		sha, e := checkFileFFTSaved(r.OutputPath, packedCoefficientOracle(t, r.Plan.Header, want))
		if e != nil || sha != r.SHA256 || r.Plan.Options.CPUArithmetic != "clmul" {
			t.Fatal(backend, "canonical output", e)
		}
	}
}
