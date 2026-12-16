package liftrs

import "math/bits"

// PlanStreamingClientMemory enumerates explicit larger-tile schedules within the
// supplied host/device budgets. The first entry is the ordinary validated plan.
// Each subsequent tile size has an unchanged-fusion plan followed, when different,
// by a plan that fuses more local stages into that tile. If joint growth fails,
// feasible one-phase increases are offered at that boundary. This bounded family
// is not an exhaustive search over every prefix/full combination. Workers, transpose edges,
// TaylorWords/VectorWords, output settings, storage representation and backend remain fixed.
// For reuse storage, each tile schedule also offers quarter/half/all of its
// additional admitted resident capacity, independently combining prefix/full
// choices after checking each phase and the complete client. Pipeline scope instead
// varies one shared pool, using native RAM width when selected.
//
// This is a payload-free resource comparison, not a latency optimizer or a
// benchmark. It never executes or selects a candidate, enlarges a budget, or
// changes existing defaults. Choose a returned Options value explicitly after
// measuring complete cost. All candidates use PlanStreamingClient and the same
// encoder. A CUDA device cap can stop growth before the host cap is reached.
func PlanStreamingClientMemory(h ScalingCodeHeader, options StreamingClientOptions) ([]StreamingClientPlan, error) {
	base, err := PlanStreamingClient(h, options)
	if err != nil {
		return nil, err
	}
	plans := []StreamingClientPlan{base}
	appendPlan := func(larger StreamingClientPlan) error {
		plans = append(plans, larger)
		fused := larger.Options
		fuse := func(tile *StreamingTileOptions, original, grown fileFFTPlan) {
			if original.Options.FuseLevels == 0 {
				return // Preserve an explicitly disabled local-block path.
			}
			extra := bits.Len64(grown.TileWords/original.TileWords) - 1
			levels := bits.Len64(grown.Options.Elements) - 1
			tile.FuseLevels = min(original.Options.FuseLevels+extra, levels-levels/2)
		}
		fuse(&fused.Prefix, base.internal.Prefix, larger.internal.Prefix)
		fuse(&fused.Full, base.internal.Full, larger.internal.Full)
		if fused.Prefix.FuseLevels != larger.Options.Prefix.FuseLevels || fused.Full.FuseLevels != larger.Options.Full.FuseLevels {
			fusedPlan, e := PlanStreamingClient(h, fused)
			if e != nil {
				return e
			}
			plans = append(plans, fusedPlan)
		}
		return nil
	}
	current := base
	for {
		next := current.Options
		grow := func(tile *StreamingTileOptions, phase fileFFTPlan) bool {
			bytes := phase.TileWords * phase.Options.Width
			limit := phase.Options.Elements * phase.Options.Width
			if bytes == limit {
				return false
			}
			// Validated domains are at most 2^40 eight-byte words.
			tile.TileBytes = min(2*bytes, limit)
			return true
		}
		prefixGrew := grow(&next.Prefix, current.internal.Prefix)
		fullGrew := grow(&next.Full, current.internal.Full)
		if !prefixGrew && !fullGrew {
			break
		}
		larger, e := PlanStreamingClient(h, next)
		if e != nil {
			// Coexisting GPU owners can prevent joint growth even when one
			// phase can still use a larger tile. Offer those explicit choices.
			if prefixGrew && fullGrew {
				for _, prefixOnly := range []bool{true, false} {
					one := current.Options
					if prefixOnly {
						one.Prefix = next.Prefix
					} else {
						one.Full = next.Full
					}
					if single, err := PlanStreamingClient(h, one); err == nil {
						if err = appendPlan(single); err != nil {
							return nil, err
						}
					}
				}
			}
			break
		}
		if err = appendPlan(larger); err != nil {
			return nil, err
		}
		current = larger
	}
	if options.DiskMode == "reuse" {
		plans = appendResidentMemoryPlans(h, plans)
	}
	return plans, nil
}

// Search the normal complete-client validator, rather than subtracting a local
// FFT estimate: input staging, worker scratch and output peaks also need room.
func appendResidentMemoryPlans(h ScalingCodeHeader, plans []StreamingClientPlan) []StreamingClientPlan {
	seen := make(map[StreamingClientOptions]bool, len(plans))
	for _, p := range plans {
		seen[p.Options] = true
	}
	// Iterate only the original tile/fusion family, not the appended variants.
	schedules := plans
	for _, p := range schedules {
		if p.Options.ResidentScope == "pipeline" {
			// Prefix/full views share one allocation. Native capacity is measured
			// in arithmetic words, not packed file bytes; search whole words.
			unit, extent := uint64(1), p.Header.N*p.internal.Full.Options.storedWidth()
			if p.Options.ResidentFormat == "native" {
				unit = uint64(p.Header.ExtensionBytes)
				extent = p.Header.N * unit
			}
			lo, hi := p.ResidentPoolBytes/unit, extent/unit
			for lo < hi {
				mid := lo + (hi-lo+1)/2
				trial := p.Options
				trial.Full.ResidentBytes = max(trial.Full.ResidentBytes, mid*unit)
				if _, err := PlanStreamingClient(h, trial); err == nil {
					lo = mid
				} else {
					hi = mid - 1
				}
			}
			initial := p.ResidentPoolBytes / unit
			for _, units := range []uint64{initial + (lo-initial)/4, initial + (lo-initial)/2, lo} {
				candidate := p.Options
				candidate.Full.ResidentBytes = max(candidate.Full.ResidentBytes, units*unit)
				if seen[candidate] {
					continue
				}
				if checked, err := PlanStreamingClient(h, candidate); err == nil && checked.ResidentPoolBytes > p.ResidentPoolBytes {
					seen[candidate] = true
					plans = append(plans, checked)
				}
			}
			continue
		}
		maximum := p.Options
		for _, prefix := range []bool{true, false} {
			phase, initial := p.internal.Full, p.Options.Full.ResidentBytes
			if prefix {
				phase, initial = p.internal.Prefix, p.Options.Prefix.ResidentBytes
			}
			lo, hi := initial, phase.Options.Elements*phase.Options.storedWidth()
			for lo < hi {
				mid := lo + (hi-lo+1)/2
				trial := p.Options
				if prefix {
					trial.Prefix.ResidentBytes = mid
				} else {
					trial.Full.ResidentBytes = mid
				}
				if _, err := PlanStreamingClient(h, trial); err == nil {
					lo = mid
				} else {
					hi = mid - 1
				}
			}
			if prefix {
				maximum.Prefix.ResidentBytes = lo
			} else {
				maximum.Full.ResidentBytes = lo
			}
		}
		capacities := func(initial, maximum uint64) []uint64 {
			return []uint64{initial, initial + (maximum-initial)/4, initial + (maximum-initial)/2, maximum}
		}
		// Phase caches do not coexist. Let their retention amounts differ: a
		// runtime curve can favor little prefix RAM and more full-domain RAM.
		for _, prefix := range capacities(p.Options.Prefix.ResidentBytes, maximum.Prefix.ResidentBytes) {
			for _, full := range capacities(p.Options.Full.ResidentBytes, maximum.Full.ResidentBytes) {
				candidate := p.Options
				candidate.Prefix.ResidentBytes, candidate.Full.ResidentBytes = prefix, full
				if seen[candidate] {
					continue
				}
				// Revalidate the combined phases; future shared buffers must not
				// turn independent admission into an implicit joint guarantee.
				if checked, err := PlanStreamingClient(h, candidate); err == nil {
					seen[candidate] = true
					plans = append(plans, checked)
				}
			}
		}
	}
	return plans
}
