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
		t.Skip("explicit bounded retained CLI fixture")
	}
	// The admitted runner supplies a pinned fixture manifest, including historical
	// support-slot width. This reference does not change production file readers.
	var fixture struct {
		S, T         int
		K, N         uint64
		SupportWidth int    `json:"support_width"`
		CodeSHA      string `json:"code_sha256"`
		SupportSHA   string `json:"support_sha256"`
	}
	manifest, err := os.ReadFile(os.Getenv("PIR_STREAM_CLI_FIXTURE"))
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(manifest, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.S < 2 || fixture.S > 10 || fixture.N != 1<<uint(2*fixture.S) || fixture.K == 0 || fixture.K > fixture.N/2 || (fixture.SupportWidth != 4 && fixture.SupportWidth != 8) {
		t.Fatal("bounded retained reference shape")
	}
	start := time.Now()
	streamTileEvent("cli-reference", "started", 0, 1, "references", nil)
	codePath, supportPath := filepath.Join(directory, "online.bin"), filepath.Join(directory, "support.bin")
	raw, err := os.ReadFile(codePath)
	if err != nil {
		t.Fatal(err)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(raw))
	if digest != fixture.CodeSHA {
		t.Fatal("retained code hash")
	}
	support, err := os.ReadFile(supportPath)
	if err != nil {
		t.Fatal(err)
	}
	supportDigest := fmt.Sprintf("%x", sha256.Sum256(support))
	if supportDigest != fixture.SupportSHA {
		t.Fatal("retained support hash")
	}
	file, err := os.Open(codePath)
	if err != nil {
		t.Fatal(err)
	}
	code, err := LoadScalingCode(file, digest, ScalingCodeLimits{fixture.N, 8 * fixture.N})
	file.Close()
	if err != nil {
		t.Fatal(err)
	}
	h := code.header
	if h.Spec != (Spec{fixture.S, 2, fixture.T}) || h.K != fixture.K || h.N != fixture.N || len(support) != fixture.SupportWidth*int(h.K) {
		t.Fatal("retained code/support shape")
	}
	indices := make([]int, h.K)
	for j := range indices {
		value := uint64(binary.LittleEndian.Uint32(support[j*fixture.SupportWidth:]))
		if fixture.SupportWidth == 8 {
			value = binary.LittleEndian.Uint64(support[j*8:])
		}
		if value >= h.N {
			t.Fatal("support exponent outside domain")
		}
		indices[j] = int(value)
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
		message[j] = uint32(random.Intn(1 << uint(fixture.S)))
	}
	if err = os.WriteFile(filepath.Join(directory, "message-packed.bin"), canonicalPackedOracle(message, fixture.S), 0600); err != nil {
		t.Fatal(err)
	}
	reference := &CyclicEncoder{basis: basis, p: code.p, spectrum: code.spectrum32}
	word, err := reference.Encode(message)
	if err != nil {
		t.Fatal(err)
	}
	expected := canonicalPackedOracle(word, fixture.S)
	if err = os.WriteFile(filepath.Join(directory, "oracle-packed.bin"), expected, 0600); err != nil {
		t.Fatal(err)
	}
	row := map[string]any{"s": fixture.S, "t": fixture.T, "n": h.N, "k": h.K, "code_sha256": digest, "support_sha256": supportDigest, "input_bytes": (uint64(len(message))*uint64(fixture.S) + 7) / 8, "packed_output_bytes": len(expected), "output_sha256": fmt.Sprintf("%x", sha256.Sum256(expected)), "reference_seconds": time.Since(start).Seconds(), "scope": "Independent Go orbit/prefix-product/array-FFT/canonical-map/bit-address oracle using retained verified code/support; fixture arrays outside client timing"}
	data, err := json.MarshalIndent(row, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(os.Getenv("PIR_STREAM_OUTPUT_OUT"), "fixture.json"), append(data, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
	streamTileEvent("cli-reference", "verified", 1, 1, "references", row)
}
