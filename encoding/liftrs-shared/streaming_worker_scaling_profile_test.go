//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestStreamingLargerWorkerAdmission(t *testing.T) {
	for _, admitted := range []string{"", "4", "8", "16"} {
		t.Setenv("SLURM_CPUS_PER_TASK", admitted)
		for _, requested := range []string{"8", "16"} {
			t.Setenv("PIR_COUPLED_WORKERS", requested)
			n, e := coupledProfileWorkers()
			allowed := admitted == "16" || (admitted == "8" && requested == "8")
			expected := 8
			if requested == "16" {
				expected = 16
			}
			if (e == nil) != allowed || (allowed && n != expected) {
				t.Fatal("CPU admission", admitted, requested, n, e)
			}
		}
	}
}

// One build compares all native worker counts. Coefficient clocks include every
// phase;real-width callbacks expose geometry effects without allocating N values.
// This is an opt-in component experiment,not a public artifact or full encoding.
func TestStreamingWorkerScalingProfile(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit admitted4/8/16-worker comparison")
	}
	vectorsOut := filepath.Join(out, "vectors")
	if e := os.Mkdir(vectorsOut, 0700); e != nil {
		t.Fatal(e)
	}
	var coefficients, vectors []map[string]any
	for group, workers := range []string{"4", "8", "16"} {
		streamTileEvent("worker-scaling-"+workers, "started", uint64(group), 3, "worker-groups", nil)
		t.Setenv("PIR_COUPLED_WORKERS", workers)
		if _, e := coupledProfileWorkers(); e != nil {
			t.Fatal(e)
		}
		directory := filepath.Join(cache, "workers-"+workers)
		if e := os.Mkdir(directory, 0700); e != nil {
			t.Fatal(e)
		}
		for _, s := range []int{17, 18} {
			fixture := makeCoupledComponentFixture[uint64](t, s, 22, filepath.Join(directory, fmt.Sprintf("s%d", s)))
			percent := 16
			if s == 17 {
				percent = 30
			}
			profileCoupledChoices(t, fixture, out, &coefficients, []coupledCacheChoice{{"serialized", 0}, {"serialized", percent}}, "worker-scaling", 0)
			t.Setenv("PIR_STREAM_FFT_CACHE", directory)
			//64-MiB batches keep the measured vector lengths;deterministic seeds and full
			//hashes are retained instead of extra large duplicate payload files.
			profileVectorGeometry(t, s, 1<<23, vectorsOut, &vectors)
		}
		streamTileEvent("worker-scaling-"+workers, "completed", uint64(group+1), 3, "worker-groups", nil)
	}
}
