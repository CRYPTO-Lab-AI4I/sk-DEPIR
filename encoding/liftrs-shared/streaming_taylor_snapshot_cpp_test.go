//go:build liftrs_cpp && cgo

package liftrs

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// A tiny end-to-end correctness check, not a latency benchmark. Independent Go
// convolution/evaluation produces the canonical output. Each transform can select
// its source representation independently; actual byte I/O and disk reuse run.
func checkStreamingTaylorSnapshotClient(t *testing.T, backend, plugin string) {
	t.Helper()
	_, raw, message, want := coefficientFileFixture(t, 4)
	root := t.TempDir()
	code, input := filepath.Join(root, "code"), filepath.Join(root, "message")
	if e := os.WriteFile(code, raw, 0600); e != nil {
		t.Fatal(e)
	}
	writePackedMessageFixture(t, input, message, 4)
	for _, choice := range []struct{ prefix, full string }{{"", ""}, {"union", ""}, {"", "union"}, {"union", "union"}} {
		o := smallPublicClientOptions(backend, plugin)
		o.DiskMode = "reuse"
		o.FieldPacking = "byte"
		o.Output.RecordPacking = "byte"
		o.Prefix.TaylorReads = "coalesced"
		o.Full.TaylorReads = "coalesced"
		o.Prefix.TaylorSnapshot = choice.prefix
		o.Full.TaylorSnapshot = choice.full
		files := StreamingClientFiles{CodePath: code, CodeSHA256: codeDigest(raw), MessagePath: input, Directory: filepath.Join(root, fmt.Sprintf("%s-%s-%s", backend, choice.prefix, choice.full)), Revision: "0000000000000000000000000000000000000000", CodeLimits: ScalingCodeLimits{256, 1 << 20}}
		r, e := EncodeStreamingClient(files, o, nil)
		if e != nil {
			t.Fatal(backend, choice, e)
		}
		sha, e := checkFileFFTSaved(r.OutputPath, packedCoefficientOracle(t, r.Plan.Header, want))
		if e != nil || sha != r.SHA256 || r.Plan.Options.Prefix.TaylorSnapshot != choice.prefix || r.Plan.Options.Full.TaylorSnapshot != choice.full {
			t.Fatal("canonical snapshot output/options", backend, choice, e)
		}
	}
}
func TestStreamingTaylorSnapshotCPU(t *testing.T) { checkStreamingTaylorSnapshotClient(t, "cpu", "") }

// Force unfused windows in the tiny wide-field coefficient fixture. Its normal
// all-fused schedule would otherwise miss 5-byte private decoding + union reads.
// This is correctness-only; the numerical profile keeps the established schedule.
func checkStreamingUnionCoefficients(t *testing.T, backend string) {
	t.Helper()
	t.Setenv("PIR_COUPLED_TAYLOR_SNAPSHOT", "union")
	for _, s := range []int{17, 18} {
		fixture := makeCoupledComponentFixture[uint64](t, s, 8, filepath.Join(t.TempDir(), "fixture"))
		for _, choice := range []struct {
			format  string
			percent int
		}{{"serialized", 0}, {"serialized", 30}, {"native", 30}} {
			row := measureCoupledComponent(t, fixture, backend, choice.format, choice.percent, 0)
			if codec := os.Getenv("PIR_COUPLED_FIELD_CODEC"); codec == "native" || codec == "native-decode" {
				if row["codec_decode_calls"].(uint64) == 0 || (row["codec_encode_calls"].(uint64) > 0) != (codec == "native") {
					t.Fatal("requested wide codec was not exercised", backend, codec, choice)
				}
			}
		}
	}
}
func TestStreamingUnionCoefficientsCPU(t *testing.T) { checkStreamingUnionCoefficients(t, "cpu") }
