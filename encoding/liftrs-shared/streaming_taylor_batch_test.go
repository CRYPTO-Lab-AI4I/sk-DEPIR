package liftrs

import (
	"slices"
	"testing"
)

func TestStreamingTaylorBatchAdmission(t *testing.T) {
	base := rankTaylorPlan{Operation: 1, Domain: 1 << 32, Columns: 1 << 16, Ranks: 1, Level: 15, Degrees: []uint64{1}, Capacity: maxLocalTaylorWords}
	if _, _, _, _, err := base.validate(); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []rankTaylorPlan{
		func() rankTaylorPlan { p := base; p.Capacity++; return p }(),
		func() rankTaylorPlan { p := base; p.Ranks = 2; return p }(),
	} {
		if _, _, _, _, err := bad.validate(); err == nil {
			t.Fatal("invalid local/distributed cap admitted")
		}
	}
	for _, mode := range []string{"packed", "coalesced"} {
		o := fileFFTOptions{Elements: 1 << 32, Width: 4, TileBytes: 64 << 20, TransposeEdge: 4096, HostLimit: 512 << 20, TaylorReads: mode}
		p, err := newFileFFTPlan(o)
		if err != nil || p.taylorCapacity() != 1<<20 {
			t.Fatal("validated default changed", mode, p, err)
		}
		before := p.HostPayloadBytes
		o.TaylorWords = maxLocalTaylorWords
		p, err = newFileFFTPlan(o)
		if mode == "coalesced" {
			if err == nil {
				t.Fatal("coalesced staging exceeded")
			}
		} else if err != nil || p.taylorCapacity() != maxLocalTaylorWords || p.HostPayloadBytes != before {
			t.Fatal("explicit batch changed allocation", p, err)
		}
		o.TaylorWords = maxLocalTaylorWords + 1
		if _, err = newFileFFTPlan(o); err == nil {
			t.Fatal("oversized batch admitted")
		}
	}

}

// Identical source/target work must survive different ticket boundaries. These
// windows exceed the former cap and include clipped remainder source slots.
func TestStreamingTaylorLargeBatch(t *testing.T) {
	for _, quotient := range []bool{false, true} {
		var expected []uint32
		var oldCalls uint64
		for _, capacity := range []uint64{1 << 20, 1 << 22} {
			p := rankTaylorPlan{Operation: 1, Domain: 1 << 22, Columns: 1 << 11, Ranks: 1, Level: 10, Degrees: []uint64{1, 1 << 19, 1 << 20}, Capacity: capacity, Quotient: quotient}
			data := make([]uint32, p.Domain)
			for i := range data {
				data[i] = uint32(uint64(i+1) * 0x9e3779b97f4a7c15)
			}
			var calls, largest uint64
			apply := func(snapshot []uint32, _ int, _ bool, _, _, count uint64) error {
				calls++
				largest = max(largest, uint64(len(snapshot)))
				for j := uint64(0); j < count; j++ {
					for slot := uint64(1); slot <= 3; slot++ {
						snapshot[j] ^= snapshot[slot*count+j]
					}
				}
				return nil
			}
			link := taylorMailbox[uint32]{0, nil, newTaylorBarrier(1)}
			if err := rankTaylorPass(p, data, make([]uint32, capacity), link, apply, nil); err != nil {
				t.Fatal(err)
			}
			if capacity == 1<<20 {
				expected = data
				oldCalls = calls
			} else if !slices.Equal(data, expected) || calls >= oldCalls || largest <= 1<<20 {
				t.Fatal("batch coverage/order/call-count regression", quotient, calls, oldCalls, largest)
			}
		}
	}
}
