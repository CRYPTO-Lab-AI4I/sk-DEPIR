//go:build liftrs_cpp && cgo

package liftrs

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// One decision-focused suite,not a RAM grid or full encoding. At N=2^22,
// serialized16% and native10% both retain exactly3,355,440 RAM bytes. Full-cache
// endpoints distinguish conversion benefit from reduced coverage at equal RAM.
func TestStreamingNativeCachePolicyProfile(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit bounded native RAM policy comparison")
	}
	var rows []map[string]any
	for _, s := range []int{17, 18} {
		fixture := makeCoupledComponentFixture[uint64](t, s, 22, filepath.Join(cache, fmt.Sprintf("s%d", s)))
		profileCoupledChoices(t, fixture, out, &rows, []coupledCacheChoice{{"serialized", 0}, {"serialized", 16}, {"native", 10}, {"native", 16}, {"serialized", 100}, {"native", 100}}, "native-policy", 0)
	}
}
