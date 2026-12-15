package liftrs

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func runtimeModelFixture(t *testing.T, backend string) (StreamingRuntimeModel, StreamingClientPlan) {
	t.Helper()
	h, o := runtimeFixture(t, backend)
	p, err := PlanStreamingClient(h, o)
	if err != nil {
		t.Fatal(err)
	}
	m := StreamingRuntimeModel{Version: 1, Boundary: "api-total", Environment: "test-hardware/4workers", Cases: []StreamingRuntimeCase{{Header: h, Options: p.Options, FixedSeconds: 10,
		Prefix: []StreamingRuntimePoint{{0, 1, 2}, {128, 2, 3}}, Full: []StreamingRuntimePoint{{0, 4, 5}, {512, 6, 7}}, Provenance: "synthetic component model", Uncertainty: "synthetic,not measured"}}}
	return m, p
}

func TestStreamingRuntimeModelComposition(t *testing.T) {
	for _, backend := range []string{"cpu", "cuda"} {
		m, p := runtimeModelFixture(t, backend)
		estimate, err := m.Estimator(m.Environment)
		if err != nil {
			t.Fatal(err)
		}
		p.Options.Prefix.ResidentBytes, p.Options.Full.ResidentBytes = 64, 256
		cost, err := estimate(p)
		if err != nil || cost.Seconds != 26.5 || cost.Uncertainty == "" {
			t.Fatal(cost, err)
		}
		// Mutating the caller's model cannot alter a compiled estimator.
		m.Cases[0].Prefix[0].ForwardSeconds = 999
		m.Cases[0].Full[1].InverseSeconds = 999
		copied, err := estimate(p)
		if err != nil || copied != cost {
			t.Fatal("model not snapshotted", err)
		}
		p.Options.Prefix.ResidentBytes = 129
		if _, err = estimate(p); !errors.Is(err, ErrStreamingRuntimeUncalibrated) {
			t.Fatal("retention extrapolation", err)
		}
		p.Options.Prefix.ResidentBytes = 0
		p.Options.Workers++
		if _, err = estimate(p); !errors.Is(err, ErrStreamingRuntimeUncalibrated) {
			t.Fatal("worker extrapolation", err)
		}
		p.Options.Workers--
		p.Options.Full.VectorWords = 16
		if _, err = estimate(p); !errors.Is(err, ErrStreamingRuntimeUncalibrated) {
			t.Fatal("setting extrapolation", err)
		}
		p.Options.Full.VectorWords = 0
		p.Options.HostBufferLimit = 1
		if _, err = estimate(p); err == nil || errors.Is(err, ErrStreamingRuntimeUncalibrated) {
			t.Fatal("resource error hidden", err)
		}
	}
}

func TestStreamingRuntimeModelValidation(t *testing.T) {
	changes := []func(*StreamingRuntimeModel){
		func(m *StreamingRuntimeModel) { m.Version = 2 }, func(m *StreamingRuntimeModel) { m.Boundary = "kernel" }, func(m *StreamingRuntimeModel) { m.Environment = "" },
		func(m *StreamingRuntimeModel) { m.Cases = nil }, func(m *StreamingRuntimeModel) { m.Cases = append(m.Cases, m.Cases[0]) },
		func(m *StreamingRuntimeModel) { m.Cases[0].Provenance = " " }, func(m *StreamingRuntimeModel) { m.Cases[0].Uncertainty = "" },
		func(m *StreamingRuntimeModel) { m.Cases[0].FixedSeconds = -1 }, func(m *StreamingRuntimeModel) { m.Cases[0].FixedSeconds = math.NaN() },
		func(m *StreamingRuntimeModel) { m.Cases[0].Prefix = nil }, func(m *StreamingRuntimeModel) { m.Cases[0].Full[1].ResidentBytes = 1025 },
		func(m *StreamingRuntimeModel) { m.Cases[0].Prefix[1].ResidentBytes = 0 }, func(m *StreamingRuntimeModel) { m.Cases[0].Prefix[0].ForwardSeconds = 0 },
		func(m *StreamingRuntimeModel) { m.Cases[0].Full[0].InverseSeconds = math.Inf(1) },
	}
	for j, change := range changes {
		m, _ := runtimeModelFixture(t, "cpu")
		change(&m)
		if _, err := m.Estimator("test-hardware/4workers"); err == nil {
			t.Fatal("bad model accepted", j)
		}
	}
	m, p := runtimeModelFixture(t, "cpu")
	if _, err := m.Estimator("different-hardware"); err == nil {
		t.Fatal("environment mismatch")
	}
	m.Cases[0].FixedSeconds = 0
	m.Cases[0].Prefix = m.Cases[0].Prefix[:1]
	m.Cases[0].Full = m.Cases[0].Full[:1]
	estimate, err := m.Estimator(m.Environment)
	if err != nil {
		t.Fatal("singleton exact calibration", err)
	}
	if cost, err := estimate(p); err != nil || cost.Seconds != 13 {
		t.Fatal(cost, err)
	}
	p.Options.Full.ResidentBytes = 1
	if _, err = estimate(p); !errors.Is(err, ErrStreamingRuntimeUncalibrated) {
		t.Fatal("singleton extrapolation", err)
	}
}

func TestStreamingTransformClock(t *testing.T) {
	var stats fileFFTStats
	sentinel := errors.New("FFT failure")
	err := recordFileFFT(&stats, "prefix-P-forward", func() (fileFFTStats, error) { return fileFFTStats{ReadBytes: 7}, sentinel })
	if !errors.Is(err, sentinel) || stats.ReadBytes != 7 || len(stats.Transforms) != 1 || stats.Transforms[0].Phase != "prefix-P-forward" || stats.Transforms[0].Seconds < 0 {
		t.Fatal("failed transform timing", stats, err)
	}
	var total fileFFTStats
	addFileFFTStats(&total, stats)
	if len(total.Transforms) != 1 || total.Transforms[0] != stats.Transforms[0] {
		t.Fatal("component aggregation")
	}
}

// A model may prefer different phase allocations. This winner cannot be found
// by growing the two retained fractions together; no numerical path changes.
func TestStreamingRuntimeIndependentPhases(t *testing.T) {
	for _, backend := range []string{"cpu", "cuda"} {
		m, p := runtimeModelFixture(t, backend)
		m.Cases[0].Prefix = []StreamingRuntimePoint{{0, 1, 1}, {256, 10, 10}}
		m.Cases[0].Full = []StreamingRuntimePoint{{0, 10, 10}, {1024, 1, 1}}
		estimate, err := m.Estimator(m.Environment)
		if err != nil {
			t.Fatal(err)
		}
		budget := StreamingMemoryBudget{TotalBytes: p.Options.HostBufferLimit + 4096, HeadroomBytes: 4096}
		ranked, err := RankStreamingClientMemory(p.Header, p.Options, budget, estimate)
		if err != nil || len(ranked.Choices) == 0 {
			t.Fatal(err)
		}
		best := ranked.Choices[0]
		if best.Plan.Options.Prefix.ResidentBytes != 0 || best.Plan.Options.Full.ResidentBytes != 1024 || best.Estimate.Seconds != 15 {
			t.Fatal("independent phase optimum missing", backend, best.Plan.Options, best.Estimate)
		}
		if best.Plan.DeviceBytes != p.DeviceBytes || best.Plan.WorkspaceBytes != p.WorkspaceBytes {
			t.Fatal("retention changed device/disk")
		}
		// An explicit retention floor remains binding even if the model would
		// prefer a lower prefix amount. Resource caps are never enlarged.
		p.Options.Prefix.ResidentBytes = 64
		ranked, err = RankStreamingClientMemory(p.Header, p.Options, budget, estimate)
		if err != nil || len(ranked.Choices) == 0 || ranked.Choices[0].Plan.Options.Prefix.ResidentBytes != 64 {
			t.Fatal("explicit floor lost", err)
		}
	}
}

// Replay the verified real model after expanding the feasible family. This
// checks policy/forecast stability, not a new runtime or numerical measurement.
func TestStreamingRuntimeSavedSelection(t *testing.T) {
	root := filepath.Join("..", "..", "experiments", "streaming-runtime-model", "runs", "model-01")
	raw, err := os.ReadFile(filepath.Join(root, "runtime-model.json"))
	if err != nil {
		t.Fatal(err)
	}
	var model StreamingRuntimeModel
	if err = json.Unmarshal(raw, &model); err != nil {
		t.Fatal(err)
	}
	estimate, err := model.Estimator(model.Environment)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range model.Cases {
		raw, err = os.ReadFile(filepath.Join(root, "selected-"+c.Options.Backend+"-fresh.json"))
		if err != nil {
			t.Fatal(err)
		}
		var saved struct {
			Plan    StreamingClientPlan
			Ranking StreamingRuntimeRanking `json:"runtime_ranking"`
		}
		if err = json.Unmarshal(raw, &saved); err != nil {
			t.Fatal(err)
		}
		ranked, err := RankStreamingClientMemory(c.Header, c.Options, saved.Ranking.Budget, estimate)
		if err != nil || len(ranked.Choices) <= len(saved.Ranking.Choices) {
			t.Fatal("independent candidate coverage", err)
		}
		if ranked.Choices[0].Plan.Options != saved.Plan.Options || ranked.Choices[0].Estimate != saved.Ranking.Choices[0].Estimate {
			t.Fatal("saved model selection changed")
		}
		raw, err = json.Marshal(map[string]any{"backend": c.Options.Backend, "calibrated_before": len(saved.Ranking.Choices), "calibrated_now": len(ranked.Choices), "uncalibrated_now": ranked.Uncalibrated, "estimated_API_seconds": ranked.Choices[0].Estimate.Seconds, "same_selected_options": true})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("RUNTIME_PHASE_SELECTION %s", raw)
	}
}

func TestStreamingRuntimeExactAnchor(t *testing.T) {
	for _, backend := range []string{"cpu", "cuda"} {
		m, p := runtimeModelFixture(t, backend)
		anchor := StreamingRuntimeCase{Header: p.Header, Options: p.Options, APITotalSeconds: 12, Provenance: "exact historical API total", Uncertainty: "one historical observation"}
		m.Cases = append(m.Cases, anchor)
		estimate, err := m.Estimator(m.Environment)
		if err != nil {
			t.Fatal(err)
		}
		cost, err := estimate(p)
		if err != nil || cost.Seconds != 12 || cost.Provenance != anchor.Provenance {
			t.Fatal("exact measurement not preferred", cost, err)
		}
		m.Cases = m.Cases[1:]
		estimate, err = m.Estimator(m.Environment)
		if err != nil {
			t.Fatal(err)
		}
		p.Options.HostBufferLimit--
		if cost, err = estimate(p); err != nil || cost.Seconds != 12 {
			t.Fatal("admission cap changed anchor applicability", err)
		}
		p.Options.Full.ResidentBytes = 1
		if _, err = estimate(p); !errors.Is(err, ErrStreamingRuntimeUncalibrated) {
			t.Fatal("anchor retention extrapolated", err)
		}
		for _, bad := range []StreamingRuntimeCase{
			{Header: anchor.Header, Options: anchor.Options, APITotalSeconds: -1, Provenance: "test", Uncertainty: "test"},
			{Header: anchor.Header, Options: anchor.Options, APITotalSeconds: 1, FixedSeconds: 1, Provenance: "test", Uncertainty: "test"},
			{Header: anchor.Header, Options: anchor.Options, APITotalSeconds: 1, Full: []StreamingRuntimePoint{{0, 1, 1}}, Provenance: "test", Uncertainty: "test"},
		} {
			m.Cases = []StreamingRuntimeCase{bad}
			if _, err = m.Estimator(m.Environment); err == nil {
				t.Fatal("invalid anchor accepted")
			}
		}
		m.Cases = []StreamingRuntimeCase{anchor, anchor}
		if _, err = m.Estimator(m.Environment); err == nil {
			t.Fatal("duplicate anchor accepted")
		}
	}
}

func TestStreamingRuntimeHistoricalAnchors(t *testing.T) {
	paths := []string{
		"streaming-s16-blocks/runs/paired-01/cpu-blocks-cuda-fresh.json",
		"streaming-s16-blocks/runs/paired-01/gpu-blocks-cuda-fresh.json",
		"streaming-s17-candidate/runs/cpu-01/candidate-cpu-fresh.json",
		"streaming-s17-candidate/runs/cuda-01/candidate-cuda-fresh.json",
		"streaming-s17-gpu/runs/native-gpu-blocks-01/native-gpu-blocks-cuda-fresh.json",
	}
	model := StreamingRuntimeModel{Version: 1, Boundary: "api-total", Environment: "historical-HPC-test"}
	for _, name := range paths {
		raw, err := os.ReadFile(filepath.Join("..", "..", "experiments", name))
		if err != nil {
			t.Fatal(err)
		}
		var saved struct{ Result StreamingClientResult }
		if err = json.Unmarshal(raw, &saved); err != nil {
			t.Fatal(err)
		}
		r := saved.Result
		if r.Recovered || r.TotalSeconds <= 0 {
			t.Fatal("not a fresh complete anchor")
		}
		model.Cases = append(model.Cases, StreamingRuntimeCase{Header: r.Plan.Header, Options: r.Plan.Options, APITotalSeconds: r.TotalSeconds, Provenance: name, Uncertainty: "historical exact case only"})
	}
	estimate, err := model.Estimator(model.Environment)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range model.Cases {
		budget := StreamingMemoryBudget{TotalBytes: c.Options.HostBufferLimit + (1 << 30), HeadroomBytes: 1 << 30}
		ranked, err := RankStreamingClientMemory(c.Header, c.Options, budget, estimate)
		if err != nil || len(ranked.Choices) != 1 || ranked.Uncalibrated == 0 {
			t.Fatal("historical anchor coverage", err)
		}
		if ranked.Choices[0].Plan.Options != c.Options || ranked.Choices[0].Estimate.Seconds != c.APITotalSeconds {
			t.Fatal("historical options/timing changed")
		}
	}
}
