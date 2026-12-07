package liftrs

import (
	"reflect"
	"testing"
)

func streamingFixture(s int) ScalingCodeHeader {
	counts := map[int]uint64{16: 918672421, 17: 3876566203, 18: 16300262095}
	width := uint8(4)
	if s > 16 {
		width = 8
	}
	return ScalingCodeHeader{Spec: Spec{s, 2, 5}, K: counts[s], N: uint64(1) << uint(2*s), ExtensionBytes: width}
}

func streamingOptions(backend string) StreamingPlanOptions {
	o := StreamingPlanOptions{Backend: backend, Workers: 8, TileBytes: 64 << 20, HostBufferLimit: 4 << 30}
	if backend == "cuda" {
		o.DeviceMemoryLimit, o.DeviceReserve = 512<<20, 64<<20
	}
	return o
}

func TestStreamingPlanCardinalitiesAndBackendBudget(t *testing.T) {
	for _, tc := range []struct {
		s          int
		work, pack uint64
	}{{16, 64 << 30, 8 << 30}, {17, 256 << 30, 34 << 30}, {18, 1024 << 30, 144 << 30}} {
		h := streamingFixture(tc.s)
		cpu, err := PlanStreamingEncoding(h, streamingOptions("cpu"))
		if err != nil {
			t.Fatal(err)
		}
		gpu, err := PlanStreamingEncoding(h, streamingOptions("cuda"))
		if err != nil {
			t.Fatal(err)
		}
		if cpu.TotalWorkspaceBytes != tc.work || cpu.OutputBytes != tc.pack ||
			gpu.TotalWorkspaceBytes != tc.work || gpu.OutputBytes != tc.pack || !reflect.DeepEqual(cpu.Transforms, gpu.Transforms) {
			t.Fatalf("s%d: incompatible backend storage/schedules", tc.s)
		}
		if gpu.HostBufferBytes != cpu.HostBufferBytes+gpu.PinnedHostBytes || gpu.PinnedHostBytes != 128<<20 ||
			gpu.DeviceBufferBytes != 256<<20 || cpu.DeviceBufferBytes != 0 {
			t.Fatal("pinned staging/device ledger")
		}
		if cpu.Transforms[3].AvailableRowWorkers != 8 || cpu.Transforms[3].AvailableColumnWorkers != 8 {
			t.Fatalf("s%d: tile silently starves configured workers", tc.s)
		}
		if cpu.Transforms[0].Elements != h.N/2 || !cpu.Transforms[2].Inverse || !cpu.Transforms[4].Inverse {
			t.Fatal("prefix/full transform shape")
		}
	}
}

func TestStreamingPlanExposesSmallBatchStarvation(t *testing.T) {
	h := streamingFixture(16)
	o := streamingOptions("cpu")
	o.Workers, o.TileBytes = 16, 65536*4
	p, err := PlanStreamingEncoding(h, o)
	if err != nil {
		t.Fatal(err)
	}
	if p.Transforms[3].AvailableRowWorkers != 1 || p.Transforms[3].AvailableColumnWorkers != 1 {
		t.Fatal("old disk tile must expose one-vector batches")
	}
	o.TileBytes = 64 << 20
	p, err = PlanStreamingEncoding(h, o)
	if err != nil || p.Transforms[3].AvailableRowWorkers != 16 || p.Transforms[3].RowVectorsPerBatch != 256 {
		t.Fatal("larger tile must expose, not promise, parallel capacity", err)
	}
}

func TestStreamingPlanRejectsInvalidOrInsufficientCaps(t *testing.T) {
	h := streamingFixture(18)
	cases := map[string]func(*ScalingCodeHeader, *StreamingPlanOptions){
		"backend":      func(_ *ScalingCodeHeader, o *StreamingPlanOptions) { o.Backend = "metal" },
		"workers":      func(_ *ScalingCodeHeader, o *StreamingPlanOptions) { o.Workers = 0 },
		"too many":     func(_ *ScalingCodeHeader, o *StreamingPlanOptions) { o.Workers = 65 },
		"tile width":   func(_ *ScalingCodeHeader, o *StreamingPlanOptions) { o.TileBytes++ },
		"short vector": func(_ *ScalingCodeHeader, o *StreamingPlanOptions) { o.TileBytes = 64 },
		"host cap":     func(_ *ScalingCodeHeader, o *StreamingPlanOptions) { o.HostBufferLimit = 1 },
		"pinned cap":   func(_ *ScalingCodeHeader, o *StreamingPlanOptions) { o.HostBufferLimit = 4*(64<<20) + 2*65536 },
		"device cap": func(_ *ScalingCodeHeader, o *StreamingPlanOptions) {
			o.DeviceMemoryLimit = 4*(64<<20) + o.DeviceReserve - 1
		},
		"no reserve":    func(_ *ScalingCodeHeader, o *StreamingPlanOptions) { o.DeviceReserve = 0 },
		"reserve > cap": func(_ *ScalingCodeHeader, o *StreamingPlanOptions) { o.DeviceReserve = ^uint64(0) },
		"field width":   func(h *ScalingCodeHeader, _ *StreamingPlanOptions) { h.ExtensionBytes = 4 },
		"field bound":   func(h *ScalingCodeHeader, _ *StreamingPlanOptions) { h.Spec.FieldDegree = 100 },
		"dimension":     func(h *ScalingCodeHeader, _ *StreamingPlanOptions) { h.Spec.Dimension = 3 },
		"zero K":        func(h *ScalingCodeHeader, _ *StreamingPlanOptions) { h.K = 0 },
		"prefix":        func(h *ScalingCodeHeader, _ *StreamingPlanOptions) { h.K = h.N / 2 },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			h, o := h, streamingOptions("cuda")
			change(&h, &o)
			p, err := PlanStreamingEncoding(h, o)
			if err == nil || p != (StreamingEncodingPlan{}) {
				t.Fatal("invalid plan must fail without a usable partial resource plan")
			}
		})
	}
	o := streamingOptions("cuda")
	p, err := PlanStreamingEncoding(h, o)
	if err != nil {
		t.Fatal(err)
	}
	o.HostBufferLimit, o.DeviceMemoryLimit = p.HostBufferBytes, p.DeviceBufferBytes+p.DeviceReserve
	if _, err = PlanStreamingEncoding(h, o); err != nil {
		t.Fatal("exact admitted limits should fit", err)
	}
	o.Backend = "cpu"
	if _, err = PlanStreamingEncoding(h, o); err == nil {
		t.Fatal("CPU plan silently ignored device options")
	}
}

func TestStreamingPlanConstantPrefixAndNoPayloadAllocation(t *testing.T) {
	h := streamingFixture(18)
	h.K = 1
	p, err := PlanStreamingEncoding(h, streamingOptions("cpu"))
	if err != nil || p.PrefixElements != 1 || p.Transforms[0].AvailableRowWorkers != 0 {
		t.Fatal("constant prefix is a no-op transform", err)
	}
	o := streamingOptions("cuda")
	var plan StreamingEncodingPlan
	if allocations := testing.AllocsPerRun(10, func() {
		plan, err = PlanStreamingEncoding(h, o)
	}); allocations != 0 || err != nil || plan.TotalWorkspaceBytes != 1024<<30 {
		t.Fatal("planning allocated payload/initialized a backend", allocations, err)
	}
}

func TestStreamingPlanNarrowVectorScratch(t *testing.T) {
	h := streamingFixture(16)
	o := streamingOptions("cpu")
	o.TileBytes = 65536 * 4
	p, err := PlanStreamingEncoding(h, o)
	if err != nil {
		t.Fatal(err)
	}
	if p.CPUVectorScratchBytes != 65536*8 || p.HostBufferBytes != 5*o.TileBytes+2*65536 {
		t.Fatal("narrow storage must account for wide worker scratch", p)
	}
	o.HostBufferLimit = 4*o.TileBytes + 2*65536
	if _, err = PlanStreamingEncoding(h, o); err == nil {
		t.Fatal("insufficient scratch/liveness cap accepted")
	}
}

func TestStreamingPlanPrefixWorkerScratch(t *testing.T) {
	o := streamingOptions("cpu")
	o.Workers = 3
	o.TileBytes = 3 * 32768 * 4
	p, err := PlanStreamingEncoding(streamingFixture(16), o)
	if err != nil {
		t.Fatal(err)
	}
	if p.CPUVectorScratchBytes != 3*32768*8 {
		t.Fatal("short prefix axis scratch underestimated", p.CPUVectorScratchBytes)
	}
	o.HostBufferLimit = p.HostBufferBytes - 1
	if _, err = PlanStreamingEncoding(streamingFixture(16), o); err == nil {
		t.Fatal("prefix scratch cap accepted")
	}
}
