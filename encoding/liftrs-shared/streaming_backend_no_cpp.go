//go:build !liftrs_cpp || !cgo

package liftrs

import "fmt"

func nativeStreamingAvailable() bool { return false }
func newCPUStreamingBackend[Word transposeWord](fileClientPlan) (streamingBackendOwner[Word], error) {
	return streamingBackendOwner[Word]{}, fmt.Errorf("native streaming backend unavailable; build with liftrs_cpp and cgo")
}

func nativeCPUArithmeticAvailable(string) bool { return false }
