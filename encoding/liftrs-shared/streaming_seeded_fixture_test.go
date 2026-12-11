package liftrs

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Deterministic experiment input only: this is not protocol randomness. Match
// retained seed71 messages without an expanded database array. The degree/count
// bounds cover the scaling study; actual run admission is separate.
func writeSeededPackedFixture(writer io.Writer, s int, count uint64, seed int64, notice func(uint64, uint64)) (uint64, string, error) {
	if s < 2 || s > 20 || count == 0 || count > 1<<40 {
		return 0, "", fmt.Errorf("seeded fixture bounds")
	}
	hash := sha256.New()
	stats := fileOutputStats{}
	sink := packedFileSink{writer: writer, buffer: make([]byte, 64<<10), hash: hash, stats: &stats, s: uint(s)}
	random := rand.New(rand.NewSource(seed))
	last := time.Now()
	if notice != nil {
		notice(0, count)
	}
	for j := uint64(0); j < count; j++ {
		if err := sink.value(uint32(random.Intn(1 << uint(s)))); err != nil {
			return stats.PackedBytes, "", err
		}
		if notice != nil && (j+1)%(1<<20) == 0 && time.Since(last) >= 30*time.Second {
			notice(j+1, count)
			last = time.Now()
		}
	}
	if sink.bits != 0 {
		sink.buffer[sink.used] = byte(sink.acc)
		sink.used++
	}
	if err := sink.flush(); err != nil {
		return stats.PackedBytes, "", err
	}
	if notice != nil {
		notice(count, count)
	}
	return stats.PackedBytes, fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func TestStreamingSeededInputFixture(t *testing.T) {
	directory := os.Getenv("PIR_STREAM_CLI_DATA")
	if directory == "" {
		t.Skip("explicit historical packed fixture")
	}
	raw, err := os.ReadFile(os.Getenv("PIR_STREAM_CLI_FIXTURE"))
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		S, T        int
		K, N        uint64
		CodeSHA     string `json:"code_sha256"`
		OracleSHA   string `json:"oracle_sha256"`
		Seed        int64  `json:"message_seed"`
		Environment string `json:"reference_environment"`
	}
	if err = json.Unmarshal(raw, &spec); err != nil {
		t.Fatal(err)
	}
	if spec.Environment == "" {
		spec.Environment = "laptop" // Preserve the provenance of older manifests.
	}
	if spec.Environment != "HPC" && spec.Environment != "laptop" {
		t.Fatal("historical reference environment")
	}
	// Use the canonical artifact layout, including P as well as the spectrum.
	// The older 8*N proxy is smaller than the complete s17 payload.
	shape, _, err := canonicalScalingCodeHeader(spec.S, spec.T, spec.K, spec.N)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	// An admitted experiment may borrow retained code read-only instead of copying it.
	codePath := os.Getenv("PIR_STREAM_CLI_CODE")
	if codePath == "" {
		codePath = filepath.Join(directory, "online.bin")
	}
	code, err := openStreamingCode(codePath, spec.CodeSHA, ScalingCodeLimits{MaxElements: spec.N, MaxPayloadBytes: shape.Bytes - shape.POffset}, func(done, total uint64) { streamTileEvent("historical-code", "progress", done, total, "bytes", nil) })
	if err != nil {
		t.Fatal(err)
	}
	defer code.Close()
	h := code.header
	if h.Spec != (Spec{spec.S, 2, spec.T}) || h.K != spec.K || h.N != spec.N || spec.S < 2 || spec.S > 20 {
		t.Fatal("historical fixture shape")
	}
	oracle, err := os.Open(filepath.Join(directory, "oracle-packed.bin"))
	if err != nil {
		t.Fatal(err)
	}
	info, err := oracle.Stat()
	if err != nil {
		t.Fatal(err)
	}
	hash := sha256.New()
	_, err = io.CopyBuffer(hash, oracle, make([]byte, 64<<10))
	oracle.Close()
	if err != nil {
		t.Fatal(err)
	}
	if uint64(info.Size()) != (h.N*uint64(spec.S)+7)/8 || fmt.Sprintf("%x", hash.Sum(nil)) != spec.OracleSHA {
		t.Fatal("historical oracle extent/hash")
	}
	input, err := os.OpenFile(filepath.Join(directory, "message-packed.bin"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	count, digest, err := writeSeededPackedFixture(input, spec.S, spec.K, spec.Seed, func(done, total uint64) { streamTileEvent("seeded-input", "progress", done, total, "values", nil) })
	if err == nil {
		err = input.Sync()
	}
	closeErr := input.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	if count != (h.K*uint64(spec.S)+7)/8 {
		t.Fatal("packed input extent")
	}
	row := map[string]any{"s": spec.S, "t": spec.T, "k": spec.K, "n": spec.N, "code_sha256": spec.CodeSHA, "support_sha256": "", "input_bytes": count, "input_sha256": digest, "packed_output_bytes": info.Size(), "output_sha256": spec.OracleSHA, "reference": "historical-packed", "reference_workspace_bytes": 0, "reference_seconds": 0, "input_preparation_seconds": time.Since(start).Seconds(), "message_seed": spec.Seed, "scope": fmt.Sprintf("Retained verified %s packed output; only deterministic seed-matched input generated with bounded buffers. No reference encoding or full arithmetic independence claim.", spec.Environment)}
	saved, err := json.MarshalIndent(row, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(os.Getenv("PIR_STREAM_OUTPUT_OUT"), "fixture.json"), append(saved, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestStreamingSeededPacking(t *testing.T) {
	for _, s := range []int{4, 13, 14, 15, 16, 20} {
		for _, count := range []uint64{1, 17, 100003} {
			var out bytes.Buffer
			n, digest, err := writeSeededPackedFixture(&out, s, count, 71, nil)
			if err != nil {
				t.Fatal(err)
			}
			random := rand.New(rand.NewSource(71))
			values := make([]uint32, count)
			for j := range values {
				values[j] = uint32(random.Intn(1 << uint(s)))
			}
			want := canonicalPackedOracle(values, s)
			if !bytes.Equal(out.Bytes(), want) || n != uint64(len(want)) || digest != fmt.Sprintf("%x", sha256.Sum256(want)) {
				t.Fatal("seed/order/padding/flush mismatch", s, count)
			}
		}
	}
}

func TestStreamingSeededPackingBounds(t *testing.T) {
	for _, c := range []struct {
		s int
		n uint64
	}{{1, 1}, {21, 1}, {16, 0}, {16, 1<<40 + 1}} {
		var out bytes.Buffer
		if _, _, err := writeSeededPackedFixture(&out, c.s, c.n, 71, nil); err == nil || out.Len() != 0 {
			t.Fatal("invalid bounds wrote data", c)
		}
	}
}

// Exercise the complete retained-output adapter with an independent genuine Go
// word before using a larger historical native output in an admitted experiment.
func checkStreamingHistoricalPackedFixture(t *testing.T, borrowed bool) {
	reference, raw, _, _ := coefficientFileFixture(t, 4)
	h, err := ReadScalingCodeHeader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	random := rand.New(rand.NewSource(71))
	message := make([]uint32, h.K)
	for j := range message {
		message[j] = uint32(random.Intn(16))
	}
	word, err := reference.Encode(message)
	if err != nil {
		t.Fatal(err)
	}
	oracle := canonicalPackedOracle(word, 4)
	data, out := t.TempDir(), t.TempDir()
	codePath := filepath.Join(data, "online.bin")
	if borrowed {
		codePath = filepath.Join(t.TempDir(), "retained-code.bin")
	}
	for name, value := range map[string][]byte{"online.bin": raw, "oracle-packed.bin": oracle} {
		path := filepath.Join(data, name)
		if name == "online.bin" {
			path = codePath
		}
		if err = os.WriteFile(path, value, 0600); err != nil {
			t.Fatal(err)
		}
	}
	manifestEnvironment, wantEnvironment := "", "laptop"
	if borrowed {
		manifestEnvironment, wantEnvironment = "HPC", "HPC"
	}
	manifest, _ := json.Marshal(map[string]any{"s": 4, "t": h.Spec.CurveDegree, "k": h.K, "n": h.N, "code_sha256": fmt.Sprintf("%x", sha256.Sum256(raw)), "oracle_sha256": fmt.Sprintf("%x", sha256.Sum256(oracle)), "message_seed": 71, "reference_environment": manifestEnvironment})
	spec := filepath.Join(out, "spec.json")
	if err = os.WriteFile(spec, manifest, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PIR_STREAM_CLI_CODE", codePath)
	t.Setenv("PIR_STREAM_CLI_DATA", data)
	t.Setenv("PIR_STREAM_OUTPUT_OUT", out)
	t.Setenv("PIR_STREAM_CLI_FIXTURE", spec)
	TestStreamingSeededInputFixture(t)
	actual, err := os.ReadFile(filepath.Join(data, "message-packed.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(actual, canonicalPackedOracle(message, 4)) {
		t.Fatal("historical input seed/bit order mismatch")
	}
	var metadata map[string]any
	saved, err := os.ReadFile(filepath.Join(out, "fixture.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(saved, &metadata); err != nil {
		t.Fatal(err)
	}
	retained, e := os.ReadFile(codePath)
	if e != nil || !bytes.Equal(retained, raw) {
		t.Fatal("borrowed source mutated", e)
	}
	if borrowed {
		if _, e = os.Stat(filepath.Join(data, "online.bin")); !os.IsNotExist(e) {
			t.Fatal("unexpected code copy", e)
		}
	}
	if !bytes.Contains([]byte(metadata["scope"].(string)), []byte(wantEnvironment)) {
		t.Fatal("reference environment mislabel")
	}
	if metadata["reference"] != "historical-packed" || metadata["reference_seconds"] != float64(0) {
		t.Fatal("reference rerun/mislabel")
	}
}

func TestStreamingHistoricalPackedFixture(t *testing.T) {
	checkStreamingHistoricalPackedFixture(t, false)
}
func TestStreamingBorrowedPackedFixture(t *testing.T) { checkStreamingHistoricalPackedFixture(t, true) }

func TestStreamingSeededWideCodeLimit(t *testing.T) {
	h, _, err := canonicalScalingCodeHeader(17, 5, 3876566203, 1<<34)
	if err != nil {
		t.Fatal(err)
	}
	if h.Bytes-h.POffset != 152945218288 || h.Bytes-h.POffset <= 8*h.N {
		t.Fatal("wide fixture must admit P plus the complete spectrum", h)
	}
}
