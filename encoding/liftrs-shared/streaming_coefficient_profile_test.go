//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Test-only synchronous callback clocks include binding and GPU transfers, but
// exclude the executor's file I/O and rankVectorRows packing. Timings are nested
// inside FFT phases and must not be added to them. No production callback changes.
type fileCallbackMeasurement struct {
	Calls       uint64  `json:"calls"`
	Words       uint64  `json:"words"`
	TargetWords uint64  `json:"target_words"`
	Seconds     float64 `json:"seconds"`
}
type fileCallbackProfile struct {
	samples map[string]fileCallbackMeasurement
}

func (p *fileCallbackProfile) reset() { p.samples = make(map[string]fileCallbackMeasurement) }
func (p *fileCallbackProfile) record(name string, words int, targets uint64, began time.Time) {
	v := p.samples[name]
	v.Calls++
	v.Words += uint64(words)
	v.TargetWords += targets
	v.Seconds += time.Since(began).Seconds()
	p.samples[name] = v
}
func (p *fileCallbackProfile) values() map[string]fileCallbackMeasurement {
	result := make(map[string]fileCallbackMeasurement, len(p.samples))
	for name, value := range p.samples {
		result[name] = value
	}
	return result
}
func profileFileCallbacks[Word transposeWord](backend fileFFTBackend[Word], gpuBlocks bool) (fileFFTBackend[Word], *fileCallbackProfile) {
	p := &fileCallbackProfile{}
	p.reset()
	vectors, window, blocks := backend.Vectors, backend.Window, backend.Blocks
	blockName := "CPU_fused_blocks"
	if gpuBlocks {
		blockName = "GPU_fused_blocks"
	}
	backend.Vectors = func(data []Word, columns, inverse bool, first, count uint64) error {
		began := time.Now()
		defer p.record("vectors", len(data), uint64(len(data)), began)
		return vectors(data, columns, inverse, first, count)
	}
	backend.Window = func(data []Word, level int, q bool, block, first, count uint64) error {
		began := time.Now()
		defer p.record("windows", len(data), count, began)
		return window(data, level, q, block, first, count)
	}
	if backend.UnionWindow != nil {
		union := backend.UnionWindow
		backend.UnionWindow = func(data []Word, level int, q bool, block, first, count uint64) error {
			began := time.Now()
			defer p.record("union_windows", len(data), count, began)
			return union(data, level, q, block, first, count)
		}
	}
	backend.Blocks = func(data []Word, first, end int, inverse bool) error {
		began := time.Now()
		defer p.record(blockName, len(data), 0, began)
		return blocks(data, first, end, inverse)
	}
	return backend, p
}

func TestStreamingCallbackProfile(t *testing.T) {
	sentinel := fmt.Errorf("callback failure")
	b := fileFFTBackend[uint64]{
		Vectors: func(data []uint64, c, i bool, first, count uint64) error {
			if !c || i || first != 7 || count != 1 {
				t.Fatal("vector arguments")
			}
			data[0]++
			return sentinel
		},
		Window: func([]uint64, int, bool, uint64, uint64, uint64) error { return nil },
		Blocks: func([]uint64, int, int, bool) error { return nil },
	}
	original := b
	b, p := profileFileCallbacks(b, false)
	data := []uint64{3, 4}
	if b.Vectors(data, true, false, 7, 1) != sentinel || data[0] != 4 {
		t.Fatal("callback behavior changed")
	}
	_ = b.Window(data, 0, true, 0, 0, 1)
	_ = b.Blocks(data, 0, 1, false)
	saved := p.values()
	for _, name := range []string{"vectors", "windows", "CPU_fused_blocks"} {
		if v := saved[name]; v.Calls != 1 || v.Words != 2 || v.Seconds < 0 {
			t.Fatal(name, v)
		}
	}
	if saved["windows"].TargetWords != 1 || saved["vectors"].TargetWords != 2 {
		t.Fatal("target word counters")
	}
	p.reset()
	if len(p.values()) != 0 || len(saved) != 3 {
		t.Fatal("profile snapshot/reset")
	}
	gpu, profile := profileFileCallbacks(original, true)
	if err := gpu.Blocks(data, 0, 1, false); err != nil {
		t.Fatal(err)
	}
	v := profile.values()
	if len(v) != 1 || v["GPU_fused_blocks"].Calls != 1 || v["GPU_fused_blocks"].Words != 2 {
		t.Fatal("GPU block label", v)
	}
}

// Measure real 30/36-bit field arithmetic on bounded subdomains, not a full-size
// domain. Keep the existing file executor/oracle and save every completed case.
func TestStreamingCoefficientProfile(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit bounded coefficient diagnostic")
	}
	var cases []map[string]any
	for _, c := range []struct {
		s, fused int
		packed   bool
		label    string
	}{
		{15, 9, false, "s15-native"}, {18, 5, false, "s18-native"}, {18, 5, true, "s18-byte"},
	} {
		directory := filepath.Join(cache, c.label)
		if err := os.Mkdir(directory, 0700); err != nil {
			t.Fatal(err)
		}
		config := fileFFTIntegrationConfig{InPlace: true, FieldPacking: c.packed, ProfileCallbacks: true,
			HostLimit: 64 << 20, ReadMode: "packed", TileWords: 1 << 20, Edge: 512, Fused: c.fused}
		var row map[string]any
		if c.s == 15 {
			row = measureFileFFTIntegration[uint32](t, c.s, 22, directory, config)
		} else {
			row = measureFileFFTIntegration[uint64](t, c.s, 22, directory, config)
		}
		row["label"] = c.label
		cases = append(cases, row)
		data, err := json.MarshalIndent(cases, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(out, "cases.json"), append(data, '\n'), 0600); err != nil {
			t.Fatal(err)
		}
	}
}
