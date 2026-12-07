//go:build liftrs_cpp && cgo

package liftrscpp

/*
#include "canonical_api.h"
*/
import "C"

import (
	"fmt"
	"runtime"
	"sync"
	"unsafe"
)

// CanonicalTagger owns small field/constant-product metadata, never a full domain
// map. It reuses the resident coordinate/parity loop. Tags pack(position<<s)|value;
// first is the global coefficient index, and the final N-1 coefficient is excluded.
// Construction checks a primitive generator; trusted code provenance is upstream.
// Do not copy a live handle. Concurrent calls need distinct borrowed buffers.
type CanonicalTagger struct {
	mu     sync.RWMutex
	handle *C.liftrs_canonical
}

// NewCanonicalTagger checks field compatibility and a primitive omega, then
// prepares only the reusable constant-step metadata on a 64-bit host.
func NewCanonicalTagger(s int, polynomial uint32, omega uint64) (*CanonicalTagger, error) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		return nil, fmt.Errorf("canonical tags require a 64-bit host")
	}
	delta, err := wideDelta(s, polynomial)
	if err != nil {
		return nil, err
	}
	var handle *C.liftrs_canonical
	var message [512]C.char
	if C.liftrs_canonical_create(C.uint(s), C.uint32_t(polynomial), C.uint32_t(delta), C.uint64_t(omega), &handle, &message[0], 512) != 0 {
		return nil, fmt.Errorf("canonical tagger: %s", C.GoString(&message[0]))
	}
	return &CanonicalTagger{handle: handle}, nil
}

// Tags32 fills disjoint tags with canonical records for this bounded input tile,
// returning XOR parity. Input values must fit the base field; workers1..64. Shape,
// range and alias checks precede writes. No payload scratch/pointers retained;
// execution failures can leave tags partial. Coordinate-zero parity is assembled
// by the caller over every tile, not inserted by this operation.
func (t *CanonicalTagger) Tags32(input []uint32, tags []uint64, first uint64, workers int) (uint32, error) {
	var p unsafe.Pointer
	if len(input) > 0 {
		p = unsafe.Pointer(&input[0])
	}
	parity, err := t.tags(p, len(input), 4, tags, first, workers)
	runtime.KeepAlive(input)
	return parity, err
}

// Tags64 is Tags32 for eight-byte coefficient slots, retaining origins above2^32.
func (t *CanonicalTagger) Tags64(input, tags []uint64, first uint64, workers int) (uint32, error) {
	var p unsafe.Pointer
	if len(input) > 0 {
		p = unsafe.Pointer(&input[0])
	}
	parity, err := t.tags(p, len(input), 8, tags, first, workers)
	runtime.KeepAlive(input)
	return parity, err
}
func (t *CanonicalTagger) tags(input unsafe.Pointer, count, width int, tags []uint64, first uint64, workers int) (uint32, error) {
	if t == nil || input == nil || len(tags) == 0 || count != len(tags) || workers < 1 || workers > 64 {
		return 0, fmt.Errorf("canonical tags owner/buffers/workers")
	}
	t.mu.RLock()
	defer t.mu.RUnlock()
	if t.handle == nil {
		return 0, fmt.Errorf("canonical tagger closed")
	}
	var parity C.uint32_t
	var message [512]C.char
	code := C.liftrs_canonical_tags(t.handle, input, C.size_t(count), C.uint(width), (*C.uint64_t)(unsafe.Pointer(&tags[0])), C.size_t(len(tags)), C.uint64_t(first), C.uint(workers), &parity, &message[0], 512)
	runtime.KeepAlive(tags)
	if code != 0 {
		return 0, fmt.Errorf("canonical tags: %s", C.GoString(&message[0]))
	}
	return uint32(parity), nil
}

// OwnedBytes reports metadata capacities, excluding allocator/runtime overhead.
// It returns zero for a nil or closed owner; no payload buffers are retained.
func (t *CanonicalTagger) OwnedBytes() uint64 {
	if t == nil {
		return 0
	}
	t.mu.RLock()
	defer t.mu.RUnlock()
	return uint64(C.liftrs_canonical_bytes(t.handle))
}

// Close waits for active calls and frees metadata; repeated calls are safe.
func (t *CanonicalTagger) Close() error {
	if t == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.handle != nil {
		C.liftrs_canonical_destroy(t.handle)
		t.handle = nil
	}
	return nil
}
