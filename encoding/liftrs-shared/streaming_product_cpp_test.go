//go:build liftrs_cpp && cgo

package liftrs

import (
	"bytes"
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
func checkStreamingFileProductCPU[Word transposeWord](t *testing.T, s int, packing, fused bool) {
	left, spectrum, want := streamingProductFixture[Word](t, s, 8)
	width, n := uint64(4), uint64(len(left))
	if s > 16 {
		width = 8
	}
	fieldBits := 0
	if packing {
		fieldBits = 2 * s
	}
	p, err := newFileFFTPlan(fileFFTOptions{InPlace: packing, FieldBits: fieldBits, Elements: n, Width: width, TileBytes: 64 * width, TransposeEdge: 4, HostLimit: 4096, FuseLevels: 2})
	if err != nil {
		t.Fatal(err)
	}
	poly, _ := BinaryPolynomial(s)
	m, err := cpp.NewWideMatrix(s, poly, 8, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	directory := t.TempDir()
	path := filepath.Join(directory, "work")
	if err = writeFieldFFTFixture(path, fileFFTWordBytes(left, width), fieldBits); err != nil {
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
	backend := cpuFileFFTBackend[Word](m, p, 4)
	combined, e := fileSpectrumProduct(p, work, scratch, source, 53, backend, cppFileProduct[Word](m, 4), nil, fused)
	stats := combined.Product
	if e != nil || stats.ReadBytes != n*(width+p.Options.storedWidth()) || stats.WriteBytes != n*p.Options.storedWidth() {
		t.Fatal("product physical payload", stats, e)
	}
	if raw, e := readFieldFFTFixture(path, n*width, fieldBits); e != nil || !bytes.Equal(raw, fileFFTWordBytes(want, width)) {
		t.Fatal("product scalar oracle", e)
	}
}

func TestStreamingFileProductCPU(t *testing.T) {
	checkStreamingFileProductCPU[uint32](t, 4, false, false)
}
func TestStreamingByteFieldsProductCPU(t *testing.T) {
	checkStreamingFileProductCPU[uint32](t, 16, true, false)
	checkStreamingFileProductCPU[uint64](t, 18, true, false)
}

func TestStreamingSpectrumRowsCPU(t *testing.T) {
	checkStreamingFileProductCPU[uint32](t, 4, false, true)
	checkStreamingFileProductCPU[uint32](t, 16, false, true)
	checkStreamingFileProductCPU[uint64](t, 18, false, true)
	checkStreamingFileProductCPU[uint64](t, 18, true, true)
}
