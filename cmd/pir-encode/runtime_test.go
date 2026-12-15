package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	lrs "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-shared"
)

func commandRuntimeFixture(t *testing.T, backend string) (string, string) {
	t.Helper()
	path, r := commandFixture(t)
	r.Options.DiskMode = "reuse"
	if backend == "cpu" {
		r.Options.Backend = "cpu"
		r.Options.CUDAPath = ""
		r.Options.DeviceMemoryLimit, r.Options.DeviceReserve = 0, 0
	}
	writeRecipe(t, path, r)
	r, err := readRecipe(path)
	if err != nil {
		t.Fatal(err)
	}
	p, err := headerPlan(r)
	if err != nil {
		t.Fatal(err)
	}
	m := lrs.StreamingRuntimeModel{Version: 1, Boundary: "api-total", Environment: "synthetic-cli-test", Cases: []lrs.StreamingRuntimeCase{{Header: p.Header, Options: p.Options, FixedSeconds: 1,
		Prefix: []lrs.StreamingRuntimePoint{{0, 2, 2}, {256, 1, 1}}, Full: []lrs.StreamingRuntimePoint{{0, 3, 3}, {1024, 1, 1}}, Provenance: "synthetic test", Uncertainty: "not measured"}}}
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	model := filepath.Join(filepath.Dir(path), "runtime.json")
	if err = os.WriteFile(model, raw, 0600); err != nil {
		t.Fatal(err)
	}
	return path, model
}

func TestCommandRuntimeSelection(t *testing.T) {
	for _, backend := range []string{"cpu", "cuda"} {
		path, model := commandRuntimeFixture(t, backend)
		before, _ := os.ReadDir(filepath.Dir(path))
		var out, logs bytes.Buffer
		args := []string{"-config", path, "-dry-run", "-runtime-model", model, "-runtime-environment", "synthetic-cli-test", "-ram-bytes", "67108864", "-ram-headroom-bytes", "16777216"}
		if err := run(args, &out, &logs); err != nil {
			t.Fatal(backend, err)
		}
		var result report
		if err := json.Unmarshal(out.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if result.RuntimeRanking == nil || result.Plan.Options.Full.ResidentBytes != 1024 || result.Plan.Options.Prefix.ResidentBytes != 256 || result.RuntimeRanking.Choices[0].Estimate.Seconds != 6 || result.Profile != "" || logs.Len() != 0 {
			t.Fatal(result, logs.String())
		}
		after, _ := os.ReadDir(filepath.Dir(path))
		if len(before) != len(after) {
			t.Fatal("runtime dry run wrote files")
		}
		for _, extra := range [][]string{{"-memory-plans"}, {"-runtime-environment", "wrong"}, {"-ram-headroom-bytes", "67108864"}} {
			if err := run(append(args, extra...), &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
				t.Fatal("bad selector flags accepted", extra)
			}
		}
	}
}

func TestCommandRuntimeModelAdmission(t *testing.T) {
	path, model := commandRuntimeFixture(t, "cpu")
	for _, args := range [][]string{{"-config", path, "-dry-run", "-ram-bytes", "1024"}, {"-config", path, "-dry-run", "-runtime-model", model, "-runtime-environment", "synthetic-cli-test", "-ram-bytes", "67108864"}} {
		if err := run(args, &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
			t.Fatal("partial model controls accepted")
		}
	}
	for _, raw := range [][]byte{[]byte(`{"unknown":true}`), []byte(`{} {}`), bytes.Repeat([]byte(" "), (4<<20)+1)} {
		if err := os.WriteFile(model, raw, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := readRuntimeModel(model); err == nil {
			t.Fatal("invalid model JSON accepted")
		}
	}
}
