//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// Hash in bounded chunks;do not add a byte copy of the largest caller batch.
func geometryHash(data []uint64) string {
	hash := sha256.New()
	raw := make([]byte, 64<<10)
	for len(data) > 0 {
		count := min(len(data), len(raw)/8)
		for j, v := range data[:count] {
			binary.LittleEndian.PutUint64(raw[j*8:], v)
		}
		hash.Write(raw[:count*8])
		data = data[count:]
	}
	return fmt.Sprintf("%x", hash.Sum(nil))
}

func checkGeometryHorner(t *testing.T, field wideOrbitField, input, output []uint64, s int, columns bool, first, count uint64) {
	t.Helper()
	length := uint64(1) << uint(s)
	for _, vector := range []uint64{0, count - 1} {
		for _, point := range []uint64{0, length - 1} {
			x := point
			if !columns {
				x ^= (first + vector) << uint(s)
			}
			// At the full split s,the row subspace is GF(2^s),whose monic
			// polynomial is X^(2^s)+X. Applied to b*Y it gives b,so column
			// coordinates are the canonical base-field powers as well.
			var want uint64
			for k := length; k > 0; k-- {
				want = field.mul(want, x) ^ input[(k-1)*count+vector]
			}
			if output[point*count+vector] != want {
				t.Fatal("independent full-geometry Horner", s, columns, first, vector, point)
			}
		}
	}
}

// Geometry metadata is shared by callback-only and private-file phase probes.
// The domain is virtual; only bounded caller batches are allocated.
func geometryPlan(t *testing.T, s int, words uint64, arithmetic, codec string) (fileClientPlan, wideOrbitField, float64) {
	t.Helper()
	n := uint64(1) << uint(2*s)
	headerStart := time.Now()
	h, field, err := canonicalScalingCodeHeader(s, 5, 1, n)
	if err != nil {
		t.Fatal(err)
	}
	fieldSetup := time.Since(headerStart).Seconds()
	phase := func(elements uint64) fileFFTPlan {
		p, e := newFileFFTPlan(fileFFTOptions{Elements: elements, Width: 8, FieldBits: 2 * s, InPlace: true, TileBytes: words * 8, VectorWords: words, TransposeEdge: 256, FuseLevels: 0, TaylorReads: "coalesced", HostLimit: 1 << 30})
		if e != nil {
			t.Fatal(e)
		}
		return p
	}
	workers, workerErr := coupledProfileWorkers()
	if workerErr != nil {
		t.Fatal(workerErr)
	}
	plan := fileClientPlan{Header: h, Options: fileClientOptions{CPUArithmetic: arithmetic, Workers: workers, BackendHostReserve: 64 << 20, CUDAPath: os.Getenv("PIR_GPU_PREPARATION_LIBRARY"), GPUBlocks: true, DeviceLimit: 512 << 20, DeviceReserve: 64 << 20}, Prefix: phase(n / 2), Full: phase(n), DevicePayloadBytes: 512 << 20}
	if codec != "" {
		plan.Options.FieldPacking = "byte"
		plan.Options.FieldCodec = codec
	}
	return plan, field, fieldSetup
}

func profileVectorGeometry(t *testing.T, s int, words uint64, out string, rows *[]map[string]any, phaseMode ...vectorPhaseMode) {
	t.Helper()
	if len(phaseMode) > 1 {
		t.Fatal("one optional file-phase policy")
	}
	arithmetic, codec := os.Getenv("PIR_VECTOR_CPU_ARITHMETIC"), ""
	if len(phaseMode) > 0 {
		arithmetic, codec = phaseMode[0].Arithmetic, phaseMode[0].Codec
	}
	plan, field, fieldSetup := geometryPlan(t, s, words, arithmetic, codec)
	n := plan.Header.N
	if len(phaseMode) > 0 {
		plan.Options.VectorLayout = phaseMode[0].Layout
	}
	plan.Options.Backend = "cpu"
	started := time.Now()
	cpu, err := makeStreamingBackend[uint64](plan)
	if err != nil {
		t.Fatal(err)
	}
	defer cpu.close()
	cpuSetup := time.Since(started).Seconds()
	plan.Options.Backend = "cuda"
	started = time.Now()
	gpu, err := makeStreamingBackend[uint64](plan)
	if err != nil {
		t.Fatal(err)
	}
	defer gpu.close()
	gpuSetup := time.Since(started).Seconds()
	length := uint64(1) << uint(s)
	count := words / length
	for _, columns := range []bool{false, true} {
		for _, first := range []uint64{0, length - count} {
			input := make([]uint64, words)
			state := uint64(0x9e3779b97f4a7c15) + uint64(s) + words + first
			for j := range input {
				state ^= state << 13
				state ^= state >> 7
				state ^= state << 17
				input[j] = state & (n - 1)
			}
			inputHash := geometryHash(input)
			reference, data := slices.Clone(input), slices.Clone(input)
			var samples []map[string]any
			apply := func(owner streamingBackendOwner[uint64], values []uint64, inverse bool) {
				label := fmt.Sprintf("geometry-s%d-%d-%t-%d-%s-%t", s, words, columns, first, owner.backend.Name, inverse)
				if len(phaseMode) > 0 {
					label = phaseMode[0].Arithmetic + "-" + phaseMode[0].Codec + "-" + phaseMode[0].Layout + "-" + label
				}
				streamTileEvent(label, "started", 0, words, "elements", nil)
				start := time.Now()
				var e error
				var phase map[string]any
				elapsed := 0.0
				if len(phaseMode) > 0 {
					phase = measureVectorFilePhase(t, owner, values, s, columns, inverse, first, count)
					elapsed = phase["phase_seconds"].(float64)
				} else {
					e = owner.backend.Full.Vectors(values, columns, inverse, first, count)
					elapsed = time.Since(start).Seconds()
				}
				if e != nil {
					t.Fatal(e)
				}
				streamTileEvent(label, "completed", words, words, "elements", nil)
				sample := map[string]any{"backend": owner.backend.Name, "inverse": inverse, "seconds": elapsed, "sha256": geometryHash(values), "owned_device_bytes": owner.backend.OwnedDeviceBytes(), "owned_host_metadata_bytes": owner.hostBytes}
				if phase != nil {
					sample["file_phase"] = phase
				}
				samples = append(samples, sample)
			}
			apply(cpu, reference, false)
			apply(gpu, data, false)
			if !slices.Equal(reference, data) {
				t.Fatal("CPU/GPU full-geometry forward", s, words, columns, first)
			}
			checkGeometryHorner(t, field, input, reference, s, columns, first, count)
			// Retain a modest reusable input/forward reference per field/mode.
			// Larger cases retain deterministic seeds and full hashes rather
			// than three copies of every64-MiB batch in the storage budget.
			if words == 1<<20 && !columns && first == 0 {
				cache := os.Getenv("PIR_STREAM_FFT_CACHE")
				for name, values := range map[string][]uint64{"input": input, "forward": reference} {
					path := filepath.Join(cache, fmt.Sprintf("s%d-%s.bin", s, name))
					if e := os.WriteFile(path, fileFFTWordBytes(values, 8), 0600); e != nil {
						t.Fatal(e)
					}
				}
			}
			apply(cpu, reference, true)
			apply(gpu, data, true)
			if !slices.Equal(reference, input) || !slices.Equal(data, input) {
				t.Fatal("full-geometry inverse", s, words, columns, first)
			}
			row := map[string]any{"workers": plan.Options.Workers, "cpu_arithmetic": plan.Options.CPUArithmetic, "s": s, "dimension": 2 * s, "vector_length": length, "count": count, "first": first, "columns": columns, "words": words, "principal_data_bytes": 3 * words * 8, "input_sha256": inputHash, "samples": samples, "cpu_setup_seconds": cpuSetup, "gpu_setup_seconds": gpuSetup, "field_setup_seconds": fieldSetup, "horner_matches": true, "inverse_matches": true, "scope": "Actual full-domain vector geometry,bounded caller batch;not complete FFT/database/streamed I/O"}
			if len(phaseMode) > 0 {
				row["field_codec"] = codec
				row["vector_layout"] = plan.Options.VectorLayout
				if row["vector_layout"] == "" {
					row["vector_layout"] = "scalar"
				}
				row["file_phase"] = true
				row["phase_staging_bytes"] = words * 21
				row["scope"] = "Actual full-domain vector geometry with private byte-file I/O/layout/callback/write;bounded batch,not complete FFT/database"
			}
			*rows = append(*rows, row)
			raw, e := json.MarshalIndent(*rows, "", "  ")
			if e != nil {
				t.Fatal(e)
			}
			if e = os.WriteFile(filepath.Join(out, "cases.json"), append(raw, '\n'), 0600); e != nil {
				t.Fatal(e)
			}
			if len(phaseMode) > 0 {
				streamTileEvent("vector-file-phase", "verified", uint64(len(*rows)), 32, "cases", nil)
			}
		}
	}
}

// Real vector lengths and end-of-domain row origins without allocating N values.
// The two modes compile the same fixture;Go Horner and CPU/GPU/inverse hashes
// independently check each bounded batch. Setup/hashing/oracles are outside calls.
func TestStreamingVectorGeometryProfile(t *testing.T) {
	out := os.Getenv("PIR_STREAM_FFT_OUT")
	if out == "" {
		t.Skip("explicit bounded full-geometry CPU/GPU vectors")
	}
	var rows []map[string]any
	// Admit/check both full geometries with the smaller batch before growing it.
	for _, words := range []uint64{1 << 20, 1 << 23} {
		for _, s := range []int{17, 18} {
			profileVectorGeometry(t, s, words, out, &rows)
		}
	}
}
