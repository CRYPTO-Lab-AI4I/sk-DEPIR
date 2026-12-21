//go:build liftrs_cpp && cgo

package liftrs

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math/bits"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	cpp "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cpp"
)

// Experimental component fixture,NOT a valid Lift-RS artifact: field s is real,
// but N is a bounded subdomain. Never serialize this header or use public APIs.
// This measures the existing five-FFT coefficient operator with dense P/M,sparse G and
// an independent direct Go convolution oracle,without expensive code discovery.
type coupledComponentSource struct {
	header      ScalingCodeHeader
	p, spectrum []byte
}

func (c coupledComponentSource) useSections(_, _ *os.File, run func(ScalingCodeHeader, io.ReaderAt, io.ReaderAt) error) error {
	return run(c.header, bytes.NewReader(c.p), bytes.NewReader(c.spectrum))
}

type coupledComponentFixture[Word transposeWord] struct {
	code      coupledComponentSource
	message   []byte
	want      []Word
	directory string
}

func makeCoupledComponentFixture[Word transposeWord](t *testing.T, s, dimension int, directory string) coupledComponentFixture[Word] {
	t.Helper()
	n := uint64(1) << uint(dimension)
	k := n / 5
	h, field, err := canonicalScalingCodeHeader(s, 5, 1, uint64(1)<<uint(2*s))
	if err != nil {
		t.Fatal(err)
	}
	h.N, h.K = n, k
	scalingCodeLayout(&h)
	p, message := make([]byte, 4*(k+1)), make([]byte, 4*k)
	lambda := (uint64(1) << uint(s)) | 3
	prefixElements := uint64(1) << uint(bits.Len64(2*k-2))
	a, b, temporary := make([]uint64, prefixElements), make([]uint64, prefixElements), make([]uint64, prefixElements)
	state := uint64(0x9e3779b97f4a7c15) + uint64(s)
	next := func() uint64 {
		state ^= state << 13
		state ^= state >> 7
		state ^= state << 17
		return state & ((uint64(1) << uint(s)) - 1)
	}
	for j := uint64(0); j < k; j++ {
		a[j], b[j] = next(), next()
		if j == 0 {
			a[j] = 1
		}
		binary.LittleEndian.PutUint32(p[j*4:], uint32(a[j]))
		binary.LittleEndian.PutUint32(message[j*4:], uint32(b[j]))
	}
	// Small independent direct Go convolution checks the resident-matrix oracle.
	var direct []uint64
	if dimension <= 8 {
		direct = make([]uint64, k)
		for i := uint64(0); i < k; i++ {
			for j := uint64(0); j <= i; j++ {
				direct[i] ^= field.mul(a[j], b[i-j])
			}
		}
	}
	preDim := bits.Len64(prefixElements) - 1
	pre, err := cpp.NewWideMatrix(s, h.Polynomial, preDim, preDim/2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = pre.Apply(a, temporary, 4, false); err != nil {
		t.Fatal(err)
	}
	if _, err = pre.Apply(b, temporary, 4, false); err != nil {
		t.Fatal(err)
	}
	for j := range a {
		a[j] = field.mul(a[j], b[j])
	}
	if _, err = pre.Apply(a, temporary, 4, true); err != nil {
		t.Fatal(err)
	}
	pre.Close()
	want := make([]Word, n)
	var previousH uint64
	for j := uint64(0); j < k; j++ {
		if a[j] >= uint64(1)<<uint(s) || (direct != nil && a[j] != direct[j]) {
			t.Fatal("independent prefix convolution", s, j)
		}
		want[j] = Word(a[j] ^ field.mul(lambda, previousH))
		previousH = a[j]
	}
	want[k] = Word(field.mul(lambda, previousH))
	matrix, err := cpp.NewWideMatrix(s, h.Polynomial, dimension, dimension/2)
	if err != nil {
		t.Fatal(err)
	}
	data, scratch := make([]uint64, n), make([]uint64, n)
	data[0], data[1] = 1, lambda
	if _, err = matrix.Apply(data, scratch, 4, false); err != nil {
		t.Fatal(err)
	}
	matrix.Close()
	spectrum := make([]Word, n)
	for j, v := range data {
		spectrum[j] = Word(v)
	}
	rawSpectrum := fileFFTWordBytes(spectrum, uint64(h.ExtensionBytes))
	if err = os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string][]byte{"P.bin": p, "message.bin": message, "spectrum.bin": rawSpectrum, "expected.bin": fileFFTWordBytes(want, uint64(h.ExtensionBytes))} {
		if err = os.WriteFile(filepath.Join(directory, name), value, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return coupledComponentFixture[Word]{coupledComponentSource{h, p, rawSpectrum}, message, want, directory}
}

// The opt-in profile varies native worker count without changing production APIs
// or Go scheduling. Keep the existing four-worker fixture default; the admitted
// larger8/16-worker profiles require an explicit matching Slurm allocation.
func coupledProfileWorkers() (int, error) {
	raw := os.Getenv("PIR_COUPLED_WORKERS")
	if raw == "" {
		return 4, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || (n != 1 && n != 2 && n != 4 && n != 8 && n != 16) {
		return 0, fmt.Errorf("profile workers must be1,2,4,8 or16")
	}
	if n > 4 {
		admitted, err := strconv.Atoi(os.Getenv("SLURM_CPUS_PER_TASK"))
		if err != nil || admitted < n {
			return 0, fmt.Errorf("larger profile workers require an admitted Slurm CPU allocation")
		}
	}
	return n, nil
}

func TestStreamingCoupledWorkersPolicy(t *testing.T) {
	t.Setenv("SLURM_CPUS_PER_TASK", "4")
	for _, raw := range []string{"", "1", "2", "4", "0", "3", "8", "invalid"} {
		t.Setenv("PIR_COUPLED_WORKERS", raw)
		n, err := coupledProfileWorkers()
		valid := raw == "" || raw == "1" || raw == "2" || raw == "4"
		if (err == nil) != valid || (valid && n != 1 && n != 2 && n != 4) {
			t.Fatal(raw, n, err)
		}
	}
}

func TestStreamingCoupledWorkersCPU(t *testing.T) {
	var hash any
	for _, workers := range []int{1, 2, 4} {
		t.Setenv("PIR_COUPLED_WORKERS", strconv.Itoa(workers))
		f := makeCoupledComponentFixture[uint64](t, 17, 8, filepath.Join(t.TempDir(), "fixture"))
		r := measureCoupledComponent(t, f, "cpu", "serialized", 0)
		if r["workers"] != workers {
			t.Fatal("profile worker option ignored")
		}
		if hash != nil && hash != r["coefficient_sha256"] {
			t.Fatal("worker-dependent coefficients")
		}
		hash = r["coefficient_sha256"]
	}
}

func measureCoupledComponent[Word transposeWord](t *testing.T, f coupledComponentFixture[Word], backend, format string, percent int, fusion ...int) map[string]any {
	t.Helper()
	h := f.code.header
	readers := 0
	if raw := os.Getenv("PIR_COUPLED_TRANSPOSE_READERS"); raw != "" {
		var e error
		readers, e = strconv.Atoi(raw)
		if e != nil || readers < 0 || readers > 16 {
			t.Fatal("transpose readers", raw)
		}
	}
	width := uint64(h.ExtensionBytes)
	prefixElements := uint64(1) << uint(bits.Len64(2*h.K-2))
	phase := func(n uint64) fileFFTPlan {
		dim := bits.Len64(n) - 1
		fused := min(5, dim/2)
		if len(fusion) > 0 {
			fused = fusion[0]
		}
		p, err := newFileFFTPlan(fileFFTOptions{TransposeReaders: readers, Elements: n, Width: width, FieldBits: 2 * h.Spec.FieldDegree, InPlace: true, TileBytes: (1 << 18) * width, TransposeEdge: 256, FuseLevels: fused, TaylorSnapshot: os.Getenv("PIR_COUPLED_TAYLOR_SNAPSHOT"), TaylorReads: "coalesced", VectorWords: min(uint64(1)<<18, n), HostLimit: 256 << 20})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	pre, full := phase(prefixElements), phase(h.N)
	// Only this opt-in experiment fixture reads an environment policy. Production
	// clients pass their immutable per-owner option through the public API.
	arithmetic := os.Getenv("PIR_COUPLED_CPU_ARITHMETIC")
	codecMode := os.Getenv("PIR_COUPLED_FIELD_CODEC")
	workers, workerErr := coupledProfileWorkers()
	if workerErr != nil {
		t.Fatal(workerErr)
	}
	plan := fileClientPlan{Header: h, Options: fileClientOptions{FieldPacking: "byte", FieldCodec: codecMode, CPUArithmetic: arithmetic, Backend: backend, Workers: workers, BackendHostReserve: 64 << 20, CUDAPath: os.Getenv("PIR_GPU_PREPARATION_LIBRARY"), GPUBlocks: backend == "cuda", DeviceLimit: 512 << 20, DeviceReserve: 64 << 20}, Prefix: pre, Full: full}
	if backend == "cuda" {
		plan.DevicePayloadBytes = 512 << 20
	}
	setup := time.Now()
	owner, err := makeStreamingBackend[Word](plan)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.close()
	// Fixture-only counters wrap the production-selected immutable callbacks.
	// This proves execution without duplicating client policy or codec kernels.
	var decodeCalls, encodeCalls atomic.Uint64
	if selected := owner.backend.Prefix.FieldCodec; selected != nil {
		codec := *selected
		decode, encode := codec.Decode, codec.Encode
		codec.Decode = func(out []uint64, in []byte, bits int) error { decodeCalls.Add(1); return decode(out, in, bits) }
		if encode != nil {
			codec.Encode = func(out []byte, in []uint64, bits int) error { encodeCalls.Add(1); return encode(out, in, bits) }
		}
		owner.backend.Prefix.FieldCodec = &codec
		owner.backend.Full.FieldCodec = &codec
	}
	setupSeconds := time.Since(setup).Seconds()
	stored := (uint64(2*h.Spec.FieldDegree) + 7) / 8
	cachedWidth := stored
	if format == "native" {
		cachedWidth = width
	}
	capacity := (h.N * uint64(percent) / 100) * cachedWidth
	name := fmt.Sprintf("%s-%s-%d", backend, format, percent)
	dir := filepath.Join(f.directory, name)
	if err = os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	first, err := os.Create(filepath.Join(dir, "first.bin"))
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := os.Create(filepath.Join(dir, "second.bin"))
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	var allocationBefore, allocationAfter runtime.MemStats
	runtime.ReadMemStats(&allocationBefore)
	began, last := time.Now(), time.Now()
	streamTileEvent(fmt.Sprintf("coupled-s%d-%s", h.Spec.FieldDegree, name), "started", 0, h.N, "coefficients", nil)
	stats, err := fileCyclicCoefficientsWorkspace(f.code, pre, full, first, second, bytes.NewReader(f.message), owner.backend.Prefix, owner.backend.Full, owner.backend.PrefixProduct, owner.backend.FullProduct, func(stage string, done, total uint64) {
		if done == 0 || done == total || time.Since(last) >= 30*time.Second {
			streamTileEvent(fmt.Sprintf("coupled-s%d-%s-%s", h.Spec.FieldDegree, name, stage), "progress", done, total, "phase-work", map[string]any{"elapsed_seconds": time.Since(began).Seconds()})
			last = time.Now()
		}
	}, coefficientMemory{bytes: capacity, format: format})
	if err != nil {
		t.Fatal(err)
	}
	if err = first.Sync(); err != nil {
		t.Fatal(err)
	}
	seconds := time.Since(began).Seconds()
	runtime.ReadMemStats(&allocationAfter)
	region, err := newFieldRegion(first, 0, h.N*width, 2*h.Spec.FieldDegree)
	if err != nil {
		t.Fatal(err)
	}
	count := min(h.N, uint64(1)<<18)
	values := make([]Word, count)
	store := fileWordStore[Word]{file: region, raw: make([]byte, count*width), width: width, stats: &fileFFTStats{}}
	for offset := uint64(0); offset < h.N; {
		take := min(count, h.N-offset)
		if err = store.Read(offset, values[:take]); err != nil {
			t.Fatal(err)
		}
		for j, v := range values[:take] {
			if v != f.want[offset+uint64(j)] {
				t.Fatal("independent convolution", h.Spec.FieldDegree, backend, format, percent, offset+uint64(j))
			}
		}
		offset += take
	}
	if _, err = first.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	digest := sha256.New()
	if _, err = io.Copy(digest, first); err != nil {
		t.Fatal(err)
	}
	streamTileEvent(fmt.Sprintf("coupled-s%d-%s", h.Spec.FieldDegree, name), "verified", h.N, h.N, "coefficients", nil)
	return map[string]any{"transpose_readers": readers, "transpose_read_bytes": max(pre.TransposeReadBytes, full.TransposeReadBytes), "allocation_bytes": allocationAfter.TotalAlloc - allocationBefore.TotalAlloc, "allocation_count": allocationAfter.Mallocs - allocationBefore.Mallocs, "workers": workers, "field_codec": codecMode, "codec_decode_calls": decodeCalls.Load(), "codec_encode_calls": encodeCalls.Load(), "taylor_snapshot": pre.Options.TaylorSnapshot, "cpu_arithmetic": arithmetic, "s": h.Spec.FieldDegree, "dimension": bits.Len64(h.N) - 1, "elements": h.N, "K": h.K, "backend": backend, "format": format, "coverage_percent": percent, "cache_bytes": capacity, "native_width": width, "stored_width": stored, "seconds": seconds, "setup_seconds": setupSeconds, "stats": stats, "coefficient_sha256": fmt.Sprintf("%x", digest.Sum(nil)), "owned_device_bytes": owner.backend.OwnedDeviceBytes(), "owned_host_metadata_bytes": owner.hostBytes, "scope": "Synthetic five-FFT sparse convolution component,not verified Lift-RS code or canonical-output encoding"}
}

func TestStreamingCoupledFixtureReference(t *testing.T) {
	for _, s := range []int{16, 17, 18} {
		if s == 16 {
			f := makeCoupledComponentFixture[uint32](t, s, 8, filepath.Join(t.TempDir(), "fixture"))
			for _, choice := range []struct {
				format  string
				percent int
			}{{"serialized", 0}, {"serialized", 3}, {"native", 3}, {"serialized", 100}, {"native", 100}} {
				measureCoupledComponent(t, f, "cpu", choice.format, choice.percent)
			}
		} else {
			f := makeCoupledComponentFixture[uint64](t, s, 8, filepath.Join(t.TempDir(), "fixture"))
			for _, choice := range []struct {
				format  string
				percent int
			}{{"serialized", 0}, {"serialized", 3}, {"native", 3}, {"serialized", 100}, {"native", 100}} {
				measureCoupledComponent(t, f, "cpu", choice.format, choice.percent)
			}
		}
	}
}

type coupledCacheChoice struct {
	format  string
	percent int
}

func profileCoupledChoices[Word transposeWord](t *testing.T, f coupledComponentFixture[Word], out string, rows *[]map[string]any, choices []coupledCacheChoice, group string, repeat int) {
	for _, choice := range choices {
		for _, backend := range []string{"cpu", "cuda"} {
			row := measureCoupledComponent(t, f, backend, choice.format, choice.percent)
			row["probe_group"], row["repeat"] = group, repeat
			*rows = append(*rows, row)
			data, err := json.MarshalIndent(*rows, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(filepath.Join(out, "cases.json"), append(data, '\n'), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func profileCoupledComponent[Word transposeWord](t *testing.T, s int, out, cache string, rows *[]map[string]any) {
	f := makeCoupledComponentFixture[Word](t, s, 22, filepath.Join(cache, fmt.Sprintf("s%d", s)))
	profileCoupledChoices(t, f, out, rows, []coupledCacheChoice{{"serialized", 0}, {"serialized", 3}, {"native", 3}, {"serialized", 10}, {"native", 10}, {"serialized", 16}, {"serialized", 100}, {"native", 100}}, "original-grid", 0)
}

func TestStreamingCoupledMemoryProfile(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit wide coupled cache profile")
	}
	var rows []map[string]any
	profileCoupledComponent[uint32](t, 16, out, cache, &rows)
	profileCoupledComponent[uint64](t, 18, out, cache, &rows)
}

func TestStreamingCoupledGPUReference(t *testing.T) {
	if !cudaStreamingAvailable() || os.Getenv("PIR_GPU_PREPARATION_LIBRARY") == "" {
		t.Skip("explicit admitted GPU allocation required")
	}
	for _, s := range []int{16, 17, 18} {
		if s == 16 {
			f := makeCoupledComponentFixture[uint32](t, s, 8, filepath.Join(t.TempDir(), "fixture"))
			for _, c := range []struct {
				format  string
				percent int
			}{{"serialized", 0}, {"native", 3}, {"serialized", 100}, {"native", 100}} {
				measureCoupledComponent(t, f, "cuda", c.format, c.percent)
			}
		} else {
			f := makeCoupledComponentFixture[uint64](t, s, 8, filepath.Join(t.TempDir(), "fixture"))
			for _, c := range []struct {
				format  string
				percent int
			}{{"serialized", 0}, {"native", 3}, {"serialized", 100}, {"native", 100}} {
				measureCoupledComponent(t, f, "cuda", c.format, c.percent)
			}
		}
	}
}

// s17 primary-budget fractions straddle the half-workspace threshold. The paired
// s18 order check tests whether low-fraction mode differences survive reversal.
func TestStreamingCoupledS17Profile(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit field17 grid and field18 order check")
	}
	var rows []map[string]any
	f := makeCoupledComponentFixture[uint64](t, 17, 22, filepath.Join(cache, "s17"))
	profileCoupledChoices(t, f, out, &rows, []coupledCacheChoice{{"serialized", 0}, {"serialized", 14}, {"serialized", 22}, {"serialized", 30}, {"serialized", 46}, {"serialized", 50}, {"serialized", 62}, {"serialized", 100}, {"native", 9}, {"native", 14}, {"native", 19}, {"native", 29}, {"native", 39}, {"native", 100}}, "s17-grid", 0)
	g := makeCoupledComponentFixture[uint64](t, 18, 22, filepath.Join(cache, "s18-order"))
	for repeat, choices := range [][]coupledCacheChoice{
		{{"serialized", 0}, {"serialized", 3}, {"native", 3}, {"serialized", 16}},
		{{"serialized", 16}, {"native", 3}, {"serialized", 3}, {"serialized", 0}},
	} {
		dir := filepath.Join(g.directory, fmt.Sprintf("pass-%d", repeat))
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		pass := g
		pass.directory = dir
		profileCoupledChoices(t, pass, out, &rows, choices, "s18-order", repeat)
	}
}

// Paired native-arithmetic probe:identical workload under explicit build modes.
// Real field widths,synthetic bounded geometry;not full Lift-RS encoding.
func TestStreamingArithmeticProfile(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit bounded arithmetic comparison")
	}
	var rows []map[string]any
	for _, s := range []int{17, 18} {
		f := makeCoupledComponentFixture[uint64](t, s, 22, filepath.Join(cache, fmt.Sprintf("s%d", s)))
		percent := 30
		if s == 18 {
			percent = 16
		}
		profileCoupledChoices(t, f, out, &rows, []coupledCacheChoice{{"serialized", 0}, {"serialized", percent}}, "arithmetic", 0)
	}
}
