package liftrs

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func runtimeFixture(t *testing.T, backend string) (ScalingCodeHeader, StreamingClientOptions) {
	t.Helper()
	_, raw, _, _ := coefficientFileFixture(t, 4)
	h, err := ReadScalingCodeHeader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	o := smallPublicClientOptions(backend, "")
	if backend == "cuda" {
		o.CUDAPath = "/trusted/plugin.so"
	}
	o.DiskMode = "reuse"
	o.Output.Mode = "bucket"
	o.Prefix.TileBytes, o.Full.TileBytes = 64, 64
	o.Prefix.TransposeEdge, o.Full.TransposeEdge = 2, 2
	o.Prefix.FuseLevels, o.Full.FuseLevels = 0, 0
	return h, o
}

// Deliberately make a middle RAM point faster than full retention. Ranking must
// use complete predicted cost, not largest fit, on both ordinary-plan backends.
func TestStreamingRuntimeRanking(t *testing.T) {
	for _, backend := range []string{"cpu", "cuda"} {
		h, o := runtimeFixture(t, backend)
		original := o
		base, err := PlanStreamingClient(h, o)
		if err != nil {
			t.Fatal(err)
		}
		budget := StreamingMemoryBudget{TotalBytes: o.HostBufferLimit + 4096, HeadroomBytes: 4096}
		calls := 0
		model := func(p StreamingClientPlan) (StreamingRuntimeEstimate, error) {
			calls++
			if p.Options.Prefix.TileBytes != o.Prefix.TileBytes || p.Options.Full.TileBytes != o.Full.TileBytes {
				return StreamingRuntimeEstimate{}, ErrStreamingRuntimeUncalibrated
			}
			seconds := 10.0
			if p.Options.Full.ResidentBytes == 256 {
				seconds = 5
			}
			return StreamingRuntimeEstimate{Seconds: seconds, Provenance: "synthetic complete-cost ordering test"}, nil
		}
		ranked, err := RankStreamingClientMemory(h, o, budget, model)
		if err != nil || len(ranked.Choices) == 0 || ranked.Uncalibrated == 0 {
			t.Fatal(backend, ranked, err)
		}
		best := ranked.Choices[0]
		if best.Plan.Options.Full.ResidentBytes != 256 || best.Estimate.Seconds != 5 || o != original || calls != len(ranked.Choices)+ranked.Uncalibrated {
			t.Fatal("cost ordering or mutation")
		}
		if best.Plan.DeviceBytes != base.DeviceBytes || best.Plan.WorkspaceBytes != base.WorkspaceBytes {
			t.Fatal("backend/storage changed")
		}
		for _, choice := range ranked.Choices {
			p := choice.Plan
			if p.EncodingHostBytes+p.ManagedHostReserveBytes > budget.TotalBytes-budget.HeadroomBytes || p.Options.HostBufferLimit > o.HostBufferLimit {
				t.Fatal("RAM/headroom not enforced")
			}
		}
		// With uniform costs, stable ties retain the original baseline first.
		constant := func(p StreamingClientPlan) (StreamingRuntimeEstimate, error) {
			return StreamingRuntimeEstimate{Seconds: 1, Provenance: "synthetic tie test"}, nil
		}
		tied, err := RankStreamingClientMemory(h, o, budget, constant)
		if err != nil || !reflect.DeepEqual(tied.Choices[0].Plan, base) {
			t.Fatal("baseline tie order", err)
		}
	}
}

func TestStreamingRuntimeAdmission(t *testing.T) {
	h, o := runtimeFixture(t, "cpu")
	base, err := PlanStreamingClient(h, o)
	if err != nil {
		t.Fatal(err)
	}
	required := base.EncodingHostBytes + base.ManagedHostReserveBytes
	constant := func(p StreamingClientPlan) (StreamingRuntimeEstimate, error) {
		return StreamingRuntimeEstimate{Seconds: 1, Provenance: "synthetic admission test"}, nil
	}
	o.HostBufferLimit = 0
	budget := StreamingMemoryBudget{TotalBytes: required + 8192, HeadroomBytes: 8192}
	r, err := RankStreamingClientMemory(h, o, budget, constant)
	if err != nil || r.Choices[0].Plan.Options.HostBufferLimit != required {
		t.Fatal("derived exact cap", err)
	}
	budget.TotalBytes--
	if _, err := RankStreamingClientMemory(h, o, budget, constant); err == nil {
		t.Fatal("under-budget admission")
	}
	for _, bad := range []StreamingMemoryBudget{{}, {10, 10}, {10, 11}} {
		if _, err := RankStreamingClientMemory(h, o, bad, constant); err == nil {
			t.Fatal("invalid budget")
		}
	}
	budget.TotalBytes++
	if _, err := RankStreamingClientMemory(h, o, budget, nil); err == nil {
		t.Fatal("nil model")
	}
}

func TestStreamingRuntimeModelErrors(t *testing.T) {
	h, o := runtimeFixture(t, "cpu")
	budget := StreamingMemoryBudget{TotalBytes: o.HostBufferLimit + 4096, HeadroomBytes: 4096}
	missing := func(p StreamingClientPlan) (StreamingRuntimeEstimate, error) {
		return StreamingRuntimeEstimate{}, errors.Join(errors.New("shape missing"), ErrStreamingRuntimeUncalibrated)
	}
	r, err := RankStreamingClientMemory(h, o, budget, missing)
	if err != nil || len(r.Choices) != 0 || r.Uncalibrated == 0 {
		t.Fatal("unsupported models became zero cost", err)
	}
	for _, cost := range []StreamingRuntimeEstimate{{Seconds: -1, Provenance: "test"}, {Seconds: 0, Provenance: "test"}, {Seconds: math.NaN(), Provenance: "test"}, {Seconds: math.Inf(1), Provenance: "test"}, {Seconds: 1}} {
		bad := func(p StreamingClientPlan) (StreamingRuntimeEstimate, error) { return cost, nil }
		if _, err := RankStreamingClientMemory(h, o, budget, bad); err == nil {
			t.Fatal("invalid model accepted", cost)
		}
	}
	sentinel := errors.New("broken calibration")
	broken := func(p StreamingClientPlan) (StreamingRuntimeEstimate, error) {
		return StreamingRuntimeEstimate{}, sentinel
	}
	if _, err := RankStreamingClientMemory(h, o, budget, broken); !errors.Is(err, sentinel) {
		t.Fatal("model failure hidden", err)
	}
}

// Reuse existing complete CPU/GPU measurements as exact-shape anchors. This
// validates selection without repeating encoding or pretending a partial FFT
// curve supplies complete-client costs for unmeasured schedules.
func TestStreamingRuntimeMeasuredAnchors(t *testing.T) {
	root := filepath.Join("..", "..", "experiments", "streaming-memory-client", "runs", "memory-01")
	for _, backend := range []string{"cpu", "cuda"} {
		type anchor struct {
			Plan   StreamingClientPlan   `json:"plan"`
			Result StreamingClientResult `json:"result"`
		}
		var anchors []anchor
		for _, name := range []string{"baseline", "tile", "fused"} {
			raw, err := os.ReadFile(filepath.Join(root, name+"-"+backend+"-fresh.json"))
			if err != nil {
				t.Fatal(err)
			}
			var saved anchor
			if err = json.Unmarshal(raw, &saved); err != nil {
				t.Fatal(err)
			}
			anchors = append(anchors, saved)
		}
		key := func(o StreamingClientOptions) StreamingClientOptions {
			// The admission cap itself does not change arithmetic or geometry.
			o.HostBufferLimit = 0
			return o
		}
		model := func(plan StreamingClientPlan) (StreamingRuntimeEstimate, error) {
			for _, a := range anchors {
				if plan.Header == a.Plan.Header && key(plan.Options) == key(a.Plan.Options) {
					return StreamingRuntimeEstimate{Seconds: a.Result.TotalSeconds, Provenance: "HPC95011/api-total/profiled/4workers/exact-shape"}, nil
				}
			}
			return StreamingRuntimeEstimate{}, ErrStreamingRuntimeUncalibrated
		}
		minimum := anchors[0].Plan.EncodingHostBytes + anchors[0].Plan.ManagedHostReserveBytes
		larger := anchors[1].Plan.EncodingHostBytes + anchors[1].Plan.ManagedHostReserveBytes
		for _, cap := range []uint64{minimum, larger - 1, larger} {
			budget := StreamingMemoryBudget{TotalBytes: cap + (16 << 20), HeadroomBytes: 16 << 20}
			ranked, err := RankStreamingClientMemory(anchors[0].Plan.Header, anchors[0].Plan.Options, budget, model)
			if err != nil || len(ranked.Choices) == 0 {
				t.Fatal("anchor ranking", backend, err)
			}
			best := -1
			for j, a := range anchors {
				if a.Plan.EncodingHostBytes+a.Plan.ManagedHostReserveBytes <= cap && (best < 0 || a.Result.TotalSeconds < anchors[best].Result.TotalSeconds) {
					best = j
				}
			}
			selected := ranked.Choices[0]
			if best < 0 || key(selected.Plan.Options) != key(anchors[best].Plan.Options) || selected.Estimate.Seconds != anchors[best].Result.TotalSeconds || ranked.Uncalibrated == 0 {
				t.Fatal("measured cost/admission ignored")
			}
			raw, err := json.Marshal(map[string]any{"backend": backend, "total_RAM_bytes": budget.TotalBytes, "headroom_bytes": budget.HeadroomBytes, "principal_cap_bytes": cap, "selected": []string{"baseline", "tile", "fused"}[best], "estimated_API_total_seconds": selected.Estimate.Seconds, "calibrated_candidates": len(ranked.Choices), "uncalibrated_candidates": ranked.Uncalibrated})
			if err != nil {
				t.Fatal(err)
			}
			t.Log(fmt.Sprintf("RUNTIME_RANKING %s", raw))
		}
	}
}
