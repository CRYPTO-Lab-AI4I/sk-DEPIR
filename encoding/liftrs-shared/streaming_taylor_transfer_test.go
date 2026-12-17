package liftrs

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
)

// Metadata-only traffic counts. Union is the existing coalesced read extent;
// it would be the source payload of a future indexed window interface. No such
// interface or kernel speedup is implied by these counts.
type taylorTransferCount struct {
	Tickets, PackedWords, UnionWords, TargetWords, ActiveSourceWords, FusedWords uint64
}

func (a *taylorTransferCount) add(b taylorTransferCount, weight uint64) {
	a.Tickets += b.Tickets * weight
	a.PackedWords += b.PackedWords * weight
	a.UnionWords += b.UnionWords * weight
	a.TargetWords += b.TargetWords * weight
	a.ActiveSourceWords += b.ActiveSourceWords * weight
	a.FusedWords += b.FusedWords * weight
}

func taylorTicketTransfer(p rankTaylorPlan, ticket taylorTicket, half uint64) taylorTransferCount {
	var storage [21]taylorInterval
	spans := coalescedTaylorIntervals(p, ticket, half, storage[:0])
	count := taylorTransferCount{Tickets: 1, PackedWords: ticket.Count * uint64(len(p.Degrees)+1), TargetWords: ticket.Count, UnionWords: ticket.Count}
	for _, span := range spans {
		count.UnionWords += span.end - span.start
	}
	for slot := range p.Degrees {
		_, active, _ := taylorSource(p, ticket, slot, 0, half)
		count.ActiveSourceWords += active
	}
	return count
}

// All blocks are translated copies for one local owner. Within a block only
// tickets touching a degree boundary or the final short tail can change union
// length: all other active intervals translate together. Count those constant
// runs by weight. Check both endpoints, and compare with exhaustive cursors in
// small regressions. This avoids visiting billions of words or storing tickets.
func taylorPassTransfer(p rankTaylorPlan) (taylorTransferCount, error) {
	var result taylorTransferCount
	half, minimum, maximum, span, err := p.validate()
	if err != nil || p.Ranks != 1 {
		return result, fmt.Errorf("single-owner traffic plan: %v", err)
	}
	begin, end := minimum, half
	if p.Quotient {
		begin, end = 0, maximum
	}
	if end <= begin {
		return result, nil
	}
	tickets := (end - begin + span - 1) / span
	cuts := []uint64{0, tickets, tickets - 1}
	for _, degree := range p.Degrees {
		if degree < begin {
			continue
		}
		boundary := (degree - begin) / span
		for delta := -2; delta <= 2; delta++ {
			index := int64(boundary) + int64(delta)
			if index >= 0 && uint64(index) <= tickets {
				cuts = append(cuts, uint64(index))
			}
		}
	}
	slices.Sort(cuts)
	cuts = slices.Compact(cuts)
	at := func(index uint64) taylorTransferCount {
		first := begin + index*span
		return taylorTicketTransfer(p, taylorTicket{First: first, Count: min(span, end-first)}, half)
	}
	blocks := p.Domain / (2 * half)
	for i := 1; i < len(cuts); i++ {
		first, last := cuts[i-1], cuts[i]
		if first == last {
			continue
		}
		sample := at(first)
		if sample != at(last-1) {
			return result, fmt.Errorf("nonconstant Taylor traffic group %d..%d", first, last)
		}
		result.add(sample, (last-first)*blocks)
	}
	return result, nil
}

func TestStreamingTaylorTransferCounts(t *testing.T) {
	for _, domain := range []uint64{64, 256, 1024} {
		for _, columns := range []uint64{2, 4, 8} {
			for level := 0; columns<<uint(level) < domain; level++ {
				half := columns << uint(level)
				terms := []uint64{1}
				for degree := uint64(2); degree <= half/2; degree *= 2 {
					terms = append(terms, degree)
				}
				for _, capacity := range []uint64{16, 31, 64, 127} {
					for _, quotient := range []bool{false, true} {
						p := rankTaylorPlan{Operation: 1, Domain: domain, Columns: columns, Capacity: capacity, Ranks: 1, Level: level, Degrees: terms, Quotient: quotient}
						h, minimum, maximum, span, err := p.validate()
						if err != nil {
							t.Fatal(err)
						}
						cursor := newTaylorCursor(p, 0, h, minimum, maximum, span)
						var exhaustive taylorTransferCount
						for {
							ticket, ok := cursor.take()
							if !ok {
								break
							}
							exhaustive.add(taylorTicketTransfer(p, ticket, h), 1)
						}
						got, err := taylorPassTransfer(p)
						if err != nil || got != exhaustive {
							t.Fatalf("%+v: grouped=%+v exhaustive=%+v error=%v", p, got, exhaustive, err)
						}
					}
				}
			}
		}
	}
}

// Catch backend option/path mistakes before requesting hardware. The input is
// the same metadata-only four-plan manifest used by the allocated audit.
func TestStreamingTaylorTransferPlanAdmission(t *testing.T) {
	path := os.Getenv("PIR_TAYLOR_TRANSFER_INPUT")
	if path == "" {
		t.Skip("explicit metadata manifest")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var seeds []StreamingClientPlan
	if err = json.Unmarshal(raw, &seeds); err != nil || len(seeds) != 4 {
		t.Fatal(err)
	}
	for _, seed := range seeds {
		o := seed.Options
		if o.Backend == "cuda" {
			o.CUDAPath = "metadata-only-no-library-open.so"
		}
		if _, err = PlanStreamingClient(seed.Header, o); err != nil {
			t.Fatal(seed.Header.Spec.FieldDegree, o.Backend, err)
		}
	}
}
