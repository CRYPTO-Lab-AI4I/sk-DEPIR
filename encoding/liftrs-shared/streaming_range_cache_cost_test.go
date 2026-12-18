package liftrs

import (
	"errors"
	"testing"
)

func TestStreamingRangeSerializedCacheModel(t *testing.T) {
	code, message, _ := rangeClientFixture(t, 4)
	config := rangeSelectionFixture(t, code, message, "cpu", "", 384)
	// Reuse a known no-cache admitted plan;all unknown scheduling stays exact.
	options := config.Variants[0]
	options.ResidentScope = ""
	options.ResidentFormat = ""
	options.Full.ResidentBytes = 0
	options.HostBufferLimit = 32 << 20
	plan, e := PlanStreamingRangeClient(code, message, options)
	if e != nil {
		t.Fatal(e)
	}
	c := config.Model.Cases[0]
	c.Header = code.header
	c.Options = options
	c.CodeChunkBytes = plan.CodeChunkBytes
	c.MessageChunkBytes = plan.MessageChunkBytes
	c.LocalSeconds = 100
	c.SerializedCache = &StreamingSerializedCacheCost{TileFileReadSecondsPerValue: .01, ShuffleFileReadSecondsPerValue: .02, CachedReadSecondsPerValue: .001, PrepareBytesPerSecond: 100, FlushBytesPerSecond: 100, GainTransfer: .5, Provenance: "explicit synthetic arithmetic check", Uncertainty: "not measured throughput"}
	config.Model.Cases = []StreamingRangeRuntimeCase{c}
	estimate, e := config.Model.Estimator(config.Environment)
	if e != nil {
		t.Fatal(e)
	}
	base, e := estimate(plan)
	if e != nil {
		t.Fatal(e)
	}
	options.ResidentScope = "pipeline"
	options.ResidentFormat = "serialized"
	options.Full.ResidentBytes = 100
	cached, e := PlanStreamingRangeClient(code, message, options)
	if e != nil {
		t.Fatal(e)
	}
	value, e := estimate(cached)
	if e != nil {
		t.Fatal(e)
	}
	want := base.Seconds + c.SerializedCache.adjustment(cached.Numerical)
	if value.Seconds != want {
		t.Fatal("cache accounting", value.Seconds, want)
	}
	// Caller edits cannot alter the compiled cache cost snapshot.
	c.SerializedCache.GainTransfer = 0
	again, e := estimate(cached)
	if e != nil || again != value {
		t.Fatal("mutable cache model", e)
	}
	options.ResidentFormat = "native"
	native, e := PlanStreamingRangeClient(code, message, options)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = estimate(native); !errors.Is(e, ErrStreamingRuntimeUncalibrated) {
		t.Fatal("native cache borrowed serialized price", e)
	}
	options.ResidentFormat = "serialized"
	options.Full.TransposeReaders = 4
	unknown, e := PlanStreamingRangeClient(code, message, options)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = estimate(unknown); !errors.Is(e, ErrStreamingRuntimeUncalibrated) {
		t.Fatal("unknown reader schedule priced", e)
	}
}

func TestStreamingSerializedCacheReadLedger(t *testing.T) {
	// N64,K9 gives prefix32. Cache8 values covers only the left prefix operand:
	// tile reads4*8+4*8=64;shuffle reads4*8=32.40 bytes of cache cost preparation/flush.
	model := StreamingSerializedCacheCost{TileFileReadSecondsPerValue: 2, ShuffleFileReadSecondsPerValue: 3, CachedReadSecondsPerValue: 1, PrepareBytesPerSecond: 8, FlushBytesPerSecond: 8, GainTransfer: .5}
	plan := StreamingClientPlan{Header: ScalingCodeHeader{N: 64, K: 9, Spec: Spec{FieldDegree: 17}}, ResidentPoolBytes: 40}
	// Five-byte serialized values:prepare+flush10 seconds,read saving64 seconds.
	if got := model.adjustment(plan); got != -54 {
		t.Fatal("prefix coverage/flush", got)
	}
	model.CachedReadSecondsPerValue = 4
	if got := model.adjustment(plan); got <= 0 {
		t.Fatal("cached read regression filtered out", got)
	}
}
