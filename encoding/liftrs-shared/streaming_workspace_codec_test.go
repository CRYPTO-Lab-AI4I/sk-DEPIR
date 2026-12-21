package liftrs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Checked host conversion is common to CPU and GPU execution. Exercise the
// owner-to-flush binding, partial final chunks, policy fallback and failure state.
func TestStreamingWorkspaceFlushCodec(t *testing.T) {
	for _, bits := range []int{34, 36} {
		for _, policy := range []string{"go", "encode", "decode-only", "failure"} {
			t.Run(fmt.Sprintf("%d/%s", bits, policy), func(t *testing.T) {
				f, e := os.Create(filepath.Join(t.TempDir(), "work"))
				if e != nil {
					t.Fatal(e)
				}
				defer f.Close()
				if e = f.Truncate(35); e != nil {
					t.Fatal(e)
				}
				calls := 0
				failure := errors.New("injected flush conversion failure")
				var codec *fieldWordCodec
				if policy != "go" {
					codec = &fieldWordCodec{Decode: decodeField40Go}
				}
				if policy == "encode" || policy == "failure" {
					codec.Encode = func(dst []byte, src []uint64, fieldBits int) error {
						calls++
						if fieldBits != bits {
							t.Fatal("wrong field")
						}
						if policy == "failure" && calls == 2 {
							return failure
						}
						return encodeField40Go(dst, src, fieldBits)
					}
				}
				w := &coefficientWorkspace{codec: codec, format: "native", capacity: 56, width: 8, fieldBits: bits, flushWords: 3}
				if e = w.prepare(f, 35); e != nil {
					t.Fatal(e)
				}
				values := []uint64{0, 1, (1 << uint(bits)) - 1, 17, 1 << 32, 31, 43}
				original := slices.Clone(values)
				region, e := newFieldRegion(f, 0, 56, bits)
				if e != nil {
					t.Fatal(e)
				}
				region = w.bind(region)
				store := fileWordStore[uint64]{file: region, raw: make([]byte, 56), width: 8, stats: &fileFFTStats{}}
				if e = store.Write(0, values); e != nil {
					t.Fatal(e)
				}
				var stats fileFFTStats
				e = w.finish(&stats, nil)
				if policy == "failure" {
					if !errors.Is(e, failure) || !w.native.dirty || stats.Resident.FlushBytes != 15 || calls != 2 {
						t.Fatal("flush error/state", e, stats)
					}
				} else {
					if e != nil || stats.Resident.FlushBytes != 35 || w.native.dirty {
						t.Fatal("flush", e, stats)
					}
					want := 0
					if policy == "encode" {
						want = 3
					}
					if calls != want {
						t.Fatal("selected codec not honored", calls, want)
					}
					region.native = nil
					got := make([]uint64, 7)
					if e = storeReadRegion(region, got, 8); e != nil || !slices.Equal(got, values) {
						t.Fatal("independent Go readback", e, got)
					}
				}
				if !slices.Equal(values, original) {
					t.Fatal("source values changed")
				}
			})
		}
	}
}
