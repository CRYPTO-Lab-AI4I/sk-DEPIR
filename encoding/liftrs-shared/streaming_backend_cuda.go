//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"fmt"
	cuda "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cuda"
	"math/bits"
	"slices"
)

func cudaStreamingAvailable() bool { return true }

// Keep fused Taylor and canonical tags on CPU; replace only high windows,
// vectors and spectrum products. Source layout and the file schedule stay shared.
func cudaFileFFTBackend[Word transposeWord](backend fileFFTBackend[Word], gpu *cuda.VectorPreparation) fileFFTBackend[Word] {
	backend.Degrees = gpu.TaylorDegrees
	backend.Vectors = func(data []Word, columns, inverse bool, first, count uint64) error {
		switch values := any(data).(type) {
		case []uint32:
			return gpu.ApplyParallel32(values, columns, inverse, first, count)
		case []uint64:
			return gpu.ApplyParallel64(values, columns, inverse, first, count)
		}
		return fmt.Errorf("CUDA vector slot width")
	}
	backend.Window = func(data []Word, level int, q bool, block, first, count uint64) error {
		tile := cuda.TaylorTile{Level: level, Quotient: q, Block: block, First: first, Count: count}
		switch values := any(data).(type) {
		case []uint32:
			return gpu.Taylor32(values, tile)
		case []uint64:
			return gpu.Taylor64(values, tile)
		}
		return fmt.Errorf("CUDA window slot width")
	}
	backend.UnionWindow = func(data []Word, level int, q bool, block, first, count uint64) error {
		tile := cuda.TaylorTile{Level: level, Quotient: q, Block: block, First: first, Count: count}
		switch v := any(data).(type) {
		case []uint32:
			return gpu.TaylorUnion32(v, tile)
		case []uint64:
			return gpu.TaylorUnion64(v, tile)
		}
		return fmt.Errorf("CUDA union slot width")
	}

	return backend
}

// cudaFileBlocks is shared by explicit client selection and diagnostic adapters.
// Complete blocks use the same recurrence; transfers are an explicit extra cost.
func cudaFileBlocks[Word transposeWord](gpu *cuda.VectorPreparation) func([]Word, int, int, bool) error {
	return func(data []Word, first, end int, inverse bool) error {
		switch data := any(data).(type) {
		case []uint32:
			return gpu.TaylorBlocks32(data, first, end, inverse)
		case []uint64:
			return gpu.TaylorBlocks64(data, first, end, inverse)
		}
		return fmt.Errorf("CUDA block slot width")
	}
}
func cudaFileProduct[Word transposeWord](gpu *cuda.VectorPreparation) func([]Word, []Word) error {
	return func(a, b []Word) error {
		switch values := any(a).(type) {
		case []uint32:
			return gpu.Pointwise32(values, any(b).([]uint32))
		case []uint64:
			return gpu.Pointwise64(values, any(b).([]uint64))
		}
		return fmt.Errorf("CUDA product slot width")
	}
}
func newCUDAStreamingBackend[Word transposeWord](p fileClientPlan, cpu streamingBackendOwner[Word]) (streamingBackendOwner[Word], error) {
	fail := func(err error) (streamingBackendOwner[Word], error) {
		cpu.close()
		return streamingBackendOwner[Word]{}, err
	}
	h := p.Header
	field, err := NewBinaryField(h.Spec.FieldDegree, h.Polynomial)
	if err != nil {
		return fail(err)
	}
	tables := newBoundedPreparationProducts(field, 18)
	if tables == nil {
		return fail(fmt.Errorf("CUDA streaming field table admission through s18"))
	}
	setupBytes := 4 * uint64(cap(tables.log)+cap(tables.powers))
	if cpu.hostBytes > p.Options.BackendHostReserve || setupBytes > p.Options.BackendHostReserve-cpu.hostBytes {
		return fail(fmt.Errorf("CUDA setup tables exceed host metadata reserve"))
	}
	build := func(plan fileFFTPlan, reserve uint64) (*cuda.VectorPreparation, error) {
		return cuda.NewVectorPreparation(cuda.PreparationOptions{Path: p.Options.CUDAPath, S: h.Spec.FieldDegree, Polynomial: h.Polynomial, Delta: h.Delta, Omega: h.Omega, Logs: tables.log, Powers: tables.powers, Devices: []int{p.Options.CUDADevice}, MaxElements: plan.Options.Elements, DeviceBytes: 2*plan.TileWords*uint64(h.ExtensionBytes) + reserve}, plan.TileWords)
	}
	pre, err := build(p.Prefix, p.Options.DeviceReserve/2)
	if err != nil {
		return fail(err)
	}
	full, err := build(p.Full, p.Options.DeviceReserve-p.Options.DeviceReserve/2)
	if err != nil {
		pre.Close()
		return fail(err)
	}
	for _, pair := range []struct {
		plan fileFFTPlan
		cpu  fileFFTBackend[Word]
		gpu  *cuda.VectorPreparation
	}{{p.Prefix, cpu.backend.Prefix, pre}, {p.Full, cpu.backend.Full, full}} {
		for level := 0; level < bits.Len64(pair.plan.Rows)-1; level++ {
			a, e := pair.cpu.Degrees(level)
			if e != nil {
				pre.Close()
				full.Close()
				return fail(e)
			}
			b, e := pair.gpu.TaylorDegrees(level)
			if e != nil || !slices.Equal(a, b) {
				pre.Close()
				full.Close()
				return fail(fmt.Errorf("CPU/CUDA sparse metadata mismatch: %v", e))
			}
		}
	}
	closeCPU := cpu.close
	cpu.close = func() { full.Close(); pre.Close(); closeCPU() }
	cpu.hostBytes += setupBytes // Conservative setup peak; table copies are not retained by callbacks.
	cpu.backend.Name = "cuda"
	cpu.backend.Prefix = cudaFileFFTBackend(cpu.backend.Prefix, pre)
	cpu.backend.Full = cudaFileFFTBackend(cpu.backend.Full, full)
	if p.Options.GPUBlocks {
		cpu.backend.Prefix.Blocks = cudaFileBlocks[Word](pre)
		cpu.backend.Full.Blocks = cudaFileBlocks[Word](full)
	}
	cpu.backend.PrefixProduct = cudaFileProduct[Word](pre)
	cpu.backend.FullProduct = cudaFileProduct[Word](full)
	cpu.backend.OwnedDeviceBytes = func() uint64 { return pre.OwnedBytes() + full.OwnedBytes() }
	if cpu.backend.OwnedDeviceBytes() > p.DevicePayloadBytes {
		cpu.close()
		return streamingBackendOwner[Word]{}, fmt.Errorf("CUDA owners exceed aggregate device plan")
	}
	return cpu, nil
}
