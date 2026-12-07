//go:build liftrs_cpp && cgo

package liftrs

import (
	"bytes"
	cpp "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cpp"
	"math/bits"
	"os"
	"path/filepath"
	"testing"
)

func coefficientCPUBackend[Word transposeWord](t *testing.T, h ScalingCodeHeader, p fileFFTPlan) (fileFFTBackend[Word], func([]Word, []Word) error, func()) {
	t.Helper()
	dim := bits.Len64(p.Options.Elements) - 1
	owner, err := cpp.NewWideMatrix(h.Spec.FieldDegree, h.Polynomial, dim, dim/2)
	if err != nil {
		t.Fatal(err)
	}
	backend := cpuFileFFTBackend[Word](owner, p, 4)
	product := cppFileProduct[Word](owner, 4)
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
