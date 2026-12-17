package liftrs

import (
	"fmt"
	"slices"
)

// readCoalescedTaylorSnapshot is a single-client storage optimization. It reads
// only the union of active source intervals, then copies those words into the
// original packed slots. Arithmetic, padded zeros and GPU transfers are unchanged.
// As with readTaylorSnapshot, the caller initializes inactive padding first.
func readCoalescedTaylorSnapshot[Word transposeWord](p rankTaylorPlan, t taylorTicket, ownFirst, half uint64, snapshot, staging []Word, read func(uint64, []Word) error) error {
	if len(p.Degrees) > 21 || t.Count > maxLocalTaylorWords || t.Count > uint64(len(snapshot)) {
		return fmt.Errorf("coalesced Taylor snapshot extent")
	}
	words := t.Count * uint64(len(p.Degrees)+1)
	if t.Count == 0 || uint64(len(snapshot)) < words || uint64(len(staging)) < p.Capacity {
		return fmt.Errorf("coalesced Taylor buffer capacity")
	}
	storage, count, _, err := readTaylorSourceUnion(p, t, ownFirst, half, snapshot[:t.Count], staging, read)
	if err != nil {
		return err
	}
	merged := storage[:count]
	for slot := range p.Degrees {
		source, count, offset := taylorSource(p, t, slot, 0, half)
		if count == 0 {
			continue
		}
		for _, span := range merged {
			if source >= span.start && source+count <= span.end {
				start := span.packed + source - span.start
				copy(snapshot[offset:offset+count], staging[start:start+count])
				break
			}
		}
	}
	return nil
}

// clearTaylorFilePadding operates only on scheduler-validated single-client
// tickets. Target and active source intervals are overwritten by Snapshot; their
// previous contents are irrelevant after a successful read. Distributed owners
// retain full clearing so remote windows/ownership gaps are never assumed local.
func clearTaylorFilePadding[Word transposeWord](p rankTaylorPlan, t taylorTicket, half uint64, snapshot []Word) {
	if p.Ranks != 1 || p.Rank != 0 {
		clear(snapshot)
		return
	}
	for slot := range p.Degrees {
		begin := uint64(slot+1) * t.Count
		end := begin + t.Count
		_, count, offset := taylorSource(p, t, slot, 0, half)
		if count == 0 {
			clear(snapshot[begin:end])
		} else {
			clear(snapshot[begin:offset])
			clear(snapshot[offset+count : end])
		}
	}
}

// taylorInterval describes a union source extent and its staging position.
// This helper operates on scheduler-validated local tickets. Keeping the union
// construction separate lets metadata audits use the exact read geometry without
// allocating snapshots or reproducing the merging rules.
type taylorInterval struct{ start, end, packed uint64 }

func coalescedTaylorIntervals(p rankTaylorPlan, t taylorTicket, half uint64, spans []taylorInterval) []taylorInterval {
	for slot := range p.Degrees {
		source, count, _ := taylorSource(p, t, slot, 0, half)
		if count > 0 {
			spans = append(spans, taylorInterval{start: source, end: source + count})
		}
	}
	slices.SortFunc(spans, func(a, b taylorInterval) int {
		if a.start < b.start {
			return -1
		}
		if a.start > b.start {
			return 1
		}
		return 0
	})
	merged := spans[:0]
	for _, span := range spans {
		if len(merged) > 0 && span.start <= merged[len(merged)-1].end {
			merged[len(merged)-1].end = max(merged[len(merged)-1].end, span.end)
		} else {
			merged = append(merged, span)
		}
	}
	return merged
}

// readTaylorUnionSnapshot preserves the existing source union instead of
// expanding it into per-term slots. The explicit native union operations derive
// the same map from trusted degrees. Only the returned prefix is live; stale
// tail capacity is never passed to a backend. No extra payload buffer is needed.
func readTaylorUnionSnapshot[Word transposeWord](p rankTaylorPlan, t taylorTicket, ownFirst, half uint64, snapshot []Word, read func(uint64, []Word) error) (uint64, error) {
	if t.Count == 0 || uint64(len(snapshot)) < t.Count {
		return 0, fmt.Errorf("Taylor union target capacity")
	}
	_, _, used, err := readTaylorSourceUnion(p, t, ownFirst, half, snapshot[:t.Count], snapshot[t.Count:], read)
	return t.Count + used, err
}

// Read one immutable target/source snapshot. The same geometry, validation and
// physical reads serve packed expansion and the compact union alternative.
func readTaylorSourceUnion[Word transposeWord](p rankTaylorPlan, t taylorTicket, ownFirst, half uint64, target, staging []Word, read func(uint64, []Word) error) (storage [21]taylorInterval, count int, used uint64, err error) {
	checkedHalf, _, _, _, err := p.validate()
	if err != nil {
		return
	}
	if p.Ranks != 1 || ownFirst != 0 || half != checkedHalf || t.Count == 0 || t.Count > p.Capacity/uint64(len(p.Degrees)+1) || t.Block > p.Domain-2*half || t.Block%(2*half) != 0 || t.First >= half || t.Count > half-t.First || read == nil {
		err = fmt.Errorf("coalesced Taylor ticket/ownership")
		return
	}
	merged := coalescedTaylorIntervals(p, t, half, storage[:0])
	count = len(merged)
	for j := range merged {
		merged[j].packed = used
		used += merged[j].end - merged[j].start
	}
	if uint64(len(target)) < t.Count || uint64(len(staging)) < used {
		err = fmt.Errorf("Taylor source union buffer capacity")
		return
	}
	address := t.Block + t.First
	if p.Quotient {
		address += half
	}
	if err = read(address, target[:t.Count]); err != nil {
		return
	}
	for _, span := range merged {
		if err = read(span.start, staging[span.packed:span.packed+span.end-span.start]); err != nil {
			return
		}
	}
	return
}
