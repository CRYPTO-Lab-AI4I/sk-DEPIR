package liftrs

import (
	"errors"
	"math"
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
