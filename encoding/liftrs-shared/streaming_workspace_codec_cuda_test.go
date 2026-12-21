//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import "testing"

// The changed operation is host conversion after GPU arithmetic completes. No
// GPU context is needed to verify that the adapter preserves this owner callback;
// numerical GPU codec/output coverage is retained in the existing client suite.
func TestStreamingWorkspaceFlushCodecGPUAdapter(t *testing.T) {
	for _, decodeOnly := range []bool{false, true} {
		codec := cppFieldWordCodec(decodeOnly)
		cpu := fileFFTBackend[uint64]{FieldCodec: codec}
		gpu := cudaFileFFTBackend(cpu, nil)
		if gpu.FieldCodec != codec || (gpu.FieldCodec.Encode == nil) != decodeOnly {
			t.Fatal("GPU adapter lost the host codec policy")
		}
	}
}
