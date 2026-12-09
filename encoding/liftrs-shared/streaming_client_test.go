package liftrs

import "testing"

func clientFixtureOptions(h ScalingCodeHeader, backend string) fileClientOptions {
	o := fileClientOptions{Backend: backend, Workers: 4, HostLimit: 4 << 30, BackendHostReserve: 128 << 20}
	// Large dry-run shape: no arrays/files/backend are allocated by the planner.
	base, _ := PlanStreamingEncoding(h, streamingOptions("cpu"))
	o.Prefix = fileFFTOptions{Elements: base.PrefixElements, Width: uint64(h.ExtensionBytes), TileBytes: 64 << 20, TransposeEdge: 256, HostLimit: 4 << 30, FuseLevels: 3, TaylorReads: "packed"}
	o.Full = o.Prefix
	o.Full.Elements = h.N
	o.Output = fileOutputOptions{Mode: "bucket", BucketBits: 8, TagBytes: 64 << 20, BucketBytes: 64 << 10, ChunkBytes: 64 << 10, HostLimit: 4 << 30}
	if backend == "cuda" {
		o.DeviceLimit = 512 << 20
		o.DeviceReserve = 64 << 20
	}
	return o
}
func TestStreamingClientPlan(t *testing.T) {
	for _, s := range []int{16, 17, 18} {
		h := streamingFixture(s)
		h.Version = 2
		if s > 16 {
			h.Version = 3
		}
		scalingCodeLayout(&h)
		for _, backend := range []string{"cpu", "cuda"} {
			o := clientFixtureOptions(h, backend)
			p, err := newFileClientPlan(h, o)
			if err != nil {
				t.Fatal(s, backend, err)
			}
			if p.WorkspaceBytes != 16*h.N || p.PackedOutputBytes != h.N*uint64(s)/8 || p.PackedInputBytes != (h.K*uint64(s)+7)/8 || p.CPUVectorScratchBytes == 0 || p.HostPayloadBytes > o.HostLimit {
				t.Fatal(p)
			}
			if p.LocalFileBytes != p.WorkspaceBytes+p.PackedInputBytes+p.PackedOutputBytes+h.Bytes {
				t.Fatal("disk inventory")
			}
			for _, bad := range []fileClientOptions{func() fileClientOptions { b := o; b.Backend = "auto"; return b }(), func() fileClientOptions {
				b := o
				b.HostLimit = p.HostPayloadBytes - 1
				b.Prefix.HostLimit = b.HostLimit
				b.Full.HostLimit = b.HostLimit
				b.Output.HostLimit = b.HostLimit
				return b
			}(), func() fileClientOptions { b := o; b.BackendHostReserve = ^uint64(0); return b }(), func() fileClientOptions { b := o; b.Prefix.Elements = h.N; return b }()} {
				if _, err = newFileClientPlan(h, bad); err == nil {
					t.Fatal("invalid combined admission", s, backend)
				}
			}
			if backend == "cuda" {
				o.DeviceLimit = p.DevicePayloadBytes - 1
				if _, err = newFileClientPlan(h, o); err == nil {
					t.Fatal("dual-owner cap")
				}
			}
		}
	}
}

func TestStreamingDiskReuseCapacity(t *testing.T) {
	for _, s := range []int{16, 17, 18} {
		h := streamingFixture(s)
		h.Version = 2
		if s > 16 {
			h.Version = 3
		}
		scalingCodeLayout(&h)
		o := clientFixtureOptions(h, "cpu")
		o.DiskMode = "reuse"
		o.Prefix.InPlace = true
		o.Full.InPlace = true
		o.Output.Consume = true
		p, e := newFileClientPlan(h, o)
		if e != nil || p.WorkspaceBytes != 8*h.N || p.HostPayloadBytes > o.HostLimit {
			t.Fatal(s, p, e)
		}
		bad := o
		bad.Output.Consume = false
		if _, e = newFileClientPlan(h, bad); e == nil {
			t.Fatal("partial reuse mode accepted")
		}
		bad = o
		bad.Output.HostLimit = p.Output.HostPayloadBytes - 1
		if _, e = newFileClientPlan(h, bad); e == nil {
			t.Fatal("index/queue cap ignored")
		}
	}
}
