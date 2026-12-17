package liftrs

import (
	"encoding/json"
	"errors"
	"os"
	"testing"
)

func TestStreamingCodecPlan(t *testing.T) {
	for _, backend := range []string{"cpu", "cuda"} {
		code, _, _ := rangeClientFixture(t, 4)
		h := code.header
		o := smallPublicClientOptions(backend, "/trusted/plugin.so")
		o.DiskMode = "reuse"
		o.FieldPacking = "byte"
		o.Output.RecordPacking = "byte"
		baseline, e := PlanStreamingClient(h, o)
		if e != nil {
			t.Fatal(e)
		}
		for _, codec := range []string{"go", "native", "native-decode"} {
			o.FieldCodec = codec
			p, e := PlanStreamingClient(h, o)
			if e != nil || p.Options.FieldCodec != codec || p.internal.Options.FieldCodec != codec {
				t.Fatal("codec plan", backend, codec, e)
			}
			if p.EncodingHostBytes != baseline.EncodingHostBytes || p.DeviceBytes != baseline.DeviceBytes || p.LocalFileBytes != baseline.LocalFileBytes {
				t.Fatal("codec changed representation/capacity")
			}
		}
		o.FieldCodec = "invalid"
		if _, e = PlanStreamingClient(h, o); e == nil {
			t.Fatal("unknown codec")
		}
		o.FieldCodec = "native"
		o.FieldPacking = "native"
		if _, e = PlanStreamingClient(h, o); e == nil {
			t.Fatal("native codec without byte fields")
		}
	}
}
func TestStreamingCodecCostKeys(t *testing.T) {
	for _, backend := range []string{"cpu", "cuda"} {
		for _, codec := range []string{"native", "native-decode"} {
			m, _ := rangeRuntimeFixture(t, backend)
			o := m.Cases[0].Options
			o.FieldPacking = "byte"
			o.DiskMode = "reuse"
			code, input, _ := rangeClientFixture(t, 4)
			plan, e := PlanStreamingRangeClient(code, input, o)
			if e != nil {
				t.Fatal(e)
			}
			m.Cases[0].Options = o
			m.Cases[0].Options.FieldCodec = codec
			estimate, e := m.Estimator(m.Environment)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = estimate(plan); !errors.Is(e, ErrStreamingRuntimeUncalibrated) {
				t.Fatal("Go range cost reused for native codec", backend, codec, e)
			}
			transform := transformCalibrationFixture(backend)
			transformEstimate, e := transform.Estimator(transform.Environment)
			if e != nil {
				t.Fatal(e)
			}
			shape := transform.Shape
			shape.FieldCodec = codec
			if _, e = transformEstimate(shape, 0, false); !errors.Is(e, ErrStreamingRuntimeUncalibrated) {
				t.Fatal("Go transform cost reused for native codec", e)
			}
		}
	}
}
func TestStreamingCodecOrdinaryRecovery(t *testing.T) {
	for _, codec := range []string{"go", "native", "native-decode"} {
		checkStreamingPublicRecovery(t, 0, 0, "", "", codec)
	}
}

// Replay actual retained CPU/GPU commits with the ordinary Go-only build. The
// gate writes these records after native encoding; recovery must initialize no
// backend even when the recorded codec or backend was native/CUDA.
func TestStreamingCodecSavedRecovery(t *testing.T) {
	path := os.Getenv("PIR_CODEC_GATE_RESULTS")
	if path == "" {
		t.Skip("explicit retained codec gate results")
	}
	raw, e := os.ReadFile(path)
	if e != nil || len(raw) > 4<<20 {
		t.Fatal("codec gate record", e)
	}
	var rows []struct {
		Codec     string
		Canonical []struct {
			Files   StreamingClientFiles
			Options StreamingClientOptions
			SHA256  string
		}
	}
	if e = json.Unmarshal(raw, &rows); e != nil || len(rows) != 6 {
		t.Fatal("codec gate row count", e)
	}
	for _, row := range rows {
		if len(row.Canonical) != 4 {
			t.Fatal("codec canonical count")
		}
		for _, entry := range row.Canonical {
			if entry.Options.FieldCodec != row.Codec {
				t.Fatal("codec recovery record mismatch")
			}
			entry.Files.Resume = true
			result, e := EncodeStreamingClient(entry.Files, entry.Options, nil)
			if e != nil || !result.Recovered || result.SHA256 != entry.SHA256 || result.BackendSetupSeconds != 0 || result.BackendOwnedDeviceBytes != 0 {
				t.Fatal("ordinary saved codec recovery", row.Codec, e)
			}
		}
	}
}
