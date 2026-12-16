package liftrs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStreamingRangeTraffic(t *testing.T) {
	_, raw, message, _ := coefficientFileFixture(t, 4)
	path := filepath.Join(t.TempDir(), "packed")
	writePackedMessageFixture(t, path, message, 4)
	packed, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, backend := range []string{"cpu", "cuda"} {
		for _, chunk := range []uint64{1, 3, 17, 4096} {
			source, _ := rangeFixture(t, raw, chunk)
			input, _ := rangeFixture(t, packed, chunk)
			code, err := OpenStreamingCodeRanges(source, ScalingCodeLimits{256, 1 << 20})
			if err != nil {
				t.Fatal(err)
			}
			p, err := PlanStreamingRangeClient(code, input, smallPublicClientOptions(backend, "/trusted/plugin.so"))
			if err != nil {
				t.Fatal(err)
			}
			demand, err := PlanStreamingRangeInputTraffic(p)
			if err != nil {
				t.Fatal(err)
			}
			// Reset to cold independent readers, then execute only the existing sources'
			// preparation/product access pattern. No arithmetic backend is invoked.
			source, _ = rangeFixture(t, raw, chunk)
			h := p.Numerical.Header
			read := func(offset, length, words, width uint64) {
				t.Helper()
				for j := uint64(0); j < length; {
					take := min(words*width, length-j)
					if _, e := source.ReadAt(make([]byte, take), int64(offset+j)); e != nil {
						t.Fatal(e)
					}
					j += take
				}
			}
			read(h.POffset, 4*h.K, p.Numerical.internal.Prefix.TileWords, 4)
			read(h.SpectrumOffset, h.N*uint64(h.ExtensionBytes), p.Numerical.internal.Full.TileWords, uint64(h.ExtensionBytes))
			decoded, err := newPackedMessageSource(input, uint64(len(packed)), h.K, h.Spec.FieldDegree, p.Numerical.internal.Prefix.TileWords, p.Numerical.internal.InputStagingBytes)
			if err != nil {
				t.Fatal(err)
			}
			for j := uint64(0); j < h.K; {
				take := min(decoded.maxWords, h.K-j)
				if _, e := decoded.ReadAt(make([]byte, take*4), int64(j*4)); e != nil {
					t.Fatal(e)
				}
				j += take
			}
			for _, x := range []struct {
				want StreamingRangeTraffic
				got  StreamingRangeStats
			}{{demand.Code, source.Stats()}, {demand.Message, input.Stats()}} {
				if x.want.Calls != x.got.FetchCalls || x.want.Bytes != x.got.FetchedBytes {
					t.Fatal("cold-source forecast", backend, chunk, x)
				}
			}
		}
	}
}

func TestStreamingRangeTrafficLarge(t *testing.T) {
	// Header/planning arithmetic only: no domain arrays, source digests or files.
	for _, s := range []int{16, 17, 18, 19, 20} {
		n := uint64(1) << uint(2*s)
		h, _, err := canonicalScalingCodeHeader(s, 4, n/8, n)
		if err != nil {
			t.Fatal(err)
		}
		options := smallPublicClientOptions("cpu", "")
		options.HostBufferLimit = 4 << 30
		options.Prefix.TileBytes, options.Full.TileBytes = 64<<20, 64<<20
		options.Output = StreamingOutputOptions{Mode: "bucket", BucketBits: 12, TagBytes: 64 << 20, BucketBytes: 64 << 10, ChunkBytes: 64 << 10}
		p, err := PlanStreamingClient(h, options)
		if err != nil {
			t.Fatal(err)
		}
		plan := StreamingRangePlan{Numerical: p, CodeChunkBytes: 4 << 20, MessageChunkBytes: 1 << 20}
		d, err := PlanStreamingRangeInputTraffic(plan)
		if err != nil {
			t.Fatal(err)
		}
		if d.Code.Calls == 0 || d.Code.Bytes > h.Bytes || d.Message.Bytes > p.PackedInputBytes+plan.MessageChunkBytes {
			t.Fatal("large source traffic", s, d)
		}
	}
}
