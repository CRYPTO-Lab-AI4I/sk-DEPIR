package liftrs

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestStreamingTransformCalibrationReplay(t *testing.T) {
	path, out := os.Getenv("PIR_TRANSFORM_MODELS"), os.Getenv("PIR_TRANSFORM_MODEL_OUT")
	if path == "" || out == "" {
		t.Skip("explicit verified transform calibration import")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var models []StreamingTransformCalibration
	if err = json.Unmarshal(raw, &models); err != nil || len(models) != 6 {
		t.Fatal("six CPU/GPU geometry models required", err)
	}
	var heldout []map[string]any
	for _, m := range models {
		estimate, err := m.Estimator(m.Environment)
		if err != nil {
			t.Fatal(err)
		}
		for _, point := range m.Points {
			for _, inverse := range []bool{false, true} {
				want := point.ForwardSeconds
				if inverse {
					want = point.InverseSeconds
				}
				got, e := estimate(m.Shape, point.ResidentBytes, inverse)
				if e != nil || math.Abs(got.Seconds-want) > 1e-10 {
					t.Fatal("exact measured point", got, e)
				}
			}
		}
		// Hold out interior points to report interpolation residuals without claiming
		// statistical bounds or treating kernel curves as complete encoding models.
		endpoints := m
		endpoints.Points = []StreamingRuntimePoint{m.Points[0], m.Points[len(m.Points)-1]}
		linear, err := endpoints.Estimator(m.Environment)
		if err != nil {
			t.Fatal(err)
		}
		for _, point := range m.Points[1 : len(m.Points)-1] {
			for _, inverse := range []bool{false, true} {
				want := point.ForwardSeconds
				if inverse {
					want = point.InverseSeconds
				}
				got, e := linear(m.Shape, point.ResidentBytes, inverse)
				if e != nil {
					t.Fatal(e)
				}
				heldout = append(heldout, map[string]any{"shape": m.Shape, "resident_bytes": point.ResidentBytes, "inverse": inverse, "measured_seconds": want, "predicted_seconds": got.Seconds, "error_percent": 100 * (got.Seconds/want - 1)})
			}
		}
	}
	data, err := json.MarshalIndent(heldout, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(out, "heldout.json"), append(data, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}
