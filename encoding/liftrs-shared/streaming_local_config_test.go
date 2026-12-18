package liftrs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// One metadata replay of the delivered generator,not another numerical run.
// Header-only stubs reuse the full-forecast helper and never reach Encode.
func TestStreamingLocalConfig(t *testing.T) {
	dir := os.Getenv("PIR_LOCAL_CONFIG_TEST_DIR")
	if dir == "" {
		t.Skip("explicit generated local projection configs")
	}
	var manifest struct {
		Environment    string
		Configurations []struct{ Path string }
	}
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	var configs []StreamingRangeClientConfig
	for _, entry := range manifest.Configurations {
		raw, err = os.ReadFile(filepath.Join(dir, entry.Path))
		if err != nil {
			t.Fatal(err)
		}
		file, err := os.Open(filepath.Join(dir, entry.Path))
		if err != nil {
			t.Fatal(err)
		}
		_, err = ReadStreamingRangeClient(file, 16<<20)
		file.Close()
		if err != nil {
			t.Fatal("strict config", err)
		}
		var config StreamingRangeClientConfig
		if err = json.Unmarshal(raw, &config); err != nil {
			t.Fatal(err)
		}
		configs = append(configs, config)
	}
	if len(configs) != 2 {
		t.Fatal("paired CPU/GPU metadata expected")
	}
	code, message := completeForecastReaders(t, configs[0].Model.Cases[0].Header)
	var selections []map[string]any
	for _, ramGiB := range []uint64{16, 24, 32, 48, 64, 96, 128} {
		budget := configs[0].Budget
		budget.Memory.TotalBytes = ramGiB << 30
		budget.Memory.HeadroomBytes = max(2<<30, budget.Memory.TotalBytes/5)
		for _, offered := range [][]StreamingRangeClientConfig{configs[:1], configs} {
			client, ranked, err := SelectStreamingRangeClient(code, message, offered, budget, manifest.Environment)
			if err != nil || len(ranked.Choices) == 0 {
				t.Fatal("selection", err)
			}
			best := ranked.Choices[0]
			if len(offered) == 1 && best.Plan.Numerical.Options.Backend != "cpu" {
				t.Fatal("CPU requires GPU")
			}
			if best.Plan.HostBytes+ranked.Budget.Memory.HeadroomBytes+ranked.Budget.TransportBytes > ranked.Budget.Memory.TotalBytes {
				t.Fatal("RAM cap")
			}
			if best.Plan.LocalFileBytes > ranked.Budget.LocalFileBytes {
				t.Fatal("disk cap")
			}
			selections = append(selections, map[string]any{"ram_gib": ramGiB, "offered_backends": len(offered), "choice": best, "uncalibrated": ranked.Uncalibrated})
			replay, err := client.Rank(code, message)
			if err != nil || replay.Choices[0].Plan != best.Plan || replay.Choices[0].Estimate != best.Estimate {
				t.Fatal("replay differs", err)
			}
		}
	}
	if out := os.Getenv("PIR_LOCAL_CONFIG_SELECTION_OUT"); out != "" {
		raw, e := json.MarshalIndent(selections, "", "  ")
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(out, append(raw, '\n'), 0600); e != nil {
			t.Fatal(e)
		}
	}
	// Changed storage assumptions must not be ranked as alternative algorithms.
	configs[1].Environment = "another storage hypothesis"
	if _, _, err = SelectStreamingRangeClient(code, message, configs, configs[0].Budget, manifest.Environment); err == nil {
		t.Fatal("mixed scenario accepted")
	}
}
