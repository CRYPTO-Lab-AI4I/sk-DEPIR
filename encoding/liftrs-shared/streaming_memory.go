package liftrs

import "math/bits"

// PlanStreamingClientMemory enumerates explicit larger-tile schedules within the
// supplied host/device budgets. The first entry is the ordinary validated plan.
// Each subsequent tile size has an unchanged-fusion plan followed, when different,
// by a plan that fuses more local stages into that tile. If joint growth fails,
// feasible one-phase increases are offered at that boundary. This bounded family
// is not an exhaustive search over every prefix/full combination. Workers, transpose edges,
// TaylorWords/VectorWords, output settings, storage representation and backend remain fixed.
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
	return plans, nil
}
