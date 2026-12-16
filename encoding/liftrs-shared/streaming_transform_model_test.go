package liftrs

import (
	"errors"
	"testing"
)

func transformCalibrationFixture(backend string) StreamingTransformCalibration {
	return StreamingTransformCalibration{Version: 1, Boundary: "file-transform", Environment: "synthetic", Shape: StreamingTransformShape{FieldDegree: 4, Dimension: 8, Workers: 4, Backend: backend, Tile: StreamingTileOptions{TileBytes: 1024, TransposeEdge: 8, FuseLevels: 1, TaylorReads: "coalesced"}, FieldPacking: "byte", VectorLayout: "scalar", InPlace: true, GPUBlocks: backend == "cuda"}, Points: []StreamingRuntimePoint{{0, 4, 5}, {256, 2, 3}}, Provenance: "synthetic", Uncertainty: "arithmetic check only"}
}

func TestStreamingTransformCalibration(t *testing.T) {
	for _, backend := range []string{"cpu", "cuda"} {
		m := transformCalibrationFixture(backend)
		estimate, err := m.Estimator(m.Environment)
		if err != nil {
			t.Fatal(err)
		}
		for _, inverse := range []bool{false, true} {
			want := 3.
			if inverse {
				want = 4
			}
			got, err := estimate(m.Shape, 128, inverse)
			if err != nil || got.Seconds != want {
				t.Fatal(backend, inverse, got, err)
			}
		}
		m.Points[0].ForwardSeconds = 999
		if got, err := estimate(m.Shape, 0, false); err != nil || got.Seconds != 4 {
			t.Fatal("mutable curve", got, err)
		}
		if _, err := estimate(m.Shape, 257, false); !errors.Is(err, ErrStreamingRuntimeUncalibrated) {
			t.Fatal("capacity extrapolation", err)
		}
		changed := m.Shape
		changed.Workers++
		if _, err := estimate(changed, 0, false); !errors.Is(err, ErrStreamingRuntimeUncalibrated) {
			t.Fatal("shape extrapolation", err)
		}
	}
	for i, change := range []func(*StreamingTransformCalibration){
		func(m *StreamingTransformCalibration) { m.Boundary = "api-total" },
		func(m *StreamingTransformCalibration) { m.Environment = "wrong" },
		func(m *StreamingTransformCalibration) { m.Shape.Tile.ResidentBytes = 1 },
		func(m *StreamingTransformCalibration) { m.Shape.Dimension = 9 },
		func(m *StreamingTransformCalibration) { m.Shape.FieldPacking = "auto" },
		func(m *StreamingTransformCalibration) { m.Points[1].ResidentBytes = 257 },
		func(m *StreamingTransformCalibration) { m.Points[1].ResidentBytes = 0 },
		func(m *StreamingTransformCalibration) { m.Points[0].ForwardSeconds = 0 },
	} {
		m := transformCalibrationFixture("cpu")
		change(&m)
		if _, err := m.Estimator("synthetic"); err == nil {
			t.Fatal("invalid calibration", i)
		}
	}
}
