//go:build liftrs_cpp && cgo

package liftrs

import (
	"bytes"
	"encoding/binary"
	"fmt"
	cpp "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cpp"
	"math/bits"
	"os"
	"path/filepath"
	"testing"
)

func checkFilePrefixCPU[Word transposeWord](t *testing.T, s, k int, inPlace ...bool) {
	poly, err := BinaryPolynomial(s)
	if err != nil {
		t.Fatal(err)
	}
	f, err := newWideOrbitField(s, poly)
	if err != nil {
		t.Fatal(err)
	}
	width := uint64(4)
	if s > 16 {
		width = 8
	}
	// K17 gives L64, so two sibling prefix operands fit in an N256 file.
	const n = 256
	l := uint64(1) << uint(bits.Len64(uint64(2*k-2)))
	fieldBits := 0
	if len(inPlace) > 1 && inPlace[1] {
		fieldBits = 2 * s
	}
	p, err := newFileFFTPlan(fileFFTOptions{FieldBits: fieldBits, InPlace: len(inPlace) > 0 && inPlace[0], Elements: l, Width: width, TileBytes: 32 * width, TransposeEdge: 4, HostLimit: 4096, FuseLevels: 1})
	if err != nil {
		t.Fatal(err)
	}
	m, err := cpp.NewWideMatrix(s, poly, bits.Len64(l)-1, (bits.Len64(l)-1)/2)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	a, b := make([]byte, 4*k), make([]byte, 4*k)
	want := make([]Word, n)
	mask := uint32(1)<<uint(s) - 1
	for j := 0; j < k; j++ {
		binary.LittleEndian.PutUint32(a[j*4:], uint32(j*7+1)&mask)
		binary.LittleEndian.PutUint32(b[j*4:], uint32(j*13+2)&mask)
	}
	for j := 0; j < k; j++ {
		for x := 0; x <= j; x++ {
			want[j] ^= Word(f.mul(uint64(binary.LittleEndian.Uint32(a[x*4:])), uint64(binary.LittleEndian.Uint32(b[(j-x)*4:]))))
		}
	}
	directory := t.TempDir()
	path := filepath.Join(directory, "first")
	first, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := os.OpenFile(filepath.Join(directory, "second"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	backend := cpuFileFFTBackend[Word](m, p, 4)
	product := func(left, right []Word) error {
		var e error
		switch v := any(left).(type) {
		case []uint32:
			_, e = m.Pointwise32(v, any(right).([]uint32), 4)
		case []uint64:
			_, e = m.Pointwise64(v, any(right).([]uint64), 4)
		}
		return e
	}
	stats, err := filePrefixProduct(p, n, uint64(k), s, first, second, bytes.NewReader(a), bytes.NewReader(b), backend, product, nil)
	if err != nil {
		t.Fatal("two-file prefix", s, err)
	}
	if raw, e := readFieldFFTFixture(path, n*width, fieldBits); e != nil || !bytes.Equal(raw, fileFFTWordBytes(want, width)) {
		err = e
		if err == nil {
			err = fmt.Errorf("packed prefix oracle")
		}
		t.Fatal(err)
	}
	if stats.ReadCalls == 0 || stats.WriteCalls == 0 {
		t.Fatal("missing I/O")
	}
	info, _ := second.Stat()
	expectedScratch := int64(n) * int64(width)
	if p.Options.InPlace {
		expectedScratch = 0
	}
	if info.Size() != expectedScratch {
		t.Fatal("scratch was truncated by region FFT")
	}
}
func TestStreamingFilePrefixCPU(t *testing.T) {
	for _, k := range []int{2, 9, 17} {
		checkFilePrefixCPU[uint32](t, 4, k)
		checkFilePrefixCPU[uint32](t, 16, k)
		checkFilePrefixCPU[uint64](t, 18, k)
	}
}

func TestStreamingPrefixFailureAdmission(t *testing.T) {
	poly, _ := BinaryPolynomial(4)
	m, err := cpp.NewWideMatrix(4, poly, 6, 3)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	plan, err := newFileFFTPlan(fileFFTOptions{Elements: 64, Width: 4, TileBytes: 128, TransposeEdge: 4, HostLimit: 4096, FuseLevels: 1})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "work")
	raw := bytes.Repeat([]byte{79}, 1024)
	if err = os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	first, err := os.OpenFile(path, os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := os.OpenFile(path+"-scratch", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	backend := cpuFileFFTBackend[uint32](m, plan, 4)
	source := bytes.NewReader(make([]byte, 68))
	product := func(a, b []uint32) error { _, e := m.Pointwise32(a, b, 4); return e }
	for _, args := range [][2]uint64{{64, 17}, {256, 0}, {256, 1}, {256, 16}, {1 << 9, 17}} {
		if _, err = filePrefixProduct(plan, args[0], args[1], 4, first, second, source, source, backend, product, nil); err == nil {
			t.Fatal("bad prefix count/full domain", args)
		}
	}
	if _, err = filePrefixProduct(plan, 256, 17, 4, first, first, source, source, backend, product, nil); err == nil {
		t.Fatal("alias work")
	}
	if _, err = filePrefixProduct(plan, 256, 17, 4, first, second, first, source, backend, product, nil); err == nil {
		t.Fatal("source alias")
	}
	broken := backend
	broken.Degrees = func(int) ([]uint64, error) { return nil, os.ErrPermission }
	if _, err = filePrefixProduct(plan, 256, 17, 4, first, second, source, source, broken, product, nil); err == nil {
		t.Fatal("metadata failure")
	}
	got, _ := os.ReadFile(path)
	if !bytes.Equal(got, raw) {
		t.Fatal("admission changed work")
	}
	info, _ := second.Stat()
	if info.Size() != 0 {
		t.Fatal("metadata error resized scratch")
	}
	// Whole-file FFT must also reject bad metadata before resizing its scratch.
	if err = first.Truncate(256); err != nil {
		t.Fatal(err)
	}
	if _, err = applyFileFFT(plan, first, second, false, broken, nil); err == nil {
		t.Fatal("FFT metadata failure")
	}
	info, _ = second.Stat()
	if info.Size() != 0 {
		t.Fatal("FFT metadata error resized scratch")
	}
	for _, badSource := range [][]byte{make([]byte, 68), append([]byte{1, 0, 0, 0}, make([]byte, 63)...), append([]byte{16, 0, 0, 0}, make([]byte, 64)...)} {
		if _, err = filePrefixProduct(plan, 256, 17, 4, first, second, bytes.NewReader(badSource), source, backend, product, nil); err == nil {
			t.Fatal("normalization/range/truncated streamed source")
		}
	}

}

func TestStreamingDiskReusePrefixCPU(t *testing.T) {
	for _, k := range []int{2, 9, 17} {
		checkFilePrefixCPU[uint32](t, 16, k, true)
		checkFilePrefixCPU[uint64](t, 18, k, true)
	}
}

func TestStreamingByteFieldsPrefixCPU(t *testing.T) {
	for _, k := range []int{9, 17} {
		checkFilePrefixCPU[uint32](t, 4, k, true, true)
		checkFilePrefixCPU[uint64](t, 18, k, true, true)
	}
}
