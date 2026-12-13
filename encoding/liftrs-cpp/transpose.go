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

// Transpose32 writes the row-major transpose into an equally sized disjoint
// buffer. Dimensions need not be powers of two. Buffers are borrowed synchronously;
// workers is 1..64 and no additional principal array or pointer is retained.
func Transpose32(source, destination []uint32, rows, columns uint64, workers int) error {
	return transposeWords(source, destination, rows, columns, workers)
}

// Transpose64 has the same ownership and dimension rules as Transpose32.
func Transpose64(source, destination []uint64, rows, columns uint64, workers int) error {
	return transposeWords(source, destination, rows, columns, workers)
}

func transposeWords[Word uint32 | uint64](source, destination []Word, rows, columns uint64, workers int) error {
	if rows == 0 || columns == 0 || rows > ^uint64(0)/columns || rows*columns != uint64(len(source)) || len(source) != len(destination) || workers < 1 || workers > 64 {
		return fmt.Errorf("invalid transpose extent/workers")
	}
	width := unsafe.Sizeof(source[0])
	a, b := uintptr(unsafe.Pointer(&source[0])), uintptr(unsafe.Pointer(&destination[0]))
	bytes := uintptr(len(source)) * width
	if (a <= b && b-a < bytes) || (b < a && a-b < bytes) {
		return fmt.Errorf("overlapping transpose buffers")
	}
	var message [512]C.char
	code := C.liftrs_transpose_words(unsafe.Pointer(&source[0]), unsafe.Pointer(&destination[0]), C.size_t(len(source)), C.size_t(rows), C.size_t(columns), C.uint(width), C.uint(workers), &message[0], C.size_t(len(message)))
	runtime.KeepAlive(source)
	runtime.KeepAlive(destination)
	if code != 0 {
		return fmt.Errorf("native transpose: %s", C.GoString(&message[0]))
	}
	return nil
}
