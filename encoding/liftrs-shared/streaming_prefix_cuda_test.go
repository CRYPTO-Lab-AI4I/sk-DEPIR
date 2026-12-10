//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	cpp "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cpp"
	cuda "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cuda"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func measureFilePrefix[Word transposeWord](t *testing.T, s int, cache string) map[string]any {
	t.Helper()
	const k, l, n = 8193, 32768, 262144 // Prefix dimension15 deliberately has an odd split.
	h, f, err := canonicalScalingCodeHeader(s, 5, 1, 1<<uint(2*s))
	if err != nil {
		t.Fatal(err)
	}
	width := uint64(h.ExtensionBytes)
	plan, err := newFileFFTPlan(fileFFTOptions{Elements: l, Width: width, TileBytes: 4096 * width, TransposeEdge: 32, HostLimit: 4 << 20, FuseLevels: 3})
	if err != nil {
		t.Fatal(err)
	}
	polynomial, message := make([]byte, 4*k), make([]byte, 4*k)
	oracle := make([]Word, n)
	mask := uint32(1)<<uint(s) - 1
	terms := [][2]uint32{{0, 1}, {1, mask}, {k / 4, 7}}
	for _, term := range terms {
		binary.LittleEndian.PutUint32(polynomial[int(term[0])*4:], term[1])
	}
	for j := 0; j < k; j++ {
		binary.LittleEndian.PutUint32(message[j*4:], uint32(j+1)*0x9e3779b9&mask)
	}
	for _, term := range terms {
		for j := int(term[0]); j < k; j++ {
			oracle[j] ^= Word(f.mul(uint64(term[1]), uint64(binary.LittleEndian.Uint32(message[(j-int(term[0]))*4:]))))
		}
	}
	directory := filepath.Join(cache, fmt.Sprintf("s%d", s))
	if err = os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}
	pPath, mPath, oraclePath := filepath.Join(directory, "P.bin"), filepath.Join(directory, "message.bin"), filepath.Join(directory, "oracle.bin")
	if err = os.WriteFile(pPath, polynomial, 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(mPath, message, 0600); err != nil {
		t.Fatal(err)
	}
	expected := fileFFTWordBytes(oracle, width)
	if err = os.WriteFile(oraclePath, expected, 0600); err != nil {
		t.Fatal(err)
	}
	pSource, err := os.Open(pPath)
	if err != nil {
		t.Fatal(err)
	}
	defer pSource.Close()
	mSource, err := os.Open(mPath)
	if err != nil {
		t.Fatal(err)
	}
	defer mSource.Close()
	cpuOwner, err := cpp.NewWideMatrix(s, h.Polynomial, 15, 7)
	if err != nil {
		t.Fatal(err)
	}
	defer cpuOwner.Close()
	cpu := cpuFileFFTBackend[Word](cpuOwner, plan, 4)
	var gpu *cuda.VectorPreparation
	defer func() {
		if gpu != nil {
			gpu.Close()
		}
	}()
	var samples []map[string]any
	for _, name := range []string{"cpu", "cuda-hybrid"} {
		backend := cpu
		var fftBytes, fftDownload, fftCalls, h2d, d2h, productCalls uint64
		product := func(left, right []Word) error {
			var e error
			switch a := any(left).(type) {
			case []uint32:
				_, e = cpuOwner.Pointwise32(a, any(right).([]uint32), 4)
			case []uint64:
				_, e = cpuOwner.Pointwise64(a, any(right).([]uint64), 4)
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
			gpu, e = cuda.NewVectorPreparation(cuda.PreparationOptions{Path: os.Getenv("PIR_GPU_PREPARATION_LIBRARY"), S: s, Polynomial: h.Polynomial, Delta: h.Delta, Omega: h.Omega, Logs: tables.log, Powers: tables.powers, Devices: []int{0}, MaxElements: l, DeviceBytes: 512 << 20}, plan.TileWords)
			if e != nil {
				t.Fatal(e)
			}
			backend = hybridFileFFTBackend(cpu, gpu, width, &fftBytes, &fftDownload, &fftCalls)
			product = func(left, right []Word) error {
				h2d += 2 * uint64(len(left)) * width
				d2h += uint64(len(left)) * width
				productCalls++
				switch a := any(left).(type) {
				case []uint32:
					return gpu.Pointwise32(a, any(right).([]uint32))
				case []uint64:
					return gpu.Pointwise64(a, any(right).([]uint64))
				}
				return fmt.Errorf("prefix width")
			}
		}
		path, scratchPath := filepath.Join(directory, name+"-work.bin"), filepath.Join(directory, name+"-scratch.bin")
		first, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
		if e != nil {
			t.Fatal(e)
		}
		second, e := os.OpenFile(scratchPath, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
		if e != nil {
			first.Close()
			t.Fatal(e)
		}
		start, last := time.Now(), time.Now()
		label := fmt.Sprintf("s%d-%s-prefix", s, name)
		streamTileEvent(label, "started", 0, n, "values", nil)
		stats, e := filePrefixProduct(plan, n, k, s, first, second, pSource, mSource, backend, product, func(phase string, done, total uint64) {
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
		hash, e := checkFileFFTSaved(path, expected)
		if e != nil {
			first.Close()
			second.Close()
			t.Fatal(e)
		}
		info, e := second.Stat()
		if e != nil || info.Size() != n*int64(width) {
			t.Fatal("scratch backing changed", e)
		}
		owned := uint64(0)
		if gpu != nil {
			owned = gpu.OwnedBytes()
			if owned > 512<<20 {
				t.Fatal("device cap")
			}
		}
		samples = append(samples, map[string]any{"backend": name, "total_seconds": seconds, "pointwise_seconds": stats.Pointwise.Seconds(), "read_calls": stats.ReadCalls, "write_calls": stats.WriteCalls, "read_bytes": stats.ReadBytes, "write_bytes": stats.WriteBytes, "output_sha256": hash, "oracle_matches": true, "owned_device_bytes": owned, "gpu_H2D_payload_bytes": fftBytes + h2d, "gpu_D2H_payload_bytes": fftDownload + d2h, "gpu_taylor_source_return_bytes_saved": fftBytes - fftDownload, "gpu_tile_calls": fftCalls + productCalls, "work_bytes": n * width, "scratch_bytes": n * width})
		first.Close()
		second.Close()
		streamTileEvent(label, "verified", n, n, "values", map[string]any{"total_seconds": seconds})
	}
	return map[string]any{"s": s, "k": k, "prefix_elements": l, "full_elements": n, "width": width, "tile_words": plan.TileWords, "host_storage_peak_bytes": plan.HostPayloadBytes, "samples": samples}
}
func TestStreamingPrefixIntegration(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_PREFIX_OUT"), os.Getenv("PIR_STREAM_PREFIX_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit bounded CPU/CUDA two-file prefix integration")
	}
	var cases []map[string]any
	for _, s := range []int{16, 18} {
		if s == 16 {
			cases = append(cases, measureFilePrefix[uint32](t, s, cache))
		} else {
			cases = append(cases, measureFilePrefix[uint64](t, s, cache))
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
