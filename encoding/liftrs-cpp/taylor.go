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

// ApplyTaylorBlocks32 converts complete aligned blocks through levels [first,end)
// of the matrix's Taylor basis conversion. data is row-major, with a nonzero
// length divisible by 2^(split+end), no larger than the matrix domain. Aligned
// blocks have identical conversion coefficients regardless of global origin.
// This lets a file executor retain several stages in one bounded buffer.
// workers is1..64;32-bit storage requires s<=16. No payload scratch is allocated
// or retained. Checks precede mutation; execution errors can leave data partial.
// The result is a basis conversion, not a complete FFT or encoding.
func (m *WideMatrix) ApplyTaylorBlocks32(data []uint32, workers, first, end int, inverse bool) (time.Duration, error) {
	var pointer unsafe.Pointer
	if len(data) > 0 {
		pointer = unsafe.Pointer(&data[0])
	}
	ns, err := m.applyTaylorBlocks(pointer, len(data), 4, workers, first, end, inverse)
	runtime.KeepAlive(data)
	return ns, err
}

// ApplyTaylorBlocks64 is ApplyTaylorBlocks32 for eight-byte extension slots.
// Native time includes input checks and arithmetic; file I/O, allocation and
// setup are outside this clock and must be included in workflow measurements.
func (m *WideMatrix) ApplyTaylorBlocks64(data []uint64, workers, first, end int, inverse bool) (time.Duration, error) {
	var pointer unsafe.Pointer
	if len(data) > 0 {
		pointer = unsafe.Pointer(&data[0])
	}
	ns, err := m.applyTaylorBlocks(pointer, len(data), 8, workers, first, end, inverse)
	runtime.KeepAlive(data)
	return ns, err
}

func (m *WideMatrix) applyTaylorBlocks(data unsafe.Pointer, words, width, workers, first, end int, inverse bool) (time.Duration, error) {
	if m == nil || data == nil || workers < 1 || workers > 64 || first < 0 || end <= first || end > 40 {
		return 0, fmt.Errorf("invalid CPU Taylor owner/blocks/workers/levels")
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.handle == nil {
		return 0, fmt.Errorf("CPU Taylor matrix closed")
	}
	direction := C.int(0)
	if inverse {
		direction = 1
	}
	var ns C.uint64_t
	var message [512]C.char
	code := C.liftrs_wide_matrix_taylor(m.handle, data, C.size_t(words), C.uint(width), C.uint(workers), C.uint(first), C.uint(end), direction, &ns, &message[0], 512)
	if code != 0 {
		return 0, fmt.Errorf("bounded CPU Taylor: %s", C.GoString(&message[0]))
	}
	return time.Duration(ns), nil
}

// TaylorDegrees returns immutable sparse source displacements for one level.
// It allocates only the small degree list, never a payload or full grid.
func (m *WideMatrix) TaylorDegrees(level int) ([]uint64, error) {
	if m == nil || level < 0 || level > 40 {
		return nil, fmt.Errorf("CPU Taylor degree owner/level")
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.handle == nil {
		return nil, fmt.Errorf("CPU Taylor matrix closed")
	}
	var degrees [21]C.uint64_t
	var count C.size_t
	var message [512]C.char
	code := C.liftrs_wide_matrix_taylor_degrees(m.handle, C.uint(level), &degrees[0], 21, &count, &message[0], 512)
	if code != 0 {
		return nil, fmt.Errorf("CPU Taylor degrees: %s", C.GoString(&message[0]))
	}
	if count > 21 {
		return nil, fmt.Errorf("CPU Taylor degree bound")
	}
	out := make([]uint64, int(count))
	for j := range out {
		out[j] = uint64(degrees[j])
	}
	return out, nil
}

// TaylorWindow identifies a target interval in an aligned2*half block, where
// half=2^(split+Level). Quotient selects the upper half, remainder the lower.
// First is relative to that half; only the first Count packed words are updated.
type TaylorWindow struct {
	Level               int
	Quotient            bool
	Block, First, Count uint64
}

// ApplyTaylorWindow32 updates a packed target followed by one Count-word source
// slot per TaylorDegrees term. Inactive source prefixes/suffixes must be zero
// padded. Targets/sources use the same contract as CUDA's Taylor32 operation.
// No full array or payload scratch is allocated. Source slots are unchanged;
// validation precedes mutation, runtime failures can leave targets partial.
func (m *WideMatrix) ApplyTaylorWindow32(data []uint32, workers int, tile TaylorWindow) (time.Duration, error) {
	var p unsafe.Pointer
	if len(data) > 0 {
		p = unsafe.Pointer(&data[0])
	}
	ns, err := m.applyTaylorWindow(p, len(data), 4, workers, tile)
	runtime.KeepAlive(data)
	return ns, err
}

// ApplyTaylorWindow64 is ApplyTaylorWindow32 for eight-byte extension slots.
func (m *WideMatrix) ApplyTaylorWindow64(data []uint64, workers int, tile TaylorWindow) (time.Duration, error) {
	var p unsafe.Pointer
	if len(data) > 0 {
		p = unsafe.Pointer(&data[0])
	}
	ns, err := m.applyTaylorWindow(p, len(data), 8, workers, tile)
	runtime.KeepAlive(data)
	return ns, err
}
func (m *WideMatrix) applyTaylorWindow(data unsafe.Pointer, words, width, workers int, tile TaylorWindow) (time.Duration, error) {
	if m == nil || data == nil || workers < 1 || workers > 64 || tile.Level < 0 || tile.Level > 40 || tile.Count == 0 {
		return 0, fmt.Errorf("CPU Taylor window owner/extent")
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.handle == nil {
		return 0, fmt.Errorf("CPU Taylor matrix closed")
	}
	quotient := C.int(0)
	if tile.Quotient {
		quotient = 1
	}
	var ns C.uint64_t
	var message [512]C.char
	code := C.liftrs_wide_matrix_taylor_window(m.handle, data, C.size_t(words), C.uint(width), C.uint(workers), C.uint(tile.Level), quotient, C.uint64_t(tile.Block), C.uint64_t(tile.First), C.uint64_t(tile.Count), &ns, &message[0], 512)
	if code != 0 {
		return 0, fmt.Errorf("CPU Taylor window: %s", C.GoString(&message[0]))
	}
	return time.Duration(ns), nil
}
