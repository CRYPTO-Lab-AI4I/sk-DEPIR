//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	cpp "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cpp"
	cuda "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cuda"
)

func streamTileEvent(phase, event string, done, total uint64, unit string, fields map[string]any) {
	if fields == nil {
		fields = map[string]any{}
	}
	fields["utc"], fields["phase"], fields["event"] = time.Now().UTC().Format(time.RFC3339Nano), phase, event
	fields["completed"], fields["total"], fields["unit"] = done, total, unit
	_ = json.NewEncoder(os.Stdout).Encode(fields)
}

// A real file-fed dense tile, not a full domain. Decode/pack, local layout
// conversion, kernel, transfers and durable output write all lie inside timing.
func measureStreamingFileTile[Word transposeWord](t *testing.T, s int, cache string) map[string]any {
	t.Helper()
	h, _, err := canonicalScalingCodeHeader(s, 5, 1, 1<<uint(2*s))
	if err != nil {
		t.Fatal(err)
	}
	width := uint64(4)
	if s > 16 {
		width = 8
	}
	length, count := uint64(1)<<uint(s), uint64(32)
	words, workers := length*count, 8
	first := length - count // Tail rows exercise high s18 affine origins.
	base, err := NewBinaryField(s, h.Polynomial)
	if err != nil {
		t.Fatal(err)
	}
	tables := newBoundedPreparationProducts(base, 18)
	if tables == nil {
		t.Fatal("explicit field tables")
	}
	cpu, err := cpp.NewWideMatrix(s, h.Polynomial, 2*s, s)
	if err != nil {
		t.Fatal(err)
	}
	defer cpu.Close()
	gpu, err := cuda.NewVectorPreparation(cuda.PreparationOptions{Path: os.Getenv("PIR_GPU_PREPARATION_LIBRARY"), S: s, Polynomial: h.Polynomial, Delta: h.Delta, Omega: h.Omega, Logs: tables.log, Powers: tables.powers, Devices: []int{0}, MaxElements: h.N, DeviceBytes: 512 << 20}, words)
	if err != nil {
		t.Fatal(err)
	}
	defer gpu.Close()
	directory := filepath.Join(cache, fmt.Sprintf("s%d", s))
	if err = os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}
	raw := make([]byte, words*width)
	// Dense deterministic values; every coefficient is initialized. Data is
	// reproducible benchmark input, not a cryptographic randomness source.
	state := uint64(0x9e3779b97f4a7c15) + uint64(s)
	mask := uint64(1)<<uint(2*s) - 1
	for j := uint64(0); j < words; j++ {
		state ^= state << 13
		state ^= state >> 7
		state ^= state << 17
		if width == 4 {
			binary.LittleEndian.PutUint32(raw[j*width:], uint32(state&mask))
		} else {
			binary.LittleEndian.PutUint64(raw[j*width:], state&mask)
		}
	}
	source := filepath.Join(directory, "input.bin")
	if err = os.WriteFile(source, raw, 0600); err != nil {
		t.Fatal(err)
	}
	inputHash := fmt.Sprintf("%x", sha256.Sum256(raw))
	data := make([]Word, words)
	scratch := make([]uint64, uint64(workers)*length)
	applyCPU := func(tile []Word, columns, inverse bool, first, count uint64) error {
		var err error
		switch v := any(tile).(type) {
		case []uint32:
			_, err = cpu.ApplyVectors32(v, scratch, workers, columns, inverse, first, count)
		case []uint64:
			_, err = cpu.ApplyVectors64(v, scratch, workers, columns, inverse, first, count)
		}
		return err
	}
	applyGPU := func(tile []Word, columns, inverse bool, first, count uint64) error {
		switch v := any(tile).(type) {
		case []uint32:
			return gpu.ApplyParallel32(v, columns, inverse, first, count)
		case []uint64:
			return gpu.ApplyParallel64(v, columns, inverse, first, count)
		}
		return fmt.Errorf("unexpected tile width")
	}
	var records []map[string]any
	var reference string
	// Reverse order for the second sample. These are warm-source/local-metadata
	// measurements; label context/first-device-allocation effects separately.
	for repeat := 0; repeat < 2; repeat++ {
		backends := []string{"cpu", "cuda"}
		if repeat == 1 {
			backends = []string{"cuda", "cpu"}
		}
		for _, backend := range backends {
			apply := applyCPU
			if backend == "cuda" {
				apply = applyGPU
			}
			stamp := time.Now()
			label := fmt.Sprintf("s%d-%s-%d", s, backend, repeat)
			streamTileEvent(label, "started", 0, words, "values", nil)
			began := time.Now()
			input, err := os.Open(source)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = input.ReadAt(raw, 0); err != nil {
				t.Fatal(err)
			}
			input.Close()
			for j := range data {
				if width == 4 {
					data[j] = Word(binary.LittleEndian.Uint32(raw[uint64(j)*width:]))
				} else {
					data[j] = Word(binary.LittleEndian.Uint64(raw[uint64(j)*width:]))
				}
			}
			readDecode := time.Since(began)
			start := time.Now()
			if err = rankVectorRows(data, first, count, length, words, false, false, apply, func(phase string, done, total uint64) {
				streamTileEvent(label+"-"+phase, "progress", done, total, "vectors", nil)
			}); err != nil {
				t.Fatal(err)
			}
			operation := time.Since(start)
			start = time.Now()
			for j, v := range data {
				if width == 4 {
					binary.LittleEndian.PutUint32(raw[uint64(j)*width:], uint32(v))
				} else {
					binary.LittleEndian.PutUint64(raw[uint64(j)*width:], uint64(v))
				}
			}
			outPath := filepath.Join(directory, fmt.Sprintf("%s-%d.bin", backend, repeat))
			output, err := os.OpenFile(outPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = output.Write(raw); err != nil {
				t.Fatal(err)
			}
			if err = output.Sync(); err != nil {
				t.Fatal(err)
			}
			if err = output.Close(); err != nil {
				t.Fatal(err)
			}
			writePack := time.Since(start)
			total := time.Since(began)
			hash := fmt.Sprintf("%x", sha256.Sum256(raw))
			if reference == "" {
				reference = hash
			}
			if hash != reference {
				t.Fatal("dense CPU/CUDA output mismatch")
			}
			record := map[string]any{"backend": backend, "repeat": repeat, "read_decode_seconds": readDecode.Seconds(), "layout_operation_seconds": operation.Seconds(), "pack_write_sync_seconds": writePack.Seconds(), "total_seconds": total.Seconds(), "output_sha256": hash, "owned_device_bytes": gpu.OwnedBytes()}
			records = append(records, record)
			streamTileEvent(label, "completed", words, words, "values", map[string]any{"total_seconds": total.Seconds(), "elapsed_seconds": time.Since(stamp).Seconds()})
		}
	}
	return map[string]any{"s": s, "vector_length": length, "vectors": count, "workers": workers, "first": first, "tile_bytes": words * width, "scratch_bytes": uint64(len(scratch)) * 8, "input_sha256": inputHash, "samples": records, "scope": "dense file-fed row-tile comparison, warm local input; no full FFT/SSD encoder, packing/upload or consumer GPU baseline"}
}

func TestStreamingDenseFileTiles(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_TILE_OUT"), os.Getenv("PIR_STREAM_TILE_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit bounded CPU/CUDA file-tile comparison")
	}
	results := []map[string]any{measureStreamingFileTile[uint32](t, 16, cache), measureStreamingFileTile[uint64](t, 18, cache)}
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(out, "dense-tiles.json"), append(data, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}
