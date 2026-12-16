package liftrs

import (
	"fmt"
	"math"
	"strings"
)

// StreamingRuntimePoint measures one prefix/full FFT at a serialized retention
// capacity. ForwardSeconds/InverseSeconds include preload and final dirty flush.
// A curve is strictly increasing in ResidentBytes; interpolation stays within it.
type StreamingRuntimePoint struct {
	ResidentBytes                  uint64
	ForwardSeconds, InverseSeconds float64
}

// StreamingRuntimeCase applies only to the exact header and scheduling options,
// except admission cap and retained capacities. FixedSeconds covers everything
// outside FFT calls: source checks, setup, preparation/products, output, commit.
// APITotalSeconds instead supplies an exact complete measurement when component
// clocks are unavailable; it cannot be combined with fixed cost/curves and does
// not permit retention interpolation. Uncertainty is not a confidence bound.
type StreamingRuntimeCase struct {
	Header                  ScalingCodeHeader
	Options                 StreamingClientOptions
	APITotalSeconds         float64 `json:",omitempty"`
	FixedSeconds            float64
	Prefix, Full            []StreamingRuntimePoint
	Provenance, Uncertainty string
}

// StreamingRuntimeModel version1 composes the current five-FFT client schedule:
// two prefix forwards, one prefix inverse, one full forward and one full inverse.
// Boundary must be "api-total"; CLI startup/profile shutdown are outside it.
// Environment is an explicit calibration identifier, not automatic detection.
// Models are untrusted predictions, never correctness or resource guarantees.
type StreamingRuntimeModel struct {
	Version               int
	Boundary, Environment string
	Cases                 []StreamingRuntimeCase
}

type runtimeCaseKey struct {
	header  ScalingCodeHeader
	options StreamingClientOptions
}

func runtimeAnchorKey(p StreamingClientPlan) runtimeCaseKey {
	o := p.Options
	o.HostBufferLimit = 0
	return runtimeCaseKey{p.Header, o}
}

func runtimeModelKey(p StreamingClientPlan) runtimeCaseKey {
	o := p.Options
	o.HostBufferLimit = 0 // Admission-only; it does not change arithmetic/geometry.
	o.Prefix.ResidentBytes, o.Full.ResidentBytes = 0, 0
	return runtimeCaseKey{p.Header, o}
}

func finiteRuntime(value float64, zeroOK bool) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && (value > 0 || zeroOK && value == 0)
}

// Estimator validates and snapshots a model for the caller's explicit environment.
// Unsupported headers/settings/retention ranges return the uncalibrated sentinel;
// there is no dimension/worker/backend extrapolation or missing-cost fallback.
// Capacity is always rechecked by the ordinary complete-client planner.
func (m StreamingRuntimeModel) Estimator(environment string) (StreamingRuntimeEstimator, error) {
	if m.Version != 1 || m.Boundary != "api-total" || strings.TrimSpace(environment) == "" || m.Environment != environment || len(m.Cases) == 0 || len(m.Cases) > 128 {
		return nil, fmt.Errorf("runtime model requires version1/api-total, matching environment and1..128 cases")
	}
	cases := make(map[runtimeCaseKey]StreamingRuntimeCase, len(m.Cases))
	anchors := make(map[runtimeCaseKey]StreamingRuntimeEstimate)
	for _, c := range m.Cases {
		p, err := PlanStreamingClient(c.Header, c.Options)
		if err != nil {
			return nil, fmt.Errorf("runtime model case: %w", err)
		}
		if !finiteRuntime(c.FixedSeconds, true) || strings.TrimSpace(c.Provenance) == "" || strings.TrimSpace(c.Uncertainty) == "" {
			return nil, fmt.Errorf("runtime model needs nonnegative fixed cost, provenance and uncertainty")
		}
		if c.APITotalSeconds != 0 {
			if !finiteRuntime(c.APITotalSeconds, false) || c.FixedSeconds != 0 || len(c.Prefix) != 0 || len(c.Full) != 0 {
				return nil, fmt.Errorf("exact API anchor requires positive total and no component costs")
			}
			key := runtimeAnchorKey(p)
			if _, exists := anchors[key]; exists {
				return nil, fmt.Errorf("duplicate exact runtime anchor")
			}
			anchors[key] = StreamingRuntimeEstimate{Seconds: c.APITotalSeconds, Provenance: c.Provenance, Uncertainty: c.Uncertainty}
			continue
		}
		if c.Options.ResidentScope == "pipeline" {
			return nil, fmt.Errorf("pipeline workspace needs its own cost calibration; independent transform curves do not apply")
		}
		for j, curve := range [][]StreamingRuntimePoint{c.Prefix, c.Full} {
			phase := p.internal.Prefix
			if j == 1 {
				phase = p.internal.Full
			}
			extent := phase.Options.Elements * phase.Options.storedWidth()
			if len(curve) == 0 || len(curve) > 64 {
				return nil, fmt.Errorf("runtime curve requires1..64 points")
			}
			for i, point := range curve {
				if point.ResidentBytes > extent || (i > 0 && point.ResidentBytes <= curve[i-1].ResidentBytes) || !finiteRuntime(point.ForwardSeconds, false) || !finiteRuntime(point.InverseSeconds, false) || (point.ResidentBytes > 0 && c.Options.DiskMode != "reuse") {
					return nil, fmt.Errorf("runtime curve order, extent, storage or duration")
				}
			}
		}
		// The compiled estimator must not change when the input JSON object is
		// edited or reused by a caller after validation.
		c.Prefix = append([]StreamingRuntimePoint(nil), c.Prefix...)
		c.Full = append([]StreamingRuntimePoint(nil), c.Full...)
		key := runtimeModelKey(p)
		if _, exists := cases[key]; exists {
			return nil, fmt.Errorf("duplicate runtime model case")
		}
		cases[key] = c
	}
	return func(plan StreamingClientPlan) (StreamingRuntimeEstimate, error) {
		p, err := PlanStreamingClient(plan.Header, plan.Options)
		if err != nil {
			return StreamingRuntimeEstimate{}, err
		}
		// Prefer a matching measured complete anchor over a composed prediction.
		if cost, ok := anchors[runtimeAnchorKey(p)]; ok {
			return cost, nil
		}
		c, ok := cases[runtimeModelKey(p)]
		if !ok {
			return StreamingRuntimeEstimate{}, ErrStreamingRuntimeUncalibrated
		}
		pf, pi, okPrefix := interpolateRuntime(c.Prefix, p.internal.Prefix.ResidentBytes)
		ff, fi, okFull := interpolateRuntime(c.Full, p.internal.Full.ResidentBytes)
		if !okPrefix || !okFull {
			return StreamingRuntimeEstimate{}, ErrStreamingRuntimeUncalibrated
		}
		seconds := c.FixedSeconds + 2*pf + pi + ff + fi
		if !finiteRuntime(seconds, false) {
			return StreamingRuntimeEstimate{}, fmt.Errorf("composed runtime overflow")
		}
		return StreamingRuntimeEstimate{Seconds: seconds, Provenance: c.Provenance, Uncertainty: c.Uncertainty}, nil
	}, nil
}

func interpolateRuntime(points []StreamingRuntimePoint, retained uint64) (float64, float64, bool) {
	if retained < points[0].ResidentBytes || retained > points[len(points)-1].ResidentBytes {
		return 0, 0, false
	}
	for i, p := range points {
		if retained == p.ResidentBytes {
			return p.ForwardSeconds, p.InverseSeconds, true
		}
		if retained < p.ResidentBytes {
			a := points[i-1]
			fraction := float64(retained-a.ResidentBytes) / float64(p.ResidentBytes-a.ResidentBytes)
			return (1-fraction)*a.ForwardSeconds + fraction*p.ForwardSeconds, (1-fraction)*a.InverseSeconds + fraction*p.InverseSeconds, true
		}
	}
	panic("validated runtime curve range")
}
