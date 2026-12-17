package liftrs

import (
	"errors"
	"math"
	"testing"
)

func rangeRuntimeFixture(t *testing.T, backend string) (StreamingRangeRuntimeModel, StreamingRangePlan) {
	t.Helper()
	code, input, _ := rangeClientFixture(t, 4)
	options := smallPublicClientOptions(backend, "/trusted/plugin.so")
	options.DiskMode = "reuse"
	p, err := PlanStreamingRangeClient(code, input, options)
	if err != nil {
		t.Fatal(err)
	}
	c := StreamingRangeRuntimeCase{Header: p.Numerical.Header, Options: p.Numerical.Options, CodeChunkBytes: p.CodeChunkBytes, MessageChunkBytes: p.MessageChunkBytes, LocalSeconds: 2.5, Code: StreamingRangeTraffic{2, 34}, Message: StreamingRangeTraffic{1, 3}, Upload: StreamingRangeTraffic{1, p.Numerical.PackedOutputBytes}, Provenance: "synthetic local components", Uncertainty: "arithmetic fixture,not measured"}
	m := StreamingRangeRuntimeModel{Version: 1, Boundary: "range-encode", Environment: "synthetic-test", Cases: []StreamingRangeRuntimeCase{c}, Code: StreamingRangeServiceCost{100, .1}, Message: StreamingRangeServiceCost{10, .2}, Upload: StreamingRangeServiceCost{1000, .3}, CommitSeconds: .4, Provenance: "synthetic serial service", Uncertainty: "assumed rates,not measured"}
	return m, p
}

func TestStreamingRangeModelComposition(t *testing.T) {
	for _, backend := range []string{"cpu", "cuda"} {
		m, p := rangeRuntimeFixture(t, backend)
		estimate, err := m.Estimator(m.Environment)
		if err != nil {
			t.Fatal(err)
		}
		want := 2.5 + .54 + .5 + float64(p.Numerical.PackedOutputBytes)/1000 + .3 + .4
		cost, err := estimate(p)
		if err != nil || math.Abs(cost.Seconds-want) > 1e-12 || cost.Provenance == "" || cost.Uncertainty == "" {
			t.Fatal(backend, cost, err, want)
		}
		// Admission-only changes do not change a cost, and model edits cannot mutate
		// the compiled snapshot. Native/cache/tile/chunk changes need a new case.
		m.Cases[0].LocalSeconds = 99
		m.Code.CallSeconds = 99
		p.Numerical.Options.HostBufferLimit++
		if cost, err = estimate(p); err != nil || math.Abs(cost.Seconds-want) > 1e-12 {
			t.Fatal("snapshot/cap", cost, err)
		}
		p.CodeChunkBytes++
		if _, err = estimate(p); !errors.Is(err, ErrStreamingRuntimeUncalibrated) {
			t.Fatal("chunk extrapolated", err)
		}
		p.CodeChunkBytes--
		p.HostBytes++
		if _, err = estimate(p); err == nil {
			t.Fatal("invalid ledger accepted")
		}
	}
}

func TestStreamingRangeModelUnknown(t *testing.T) {
	m, p := rangeRuntimeFixture(t, "cpu")
	m.Code.BytesPerSecond = 0
	estimate, err := m.Estimator(m.Environment)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = estimate(p); !errors.Is(err, ErrStreamingRuntimeUncalibrated) {
		t.Fatal("missing rate became free", err)
	}
	m.Cases[0].Code = StreamingRangeTraffic{}
	estimate, err = m.Estimator(m.Environment)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = estimate(p); err != nil {
		t.Fatal("unused service needs calibration", err)
	}
}

func TestStreamingRangeModelValidation(t *testing.T) {
	changes := []func(*StreamingRangeRuntimeModel){
		func(m *StreamingRangeRuntimeModel) { m.Boundary = "api-total" },
		func(m *StreamingRangeRuntimeModel) { m.Environment = "other" },
		func(m *StreamingRangeRuntimeModel) { m.Uncertainty = "" },
		func(m *StreamingRangeRuntimeModel) { m.CommitSeconds = -1 },
		func(m *StreamingRangeRuntimeModel) { m.Upload.BytesPerSecond = math.Inf(1) },
		func(m *StreamingRangeRuntimeModel) { m.Message.CallSeconds = math.NaN() },
		func(m *StreamingRangeRuntimeModel) { m.Cases[0].LocalSeconds = 0 },
		func(m *StreamingRangeRuntimeModel) { m.Cases[0].CodeChunkBytes = 0 },
		func(m *StreamingRangeRuntimeModel) { m.Cases[0].Code = StreamingRangeTraffic{1, 35} },
		func(m *StreamingRangeRuntimeModel) { m.Cases[0].Upload.Bytes-- },
		func(m *StreamingRangeRuntimeModel) { m.Cases[0].Message = StreamingRangeTraffic{0, 3} },
		func(m *StreamingRangeRuntimeModel) { m.Cases = append(m.Cases, m.Cases[0]) },
	}
	for i, change := range changes {
		m, _ := rangeRuntimeFixture(t, "cpu")
		change(&m)
		if _, err := m.Estimator("synthetic-test"); err == nil {
			t.Fatal("invalid model", i)
		}
	}
	m, p := rangeRuntimeFixture(t, "cpu")
	m.Code.CallSeconds = math.MaxFloat64
	estimate, err := m.Estimator(m.Environment)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = estimate(p); err == nil {
		t.Fatal("overflow accepted")
	}
}

func TestStreamingRangeArithmeticCostKey(t *testing.T) {
	m, p := rangeRuntimeFixture(t, "cpu")
	m.Cases[0].Options.CPUArithmetic = "clmul"
	estimate, e := m.Estimator(m.Environment)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = estimate(p); !errors.Is(e, ErrStreamingRuntimeUncalibrated) {
		t.Fatal("portable cost reused for a different CPU policy", e)
	}
}
