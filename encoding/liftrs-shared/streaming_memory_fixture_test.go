package liftrs

import (
	"encoding/json"
	"math/bits"
	"os"
	"path/filepath"
	"testing"
)

// Memory experiments reuse the real public planner; execution remains the normal
// CLI. Small complete runs check integration, not large-domain performance.
func TestStreamingMemoryClientSchedules(t *testing.T) {
	out, code := os.Getenv("PIR_STREAM_OUTPUT_OUT"), os.Getenv("PIR_STREAM_CLI_CODE")
	if out == "" || code == "" {
		t.Skip("explicit complete memory-schedule experiment")
	}
	f, err := os.Open(code)
	if err != nil {
		t.Fatal(err)
	}
	h, err := ReadScalingCodeHeader(f)
	closeErr := f.Close()
	if err != nil || closeErr != nil || h.Spec.FieldDegree != 10 {
		t.Fatal("s10 header", err, closeErr)
	}
	var execution, catalogue []map[string]any
	for _, backend := range []string{"cpu", "cuda"} {
		o := smallPublicClientOptions(backend, "/trusted/plugin.so")
		o.Prefix = StreamingTileOptions{TileBytes: 1 << 20, TransposeEdge: 512, FuseLevels: 8, TaylorReads: "coalesced"}
		o.Full = o.Prefix
		o.DiskMode, o.FieldPacking = "reuse", "byte"
		o.GPUBlocks = backend == "cuda"
		o.Output = StreamingOutputOptions{RecordPacking: "byte", Mode: "bucket", BucketBits: 8, TagBytes: 65536, BucketBytes: 4096, ChunkBytes: 65536}
		plans, err := PlanStreamingClientMemory(h, o)
		if err != nil || len(plans) < 3 {
			t.Fatal("small memory schedules", err)
		}
		for i, want := range []struct {
			tile  uint64
			fused int
		}{{1 << 20, 8}, {2 << 20, 8}, {2 << 20, 9}} {
			p := plans[i]
			if p.Options.Prefix.TileBytes != want.tile || p.Options.Full.TileBytes != want.tile || p.Options.Prefix.FuseLevels != want.fused || p.Options.Full.FuseLevels != want.fused {
				t.Fatal("unexpected schedule order")
			}
		}
		execution = append(execution, map[string]any{"backend": backend, "plans": plans[:3]})
		for _, s := range []int{16, 17, 18} {
			shape := streamingFixture(s)
			large, _, err := canonicalScalingCodeHeader(s, 5, shape.K, shape.N)
			if err != nil {
				t.Fatal(err)
			}
			for _, gib := range []uint64{2, 4, 8, 16} {
				v := o
				v.HostBufferLimit, v.BackendHostReserve = gib<<30, 32<<20
				v.Output = StreamingOutputOptions{RecordPacking: "byte", Mode: "bucket", BucketBits: 12, TagBytes: 4 << 20, BucketBytes: 256 << 10, ChunkBytes: 65536}
				v.Prefix = StreamingTileOptions{TileBytes: 64 << 20, TransposeEdge: 2048, TaylorReads: "coalesced"}
				v.Full = v.Prefix
				base, err := PlanStreamingClient(large, v)
				if err != nil {
					t.Fatal(err)
				}
				v = base.Options
				v.Prefix.FuseLevels = bits.Len64(base.internal.Prefix.TileWords/base.internal.Prefix.Columns) - 1
				v.Full.FuseLevels = bits.Len64(base.internal.Full.TileWords/base.internal.Full.Columns) - 1
				choices, err := PlanStreamingClientMemory(large, v)
				if err != nil {
					t.Fatal(err)
				}
				catalogue = append(catalogue, map[string]any{"s": s, "backend": backend, "host_budget_GiB": gib, "plans": choices, "scope": "Synthetic canonical shape/header only;no artifact verification,payload allocation or runtime measurement"})
			}
		}
	}
	for name, value := range map[string]any{"memory-plans.json": execution, "memory-catalogue.json": catalogue} {
		raw, err := json.MarshalIndent(value, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(out, name), append(raw, '\n'), 0600); err != nil {
			t.Fatal(err)
		}
	}
}
