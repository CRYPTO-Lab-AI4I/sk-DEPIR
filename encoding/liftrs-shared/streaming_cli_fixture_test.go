package liftrs

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Read-only reuse of already published genuine preprocessing; no discovery or
// preprocessing is repeated. The reference uses independent Go array arithmetic.
func TestStreamingCLIReferenceFixture(t *testing.T) {
	directory := os.Getenv("PIR_STREAM_CLI_DATA")
	if directory == "" {
		t.Skip("explicit retained s8 CLI fixture")
	}
	start := time.Now()
	streamTileEvent("cli-reference", "started", 0, 1, "references", nil)
	codePath, supportPath := filepath.Join(directory, "online.bin"), filepath.Join(directory, "support.bin")
	raw, err := os.ReadFile(codePath)
	if err != nil {
		t.Fatal(err)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(raw))
	if digest != "703fc47eb7cb3d085334b8c3cf48abb0bfbf700ca031aea087dcc4b293b78526" {
		t.Fatal("retained s8 code hash")
	}
	support, err := os.ReadFile(supportPath)
	if err != nil {
		t.Fatal(err)
	}
	supportDigest := fmt.Sprintf("%x", sha256.Sum256(support))
	if supportDigest != "4649f219d7fc33861e425fc33e399a780fe12ddb09a11c92144c242410277d32" {
		t.Fatal("retained support hash")
	}
	file, err := os.Open(codePath)
	if err != nil {
		t.Fatal(err)
	}
	code, err := LoadScalingCode(file, digest, ScalingCodeLimits{65536, 1 << 20})
	file.Close()
	if err != nil {
		t.Fatal(err)
	}
	h := code.header
	if h.Spec != (Spec{8, 2, 5}) || h.K != 7381 || h.N != 65536 || len(support) != 4*int(h.K) {
		t.Fatal("retained code/support shape")
	}
	indices := make([]int, h.K)
	for j := range indices {
		indices[j] = int(binary.LittleEndian.Uint32(support[j*4:]))
	}
	archive, err := json.Marshal(struct {
		Version int
		Spec    Spec
		Support []int
	}{1, h.Spec, indices})
	if err != nil {
		t.Fatal(err)
	}
	basis, err := LoadOrbit(archive)
	if err != nil {
		t.Fatal(err)
	}
	if basis.polynomial != h.Polynomial || basis.delta != h.Delta || uint64(basis.omega) != h.Omega {
		t.Fatal("Go reference coordinates differ")
	}
	random := rand.New(rand.NewSource(530019))
	message := make([]uint32, h.K)
	for j := range message {
		message[j] = uint32(random.Intn(256))
	}
	if err = os.WriteFile(filepath.Join(directory, "message-packed.bin"), canonicalPackedOracle(message, 8), 0600); err != nil {
		t.Fatal(err)
	}
	reference := &CyclicEncoder{basis: basis, p: code.p, spectrum: code.spectrum32}
	word, err := reference.Encode(message)
	if err != nil {
		t.Fatal(err)
	}
	expected := canonicalPackedOracle(word, 8)
	if err = os.WriteFile(filepath.Join(directory, "oracle-packed.bin"), expected, 0600); err != nil {
		t.Fatal(err)
	}
	row := map[string]any{"s": 8, "t": 5, "n": h.N, "k": h.K, "code_sha256": digest, "support_sha256": supportDigest, "input_bytes": len(message), "packed_output_bytes": len(expected), "output_sha256": fmt.Sprintf("%x", sha256.Sum256(expected)), "reference_seconds": time.Since(start).Seconds(), "scope": "Independent Go orbit/prefix-product/array-FFT/canonical-map/bit-address oracle using retained verified code/support; fixture arrays outside client timing"}
	data, err := json.MarshalIndent(row, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(os.Getenv("PIR_STREAM_OUTPUT_OUT"), "fixture.json"), append(data, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
	streamTileEvent("cli-reference", "verified", 1, 1, "references", row)
}
