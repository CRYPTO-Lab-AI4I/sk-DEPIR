//go:build liftrs_cpp && cgo

package liftrs

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Reuse the bounded wide-field coefficient fixture and its independent scalar
// convolution. This is a tiny component, not a genuine full s18 code artifact.
func TestStreamingWorkspaceFlushCodecCPU(t *testing.T) {
	fixture := makeCoupledComponentFixture[uint64](t, 18, 6, filepath.Join(t.TempDir(), "fixture"))
	for _, policy := range []string{"go", "native", "native-decode", "failure"} {
		t.Run(policy, func(t *testing.T) {
			phase := func(n uint64) fileFFTPlan {
				p, e := newFileFFTPlan(fileFFTOptions{Elements: n, Width: 8, FieldBits: 36, TileBytes: 512, TransposeEdge: 2, HostLimit: 1 << 20, InPlace: true, FuseLevels: 1})
				if e != nil {
					t.Fatal(e)
				}
				return p
			}
			pre, full := phase(32), phase(64)
			selected := policy
			if policy == "failure" {
				selected = "native"
			}
			plan := fileClientPlan{Header: fixture.code.header, Prefix: pre, Full: full, Options: fileClientOptions{Backend: "cpu", Workers: 2, FieldPacking: "byte", FieldCodec: selected, BackendHostReserve: 1 << 20}}
			owner, e := makeStreamingBackend[uint64](plan)
			if e != nil {
				t.Fatal(e)
			}
			defer owner.close()
			flushing := false
			calls := 0
			failure := errors.New("selected native flush failed")
			if codec := owner.backend.Full.FieldCodec; codec != nil && codec.Encode != nil {
				copied := *codec
				encode := codec.Encode
				copied.Encode = func(dst []byte, src []uint64, bits int) error {
					if flushing {
						calls++
						if policy == "failure" && calls == 2 {
							return failure
						}
					}
					return encode(dst, src, bits)
				}
				owner.backend.Full.FieldCodec = &copied
			}
			first, e := os.Create(filepath.Join(t.TempDir(), "first"))
			if e != nil {
				t.Fatal(e)
			}
			defer first.Close()
			second, e := os.Create(filepath.Join(t.TempDir(), "second"))
			if e != nil {
				t.Fatal(e)
			}
			defer second.Close()
			stats, e := fileCyclicCoefficientsWorkspace(fixture.code, pre, full, first, second, bytes.NewReader(fixture.message), owner.backend.Prefix, owner.backend.Full, owner.backend.PrefixProduct, owner.backend.FullProduct, func(stage string, _, _ uint64) {
				if stage == "native-workspace-flush" {
					flushing = true
				}
			}, coefficientMemory{bytes: 512, format: "native"})
			if policy == "failure" {
				if !errors.Is(e, failure) || calls != 2 || stats.Resident.FlushBytes != 160 {
					t.Fatal("flush error propagation", e, calls, stats)
				}
				return
			}
			if e != nil || stats.Resident.FlushBytes != 320 {
				t.Fatal("coefficients/flush", e, stats)
			}
			want := 0
			if policy == "native" {
				want = 2
			}
			if calls != want {
				t.Fatal("full backend codec lost before flush", calls, want)
			}
			region, e := newFieldRegion(first, 0, 512, 36)
			if e != nil {
				t.Fatal(e)
			}
			got := make([]uint64, 64)
			if e = storeReadRegion(region, got, 8); e != nil || !slices.Equal(got, fixture.want) {
				t.Fatal("independent coefficient oracle", e)
			}
		})
	}
}

// Compare only shared host flush service, not full CPU/GPU encoding latency.
// One native cache and one bounded conversion buffer are reused; filesystem Sync
// and independent Go readback occur outside the timer. Temporary fixtures are cheap.
func BenchmarkStreamingWorkspaceFlushCodec(b *testing.B) {
	const n = 1 << 20
	for _, bits := range []int{34, 36} {
		for _, policy := range []string{"go", "native", "native-decode"} {
			b.Run(fmt.Sprintf("bits%d/%s", bits, policy), func(b *testing.B) {
				f, e := os.Create(filepath.Join(b.TempDir(), "work"))
				if e != nil {
					b.Fatal(e)
				}
				defer f.Close()
				if e = f.Truncate(n * 5); e != nil {
					b.Fatal(e)
				}
				cache, e := newNativeWorkspace(f, n*5, n*8, 8, bits, 1<<16)
				if e != nil {
					b.Fatal(e)
				}
				for i := range cache.words64 {
					cache.words64[i] = (uint64(i)*0x9e3779b97f4a7c15 + 7) & ((1 << uint(bits)) - 1)
				}
				var codec *fieldWordCodec
				if policy != "go" {
					codec = cppFieldWordCodec(policy == "native-decode")
				}
				b.ReportAllocs()
				b.SetBytes(n * 5)
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					cache.dirty = true
					if e = cache.finish(codec, nil); e != nil {
						b.Fatal(e)
					}
				}
				b.StopTimer()
				if e = f.Sync(); e != nil {
					b.Fatal(e)
				}
				// Verify persisted values through the ordinary Go decoder, not the codec
				// whose throughput is measured. Read in bounded chunks, preserving the cache.
				raw := make([]byte, 5*(1<<16))
				got := make([]uint64, 1<<16)
				for first := 0; first < n; first += len(got) {
					if _, e = f.ReadAt(raw, int64(first*5)); e != nil {
						b.Fatal(e)
					}
					if e = decodeField40Go(got, raw, bits); e != nil || !slices.Equal(got, cache.words64[first:first+len(got)]) {
						b.Fatal("persisted flush", e)
					}
				}
			})
		}
	}
}
