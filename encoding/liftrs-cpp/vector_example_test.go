//go:build liftrs_cpp && cgo

package liftrscpp_test

import (
	"fmt"
	cpp "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cpp"
	"reflect"
)

func ExampleWideMatrix_ApplyVectors64() {
	matrix, err := cpp.NewWideMatrix(4, 0x13, 4, 2)
	if err != nil {
		panic(err)
	}
	defer matrix.Close()
	// Two complete4-coefficient rows, interleaved as coefficient*count+vector.
	// first=2 selects global rows2 and3 without offsetting local buffers.
	input := []uint64{1, 2, 3, 4, 5, 6, 7, 8}
	data := append([]uint64(nil), input...)
	scratch := make([]uint64, 2*4) // two active CPU workers, one vector each
	if _, err = matrix.ApplyVectors64(data, scratch, 2, false, false, 2, 2); err != nil {
		panic(err)
	}
	if _, err = matrix.ApplyVectors64(data, scratch, 2, false, true, 2, 2); err != nil {
		panic(err)
	}
	fmt.Println(reflect.DeepEqual(input, data))
	// Output: true
}
