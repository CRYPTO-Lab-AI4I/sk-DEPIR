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

// ApplyTaylorUnion32 is an explicit alternative to ApplyTaylorWindow32. The
// snapshot is Count targets followed by the sorted union of active source
// intervals, with touching/overlapping intervals merged. Source coordinates
// follow TaylorDegrees and TaylorWindow; inactive padding is omitted. The owner
// derives/validates the map before mutation. Only targets change; no payload
// scratch or caller pointer is retained. It is not a full transform or encoder.
func (m *WideMatrix) ApplyTaylorUnion32(data []uint32, workers int, tile TaylorWindow) (time.Duration, error) {
	var p unsafe.Pointer
	if len(data) > 0 {
		p = unsafe.Pointer(&data[0])
	}
	ns, err := m.applyTaylorUnion(p, len(data), 4, workers, tile)
	runtime.KeepAlive(data)
	return ns, err
}

// ApplyTaylorUnion64 is ApplyTaylorUnion32 for eight-byte extension slots.
// Native time includes map/field validation and arithmetic; assembly and I/O
// must be added by callers. Runtime errors can leave targets partial.
func (m *WideMatrix) ApplyTaylorUnion64(data []uint64, workers int, tile TaylorWindow) (time.Duration, error) {
	var p unsafe.Pointer
	if len(data) > 0 {
		p = unsafe.Pointer(&data[0])
	}
	ns, err := m.applyTaylorUnion(p, len(data), 8, workers, tile)
	runtime.KeepAlive(data)
	return ns, err
}
func (m *WideMatrix) applyTaylorUnion(data unsafe.Pointer, words, width, workers int, tile TaylorWindow) (time.Duration, error) {
	if m == nil || data == nil || workers < 1 || workers > 64 || tile.Level < 0 || tile.Level > 40 || tile.Count == 0 {
		return 0, fmt.Errorf("CPU Taylor union owner/extent")
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.handle == nil {
		return 0, fmt.Errorf("CPU Taylor matrix closed")
	}
	q := C.int(0)
	if tile.Quotient {
		q = 1
	}
	var ns C.uint64_t
	var message [512]C.char
	code := C.liftrs_wide_matrix_taylor_union(m.handle, data, C.size_t(words), C.uint(width), C.uint(workers), C.uint(tile.Level), q, C.uint64_t(tile.Block), C.uint64_t(tile.First), C.uint64_t(tile.Count), &ns, &message[0], 512)
	if code != 0 {
		return 0, fmt.Errorf("CPU Taylor union: %s", C.GoString(&message[0]))
	}
	return time.Duration(ns), nil
}
