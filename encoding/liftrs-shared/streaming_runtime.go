package liftrs

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

// StreamingMemoryBudget separates a user RAM allowance from principal encoding
// buffers. HeadroomBytes reserves runtime/GC, queues and file cache; it must be
// chosen for the deployment. This is planning admission, not an OS RSS limit.
type StreamingMemoryBudget struct {
	TotalBytes, HeadroomBytes uint64
}

// StreamingRuntimeEstimate predicts complete client latency, including reusable
// source verification, setup/load, encoding, output and persistence within the caller's model.
// Provenance identifies calibration and its hardware/storage/worker assumptions.
// Seconds is a prediction, not a measured result or a conservative bound.
type StreamingRuntimeEstimate struct {
	Seconds     float64
	Provenance  string
	Uncertainty string `json:",omitempty"` // Model applicability/sample limits, not an error bound.
}

// ErrStreamingRuntimeUncalibrated means a model cannot predict this configuration.
// It must not be assigned zero cost or silently ranked using an unrelated shape.
var ErrStreamingRuntimeUncalibrated = errors.New("streaming runtime uncalibrated")

// StreamingRuntimeEstimator evaluates the complete plan without executing it.
// Return ErrStreamingRuntimeUncalibrated for unsupported shapes/backends/settings.
// Models must account for complete cost, not just a transform or GPU kernel, and
// preserve calibration provenance. Ordinary planning never initializes CUDA.
type StreamingRuntimeEstimator func(StreamingClientPlan) (StreamingRuntimeEstimate, error)

// StreamingRuntimeChoice pairs a feasible plan with its complete-cost prediction.
type StreamingRuntimeChoice struct {
	Plan     StreamingClientPlan
	Estimate StreamingRuntimeEstimate
}

// StreamingRuntimeRanking sorts calibrated candidates by predicted seconds.
// Uncalibrated counts feasible configurations omitted for lack of a model. The
// first choice is best only among calibrated members of the planner's bounded
// family, not every possible schedule. No choice is executed automatically.
type StreamingRuntimeRanking struct {
	Budget       StreamingMemoryBudget
	Choices      []StreamingRuntimeChoice
	Uncalibrated int
}

// RankStreamingClientMemory applies a total RAM allowance and explicit headroom,
// enumerates the shared memory-schedule family, and ranks available predictions.
// A nonzero options.HostBufferLimit remains an additional principal-buffer cap;
// zero derives it from TotalBytes-HeadroomBytes. Other explicit settings/budgets
// stay fixed. Invalid baseline admission or a malformed/failed model is an error.
// No calibrated choices returns an empty ranking with an Uncalibrated count,
// never a claim that the ordinary baseline is fastest. Equal costs preserve the
// original enumeration order (the unchanged baseline comes first).
func RankStreamingClientMemory(h ScalingCodeHeader, options StreamingClientOptions, budget StreamingMemoryBudget, estimate StreamingRuntimeEstimator) (StreamingRuntimeRanking, error) {
	out := StreamingRuntimeRanking{Budget: budget}
	if budget.TotalBytes == 0 || budget.HeadroomBytes >= budget.TotalBytes || estimate == nil {
		return out, fmt.Errorf("runtime ranking requires RAM, smaller headroom and an estimator")
	}
	available := budget.TotalBytes - budget.HeadroomBytes
	if options.HostBufferLimit == 0 || options.HostBufferLimit > available {
		options.HostBufferLimit = available
	}
	plans, err := PlanStreamingClientMemory(h, options)
	if err != nil {
		return out, err
	}
	for _, plan := range plans {
		cost, err := estimate(plan)
		if errors.Is(err, ErrStreamingRuntimeUncalibrated) {
			out.Uncalibrated++
			continue
		}
		if err != nil {
			return StreamingRuntimeRanking{}, fmt.Errorf("streaming runtime model: %w", err)
		}
		if cost.Seconds <= 0 || math.IsNaN(cost.Seconds) || math.IsInf(cost.Seconds, 0) || cost.Provenance == "" {
			return StreamingRuntimeRanking{}, fmt.Errorf("runtime estimate needs finite positive seconds and provenance")
		}
		out.Choices = append(out.Choices, StreamingRuntimeChoice{Plan: plan, Estimate: cost})
	}
	sort.SliceStable(out.Choices, func(i, j int) bool {
		return out.Choices[i].Estimate.Seconds < out.Choices[j].Estimate.Seconds
	})
	return out, nil
}
