package liftrs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Reuse existing model data. These planning stubs never execute an encoder or
// allocate the modeled caches; this tests selection coverage, not runtime gains.
func TestStreamingRangeConfigSelectionForecast(t *testing.T) {
	input, out := os.Getenv("PIR_SELECTION_FORECAST_DIR"), os.Getenv("PIR_SELECTION_FORECAST_OUT")
	if input == "" || out == "" {
		t.Skip("explicit retained forecast configuration replay")
	}
	cohorts := []string{"go", "native", "native-decode"}
	if names := os.Getenv("PIR_SELECTION_FORECAST_COHORTS"); names != "" {
		cohorts = strings.Split(names, ",")
		if len(cohorts) != 3 {
			t.Fatal("three explicit forecast cohorts")
		}
		for _, name := range cohorts {
			for _, c := range name {
				if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
					t.Fatal("cohort identifier")
				}
			}
			if name == "" {
				t.Fatal("empty cohort")
			}
		}
	}
	var rows []map[string]any
	for _, s := range []int{16, 17, 18} {
		for _, available := range []string{"cpu-only", "gpu-available"} {
			var configs []StreamingRangeClientConfig
			var names []string
			for _, codec := range cohorts {
				for _, ram := range []int{16, 24, 32, 48, 64} {
					name := filepath.Join("runs", codec, fmt.Sprintf("selection-s%d-%dGiB-%s.json", s, ram, available))
					raw, err := os.ReadFile(filepath.Join(input, name))
					if err != nil {
						t.Fatal(err)
					}
					var c StreamingRangeClientConfig
					if err = json.Unmarshal(raw, &c); err != nil || len(c.Model.Cases) == 0 {
						t.Fatal("forecast configuration", name, err)
					}
					configs = append(configs, c)
					names = append(names, name)
				}
			}
			code, message := completeForecastReaders(t, configs[0].Model.Cases[0].Header)
			previous := 1e100
			for i, ram := range []int{16, 24, 32, 48, 64} {
				budget := configs[i].Budget
				client, ranked, err := SelectStreamingRangeClient(code, message, configs, budget, configs[0].Environment)
				if err != nil || len(ranked.Choices) == 0 {
					t.Fatal("retained configuration selection", s, available, ram, err)
				}
				choice := ranked.Choices[0]
				if choice.Estimate.Seconds > previous+1e-8 {
					t.Fatal("faster fitting plan disappeared", s, available, ram)
				}
				previous = choice.Estimate.Seconds
				if choice.Plan.HostBytes+budget.Memory.HeadroomBytes+budget.TransportBytes > budget.Memory.TotalBytes || (available == "cpu-only" && choice.Plan.Numerical.Options.Backend != "cpu") {
					t.Fatal("resource/backend admission escaped")
				}
				replay, err := client.Rank(code, message)
				if err != nil || replay.Choices[0].Plan != choice.Plan || replay.Choices[0].Estimate != choice.Estimate {
					t.Fatal("selected client replay changed", err)
				}
				rows = append(rows, map[string]any{"s": s, "available": available, "RAM_GiB": ram,
					"source_config": names[choice.Configuration], "configurations": len(configs),
					"choice": choice, "uncalibrated": ranked.Uncalibrated,
					"scope": "Exact config admission and projected ranking;no numerical encoding."})
				data, err := json.MarshalIndent(rows, "", "  ")
				if err != nil {
					t.Fatal(err)
				}
				if err = os.WriteFile(filepath.Join(out, "forecast-selection.json"), append(data, '\n'), 0600); err != nil {
					t.Fatal(err)
				}
				streamTileEvent("forecast-config-selection", "verified", uint64(len(rows)), 30, "budget-availability-cases", nil)
			}
		}
	}
}
