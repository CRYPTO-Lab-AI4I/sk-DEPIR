package liftrs

import (
	"bytes"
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
// preprocessing is repeated. Small references use Go; the admitted larger case
// uses the resident native layout and is explicitly not an independent Go oracle.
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
		Reference    string `json:"reference"`
	}
	manifest, err := os.ReadFile(os.Getenv("PIR_STREAM_CLI_FIXTURE"))
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(manifest, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.S < 2 || fixture.S > 13 || fixture.N != 1<<uint(2*fixture.S) || fixture.K == 0 || fixture.K > fixture.N/2 || (fixture.Reference == "" && (fixture.S > 10 || (fixture.SupportWidth != 4 && fixture.SupportWidth != 8))) || (fixture.Reference != "" && fixture.Reference != "resident-cpp") {
		t.Fatal("bounded retained reference shape")
	}
	start := time.Now()
	streamTileEvent("cli-reference", "started", 0, 1, "references", nil)
	codePath, supportPath := filepath.Join(directory, "online.bin"), filepath.Join(directory, "support.bin")
	digest := fixture.CodeSHA // LoadScalingCode verifies the entire trusted digest.
	supportDigest := fixture.SupportSHA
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
	if h.Spec != (Spec{fixture.S, 2, fixture.T}) || h.K != fixture.K || h.N != fixture.N {
		t.Fatal("retained code/support shape")
	}
	var basis *OrbitBasis
	if fixture.Reference == "" {
		support, err := os.ReadFile(supportPath)
		if err != nil {
			t.Fatal(err)
		}
		if len(support) != fixture.SupportWidth*int(h.K) || fmt.Sprintf("%x", sha256.Sum256(support)) != supportDigest {
			t.Fatal("retained support shape/hash")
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
		basis, err = LoadOrbit(archive)
		if err != nil {
			t.Fatal(err)
		}
		if basis.polynomial != h.Polynomial || basis.delta != h.Delta || uint64(basis.omega) != h.Omega {
			t.Fatal("Go reference coordinates differ")
		}
	}
	random := rand.New(rand.NewSource(530019))
	message := make([]uint32, h.K)
	for j := range message {
		message[j] = uint32(random.Intn(1 << uint(fixture.S)))
	}
	if err = os.WriteFile(filepath.Join(directory, "message-packed.bin"), canonicalPackedOracle(message, fixture.S), 0600); err != nil {
		t.Fatal(err)
	}
	var word []uint32
	referenceKind := "independent-go"
	var referenceWorkspace uint64
	if fixture.Reference == "resident-cpp" {
		// This separate resident64-bit schedule shares native arithmetic with the
		// client; agreement is a layout/pipeline check, not an independent proof.
		referenceKind = "resident-cpp"
		encoder, e := code.WithWideCPP(4)
		if e != nil {
			t.Fatal(e)
		}
		defer encoder.Close()
		workspace, e := encoder.NewWorkspace(4 << 30)
		if e != nil {
			t.Fatal(e)
		}
		referenceWorkspace = workspace.Bytes()
		word, err = encoder.Encode(message, workspace)
	} else {
		reference := &CyclicEncoder{basis: basis, p: code.p, spectrum: code.spectrum32}
		word, err = reference.Encode(message)
	}
	if err != nil {
		t.Fatal(err)
	}
	expected := canonicalPackedOracle(word, fixture.S)
	if err = os.WriteFile(filepath.Join(directory, "oracle-packed.bin"), expected, 0600); err != nil {
		t.Fatal(err)
	}
	row := map[string]any{"s": fixture.S, "t": fixture.T, "n": h.N, "k": h.K, "code_sha256": digest, "support_sha256": supportDigest, "input_bytes": (uint64(len(message))*uint64(fixture.S) + 7) / 8, "packed_output_bytes": len(expected), "output_sha256": fmt.Sprintf("%x", sha256.Sum256(expected)), "reference_seconds": time.Since(start).Seconds(), "reference": referenceKind, "reference_workspace_bytes": referenceWorkspace, "scope": "Reference uses the explicitly named backend plus independent bit-address packing; resident CPP shares native arithmetic and is not an independent Go oracle. Arrays outside streaming-client timing."}
	data, err := json.MarshalIndent(row, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(os.Getenv("PIR_STREAM_OUTPUT_OUT"), "fixture.json"), append(data, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
	streamTileEvent("cli-reference", "verified", 1, 1, "references", row)
}

// Validate the larger fixture's native reference path against independent small
// Go arithmetic before invoking it on retained s13 data in an admitted job.
func TestStreamingCLIResidentReference(t *testing.T) {
	if !nativeStreamingAvailable() {
		t.Skip("native reference unavailable")
	}
	reference, raw, _, _ := coefficientFileFixture(t, 4)
	h, err := ReadScalingCodeHeader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	directory, out := t.TempDir(), t.TempDir()
	if err = os.WriteFile(filepath.Join(directory, "online.bin"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	manifest, _ := json.Marshal(map[string]any{"s": 4, "t": h.Spec.CurveDegree, "k": h.K, "n": h.N, "code_sha256": fmt.Sprintf("%x", sha256.Sum256(raw)), "reference": "resident-cpp"})
	path := filepath.Join(out, "fixture-spec.json")
	if err = os.WriteFile(path, manifest, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PIR_STREAM_CLI_DATA", directory)
	t.Setenv("PIR_STREAM_OUTPUT_OUT", out)
	t.Setenv("PIR_STREAM_CLI_FIXTURE", path)
	TestStreamingCLIReferenceFixture(t)
	random := rand.New(rand.NewSource(530019))
	message := make([]uint32, h.K)
	for j := range message {
		message[j] = uint32(random.Intn(16))
	}
	word, err := reference.Encode(message)
	if err != nil {
		t.Fatal(err)
	}
	actual, err := os.ReadFile(filepath.Join(directory, "oracle-packed.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(actual, canonicalPackedOracle(word, 4)) {
		t.Fatal("resident fixture differs from independent Go")
	}
}
