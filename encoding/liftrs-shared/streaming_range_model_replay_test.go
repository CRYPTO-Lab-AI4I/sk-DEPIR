package liftrs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Offline replay: real numerical residues plus explicitly hypothetical transport.
// This neither invokes CPU/GPU encoding nor measures consumer network service.
func TestStreamingRangeModelReplay(t *testing.T) {
	inputPath, out := os.Getenv("PIR_RANGE_MODEL_EVIDENCE"), os.Getenv("PIR_RANGE_MODEL_OUT")
	if inputPath == "" || out == "" {
		t.Skip("explicit verified evidence replay")
	}
	var rows []struct {
		Backend, Capacity string
		Result            StreamingRangeBudgetResult
	}
	data, err := os.ReadFile(inputPath)
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &rows); err != nil || len(rows) != 4 {
		t.Fatal("four verified cases required", err)
	}
	_, raw, message, _ := coefficientFileFixture(t, 6)
	packedPath := filepath.Join(t.TempDir(), "message.bin")
	writePackedMessageFixture(t, packedPath, message, 6)
	packed, err := os.ReadFile(packedPath)
	if err != nil {
		t.Fatal(err)
	}
	codeReader, _ := rangeFixture(t, raw, 37)
	input, _ := rangeFixture(t, packed, 17)
	code, err := OpenStreamingCodeRanges(codeReader, ScalingCodeLimits{4096, 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	var cases []StreamingRangeRuntimeCase
	for _, row := range rows {
		r := row.Result.Result
		p := r.Plan
		local := r.TotalSeconds - r.InputFetchSeconds - r.ProvisionalWriteSeconds - r.CommitSeconds
		demand, e := PlanStreamingRangeInputTraffic(p)
		if e != nil {
			t.Fatal(e)
		}
		// Independent saved CPU/GPU fetch counts agree for this tiny cold-span
		// fixture (its already fetched header lies in the same first P chunk).
		if demand.Code.Calls != r.CodeSourceStats.FetchCalls || demand.Code.Bytes != r.CodeSourceStats.FetchedBytes || demand.Message.Calls != r.MessageSourceStats.FetchCalls || demand.Message.Bytes != r.MessageSourceStats.FetchedBytes {
			t.Fatal("analytical traffic differs from saved evidence")
		}

		cases = append(cases, StreamingRangeRuntimeCase{Header: p.Numerical.Header, Options: p.Numerical.Options, CodeChunkBytes: p.CodeChunkBytes, MessageChunkBytes: p.MessageChunkBytes, LocalSeconds: local, Code: demand.Code, Message: demand.Message, Upload: StreamingRangeTraffic{1, r.Commit.Bytes}, Provenance: "95805 measured nontransport residual;analytical cold-cache input demand", Uncertainty: "s6 profiled single sample;cold cache may overcount an already warm first P chunk;constructor excluded;one aggregate upload service unit with zero per-call latency;not isolated compute or full-size forecast"})
	}
	var forecasts []map[string]any
	for _, latency := range []float64{0, .005} {
		model := StreamingRangeRuntimeModel{Version: 1, Boundary: "range-encode", Environment: "hypothetical-serial-s6", Cases: cases, Code: StreamingRangeServiceCost{100 << 20, latency}, Message: StreamingRangeServiceCost{100 << 20, latency}, Upload: StreamingRangeServiceCost{20 << 20, 0}, CommitSeconds: .05, Provenance: "Assumed100 MiB/s verified fetch,20 MiB/s upload,50-ms commit", Uncertainty: "Hypothetical rates,not measured;0/5-ms overhead per synchronous input call;no overlap"}
		estimate, err := model.Estimator(model.Environment)
		if err != nil {
			t.Fatal(err)
		}
		for _, backend := range []string{"cpu", "cuda"} {
			var variants []StreamingClientOptions
			for _, c := range cases {
				if c.Options.Backend == backend {
					variants = append(variants, c.Options)
				}
			}
			for _, row := range rows {
				if row.Backend != backend {
					continue
				}
				ranking, err := RankStreamingRangeClientMemory(code, input, variants, row.Result.Selection.Budget, estimate)
				if err != nil || len(ranking.Choices) == 0 {
					t.Fatal("replay selection", backend, row.Capacity, err)
				}
				choice := ranking.Choices[0]
				expected := "serialized"
				if row.Capacity == "high" {
					expected = "native"
				}
				if choice.Plan.Numerical.Options.ResidentFormat != expected {
					t.Fatal("unexpected replay choice")
				}
				forecasts = append(forecasts, map[string]any{"backend": backend, "capacity": row.Capacity, "input_call_seconds": latency, "choice": choice, "calibrated": len(ranking.Choices), "uncalibrated": ranking.Uncalibrated, "rejected": ranking.Rejected})
			}
		}
	}
	data, err = json.MarshalIndent(forecasts, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(out, "forecasts.json"), append(data, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}
