package liftrs

import (
	"fmt"
	"sort"
	"strings"
)

// StreamingRangeConfigChoice identifies a calibrated plan and its original
// configuration. Budget preserves any stricter original disk constraint; the
// caller's current RAM/headroom/transport reserves apply to every choice.
type StreamingRangeConfigChoice struct {
	Configuration int
	Budget        StreamingRangeMemoryBudget
	Plan          StreamingRangePlan
	Estimate      StreamingRuntimeEstimate
}

// StreamingRangeConfigRejection retains the originating configuration and variant
// for an infeasible alternative. Uncalibrated alternatives are counted separately.
type StreamingRangeConfigRejection struct {
	Configuration int
	StreamingRangeRejection
}

// StreamingRangeConfigRanking compares trusted configurations at one current
// budget. Choices may include the same options with different model provenance.
// Equal forecasts retain input order. Uncalibrated counts are per configuration.
type StreamingRangeConfigRanking struct {
	Budget       StreamingRangeMemoryBudget
	Choices      []StreamingRangeConfigChoice
	Rejected     []StreamingRangeConfigRejection
	Uncalibrated int
}

// SelectStreamingRangeClient compares 1..16 trusted calibrated configurations
// under the current RAM/headroom/transport/disk budget and returns an immutable
// client ready for Rank or Encode. All configurations must match the caller's
// explicit environment; supply only currently available backend/worker/device
// choices. This does not detect hardware or transfer calibration across systems.
//
// Each configuration retains its previous principal-memory cap, in addition to
// the current budget. This keeps its known smaller-cache candidates available
// when more RAM would otherwise move the bounded search's quarter/half/full cache
// points. The existing per-configuration 16-variant/128-model-case limits remain.
// No data I/O, numerical allocation or backend initialization occurs. The selected
// client's Encode uses these same settings and the existing provisional-upload
// contract. No fitting calibrated choice returns ErrStreamingRuntimeUncalibrated;
// invalid configuration or model errors remain errors, never a heuristic fallback.
func SelectStreamingRangeClient(code *StreamingCodeRanges, message *StreamingRangeReader, configs []StreamingRangeClientConfig, budget StreamingRangeMemoryBudget, environment string) (*StreamingRangeClient, StreamingRangeConfigRanking, error) {
	return selectStreamingRangeClient(code, message, configs, budget, environment, nil)
}

// A plan constraint is composed into each client's estimator before ranking so
// the returned client's Encode cannot reselect an unavailable plan later.
func selectStreamingRangeClient(code *StreamingCodeRanges, message *StreamingRangeReader, configs []StreamingRangeClientConfig, budget StreamingRangeMemoryBudget, environment string, available func(StreamingRangePlan) bool) (*StreamingRangeClient, StreamingRangeConfigRanking, error) {

	out := StreamingRangeConfigRanking{Budget: budget}
	if len(configs) == 0 || len(configs) > 16 || strings.TrimSpace(environment) == "" {
		return nil, out, fmt.Errorf("range selection needs environment and1..16 configurations")
	}
	if err := validateStreamingRangeBudget(budget); err != nil {
		return nil, out, err
	}
	clients := make([]*StreamingRangeClient, len(configs))
	for i, config := range configs {
		if config.Environment != environment {
			return nil, out, fmt.Errorf("range configuration%d environment mismatch", i)
		}
		client, err := NewStreamingRangeClient(config)
		if err != nil {
			return nil, out, fmt.Errorf("range configuration%d: %w", i, err)
		}
		prior := config.Budget
		cap := prior.Memory.TotalBytes - prior.Memory.HeadroomBytes - prior.TransportBytes
		for j := range client.variants {
			o := &client.variants[j]
			if o.HostBufferLimit == 0 || o.HostBufferLimit > cap {
				o.HostBufferLimit = cap
			}
		}
		if available != nil {
			estimate := client.estimate
			client.estimate = func(plan StreamingRangePlan) (StreamingRuntimeEstimate, error) {
				if !available(plan) {
					return StreamingRuntimeEstimate{}, ErrStreamingRuntimeUncalibrated
				}
				return estimate(plan)
			}
		}
		client.budget = budget
		if prior.LocalFileBytes != 0 && (client.budget.LocalFileBytes == 0 || prior.LocalFileBytes < client.budget.LocalFileBytes) {
			client.budget.LocalFileBytes = prior.LocalFileBytes
		}
		ranked, err := client.Rank(code, message)
		if err != nil {
			return nil, out, fmt.Errorf("range configuration%d ranking: %w", i, err)
		}
		clients[i] = client
		out.Uncalibrated += ranked.Uncalibrated
		for _, rejected := range ranked.Rejected {
			out.Rejected = append(out.Rejected, StreamingRangeConfigRejection{i, rejected})
		}
		for _, choice := range ranked.Choices {
			out.Choices = append(out.Choices, StreamingRangeConfigChoice{i, client.budget, choice.Plan, choice.Estimate})
		}
	}
	sort.SliceStable(out.Choices, func(i, j int) bool { return out.Choices[i].Estimate.Seconds < out.Choices[j].Estimate.Seconds })
	if len(out.Choices) == 0 {
		return nil, out, fmt.Errorf("%w: no admitted calibrated configuration", ErrStreamingRuntimeUncalibrated)
	}
	return clients[out.Choices[0].Configuration], out, nil
}
