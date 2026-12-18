package liftrs

import (
	"errors"
	"strings"
	"testing"
)

// Calibration is synthetic: the best cache size lies between the larger
// budget's quarter/half/full points. No timing or physical-memory claim is made.
func rangeSelectionFixture(t *testing.T, code *StreamingCodeRanges, input *StreamingRangeReader, backend, library string, pool uint64) StreamingRangeClientConfig {
	t.Helper()
	o := smallPublicClientOptions(backend, library)
	o.DiskMode, o.FieldPacking = "reuse", "byte"
	o.ResidentScope, o.ResidentFormat = "pipeline", "native"
	base, err := PlanStreamingRangeClient(code, input, o)
	if err != nil {
		t.Fatal(err)
	}
	o.HostBufferLimit = 0
	budget := StreamingRangeMemoryBudget{Memory: StreamingMemoryBudget{TotalBytes: base.HostBytes + pool + 4096 + 1024, HeadroomBytes: 4096}, TransportBytes: 1024, LocalFileBytes: base.LocalFileBytes}
	cost := func(p StreamingRangePlan) (StreamingRuntimeEstimate, error) {
		seconds := 10.0
		if p.Numerical.ResidentPoolBytes == 384 {
			seconds = 1
		}
		return StreamingRuntimeEstimate{Seconds: seconds, Provenance: "synthetic cache curve"}, nil
	}
	ranked, err := RankStreamingRangeClientMemory(code, input, []StreamingClientOptions{o}, budget, cost)
	if err != nil || len(ranked.Choices) == 0 {
		t.Fatal("selection fixture", err)
	}
	m, _ := rangeRuntimeFixture(t, backend)
	seed := m.Cases[0]
	m.Cases = nil
	for _, choice := range ranked.Choices {
		c := seed
		c.Header, c.Options = code.header, choice.Plan.Numerical.Options
		c.CodeChunkBytes, c.MessageChunkBytes = choice.Plan.CodeChunkBytes, choice.Plan.MessageChunkBytes
		c.LocalSeconds = choice.Estimate.Seconds
		m.Cases = append(m.Cases, c)
	}
	return StreamingRangeClientConfig{Version: 1, Environment: m.Environment, Revision: strings.Repeat("a", 40), Budget: budget, Variants: []StreamingClientOptions{o}, Model: m}
}

func TestStreamingRangeConfigSelection(t *testing.T) {
	for _, backend := range []string{"cpu", "cuda"} {
		code, input, _ := rangeClientFixture(t, 4)
		small := rangeSelectionFixture(t, code, input, backend, "/trusted/plugin.so", 384)
		large := rangeSelectionFixture(t, code, input, backend, "/trusted/plugin.so", 1024)
		budget := large.Budget
		budget.Memory.TotalBytes += 4096
		budget.Memory.HeadroomBytes += 1024
		beforeCode, beforeInput := code.source.Stats(), input.Stats()
		client, ranked, err := SelectStreamingRangeClient(code, input, []StreamingRangeClientConfig{large, small}, budget, small.Environment)
		if err != nil || len(ranked.Choices) == 0 || ranked.Choices[0].Configuration != 1 || ranked.Choices[0].Plan.Numerical.ResidentPoolBytes != 384 {
			t.Fatal("lost faster fitting cache", backend, err, ranked)
		}
		if code.source.Stats() != beforeCode || input.Stats() != beforeInput {
			t.Fatal("selection read source data")
		}
		for _, c := range ranked.Choices {
			if c.Plan.HostBytes+budget.Memory.HeadroomBytes+budget.TransportBytes > budget.Memory.TotalBytes || c.Plan.LocalFileBytes > budget.LocalFileBytes {
				t.Fatal("current budget escaped")
			}
		}
		// The returned client reuses the exact capped settings for execution;
		// caller edits and extra RAM cannot move its cache enumeration points.
		small.Variants[0].Backend = "unavailable"
		small.Model.Cases[0].LocalSeconds = 999
		again, err := client.Rank(code, input)
		if err != nil || again.Choices[0].Plan != ranked.Choices[0].Plan || again.Choices[0].Estimate != ranked.Choices[0].Estimate {
			t.Fatal("selected client changed", backend, err)
		}
	}
}

func TestStreamingRangeConfigSelectionErrors(t *testing.T) {
	code, input, _ := rangeClientFixture(t, 4)
	c := rangeSelectionFixture(t, code, input, "cpu", "", 384)
	for _, configs := range [][]StreamingRangeClientConfig{nil, make([]StreamingRangeClientConfig, 17)} {
		if _, _, err := SelectStreamingRangeClient(code, input, configs, c.Budget, c.Environment); err == nil {
			t.Fatal("configuration count")
		}
	}
	if _, _, err := SelectStreamingRangeClient(code, input, []StreamingRangeClientConfig{c}, c.Budget, "wrong"); err == nil {
		t.Fatal("environment transferred")
	}
	budget := c.Budget
	budget.LocalFileBytes--
	if _, ranking, err := SelectStreamingRangeClient(code, input, []StreamingRangeClientConfig{c}, budget, c.Environment); !errors.Is(err, ErrStreamingRuntimeUncalibrated) || len(ranking.Rejected) != 1 {
		t.Fatal("disk constraint lost", err, ranking)
	}
	priorDisk := c
	priorDisk.Budget.LocalFileBytes--
	budget = c.Budget
	budget.LocalFileBytes = 0
	if _, ranking, err := SelectStreamingRangeClient(code, input, []StreamingRangeClientConfig{priorDisk}, budget, c.Environment); !errors.Is(err, ErrStreamingRuntimeUncalibrated) || len(ranking.Rejected) != 1 {
		t.Fatal("original disk constraint relaxed", err)
	}
	priorCap := c
	priorCap.Variants = append([]StreamingClientOptions(nil), c.Variants...)
	priorCap.Variants[0].HostBufferLimit = 1
	if _, ranking, err := SelectStreamingRangeClient(code, input, []StreamingRangeClientConfig{priorCap}, c.Budget, c.Environment); !errors.Is(err, ErrStreamingRuntimeUncalibrated) || len(ranking.Rejected) != 1 {
		t.Fatal("explicit principal cap relaxed", err)
	}
	unknown := c
	unknown.Variants = append([]StreamingClientOptions(nil), c.Variants...)
	unknown.Variants[0].CPUArithmetic = "clmul"
	if _, ranking, err := SelectStreamingRangeClient(code, input, []StreamingRangeClientConfig{unknown}, c.Budget, c.Environment); !errors.Is(err, ErrStreamingRuntimeUncalibrated) || ranking.Uncalibrated == 0 {
		t.Fatal("unknown model became a fallback", err)
	}
	invalid := c
	invalid.Version = 0
	if _, _, err := SelectStreamingRangeClient(code, input, []StreamingRangeClientConfig{c, invalid}, c.Budget, c.Environment); err == nil || errors.Is(err, ErrStreamingRuntimeUncalibrated) {
		t.Fatal("malformed configuration hidden", err)
	}
}
