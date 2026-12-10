//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"encoding/json"
	"fmt"
	cuda "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cuda"
	"io"
	"math/bits"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type coefficientFixtureOptions struct {
	FieldPacking  bool
	RecordPacking string
	DiskReuse     bool
	PackedInput   bool
	CompleteMode  string
	Managed       bool
}

func measureVerifiedFileCoefficients(t *testing.T, s int, cache string, options ...coefficientFixtureOptions) map[string]any {
	t.Helper()
	label := fmt.Sprintf("s%d-coefficients", s)
	setup := time.Now()
	streamTileEvent(label+"-fixture", "started", 0, 1, "fixtures", nil)
	reference, raw, message, want := coefficientFileFixture(t, s)
	fixtureSeconds := time.Since(setup).Seconds()
	streamTileEvent(label+"-fixture", "completed", 1, 1, "fixtures", map[string]any{"total_seconds": fixtureSeconds})
	directory := filepath.Join(cache, fmt.Sprintf("s%d", s))
	if err := os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}
	codePath, messagePath, oraclePath := filepath.Join(directory, "online.bin"), filepath.Join(directory, "message.bin"), filepath.Join(directory, "oracle.bin")
	if err := os.WriteFile(codePath, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(messagePath, message, 0600); err != nil {
		t.Fatal(err)
	}
	expected := fileFFTWordBytes(want, 4)
	if err := os.WriteFile(oraclePath, expected, 0600); err != nil {
		t.Fatal(err)
	}
	verifyStart := time.Now()
	code, err := openStreamingCode(codePath, codeDigest(raw), ScalingCodeLimits{uint64(len(want)), uint64(len(raw))}, func(done, total uint64) {
		streamTileEvent(label+"-verify-bytes", "progress", done, total, "bytes-read", nil)
	})
	if err != nil {
		t.Fatal(err)
	}
	defer code.Close()
	verificationSeconds := time.Since(verifyStart).Seconds()
	h := code.header
	option := coefficientFixtureOptions{}
	if len(options) > 0 {
		option = options[0]
	}
	usePacked := option.PackedInput
	inputPath := messagePath
	if usePacked {
		inputPath = filepath.Join(directory, "message-packed.bin")
		writePackedMessageFixture(t, inputPath, message, s)
	}
	messageFile, err := os.Open(inputPath)
	if err != nil {
		t.Fatal(err)
	}
	defer messageFile.Close()
	var source io.ReaderAt = messageFile
	var packed *packedMessageReader
	l := uint64(1) << uint(bits.Len64(2*h.K-2))
	fieldBits := 0
	if option.FieldPacking {
		fieldBits = 2 * s
	}
	prefix, err := newFileFFTPlan(fileFFTOptions{FieldBits: fieldBits, InPlace: option.DiskReuse, Elements: l, Width: 4, TileBytes: 1024, TransposeEdge: 16, HostLimit: 1 << 20, FuseLevels: 1})
	if err != nil {
		t.Fatal(err)
	}
	full, err := newFileFFTPlan(fileFFTOptions{FieldBits: fieldBits, InPlace: option.DiskReuse, Elements: h.N, Width: 4, TileBytes: 2048, TransposeEdge: 16, HostLimit: 1 << 20, FuseLevels: 1})
	if err != nil {
		t.Fatal(err)
	}
	if usePacked {
		packed, err = newPackedMessageReader(messageFile, h.K, s, prefix.TileWords, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		source = packed
	}
	pre, preProduct, closePre := coefficientCPUBackend[uint32](t, h, prefix)
	defer closePre()
	all, allProduct, closeAll := coefficientCPUBackend[uint32](t, h, full)
	defer closeAll()
	var samples []map[string]any
	var gpuPre, gpuFull *cuda.VectorPreparation
	defer func() {
		if gpuPre != nil {
			gpuPre.Close()
		}
		if gpuFull != nil {
			gpuFull.Close()
		}
	}()
	for _, name := range []string{"cpu", "cuda-hybrid"} {
		preBackend, allBackend := pre, all
		preMul, allMul := preProduct, allProduct
		var fftBytes, fftDownload, fftCalls, h2d, d2h, productCalls uint64
		backendName := "cpu"
		if name == "cuda-hybrid" {
			backendName = "cuda"
		}
		var clientPlan fileClientPlan
		if option.CompleteMode != "" {
			opts := smallClientOptions(h, backendName, prefix, full, option.CompleteMode)
			if option.DiskReuse {
				opts.DiskMode = "reuse"
				opts.Output.Consume = true
				opts.Output.RecordPacking = option.RecordPacking
				if option.FieldPacking {
					opts.FieldPacking = "byte"
					opts.Output.FieldBits = 2 * s
				}
			}
			clientPlan, err = newFileClientPlan(h, opts)
			if err != nil {
				t.Fatal(err)
			}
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
			makeGPU := func(plan fileFFTPlan) *cuda.VectorPreparation {
				owner, e := cuda.NewVectorPreparation(cuda.PreparationOptions{Path: os.Getenv("PIR_GPU_PREPARATION_LIBRARY"), S: s, Polynomial: h.Polynomial, Delta: h.Delta, Omega: h.Omega, Logs: tables.log, Powers: tables.powers, Devices: []int{0}, MaxElements: plan.Options.Elements, DeviceBytes: 512 << 20}, plan.TileWords)
				if e != nil {
					t.Fatal(e)
				}
				return owner
			}
			gpuPre, gpuFull = makeGPU(prefix), makeGPU(full)
			preBackend = hybridFileFFTBackend(pre, gpuPre, 4, &fftBytes, &fftDownload, &fftCalls)
			allBackend = hybridFileFFTBackend(all, gpuFull, 4, &fftBytes, &fftDownload, &fftCalls)
			product := func(owner *cuda.VectorPreparation) func([]uint32, []uint32) error {
				return func(a, b []uint32) error {
					h2d += 2 * uint64(len(a)) * 4
					d2h += uint64(len(a)) * 4
					productCalls++
					return owner.Pointwise32(a, b)
				}
			}
			preMul, allMul = product(gpuPre), product(gpuFull)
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

		if option.CompleteMode != "" {
			tags, closeTags := nativeCanonicalTags[uint32](t, h)
			owned := func() uint64 {
				if gpuPre == nil {
					return 0
				}
				return gpuPre.OwnedBytes() + gpuFull.OwnedBytes()
			}
			last := time.Now()
			notice := func(phase string, done, total uint64) {
				if done == 0 || done == total || time.Since(last) >= 30*time.Second {
					streamTileEvent(label+"-"+name+"-"+phase, "progress", done, total, "phase-work", nil)
					last = time.Now()
				}
			}
			calls := 0
			encode := func(sink *os.File) (fileClientStats, error) {
				calls++
				return runFileClient(clientPlan, code, packed, first, second, sink, fileClientBackend[uint32]{Name: backendName, Prefix: preBackend, Full: allBackend, PrefixProduct: preMul, FullProduct: allMul, Tags: tags, OwnedDeviceBytes: owned}, notice)
			}
			sinkPath := filepath.Join(directory, name+"-packed.bin")
			var stats fileClientStats
			var managed, recovered managedClientResult
			if option.Managed {
				session := filepath.Join(directory, name+"-session")
				revision := os.Getenv("PIR_STREAM_CLIENT_REVISION")
				managed, e = manageClientOutput(clientPlan, code, packed, session, revision, false, encode, notice)
				if e == nil {
					saveCanonicalEvidence(t, fmt.Sprintf("managed-s%d-%s-encoded.json", s, name), managed)
					recovered, e = manageClientOutput(clientPlan, code, packed, session, revision, true, nil, notice)
				}
				stats, sinkPath = managed.Stats, managed.Path
				if e == nil && (!recovered.Recovered || calls != 1 || recovered.Stats.SHA256 != stats.SHA256) {
					e = fmt.Errorf("managed recovery reran/lost encoding")
				}
			} else {
				sink, openErr := os.OpenFile(sinkPath, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
				if openErr != nil {
					t.Fatal(openErr)
				}
				stats, e = encode(sink)
				closeErr := sink.Close()
				if e == nil {
					e = closeErr
				}
			}
			closeTags()
			firstErr, secondErr := first.Close(), second.Close()
			if e != nil {
				t.Fatal(e)
			}
			if firstErr != nil || secondErr != nil {
				t.Fatal(firstErr, secondErr)
			}
			hash, e := checkFileFFTSaved(sinkPath, packedCoefficientOracle(t, h, want))
			if e != nil || hash != stats.SHA256 {
				t.Fatal("complete packed oracle", e)
			}
			sample := map[string]any{"backend": name, "plan": clientPlan, "stats": stats, "owned_device_bytes": owned(), "oracle_matches": true, "output_sha256": hash}
			if option.Managed {
				sample["managed"], sample["recovery"], sample["encode_calls"] = managed, recovered, calls
			}
			samples = append(samples, sample)
			saveCanonicalEvidence(t, fmt.Sprintf("complete-s%d-partial.json", s), samples)
			continue
		}

		inputReadCalls, inputReadBytes := uint64(0), uint64(0)
		if packed != nil {
			inputReadCalls, inputReadBytes = packed.ReadCalls, packed.ReadBytes
		}
		start, last := time.Now(), time.Now()
		phase := label + "-" + name
		streamTileEvent(phase, "started", 0, h.N, "coefficients", nil)
		stats, e := fileCyclicCoefficients(code, prefix, full, first, second, source, preBackend, allBackend, preMul, allMul, func(stage string, done, total uint64) {
			if done == 0 || done == total || time.Since(last) >= 30*time.Second {
				streamTileEvent(phase+"-"+stage, "progress", done, total, "phase-work", map[string]any{"elapsed_seconds": time.Since(start).Seconds()})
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
		owned := uint64(0)
		if gpuPre != nil {
			owned = gpuPre.OwnedBytes() + gpuFull.OwnedBytes()
			if owned > 512<<20 {
				t.Fatal("aggregate owned GPU cap")
			}
		}
		physicalCalls, physicalBytes := uint64(0), uint64(0)
		if packed != nil {
			physicalCalls, physicalBytes = packed.ReadCalls-inputReadCalls, packed.ReadBytes-inputReadBytes
		}
		samples = append(samples, map[string]any{"packed_input_read_calls": physicalCalls, "packed_input_read_bytes": physicalBytes, "backend": name, "total_seconds": seconds, "read_calls": stats.ReadCalls, "write_calls": stats.WriteCalls, "read_bytes": stats.ReadBytes, "write_bytes": stats.WriteBytes, "gpu_H2D_payload_bytes": fftBytes + h2d, "gpu_D2H_payload_bytes": fftDownload + d2h, "gpu_taylor_source_return_bytes_saved": fftBytes - fftDownload, "gpu_tile_calls": fftCalls + productCalls, "owned_device_bytes": owned, "output_sha256": hash, "oracle_matches": true})
		first.Close()
		second.Close()
		streamTileEvent(phase, "verified", h.N, h.N, "coefficients", map[string]any{"total_seconds": seconds})
	}
	// Retain genuine generator polynomial for independent reproduction of oracle.
	generator := fileFFTWordBytes(reference.g, 4)
	if err = os.WriteFile(filepath.Join(directory, "G.bin"), generator, 0600); err != nil {
		t.Fatal(err)
	}
	inputBytes, staging := uint64(len(message)), uint64(0)
	if packed != nil {
		inputBytes, staging = packed.packedBytes, uint64(len(packed.scratch))
	}
	return map[string]any{"packed_input": usePacked, "input_bytes": inputBytes, "input_staging_bytes": staging, "s": s, "t": 4, "k": h.K, "n": h.N, "prefix_elements": l, "code_bytes": h.Bytes, "code_sha256": codeDigest(raw), "code_verification_seconds": verificationSeconds, "fixture_seconds": fixtureSeconds, "samples": samples}
}
func TestStreamingVerifiedCoefficientsIntegration(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_COEFFICIENTS_OUT"), os.Getenv("PIR_STREAM_COEFFICIENTS_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit verified-code CPU/CUDA coefficients integration")
	}
	var cases []map[string]any
	for _, s := range []int{4, 6} {
		cases = append(cases, measureVerifiedFileCoefficients(t, s, cache))
		data, err := json.MarshalIndent(cases, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(out, "cases.json"), append(data, '\n'), 0600); err != nil {
			t.Fatal(err)
		}
	}
}
