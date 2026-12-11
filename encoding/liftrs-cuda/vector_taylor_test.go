//go:build liftrs_cuda && cgo

package liftrscuda

import "testing"

func TestTaylorBlocksNilOwner(t *testing.T) {
	var owner *VectorPreparation
	narrow, wide := []uint32{7}, []uint64{1 << 35}
	if owner.TaylorBlocks32(narrow, 0, 1, false) == nil || narrow[0] != 7 {
		t.Fatal("nil32 owner")
	}
	if owner.TaylorBlocks64(wide, 0, 1, false) == nil || wide[0] != 1<<35 {
		t.Fatal("nil64 owner")
	}
}
