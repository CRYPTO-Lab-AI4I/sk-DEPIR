package liftrs

import (
	"fmt"
	"strings"
)

// StreamingTransformShape identifies one file-backed FFT geometry and schedule.
// This model covers independent serialized per-transform caches,not pipeline or
// native-word workspaces. Field parameters use the implementation's canonical
// field for FieldDegree. Environment must also pin code revision/hardware/storage.
// Tile.ResidentBytes must be zero; curve points supply this independent variable.
type StreamingTransformShape struct {
	FieldDegree, Dimension, Workers int
	Backend                         string // cpu or cuda (one optional GPU plus host workers).
	Tile                            StreamingTileOptions
	FieldCodec                      string `json:",omitempty"`
	FieldPacking, VectorLayout      string
	InPlace, GPUBlocks              bool
}

// StreamingTransformCalibration predicts one complete transform,including cache
// preload,final dirty flush and fsync. Setup/oracle and all other encoding stages
// are excluded. Boundary must be "file-transform". Never substitute this type
// directly for a complete-client estimator or multiply a component gain across
// unmeasured stages. Points interpolate only within exact calibrated geometry.
type StreamingTransformCalibration struct {
	Version                 int
	Boundary, Environment   string
	Shape                   StreamingTransformShape
	Points                  []StreamingRuntimePoint
	Provenance, Uncertainty string
}

// StreamingTransformEstimator predicts an exact shape at the requested serialized
// cache capacity/direction. Unknown shapes or capacities return the uncalibrated
// sentinel; it performs no source I/O,backend probing or domain allocation.
type StreamingTransformEstimator func(StreamingTransformShape, uint64, bool) (StreamingRuntimeEstimate, error)

// Estimator checks representation/geometry and snapshots the calibration curve.
// There is no field/domain/worker/layout or cache-lifetime extrapolation. Estimates
// and finite-sample interpolation errors are not confidence or capacity bounds.
func (m StreamingTransformCalibration) Estimator(environment string) (StreamingTransformEstimator, error) {
	s := m.Shape
	if m.Version != 1 || m.Boundary != "file-transform" || strings.TrimSpace(environment) == "" || m.Environment != environment || strings.TrimSpace(m.Provenance) == "" || strings.TrimSpace(m.Uncertainty) == "" || len(m.Points) == 0 || len(m.Points) > 64 {
		return nil, fmt.Errorf("transform calibration needs version1/file-transform,matching environment,provenance/uncertainty and1..64 points")
	}
	if s.FieldDegree < 2 || s.FieldDegree > 20 || s.Dimension < 1 || s.Dimension > 2*s.FieldDegree || s.Workers < 1 || s.Workers > 64 || (s.Backend != "cpu" && s.Backend != "cuda") || (s.Backend == "cuda" && s.FieldDegree > 18) || (s.GPUBlocks && s.Backend != "cuda") || s.Tile.ResidentBytes != 0 || (s.VectorLayout != "scalar" && s.VectorLayout != "native") || (s.FieldPacking != "byte" && s.FieldPacking != "native") {
		return nil, fmt.Errorf("transform calibration shape/available backend/explicit representation")
	}
	if err := validateFieldCodec(s.FieldCodec, s.FieldPacking); err != nil {
		return nil, err
	}
	width := uint64(4)
	if s.FieldDegree > 16 {
		width = 8
	}
	bits := 0
	if s.FieldPacking == "byte" {
		bits = 2 * s.FieldDegree
	}
	t := s.Tile
	// Admission here validates geometry only. Actual deployment RAM is rechecked
	// by the client planner; this large arithmetic cap allocates no payloads.
	p, err := newFileFFTPlan(fileFFTOptions{Elements: uint64(1) << uint(s.Dimension), Width: width, FieldBits: bits, InPlace: s.InPlace, TileBytes: t.TileBytes, TransposeEdge: t.TransposeEdge, FuseLevels: t.FuseLevels, TaylorSnapshot: t.TaylorSnapshot, TaylorReads: t.TaylorReads, TaylorWords: t.TaylorWords, VectorWords: t.VectorWords, HostLimit: 1 << 50})
	if err != nil {
		return nil, err
	}
	extent := p.Options.Elements * p.Options.storedWidth()
	points := append([]StreamingRuntimePoint(nil), m.Points...)
	for i, v := range points {
		if v.ResidentBytes > extent || (!s.InPlace && v.ResidentBytes != 0) || (i > 0 && v.ResidentBytes <= points[i-1].ResidentBytes) || !finiteRuntime(v.ForwardSeconds, false) || !finiteRuntime(v.InverseSeconds, false) {
			return nil, fmt.Errorf("transform curve order/extent/storage/durations")
		}
	}
	return func(shape StreamingTransformShape, retained uint64, inverse bool) (StreamingRuntimeEstimate, error) {
		if shape != s {
			return StreamingRuntimeEstimate{}, ErrStreamingRuntimeUncalibrated
		}
		forward, backward, ok := interpolateRuntime(points, retained)
		if !ok {
			return StreamingRuntimeEstimate{}, ErrStreamingRuntimeUncalibrated
		}
		seconds := forward
		if inverse {
			seconds = backward
		}
		return StreamingRuntimeEstimate{Seconds: seconds, Provenance: m.Provenance, Uncertainty: m.Uncertainty}, nil
	}, nil
}
