//go:build liftrs_cpp && cgo

package liftrs

import (
	"encoding/json"
	"fmt"
	cpp "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cpp"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func productFixtureEvent(phase, event string, done, total uint64, elapsed float64) {
	if err := json.NewEncoder(os.Stdout).Encode(map[string]any{"utc": time.Now().UTC().Format(time.RFC3339Nano), "phase": phase, "event": event, "completed": done, "total": total, "unit": "spectrum-points", "elapsed_seconds": elapsed}); err != nil {
		panic(err)
	}
}

// A sparse public polynomial produces an independent scalar spectrum and an
// O(K*3) coefficient-convolution oracle. No FFT produces the expected answer.
func streamingProductFixture[Word transposeWord](t *testing.T, s, dim int) ([]Word, []Word, []Word) {
	t.Helper()
	poly, err := BinaryPolynomial(s)
	if err != nil {
		t.Fatal(err)
	}
	f, err := newWideOrbitField(s, poly)
	if err != nil {
		t.Fatal(err)
	}
	n := 1 << uint(dim)
	start, last := time.Now(), time.Now()
	productFixtureEvent(fmt.Sprintf("s%d-dim%d-fixture", s, dim), "started", 0, uint64(n), 0)
	left, spectrum, want := make([]Word, n), make([]Word, n), make([]Word, n)
	mask := uint64(1)<<uint(2*s) - 1
	length := n/4 + 1
	for j := 0; j < length; j++ {
		left[j] = Word(uint64(j+1) * 0x9e3779b97f4a7c15 & mask)
	}
	terms := [][2]uint64{{0, 3}, {1, mask}, {uint64(n / 8), 7}}
	for _, term := range terms {
		for j := 0; j < length; j++ {
			want[j+int(term[0])] ^= Word(f.mul(uint64(left[j]), term[1]))
		}
	}
	for j := range spectrum {
		var value uint64
		for _, term := range terms {
			value ^= f.mul(term[1], f.pow(uint64(j), term[0]))
		}
		spectrum[j] = Word(value)
		if j+1 == n || time.Since(last) >= 30*time.Second {
			productFixtureEvent(fmt.Sprintf("s%d-dim%d-fixture", s, dim), "progress", uint64(j+1), uint64(n), time.Since(start).Seconds())
			last = time.Now()
		}
	}
	return left, spectrum, want
}

// Cheap no-device end-to-end file product preflight for the same scalar fixture,
// FFT schedule and unaligned read-only section; no full resident FFT oracle.
func TestStreamingFileProductCPU(t *testing.T) {
	left, spectrum, want := streamingProductFixture[uint32](t, 4, 8)
	width, n := uint64(4), uint64(len(left))
	p, err := newFileFFTPlan(fileFFTOptions{Elements: n, Width: width, TileBytes: 64 * width, TransposeEdge: 4, HostLimit: 4096, FuseLevels: 2})
	if err != nil {
		t.Fatal(err)
	}
	poly, _ := BinaryPolynomial(4)
	m, err := cpp.NewWideMatrix(4, poly, 8, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	directory := t.TempDir()
	path := filepath.Join(directory, "work")
	if err = os.WriteFile(path, fileFFTWordBytes(left, width), 0600); err != nil {
		t.Fatal(err)
	}
	work, err := os.OpenFile(path, os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer work.Close()
	scratch, err := os.OpenFile(filepath.Join(directory, "scratch"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer scratch.Close()
	sourcePath := filepath.Join(directory, "spectrum")
	if err = os.WriteFile(sourcePath, append(make([]byte, 53), fileFFTWordBytes(spectrum, width)...), 0600); err != nil {
		t.Fatal(err)
	}
	source, err := os.Open(sourcePath)
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	backend := cpuFileFFTBackend[uint32](m, p, 4)
	if _, err = applyFileFFT(p, work, scratch, false, backend, nil); err != nil {
		t.Fatal(err)
	}
	if _, err = filePointwise(work, source, 53, n, p.TileWords, 3*p.TileWords*width, func(a, b []uint32) error { _, e := m.Pointwise32(a, b, 4); return e }, nil); err != nil {
		t.Fatal(err)
	}
	if _, err = applyFileFFT(p, work, scratch, true, backend, nil); err != nil {
		t.Fatal(err)
	}
	if _, err = checkFileFFTSaved(path, fileFFTWordBytes(want, width)); err != nil {
		t.Fatal(err)
	}
}
