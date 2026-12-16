//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"os"
	"testing"
)

// Larger odd geometry exercises the same wide-field preparation/FFT and cache
// paths as existing curves. No database encoding or consumer-GPU claim follows.
func TestStreamingMemorySpectrumProfile(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit wide-field RAM spectrum profile")
	}
	var rows []map[string]any
	measureResidentCurve[uint64](t, 18, 25, out, cache, &rows)
}
