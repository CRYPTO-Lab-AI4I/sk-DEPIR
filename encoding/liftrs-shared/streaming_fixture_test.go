package liftrs

import (
	"bytes"
	"encoding/binary"
	"math/rand"
	"testing"
)

// Moved from streaming_coefficients_cpp_test.go; older pinned experiments retain
// that source path. These references use no native/CUDA backend.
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

// Scalar coefficient fixture plus independent Go coordinates/bit-address packing.
func packedCoefficientOracle(t *testing.T, h ScalingCodeHeader, coefficients []uint32) []byte {
	t.Helper()
	field, err := newWideOrbitField(h.Spec.FieldDegree, h.Polynomial)
	if err != nil {
		t.Fatal(err)
	}
	word := make([]uint32, h.N)
	point := h.Omega
	for j := uint64(0); j < h.N-1; j++ {
		value := coefficients[j]
		word[point] = value
		word[0] ^= value
		point = field.mul(point, h.Omega)
	}
	return canonicalPackedOracle(word, h.Spec.FieldDegree)
}
