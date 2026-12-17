//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	cpp "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cpp"
	cuda "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cuda"
)

func unionGPUTarget[Word transposeWord](owner *cuda.VectorPreparation, data []Word, p rankTaylorPlan, t taylorTicket, compact bool) error {
	tile := cuda.TaylorTile{Level: p.Level, Quotient: p.Quotient, Block: t.Block, First: t.First, Count: t.Count}
	switch v := any(data).(type) {
	case []uint32:
		if compact {
			return owner.TaylorUnion32(v, tile)
		}
		return owner.Taylor32(v, tile)
	case []uint64:
		if compact {
			return owner.TaylorUnion64(v, tile)
		}
		return owner.Taylor64(v, tile)
	}
	return fmt.Errorf("union GPU slot width")
}

func measureUnionTargets[Word transposeWord](t *testing.T, s, dimension int, capacity uint64, out string, rows *[]map[string]any) {
	t.Helper()
	h, _, err := canonicalScalingCodeHeader(s, 5, 1, 1<<uint(2*s))
	if err != nil {
		t.Fatal(err)
	}
	// The reference is always portable. Timing uses the validated explicit fast
	// policy when available; the recorded mode prevents a silent baseline change.
	split := dimension / 2
	field, poly := unionGoPolynomial(t, s, split, h.Polynomial)
	reference, err := cpp.NewWideMatrixWithArithmetic(s, h.Polynomial, dimension, split, "portable")
	if err != nil {
		t.Fatal(err)
	}
	defer reference.Close()
	mode := "portable"
	if cpp.CPUArithmeticAvailable("clmul") {
		mode = "clmul"
	}
	cpu, err := cpp.NewWideMatrixWithArithmetic(s, h.Polynomial, dimension, split, mode)
	if err != nil {
		t.Fatal(err)
	}
	defer cpu.Close()
	base, err := NewBinaryField(s, h.Polynomial)
	if err != nil {
		t.Fatal(err)
	}
	tables := newBoundedPreparationProducts(base, 18)
	gpu, err := cuda.NewVectorPreparation(cuda.PreparationOptions{Path: os.Getenv("PIR_GPU_PREPARATION_LIBRARY"), S: s, Polynomial: h.Polynomial, Delta: h.Delta, Omega: h.Omega, Logs: tables.log, Powers: tables.powers, Devices: []int{0}, MaxElements: 1 << uint(dimension), DeviceBytes: 512 << 20}, capacity)
	if err != nil {
		t.Fatal(err)
	}
	defer gpu.Close()
	packed := make([]Word, capacity)
	compact := make([]Word, capacity)
	staging := make([]Word, capacity)
	var label string
	for _, level := range []int{(dimension - split) / 2, dimension - split - 1} {
		terms, err := reference.TaylorDegrees(level)
		if err != nil {
			t.Fatal(err)
		}
		deviceTerms, err := gpu.TaylorDegrees(level)
		if err != nil || !slices.Equal(terms, deviceTerms) {
			t.Fatal("union degree metadata", err)
		}
		for _, quotient := range []bool{false, true} {
			p := rankTaylorPlan{Operation: 1, Domain: 1 << uint(dimension), Columns: 1 << uint(split), Capacity: capacity, Ranks: 1, Level: level, Degrees: terms, Quotient: quotient}
			half, minimum, maximum, span, err := p.validate()
			if err != nil {
				t.Fatal(err)
			}
			begin, end := minimum, half
			if quotient {
				begin, end = 0, maximum
			}
			for position := 0; position < 2; position++ {
				first := begin
				if position == 1 {
					first = max(begin, end-min(span, end-begin))
				}
				ticket := taylorTicket{Block: p.Domain - 2*half, First: first, Count: min(span, end-first)}
				words := ticket.Count * uint64(len(terms)+1)
				expected := make([]Word, words)
				read := unionSource[Word](s)
				if err = readTaylorSnapshot(p, ticket, 0, half, expected, read); err != nil {
					t.Fatal(err)
				}
				if err = unionCPUTarget(reference, expected, p, ticket, false); err != nil {
					t.Fatal(err)
				}
				for _, j := range []uint64{0, ticket.Count / 2, ticket.Count - 1} {
					if expected[j] != unionGoTarget[Word](field, poly, p, ticket, j) {
						t.Fatal("independent scalar Go target", s, dimension, level, quotient, j)
					}
				}
				wantHash := fmt.Sprintf("%x", sha256.Sum256(fileFFTWordBytes(expected[:ticket.Count], uint64(h.ExtensionBytes))))
				if out != "" && level == (dimension-split)/2 && !quotient && position == 0 {
					path := filepath.Join(os.Getenv("PIR_STREAM_FFT_CACHE"), fmt.Sprintf("expected-s%d-d%d.bin", s, dimension))
					if e := os.WriteFile(path, fileFFTWordBytes(expected[:ticket.Count], uint64(h.ExtensionBytes)), 0600); e != nil {
						t.Fatal(e)
					}
				}
				label = fmt.Sprintf("union-s%d-d%d-l%d-q%t-pos%d", s, dimension, level, quotient, position)
				streamTileEvent(label, "started", uint64(len(*rows)), 48, "window-cases", nil)
				var samples []map[string]any
				for repeat := 0; repeat < 2; repeat++ {
					variants := []struct {
						backend string
						union   bool
					}{{"cpu", false}, {"cpu", true}, {"cuda", false}, {"cuda", true}}
					if repeat == 1 {
						slices.Reverse(variants)
					}
					for _, variant := range variants {
						buffer := packed
						if variant.union {
							buffer = compact
						}
						var used uint64 = words
						started := time.Now()
						if variant.union {
							used, err = readTaylorUnionSnapshot(p, ticket, 0, half, buffer, read)
						} else {
							clear(buffer[:words])
							err = readCoalescedTaylorSnapshot(p, ticket, 0, half, buffer, staging, read)
						}
						assembly := time.Since(started).Seconds()
						if err != nil {
							t.Fatal(err)
						}
						suffix := slices.Clone(buffer[ticket.Count:used])
						began := time.Now()
						if variant.backend == "cpu" {
							err = unionCPUTarget(cpu, buffer[:used], p, ticket, variant.union)
						} else {
							err = unionGPUTarget(gpu, buffer[:used], p, ticket, variant.union)
						}
						apply := time.Since(began).Seconds()
						if err != nil {
							t.Fatal(err)
						}
						hash := fmt.Sprintf("%x", sha256.Sum256(fileFFTWordBytes(buffer[:ticket.Count], uint64(h.ExtensionBytes))))
						if hash != wantHash || !slices.Equal(buffer[ticket.Count:used], suffix) {
							t.Fatal("union full target/source preservation", label, variant, repeat)
						}
						// Reject malformed payloads before host mutation on both paths. These
						// checks are outside timings and include an unaligned global block.
						if variant.union && repeat == 0 {
							invalid := ticket
							invalid.Block++
							before := slices.Clone(buffer[:used])
							if variant.backend == "cpu" {
								err = unionCPUTarget(cpu, buffer[:used], p, invalid, true)
							} else {
								err = unionGPUTarget(gpu, buffer[:used], p, invalid, true)
							}
							if err == nil || !slices.Equal(before, buffer[:used]) {
								t.Fatal("invalid union block mutated host")
							}
							badPlan := p
							badPlan.Level = 1 << 32
							if variant.backend == "cpu" {
								err = unionCPUTarget(cpu, buffer[:used], badPlan, ticket, true)
							} else {
								err = unionGPUTarget(gpu, buffer[:used], badPlan, ticket, true)
							}
							if err == nil || !slices.Equal(before, buffer[:used]) {
								t.Fatal("overflowed union level accepted/mutated host")
							}

							if variant.backend == "cpu" {
								err = unionCPUTarget(cpu, buffer[:used-1], p, ticket, true)
							} else {
								err = unionGPUTarget(gpu, buffer[:used-1], p, ticket, true)
							}
							if err == nil || !slices.Equal(before, buffer[:used]) {
								t.Fatal("invalid union length mutated host")
							}
							if s != 16 {
								buffer[0] = Word(uint64(1) << uint(2*s))
								bad := slices.Clone(buffer[:used])
								if variant.backend == "cpu" {
									err = unionCPUTarget(cpu, buffer[:used], p, ticket, true)
								} else {
									err = unionGPUTarget(gpu, buffer[:used], p, ticket, true)
								}
								if err == nil || !slices.Equal(bad, buffer[:used]) {
									t.Fatal("invalid union field mutated host")
								}
								copy(buffer[:used], before)
							}

						}
						samples = append(samples, map[string]any{"backend": variant.backend, "union": variant.union, "repeat": repeat, "assembly_seconds": assembly, "apply_seconds": apply, "total_seconds": assembly + apply, "input_words": used, "target_words": ticket.Count, "sha256": hash, "source_preserved": true, "input_payload_bytes": used * uint64(h.ExtensionBytes), "output_payload_bytes": ticket.Count * uint64(h.ExtensionBytes)})
					}
				}
				*rows = append(*rows, map[string]any{"dimension": dimension, "s": s, "level": level, "quotient": quotient, "position": position, "block": ticket.Block, "first": ticket.First, "count": ticket.Count, "capacity_words": capacity, "packed_words": words, "cpu_arithmetic": mode, "samples": samples, "owned_device_bytes": gpu.OwnedBytes(), "scope": "True-domain window snapshot assembly plus validated synchronous CPU/GPU update;no private-file/decode cost or complete FFT/encoding."})
				if out != "" {
					raw, e := json.MarshalIndent(*rows, "", "  ")
					if e != nil {
						t.Fatal(e)
					}
					if e = os.WriteFile(filepath.Join(out, "cases.json"), append(raw, '\n'), 0600); e != nil {
						t.Fatal(e)
					}
				}
				streamTileEvent(label, "verified", uint64(len(*rows)), 48, "window-cases", nil)
			}
		}
	}
	if gpu.OwnedBytes() > 512<<20 {
		t.Fatal("union device cap")
	}
}

func TestStreamingTaylorUnionGPU(t *testing.T) {
	if os.Getenv("PIR_GPU_PREPARATION_LIBRARY") == "" {
		t.Skip("explicit GPU allocation")
	}
	var rows []map[string]any
	measureUnionTargets[uint32](t, 4, 7, 128, "", &rows)
	measureUnionTargets[uint64](t, 18, 35, 1<<18, "", &rows)
}
func TestStreamingTaylorUnionProfile(t *testing.T) {
	out := os.Getenv("PIR_STREAM_FFT_OUT")
	if out == "" {
		t.Skip("explicit union window benchmark")
	}
	var rows []map[string]any
	for _, dimension := range []int{31, 32} {
		measureUnionTargets[uint32](t, 16, dimension, 1<<20, out, &rows)
	}
	for _, dimension := range []int{33, 34} {
		measureUnionTargets[uint64](t, 17, dimension, 1<<20, out, &rows)
	}
	for _, dimension := range []int{35, 36} {
		measureUnionTargets[uint64](t, 18, dimension, 1<<20, out, &rows)
	}
}
