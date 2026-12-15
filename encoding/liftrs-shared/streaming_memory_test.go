package liftrs

import (
	"bytes"
	"reflect"
	"testing"
)

func TestStreamingMemoryPlans(t *testing.T) {
	for _, s := range []int{16, 17, 18} {
		h := streamingFixture(s)
		h.Version = 2
		if s > 16 {
			h.Version = 3
		}
		scalingCodeLayout(&h)
		for _, backend := range []string{"cpu", "cuda"} {
			o := smallPublicClientOptions(backend, "/trusted/plugin.so")
			o.Prefix.TileBytes, o.Full.TileBytes = 64<<20, 64<<20
			o.Prefix.FuseLevels, o.Full.FuseLevels = 2, 2
			o.Prefix.VectorWords, o.Full.VectorWords = 1<<20, 1<<20
			o.Prefix.TaylorReads, o.Full.TaylorReads = "coalesced", "coalesced"
			o.DiskMode, o.FieldPacking, o.Output.RecordPacking = "reuse", "byte", "byte"
			o.HostBufferLimit = 4 << 30
			o.Output = StreamingOutputOptions{RecordPacking: "byte", Mode: "bucket", BucketBits: 12, TagBytes: 4 << 20, BucketBytes: 256 << 10, ChunkBytes: 64 << 10}
			before := o
			base, err := PlanStreamingClient(h, o)
			if err != nil {
				t.Fatal(err)
			}
			plans, err := PlanStreamingClientMemory(h, o)
			if err != nil || len(plans) == 0 || !reflect.DeepEqual(plans[0], base) || o != before {
				t.Fatal("baseline or caller changed", s, backend, err)
			}
			if backend == "cpu" && len(plans) < 3 {
				t.Fatal("larger host candidates absent")
			}
			if backend == "cuda" {
				if len(plans) < 3 {
					t.Fatal("independent phase growth absent")
				}
				for _, candidate := range plans[1:] {
					if candidate.Options.Prefix.TileBytes > 64<<20 && candidate.Options.Full.TileBytes > 64<<20 {
						t.Fatal("joint growth exceeded device cap")
					}
				}
			}
			if backend == "cuda" {
				largerDevice := o
				largerDevice.DeviceMemoryLimit = 2 << 30
				expanded, err := PlanStreamingClientMemory(h, largerDevice)
				if err != nil || len(expanded) < 3 || expanded[len(expanded)-1].DeviceBytes > largerDevice.DeviceMemoryLimit {
					t.Fatal("explicit GPU budget not respected", err)
				}
			}
			for _, p := range plans {
				again, err := PlanStreamingClient(h, p.Options)
				if err != nil || !reflect.DeepEqual(again, p) {
					t.Fatal("not a normal executor plan", err)
				}
				if p.EncodingHostBytes+p.ManagedHostReserveBytes > o.HostBufferLimit || p.DeviceBytes > o.DeviceMemoryLimit || p.WorkspaceBytes != base.WorkspaceBytes {
					t.Fatal("memory/storage accounting")
				}
				unchanged := p.Options
				unchanged.Prefix.TileBytes, unchanged.Full.TileBytes = o.Prefix.TileBytes, o.Full.TileBytes
				unchanged.Prefix.FuseLevels, unchanged.Full.FuseLevels = o.Prefix.FuseLevels, o.Full.FuseLevels
				unchanged.Prefix.ResidentBytes, unchanged.Full.ResidentBytes = o.Prefix.ResidentBytes, o.Full.ResidentBytes
				if unchanged != base.Options {
					t.Fatal("unrelated tuning or worker count changed")
				}
			}
			tight := o
			tight.HostBufferLimit = base.EncodingHostBytes + base.ManagedHostReserveBytes
			limited, err := PlanStreamingClientMemory(h, tight)
			if err != nil || len(limited) == 0 {
				t.Fatal("exact host cap", err)
			}
			for _, candidate := range limited {
				if candidate.EncodingHostBytes+candidate.ManagedHostReserveBytes > tight.HostBufferLimit {
					t.Fatal("exact cap exceeded")
				}
			}
			tight.HostBufferLimit--
			if _, err := PlanStreamingClientMemory(h, tight); err == nil {
				t.Fatal("invalid baseline accepted")
			}
		}
	}
}

func TestStreamingMemoryPlansSaturate(t *testing.T) {
	_, raw, _, _ := coefficientFileFixture(t, 4)
	h, err := ReadScalingCodeHeader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	o := smallPublicClientOptions("cpu", "")
	o.Prefix.TileBytes, o.Full.TileBytes = 64, 64
	o.Prefix.FuseLevels, o.Full.FuseLevels = 0, 0
	o.Prefix.TransposeEdge, o.Full.TransposeEdge = 2, 2
	plans, err := PlanStreamingClientMemory(h, o)
	if err != nil {
		t.Fatal(err)
	}
	last := plans[len(plans)-1]
	if last.internal.Prefix.TileWords != last.internal.Prefix.Options.Elements || last.internal.Full.TileWords != h.N {
		t.Fatal("domain saturation")
	}
	for _, p := range plans {
		if p.Options.Prefix.FuseLevels != 0 || p.Options.Full.FuseLevels != 0 {
			t.Fatal("disabled block path enabled")
		}
	}
}

// Extra RAM can retain data without growing tiles, workers or GPU owners. The
// last same-geometry choice must use all admitted capacity, not a rounded tier.
func TestStreamingMemoryRetentionPlans(t *testing.T) {
	h := streamingFixture(18)
	h.Version = 3
	scalingCodeLayout(&h)
	for _, backend := range []string{"cpu", "cuda"} {
		o := smallPublicClientOptions(backend, "/trusted/plugin.so")
		o.Prefix.TileBytes, o.Full.TileBytes = 64<<20, 64<<20
		o.Prefix.FuseLevels, o.Full.FuseLevels = 2, 2
		o.DiskMode, o.FieldPacking = "reuse", "byte"
		o.Output = StreamingOutputOptions{RecordPacking: "byte", Mode: "bucket", BucketBits: 12, TagBytes: 4 << 20, BucketBytes: 256 << 10, ChunkBytes: 64 << 10}
		o.HostBufferLimit = 2 << 30
		base, err := PlanStreamingClient(h, o)
		if err != nil {
			t.Fatal(err)
		}
		o.HostBufferLimit = base.EncodingHostBytes + base.ManagedHostReserveBytes + 12345
		plans, err := PlanStreamingClientMemory(h, o)
		if err != nil {
			t.Fatal(err)
		}
		var largest StreamingClientPlan
		count := 0
		seen := map[StreamingClientOptions]bool{}
		for _, p := range plans {
			if seen[p.Options] {
				t.Fatal("duplicate plan")
			}
			seen[p.Options] = true
			if p.Options.Prefix.TileBytes != o.Prefix.TileBytes || p.Options.Full.TileBytes != o.Full.TileBytes || p.Options.Prefix.FuseLevels != o.Prefix.FuseLevels || p.Options.Full.FuseLevels != o.Full.FuseLevels {
				continue
			}
			if p.Options.Full.ResidentBytes > largest.Options.Full.ResidentBytes || p.Options.Full.ResidentBytes == largest.Options.Full.ResidentBytes && p.Options.Prefix.ResidentBytes > largest.Options.Prefix.ResidentBytes {
				largest = p
			}
			if p.Options.Full.ResidentBytes > 0 {
				count++
			}
		}
		if count != 12 || largest.Options.Full.ResidentBytes == 0 || largest.DeviceBytes != base.DeviceBytes || largest.WorkspaceBytes != base.WorkspaceBytes {
			t.Fatal("retention family", backend, count)
		}
		for _, prefix := range []bool{true, false} {
			tooLarge := largest.Options
			if prefix {
				tooLarge.Prefix.ResidentBytes++
			} else {
				tooLarge.Full.ResidentBytes++
			}
			if _, err := PlanStreamingClient(h, tooLarge); err == nil {
				t.Fatal("maximum did not saturate host budget", backend, prefix)
			}
		}
	}
}
