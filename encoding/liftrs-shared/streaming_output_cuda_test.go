//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func runPackedOutputSample(t *testing.T, h ScalingCodeHeader, options fileOutputOptions, a, b *os.File, path string, expected []byte, tag canonicalTagApply[uint32], label string) map[string]any {
	t.Helper()
	p, err := newFileOutputPlan(h, options)
	if err != nil {
		t.Fatal(err)
	}
	sink, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	start, last := time.Now(), time.Now()
	streamTileEvent(label, "started", 0, h.N, "records", nil)
	stats, err := fileCanonicalPacked(p, a, b, sink, tag, func(phase string, done, total uint64) {
		if done == 0 || done == total || time.Since(last) >= 30*time.Second {
			streamTileEvent(label+"-"+phase, "progress", done, total, "records", map[string]any{"elapsed_seconds": time.Since(start).Seconds()})
			last = time.Now()
		}
	})
	if err != nil {
		sink.Close()
		t.Fatal(err)
	}
	syncBegan := time.Now()
	if err = sink.Sync(); err != nil {
		sink.Close()
		t.Fatal(err)
	}
	syncSeconds := time.Since(syncBegan).Seconds()
	seconds := time.Since(start).Seconds()
	if err = sink.Close(); err != nil {
		t.Fatal(err)
	}
	hash, err := checkFileFFTSaved(path, expected)
	if err != nil || hash != stats.SHA256 {
		t.Fatal("canonical saved hash/oracle", err)
	}
	streamTileEvent(label, "verified", h.N, h.N, "records", map[string]any{"total_seconds": seconds})
	return map[string]any{"mode": options.Mode, "total_seconds": seconds, "tag_seconds": stats.Tag.Seconds(), "native_tag_seconds": stats.NativeTags.Seconds(), "partition_seconds": stats.Partition.Seconds(), "pack_seconds": stats.Pack.Seconds(), "sync_seconds": syncSeconds, "host_payload_bytes": p.HostPayloadBytes, "partition_passes": p.Passes, "read_calls": stats.ReadCalls, "write_calls": stats.WriteCalls, "read_bytes": stats.ReadBytes, "write_bytes": stats.WriteBytes, "packed_bytes": stats.PackedBytes, "output_sha256": hash, "oracle_matches": true}
}

func measurePackedGenuine(t *testing.T, s int, cache string, packedInput ...bool) map[string]any {
	t.Helper()
	// Reuse the full genuine coefficient worker, source verification, CPU/hybrid
	// backend setup and counters rather than duplicating their orchestration.
	option := coefficientFixtureOptions{}
	if len(packedInput) > 0 {
		option.PackedInput = packedInput[0]
	}
	row := measureVerifiedFileCoefficients(t, s, cache, option)
	saveCanonicalEvidence(t, fmt.Sprintf("genuine-s%d-coefficients.json", s), row)
	directory := filepath.Join(cache, fmt.Sprintf("s%d", s))
	raw, err := os.ReadFile(filepath.Join(directory, "online.bin"))
	if err != nil {
		t.Fatal(err)
	}
	h, err := ReadScalingCodeHeader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	coefficients, err := os.ReadFile(filepath.Join(directory, "oracle.bin"))
	if err != nil {
		t.Fatal(err)
	}
	field, err := newWideOrbitField(s, h.Polynomial)
	if err != nil {
		t.Fatal(err)
	}
	word := make([]uint32, h.N)
	point := h.Omega
	for j := uint64(0); j < h.N-1; j++ {
		value := binary.LittleEndian.Uint32(coefficients[j*4:])
		word[point] = value
		word[0] ^= value
		point = field.mul(point, h.Omega)
	}
	expected := canonicalPackedOracle(word, s)
	if err = os.WriteFile(filepath.Join(directory, "packed-oracle.bin"), expected, 0600); err != nil {
		t.Fatal(err)
	}
	tag, closeTag := nativeCanonicalTags[uint32](t, h)
	defer closeTag()
	var samples []map[string]any
	for _, backend := range []string{"cpu", "cuda-hybrid"} {
		aPath, bPath := filepath.Join(directory, backend+"-work.bin"), filepath.Join(directory, backend+"-scratch.bin")
		for _, mode := range []string{"radix", "bucket"} {
			// Fixture reset exists only to compare both destructive modes. It is not a
			// third production workspace and lies outside output-stage sample clocks.
			if err = os.WriteFile(aPath, coefficients, 0600); err != nil {
				t.Fatal(err)
			}
			a, e := os.OpenFile(aPath, os.O_RDWR, 0600)
			if e != nil {
				t.Fatal(e)
			}
			b, e := os.OpenFile(bPath, os.O_RDWR, 0600)
			if e != nil {
				a.Close()
				t.Fatal(e)
			}
			path := filepath.Join(directory, backend+"-"+mode+"-packed.bin")
			sample := runPackedOutputSample(t, h, fileOutputOptions{Mode: mode, BucketBits: 4, TagBytes: 4096, BucketBytes: 256, ChunkBytes: 257, HostLimit: 1 << 20}, a, b, path, expected, tag, fmt.Sprintf("s%d-%s-%s-output", s, backend, mode))
			sample["backend"] = backend
			samples = append(samples, sample)
			saveCanonicalEvidence(t, fmt.Sprintf("genuine-s%d-ordering.json", s), samples)
			a.Close()
			b.Close()
		}
	}
	row["ordering_samples"] = samples
	return row
}

func measureOrderingComparison(t *testing.T, cache string) map[string]any {
	t.Helper()
	const s, n = 10, 1 << 20
	h, field, err := canonicalScalingCodeHeader(s, 5, 1, n)
	if err != nil {
		t.Fatal(err)
	}
	directory := filepath.Join(cache, "synthetic-s10")
	if err = os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}
	values, word := make([]uint32, n), make([]uint32, n)
	point := h.Omega
	last := time.Now()
	streamTileEvent("synthetic-fixture", "started", 0, n, "coefficients", nil)
	for j := 0; j < n-1; j++ {
		values[j] = uint32(j+1) * 0x9e3779b9 & 1023
		word[point] = values[j]
		word[0] ^= values[j]
		point = field.mul(point, h.Omega)
		if j%65536 == 0 && time.Since(last) >= 30*time.Second {
			streamTileEvent("synthetic-fixture", "progress", uint64(j+1), n, "coefficients", nil)
			last = time.Now()
		}
	}
	streamTileEvent("synthetic-fixture", "completed", n, n, "coefficients", nil)
	raw, expected := fileFFTWordBytes(values, 4), canonicalPackedOracle(word, s)
	if err = os.WriteFile(filepath.Join(directory, "coefficients.bin"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(directory, "packed-oracle.bin"), expected, 0600); err != nil {
		t.Fatal(err)
	}
	tag, closeTag := nativeCanonicalTags[uint32](t, h)
	defer closeTag()
	var samples []map[string]any
	for repeat := 0; repeat < 2; repeat++ {
		modes := []string{"radix", "bucket"}
		if repeat == 1 {
			modes[0], modes[1] = modes[1], modes[0]
		}
		for _, mode := range modes {
			label := fmt.Sprintf("%s-%d", mode, repeat)
			aPath, bPath := filepath.Join(directory, label+"-work.bin"), filepath.Join(directory, label+"-scratch.bin")
			if err = os.WriteFile(aPath, raw, 0600); err != nil {
				t.Fatal(err)
			}
			a, e := os.OpenFile(aPath, os.O_RDWR, 0600)
			if e != nil {
				t.Fatal(e)
			}
			b, e := os.OpenFile(bPath, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
			if e != nil {
				a.Close()
				t.Fatal(e)
			}
			sample := runPackedOutputSample(t, h, fileOutputOptions{Mode: mode, BucketBits: 8, TagBytes: 1 << 20, BucketBytes: 16 << 10, ChunkBytes: 64 << 10, HostLimit: 32 << 20}, a, b, filepath.Join(directory, label+"-packed.bin"), expected, tag, "synthetic-"+label)
			sample["repeat"] = repeat
			samples = append(samples, sample)
			saveCanonicalEvidence(t, "synthetic-ordering-partial.json", samples)
			a.Close()
			b.Close()
		}
	}
	return map[string]any{"s": s, "n": n, "scope": "Synthetic canonical ordering only, not a genuine code/encoding or full s18 memory/runtime baseline", "samples": samples}
}

func TestStreamingCanonicalIntegration(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_OUTPUT_OUT"), os.Getenv("PIR_STREAM_OUTPUT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit bounded canonical packed CPU/hybrid integration and mode comparison")
	}
	var cases []map[string]any

	for _, s := range []int{4, 6} {
		cases = append(cases, measurePackedGenuine(t, s, cache))
		saveCanonicalEvidence(t, "cases.json", cases)
	}
	saveCanonicalEvidence(t, "ordering.json", measureOrderingComparison(t, cache))
}

func saveCanonicalEvidence(t *testing.T, name string, data any) {
	t.Helper()
	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(os.Getenv("PIR_STREAM_OUTPUT_OUT"), name), append(raw, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}

// Same genuine coefficient and canonical-output orchestration with a packed
// source adapter; no second encoder or expanded production input file.
func TestStreamingPackedInputIntegration(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_OUTPUT_OUT"), os.Getenv("PIR_STREAM_OUTPUT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit packed-message CPU/hybrid integration")
	}
	var cases []map[string]any
	for _, s := range []int{4, 6} {
		cases = append(cases, measurePackedGenuine(t, s, cache, true))
		saveCanonicalEvidence(t, "cases.json", cases)
	}
}

func TestStreamingCompleteClientIntegration(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_OUTPUT_OUT"), os.Getenv("PIR_STREAM_OUTPUT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit complete local CPU/hybrid client composition")
	}
	var cases []map[string]any
	for _, s := range []int{4, 6} {
		cases = append(cases, measureVerifiedFileCoefficients(t, s, cache, coefficientFixtureOptions{PackedInput: true, CompleteMode: "bucket"}))
		saveCanonicalEvidence(t, "cases.json", cases)
	}
}

// Metadata/lock crash boundaries are covered by CPU tests; one genuine field
// suffices to integrate the unchanged CUDA callback with managed publication.
func TestStreamingManagedClientIntegration(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_OUTPUT_OUT"), os.Getenv("PIR_STREAM_OUTPUT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit managed CPU/hybrid client integration")
	}
	row := measureVerifiedFileCoefficients(t, 6, cache, coefficientFixtureOptions{PackedInput: true, CompleteMode: "bucket", Managed: true})
	saveCanonicalEvidence(t, "cases.json", []map[string]any{row})
}
