//go:build liftrs_cpp && cgo

package liftrs

import (
	"testing"
)

func TestStreamingCodecClientCPU(t *testing.T) {
	checkStreamingTaylorSnapshotClient(t, "cpu", "", "go", "native", "native-decode")
	for _, codec := range []string{"native", "native-decode"} {
		t.Setenv("PIR_COUPLED_FIELD_CODEC", codec)
		checkStreamingUnionCoefficients(t, "cpu")
	}
}
