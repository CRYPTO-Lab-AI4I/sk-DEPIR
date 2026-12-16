package liftrs

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"time"
)

// StreamingRangeMemoryBudget reserves runtime headroom and caller-owned HTTP/
// upload buffers before numerical search. LocalFileBytes optionally caps private
// work (zero means no extra cap). Admission is not OS RSS/storage enforcement.
type StreamingRangeMemoryBudget struct {
	Memory                         StreamingMemoryBudget
	TransportBytes, LocalFileBytes uint64
}

// StreamingRangeRuntimeEstimator predicts complete range-client cost, including
// verification/fetching, backend setup, numerical/private I/O, upload and commit.
// Local api-total models are not interchangeable with this timing boundary.
// Unsupported configuration/hardware/transport returns the existing uncalibrated
// sentinel; approximate component forecasts are allowed with honest provenance.
type StreamingRangeRuntimeEstimator func(StreamingRangePlan) (StreamingRuntimeEstimate, error)

// StreamingRangeRuntimeChoice pairs an admitted plan with its complete cost forecast.
type StreamingRangeRuntimeChoice struct {
	Plan     StreamingRangePlan
	Estimate StreamingRuntimeEstimate
}

// StreamingRangeRejection identifies an explicitly supplied variant that could
// not be admitted. Options are not silently changed to fit that variant.
type StreamingRangeRejection struct {
	Variant int
	Reason  string
}

// StreamingRangeRuntimeRanking retains ordered choices and explicit exclusions.
type StreamingRangeRuntimeRanking struct {
	Budget       StreamingRangeMemoryBudget
	Choices      []StreamingRangeRuntimeChoice
	Rejected     []StreamingRangeRejection
	Uncalibrated int
}

// RankStreamingRangeClientMemory reuses the bounded tile/fusion/cache family for
// each explicit variant. Variants select available backend/workers/device limits,
// storage and lifetime modes; no hardware probing or slower-mode fallback occurs.
// Source caches/digests and transport reserve are removed before family search,
// then restored in each range plan so the largest fitting pool remains available.
// Equal predictions preserve variant/family order. Unsupported costs are counted,
// not zero; best means best among admitted calibrated choices, not global optimum.
// Enumeration/model metadata need runtime headroom; no domain arrays are allocated.
func RankStreamingRangeClientMemory(code *StreamingCodeRanges, message *StreamingRangeReader, variants []StreamingClientOptions, budget StreamingRangeMemoryBudget, estimate StreamingRangeRuntimeEstimator) (StreamingRangeRuntimeRanking, error) {
	out := StreamingRangeRuntimeRanking{Budget: budget}
	memory := budget.Memory
	if code == nil || code.source == nil || message == nil || estimate == nil || len(variants) == 0 || len(variants) > 16 || memory.TotalBytes == 0 || memory.HeadroomBytes >= memory.TotalBytes {
		return out, fmt.Errorf("range ranking needs sources,estimator,1..16 variants and RAM/headroom")
	}
	available := memory.TotalBytes - memory.HeadroomBytes
	if budget.TransportBytes >= available {
		return out, fmt.Errorf("range transport reserve exceeds available RAM")
	}
	available -= budget.TransportBytes
	sources := uint64(0)
	for _, bytes := range []uint64{code.source.ResourceBytes(), message.ResourceBytes()} {
		if bytes >= available-sources {
			return out, fmt.Errorf("range input caches/digests exceed available RAM")
		}
		sources += bytes
	}
	if message.size != (code.header.K*uint64(code.header.Spec.FieldDegree)+7)/8 {
		return out, fmt.Errorf("range message extent")
	}
	numericBudget := StreamingMemoryBudget{TotalBytes: memory.TotalBytes - budget.TransportBytes - sources, HeadroomBytes: memory.HeadroomBytes}
	type evaluated struct {
		estimate StreamingRuntimeEstimate
		err      error
	}
	memo := make(map[StreamingClientOptions]evaluated)
	seen := make(map[StreamingClientOptions]bool)
	unknown := make(map[StreamingClientOptions]bool)
	key := func(options StreamingClientOptions) StreamingClientOptions {
		options.HostBufferLimit = 0
		return options
	}
	for i, variant := range variants {
		cap := available
		if variant.HostBufferLimit != 0 {
			cap = min(cap, variant.HostBufferLimit)
		}
		reject := func(err error) {
			out.Rejected = append(out.Rejected, StreamingRangeRejection{Variant: i, Reason: err.Error()})
		}
		if cap <= sources {
			reject(fmt.Errorf("explicit host cap cannot hold input caches"))
			continue
		}
		numeric := variant
		numeric.HostBufferLimit = cap - sources
		base, err := PlanStreamingClient(code.header, numeric)
		if err != nil {
			reject(err)
			continue
		}
		if budget.LocalFileBytes != 0 && base.WorkspaceBytes > budget.LocalFileBytes {
			reject(fmt.Errorf("private workspace exceeds local-file limit"))
			continue
		}
		restore := func(p StreamingClientPlan) (StreamingRangePlan, error) {
			o := p.Options
			o.HostBufferLimit += sources
			return PlanStreamingRangeClient(code, message, o)
		}
		adapted := func(p StreamingClientPlan) (StreamingRuntimeEstimate, error) {
			k := key(p.Options)
			if prior, ok := memo[k]; ok {
				return prior.estimate, prior.err
			}
			plan, err := restore(p)
			if err != nil {
				return StreamingRuntimeEstimate{}, err
			}
			cost, err := estimate(plan)
			if errors.Is(err, ErrStreamingRuntimeUncalibrated) {
				unknown[k] = true
			}
			memo[k] = evaluated{cost, err}
			return cost, err
		}
		ranked, err := RankStreamingClientMemory(code.header, numeric, numericBudget, adapted)
		if err != nil {
			return out, err
		}
		for _, choice := range ranked.Choices {
			k := key(choice.Plan.Options)
			if seen[k] {
				continue
			}
			seen[k] = true
			plan, err := restore(choice.Plan)
			if err != nil {
				return out, err
			}
			out.Choices = append(out.Choices, StreamingRangeRuntimeChoice{plan, choice.Estimate})
		}
	}
	out.Uncalibrated = len(unknown)
	sort.SliceStable(out.Choices, func(i, j int) bool { return out.Choices[i].Estimate.Seconds < out.Choices[j].Estimate.Seconds })
	return out, nil
}

// StreamingRangeSelection records the chosen prediction and resource admission.
// Rejected/uncalibrated alternatives remain visible; execution result has the exact
// selected Options. Cost predictions and budgets do not change output correctness.
type StreamingRangeSelection struct {
	Budget                   StreamingRangeMemoryBudget
	Estimate                 StreamingRuntimeEstimate
	Calibrated, Uncalibrated int
	Rejected                 []StreamingRangeRejection
}

// StreamingRangeBudgetResult separates selection from measured encoder execution.
type StreamingRangeBudgetResult struct {
	Result                         StreamingRangeResult
	Selection                      StreamingRangeSelection
	SelectionSeconds, TotalSeconds float64
}

// EncodeStreamingRangesWithBudget ranks and executes the best fitting calibrated
// choice through the same range encoder. Planning failures abort an unpublished
// upload; after execution begins its ordinary commit/abort rules apply once.
// Caller supplies only available compute variants and a range-specific model.
// There is no model-less heuristic, automatic CUDA discovery or silent override.
func EncodeStreamingRangesWithBudget(code *StreamingCodeRanges, message *StreamingRangeReader, work [2]*os.File, upload StreamingUpload, revision string, variants []StreamingClientOptions, budget StreamingRangeMemoryBudget, estimate StreamingRangeRuntimeEstimator, notice func(string, uint64, uint64)) (out StreamingRangeBudgetResult, err error) {
	began := time.Now()
	defer func() { out.TotalSeconds = time.Since(began).Seconds() }()
	if upload == nil {
		return out, fmt.Errorf("provisional upload required")
	}
	ranked, err := RankStreamingRangeClientMemory(code, message, variants, budget, estimate)
	out.SelectionSeconds = time.Since(began).Seconds()
	out.Selection = StreamingRangeSelection{Budget: budget, Calibrated: len(ranked.Choices), Uncalibrated: ranked.Uncalibrated, Rejected: ranked.Rejected}
	if err == nil && len(ranked.Choices) == 0 {
		err = fmt.Errorf("no admitted calibrated range configuration")
	}
	if err != nil {
		return out, errors.Join(err, upload.Abort())
	}
	selected := ranked.Choices[0]
	out.Selection.Estimate = selected.Estimate
	// Drop enumerated plans before backend/data allocation; heap release still
	// depends on Go GC and is covered by caller runtime headroom, not the payload cap.
	options := selected.Plan.Numerical.Options
	ranked.Choices = nil
	out.Result, err = EncodeStreamingRanges(code, message, work, upload, revision, options, notice)
	return out, err
}
