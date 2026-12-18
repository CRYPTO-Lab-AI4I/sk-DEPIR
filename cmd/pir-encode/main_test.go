package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	lrs "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-shared"
)

func commandFixture(t *testing.T) (string, recipe) {
	t.Helper()
	root := t.TempDir()
	var raw bytes.Buffer
	raw.WriteString("LRSprobe1")
	for _, v := range []uint32{4, 4, 29, 256} {
		if err := binary.Write(&raw, binary.LittleEndian, v); err != nil {
			t.Fatal(err)
		}
	}
	raw.Write(make([]byte, 4*30+4*256)) // Header-valid, intentionally unverified payload.
	if err := os.WriteFile(filepath.Join(root, "code.bin"), raw.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	r := recipe{Version: 1, MemoryMode: "disk-stream", Files: lrs.StreamingClientFiles{CodePath: "code.bin", MessagePath: "missing-input.bin", Directory: "new-session", CodeSHA256: "0000000000000000000000000000000000000000000000000000000000000000", Revision: "0000000000000000000000000000000000000000", CodeLimits: lrs.ScalingCodeLimits{MaxElements: 256, MaxPayloadBytes: 4096}}, Options: lrs.StreamingClientOptions{Backend: "cuda", Workers: 4, Prefix: lrs.StreamingTileOptions{TileBytes: 1024, TransposeEdge: 4, FuseLevels: 1, TaylorReads: "packed"}, Full: lrs.StreamingTileOptions{TileBytes: 2048, TransposeEdge: 4, FuseLevels: 1, TaylorReads: "packed"}, Output: lrs.StreamingOutputOptions{Mode: "bucket", BucketBits: 4, TagBytes: 4096, BucketBytes: 256, ChunkBytes: 257}, HostBufferLimit: 32 << 20, BackendHostReserve: 8 << 20, DeviceMemoryLimit: 512 << 20, DeviceReserve: 64 << 20, CUDAPath: "missing-plugin.so"}}
	path := filepath.Join(root, "recipe.json")
	writeRecipe(t, path, r)
	return path, r
}
func writeRecipe(t *testing.T, path string, r recipe) {
	t.Helper()
	raw, e := json.Marshal(r)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(path, raw, 0600); e != nil {
		t.Fatal(e)
	}
}
func TestDryRunNoBackendOrWrites(t *testing.T) {
	path, _ := commandFixture(t)
	before, e := os.ReadDir(filepath.Dir(path))
	if e != nil {
		t.Fatal(e)
	}
	var out, logs bytes.Buffer
	if e = run([]string{"-config", path, "-dry-run"}, &out, &logs); e != nil {
		t.Fatal(e)
	}
	var result report
	if e = json.Unmarshal(out.Bytes(), &result); e != nil {
		t.Fatal(e)
	}
	if result.MemoryMode != "disk-stream" || result.Mode != "dry-run" || !result.HeaderOnlyUnverified || result.Profile != "" || result.Result != nil || logs.Len() != 0 {
		t.Fatal(result, logs.String())
	}
	after, e := os.ReadDir(filepath.Dir(path))
	if e != nil || len(after) != len(before) {
		t.Fatal("dry-run created files", e)
	}
}
func TestRecipeAdmission(t *testing.T) {
	path, r := commandFixture(t)
	if decoded, e := readRecipe(path); e != nil || !filepath.IsAbs(decoded.Files.CodePath) || !filepath.IsAbs(decoded.Options.CUDAPath) {
		t.Fatal(decoded, e)
	}
	r.MemoryMode = ""
	writeRecipe(t, path, r)
	if _, e := readRecipe(path); e == nil {
		t.Fatal("implicit disk mode")
	}
	if e := os.WriteFile(path, []byte(`{"version":1,"memory_mode":"disk-stream","unexpected":true}`), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := readRecipe(path); e == nil {
		t.Fatal("unknown recipe field")
	}
	if e := os.WriteFile(path, bytes.Repeat([]byte(" "), 65537), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := readRecipe(path); e == nil {
		t.Fatal("unbounded recipe")
	}
}

func TestDiskReuseDryRun(t *testing.T) {
	path, _ := commandFixture(t)
	var out, logs bytes.Buffer
	if e := run([]string{"-config", path, "-dry-run", "-disk-mode", "reuse"}, &out, &logs); e != nil {
		t.Fatal(e)
	}
	var r report
	if e := json.Unmarshal(out.Bytes(), &r); e != nil {
		t.Fatal(e)
	}
	if r.Plan.Options.DiskMode != "reuse" || r.Plan.WorkspaceBytes != 8*r.Plan.Header.N {
		t.Fatal("disk selection/ledger", r.Plan)
	}
	out.Reset()
	if e := run([]string{"-config", path, "-dry-run", "-disk-mode", "auto"}, &out, &logs); e == nil {
		t.Fatal("unknown disk mode")
	}
}

func TestByteRecordsDryRun(t *testing.T) {
	path, _ := commandFixture(t)
	var out, logs bytes.Buffer
	if e := run([]string{"-config", path, "-dry-run", "-disk-mode", "reuse", "-record-packing", "byte"}, &out, &logs); e != nil {
		t.Fatal(e)
	}
	var r report
	if e := json.Unmarshal(out.Bytes(), &r); e != nil {
		t.Fatal(e)
	}
	if r.Plan.Options.Output.RecordPacking != "byte" || r.Plan.WorkspaceBytes != 4*r.Plan.Header.N {
		t.Fatal("record width ledger", r.Plan)
	}
}

func TestByteFieldsDryRun(t *testing.T) {
	path, _ := commandFixture(t)
	var out, logs bytes.Buffer
	if e := run([]string{"-config", path, "-dry-run", "-disk-mode", "reuse", "-record-packing", "byte", "-field-packing", "byte"}, &out, &logs); e != nil {
		t.Fatal(e)
	}
	var r report
	if e := json.Unmarshal(out.Bytes(), &r); e != nil {
		t.Fatal(e)
	}
	if r.Plan.Options.FieldPacking != "byte" || r.Plan.WorkspaceBytes != r.Plan.Header.N {
		t.Fatal("field width ledger", r.Plan)
	}
}

func TestGPUBlocksDryRun(t *testing.T) {
	path, r := commandFixture(t)
	r.Options.GPUBlocks = true
	writeRecipe(t, path, r)
	var out, logs bytes.Buffer
	if e := run([]string{"-config", path, "-dry-run"}, &out, &logs); e != nil {
		t.Fatal(e)
	}
	var got report
	if e := json.Unmarshal(out.Bytes(), &got); e != nil || !got.Plan.Options.GPUBlocks {
		t.Fatal("explicit GPU block recipe lost", got, e)
	}
	r.Options.Backend = "cpu"
	r.Options.CUDAPath = ""
	r.Options.CUDADevice = 0
	r.Options.DeviceMemoryLimit, r.Options.DeviceReserve = 0, 0
	writeRecipe(t, path, r)
	out.Reset()
	if e := run([]string{"-config", path, "-dry-run"}, &out, &logs); e == nil {
		t.Fatal("CPU recipe accepted GPU blocks")
	}
}

// Overrides must reach both transforms; omitted booleans preserve recipe identity.
func TestCommandBackendReadOverrides(t *testing.T) {
	path, r := commandFixture(t)
	r.Options.GPUBlocks = true
	writeRecipe(t, path, r)
	for _, enabled := range []bool{false, true} {
		var out, logs bytes.Buffer
		args := []string{"-config", path, "-dry-run", "-backend", "cuda", "-taylor-reads", "coalesced"}
		if !enabled {
			args = append(args, "-gpu-blocks=false")
		}
		if err := run(args, &out, &logs); err != nil {
			t.Fatal(err)
		}
		var got report
		if err := json.Unmarshal(out.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		o := got.Plan.Options
		if o.GPUBlocks != enabled || o.Backend != "cuda" || o.Prefix.TaylorReads != "coalesced" || o.Full.TaylorReads != "coalesced" {
			t.Fatalf("override lost: %+v", o)
		}
	}
	var out, logs bytes.Buffer
	if err := run([]string{"-config", path, "-dry-run", "-taylor-reads", "invalid"}, &out, &logs); err == nil {
		t.Fatal("accepted invalid read mode")
	}
}

func TestCommandVectorLayoutOverride(t *testing.T) {
	path, _ := commandFixture(t)
	var out, logs bytes.Buffer
	if err := run([]string{"-config", path, "-dry-run", "-vector-layout", "native"}, &out, &logs); err != nil {
		t.Fatal(err)
	}
	var got report
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || got.Plan.Options.VectorLayout != "native" {
		t.Fatal("layout flag lost", err)
	}
	out.Reset()
	if err := run([]string{"-config", path, "-dry-run", "-vector-layout", "invalid"}, &out, &logs); err == nil {
		t.Fatal("invalid layout accepted")
	}
}

func TestMemoryPlansNoBackendOrWrites(t *testing.T) {
	for _, backend := range []string{"cpu", "cuda"} {
		path, r := commandFixture(t)
		r.Options.Backend = backend
		if backend == "cpu" {
			r.Options.CUDAPath = ""
			r.Options.DeviceMemoryLimit, r.Options.DeviceReserve = 0, 0
		}
		r.Options.Prefix.TileBytes, r.Options.Full.TileBytes = 128, 128
		r.Options.Prefix.TransposeEdge, r.Options.Full.TransposeEdge = 2, 2
		writeRecipe(t, path, r)
		before, err := os.ReadDir(filepath.Dir(path))
		if err != nil {
			t.Fatal(err)
		}
		var out, logs bytes.Buffer
		if err := run([]string{"-config", path, "-memory-plans"}, &out, &logs); err != nil {
			t.Fatal(err)
		}
		var result report
		if err := json.Unmarshal(out.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if result.Mode != "memory-plans" || !result.HeaderOnlyUnverified || len(result.MemoryPlans) < 3 || result.Result != nil || result.Profile != "" || logs.Len() != 0 {
			t.Fatal(result, logs.String())
		}
		for _, p := range result.MemoryPlans {
			if p.Options.Workers != 4 || p.Options.Backend != backend || p.EncodingHostBytes+p.ManagedHostReserveBytes > r.Options.HostBufferLimit {
				t.Fatal("budget/backend changed")
			}
		}
		after, err := os.ReadDir(filepath.Dir(path))
		if err != nil || len(before) != len(after) {
			t.Fatal("memory plans created files", err)
		}
	}
}

func TestCommandVectorWordsOverride(t *testing.T) {
	path, r := commandFixture(t)
	r.Options.Prefix.VectorWords, r.Options.Full.VectorWords = 32, 32
	writeRecipe(t, path, r)
	for _, text := range []string{"16", "0"} {
		var out, logs bytes.Buffer
		if err := run([]string{"-config", path, "-dry-run", "-vector-words", text}, &out, &logs); err != nil {
			t.Fatal(err)
		}
		var got report
		if err := json.Unmarshal(out.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		want := uint64(16)
		if text == "0" {
			want = 0
		}
		if got.Plan.Options.Prefix.VectorWords != want || got.Plan.Options.Full.VectorWords != want {
			t.Fatal("vector override lost")
		}
	}
	for _, bad := range []string{"1", "257"} {
		var out, logs bytes.Buffer
		if err := run([]string{"-config", path, "-dry-run", "-vector-words", bad}, &out, &logs); err == nil {
			t.Fatal("invalid override")
		}
	}
}

func TestCommandResidentOverride(t *testing.T) {
	path, r := commandFixture(t)
	r.Options.DiskMode = "reuse"
	r.Options.Prefix.ResidentBytes, r.Options.Full.ResidentBytes = 16, 16
	writeRecipe(t, path, r)
	for _, text := range []string{"64", "0"} {
		var out, logs bytes.Buffer
		if err := run([]string{"-config", path, "-dry-run", "-resident-bytes", text}, &out, &logs); err != nil {
			t.Fatal(err)
		}
		var got report
		if err := json.Unmarshal(out.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		want := uint64(64)
		if text == "0" {
			want = 0
		}
		if got.Plan.Options.Prefix.ResidentBytes != want || got.Plan.Options.Full.ResidentBytes != want || logs.Len() != 0 {
			t.Fatal("resident override")
		}
	}
}

func TestCommandPipelineWorkspace(t *testing.T) {
	path, r := commandFixture(t)
	r.Options.DiskMode = "reuse"
	writeRecipe(t, path, r)
	for _, scope := range []string{"pipeline", "transform"} {
		var out, logs bytes.Buffer
		if err := run([]string{"-config", path, "-dry-run", "-resident-scope", scope, "-resident-bytes", "512"}, &out, &logs); err != nil {
			t.Fatal(err)
		}
		var result report
		if err := json.Unmarshal(out.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		want := uint64(0)
		if scope == "pipeline" {
			want = 512
		}
		if result.Plan.ResidentPoolBytes != want || result.Plan.Options.ResidentScope != scope || logs.Len() != 0 || result.Result != nil {
			t.Fatal("cache lifetime override", result)
		}
	}
	if err := run([]string{"-config", path, "-dry-run", "-resident-scope", "invalid"}, &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
		t.Fatal("unknown cache lifetime")
	}
}

func TestCommandNativeWorkspace(t *testing.T) {
	path, r := commandFixture(t)
	r.Options.DiskMode = "reuse"
	writeRecipe(t, path, r)
	var out, logs bytes.Buffer
	args := []string{"-config", path, "-dry-run", "-resident-scope", "pipeline", "-resident-format", "native", "-resident-bytes", "513", "-resident-borrow"}
	if err := run(args, &out, &logs); err != nil {
		t.Fatal(err)
	}
	var result report
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Plan.ResidentPoolBytes != 512 || !result.Plan.Options.ResidentBorrow || result.Plan.Options.ResidentFormat != "native" || logs.Len() != 0 {
		t.Fatal("native pool override/rounding")
	}
	r.Options.ResidentBorrow = true
	writeRecipe(t, path, r)
	out.Reset()
	result = report{}
	if err := run(append(args[:len(args)-1], "-resident-borrow=false"), &out, &logs); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil || result.Plan.Options.ResidentBorrow {
		t.Fatal("explicit false did not override recipe", err)
	}

	if err := run(append(args, "-resident-scope", "transform"), &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
		t.Fatal("native per-transform cache")
	}
}

func TestCommandCPUArithmeticOverride(t *testing.T) {
	path, _ := commandFixture(t)
	var out, logs bytes.Buffer
	if e := run([]string{"-config", path, "-dry-run", "-cpu-arithmetic", "clmul"}, &out, &logs); e != nil {
		t.Fatal(e)
	}
	var got report
	if e := json.Unmarshal(out.Bytes(), &got); e != nil || got.Plan.Options.CPUArithmetic != "clmul" {
		t.Fatal("arithmetic flag", e)
	}
	out.Reset()
	if e := run([]string{"-config", path, "-dry-run", "-cpu-arithmetic", "invalid"}, &out, &logs); e == nil {
		t.Fatal("invalid arithmetic")
	}
}

func TestCommandTaylorSnapshotOverride(t *testing.T) {
	path, _ := commandFixture(t)
	var out, logs bytes.Buffer
	if e := run([]string{"-config", path, "-dry-run", "-taylor-reads", "coalesced", "-taylor-snapshot", "union"}, &out, &logs); e != nil {
		t.Fatal(e)
	}
	var got report
	if e := json.Unmarshal(out.Bytes(), &got); e != nil || got.Plan.Options.Prefix.TaylorSnapshot != "union" || got.Plan.Options.Full.TaylorSnapshot != "union" {
		t.Fatal("snapshot override", e)
	}
	for _, args := range [][]string{
		{"-config", path, "-dry-run", "-taylor-snapshot", "union"},
		{"-config", path, "-dry-run", "-taylor-reads", "coalesced", "-taylor-snapshot", "invalid"},
	} {
		if e := run(args, &bytes.Buffer{}, &bytes.Buffer{}); e == nil {
			t.Fatal("invalid snapshot mode/reads admitted")
		}
	}
}

func TestCommandFieldCodecOverride(t *testing.T) {
	path, _ := commandFixture(t)
	for _, codec := range []string{"go", "native", "native-decode"} {
		var out, logs bytes.Buffer
		if e := run([]string{"-config", path, "-dry-run", "-disk-mode", "reuse", "-field-packing", "byte", "-field-codec", codec}, &out, &logs); e != nil {
			t.Fatal(codec, e)
		}
		var got report
		if e := json.Unmarshal(out.Bytes(), &got); e != nil || got.Plan.Options.FieldCodec != codec {
			t.Fatal("codec flag", e)
		}
	}
	for _, args := range [][]string{
		{"-config", path, "-dry-run", "-field-codec", "invalid"},
		{"-config", path, "-dry-run", "-field-codec", "native"},
	} {
		if e := run(args, &bytes.Buffer{}, &bytes.Buffer{}); e == nil {
			t.Fatal("invalid codec/storage admitted")
		}
	}
}

func TestCommandTransposeReaders(t *testing.T) {
	path, r := commandFixture(t)
	r.Options.DiskMode = "reuse"
	writeRecipe(t, path, r)
	for _, value := range []string{"0", "4", "16"} {
		var out, logs bytes.Buffer
		if e := run([]string{"-config", path, "-dry-run", "-transpose-readers", value}, &out, &logs); e != nil {
			t.Fatal(e)
		}
		var got report
		if e := json.Unmarshal(out.Bytes(), &got); e != nil {
			t.Fatal(e)
		}
		want := 0
		if value == "4" {
			want = 4
		}
		if value == "16" {
			want = 16
		}
		if want > 1 && got.Plan.TransposeReadBytes == 0 {
			t.Fatal("public reader reserve missing")
		}
		if got.Plan.Options.Prefix.TransposeReaders != want || got.Plan.Options.Full.TransposeReaders != want {
			t.Fatal("reader override lost")
		}
	}
	for _, value := range []string{"-1", "17"} {
		var out, logs bytes.Buffer
		if e := run([]string{"-config", path, "-dry-run", "-transpose-readers", value}, &out, &logs); e == nil {
			t.Fatal("invalid readers")
		}
	}
}
