//go:build liftrs_cpp && cgo

package liftrs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStreamingTransposeReadersNativeCache(t *testing.T) {
	t.Setenv("PIR_COUPLED_TRANSPOSE_READERS", "4")
	t.Setenv("PIR_COUPLED_FIELD_CODEC", "native")
	fixture := makeCoupledComponentFixture[uint64](t, 17, 18, filepath.Join(t.TempDir(), "fixture"))
	result := measureCoupledComponent(t, fixture, "cpu", "native", 16)
	if result["transpose_readers"] != 4 || result["transpose_read_bytes"].(uint64) == 0 {
		t.Fatal("reader option ignored")
	}
	if os.Getenv("PIR_GPU_PREPARATION_LIBRARY") != "" {
		// The admitted GPU suite exercises the same cached byte view with CUDA work.
		measureCoupledComponent(t, fixture, "cuda", "native", 16)
	}
}
