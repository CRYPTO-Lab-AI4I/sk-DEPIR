package liftrs

import "testing"

// Header-only preflight for the larger admitted profile; allocates no payloads.
func TestStreamingMemorySpectrumAdmission(t *testing.T) {
	for _, cache := range []uint64{0, 40 << 20, 80 << 20, 160 << 20} {
		p, err := newFileFFTPlan(fileFFTOptions{Elements: 1 << 25, Width: 8, FieldBits: 36, InPlace: true, TileBytes: 8 << 20, VectorWords: 1 << 20, TransposeEdge: 512, FuseLevels: 5, TaylorReads: "coalesced", ResidentBytes: cache, HostLimit: 256 << 20})
		if err != nil || p.HostPayloadBytes > 256<<20 {
			t.Fatal("profile phase admission", cache, err)
		}
	}
}
