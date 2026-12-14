//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	cpp "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cpp"
	cuda "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cuda"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// Test-only settings expose existing storage knobs without duplicating a schedule.
type fileFFTIntegrationConfig struct {
	ReuseDirectory   bool // Test-only: overwrite identical synthetic fixtures across schedules; requires in-place work.
	FieldCodec       string
	VectorReadAhead  bool
	SelectiveClear   bool
	NativeLayout     bool
	FieldPacking     bool
	GPUBlocks        bool
	ProfileCallbacks bool
	HostLimit        uint64
	InPlace          bool
	ReadMode         string
	TileWords, Edge  uint64
	ResidentBytes    uint64
	VectorWords      uint64
	Fused            int
}

func measureFileFFTIntegration[Word transposeWord](t *testing.T, s, dim int, cache string, tuning ...fileFFTIntegrationConfig) map[string]any {
	t.Helper()
	if len(tuning) > 0 && tuning[0].ReuseDirectory && !tuning[0].InPlace {
		t.Fatal("reused synthetic directory requires in-place work")
	}
	h, _, err := canonicalScalingCodeHeader(s, 5, 1, 1<<uint(2*s))
	if err != nil {
		t.Fatal(err)
	}
	n := uint64(1) << uint(dim)
	width := uint64(h.ExtensionBytes)
	tileWords, edge, fused := uint64(8192), uint64(64), 3
	if dim <= 12 {
		tileWords, edge, fused = 256, 8, 2
	}
	readMode := "packed"
	vectorWords := uint64(0)
	residentBytes := uint64(0)
	if len(tuning) > 0 {
		readMode = tuning[0].ReadMode
		vectorWords = tuning[0].VectorWords
		residentBytes = tuning[0].ResidentBytes
		tileWords, edge, fused = tuning[0].TileWords, tuning[0].Edge, tuning[0].Fused
	}
	fieldBits := 0
	if len(tuning) > 0 && tuning[0].FieldPacking {
		fieldBits = 2 * s
	}
	hostLimit := uint64(32 << 20)
	if len(tuning) > 0 && tuning[0].HostLimit != 0 {
		hostLimit = tuning[0].HostLimit
	}
	p, err := newFileFFTPlan(fileFFTOptions{VectorReadAhead: len(tuning) > 0 && tuning[0].VectorReadAhead, FieldBits: fieldBits, InPlace: len(tuning) > 0 && tuning[0].InPlace, Elements: n, Width: width, TileBytes: tileWords * width, TransposeEdge: edge, HostLimit: hostLimit, FuseLevels: fused, TaylorReads: readMode, VectorWords: vectorWords, ResidentBytes: residentBytes})
	if err != nil {
		t.Fatal(err)
	}
	m, err := cpp.NewWideMatrix(s, h.Polynomial, dim, dim/2)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	input, expected, scratch := make([]Word, n), make([]uint64, n), make([]uint64, n)
	mask := uint64(1)<<uint(2*s) - 1
	for j := range input {
		input[j] = Word(uint64(j+1) * 0x9e3779b97f4a7c15 & mask)
		expected[j] = uint64(input[j])
	}
	oracleStart := time.Now()
	if _, err = m.Apply(expected, scratch, 4, false); err != nil {
		t.Fatal(err)
	}
	oracleSeconds := time.Since(oracleStart).Seconds()
	want := make([]Word, n)
	for j, v := range expected {
		want[j] = Word(v)
	}
	inputBytes, wantBytes := fileFFTWordBytes(input, width), fileFFTWordBytes(want, width)
	directory := filepath.Join(cache, fmt.Sprintf("s%d-dim%d", s, dim))
	reuse := len(tuning) > 0 && tuning[0].ReuseDirectory
	if err = prepareFileFFTDirectory(directory, reuse); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(directory, "input.bin"), inputBytes, 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(directory, "oracle.bin"), wantBytes, 0600); err != nil {
		t.Fatal(err)
	}
	cpu := cpuFileFFTBackend[Word](m, p, 4)
	var samples []map[string]any
	var gpu *cuda.VectorPreparation
	defer func() {
		if gpu != nil {
			gpu.Close()
		}
	}()
	for _, name := range []string{"cpu", "cuda-hybrid"} {
		backend := cpu
		var transferBytes, downloadBytes, tileCalls uint64
		useGPUBlocks := name == "cuda-hybrid" && len(tuning) > 0 && tuning[0].GPUBlocks
		if name == "cuda-hybrid" {
			base, e := NewBinaryField(s, h.Polynomial)
			if e != nil {
				t.Fatal(e)
			}
			tables := newBoundedPreparationProducts(base, 18)
			if tables == nil {
				t.Fatal("bounded field tables")
			}
			gpu, e = cuda.NewVectorPreparation(cuda.PreparationOptions{Path: os.Getenv("PIR_GPU_PREPARATION_LIBRARY"), S: s, Polynomial: h.Polynomial, Delta: h.Delta, Omega: h.Omega, Logs: tables.log, Powers: tables.powers, Devices: []int{0}, MaxElements: n, DeviceBytes: 512 << 20}, tileWords)
			if e != nil {
				t.Fatal(e)
			}
			for level := 0; uint64(1)<<uint(level) < p.Rows; level++ {
				a, e := gpu.TaylorDegrees(level)
				if e != nil {
					t.Fatal(e)
				}
				b, e := m.TaylorDegrees(level)
				if e != nil || !reflect.DeepEqual(a, b) {
					t.Fatal("CPU/CUDA degree mismatch", e)
				}
			}
			// Explicit hybrid: CPU handles admitted fused local Taylor groups;
			// CUDA handles high source windows and parallel vector transforms.
			// This is a declared composition, not an unavailable-backend fallback.
			backend = hybridFileFFTBackend(cpu, gpu, width, &transferBytes, &downloadBytes, &tileCalls)
			if useGPUBlocks {
				blocks := cudaFileBlocks[Word](gpu)
				backend.Blocks = func(data []Word, first, end int, inverse bool) error {
					transferBytes += uint64(len(data)) * width
					downloadBytes += uint64(len(data)) * width
					tileCalls++
					return blocks(data, first, end, inverse)
				}
			}
		}
		if len(tuning) > 0 && tuning[0].NativeLayout {
			backend.Layout = cppVectorLayout[Word](4)
		}
		if len(tuning) > 0 {
			backend.SelectiveClear = tuning[0].SelectiveClear
		}
		if len(tuning) > 0 && tuning[0].FieldCodec != "" && tuning[0].FieldCodec != "go" {
			mode := tuning[0].FieldCodec
			if mode != "native" && mode != "native-decode" {
				t.Fatal("invalid fixture field codec")
			}
			backend.FieldCodec = cppFieldWordCodec(mode == "native-decode")
		}
		var callbackProfile *fileCallbackProfile
		if len(tuning) > 0 && tuning[0].ProfileCallbacks {
			backend, callbackProfile = profileFileCallbacks(backend, useGPUBlocks)
		}
		firstPath, secondPath := filepath.Join(directory, name+"-work.bin"), filepath.Join(directory, name+"-scratch.bin")
		if err = writeFieldFFTFixture(firstPath, inputBytes, fieldBits); err != nil {
			t.Fatal(err)
		}
		first, e := os.OpenFile(firstPath, os.O_RDWR, 0600)
		if e != nil {
			t.Fatal(e)
		}
		scratchFlags := os.O_CREATE | os.O_EXCL | os.O_RDWR
		if reuse {
			scratchFlags = os.O_CREATE | os.O_TRUNC | os.O_RDWR
		}
		second, e := os.OpenFile(secondPath, scratchFlags, 0600)
		if e != nil {
			first.Close()
			t.Fatal(e)
		}
		for _, inverse := range []bool{false, true} {
			if callbackProfile != nil {
				callbackProfile.reset()
			}
			label := fmt.Sprintf("s%d-dim%d-%s-inverse%t", s, dim, name, inverse)
			startBytes, startDownload, startCalls := transferBytes, downloadBytes, tileCalls
			last := time.Now()
			start := last
			streamTileEvent(label, "started", 0, n, "values", nil)
			stats, e := applyFileFFT(p, first, second, inverse, backend, func(phase string, done, total uint64) {
				if done == 0 || done == total || time.Since(last) >= 30*time.Second {
					streamTileEvent(label+"-"+phase, "progress", done, total, "phase-work", map[string]any{"elapsed_seconds": time.Since(start).Seconds()})
					last = time.Now()
				}
			})
			if e != nil {
				first.Close()
				second.Close()
				t.Fatal(e)
			}
			if e = first.Sync(); e != nil {
				first.Close()
				second.Close()
				t.Fatal(e)
			}
			seconds := time.Since(start).Seconds()
			check := wantBytes
			if inverse {
				check = inputBytes
			}
			decoded, e := readFieldFFTFixture(firstPath, n*width, fieldBits)
			if e == nil && !bytes.Equal(decoded, check) {
				e = fmt.Errorf("field view transform oracle")
			}
			hash := fmt.Sprintf("%x", sha256.Sum256(decoded))
			if e != nil {
				first.Close()
				second.Close()
				t.Fatal(e)
			}
			if !inverse {
				if e = os.WriteFile(filepath.Join(directory, name+"-forward.bin"), check, 0600); e != nil {
					t.Fatal(e)
				}
			}
			owned := uint64(0)
			if gpu != nil {
				owned = gpu.OwnedBytes()
				if owned > 512<<20 {
					t.Fatal("owned device cap")
				}
			}
			sample := map[string]any{"backend": name, "inverse": inverse, "total_seconds": seconds, "taylor_seconds": stats.Taylor.Seconds(), "rows_seconds": stats.Rows.Seconds(), "columns_seconds": stats.Columns.Seconds(), "transpose_seconds": stats.Transpose.Seconds(), "read_calls": stats.ReadCalls, "write_calls": stats.WriteCalls, "read_bytes": stats.ReadBytes, "write_bytes": stats.WriteBytes, "output_sha256": hash, "owned_device_bytes": owned, "oracle_matches": true, "gpu_H2D_payload_bytes": transferBytes - startBytes, "gpu_D2H_payload_bytes": downloadBytes - startDownload, "gpu_taylor_source_return_bytes_saved": (transferBytes - startBytes) - (downloadBytes - startDownload), "gpu_tile_calls": tileCalls - startCalls}
			if stats.Resident != nil {
				sample["resident_io"] = stats.Resident
			}
			if callbackProfile != nil {
				sample["callbacks"] = callbackProfile.values()
			}
			samples = append(samples, sample)
			streamTileEvent(label, "verified", n, n, "values", map[string]any{"total_seconds": seconds})
		}
		first.Close()
		second.Close()
	}
	return map[string]any{"resident_bytes": p.ResidentBytes, "vector_words": p.Options.VectorWords, "in_place": p.Options.InPlace, "gpu_blocks": len(tuning) > 0 && tuning[0].GPUBlocks, "field_storage_bits": fieldBits, "stored_width": p.Options.storedWidth(), "s": s, "dimension": dim, "elements": n, "width": width, "tile_words": tileWords, "transpose_edge": edge, "fused_levels": fused, "taylor_read_mode": readMode, "taylor_scratch_bytes": p.TaylorScratchBytes, "storage_host_payload_bytes": p.HostPayloadBytes, "oracle_seconds": oracleSeconds, "input_sha256": fmt.Sprintf("%x", sha256.Sum256(inputBytes)), "forward_sha256": fmt.Sprintf("%x", sha256.Sum256(wantBytes)), "samples": samples}
}

func TestStreamingFileFFTIntegration(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit bounded CPU/CUDA file FFT integration")
	}
	var cases []map[string]any
	for _, tc := range [][2]int{{4, 8}, {6, 12}, {16, 20}, {18, 20}} {
		if tc[0] <= 16 {
			cases = append(cases, measureFileFFTIntegration[uint32](t, tc[0], tc[1], cache))
		} else {
			cases = append(cases, measureFileFFTIntegration[uint64](t, tc[0], tc[1], cache))
		}
		data, err := json.MarshalIndent(cases, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(out, "cases.json"), append(data, '\n'), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

// Shared test adapter preserves the same explicit hybrid selection for FFT and
// streamed-product integration; no backend switch is hidden in storage.
func hybridFileFFTBackend[Word transposeWord](backend fileFFTBackend[Word], gpu *cuda.VectorPreparation, width uint64, transferBytes, downloadBytes, tileCalls *uint64) fileFFTBackend[Word] {
	backend = cudaFileFFTBackend(backend, gpu)
	vectors, window := backend.Vectors, backend.Window
	backend.Vectors = func(data []Word, columns, inverse bool, first, count uint64) error {
		*transferBytes += uint64(len(data)) * width
		*downloadBytes += uint64(len(data)) * width
		*tileCalls++
		return vectors(data, columns, inverse, first, count)
	}
	backend.Window = func(data []Word, level int, q bool, block, first, count uint64) error {
		*transferBytes += uint64(len(data)) * width
		*downloadBytes += count * width
		*tileCalls++
		return window(data, level, q, block, first, count)
	}

	return backend
}

// Compare only the representative wide/narrow subdomains; focused tests already
// cover genuine small domains. Persist each completed mode before later work.
func TestStreamingTaylorReadsComparison(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit bounded Taylor read comparison")
	}
	var cases []map[string]any
	for _, reads := range []string{"packed", "coalesced"} {
		directory := filepath.Join(cache, reads)
		if err := os.Mkdir(directory, 0700); err != nil {
			t.Fatal(err)
		}
		for _, s := range []int{16, 18} {
			if s == 16 {
				cases = append(cases, measureFileFFTIntegration[uint32](t, s, 20, directory, fileFFTIntegrationConfig{ReadMode: reads, TileWords: 8192, Edge: 64, Fused: 3}))
			} else {
				cases = append(cases, measureFileFFTIntegration[uint64](t, s, 20, directory, fileFFTIntegrationConfig{ReadMode: reads, TileWords: 8192, Edge: 64, Fused: 3}))
			}
			data, err := json.MarshalIndent(cases, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(filepath.Join(out, "cases.json"), append(data, '\n'), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// Existing knobs only: compare complete file work instead of extrapolating
// GPU kernel clocks. Each saved case survives any failure in a later case.
func TestStreamingTileScheduleComparison(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit bounded tile/fusion comparison")
	}
	var cases []map[string]any
	for _, config := range []fileFFTIntegrationConfig{{ReadMode: "packed", TileWords: 8192, Edge: 64, Fused: 3}, {ReadMode: "packed", TileWords: 65536, Edge: 128, Fused: 6}, {ReadMode: "packed", TileWords: 262144, Edge: 256, Fused: 8}} {
		directory := filepath.Join(cache, fmt.Sprintf("tile%d-fused%d", config.TileWords, config.Fused))
		if err := os.Mkdir(directory, 0700); err != nil {
			t.Fatal(err)
		}
		for _, s := range []int{16, 18} {
			if s == 16 {
				cases = append(cases, measureFileFFTIntegration[uint32](t, s, 20, directory, config))
			} else {
				cases = append(cases, measureFileFFTIntegration[uint64](t, s, 20, directory, config))
			}
			data, err := json.MarshalIndent(cases, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(filepath.Join(out, "cases.json"), append(data, '\n'), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
}
