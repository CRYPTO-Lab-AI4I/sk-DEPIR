//go:build liftrs_cpp && cgo

package liftrs

import (
	"encoding/json"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"testing"

	cpp "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cpp"
)

// Inspect exact true-domain schedules without allocating data or executing an
// FFT. Numerical CPU/GPU snapshot correctness belongs to the allocation's quick
// checks. The production rank cursor, source intersections and coalescing helper
// supply all geometry; only translation-invariant ticket counting is weighted.
func TestStreamingTaylorTransferAudit(t *testing.T) {
	input, out := os.Getenv("PIR_TAYLOR_TRANSFER_INPUT"), os.Getenv("PIR_STREAM_FFT_OUT")
	if input == "" || out == "" {
		t.Skip("explicit metadata-only Taylor transfer audit")
	}
	raw, err := os.ReadFile(input)
	if err != nil {
		t.Fatal(err)
	}
	var seeds []StreamingClientPlan
	if err = json.Unmarshal(raw, &seeds); err != nil || len(seeds) != 4 {
		t.Fatal("four CPU/GPU metadata plans required", err)
	}
	var rows []map[string]any
	for _, seed := range seeds {
		o := seed.Options
		if o.Backend == "cuda" {
			o.CUDAPath = os.Getenv("PIR_GPU_PREPARATION_LIBRARY")
		}
		plan, err := PlanStreamingClient(seed.Header, o)
		if err != nil {
			t.Fatal(err)
		}
		owner, err := makeStreamingBackend[uint64](plan.internal)
		if err != nil {
			t.Fatal(err)
		}
		var transforms []map[string]any
		var total taylorTransferCount
		for _, phase := range []struct {
			name   string
			p      fileFFTPlan
			copies uint64
		}{{"prefix", plan.internal.Prefix, 3}, {"full", plan.internal.Full, 2}} {
			p := phase.p
			// A metadata-only native owner never allocates a domain payload. Its degree
			// lists have independently matched CUDA in prior actual-vector/FFT checks.
			matrix, err := cpp.NewWideMatrix(seed.Header.Spec.FieldDegree, seed.Header.Polynomial, bits.Len64(p.Options.Elements)-1, bits.Len64(p.Columns)-1)
			if err != nil {
				t.Fatal(err)
			}
			backend := owner.backend.Prefix
			if phase.name == "full" {
				backend = owner.backend.Full
			}
			for level := 0; level < bits.Len64(p.Rows)-1; level++ {
				native, e := matrix.TaylorDegrees(level)
				if e != nil {
					t.Fatal(e)
				}
				selected, e := backend.Degrees(level)
				if e != nil || !slices.Equal(native, selected) {
					t.Fatal("native/selected backend degree mismatch", phase.name, level, e)
				}
			}
			base := rankTaylorPlan{Operation: 1, Domain: p.Options.Elements, Columns: p.Columns, Capacity: p.taylorCapacity(), Ranks: 1}
			var count taylorTransferCount
			var passes []map[string]any
			err = rankTaylorConversion(base, false, matrix.TaylorDegrees, func(pass rankTaylorPlan, _ func(string, uint64, uint64)) error {
				if pass.Level < p.Options.FuseLevels {
					return nil
				}
				c, e := taylorPassTransfer(pass)
				if e != nil {
					return e
				}
				count.add(c, 1)
				passes = append(passes, map[string]any{"level": pass.Level, "quotient": pass.Quotient, "degrees": pass.Degrees, "counts": c})
				return nil
			}, nil)
			matrix.Close()
			if err != nil {
				t.Fatal(err)
			}
			if p.Options.FuseLevels > 0 {
				count.FusedWords = p.Options.Elements
			}
			// Forward and inverse have the same tickets; only pass order changes.
			total.add(count, phase.copies)
			transforms = append(transforms, map[string]any{"phase": phase.name, "multiplicity": phase.copies, "plan": p, "counts": count, "passes": passes})
		}
		if total.UnionWords > total.PackedWords {
			t.Fatal("union exceeds packed payload")
		}
		width := uint64(seed.Header.ExtensionBytes)
		current := width * (total.PackedWords + total.FusedWords)
		proposed := width * (total.UnionWords + total.FusedWords)
		row := map[string]any{"owned_device_bytes": owner.backend.OwnedDeviceBytes(), "owned_host_metadata_bytes": owner.hostBytes, "s": seed.Header.Spec.FieldDegree, "backend": o.Backend, "plan": plan, "transforms": transforms, "counts": total, "packed_Taylor_input_bytes": current, "union_Taylor_input_bytes": proposed, "Taylor_target_return_bytes": width * (total.TargetWords + total.FusedWords), "input_payload_reduction_percent": 100 * (1 - float64(proposed)/float64(current)), "scope": "Exact metadata traffic for an unimplemented indexed-source interface;not runtime,private-disk saving or executed full encoding. CPU has no H2D;counts describe avoided source-slot expansion potential only."}
		owner.close()
		rows = append(rows, row)
		encoded, e := json.MarshalIndent(rows, "", "  ")
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(out, "cases.json"), append(encoded, '\n'), 0600); e != nil {
			t.Fatal(e)
		}
		streamTileEvent(fmt.Sprintf("Taylor-transfer-s%d-%s", seed.Header.Spec.FieldDegree, o.Backend), "verified", uint64(len(rows)), uint64(len(seeds)), "metadata-plans", nil)
	}
}
