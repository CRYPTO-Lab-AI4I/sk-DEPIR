//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// This bounded integration replays exact, profiled s6 HTTP costs as selection
// anchors. It proves admission drives real execution; it does not fit a model
// for larger instances or assert a speedup from four tiny, ordered samples.
func TestStreamingRangeBudgetIntegration(t *testing.T) {
	out, cache, anchors := os.Getenv("PIR_STREAM_OUTPUT_OUT"), os.Getenv("PIR_STREAM_OUTPUT_CACHE"), os.Getenv("PIR_RANGE_COST_ANCHORS")
	if out == "" || cache == "" || anchors == "" {
		t.Skip("explicit CPU/GPU budget integration")
	}
	var prior []struct {
		Backend, Mode string
		Result        StreamingRangeResult
	}
	data, err := os.ReadFile(anchors)
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &prior); err != nil {
		t.Fatal(err)
	}
	_, raw, message, want := coefficientFileFixture(t, 6)
	packedPath := filepath.Join(cache, "policy-message.bin")
	writePackedMessageFixture(t, packedPath, message, 6)
	packed, err := os.ReadFile(packedPath)
	if err != nil {
		t.Fatal(err)
	}
	var rows []map[string]any
	for _, backend := range []string{"cpu", "cuda"} {
		for _, capacity := range []string{"low", "high"} {
			source := clientRangeFixture(t, raw, 37, true)
			input := clientRangeFixture(t, packed, 17, true)
			code, err := OpenStreamingCodeRanges(source, ScalingCodeLimits{4096, 1 << 20})
			if err != nil {
				t.Fatal(err)
			}
			var variants []StreamingClientOptions
			for _, row := range prior {
				if row.Backend != backend || (row.Mode != "serialized" && row.Mode != "native") {
					continue
				}
				options := row.Result.Plan.Numerical.Options
				if row.Result.Plan.Numerical.Header != code.header {
					t.Fatal("anchor header differs")
				}
				options.HostBufferLimit = 256 << 20
				if backend == "cuda" {
					options.CUDAPath = os.Getenv("PIR_GPU_PREPARATION_LIBRARY")
				}
				variants = append(variants, options)
			}
			if len(variants) != 2 {
				t.Fatal("need both anchor modes")
			}
			base, err := PlanStreamingRangeClient(code, input, variants[0])
			if err != nil {
				t.Fatal(err)
			}
			budget := StreamingRangeMemoryBudget{Memory: StreamingMemoryBudget{TotalBytes: 256 << 20, HeadroomBytes: 192 << 20}, TransportBytes: 4 << 20, LocalFileBytes: base.LocalFileBytes}
			if capacity == "low" {
				budget.Memory.TotalBytes = base.HostBytes + budget.Memory.HeadroomBytes + budget.TransportBytes
			}
			normalize := func(o StreamingClientOptions) StreamingClientOptions {
				o.HostBufferLimit = 0
				o.CUDAPath = ""
				return o
			}
			cost := func(p StreamingRangePlan) (StreamingRuntimeEstimate, error) {
				if p.CodeChunkBytes != 37 || p.MessageChunkBytes != 17 {
					return StreamingRuntimeEstimate{}, ErrStreamingRuntimeUncalibrated
				}
				for _, row := range prior {
					if row.Backend == backend && (row.Mode == "serialized" || row.Mode == "native") && normalize(row.Result.Plan.Numerical.Options) == normalize(p.Numerical.Options) {
						return StreamingRuntimeEstimate{Seconds: row.Result.TotalSeconds, Provenance: "95786 exact s6 loopback API-total; profiled single sample, not a general model"}, nil
					}
				}
				return StreamingRuntimeEstimate{}, ErrStreamingRuntimeUncalibrated
			}
			dir := filepath.Join(cache, "policy-"+backend+"-"+capacity)
			if err = os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			var work [2]*os.File
			for i := range work {
				work[i], err = os.Create(filepath.Join(dir, fmt.Sprintf("work-%d.bin", i)))
				if err != nil {
					t.Fatal(err)
				}
			}
			upload := &rangeTestUpload{}
			result, err := EncodeStreamingRangesWithBudget(code, input, work, upload, os.Getenv("PIR_STREAM_CLIENT_REVISION"), variants, budget, cost, func(phase string, done, total uint64) {
				streamTileEvent("budget-"+backend+"-"+capacity+"-"+phase, "progress", done, total, "phase-work", nil)
			})
			for _, f := range work {
				if e := f.Close(); e != nil {
					t.Fatal(e)
				}
			}
			expectedMode := "serialized"
			if capacity == "high" {
				expectedMode = "native"
			}
			r := result.Result
			if err != nil || !r.Committed || upload.commits != 1 || upload.aborts != 0 || !bytes.Equal(upload.Bytes(), packedCoefficientOracle(t, code.header, want)) {
				t.Fatal("selected execution", backend, capacity, err)
			}
			if r.Plan.Numerical.Options.ResidentFormat != expectedMode || r.Plan.HostBytes+budget.TransportBytes+budget.Memory.HeadroomBytes > budget.Memory.TotalBytes {
				t.Fatal("selection/admission", result)
			}
			if r.InputFetchSeconds <= 0 || r.ProvisionalWriteSeconds < 0 || r.InputFetchSeconds+r.ProvisionalWriteSeconds+r.CommitSeconds > r.TotalSeconds {
				t.Fatal("timing boundaries", r)
			}
			rows = append(rows, map[string]any{"backend": backend, "capacity": capacity, "result": result})
			encoded, e := json.MarshalIndent(rows, "", "  ")
			if e != nil {
				t.Fatal(e)
			}
			if e = os.WriteFile(filepath.Join(out, "budget-cases.json"), append(encoded, '\n'), 0600); e != nil {
				t.Fatal(e)
			}
		}
	}
}
