package liftrs

import (
	"errors"
	"reflect"
	"testing"
)

func checkCoalescedTaylor[Word transposeWord](t *testing.T) {
	t.Helper()
	data := make([]Word, 4096)
	for j := range data {
		data[j] = Word(j + 1)
	}
	var savedCalls, savedWords uint64
	// Includes clipped inactive prefixes/suffixes, overlapping/adjacent/disjoint
	// windows and multiple blocks, using the same admitted tickets as the executor.
	for level := 0; level < 5; level++ {
		half := uint64(16) << uint(level)
		for _, degrees := range [][]uint64{{1}, {1, 2, half / 2}, {1, half / 4, half / 2}} {
			for _, quotient := range []bool{false, true} {
				p := rankTaylorPlan{Operation: 1, Domain: 4096, Columns: 16, Capacity: 128, Rank: 0, Ranks: 1, Level: level, Degrees: degrees, Quotient: quotient}
				_, lo, hi, span, err := p.validate()
				if err != nil {
					t.Fatal(err)
				}
				cursor := newTaylorCursor(p, 0, half, lo, hi, span)
				for {
					ticket, ok := cursor.take()
					if !ok {
						break
					}
					count := ticket.Count * uint64(len(degrees)+1)
					a, b := make([]Word, count), make([]Word, count)
					calls, words := uint64(0), uint64(0)
					read := func(offset uint64, out []Word) error {
						calls++
						words += uint64(len(out))
						copy(out, data[offset:offset+uint64(len(out))])
						return nil
					}
					if err = readTaylorSnapshot(p, ticket, 0, half, a, read); err != nil {
						t.Fatal(err)
					}
					originalCalls, originalWords := calls, words
					calls, words = 0, 0
					if err = readCoalescedTaylorSnapshot(p, ticket, 0, half, b, make([]Word, p.Capacity), read); err != nil {
						t.Fatal(err)
					}
					if !reflect.DeepEqual(a, b) || calls > originalCalls || words > originalWords {
						t.Fatal("snapshot/read regression", p, ticket, calls, originalCalls, words, originalWords)
					}
					savedCalls += originalCalls - calls
					savedWords += originalWords - words
				}
			}
		}
	}
	if savedCalls == 0 || savedWords == 0 {
		t.Fatal("no overlapping windows exercised")
	}
}
func TestStreamingCoalescedTaylor(t *testing.T) {
	checkCoalescedTaylor[uint32](t)
	checkCoalescedTaylor[uint64](t)
}
func TestStreamingCoalescedAdmission(t *testing.T) {
	p := rankTaylorPlan{Operation: 1, Domain: 256, Columns: 16, Capacity: 32, Ranks: 1, Degrees: []uint64{1, 2, 4}}
	ticket := taylorTicket{Block: 0, First: 4, Count: 8}
	calls := 0
	fail := errors.New("read failed")
	read := func(uint64, []uint32) error { calls++; return fail }
	for _, bad := range []rankTaylorPlan{func() rankTaylorPlan { b := p; b.Ranks = 2; return b }(), func() rankTaylorPlan { b := p; b.Degrees = []uint64{2, 1}; return b }()} {
		if readCoalescedTaylorSnapshot(bad, ticket, 0, 16, make([]uint32, 32), make([]uint32, 32), read) == nil {
			t.Fatal("bad plan")
		}
	}
	if readCoalescedTaylorSnapshot(p, ticket, 0, 16, make([]uint32, 32), make([]uint32, 31), read) == nil || calls != 0 {
		t.Fatal("short staging touched source")
	}
	if err := readCoalescedTaylorSnapshot(p, ticket, 0, 16, make([]uint32, 32), make([]uint32, 32), read); !errors.Is(err, fail) {
		t.Fatal(err)
	}
	o := fileFFTOptions{Elements: 256, Width: 8, TileBytes: 512, TransposeEdge: 4, HostLimit: 2048, TaylorReads: "coalesced"}
	if _, err := newFileFFTPlan(o); err == nil {
		t.Fatal("staging not admitted")
	}
	o.HostLimit += 512
	plan, err := newFileFFTPlan(o)
	if err != nil || plan.HostPayloadBytes != 2560 || plan.TaylorScratchBytes != 512 {
		t.Fatal(plan, err)
	}
	o.TaylorReads = "unknown"
	if _, err = newFileFFTPlan(o); err == nil {
		t.Fatal("unknown read mode")
	}
}

// Admission for the next coupled benchmark, before allocating files or loading
// a GPU. The largest wide storage peak exceeds the old4-MiB fixture cap.
func TestStreamingTileScheduleAdmission(t *testing.T) {
	for _, width := range []uint64{4, 8} {
		for _, c := range [][3]uint64{{8192, 64, 3}, {65536, 128, 6}, {262144, 256, 8}} {
			p, err := newFileFFTPlan(fileFFTOptions{Elements: 1 << 20, Width: width, TileBytes: c[0] * width, TransposeEdge: c[1], FuseLevels: int(c[2]), TaylorReads: "packed", HostLimit: 32 << 20})
			if err != nil || p.HostPayloadBytes != 4*c[0]*width {
				t.Fatal(c, width, p, err)
			}
		}
	}
}

func checkSnapshotPadding[Word transposeWord](t *testing.T) {
	data := make([]Word, 4096)
	for j := range data {
		data[j] = Word(j + 1)
	}
	read := func(offset uint64, out []Word) error { copy(out, data[offset:offset+uint64(len(out))]); return nil }
	for level := 0; level < 5; level++ {
		half := uint64(16) << uint(level)
		for _, quotient := range []bool{false, true} {
			p := rankTaylorPlan{Operation: 1, Domain: 4096, Columns: 16, Capacity: 128, Rank: 0, Ranks: 1, Level: level, Degrees: []uint64{1, half / 4, half / 2}, Quotient: quotient}
			_, lo, hi, span, err := p.validate()
			if err != nil {
				t.Fatal(err)
			}
			cursor := newTaylorCursor(p, 0, half, lo, hi, span)
			for {
				ticket, ok := cursor.take()
				if !ok {
					break
				}
				want := make([]Word, uint64(len(p.Degrees)+1)*ticket.Count)
				if err = readTaylorSnapshot(p, ticket, 0, half, want, read); err != nil {
					t.Fatal(err)
				}
				for _, coalesced := range []bool{false, true} {
					got := make([]Word, len(want))
					for j := range got {
						got[j] = ^Word(0)
					}
					clearTaylorFilePadding(p, ticket, half, got)
					if got[0] != ^Word(0) {
						t.Fatal("live target must not be cleared")
					}
					if coalesced {
						err = readCoalescedTaylorSnapshot(p, ticket, 0, half, got, make([]Word, p.Capacity), read)
					} else {
						err = readTaylorSnapshot(p, ticket, 0, half, got, read)
					}
					if err != nil || !reflect.DeepEqual(got, want) {
						t.Fatal("poisoned snapshot padding/targets", level, quotient, ticket, coalesced, err)
					}
				}
			}
		}
	}
	p := rankTaylorPlan{Ranks: 2}
	got := []Word{1, 2, 3}
	clearTaylorFilePadding(p, taylorTicket{}, 0, got)
	if !reflect.DeepEqual(got, []Word{0, 0, 0}) {
		t.Fatal("distributed fallback must clear everything")
	}
}

func TestStreamingSnapshotPadding(t *testing.T) {
	checkSnapshotPadding[uint32](t)
	checkSnapshotPadding[uint64](t)
}
