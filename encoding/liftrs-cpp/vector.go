//go:build liftrs_cpp && cgo

package liftrscpp

/*
#include "wide_api.h"
*/
import "C"

import (
	"fmt"
	"runtime"
	"time"
	"unsafe"
)

// ApplyVectors32 transforms/interpolates complete local rows or columns using
// WideMatrix metadata, in the same coefficient*count+vector layout as CUDA's
// VectorPreparation. first/count identify global vectors; columns have zero
// affine origin. width32 requires s<=16. scratch must hold at least
// min(workers,count)*vectorLength uint64 words and must not overlap data.
// This is an explicit bounded batch, not a full matrix/FFT or streaming encoder.
// Validation precedes data mutation; runtime failures can leave output partial.
// No caller pointer is retained or payload scratch implicitly allocated.
func (m *WideMatrix) ApplyVectors32(data []uint32, scratch []uint64, workers int, columns, inverse bool, first, count uint64) (time.Duration, error) {
	var pointer unsafe.Pointer
	if len(data) > 0 {
		pointer = unsafe.Pointer(&data[0])
	}
	ns, err := m.applyVectors(pointer, len(data), 4, scratch, workers, columns, inverse, first, count)
	runtime.KeepAlive(data)
	return ns, err
}

// ApplyVectors64 is ApplyVectors32 with eight-byte field slots, retaining global
// affine coordinates above2^32. Returned native time includes checks and
// gather/transform/scatter; setup, Go dispatch and caller allocation are separate.
func (m *WideMatrix) ApplyVectors64(data, scratch []uint64, workers int, columns, inverse bool, first, count uint64) (time.Duration, error) {
	var pointer unsafe.Pointer
	if len(data) > 0 {
		pointer = unsafe.Pointer(&data[0])
	}
	ns, err := m.applyVectors(pointer, len(data), 8, scratch, workers, columns, inverse, first, count)
	runtime.KeepAlive(data)
	return ns, err
}

func (m *WideMatrix) applyVectors(data unsafe.Pointer, words, width int, scratch []uint64, workers int, columns, inverse bool, first, count uint64) (time.Duration, error) {
	if m == nil || data == nil || len(scratch) == 0 || workers < 1 || workers > 64 {
		return 0, fmt.Errorf("invalid CPU vector owner/buffers/workers")
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.handle == nil {
		return 0, fmt.Errorf("CPU vector matrix closed")
	}
	axis, direction := C.int(0), C.int(0)
	if columns {
		axis = 1
	}
	if inverse {
		direction = 1
	}
	var ns C.uint64_t
	var message [512]C.char
	code := C.liftrs_wide_matrix_vectors(m.handle, data, C.size_t(words), C.uint(width),
		(*C.uint64_t)(unsafe.Pointer(&scratch[0])), C.size_t(len(scratch)), C.uint(workers),
		axis, direction, C.uint64_t(first), C.uint64_t(count), &ns, &message[0], 512)
	runtime.KeepAlive(scratch)
	if code != 0 {
		return 0, fmt.Errorf("bounded CPU vectors: %s", C.GoString(&message[0]))
	}
	return time.Duration(ns), nil
}
