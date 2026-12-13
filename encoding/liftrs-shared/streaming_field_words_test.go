package liftrs

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestStreamingFieldWordsIO(t *testing.T) {
	for _, bits := range []int{34, 36, 38, 40} {
		limit := uint64(1) << uint(bits)
		values := make([]uint64, 32)
		for j := range values {
			values[j] = uint64(j) * 0x9e3779b97f4a7c15 & (limit - 1)
		}
		values[0] = limit - 1
		scalar := func(words []uint64) []byte {
			raw := make([]byte, 5*len(words))
			for j, v := range words {
				for k := 0; k < 5; k++ {
					raw[5*j+k] = byte(v >> uint(8*k))
				}
			}
			return raw
		}
		guard := bytes.Repeat([]byte{231}, 17)
		contents := append(append(append([]byte{}, guard...), scalar(values)...), guard...)
		path := filepath.Join(t.TempDir(), "fields")
		if err := os.WriteFile(path, contents, 0600); err != nil {
			t.Fatal(err)
		}
		file, err := os.OpenFile(path, os.O_RDWR, 0600)
		if err != nil {
			t.Fatal(err)
		}
		region, err := newFieldRegion(file, 17, uint64(len(values)*8), bits)
		if err != nil {
			file.Close()
			t.Fatal(err)
		}
		stats := fileFFTStats{}
		store := fileWordStore[uint64]{file: region, raw: make([]byte, len(values)*8), width: 8, stats: &stats}
		got := make([]uint64, 17)
		if err = store.Read(3, got); err != nil || !slices.Equal(got, values[3:20]) {
			t.Fatal("typed read", bits, err)
		}
		if stats.ReadCalls != 1 || stats.ReadBytes != 85 {
			t.Fatal("serialized read counters", stats)
		}
		update := []uint64{0, limit - 1, 17, 31}
		if err = store.Write(7, update); err != nil {
			t.Fatal("typed write", bits, err)
		}
		if stats.WriteCalls != 1 || stats.WriteBytes != 20 {
			t.Fatal("serialized write counters", stats)
		}
		copy(values[7:], update)
		want := append(append(append([]byte{}, guard...), scalar(values)...), guard...)
		after, _ := os.ReadFile(path)
		if !bytes.Equal(after, want) {
			t.Fatal("slot offset/sibling guard", bits)
		}
		// Invalid final values must not write even the earlier valid values.
		if err = store.Write(0, []uint64{1, limit}); err == nil {
			t.Fatal("overflow admitted", bits)
		}
		after, _ = os.ReadFile(path)
		if !bytes.Equal(after, want) || stats.WriteBytes != 20 {
			t.Fatal("invalid write mutated backing/counters", bits)
		}
		if err = store.Read(31, make([]uint64, 2)); err != io.ErrUnexpectedEOF {
			t.Fatal("region read bound", bits, err)
		}
		if err = store.Write(31, make([]uint64, 2)); err != io.ErrShortWrite {
			t.Fatal("region write bound", bits, err)
		}
		if err = store.readAt(region, 1, make([]uint64, 1)); err == nil {
			t.Fatal("unaligned offset", bits)
		}
		if err = store.Read(math.MaxUint64, got[:1]); err == nil {
			t.Fatal("offset overflow", bits)
		}
		tiny := store
		tiny.raw = make([]byte, 7)
		if err = tiny.Read(0, got[:1]); err == nil {
			t.Fatal("native staging bound", bits)
		}
		if err = store.Read(0, nil); err != nil {
			t.Fatal("empty read", bits, err)
		}
		if err = store.Write(32, nil); err != nil {
			t.Fatal("empty write", bits, err)
		}
		if bits < 40 {
			offset := int64(17 + 31*5 + 4)
			if _, err = file.WriteAt([]byte{byte(1 << uint(bits-32))}, offset); err != nil {
				t.Fatal(err)
			}
			got[0], got[1] = 99, 100
			if err = store.Read(30, got[:2]); err == nil || got[0] != 99 || got[1] != 100 {
				t.Fatal("padding admitted or destination changed", bits)
			}
		}
		if err = file.Truncate(17 + 31*5); err != nil {
			t.Fatal(err)
		}
		got[0] = 99
		if err = store.Read(31, got[:1]); err == nil || got[0] != 99 {
			t.Fatal("truncated slot", bits, err)
		}
		file.Close()
	}
}

func TestStreamingFieldCodecCallbacks(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "codec")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err = file.Truncate(20); err != nil {
		t.Fatal(err)
	}
	region, err := newFieldRegion(file, 0, 32, 34)
	if err != nil {
		t.Fatal(err)
	}
	values := []uint64{1, 2, 3, 4}
	if _, err = region.writeFieldWords(values, make([]byte, 32), 0); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	sentinel := fmt.Errorf("codec callback sentinel")
	calls := 0
	codec := &fieldWordCodec{Decode: func([]uint64, []byte, int) error { calls++; return sentinel }, Encode: func([]byte, []uint64, int) error { return sentinel }}
	var stats fileFFTStats
	store := fileWordStore[uint64]{file: region, raw: make([]byte, 32), width: 8, stats: &stats, codec: codec}
	got := []uint64{9, 9, 9, 9}
	if err = store.Read(0, got); err != sentinel || !slices.Equal(got, []uint64{9, 9, 9, 9}) || calls != 1 {
		t.Fatal("decode callback/error", err)
	}
	if err = store.Write(0, values); err != sentinel {
		t.Fatal("encode callback/error", err)
	}
	after, err := os.ReadFile(file.Name())
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("failed codec changed backing file", err)
	}
	// Each direction can independently retain the Go reference.
	codec.Encode = nil
	if err = store.Write(0, values); err != nil {
		t.Fatal("nil encoder fallback", err)
	}
	codec.Decode = nil
	if err = store.Read(0, got); err != nil || !slices.Equal(got, values) {
		t.Fatal("nil decoder fallback", err)
	}
	copy(got, []uint64{9, 9, 9, 9})
	codec.Decode = func([]uint64, []byte, int) error { calls++; return sentinel }
	if err = file.Truncate(19); err != nil {
		t.Fatal(err)
	}
	if err = store.Read(0, got); err == nil || calls != 1 || !slices.Equal(got, []uint64{9, 9, 9, 9}) {
		t.Fatal("short read reached codec or mutated destination", err)
	}
}
