//go:build liftrs_cuda && cgo

package liftrscuda

/*
#cgo LDFLAGS: -ldl
#include "preparation_bridge.h"
*/
import "C"

import (
	"fmt"
	"runtime"
	"unsafe"
)

func (v *VectorPreparation) taylorBlocks(data unsafe.Pointer, words, width, first, end int, inverse bool) error {
	if v == nil || v.engine == nil || data == nil || words <= 0 || first < 0 || end <= first {
		return fmt.Errorf("GPU Taylor blocks owner/extent/levels")
	}
	p := v.engine
	p.mu.Lock()
	defer p.mu.Unlock()
	var dimension uint
	for n := v.domain; n > 1; n >>= 1 {
		dimension++
	}
	split := dimension / 2
	if p.bridge == nil || p.width != width || uint64(words) > v.capacity || end > int(dimension-split) || uint64(words)%(uint64(1)<<(split+uint(end))) != 0 {
		return fmt.Errorf("GPU Taylor blocks state/width/capacity/alignment")
	}
	direction := C.int(0)
	if inverse {
		direction = 1
	}
	var message [512]C.char
	return preparationError(C.pg_bridge_taylor_blocks(p.bridge, data, C.size_t(words), C.uint(width), C.size_t(v.domain), C.size_t(v.capacity), C.uint(first), C.uint(end), direction, &message[0], 512), &message[0])
}

// TaylorBlocks32 converts levels[first,end) in complete row-major blocks, with
// nonzero length divisible by2^(split+end) and bounded by this owner's capacity.
// Block coefficients do not depend on global origin. The existing GPU Taylor
// recurrence is reused; no extra device payload is allocated beyond the stage
// tile. Each call uploads/downloads the whole block buffer, unlike CPU blocks.
// Missing optional plugin support is an error, never a fallback. Calls serialize;
// validation precedes host mutation. Execution errors may leave private data
// partial. This is basis conversion, not a complete FFT or encoding.
func (v *VectorPreparation) TaylorBlocks32(data []uint32, first, end int, inverse bool) error {
	err := v.taylorBlocks(preparationPointer(data), len(data), 4, first, end, inverse)
	runtime.KeepAlive(data)
	return err
}

// TaylorBlocks64 is TaylorBlocks32 for eight-byte extension values at s>16.
func (v *VectorPreparation) TaylorBlocks64(data []uint64, first, end int, inverse bool) error {
	err := v.taylorBlocks(preparationPointer(data), len(data), 8, first, end, inverse)
	runtime.KeepAlive(data)
	return err
}
