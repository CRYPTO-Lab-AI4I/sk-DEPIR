package liftrs

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestStreamingHardwareFiles(t *testing.T) {
	dir := t.TempDir()
	o := StreamingHardwareOptions{WorkDir: dir, IOBytes: 1 << 20, Repeats: 1}
	points, skipped, err := probeHardwareFiles(context.Background(), o)
	if err != nil || len(points) < 4 {
		t.Fatal(points, skipped, err)
	}
	for _, p := range points {
		if p.Units == 0 || p.SecondsPerUnit <= 0 || len(p.Samples) != 1 {
			t.Fatal(p)
		}
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 0 {
		t.Fatal("probe files leaked", files)
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err = probeHardwareFiles(cancelled, o); err == nil {
		t.Fatal("lost cancellation")
	}
	if _, _, err = probeHardwareFiles(context.Background(), StreamingHardwareOptions{WorkDir: filepath.Join(dir, "absent"), IOBytes: 1 << 20, Repeats: 1}); err == nil {
		t.Fatal("missing workspace accepted")
	}
}

func TestStreamingHardwareOptions(t *testing.T) {
	// Invalid shapes fail before native work;ordinary builds remain CUDA-free.
	for _, o := range []StreamingHardwareOptions{{}, {Label: "test", WorkDir: t.TempDir(), Workers: []int{1}, Fields: []int{18}, Vectors: 2, Repeats: 1, IOBytes: (1 << 20) + 1, HostBudgetBytes: 256 << 20}} {
		p, e := CalibrateStreamingHardware(context.Background(), o)
		if e == nil || p.Complete {
			t.Fatal(p, e)
		}
	}
}

func TestStreamingHardwareSmoke(t *testing.T) {
	if !nativeStreamingAvailable() {
		t.Skip("native kernels disabled")
	}
	// One worker and two true-width vectors,not a full database/benchmark.
	p, e := CalibrateStreamingHardware(context.Background(), StreamingHardwareOptions{Label: "CPU smoke", WorkDir: t.TempDir(), Workers: []int{1}, Fields: []int{18}, Vectors: 2, Repeats: 1, IOBytes: 1 << 20, HostBudgetBytes: 256 << 20, CPUArithmetic: "portable"})
	if e != nil || !p.Complete || len(p.Points) < 8 {
		t.Fatal(p, e)
	}
}
