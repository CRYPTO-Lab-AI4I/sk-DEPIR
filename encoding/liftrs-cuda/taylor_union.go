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

// TaylorUnion32 is the explicit compact alternative to Taylor32: Count targets
// followed by the sorted merged union of active source intervals. Touching
// intervals merge, inactive padding is omitted. The owner derives/validates the
// map from immutable degrees before upload. Only targets are downloaded; source
// words remain unchanged. No caller pointer is retained. No full FFT is implied.
// It reuses existing bounded device storage and adds kernel-argument metadata.
// Missing optional plugin support is an error, never a silent packed fallback.
func (v *VectorPreparation) TaylorUnion32(data []uint32, tile TaylorTile) error {
	err := v.taylorUnion(preparationPointer(data), len(data), 4, tile)
	runtime.KeepAlive(data)
	return err
}

// TaylorUnion64 is TaylorUnion32 for eight-byte extension-field slots.
func (v *VectorPreparation) TaylorUnion64(data []uint64, tile TaylorTile) error {
	err := v.taylorUnion(preparationPointer(data), len(data), 8, tile)
	runtime.KeepAlive(data)
	return err
}
func (v *VectorPreparation) taylorUnion(data unsafe.Pointer, words, width int, tile TaylorTile) error {
	if v == nil || v.engine == nil || data == nil || words <= 0 || tile.Level < 0 || tile.Level > 40 || tile.Count == 0 {
		return fmt.Errorf("GPU Taylor union owner/extent")
	}
	p := v.engine
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.bridge == nil || p.width != width || uint64(words) > v.capacity || tile.Block >= v.domain || tile.Count > v.capacity {
		return fmt.Errorf("GPU Taylor union state/extent")
	}
	q := C.int(0)
	if tile.Quotient {
		q = 1
	}
	var text [512]C.char
	return preparationError(C.pg_bridge_taylor_union(p.bridge, data, C.size_t(words), C.uint(width), C.size_t(v.domain), C.size_t(v.capacity), C.uint(tile.Level), q, C.size_t(tile.Block), C.size_t(tile.First), C.size_t(tile.Count), &text[0], 512), &text[0])
}
