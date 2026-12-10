//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"encoding/json"
	"fmt"
	cpp "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cpp"
	cuda "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cuda"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func measureStreamingFileProduct[Word transposeWord](t *testing.T, s, dim int, cache string) map[string]any {
	t.Helper()
	startFixture := time.Now()
	left, spectrum, want := streamingProductFixture[Word](t, s, dim)
	fixtureSeconds := time.Since(startFixture).Seconds()
	h, _, err := canonicalScalingCodeHeader(s, 5, 1, 1<<uint(2*s))
	if err != nil {
		t.Fatal(err)
	}
	width := uint64(h.ExtensionBytes)
	n := uint64(len(left))
	p, err := newFileFFTPlan(fileFFTOptions{Elements: n, Width: width, TileBytes: 8192 * width, TransposeEdge: 64, HostLimit: 4 << 20, FuseLevels: 3})
	if err != nil {
		t.Fatal(err)
	}
	m, err := cpp.NewWideMatrix(s, h.Polynomial, dim, dim/2)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	directory := filepath.Join(cache, fmt.Sprintf("s%d-dim%d", s, dim))
	if err = os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}
	inputBytes, spectrumBytes, wantBytes := fileFFTWordBytes(left, width), fileFFTWordBytes(spectrum, width), fileFFTWordBytes(want, width)
	sectionOffset := uint64(53) // Real canonical headers can leave unaligned sections.
	sourcePath := filepath.Join(directory, "spectrum-section.bin")
	if err = os.WriteFile(sourcePath, append(make([]byte, sectionOffset), spectrumBytes...), 0600); err != nil {
		t.Fatal(err)
	}
	source, err := os.Open(sourcePath)
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	if err = os.WriteFile(filepath.Join(directory, "input.bin"), inputBytes, 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(directory, "oracle.bin"), wantBytes, 0600); err != nil {
		t.Fatal(err)
	}
	cpu := cpuFileFFTBackend[Word](m, p, 4)
	var gpu *cuda.VectorPreparation
	defer func() {
		if gpu != nil {
			gpu.Close()
		}
	}()
	var samples []map[string]any
	for _, name := range []string{"cpu", "cuda-hybrid"} {
		backend := cpu
		var h2d, d2h, calls, fftPayload, fftDownload, fftCalls uint64
		product := func(a, b []Word) error {
			var e error
			switch x := any(a).(type) {
			case []uint32:
				_, e = m.Pointwise32(x, any(b).([]uint32), 4)
			case []uint64:
				_, e = m.Pointwise64(x, any(b).([]uint64), 4)
			}
			return e
		}
		if name == "cuda-hybrid" {
			base, e := NewBinaryField(s, h.Polynomial)
			if e != nil {
				t.Fatal(e)
			}
			tables := newBoundedPreparationProducts(base, 18)
			if tables == nil {
				t.Fatal("field tables")
			}
			gpu, e = cuda.NewVectorPreparation(cuda.PreparationOptions{Path: os.Getenv("PIR_GPU_PREPARATION_LIBRARY"), S: s, Polynomial: h.Polynomial, Delta: h.Delta, Omega: h.Omega, Logs: tables.log, Powers: tables.powers, Devices: []int{0}, MaxElements: n, DeviceBytes: 512 << 20}, p.TileWords)
			if e != nil {
				t.Fatal(e)
			}
			backend = hybridFileFFTBackend(cpu, gpu, width, &fftPayload, &fftDownload, &fftCalls)
			product = func(a, b []Word) error {
				h2d += 2 * uint64(len(a)) * width
				d2h += uint64(len(a)) * width
				calls++
				switch x := any(a).(type) {
				case []uint32:
					return gpu.Pointwise32(x, any(b).([]uint32))
				case []uint64:
					return gpu.Pointwise64(x, any(b).([]uint64))
				}
				return fmt.Errorf("product width")
			}
		}
		path := filepath.Join(directory, name+"-work.bin")
		if err = os.WriteFile(path, inputBytes, 0600); err != nil {
			t.Fatal(err)
		}
		work, e := os.OpenFile(path, os.O_RDWR, 0600)
		if e != nil {
			t.Fatal(e)
		}
		scratch, e := os.OpenFile(filepath.Join(directory, name+"-scratch.bin"), os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
		if e != nil {
			work.Close()
			t.Fatal(e)
		}
		label := fmt.Sprintf("s%d-dim%d-%s-product", s, dim, name)
		last := time.Now()
		start := last
		notice := func(phase string, done, total uint64) {
			if done == 0 || done == total || time.Since(last) >= 30*time.Second {
				streamTileEvent(label+"-"+phase, "progress", done, total, "phase-work", map[string]any{"elapsed_seconds": time.Since(start).Seconds()})
				last = time.Now()
			}
		}
		streamTileEvent(label, "started", 0, n, "values", nil)
		forward, e := applyFileFFT(p, work, scratch, false, backend, notice)
		if e != nil {
			work.Close()
			scratch.Close()
			t.Fatal(e)
		}
		point, e := filePointwise(work, source, sectionOffset, n, p.TileWords, 3*p.TileWords*width, product, func(done, total uint64) { notice("pointwise", done, total) })
		if e != nil {
			work.Close()
			scratch.Close()
			t.Fatal(e)
		}
		inverse, e := applyFileFFT(p, work, scratch, true, backend, notice)
		if e != nil {
			work.Close()
			scratch.Close()
			t.Fatal(e)
		}
		if e = work.Sync(); e != nil {
			work.Close()
			scratch.Close()
			t.Fatal(e)
		}
		seconds := time.Since(start).Seconds()
		hash, e := checkFileFFTSaved(path, wantBytes)
		if e != nil {
			work.Close()
			scratch.Close()
			t.Fatal(e)
		}
		owned := uint64(0)
		if gpu != nil {
			owned = gpu.OwnedBytes()
			if owned > 512<<20 {
				t.Fatal("owned device cap")
			}
		}
		samples = append(samples, map[string]any{"backend": name, "total_seconds": seconds, "pointwise_seconds": point.Pointwise.Seconds(), "pointwise_read_calls": point.ReadCalls, "pointwise_write_calls": point.WriteCalls, "pointwise_read_bytes": point.ReadBytes, "pointwise_write_bytes": point.WriteBytes, "fft_read_bytes": forward.ReadBytes + inverse.ReadBytes, "fft_write_bytes": forward.WriteBytes + inverse.WriteBytes, "output_sha256": hash, "oracle_matches": true, "owned_device_bytes": owned, "gpu_H2D_payload_bytes": h2d + fftPayload, "gpu_D2H_payload_bytes": d2h + fftDownload, "gpu_taylor_source_return_bytes_saved": fftPayload - fftDownload, "gpu_tile_calls": calls + fftCalls})
		streamTileEvent(label, "verified", n, n, "values", map[string]any{"total_seconds": seconds})
		work.Close()
		scratch.Close()
	}
	return map[string]any{"s": s, "dimension": dim, "elements": n, "width": width, "tile_words": p.TileWords, "section_offset": sectionOffset, "storage_host_payload_bytes": p.HostPayloadBytes, "pointwise_host_payload_bytes": 3 * p.TileWords * width, "fixture_seconds": fixtureSeconds, "samples": samples}
}

func TestStreamingFileProductIntegration(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_PRODUCT_OUT"), os.Getenv("PIR_STREAM_PRODUCT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit bounded spectrum-file product integration")
	}
	var cases []map[string]any
	for _, s := range []int{16, 18} {
		if s == 16 {
			cases = append(cases, measureStreamingFileProduct[uint32](t, s, 18, cache))
		} else {
			cases = append(cases, measureStreamingFileProduct[uint64](t, s, 18, cache))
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
