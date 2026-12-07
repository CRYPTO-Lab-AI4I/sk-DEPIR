//go:build liftrs_cpp && cgo

package liftrs

import (
	"bytes"
	"encoding/binary"
	cpp "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cpp"
	"math/bits"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

// Genuine small discovery/preprocessing; independently convolve P/M then G/H
// directly in scalar Go. This oracle does not use a transform or codeword scatter.
func coefficientFileFixture(t *testing.T, s int) (*CyclicEncoder, []byte, []byte, []uint32) {
	t.Helper()
	basis, err := DiscoverOrbit(Spec{s, 2, 4}, OrbitOptions{Random: rand.New(rand.NewSource(int64(370011 + s)))})
	if err != nil {
		t.Fatal(err)
	}
	code, err := basis.PrepareCyclicFFT()
	if err != nil {
		t.Fatal(err)
	}
	plan, err := code.ScalingPlan()
	if err != nil {
		t.Fatal(err)
	}
	var raw bytes.Buffer
	if err = WriteScalingOnline(&raw, plan); err != nil {
		t.Fatal(err)
	}
	k, n := plan.Dimension(), plan.Length()
	message := make([]byte, k*4)
	for j := 0; j < k; j++ {
		binary.LittleEndian.PutUint32(message[j*4:], uint32(j*7+3)&((1<<uint(s))-1))
	}
	h := make([]uint32, k)
	for i := range h {
		for j := 0; j <= i; j++ {
			h[i] ^= basis.base.mul(code.p[j], binary.LittleEndian.Uint32(message[(i-j)*4:]))
		}
	}
	expected := make([]uint32, n)
	for j, g := range code.g {
		if g != 0 {
			for x, v := range h {
				expected[j+x] ^= basis.base.mul(g, v)
			}
		}
	}
	return code, raw.Bytes(), message, expected
}

func coefficientCPUBackend[Word transposeWord](t *testing.T, h ScalingCodeHeader, p fileFFTPlan) (fileFFTBackend[Word], func([]Word, []Word) error, func()) {
	t.Helper()
	dim := bits.Len64(p.Options.Elements) - 1
	owner, err := cpp.NewWideMatrix(h.Spec.FieldDegree, h.Polynomial, dim, dim/2)
	if err != nil {
		t.Fatal(err)
	}
	backend := cpuFileFFTBackend[Word](owner, p, 4)
	product := func(a, b []Word) error {
		var e error
		switch v := any(a).(type) {
		case []uint32:
			_, e = owner.Pointwise32(v, any(b).([]uint32), 4)
		case []uint64:
			_, e = owner.Pointwise64(v, any(b).([]uint64), 4)
		}
		return e
	}
	return backend, product, func() { owner.Close() }
}

func TestStreamingFileCoefficientsCPU(t *testing.T) {
	for _, s := range []int{3, 4} {
		_, raw, message, want := coefficientFileFixture(t, s)
		directory := t.TempDir()
		path := filepath.Join(directory, "code.bin")
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
		header, err := ReadScalingCodeHeader(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		code, err := openStreamingCode(path, codeDigest(raw), ScalingCodeLimits{header.N, header.Bytes - header.POffset}, nil)
		if err != nil {
			t.Fatal(err)
		}
		l := uint64(1) << uint(bits.Len64(2*header.K-2))
		options := fileFFTOptions{Elements: l, Width: 4, TileBytes: 128, TransposeEdge: 2, HostLimit: 4096, FuseLevels: 1}
		prefix, err := newFileFFTPlan(options)
		if err != nil {
			t.Fatal(err)
		}
		options.Elements = header.N
		full, err := newFileFFTPlan(options)
		if err != nil {
			t.Fatal(err)
		}
		pre, preProduct, closePre := coefficientCPUBackend[uint32](t, header, prefix)
		all, allProduct, closeAll := coefficientCPUBackend[uint32](t, header, full)
		aPath := filepath.Join(directory, "a")
		a, err := os.Create(aPath)
		if err != nil {
			t.Fatal(err)
		}
		b, err := os.Create(filepath.Join(directory, "b"))
		if err != nil {
			t.Fatal(err)
		}
		_, err = fileCyclicCoefficients(code, prefix, full, a, b, bytes.NewReader(message), pre, all, preProduct, allProduct, nil)
		if err != nil {
			t.Fatal("verified-code coefficients", s, header.K, err)
		}
		if _, err = checkFileFFTSaved(aPath, fileFFTWordBytes(want, 4)); err != nil {
			t.Fatal(err)
		}

		packedPath := filepath.Join(directory, "message-packed")
		packedBytes := writePackedMessageFixture(t, packedPath, message, s)
		packedFile, e := os.Open(packedPath)
		if e != nil {
			t.Fatal(e)
		}
		packed, e := newPackedMessageReader(packedFile, header.K, s, prefix.TileWords, 4096)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = fileCyclicCoefficients(code, prefix, full, a, b, packed, pre, all, preProduct, allProduct, nil); e != nil {
			t.Fatal(e)
		}
		if _, e = checkFileFFTSaved(aPath, fileFFTWordBytes(want, 4)); e != nil {
			t.Fatal(e)
		}
		if _, e = fileCyclicCoefficients(code, prefix, full, packedFile, b, packed, pre, all, preProduct, allProduct, nil); e == nil {
			t.Fatal("packed source work alias")
		}
		if actual, e := os.ReadFile(packedPath); e != nil || !bytes.Equal(actual, packedBytes) {
			t.Fatal("aliased packed input changed", e)
		}
		packedFile.Close()
		if _, err = fileCyclicCoefficients(code, prefix, full, code.file, b, bytes.NewReader(message), pre, all, preProduct, allProduct, nil); err == nil {
			t.Fatal("mutable code alias")
		}
		a.Close()
		b.Close()
		closePre()
		closeAll()
		code.Close()
	}
}
