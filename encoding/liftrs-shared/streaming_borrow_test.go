package liftrs

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestStreamingNativeBorrow(t *testing.T) {
	checkNativeBorrow[uint32](t, 20)
	checkNativeBorrow[uint64](t, 36)
}

func checkNativeBorrow[Word transposeWord](t *testing.T, bits int) {
	t.Helper()
	width := nativeWordWidth[Word]()
	stored := uint64((bits + 7) / 8)
	file, err := os.Create(filepath.Join(t.TempDir(), "work"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err = file.Truncate(int64(16 * stored)); err != nil {
		t.Fatal(err)
	}
	c, err := newNativeWorkspace(file, 16*stored, 8*width, width, bits, 4)
	if err != nil {
		t.Fatal(err)
	}
	c.borrow = true
	r, err := newFieldRegion(file, 0, 16*width, bits)
	if err != nil {
		t.Fatal(err)
	}
	r.native = c
	stats := fileFFTStats{}
	store := fileWordStore[Word]{file: r, raw: make([]byte, 16*width), width: width, stats: &stats}
	values := make([]Word, 16)
	for j := range values {
		values[j] = Word(j + 1)
	}
	if err = store.Write(0, values); err != nil {
		t.Fatal(err)
	}
	staging := []Word{999, 999, 999, 999}
	// Entire cached tile is borrowed, rather than overwriting caller staging.
	if err = store.update(2, staging, func(data []Word) error {
		for j := range data {
			data[j] ^= 3
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(staging, []Word{999, 999, 999, 999}) {
		t.Fatal("borrow copied into staging")
	}
	for j := 2; j < 6; j++ {
		values[j] ^= 3
	}
	if got := c.snapshot(); got.BorrowedCalls != 1 || got.BorrowedValues != 4 {
		t.Fatal(got)
	}
	// A cache-crossing tile must use the checked staged fallback in its entirety.
	if err = store.update(6, staging, func(data []Word) error {
		for j := range data {
			data[j] ^= 7
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for j := 6; j < 10; j++ {
		values[j] ^= 7
	}
	if c.snapshot().BorrowedCalls != 1 {
		t.Fatal("partial cache tile borrowed")
	}
	// Disjoint operand views must translate region-relative offsets exactly once.
	view := r
	view.offset = 3 * stored
	view.bytes = 4 * width
	store.file = view
	if err = store.update(0, staging, func(data []Word) error { data[0] ^= 1; return nil }); err != nil {
		t.Fatal(err)
	}
	values[3] ^= 1
	store.file = r
	if err = c.finish(nil, nil); err != nil {
		t.Fatal(err)
	}
	r.native = nil
	got := make([]Word, 16)
	if err = storeReadRegion(r, got, width); err != nil || !reflect.DeepEqual(got, values) {
		t.Fatal("flushed borrowed result", err, got)
	}
	// Synchronous numerical errors propagate and retain diagnostic dirty state.
	failure := errors.New("kernel failure")
	if err = store.update(0, staging, func(data []Word) error { data[0] ^= 1; return failure }); !errors.Is(err, failure) || !c.dirty {
		t.Fatal("kernel error/dirty", err)
	}
	if err = store.update(0, staging, func(data []Word) error { data[0] = Word(uint64(1) << uint(bits)); return nil }); err == nil {
		t.Fatal("invalid borrowed kernel output accepted")
	}
	if err = store.update(0, staging, nil); err == nil {
		t.Fatal("nil callback")
	}
	if err = store.update(^uint64(0), staging, func([]Word) error { return nil }); err == nil {
		t.Fatal("overflow")
	}
}

func TestStreamingNativeBorrowAdmission(t *testing.T) {
	_, raw, _, _ := coefficientFileFixture(t, 4)
	h, err := ReadScalingCodeHeader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	for _, backend := range []string{"cpu", "cuda"} {
		o := smallPublicClientOptions(backend, "/trusted/plugin.so")
		o.DiskMode = "reuse"
		o.ResidentScope = "pipeline"
		o.ResidentFormat = "native"
		o.Full.ResidentBytes = 512
		base, err := PlanStreamingClient(h, o)
		if err != nil {
			t.Fatal(err)
		}
		o.ResidentBorrow = true
		borrowed, err := PlanStreamingClient(h, o)
		if err != nil {
			t.Fatal(err)
		}
		if borrowed.EncodingHostBytes != base.EncodingHostBytes || borrowed.LocalFileBytes != base.LocalFileBytes || borrowed.ResidentPoolBytes != base.ResidentPoolBytes || borrowed.DeviceBytes != base.DeviceBytes {
			t.Fatal("borrowing changed resource admission")
		}
		o.ResidentFormat = "serialized"
		if _, err = PlanStreamingClient(h, o); err == nil {
			t.Fatal("borrow serialized bytes")
		}
	}
}
