//go:build liftrs_cuda && cgo

package liftrscuda

import "testing"

// Invalid requests must fail before loading a library or touching a GPU.
func TestParallelVectorNilAdmission(t *testing.T) {
	var stage *VectorPreparation
	if err := stage.ApplyParallel32([]uint32{1, 2}, false, false, 0, 1); err == nil {
		t.Fatal("nil parallel32 owner accepted")
	}
	if err := stage.ApplyParallel64([]uint64{1, 2}, false, false, 0, 1); err == nil {
		t.Fatal("nil parallel64 owner accepted")
	}
	stage = &VectorPreparation{}
	if err := stage.ApplyParallel32(nil, false, false, 0, 1); err == nil {
		t.Fatal("nil engine/tile accepted")
	}
	if err := stage.ApplyParallel64(nil, false, false, 0, 1); err == nil {
		t.Fatal("nil wide engine/tile accepted")
	}
}
