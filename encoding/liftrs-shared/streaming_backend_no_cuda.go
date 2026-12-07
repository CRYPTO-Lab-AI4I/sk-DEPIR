//go:build !liftrs_cpp || !liftrs_cuda || !cgo

package liftrs

import "fmt"

func cudaStreamingAvailable() bool { return false }
func newCUDAStreamingBackend[Word transposeWord](_ fileClientPlan, cpu streamingBackendOwner[Word]) (streamingBackendOwner[Word], error) {
	cpu.close()
	return streamingBackendOwner[Word]{}, fmt.Errorf("CUDA streaming backend unavailable; build with liftrs_cpp,liftrs_cuda and cgo")
}
