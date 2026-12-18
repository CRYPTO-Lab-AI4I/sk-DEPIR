package liftrs

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// StreamingRangeClientConfig is a trusted application configuration, independent
// of source/sink adapters. Available variants explicitly select compute/layout;
// Budget separates principal buffers,transport and runtime headroom. Model and
// Environment identify calibration,not detected hardware. Revision identifies the
// implementation executing the upload. CUDA plugin paths must be trusted and
// resolved by the caller; loading configuration never opens them or probes CUDA.
type StreamingRangeClientConfig struct {
	Version               int
	Environment, Revision string
	Budget                StreamingRangeMemoryBudget
	Variants              []StreamingClientOptions
	Model                 StreamingRangeRuntimeModel
}

// StreamingRangeClient keeps a compiled model and immutable constraint snapshot.
// Rank and Encode use the same settings. It owns no sources,files,backend or
// upload; callers retain their lifetimes and must not concurrently reuse work or
// readers during execution. It does not imply full-size consumer calibration.
type StreamingRangeClient struct {
	revision string
	budget   StreamingRangeMemoryBudget
	variants []StreamingClientOptions
	estimate StreamingRangeRuntimeEstimator
}

// NewStreamingRangeClient validates configuration and snapshots mutable slices.
// No source I/O,domain allocation or backend initialization occurs. Detailed
// variant admission uses the actual code header at Rank/Encode time; rejected and
// uncalibrated alternatives stay visible. A model-less fastest-mode heuristic is
// deliberately not substituted when calibration is missing.
func NewStreamingRangeClient(config StreamingRangeClientConfig) (*StreamingRangeClient, error) {
	revision, err := hex.DecodeString(config.Revision)
	if err != nil || (len(revision) != 20 && len(revision) != 32) || config.Version != 1 || len(config.Variants) == 0 || len(config.Variants) > 16 {
		return nil, fmt.Errorf("range config needs version1,implementation revision and1..16 variants")
	}
	b := config.Budget
	if err := validateStreamingRangeBudget(b); err != nil {
		return nil, err
	}
	for _, o := range config.Variants {
		if (o.Backend != "cpu" && o.Backend != "cuda") || o.Workers < 1 || o.Workers > 64 {
			return nil, fmt.Errorf("range config needs explicit available cpu/cuda variants and1..64 workers")
		}
	}
	estimate, err := config.Model.Estimator(config.Environment)
	if err != nil {
		return nil, err
	}
	return &StreamingRangeClient{revision: config.Revision, budget: b, variants: append([]StreamingClientOptions(nil), config.Variants...), estimate: estimate}, nil
}

func validateStreamingRangeBudget(b StreamingRangeMemoryBudget) error {
	if b.Memory.TotalBytes == 0 || b.Memory.HeadroomBytes >= b.Memory.TotalBytes || b.TransportBytes >= b.Memory.TotalBytes-b.Memory.HeadroomBytes {
		return fmt.Errorf("range config RAM/headroom/transport reserves")
	}
	return nil
}

// ReadStreamingRangeClient reads exactly one strict JSON configuration with a
// caller byte limit (1..16 MiB). Unknown fields,trailing values and oversized
// whitespace are rejected. Only trusted configuration should select executable
// plugin paths or calibration assumptions. No relative-path rewriting is done.
func ReadStreamingRangeClient(reader io.Reader, maxBytes int64) (*StreamingRangeClient, error) {
	if reader == nil || maxBytes < 1 || maxBytes > 16<<20 {
		return nil, fmt.Errorf("range config needs reader and1..16-MiB byte cap")
	}
	limited := &io.LimitedReader{R: reader, N: maxBytes + 1}
	decoder := json.NewDecoder(limited)
	decoder.DisallowUnknownFields()
	var config StreamingRangeClientConfig
	if err := decoder.Decode(&config); err != nil {
		return nil, fmt.Errorf("range config JSON: %w", err)
	}
	var extra any
	err := decoder.Decode(&extra)
	if limited.N == 0 {
		return nil, fmt.Errorf("range config exceeds byte cap")
	}
	if err != io.EOF {
		return nil, fmt.Errorf("range config must contain exactly one JSON value")
	}
	return NewStreamingRangeClient(config)
}

// Rank previews admitted calibrated choices without backend allocation or source
// I/O. It charges the actual readers' caches/digests in addition to this client's
// transport/runtime reserves. Reader construction and manifest memory must already
// have been admitted by the caller before invoking Rank.
func (c *StreamingRangeClient) Rank(code *StreamingCodeRanges, message *StreamingRangeReader) (StreamingRangeRuntimeRanking, error) {
	if c == nil {
		return StreamingRangeRuntimeRanking{}, fmt.Errorf("range client configuration required")
	}
	return RankStreamingRangeClientMemory(code, message, c.variants, c.budget, c.estimate)
}

// Encode selects and executes through the existing budgeted range encoder.
// Reader/work/upload contracts,provisional publication and ambiguous Commit rules
// are unchanged. Output settings remain explicit; this adds no cloud protocol,
// automatic retry,unfinished-work recovery or default-mode changes.
func (c *StreamingRangeClient) Encode(code *StreamingCodeRanges, message *StreamingRangeReader, work [2]*os.File, upload StreamingUpload, notice func(string, uint64, uint64)) (StreamingRangeBudgetResult, error) {
	if c == nil {
		// Reuse ordinary selection-failure abort handling even for a missing config.
		return EncodeStreamingRangesWithBudget(code, message, work, upload, "", nil, StreamingRangeMemoryBudget{}, nil, notice)
	}
	return EncodeStreamingRangesWithBudget(code, message, work, upload, c.revision, c.variants, c.budget, c.estimate, notice)
}
