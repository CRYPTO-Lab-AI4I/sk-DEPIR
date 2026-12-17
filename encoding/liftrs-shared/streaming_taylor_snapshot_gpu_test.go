//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"os"
	"testing"
)

func TestStreamingTaylorSnapshotGPU(t *testing.T) {
	plugin := os.Getenv("PIR_GPU_PREPARATION_LIBRARY")
	if plugin == "" {
		t.Skip("explicit GPU allocation")
	}
	checkStreamingTaylorSnapshotClient(t, "cuda", plugin)
}

func TestStreamingUnionCoefficientsGPU(t *testing.T) {
	if os.Getenv("PIR_GPU_PREPARATION_LIBRARY") == "" {
		t.Skip("explicit GPU allocation")
	}
	checkStreamingUnionCoefficients(t, "cuda")
}
