//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"os"
	"slices"
	"testing"

	cpp "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cpp"
	cuda "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cuda"
)

func checkGPUBlocks[Word transposeWord](t *testing.T, s, dim, first, end, multiple int) {
	t.Helper()
	h, _, err := canonicalScalingCodeHeader(s, 5, 1, 1<<uint(2*s))
	if err != nil {
		t.Fatal(err)
	}
	field, err := NewBinaryField(s, h.Polynomial)
	if err != nil {
		t.Fatal(err)
	}
	tables := newBoundedPreparationProducts(field, 18)
	if tables == nil {
		t.Fatal("field tables")
	}
	words := multiple * (1 << uint(dim/2+end))
	// Allocate the exact non-power-of-two extent, so memcheck can catch any
	// accidental access to the virtual shard's unallocated padded tail.
	capacity := uint64(words)
	gpu, err := cuda.NewVectorPreparation(cuda.PreparationOptions{Path: os.Getenv("PIR_GPU_PREPARATION_LIBRARY"), S: s, Polynomial: h.Polynomial, Delta: h.Delta, Omega: h.Omega, Logs: tables.log, Powers: tables.powers, Devices: []int{0}, MaxElements: 1 << uint(dim), DeviceBytes: 64 << 20}, capacity)
	if err != nil {
		t.Fatal(err)
	}
	defer gpu.Close()
	matrix, err := cpp.NewWideMatrix(s, h.Polynomial, dim, dim/2)
	if err != nil {
		t.Fatal(err)
	}
	defer matrix.Close()
	if _, err = gpu.TaylorDegrees(end - 1); err != nil {
		t.Fatal(err)
	}
	before := gpu.OwnedBytes()
	values := make([]Word, words)
	limit := uint64(1) << uint(2*s)
	for j := range values {
		values[j] = Word(uint64(j+1) * 0x9e3779b97f4a7c15 & (limit - 1))
	}
	original, want := slices.Clone(values), slices.Clone(values)
	switch data := any(want).(type) {
	case []uint32:
		_, err = matrix.ApplyTaylorBlocks32(data, 4, first, end, false)
	case []uint64:
		_, err = matrix.ApplyTaylorBlocks64(data, 4, first, end, false)
	}
	if err != nil {
		t.Fatal(err)
	}
	apply := func(data []Word, a, b int, inverse bool) error {
		switch data := any(data).(type) {
		case []uint32:
			return gpu.TaylorBlocks32(data, a, b, inverse)
		case []uint64:
			return gpu.TaylorBlocks64(data, a, b, inverse)
		}
		t.Fatal("word width")
		return nil
	}
	if err = apply(values, first, end, false); err != nil || !slices.Equal(values, want) {
		t.Fatal("GPU/CPU block conversion", s, dim, err)
	}
	if err = apply(values, first, end, true); err != nil || !slices.Equal(values, original) {
		t.Fatal("block inverse", s, dim, err)
	}
	if gpu.OwnedBytes() != before {
		t.Fatal("block conversion allocated another device tile", before, gpu.OwnedBytes())
	}
	for _, args := range [][2]int{{-1, end}, {first, first}, {0, dim - dim/2 + 1}} {
		if err = apply(values, args[0], args[1], false); err == nil || !slices.Equal(values, original) {
			t.Fatal("invalid levels mutated input", args, err)
		}
	}
	if err = apply(values[:words-1], first, end, false); err == nil || !slices.Equal(values, original) {
		t.Fatal("unaligned blocks")
	}
	if err = apply(nil, first, end, false); err == nil {
		t.Fatal("empty blocks")
	}
	if s <= 16 {
		wrong := []uint64{1 << 35}
		if err = gpu.TaylorBlocks64(wrong, first, end, false); err == nil || wrong[0] != 1<<35 {
			t.Fatal("wrong word width")
		}
	} else {
		wrong := []uint32{7}
		if err = gpu.TaylorBlocks32(wrong, first, end, false); err == nil || wrong[0] != 7 {
			t.Fatal("wrong word width")
		}
	}
	values[0] = Word(limit)
	invalid := slices.Clone(values)
	if err = apply(values, first, end, false); err == nil || !slices.Equal(values, invalid) {
		t.Fatal("invalid field value")
	}
	copy(values, original)
	gpu.Close()
	if err = apply(values, first, end, false); err == nil || !slices.Equal(values, original) {
		t.Fatal("closed owner")
	}
}

func TestStreamingGPUBlocks(t *testing.T) {
	if os.Getenv("PIR_GPU_PREPARATION_LIBRARY") == "" {
		t.Skip("explicit GPU block validation")
	}
	// Three blocks test a non-power-of-two loaded extent in a power-of-two view.
	t.Run("s4-dim8-three-blocks", func(t *testing.T) { checkGPUBlocks[uint32](t, 4, 8, 0, 2, 3) })
	t.Run("s18-dim12-partial-three-blocks", func(t *testing.T) { checkGPUBlocks[uint64](t, 18, 12, 1, 3, 3) })
	if os.Getenv("PIR_GPU_BLOCKS_SMALL") == "" {
		// Genuine s18 metadata and wide values, without allocating its full domain.
		t.Run("s18-dim36", func(t *testing.T) { checkGPUBlocks[uint64](t, 18, 36, 0, 1, 1) })
	}
}
