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
	"testing"
	"time"
)

type fileProductIntegrationOptions struct {
	FuseRows, InPlace, FieldPacking, ProfileCallbacks bool
	TileWords, Edge                                   uint64
	Fused                                             int
}

func measureStreamingFileProduct[Word transposeWord](t *testing.T, s, dim int, cache string, options ...fileProductIntegrationOptions) map[string]any {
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
	cfg := fileProductIntegrationOptions{TileWords: 8192, Edge: 64, Fused: 3}
	if len(options) > 1 {
		t.Fatal("product fixture options")
	}
	if len(options) == 1 {
		cfg = options[0]
	}
	fieldBits := 0
	if cfg.FieldPacking {
		fieldBits = 2 * s
	}
	p, err := newFileFFTPlan(fileFFTOptions{Elements: n, Width: width, TileBytes: cfg.TileWords * width, TransposeEdge: cfg.Edge, HostLimit: 4 << 20, FuseLevels: cfg.Fused, InPlace: cfg.InPlace, FieldBits: fieldBits})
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
	sourceBytes := append(make([]byte, sectionOffset), spectrumBytes...)
	if err = os.WriteFile(sourcePath, sourceBytes, 0600); err != nil {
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
	phaseTiles := uint64(3)
	if cfg.FieldPacking {
		phaseTiles++
	}
	if cfg.FuseRows {
		phaseTiles++
	}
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
		var callbackProfile *fileCallbackProfile
		if cfg.ProfileCallbacks {
			backend, callbackProfile = profileFileCallbacks(backend, false)
		}
		arithmetic := product
		var productCalls, productWords uint64
		product = func(left, right []Word) error {
			productCalls++
			productWords += uint64(len(left))
			return arithmetic(left, right)
		}
		path := filepath.Join(directory, name+"-work.bin")
		if err = writeFieldFFTFixture(path, inputBytes, fieldBits); err != nil {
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
		composition, e := fileSpectrumProduct(p, work, scratch, source, sectionOffset, backend, product, notice, cfg.FuseRows)
		if e != nil {
			work.Close()
			scratch.Close()
			t.Fatal(e)
		}
		forward, point, inverse := composition.Forward, composition.Product, composition.Inverse
		if e = work.Sync(); e != nil {
			work.Close()
			scratch.Close()
			t.Fatal(e)
		}
		seconds := time.Since(start).Seconds()
		decoded, e := readFieldFFTFixture(path, n*width, fieldBits)
		if e == nil && !bytes.Equal(decoded, wantBytes) {
			e = fmt.Errorf("product scalar oracle")
		}
		hash := fmt.Sprintf("%x", sha256.Sum256(decoded))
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
		sample := map[string]any{
			"backend": name, "total_seconds": seconds, "output_sha256": hash, "oracle_matches": true,
			"pointwise_seconds":    point.Pointwise.Seconds(),
			"pointwise_read_calls": point.ReadCalls, "pointwise_write_calls": point.WriteCalls,
			"pointwise_read_bytes": point.ReadBytes, "pointwise_write_bytes": point.WriteBytes,
			"fft_read_calls": forward.ReadCalls + inverse.ReadCalls, "fft_write_calls": forward.WriteCalls + inverse.WriteCalls,
			"fft_read_bytes": forward.ReadBytes + inverse.ReadBytes, "fft_write_bytes": forward.WriteBytes + inverse.WriteBytes,
			"owned_device_bytes": owned, "gpu_H2D_payload_bytes": h2d + fftPayload, "gpu_D2H_payload_bytes": d2h + fftDownload,
			"gpu_taylor_source_return_bytes_saved": fftPayload - fftDownload, "gpu_tile_calls": calls + fftCalls,
			"product_calls": productCalls, "product_words": productWords,
		}
		if callbackProfile != nil {
			sample["callbacks"] = callbackProfile.values()
		}
		if cfg.FuseRows {
			sample["fused_rows_product_seconds"] = point.Pointwise.Seconds()
			sample["pointwise_seconds"] = float64(0)
		}
		samples = append(samples, sample)
		streamTileEvent(label, "verified", n, n, "values", map[string]any{"total_seconds": seconds})
		work.Close()
		scratch.Close()
	}
	return map[string]any{
		"s": s, "dimension": dim, "elements": n, "width": width, "tile_words": p.TileWords, "section_offset": sectionOffset,
		"storage_host_payload_bytes": p.HostPayloadBytes, "pointwise_host_payload_bytes": phaseTiles * p.TileWords * width,
		"row_fusion": cfg.FuseRows, "in_place": cfg.InPlace, "field_storage_bits": fieldBits, "stored_width": p.Options.storedWidth(),
		"input_sha256":            fmt.Sprintf("%x", sha256.Sum256(inputBytes)),
		"oracle_sha256":           fmt.Sprintf("%x", sha256.Sum256(wantBytes)),
		"spectrum_section_sha256": fmt.Sprintf("%x", sha256.Sum256(sourceBytes)),
		"fixture_seconds":         fixtureSeconds, "samples": samples,
	}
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
