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
func checkStreamingTaylorSnapshotClient(t *testing.T, backend, plugin string, codecs ...string) []map[string]any {
	t.Helper()
	_, raw, message, want := coefficientFileFixture(t, 4)
	root := t.TempDir()
	if retained := os.Getenv("PIR_CODEC_CLIENT_RETAIN_ROOT"); retained != "" {
		root = retained
		if e := os.Mkdir(root, 0700); e != nil {
			t.Fatal(e)
		}
	}
	code, input := filepath.Join(root, "code"), filepath.Join(root, "message")
	if e := os.WriteFile(code, raw, 0600); e != nil {
		t.Fatal(e)
	}
	writePackedMessageFixture(t, input, message, 4)
	var results []map[string]any
	if len(codecs) == 0 {
		codecs = []string{""}
	}
	for _, codec := range codecs {
		for _, choice := range []struct{ prefix, full string }{{"", ""}, {"union", ""}, {"", "union"}, {"union", "union"}} {
			o := smallPublicClientOptions(backend, plugin)
			o.FieldCodec = codec
			o.DiskMode = "reuse"
			o.FieldPacking = "byte"
			o.Output.RecordPacking = "byte"
			o.Prefix.TaylorReads = "coalesced"
			o.Full.TaylorReads = "coalesced"
			o.Prefix.TaylorSnapshot = choice.prefix
			o.Full.TaylorSnapshot = choice.full
			files := StreamingClientFiles{CodePath: code, CodeSHA256: codeDigest(raw), MessagePath: input, Directory: filepath.Join(root, fmt.Sprintf("%s-%s-%s-%s", backend, codec, choice.prefix, choice.full)), Revision: "0000000000000000000000000000000000000000", CodeLimits: ScalingCodeLimits{256, 1 << 20}}
			r, e := EncodeStreamingClient(files, o, nil)
			if e != nil {
				t.Fatal(backend, choice, e)
			}
			sha, e := checkFileFFTSaved(r.OutputPath, packedCoefficientOracle(t, r.Plan.Header, want))
			if e != nil || sha != r.SHA256 || r.Plan.Options.Prefix.TaylorSnapshot != choice.prefix || r.Plan.Options.Full.TaylorSnapshot != choice.full || r.Plan.Options.FieldCodec != codec {
				t.Fatal("canonical snapshot output/options", backend, choice, e)
			}
			files.Resume = true
			recovered, e := EncodeStreamingClient(files, o, nil)
			if e != nil || !recovered.Recovered || recovered.SHA256 != r.SHA256 || recovered.BackendSetupSeconds != 0 || recovered.BackendOwnedDeviceBytes != 0 {
				t.Fatal("codec output recovery", backend, codec, e)
			}
			results = append(results, map[string]any{"files": files, "options": o, "output_path": r.OutputPath, "backend": backend, "codec": codec, "prefix_snapshot": choice.prefix, "full_snapshot": choice.full, "encoding_seconds": r.Encoding.TotalSeconds, "api_seconds": r.TotalSeconds, "recovery_seconds": recovered.TotalSeconds, "owned_host_bytes": r.BackendOwnedHostBytes, "owned_device_bytes": r.BackendOwnedDeviceBytes, "sha256": r.SHA256, "canonical_matches": true, "recovered": true, "scope": "Tiny s4 byte fields use generic conversion;option/binding/recovery correctness only. Wide native execution is checked separately."})
		}
	}
	return results
}
func TestStreamingTaylorSnapshotCPU(t *testing.T) { checkStreamingTaylorSnapshotClient(t, "cpu", "") }

// Force unfused windows in the tiny wide-field coefficient fixture. Its normal
// all-fused schedule would otherwise miss 5-byte private decoding + union reads.
// This is correctness-only; the numerical profile keeps the established schedule.
func checkStreamingUnionCoefficients(t *testing.T, backend string, roots ...string) []map[string]any {
	t.Helper()
	t.Setenv("PIR_COUPLED_TAYLOR_SNAPSHOT", "union")
	var results []map[string]any
	for _, s := range []int{17, 18} {
		directory := filepath.Join(t.TempDir(), "fixture")
		if len(roots) > 0 {
			directory = filepath.Join(roots[0], fmt.Sprintf("s%d", s))
		}
		fixture := makeCoupledComponentFixture[uint64](t, s, 8, directory)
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
			results = append(results, row)
		}
	}
	return results
}
func TestStreamingUnionCoefficientsCPU(t *testing.T) { checkStreamingUnionCoefficients(t, "cpu") }
