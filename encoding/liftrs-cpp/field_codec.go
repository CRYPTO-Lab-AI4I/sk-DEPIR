//go:build liftrs_cpp && cgo

package liftrscpp

/*
#include "c_api.h"
*/
import "C"

import (
	"fmt"
	"runtime"
	"unsafe"
)

// DecodeField40 converts exactly len(words) five-byte little-endian slots with
// 33..40 meaningful bits. Padding is checked before modifying words. Buffers
// must be disjoint; no buffer, thread or pointer is allocated/retained by C++.
func DecodeField40(words []uint64, raw []byte, bits int) error {
	return field40(words, raw, bits, false)
}

// EncodeField40 validates every value before writing exact five-byte slots.
// Dimensions/overlap/range failures leave raw unchanged; input words are borrowed
// synchronously and never changed. No field arithmetic or byte-order assumption.
func EncodeField40(raw []byte, words []uint64, bits int) error {
	return field40(words, raw, bits, true)
}

func field40(words []uint64, raw []byte, bits int, encode bool) error {
	if bits < 33 || bits > 40 || len(words) > int(^uint(0)>>1)/5 || len(raw) != 5*len(words) {
		return fmt.Errorf("invalid field codec extent/bits")
	}
	if len(words) == 0 {
		return nil
	}
	var message [512]C.char
	var code C.int
	if encode {
		code = C.liftrs_field40_encode((*C.uint64_t)(unsafe.Pointer(&words[0])), (*C.uint8_t)(unsafe.Pointer(&raw[0])), C.size_t(len(words)), C.uint(bits), &message[0], C.size_t(len(message)))
	} else {
		code = C.liftrs_field40_decode((*C.uint8_t)(unsafe.Pointer(&raw[0])), (*C.uint64_t)(unsafe.Pointer(&words[0])), C.size_t(len(words)), C.uint(bits), &message[0], C.size_t(len(message)))
	}
	runtime.KeepAlive(words)
	runtime.KeepAlive(raw)
	if code != 0 {
		return fmt.Errorf("native field codec: %s", C.GoString(&message[0]))
	}
	return nil
}
