package liftrs

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestStreamingRangeMemoryRanking(t *testing.T) {
	code, input, _ := rangeClientFixture(t, 4)
	for _, backend := range []string{"cpu", "cuda"} {
		o := smallPublicClientOptions(backend, "/trusted/plugin.so")
		o.DiskMode = "reuse"
		o.FieldPacking = "byte"
		o.ResidentScope = "pipeline"
		o.ResidentFormat = "native"
		base, err := PlanStreamingRangeClient(code, input, o)
		if err != nil {
			t.Fatal(err)
		}
		o.HostBufferLimit = 0
		// Deliberately small synthetic headroom isolates exact arithmetic admission;
		// it is not a deployment RAM/RSS recommendation.
		budget := StreamingRangeMemoryBudget{Memory: StreamingMemoryBudget{TotalBytes: base.HostBytes + 512 + 4096 + 1024, HeadroomBytes: 4096}, TransportBytes: 1024, LocalFileBytes: base.LocalFileBytes}
		cost := func(p StreamingRangePlan) (StreamingRuntimeEstimate, error) {
			return StreamingRuntimeEstimate{Seconds: 10 - float64(p.Numerical.ResidentPoolBytes)/1024, Provenance: "synthetic complete range cost"}, nil
		}
		beforeCode, beforeInput := code.source.Stats(), input.Stats()
		ranked, err := RankStreamingRangeClientMemory(code, input, []StreamingClientOptions{o, o}, budget, cost)
		if err != nil || len(ranked.Choices) == 0 || ranked.Choices[0].Plan.Numerical.ResidentPoolBytes != 512 {
			t.Fatal("cache/source debit or native width", backend, err, ranked)
		}
		if code.source.Stats() != beforeCode || input.Stats() != beforeInput {
			t.Fatal("planning did source I/O")
		}
		seen := map[StreamingClientOptions]bool{}
		for _, choice := range ranked.Choices {
			p := choice.Plan
			if p.HostBytes+budget.TransportBytes+budget.Memory.HeadroomBytes > budget.Memory.TotalBytes || p.LocalFileBytes > budget.LocalFileBytes {
				t.Fatal("resource constraint escaped")
			}
			if seen[p.Numerical.Options] {
				t.Fatal("duplicate plan")
			}
			seen[p.Numerical.Options] = true
			if p.CodeChunkBytes != code.source.chunkBytes || p.MessageChunkBytes != input.chunkBytes {
				t.Fatal("transport shape missing")
			}
		}
		budget.LocalFileBytes--
		rejected, err := RankStreamingRangeClientMemory(code, input, []StreamingClientOptions{o}, budget, cost)
		if err != nil || len(rejected.Choices) != 0 || len(rejected.Rejected) != 1 {
			t.Fatal("storage rejection missing", err, rejected)
		}
	}
}

func TestStreamingPipelineNativeMemoryExtent(t *testing.T) {
	code, _, _ := rangeClientFixture(t, 4)
	o := smallPublicClientOptions("cpu", "")
	o.DiskMode = "reuse"
	o.FieldPacking = "byte"
	o.ResidentScope = "pipeline"
	o.ResidentFormat = "native"
	o.Prefix.ResidentBytes, o.Full.ResidentBytes = 19, 23
	plans, err := PlanStreamingClientMemory(code.header, o)
	if err != nil {
		t.Fatal(err)
	}
	maximum := uint64(0)
	for _, p := range plans {
		if p.Options.Prefix.ResidentBytes < 19 || p.Options.Full.ResidentBytes < 23 || p.ResidentPoolBytes%4 != 0 {
			t.Fatal("shared native pool/floors")
		}
		maximum = max(maximum, p.ResidentPoolBytes)
	}
	if maximum != code.header.N*4 {
		t.Fatal("native pool capped at serialized extent", maximum, code.header.N*4)
	}
}

func TestStreamingRangePolicyErrors(t *testing.T) {
	code, input, _ := rangeClientFixture(t, 4)
	o := smallPublicClientOptions("cpu", "")
	o.DiskMode = "reuse"
	budget := StreamingRangeMemoryBudget{Memory: StreamingMemoryBudget{TotalBytes: 32 << 20, HeadroomBytes: 4 << 20}, TransportBytes: 1 << 20}
	missing := func(StreamingRangePlan) (StreamingRuntimeEstimate, error) {
		return StreamingRuntimeEstimate{}, ErrStreamingRuntimeUncalibrated
	}
	ranked, err := RankStreamingRangeClientMemory(code, input, []StreamingClientOptions{o}, budget, missing)
	if err != nil || len(ranked.Choices) != 0 || ranked.Uncalibrated == 0 {
		t.Fatal("unknown cost became free", err)
	}
	upload := &rangeTestUpload{}
	if _, err = EncodeStreamingRangesWithBudget(code, input, [2]*os.File{}, upload, strings.Repeat("0", 40), []StreamingClientOptions{o}, budget, missing, nil); err == nil || upload.aborts != 1 || upload.commits != 0 {
		t.Fatal("selection failure abort", err)
	}
	bad := func(StreamingRangePlan) (StreamingRuntimeEstimate, error) {
		return StreamingRuntimeEstimate{Seconds: math.NaN(), Provenance: "invalid"}, nil
	}
	if _, err = RankStreamingRangeClientMemory(code, input, []StreamingClientOptions{o}, budget, bad); err == nil {
		t.Fatal("invalid model accepted")
	}
	budget.TransportBytes = budget.Memory.TotalBytes
	if _, err = RankStreamingRangeClientMemory(code, input, []StreamingClientOptions{o}, budget, missing); err == nil {
		t.Fatal("transport reserve underflow")
	}
}
