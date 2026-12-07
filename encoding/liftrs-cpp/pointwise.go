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

// Pointwise32 multiplies equal nonempty disjoint field tiles into left, preserving
// right. Field metadata comes from this matrix;32-bit slots require s<=16. Tiles
// may have any length up to the domain. No payload scratch or pointers retained.
// This is spectrum multiplication, not polynomial multiplication. All input,
// alias and worker checks precede mutation; execution errors can leave left partial.
func (m *WideMatrix) Pointwise32(left, right []uint32, workers int) (time.Duration, error) {
	var a, b unsafe.Pointer
	if len(left) > 0 {
		a = unsafe.Pointer(&left[0])
	}
	if len(right) > 0 {
		b = unsafe.Pointer(&right[0])
	}
	ns, err := m.pointwise(a, b, len(left), len(right), 4, workers)
	runtime.KeepAlive(left)
	runtime.KeepAlive(right)
	return ns, err
}

// Pointwise64 is Pointwise32 for eight-byte extension-field slots.
func (m *WideMatrix) Pointwise64(left, right []uint64, workers int) (time.Duration, error) {
	var a, b unsafe.Pointer
	if len(left) > 0 {
		a = unsafe.Pointer(&left[0])
	}
	if len(right) > 0 {
		b = unsafe.Pointer(&right[0])
	}
	ns, err := m.pointwise(a, b, len(left), len(right), 8, workers)
	runtime.KeepAlive(left)
	runtime.KeepAlive(right)
	return ns, err
}
func (m *WideMatrix) pointwise(left, right unsafe.Pointer, words, rightWords, width, workers int) (time.Duration, error) {
	if m == nil || left == nil || right == nil || words != rightWords || workers < 1 || workers > 64 {
		return 0, fmt.Errorf("CPU pointwise owner/tiles/workers")
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.handle == nil {
		return 0, fmt.Errorf("CPU pointwise matrix closed")
	}
	var ns C.uint64_t
	var message [512]C.char
	code := C.liftrs_wide_matrix_pointwise(m.handle, left, right, C.size_t(words), C.uint(width), C.uint(workers), &ns, &message[0], 512)
	if code != 0 {
		return 0, fmt.Errorf("CPU pointwise: %s", C.GoString(&message[0]))
	}
	return time.Duration(ns), nil
}
