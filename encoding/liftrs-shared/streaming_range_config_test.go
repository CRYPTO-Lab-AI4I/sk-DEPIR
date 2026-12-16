package liftrs

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func rangeConfigFixture(t *testing.T, backend string) StreamingRangeClientConfig {
	t.Helper()
	m, p := rangeRuntimeFixture(t, backend)
	return StreamingRangeClientConfig{Version: 1, Environment: m.Environment, Revision: strings.Repeat("a", 40), Budget: StreamingRangeMemoryBudget{Memory: StreamingMemoryBudget{TotalBytes: 32 << 20, HeadroomBytes: 4 << 20}, TransportBytes: 1 << 20}, Variants: []StreamingClientOptions{p.Numerical.Options}, Model: m}
}

func TestStreamingRangeConfiguration(t *testing.T) {
	for _, backend := range []string{"cpu", "cuda"} {
		code, input, _ := rangeClientFixture(t, 4)
		config := rangeConfigFixture(t, backend)
		raw, err := json.Marshal(config)
		if err != nil {
			t.Fatal(err)
		}
		client, err := ReadStreamingRangeClient(bytes.NewReader(raw), int64(len(raw)))
		if err != nil {
			t.Fatal(err)
		}
		beforeCode, beforeInput := code.source.Stats(), input.Stats()
		direct, err := NewStreamingRangeClient(config)
		if err != nil {
			t.Fatal(err)
		}
		// Neither caller slice edits nor model reuse may change the bound snapshot.
		config.Variants[0].Backend = "unavailable"
		config.Budget.Memory.TotalBytes = 1
		config.Model.Cases[0].LocalSeconds = 999
		a, err := client.Rank(code, input)
		if err != nil || len(a.Choices) != 1 {
			t.Fatal("JSON ranking", backend, err)
		}
		b, err := direct.Rank(code, input)
		if err != nil || len(b.Choices) != 1 || a.Choices[0] != b.Choices[0] {
			t.Fatal("mutable configuration", backend, err)
		}
		if a.Choices[0].Plan.Numerical.Options.Backend != backend || a.Uncalibrated == 0 {
			t.Fatal("explicit backend/unknown coverage")
		}
		if code.source.Stats() != beforeCode || input.Stats() != beforeInput {
			t.Fatal("configuration/preview did source I/O")
		}
		upload := &rangeTestUpload{}
		if _, err = client.Encode(code, input, [2]*os.File{}, upload, nil); err == nil || upload.aborts != 1 || upload.commits != 0 {
			t.Fatal("execution admission/abort changed", backend, err)
		}
	}
}

func TestStreamingRangeConfigurationJSON(t *testing.T) {
	config := rangeConfigFixture(t, "cpu")
	raw, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	for _, data := range [][]byte{append(append([]byte(nil), raw...), []byte(" {}")...), append(append([]byte(nil), raw...), []byte(" ")...), []byte(`{"Unknown":1}`), []byte("null"), raw[:len(raw)-1]} {
		if _, err := ReadStreamingRangeClient(bytes.NewReader(data), int64(len(raw))); err == nil {
			t.Fatal("invalid/trailing/oversized JSON accepted")
		}
	}
	if _, err := ReadStreamingRangeClient(bytes.NewReader(raw), int64(len(raw)-1)); err == nil {
		t.Fatal("byte cap ignored")
	}
	if _, err := ReadStreamingRangeClient(nil, 1<<20); err == nil {
		t.Fatal("nil reader")
	}
	if _, err := ReadStreamingRangeClient(bytes.NewReader(raw), 17<<20); err == nil {
		t.Fatal("unbounded config")
	}
	changes := []func(*StreamingRangeClientConfig){
		func(c *StreamingRangeClientConfig) { c.Version = 2 }, func(c *StreamingRangeClientConfig) { c.Revision = "unknown" },
		func(c *StreamingRangeClientConfig) { c.Environment = "wrong" }, func(c *StreamingRangeClientConfig) { c.Variants = nil },
		func(c *StreamingRangeClientConfig) { c.Variants[0].Backend = "auto" }, func(c *StreamingRangeClientConfig) { c.Variants[0].Workers = 0 },
		func(c *StreamingRangeClientConfig) { c.Budget.TransportBytes = c.Budget.Memory.TotalBytes },
	}
	for i, change := range changes {
		c := rangeConfigFixture(t, "cpu")
		change(&c)
		if _, err := NewStreamingRangeClient(c); err == nil {
			t.Fatal("invalid configuration", i)
		}
	}
	var absent *StreamingRangeClient
	if _, err := absent.Rank(nil, nil); err == nil {
		t.Fatal("nil client preview")
	}
	upload := &rangeTestUpload{}
	if _, err := absent.Encode(nil, nil, [2]*os.File{}, upload, nil); err == nil || upload.aborts != 1 {
		t.Fatal("nil client abort")
	}
}
