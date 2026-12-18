//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type vectorPhaseMode struct{ Arithmetic, Codec, Layout string }

// Measure an actual row-major private-file vector batch around the existing
// production reader/layout/callback/writer. Fixture serialization and conversion
// back to the oracle's interleaved layout stay outside clocks. Sync is separate:
// complete-client Rows/Columns clocks do not fsync after every individual tile.
func measureVectorFilePhase(t *testing.T, owner streamingBackendOwner[uint64], values []uint64, s int, columns, inverse bool, first, count uint64) map[string]any {
	t.Helper()
	words, length := uint64(len(values)), uint64(1)<<uint(s)
	if count == 0 || count*length != words {
		t.Fatal("file vector phase shape")
	}
	setupStarted := time.Now()
	data, scratch, raw := make([]uint64, words), make([]uint64, words), make([]byte, words*5)
	for coefficient := uint64(0); coefficient < length; coefficient++ {
		for j := uint64(0); j < count; j++ {
			data[j*length+coefficient] = values[coefficient*count+j]
		}
	}
	path := filepath.Join(os.Getenv("PIR_STREAM_FFT_CACHE"), fmt.Sprintf("phase-s%d-%d-%t-%d-%s.bin", s, words, columns, first, owner.backend.Name))
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err = f.Truncate(int64(words * 5)); err != nil {
		t.Fatal(err)
	}
	region := fileRegion{file: f, bytes: words * 8, fieldBits: 2 * s}
	if err = validateFileRegion(region); err != nil {
		t.Fatal(err)
	}
	if _, err = region.writeFieldWords(data, raw, 0); err != nil {
		t.Fatal(err)
	}
	if err = f.Sync(); err != nil {
		t.Fatal(err)
	}
	fixtureSetup := time.Since(setupStarted).Seconds()
	codec := owner.backend.Full.FieldCodec
	var decodeCalls, encodeCalls uint64
	if codec != nil {
		original := codec
		codec = &fieldWordCodec{}
		if original.Decode != nil {
			codec.Decode = func(w []uint64, b []byte, bits int) error { decodeCalls++; return original.Decode(w, b, bits) }
		}
		if original.Encode != nil {
			codec.Encode = func(b []byte, w []uint64, bits int) error { encodeCalls++; return original.Encode(b, w, bits) }
		}
	}
	var callback time.Duration
	var calls, layoutCalls uint64
	layout := owner.backend.Full.Layout
	if layout != nil {
		original := layout
		layout = func(a, b []uint64, rows, columns uint64) error { layoutCalls++; return original(a, b, rows, columns) }
	}
	apply := func(tile []uint64, columns, inverse bool, first, count uint64) error {
		began := time.Now()
		err := owner.backend.Full.Vectors(tile, columns, inverse, first, count)
		callback += time.Since(began)
		calls++
		return err
	}
	began := time.Now()
	if _, err = region.readFieldWordsCodec(data, raw, 0, codec); err != nil {
		t.Fatal(err)
	}
	read := time.Since(began).Seconds()
	began = time.Now()
	if err = rankVectorRowsLayoutScratch(data, first, count, length, words, columns, inverse, apply, layout, scratch, nil); err != nil {
		t.Fatal(err)
	}
	layoutKernel := time.Since(began).Seconds()
	began = time.Now()
	if _, err = region.writeFieldWordsCodec(data, raw, 0, codec); err != nil {
		t.Fatal(err)
	}
	write := time.Since(began).Seconds()
	began = time.Now()
	if err = f.Sync(); err != nil {
		t.Fatal(err)
	}
	flush := time.Since(began).Seconds()
	// Verify the actual persisted output using the independent Go decoder, not
	// just the in-memory callback result. Reuse scratch rather than another tile.
	readbackStart := time.Now()
	if _, err = region.readFieldWords(scratch, raw, 0); err != nil || !slices.Equal(scratch, data) {
		t.Fatal("file phase readback", err)
	}
	readback := time.Since(readbackStart).Seconds()
	for coefficient := uint64(0); coefficient < length; coefficient++ {
		for j := uint64(0); j < count; j++ {
			values[coefficient*count+j] = data[j*length+coefficient]
		}
	}
	return map[string]any{"fixture_setup_seconds": fixtureSetup, "go_readback_seconds": readback, "read_decode_seconds": read, "layout_kernel_seconds": layoutKernel,
		"callback_seconds": callback.Seconds(), "layout_seconds": max(0, layoutKernel-callback.Seconds()),
		"encode_write_seconds": write, "flush_seconds": flush,
		"phase_seconds": read + layoutKernel + write, "phase_with_flush_seconds": read + layoutKernel + write + flush,
		"callback_calls": calls, "native_layout_calls": layoutCalls, "native_decode_calls": decodeCalls, "native_encode_calls": encodeCalls, "read_calls": 1, "write_calls": 1,
		"read_bytes": words * 5, "write_bytes": words * 5, "go_readback_matches": true}
}

func TestStreamingVectorPhaseCPU(t *testing.T) {
	t.Setenv("PIR_STREAM_FFT_CACHE", t.TempDir())
	for _, mode := range []vectorPhaseMode{{Arithmetic: "portable", Codec: "go"}, {Arithmetic: "clmul", Codec: "native"}, {Arithmetic: "clmul", Codec: "native", Layout: "native"}} {
		plan, _, _ := geometryPlan(t, 17, 1<<18, mode.Arithmetic, mode.Codec)
		plan.Options.Backend = "cpu"
		plan.Options.VectorLayout = mode.Layout
		owner, err := makeStreamingBackend[uint64](plan)
		if err != nil {
			t.Fatal(err)
		}
		defer owner.close()
		for _, columns := range []bool{false, true} {
			input := make([]uint64, 1<<18)
			for j := range input {
				input[j] = uint64(j*13+7) & ((1 << 34) - 1)
			}
			data, reference := slices.Clone(input), slices.Clone(input)
			if err = owner.backend.Full.Vectors(reference, columns, false, 3, 2); err != nil {
				t.Fatal(err)
			}
			stats := measureVectorFilePhase(t, owner, data, 17, columns, false, 3, 2)
			wantCodecCalls := uint64(0)
			if mode.Codec == "native" {
				wantCodecCalls = 1
			}
			if stats["native_decode_calls"].(uint64) != wantCodecCalls || stats["native_encode_calls"].(uint64) != wantCodecCalls {
				t.Fatal("codec policy ignored", mode)
			}
			wantLayoutCalls := uint64(0)
			if mode.Layout == "native" {
				wantLayoutCalls = 2
			}
			if stats["native_layout_calls"].(uint64) != wantLayoutCalls {
				t.Fatal("layout policy ignored", mode)
			}
			if !slices.Equal(data, reference) || stats["callback_calls"].(uint64) != 1 {
				t.Fatal("file vector wrapper/layout", mode, columns)
			}
			measureVectorFilePhase(t, owner, data, 17, columns, true, 3, 2)
			if !slices.Equal(data, input) {
				t.Fatal("file vector inverse", mode, columns)
			}
		}
	}
}

func TestStreamingVectorPhaseProfile(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit bounded true-width file/vector phase comparison")
	}
	var rows []map[string]any
	for _, words := range []uint64{1 << 20, 1 << 23} {
		for _, s := range []int{17, 18} {
			for _, mode := range []vectorPhaseMode{{Arithmetic: "portable", Codec: "go"}, {Arithmetic: "clmul", Codec: "native"}} {
				dir := filepath.Join(cache, mode.Arithmetic)
				if err := os.MkdirAll(dir, 0700); err != nil {
					t.Fatal(err)
				}
				t.Setenv("PIR_STREAM_FFT_CACHE", dir)
				profileVectorGeometry(t, s, words, out, &rows, mode)
			}
		}
	}
}

// Compare the already implemented native layout only where actual-width phase
// evidence identified host rearrangement as material. Scalar remains the default.
func TestStreamingVectorLayoutPhaseProfile(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit actual-width scalar/native layout comparison")
	}
	var rows []map[string]any
	for _, words := range []uint64{1 << 20, 1 << 23} {
		for _, s := range []int{17, 18} {
			for _, layout := range []string{"scalar", "native"} {
				dir := filepath.Join(cache, layout)
				if err := os.MkdirAll(dir, 0700); err != nil {
					t.Fatal(err)
				}
				t.Setenv("PIR_STREAM_FFT_CACHE", dir)
				profileVectorGeometry(t, s, words, out, &rows, vectorPhaseMode{Arithmetic: "clmul", Codec: "native", Layout: layout})
			}
		}
	}
}
