//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	cpp "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cpp"
)

// Measure actual64-MiB word tiles separately from smaller complete transforms;
// do not substitute a kernel ratio for end-to-end benefit. Both include checks.
func measureFieldCodecTiles(t *testing.T, out string) {
	const count = 1 << 23
	words, decoded := make([]uint64, count), make([]uint64, count)
	raw := make([]byte, 5*count)
	var samples []map[string]any
	for _, bits := range []int{34, 36} {
		mask := uint64(1)<<uint(bits) - 1
		for j := range words {
			words[j] = uint64(j) * 0x9e3779b97f4a7c15 & mask
		}
		words[0] = mask
		if err := encodeField40Go(raw, words, bits); err != nil {
			t.Fatal(err)
		}
		golden := sha256.Sum256(raw)
		for trial := 0; trial < 3; trial++ {
			order := []string{"go", "cpp"}
			if trial%2 != 0 {
				order = []string{"cpp", "go"}
			}
			for _, kind := range []string{"decode", "encode"} {
				for _, name := range order {
					began := time.Now()
					var err error
					if kind == "decode" {
						if name == "go" {
							err = decodeField40Go(decoded, raw, bits)
						} else {
							err = cpp.DecodeField40(decoded, raw, bits)
						}
					} else {
						if name == "go" {
							err = encodeField40Go(raw, words, bits)
						} else {
							err = cpp.EncodeField40(raw, words, bits)
						}
					}
					elapsed := time.Since(began).Seconds()
					if err != nil {
						t.Fatal(err)
					}
					if kind == "decode" {
						if !slices.Equal(words, decoded) {
							t.Fatal("codec tile decode")
						}
					} else if sha256.Sum256(raw) != golden {
						t.Fatal("codec tile encode")
					}
					samples = append(samples, map[string]any{"bits": bits, "words": count, "raw_bytes": len(raw), "kind": kind, "backend": name, "trial": trial, "seconds": elapsed, "verified": true, "raw_sha256": fmt.Sprintf("%x", golden)})
				}
			}
		}
	}
	data, err := json.MarshalIndent(samples, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(out, "codec-tiles.json"), append(data, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestStreamingNativeFieldCodecProfile(t *testing.T) {
	measureFieldCodecProfiles(t, []string{"go", "native"}, true)
}

func TestStreamingFieldCodecChoiceProfile(t *testing.T) {
	measureFieldCodecProfiles(t, []string{"go", "native", "native-decode"}, false)
}

// The choice experiment reuses both checked directions without retiming kernels.
func measureFieldCodecProfiles(t *testing.T, modes []string, kernels bool) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit bounded field codec comparison")
	}
	if kernels {
		measureFieldCodecTiles(t, out)
	}
	var rows []map[string]any
	for _, mode := range modes {
		for _, s := range []int{17, 18} {
			label := "s17-byte"
			if s == 18 {
				label = "s18-byte"
			}
			dir := filepath.Join(cache, mode+"-"+label)
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			cfg := fileFFTIntegrationConfig{FieldCodec: mode, FieldPacking: true, InPlace: true, GPUBlocks: true, ProfileCallbacks: true, ReadMode: "coalesced", HostLimit: 64 << 20, TileWords: 1 << 20, Edge: 512, Fused: 5}
			row := measureFileFFTIntegration[uint64](t, s, 22, dir, cfg)
			row["label"], row["native_field_codec"], row["codec_mode"] = label, mode != "go", mode
			rows = append(rows, row)
			data, err := json.MarshalIndent(rows, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(filepath.Join(out, "cases.json"), append(data, '\n'), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
}
