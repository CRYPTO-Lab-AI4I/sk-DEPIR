//go:build liftrs_cpp && cgo

package liftrs

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func smallClientOptions(h ScalingCodeHeader, backend string, prefix, full fileFFTPlan, mode string) fileClientOptions {
	o := fileClientOptions{Backend: backend, Workers: 4, Prefix: prefix.Options, Full: full.Options, HostLimit: 32 << 20, BackendHostReserve: 8 << 20, Output: fileOutputOptions{Mode: mode, BucketBits: 4, TagBytes: 4096, BucketBytes: 256, ChunkBytes: 257, HostLimit: 1 << 20}}
	if backend == "cuda" {
		o.DeviceLimit = 512 << 20
		o.DeviceReserve = 64 << 20
	}
	return o
}

func checkStreamingClientCPU(t *testing.T, reuse bool, packing ...string) {
	_, raw, message, want := coefficientFileFixture(t, 4)
	directory := t.TempDir()
	codePath := filepath.Join(directory, "code")
	inputPath := filepath.Join(directory, "input")
	if err := os.WriteFile(codePath, raw, 0600); err != nil {
		t.Fatal(err)
	}
	h, err := ReadScalingCodeHeader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	code, err := openStreamingCode(codePath, codeDigest(raw), ScalingCodeLimits{h.N, h.Bytes}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer code.Close()
	writePackedMessageFixture(t, inputPath, message, 4)
	input, err := os.Open(inputPath)
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	prefix, _ := newFileFFTPlan(fileFFTOptions{Elements: 64, Width: 4, TileBytes: 256, TransposeEdge: 4, HostLimit: 1 << 20, FuseLevels: 1})
	full, _ := newFileFFTPlan(fileFFTOptions{Elements: h.N, Width: 4, TileBytes: 512, TransposeEdge: 4, HostLimit: 1 << 20, FuseLevels: 1})
	options := smallClientOptions(h, "cpu", prefix, full, "radix")
	if reuse {
		options.DiskMode = "reuse"
		options.Prefix.InPlace = true
		options.Full.InPlace = true
		options.Output.Mode = "bucket"
		options.Output.Consume = true
		if len(packing) > 0 {
			options.Output.RecordPacking = packing[0]
			if len(packing) > 1 {
				options.FieldPacking = packing[1]
				options.Prefix.FieldBits = 2 * h.Spec.FieldDegree
				options.Full.FieldBits = options.Prefix.FieldBits
				options.Output.FieldBits = options.Prefix.FieldBits
			}
		}
	}
	plan, err := newFileClientPlan(h, options)
	if err != nil {
		t.Fatal(err)
	}
	reader, err := newPackedMessageReader(input, h.K, 4, prefix.TileWords, plan.InputStagingBytes)
	if err != nil {
		t.Fatal(err)
	}
	pre, preMul, closePre := coefficientCPUBackend[uint32](t, h, prefix)
	defer closePre()
	all, allMul, closeAll := coefficientCPUBackend[uint32](t, h, full)
	defer closeAll()
	tags, closeTags := nativeCanonicalTags[uint32](t, h)
	defer closeTags()
	backend := fileClientBackend[uint32]{Name: "cpu", Prefix: pre, Full: all, PrefixProduct: preMul, FullProduct: allMul, Tags: tags, OwnedDeviceBytes: func() uint64 { return 0 }}
	a, _ := os.Create(filepath.Join(directory, "a"))
	defer a.Close()
	b, _ := os.Create(filepath.Join(directory, "b"))
	defer b.Close()
	sinkPath := filepath.Join(directory, "output")
	sink, err := os.Create(sinkPath)
	if err != nil {
		t.Fatal(err)
	}
	defer sink.Close()
	// Reject aliases and a displaced empty sink before any transform can mutate work.
	if _, err = runFileClient(plan, code, reader, a, b, a, backend, nil); err == nil {
		t.Fatal("sink/work alias")
	}
	if _, err = sink.Seek(32, 0); err != nil {
		t.Fatal(err)
	}
	if _, err = runFileClient(plan, code, reader, a, b, sink, backend, nil); err == nil {
		t.Fatal("displaced sink")
	}
	info, _ := a.Stat()
	if info.Size() != 0 {
		t.Fatal("admission mutated work")
	}
	if _, err = sink.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	bad := backend
	bad.Name = "cuda"
	if _, err = runFileClient(plan, code, reader, a, b, sink, bad, nil); err == nil {
		t.Fatal("backend mismatch")
	}
	bad = backend
	bad.OwnedDeviceBytes = func() uint64 { return 1 }
	if _, err = runFileClient(plan, code, reader, a, b, sink, bad, nil); err == nil {
		t.Fatal("CPU device admission")
	}
	stats, err := runFileClient(plan, code, reader, a, b, sink, backend, nil)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := checkFileFFTSaved(sinkPath, packedCoefficientOracle(t, h, want))
	if err != nil || hash != stats.SHA256 {
		t.Fatal(hash, stats, err)
	}
	if stats.TotalSeconds < stats.CoefficientSeconds+stats.OutputSeconds || stats.PackedInputReadBytes != reader.packedBytes || stats.Output.PackedBytes != plan.PackedOutputBytes {
		t.Fatal(stats)
	}
	if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
		checkManagedClient(t, plan, code, reader, a, b, backend, directory, stats.SHA256)
	}
	failed, e := os.Create(filepath.Join(directory, "failed"))
	if e != nil {
		t.Fatal(e)
	}
	defer failed.Close()
	bad = backend
	changed := false
	bad.Tags = func(values []uint32, tags []uint64, first uint64) (uint32, error) {
		parity, e := backend.Tags(values, tags, first)
		if !changed {
			changed = true
			if mutation := os.Truncate(inputPath, 0); mutation != nil {
				t.Fatal(mutation)
			}
		}
		return parity, e
	}
	partial, e := runFileClient(plan, code, reader, a, b, failed, bad, nil)
	if e == nil || partial.SHA256 != "" {
		t.Fatal("late source mutation published digest", partial, e)
	}

}

func TestStreamingClientCPU(t *testing.T)          { checkStreamingClientCPU(t, false) }
func TestStreamingDiskReuseClientCPU(t *testing.T) { checkStreamingClientCPU(t, true) }

func TestStreamingByteRecordsClientCPU(t *testing.T) { checkStreamingClientCPU(t, true, "byte") }

func TestStreamingByteFieldsClientCPU(t *testing.T) { checkStreamingClientCPU(t, true, "byte", "byte") }
