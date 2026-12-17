package liftrs

import (
	"errors"
	"slices"
	"testing"
)

func TestStreamingTaylorUnionSnapshot(t *testing.T) {
	// Compare byte-for-byte reconstruction against the independent original
	// per-term reader across clipping, shared sources and block translations.
	p := rankTaylorPlan{Operation: 1, Domain: 1024, Columns: 16, Capacity: 128, Ranks: 1, Degrees: []uint64{1, 2, 4}}
	for level := 0; level < 5; level++ {
		p.Level = level
		for _, q := range []bool{false, true} {
			p.Quotient = q
			half, lo, hi, span, err := p.validate()
			if err != nil {
				t.Fatal(err)
			}
			cursor := newTaylorCursor(p, 0, half, lo, hi, span)
			for {
				ticket, ok := cursor.take()
				if !ok {
					break
				}
				read := func(offset uint64, out []uint64) error {
					for j := range out {
						out[j] = offset + uint64(j) + 1
					}
					return nil
				}
				packed := make([]uint64, ticket.Count*uint64(len(p.Degrees)+1))
				if err = readTaylorSnapshot(p, ticket, 0, half, packed, read); err != nil {
					t.Fatal(err)
				}
				compact := make([]uint64, p.Capacity)
				used, err := readTaylorUnionSnapshot(p, ticket, 0, half, compact, read)
				if err != nil {
					t.Fatal(err)
				}
				if used > uint64(len(packed)) || !slices.Equal(compact[:ticket.Count], packed[:ticket.Count]) {
					t.Fatal("union target/extent")
				}
				var storage [21]taylorInterval
				spans := coalescedTaylorIntervals(p, ticket, half, storage[:0])
				next := ticket.Count
				for j := range spans {
					spans[j].packed = next
					next += spans[j].end - spans[j].start
				}
				if next != used {
					t.Fatal("union payload size")
				}
				for slot := range p.Degrees {
					source, count, offset := taylorSource(p, ticket, slot, 0, half)
					for _, extent := range spans {
						if count > 0 && source >= extent.start && source+count <= extent.end {
							start := extent.packed + source - extent.start
							if !slices.Equal(compact[start:start+count], packed[offset:offset+count]) {
								t.Fatal("union active source reconstruction")
							}
						}
					}
				}
			}
		}
	}
	failure := errors.New("read failure")
	p.Level = 0
	p.Quotient = false
	ticket := taylorTicket{First: 4, Count: 8}
	_, err := readTaylorUnionSnapshot(p, ticket, 0, 16, make([]uint64, 128), func(uint64, []uint64) error { return failure })
	if !errors.Is(err, failure) {
		t.Fatal("union read error lost")
	}
	calls := 0
	read := func(uint64, []uint64) error { calls++; return nil }
	if _, err = readTaylorUnionSnapshot(p, ticket, 0, 16, make([]uint64, 8), read); err == nil || calls != 0 {
		t.Fatal("undersized union touched source")
	}
	if err = readCoalescedTaylorSnapshot(p, taylorTicket{Count: ^uint64(0)}, 0, 16, make([]uint64, 1), make([]uint64, 1), read); err == nil || calls != 0 {
		t.Fatal("overflowed packed snapshot touched source")
	}
}
