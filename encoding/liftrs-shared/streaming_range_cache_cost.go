package liftrs

import (
	"fmt"
	"math/bits"
	"strings"
)

// StreamingSerializedCacheCost is an explicit local-workspace hypothesis for a
// no-cache runtime case. It prices only transpose reads and additional cache
// preparation/final flush. Other phases and cached writes receive no benefit.
// Rates must be supplied with provenance; none is inferred from host RAM or NFS.
// A warm serialized read is only a proxy for cached copy/lock/conversion cost.
// This is not a cache throughput measurement or a conservative latency bound.
type StreamingSerializedCacheCost struct {
	// Read costs are seconds per field value, including conversion where applicable.
	TileFileReadSecondsPerValue, ShuffleFileReadSecondsPerValue float64
	CachedReadSecondsPerValue                                   float64
	// Preparation prices allocation/zeroing; flush prices the final retained-byte write.
	PrepareBytesPerSecond, FlushBytesPerSecond float64
	// GainTransfer applies 0..1 of read savings (or regressions), never preparation/flush.
	GainTransfer            float64
	Provenance, Uncertainty string
}

func (c StreamingSerializedCacheCost) validate(options StreamingClientOptions) error {
	if options.DiskMode != "reuse" || options.FieldPacking != "byte" || options.ResidentScope != "" || options.ResidentFormat != "" || options.ResidentBorrow || options.Prefix.ResidentBytes != 0 || options.Full.ResidentBytes != 0 {
		return fmt.Errorf("serialized cache hypothesis requires no-cache byte/reuse base case")
	}
	for _, x := range []float64{c.TileFileReadSecondsPerValue, c.ShuffleFileReadSecondsPerValue, c.CachedReadSecondsPerValue, c.PrepareBytesPerSecond, c.FlushBytesPerSecond} {
		if !finiteRuntime(x, false) {
			return fmt.Errorf("positive finite cache read/preparation/flush costs required")
		}
	}
	if !finiteRuntime(c.GainTransfer, true) || c.GainTransfer > 1 || strings.TrimSpace(c.Provenance) == "" || strings.TrimSpace(c.Uncertainty) == "" {
		return fmt.Errorf("cache gain transfer0..1 and explicit provenance/uncertainty required")
	}
	return nil
}

// Only cache lifetime/format/extent are normalized; all numerical/reader/output
// settings still need the exact base case. Return false for unsupported caches.
func serializedCacheBase(plan StreamingClientPlan) (StreamingClientOptions, bool) {
	o := plan.Options
	if o.ResidentScope != "pipeline" || o.ResidentFormat != "serialized" || o.ResidentBorrow || o.Prefix.ResidentBytes != 0 || o.Full.ResidentBytes == 0 || plan.ResidentPoolBytes == 0 {
		return o, false
	}
	o.ResidentScope = ""
	o.ResidentFormat = ""
	o.Full.ResidentBytes = 0
	return o, true
}

func (c StreamingSerializedCacheCost) adjustment(plan StreamingClientPlan) float64 {
	h := plan.Header
	stored := uint64((2*h.Spec.FieldDegree + 7) / 8)
	cached := min(plan.ResidentPoolBytes/stored, h.N)
	prefix := uint64(1) << uint(bits.Len64(2*h.K-2))
	left := min(cached, prefix)
	right := uint64(0)
	if cached > prefix {
		right = min(cached-prefix, prefix)
	}
	// Three prefix FFTs (two on left, one on right), two full FFTs. Each
	// transposes twice; every transpose reads its covered values once.
	prefixReadValues := 4*float64(left) + 2*float64(right)
	tileReadValues := prefixReadValues + 4*float64(cached)
	shuffleReadValues := 0.
	if (bits.Len64(prefix)-1)%2 != 0 {
		shuffleReadValues = prefixReadValues
	}
	// Preserve negative savings when cached synchronization/copy/conversion is
	// slower than warm local file reads. Preparation and final flush always cost.
	savings := (tileReadValues*(c.TileFileReadSecondsPerValue-c.CachedReadSecondsPerValue) +
		shuffleReadValues*(c.ShuffleFileReadSecondsPerValue-c.CachedReadSecondsPerValue)) * c.GainTransfer
	extra := float64(plan.ResidentPoolBytes) * (1/c.PrepareBytesPerSecond + 1/c.FlushBytesPerSecond)
	return extra - savings
}
