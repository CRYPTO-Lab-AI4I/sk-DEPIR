//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	cuda "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cuda"
)

func TestStreamingWorkspacePrefixReference(t *testing.T) {
	if os.Getenv("PIR_GPU_PREPARATION_LIBRARY") == "" {
		t.Skip("explicit CPU/GPU workspace reference")
	}
	checkWorkspacePrefix[uint32](t, 4)
	checkWorkspacePrefix[uint64](t, 18)
}

// A small domain inside either field makes independent quadratic convolution
// cheap. Partial capacities cut across packed field slots and operand views.
func checkWorkspacePrefix[Word transposeWord](t *testing.T, s int) {
	t.Helper()
	h, _, err := canonicalScalingCodeHeader(s, 5, 1, uint64(1)<<uint(2*s))
	if err != nil {
		t.Fatal(err)
	}
	base, err := NewBinaryField(s, h.Polynomial)
	if err != nil {
		t.Fatal(err)
	}
	p, m := make([]uint32, 13), make([]uint32, 13)
	p[0] = 1
	for j := 1; j < len(p); j++ {
		p[j] = uint32(j%7 + 1)
	}
	for j := range m {
		m[j] = uint32(j%11 + 1)
	}
	want := make([]Word, 256)
	for j, a := range p {
		for k, b := range m {
			if j+k < len(p) {
				want[j+k] ^= Word(base.Mul(a, b))
			}
		}
	}
	for _, packed := range []bool{false, true} {
		fieldBits := 0
		if packed {
			fieldBits = 2 * s
		}
		width := uint64(4)
		if s > 16 {
			width = 8
		}
		plan, err := newFileFFTPlan(fileFFTOptions{Elements: 32, Width: width, FieldBits: fieldBits, TileBytes: 32 * width, TransposeEdge: 2, HostLimit: 1 << 20, InPlace: true, FuseLevels: 1})
		if err != nil {
			t.Fatal(err)
		}
		cpu, product, closeCPU := coefficientCPUBackend[Word](t, h, plan)
		tables := newBoundedPreparationProducts(base, 18)
		gpu, err := cuda.NewVectorPreparation(cuda.PreparationOptions{Path: os.Getenv("PIR_GPU_PREPARATION_LIBRARY"), S: s, Polynomial: h.Polynomial, Delta: h.Delta, Omega: h.Omega, Logs: tables.log, Powers: tables.powers, Devices: []int{0}, MaxElements: 32, DeviceBytes: 512 << 20}, plan.TileWords)
		if err != nil {
			t.Fatal(err)
		}
		hybrid := cudaFileFFTBackend(cpu, gpu)
		gpuProduct := cudaFileProduct[Word](gpu)
		for _, backend := range []string{"cpu", "cuda"} {
			apply, mul := cpu, product
			if backend == "cuda" {
				apply, mul = hybrid, gpuProduct
			}
			for _, mode := range []struct {
				format string
				borrow bool
			}{{"serialized", false}, {"native", false}, {"native", true}} {
				format := mode.format
				capacities := []uint64{1, 7, 32*plan.Options.storedWidth() + 3, 256 * plan.Options.storedWidth()}
				if format == "native" {
					capacities = []uint64{width, 3 * width, 33 * width, 256 * width}
				}
				for _, capacity := range capacities {
					dir := t.TempDir()
					first, err := os.Create(filepath.Join(dir, "first"))
					if err != nil {
						t.Fatal(err)
					}
					second, err := os.Create(filepath.Join(dir, "second"))
					if err != nil {
						t.Fatal(err)
					}
					workspace := &coefficientWorkspace{borrow: mode.borrow, capacity: capacity, format: format, width: width, fieldBits: fieldBits, flushWords: 8}
					stats, err := filePrefixProductWorkspace(plan, 256, 13, s, first, second, bytes.NewReader(fileFFTWordBytes(p, 4)), bytes.NewReader(fileFFTWordBytes(m, 4)), apply, mul, nil, workspace)
					if err != nil {
						t.Fatal(s, packed, backend, capacity, err)
					}
					if err = workspace.finish(&stats, nil); err != nil {
						t.Fatal(err)
					}
					region, err := newFieldRegion(first, 0, 256*width, fieldBits)
					if err != nil {
						t.Fatal(err)
					}
					store := fileWordStore[Word]{file: region, raw: make([]byte, 256*width), width: width, stats: &fileFFTStats{}}
					got := make([]Word, 256)
					if err = store.Read(0, got); err != nil {
						t.Fatal(err)
					}
					for j := range got {
						if got[j] != want[j] {
							t.Fatal("independent prefix convolution", s, packed, backend, capacity, j)
						}
					}
					expectedFlush := capacity
					if format == "native" {
						expectedFlush = capacity / width * plan.Options.storedWidth()
					}
					if stats.Resident.LoadBytes != 0 || stats.Resident.FlushBytes != expectedFlush {
						t.Fatal("workspace lifetime", stats.Resident)
					}
					first.Close()
					second.Close()
				}
			}
		}
		gpu.Close()
		closeCPU()
	}
}

func TestStreamingWorkspaceCoefficientProfile(t *testing.T) { measureWorkspaceCoefficients(t, "") }
func TestStreamingNativeWorkspaceCoefficientProfile(t *testing.T) {
	measureWorkspaceCoefficients(t, "native")
	measureNativeFieldStores(t)
}

func TestStreamingBorrowWorkspaceCoefficientProfile(t *testing.T) {
	measureWorkspaceCoefficients(t, "borrow")
}

func measureWorkspaceCoefficients(t *testing.T, comparison string) {
	manifest, out, cache := os.Getenv("PIR_WORKSPACE_MANIFEST"), os.Getenv("PIR_WORKSPACE_OUT"), os.Getenv("PIR_WORKSPACE_CACHE")
	if manifest == "" || out == "" || cache == "" {
		t.Skip("explicit coefficient workspace comparison")
	}
	var input struct{ CodePath, MessagePath, CodeSHA256, OutputSHA256 string }
	raw, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &input); err != nil {
		t.Fatal(err)
	}
	code, err := openStreamingCode(input.CodePath, input.CodeSHA256, ScalingCodeLimits{1 << 20, 8 << 20}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer code.Close()
	if code.header.Spec.FieldDegree != 10 || code.header.N != 1<<20 {
		t.Fatal("bounded retained shape")
	}
	var rows []map[string]any
	type choice struct {
		name, scope, format string
		bytes               uint64
		borrow              bool
	}
	choices := []choice{{"file", "", "", 0, false}, {"transform-partial", "", "", 1 << 20, false}, {"pipeline-partial", "pipeline", "", 1 << 20, false}, {"transform-full", "", "", 3 << 20, false}, {"pipeline-full", "pipeline", "", 3 << 20, false}}
	if comparison == "native" {
		choices = []choice{{"serialized-partial", "pipeline", "serialized", 3 << 18, false}, {"native-partial-budget", "pipeline", "native", 3 << 18, false}, {"native-partial-coverage", "pipeline", "native", 1 << 20, false}, {"serialized-full", "pipeline", "serialized", 3 << 20, false}, {"native-full-budget", "pipeline", "native", 3 << 20, false}, {"native-full-coverage", "pipeline", "native", 4 << 20, false}}
	}
	if comparison == "borrow" {
		choices = []choice{{"partial-copy", "pipeline", "native", 1 << 20, false}, {"partial-borrow", "pipeline", "native", 1 << 20, true}, {"full-copy", "pipeline", "native", 4 << 20, false}, {"full-borrow", "pipeline", "native", 4 << 20, true}}
	}
	for _, choice := range choices {
		for _, backend := range []string{"cpu", "cuda"} {
			o := StreamingClientOptions{ResidentBorrow: choice.borrow, ResidentFormat: choice.format, ResidentScope: choice.scope, Backend: backend, Workers: 4, DiskMode: "reuse", FieldPacking: "byte", Prefix: StreamingTileOptions{TileBytes: 1 << 20, TransposeEdge: 512, FuseLevels: 8, TaylorReads: "coalesced", ResidentBytes: choice.bytes}, Full: StreamingTileOptions{TileBytes: 1 << 20, TransposeEdge: 512, FuseLevels: 8, TaylorReads: "coalesced", ResidentBytes: choice.bytes}, Output: StreamingOutputOptions{RecordPacking: "byte", Mode: "bucket", BucketBits: 8, TagBytes: 65536, BucketBytes: 4096, ChunkBytes: 65536}, HostBufferLimit: 32 << 20, BackendHostReserve: 8 << 20}
			if backend == "cuda" {
				o.GPUBlocks = true
				o.CUDAPath = os.Getenv("PIR_GPU_PREPARATION_LIBRARY")
				o.DeviceMemoryLimit = 512 << 20
				o.DeviceReserve = 64 << 20
			}
			p, err := PlanStreamingClient(code.header, o)
			if err != nil {
				t.Fatal(err)
			}
			setup := time.Now()
			owner, err := makeStreamingBackend[uint32](p.internal)
			if err != nil {
				t.Fatal(err)
			}
			setupSeconds := time.Since(setup).Seconds()
			dir := filepath.Join(cache, choice.name+"-"+backend)
			if err = os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			first, err := os.Create(filepath.Join(dir, "first"))
			if err != nil {
				t.Fatal(err)
			}
			second, err := os.Create(filepath.Join(dir, "second"))
			if err != nil {
				t.Fatal(err)
			}
			message, err := os.Open(input.MessagePath)
			if err != nil {
				t.Fatal(err)
			}
			reader, err := newPackedMessageReader(message, code.header.K, 10, p.internal.Prefix.TileWords, p.InputStagingBytes)
			if err != nil {
				t.Fatal(err)
			}
			started, last := time.Now(), time.Now()
			streamTileEvent(choice.name+"-"+backend, "started", 0, code.header.N, "coefficients", nil)
			stats, err := fileCyclicCoefficientsWorkspace(code, p.internal.Prefix, p.internal.Full, first, second, reader, owner.backend.Prefix, owner.backend.Full, owner.backend.PrefixProduct, owner.backend.FullProduct, func(stage string, done, total uint64) {
				if done == 0 || done == total || time.Since(last) >= 30*time.Second {
					streamTileEvent(choice.name+"-"+backend+"-"+stage, "progress", done, total, "phase-work", nil)
					last = time.Now()
				}
			}, coefficientMemory{bytes: p.ResidentPoolBytes, format: p.Options.ResidentFormat, borrow: p.Options.ResidentBorrow})
			if err != nil {
				t.Fatal(err)
			}
			if err = first.Sync(); err != nil {
				t.Fatal(err)
			}
			seconds := time.Since(started).Seconds()
			// Preserve coefficients before the independently checked canonical
			// output validation consumes workfiles. Neither is in the timer.
			if _, err = first.Seek(0, 0); err != nil {
				t.Fatal(err)
			}
			snapshot, err := os.Create(filepath.Join(dir, "coefficients.bin"))
			if err != nil {
				t.Fatal(err)
			}
			hash := sha256.New()
			if _, err = io.Copy(io.MultiWriter(snapshot, hash), first); err != nil {
				t.Fatal(err)
			}
			snapshot.Close()
			sink, err := os.Create(filepath.Join(dir, "encoded.bin"))
			if err != nil {
				t.Fatal(err)
			}
			verified, err := fileCanonicalPacked(p.internal.Output, first, second, sink, owner.backend.Tags, nil)
			if err != nil || verified.SHA256 != input.OutputSHA256 {
				t.Fatal("retained independent output oracle", err)
			}
			rows = append(rows, map[string]any{"case": choice.name, "backend": backend, "seconds": seconds, "setup_seconds": setupSeconds, "plan": p, "stats": stats, "coefficient_sha256": fmt.Sprintf("%x", hash.Sum(nil)), "output_sha256": verified.SHA256, "owned_device_bytes": owner.backend.OwnedDeviceBytes()})
			owner.close()
			first.Close()
			second.Close()
			message.Close()
			sink.Close()
			raw, err = json.MarshalIndent(rows, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(filepath.Join(out, "cases.json"), append(raw, '\n'), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
}
