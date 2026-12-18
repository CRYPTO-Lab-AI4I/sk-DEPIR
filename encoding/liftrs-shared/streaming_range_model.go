package liftrs

import (
	"fmt"
	"strings"
)

// StreamingRangeTraffic describes successful synchronous calls and payload bytes,
// including repeated fetches. Supply per-encoding demand, not cumulative reader
// counters including construction. Projected/upper demands are permitted when
// labeled; a manifest's object size alone does not describe repeated I/O.
type StreamingRangeTraffic struct{ Calls, Bytes uint64 }

// StreamingRangeServiceCost models seconds = Calls*CallSeconds + Bytes/rate.
// Fetch rates include transport and chunk verification; upload rates cover sink
// Write service. Calls are client I/O calls, not necessarily storage HTTP requests.
// Zero rate means uncalibrated when bytes are nonzero. No concurrency is assumed.
type StreamingRangeServiceCost struct{ BytesPerSecond, CallSeconds float64 }

// StreamingRangeRuntimeCase binds a nontransport forecast and traffic to one
// exact configuration and verification chunk shape, ignoring only host admission
// cap. LocalSeconds includes backend setup, arithmetic, private I/O and packing,
// but excludes fetch/chunk verification, synchronous upload Writes and Commit.
// Both measured components and microbenchmark projections require provenance and
// explicit uncertainty. Exact cases take priority; an optional SerializedCache
// hypothesis prices only supported pipeline extents against a matching base case.
type StreamingRangeRuntimeCase struct {
	SerializedCache                   *StreamingSerializedCacheCost `json:",omitempty"` // Optional explicit serialized-pipeline read-cost hypothesis;nil keeps exact-case-only pricing.
	Header                            ScalingCodeHeader
	Options                           StreamingClientOptions
	CodeChunkBytes, MessageChunkBytes uint64
	LocalSeconds                      float64
	Code, Message, Upload             StreamingRangeTraffic
	Provenance, Uncertainty           string
}

// StreamingRangeRuntimeModel composes serial range-encode latency, excluding
// source construction, manifest production and selection. Environment explicitly
// binds hardware, workers, private storage, source warm state and transport.
// It does not import local api-total checksum/fsync anchors, probe hardware,
// infer request amplification or turn a prediction into a bound.
type StreamingRangeRuntimeModel struct {
	Version                 int
	Boundary, Environment   string // Version1, "range-encode", exact caller environment.
	Cases                   []StreamingRangeRuntimeCase
	Code, Message, Upload   StreamingRangeServiceCost
	CommitSeconds           float64
	Provenance, Uncertainty string // Transport calibration/assumptions, separate from local cases.
}

type rangeRuntimeKey struct {
	numerical               runtimeCaseKey
	codeChunk, messageChunk uint64
}

func rangeModelKey(h ScalingCodeHeader, o StreamingClientOptions, codeChunk, messageChunk uint64) rangeRuntimeKey {
	o.HostBufferLimit = 0
	return rangeRuntimeKey{runtimeCaseKey{h, o}, codeChunk, messageChunk}
}

func validRangeTraffic(d StreamingRangeTraffic) bool {
	return d.Calls == 0 && d.Bytes == 0 || d.Calls > 0 && d.Bytes >= d.Calls
}

func rangeServiceSeconds(d StreamingRangeTraffic, service StreamingRangeServiceCost) (float64, error) {
	if d.Bytes == 0 {
		return 0, nil
	}
	if service.BytesPerSecond == 0 {
		return 0, ErrStreamingRuntimeUncalibrated
	}
	seconds := float64(d.Calls)*service.CallSeconds + float64(d.Bytes)/service.BytesPerSecond
	if !finiteRuntime(seconds, false) {
		return 0, fmt.Errorf("range service runtime overflow")
	}
	return seconds, nil
}

// Estimator validates and snapshots cases and transport assumptions. Unknown
// shape/options/chunk or required zero-rate service returns the uncalibrated
// sentinel unless an explicit cache hypothesis supports that extent. It recomputes numerical admission and checks the supplied range-plan
// ledger; selection still independently enforces source/transport RAM and disk.
func (m StreamingRangeRuntimeModel) Estimator(environment string) (StreamingRangeRuntimeEstimator, error) {
	if m.Version != 1 || m.Boundary != "range-encode" || strings.TrimSpace(environment) == "" || m.Environment != environment || len(m.Cases) == 0 || len(m.Cases) > 128 || strings.TrimSpace(m.Provenance) == "" || strings.TrimSpace(m.Uncertainty) == "" || !finiteRuntime(m.CommitSeconds, true) {
		return nil, fmt.Errorf("range model requires version1/range-encode,matching environment,1..128 cases and explicit provenance/uncertainty")
	}
	for _, s := range []StreamingRangeServiceCost{m.Code, m.Message, m.Upload} {
		if !finiteRuntime(s.BytesPerSecond, true) || !finiteRuntime(s.CallSeconds, true) {
			return nil, fmt.Errorf("range service needs nonnegative finite rate/latency")
		}
	}
	cases := make(map[rangeRuntimeKey]StreamingRangeRuntimeCase, len(m.Cases))
	for _, c := range m.Cases {
		p, err := PlanStreamingClient(c.Header, c.Options)
		if err != nil {
			return nil, fmt.Errorf("range model case: %w", err)
		}
		if c.CodeChunkBytes == 0 || c.MessageChunkBytes == 0 || !finiteRuntime(c.LocalSeconds, false) || strings.TrimSpace(c.Provenance) == "" || strings.TrimSpace(c.Uncertainty) == "" {
			return nil, fmt.Errorf("range case needs chunks,positive local cost,provenance and uncertainty")
		}
		if !validRangeTraffic(c.Code) || !validRangeTraffic(c.Message) || !validRangeTraffic(c.Upload) || c.Upload.Bytes != p.PackedOutputBytes {
			return nil, fmt.Errorf("range traffic calls/bytes or complete output extent")
		}
		// Every verified source call returns at most one chunk, even at the tail.
		for _, x := range []struct {
			d     StreamingRangeTraffic
			chunk uint64
		}{{c.Code, c.CodeChunkBytes}, {c.Message, c.MessageChunkBytes}} {
			if x.d.Bytes > 0 && (x.d.Bytes-1)/x.chunk+1 > x.d.Calls {
				return nil, fmt.Errorf("range traffic exceeds chunk capacity")
			}
		}
		if c.SerializedCache != nil {
			owned := *c.SerializedCache
			if err = owned.validate(c.Options); err != nil {
				return nil, err
			}
			c.SerializedCache = &owned
		}
		k := rangeModelKey(c.Header, c.Options, c.CodeChunkBytes, c.MessageChunkBytes)
		if _, ok := cases[k]; ok {
			return nil, fmt.Errorf("duplicate range runtime case")
		}
		cases[k] = c
	}
	// Retain value cases plus owned optional cache-cost snapshots. Editing decoded
	// models after compilation cannot alter their estimator.
	return func(plan StreamingRangePlan) (StreamingRuntimeEstimate, error) {
		p, err := PlanStreamingClient(plan.Numerical.Header, plan.Numerical.Options)
		if err != nil {
			return StreamingRuntimeEstimate{}, err
		}
		host := p.EncodingHostBytes + p.ManagedHostReserveBytes
		if host > p.Options.HostBufferLimit || plan.CodeRangeBytes > p.Options.HostBufferLimit-host {
			return StreamingRuntimeEstimate{}, fmt.Errorf("range model source host cap")
		}
		host += plan.CodeRangeBytes
		if plan.MessageRangeBytes > p.Options.HostBufferLimit-host {
			return StreamingRuntimeEstimate{}, fmt.Errorf("range model input host cap")
		}
		host += plan.MessageRangeBytes
		if host != plan.HostBytes || plan.LocalFileBytes != p.WorkspaceBytes {
			return StreamingRuntimeEstimate{}, fmt.Errorf("range model plan ledger")
		}
		c, ok := cases[rangeModelKey(p.Header, p.Options, plan.CodeChunkBytes, plan.MessageChunkBytes)]
		adjustment := 0.
		if !ok {
			base, supported := serializedCacheBase(p)
			if !supported {
				return StreamingRuntimeEstimate{}, ErrStreamingRuntimeUncalibrated
			}
			c, ok = cases[rangeModelKey(p.Header, base, plan.CodeChunkBytes, plan.MessageChunkBytes)]
			if !ok || c.SerializedCache == nil {
				return StreamingRuntimeEstimate{}, ErrStreamingRuntimeUncalibrated
			}
			adjustment = c.SerializedCache.adjustment(p)
			c.Provenance += "; cache: " + c.SerializedCache.Provenance
			c.Uncertainty += "; cache: " + c.SerializedCache.Uncertainty
		}
		seconds := c.LocalSeconds + adjustment + m.CommitSeconds
		for _, x := range []struct {
			d StreamingRangeTraffic
			s StreamingRangeServiceCost
		}{{c.Code, m.Code}, {c.Message, m.Message}, {c.Upload, m.Upload}} {
			part, err := rangeServiceSeconds(x.d, x.s)
			if err != nil {
				return StreamingRuntimeEstimate{}, err
			}
			seconds += part
		}
		if !finiteRuntime(seconds, false) {
			return StreamingRuntimeEstimate{}, fmt.Errorf("range total runtime overflow")
		}
		return StreamingRuntimeEstimate{Seconds: seconds, Provenance: c.Provenance + "; transport: " + m.Provenance, Uncertainty: c.Uncertainty + "; transport: " + m.Uncertainty}, nil
	}, nil
}
