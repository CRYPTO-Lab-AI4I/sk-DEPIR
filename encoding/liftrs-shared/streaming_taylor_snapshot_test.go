package liftrs

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestStreamingTaylorSnapshotPlan(t *testing.T) {
	for _, backend := range []string{"cpu", "cuda"} {
		h := streamingFixture(17)
		h.Version = 3
		scalingCodeLayout(&h)
		o := smallPublicClientOptions(backend, "/trusted/plugin.so")
		o.Prefix.TileBytes = 64 << 20
		o.Full.TileBytes = 64 << 20
		o.HostBufferLimit = 4 << 30
		o.Output = StreamingOutputOptions{Mode: "bucket", BucketBits: 8, TagBytes: 64 << 20, BucketBytes: 64 << 10, ChunkBytes: 64 << 10}
		o.Prefix.TaylorReads = "coalesced"
		o.Full.TaylorReads = "coalesced"
		baseline, e := PlanStreamingClient(h, o)
		if e != nil {
			t.Fatal(e)
		}
		o.Prefix.TaylorSnapshot = "union"
		o.Full.TaylorSnapshot = "union"
		plan, e := PlanStreamingClient(h, o)
		if e != nil {
			t.Fatal(e)
		}
		if plan.EncodingHostBytes != baseline.EncodingHostBytes || plan.DeviceBytes != baseline.DeviceBytes || plan.LocalFileBytes != baseline.LocalFileBytes || plan.internal.Prefix.Options.TaylorSnapshot != "union" || plan.internal.Full.Options.TaylorSnapshot != "union" {
			t.Fatal("union option/admission", backend)
		}
		o.Prefix.TaylorReads = "packed"
		if _, e = PlanStreamingClient(h, o); e == nil {
			t.Fatal("union without coalesced geometry")
		}
		o.Prefix.TaylorReads = "coalesced"
		o.Prefix.TaylorSnapshot = "invalid"
		if _, e = PlanStreamingClient(h, o); e == nil {
			t.Fatal("unknown snapshot mode")
		}
	}
}

func TestStreamingRangeTaylorSnapshotCostKey(t *testing.T) {
	for _, backend := range []string{"cpu", "cuda"} {
		model, plan := rangeRuntimeFixture(t, backend)
		model.Cases[0].Options.Prefix.TaylorReads = "coalesced"
		code, input, _ := rangeClientFixture(t, 4)
		var e error
		plan, e = PlanStreamingRangeClient(code, input, model.Cases[0].Options)
		if e != nil {
			t.Fatal(e)
		}
		model.Cases[0].Options.Prefix.TaylorSnapshot = "union"
		estimate, e := model.Estimator(model.Environment)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = estimate(plan); !errors.Is(e, ErrStreamingRuntimeUncalibrated) {
			t.Fatal("packed forecast priced union", backend, e)
		}
	}
}

func TestStreamingTransformTaylorSnapshotCostKey(t *testing.T) {
	for _, backend := range []string{"cpu", "cuda"} {
		model := transformCalibrationFixture(backend)
		estimate, e := model.Estimator(model.Environment)
		if e != nil {
			t.Fatal(e)
		}
		shape := model.Shape
		shape.Tile.TaylorSnapshot = "union"
		if _, e = estimate(shape, 0, false); !errors.Is(e, ErrStreamingRuntimeUncalibrated) {
			t.Fatal("packed transform forecast priced union", e)
		}
	}
}

func TestStreamingTaylorSnapshotMissingBackend(t *testing.T) {
	p, e := newFileFFTPlan(fileFFTOptions{Elements: 256, Width: 4, TileBytes: 1024, TransposeEdge: 8, HostLimit: 1 << 20, InPlace: true, TaylorReads: "coalesced", TaylorSnapshot: "union"})
	if e != nil {
		t.Fatal(e)
	}
	file, e := os.Create(filepath.Join(t.TempDir(), "work"))
	if e != nil {
		t.Fatal(e)
	}
	defer file.Close()
	original := make([]byte, 1024)
	for j := range original {
		original[j] = byte(j)
	}
	if _, e = file.Write(original); e != nil {
		t.Fatal(e)
	}
	region, e := newFileRegion(file, 0, 1024)
	if e != nil {
		t.Fatal(e)
	}
	calls := 0
	backend := fileFFTBackend[uint32]{Degrees: func(int) ([]uint64, error) { calls++; return nil, nil }, Vectors: func([]uint32, bool, bool, uint64, uint64) error { calls++; return nil }, Window: func([]uint32, int, bool, uint64, uint64, uint64) error { calls++; return nil }}
	if _, e = applyFileFFTRegions(p, region, region, false, backend, nil); e == nil || calls != 0 {
		t.Fatal("missing union callback reached execution", e, calls)
	}
	got := make([]byte, 1024)
	if _, e = file.ReadAt(got, 0); e != nil || !slices.Equal(got, original) {
		t.Fatal("missing union backend mutated private file", e)
	}
}

func TestStreamingTaylorSnapshotOneUse(t *testing.T) {
	p := rankTaylorPlan{Operation: 1, Domain: 64, Columns: 8, Capacity: 32, Ranks: 1, Degrees: []uint64{1, 2}}
	ticket := taylorTicket{First: 2, Count: 4}
	data := make(transposeMemory, 64*4)
	stats := fileFFTStats{}
	store := fileWordStore[uint32]{file: data, raw: make([]byte, 128), width: 4, stats: &stats}
	calls := 0
	adapter := fileTaylorStorage[uint32]{union: true, store: &store, apply: func([]uint32, int, bool, uint64, uint64, uint64) error { calls++; return nil }}
	snapshot := make([]uint32, 32)
	if e := adapter.Apply(p, ticket, 2, snapshot); e == nil || calls != 0 {
		t.Fatal("union update accepted without snapshot")
	}
	if e := adapter.Snapshot(p, ticket, 0, 8, snapshot); e != nil {
		t.Fatal(e)
	}
	if e := adapter.Apply(p, ticket, 2, snapshot); e != nil || calls != 1 {
		t.Fatal("union update", e)
	}
	if e := adapter.Apply(p, ticket, 2, snapshot); e == nil || calls != 1 {
		t.Fatal("union snapshot replayed")
	}
}
