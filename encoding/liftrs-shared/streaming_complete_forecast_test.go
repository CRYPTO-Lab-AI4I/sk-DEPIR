package liftrs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

type completeForecastPoint struct{ Fraction, Ratio float64 }
type completeForecastBaseline struct {
	CoefficientSeconds, OutputSeconds, SetupSeconds float64
	Provenance                                      string
	SourceS                                         int
	MeasuredAtTarget                                bool
}

// Only the native fraction of measured phase wall time can inherit callback gains.
// This is an offline sensitivity assumption, not fitted end-to-end evidence.
type completeForecastArithmetic struct {
	EligibleSeconds, ArithmeticSavingsSeconds float64
}

func completeForecastCoefficient(base, response, share float64, arithmetic completeForecastArithmetic, mode string) float64 {
	seconds := base * response
	if mode == "clmul" {
		seconds -= math.Min(arithmetic.ArithmeticSavingsSeconds*share, arithmetic.EligibleSeconds*response)
	}
	return seconds
}

// A cache cannot remove native callback computation. Legacy composition is
// retained for exact historical controls; residual mode scales only other work.
func completeForecastCacheCoefficient(base, response, share float64, a completeForecastArithmetic, mode string, residual bool) float64 {
	if !residual {
		return completeForecastCoefficient(base, response, share, a, mode)
	}
	native := math.Min(base, a.EligibleSeconds*share)
	seconds := native + (base-native)*response
	if mode == "clmul" {
		seconds -= math.Min(a.ArithmeticSavingsSeconds*share, native)
	}
	return seconds
}

type completeForecastLayoutStage struct {
	PhaseSeconds, EligibleSeconds, ArithmeticSavingsSeconds, Fraction float64
}

func completeForecastLayoutEligible(o StreamingClientOptions) bool {
	return o.CPUArithmetic == "clmul" && o.FieldCodec == "native" && o.FieldPacking == "byte" &&
		o.Prefix.TileBytes == 64<<20 && o.Full.TileBytes == 64<<20 &&
		(o.Prefix.VectorWords == 0 || o.Prefix.VectorWords == 8<<20) &&
		(o.Full.VectorWords == 0 || o.Full.VectorWords == 8<<20)
}

// Layout savings use only the residual row/column phase, never Taylor/output.
// Cap them outside remaining CPU callback work, avoiding arithmetic/cache double
// counting. Negative measured responses remain penalties, not filtered samples.
func completeForecastLayoutCoefficient(seconds, response, share, transfer float64, stages []completeForecastLayoutStage, o StreamingClientOptions, residual bool) float64 {
	if o.VectorLayout != "native" || !completeForecastLayoutEligible(o) {
		return seconds
	}
	savings := 0.0
	for _, stage := range stages {
		a := completeForecastArithmetic{stage.EligibleSeconds, stage.ArithmeticSavingsSeconds}
		phase := completeForecastCacheCoefficient(stage.PhaseSeconds, response, share, a, o.CPUArithmetic, residual)
		native := share * math.Max(0, stage.EligibleSeconds-stage.ArithmeticSavingsSeconds)
		delta := phase * stage.Fraction * transfer
		if delta > 0 {
			delta = math.Min(delta, math.Max(0, phase-native))
		}
		savings += delta
	}
	return seconds - math.Min(seconds, savings)
}

type completeForecastUnion struct{ EligibleSeconds, SavingsSeconds float64 }

// Keep Taylor savings separate from row/column arithmetic and cache response.
// This conditional transfer is not a measured complete-geometry gain. The cap
// prevents subtracting more than the remaining eligible phase or total time.
func completeForecastUnionCoefficient(seconds, response, transfer float64, u completeForecastUnion, o StreamingClientOptions) float64 {
	if o.Prefix.TaylorSnapshot == "union" && o.Full.TaylorSnapshot == "union" {
		seconds -= math.Min(seconds, math.Min(u.SavingsSeconds*transfer, u.EligibleSeconds*response))
	}
	return seconds
}

// Codec evidence measures the already-unioned Taylor phase. Apply it only to
// the residual eligible phase after union/cache assumptions, preventing double
// counting. Regressions remain penalties; other phases earn no conversion gain.
type completeForecastCodec struct{ Ratio float64 }

func completeForecastCodecCoefficient(seconds, response, unionTransfer, codecTransfer float64, u completeForecastUnion, c completeForecastCodec, o StreamingClientOptions) float64 {
	if (o.FieldCodec != "native" && o.FieldCodec != "native-decode") || c.Ratio <= 0 || o.CPUArithmetic != "clmul" || o.Prefix.TaylorSnapshot != "union" || o.Full.TaylorSnapshot != "union" {
		return seconds
	}
	phase := u.EligibleSeconds * response
	phase -= math.Min(phase, u.SavingsSeconds*unionTransfer)
	return seconds - math.Min(seconds, phase*(1-c.Ratio)*codecTransfer)
}

// Keep independent hypotheses named: changing arithmetic transfer must not also
// change how much callback work is reserved outside the cache response.
type completeForecastTransfers struct{ NativeShare, Arithmetic, Union, Codec, Layout float64 }
type completeForecastCosts struct {
	Base       float64
	Arithmetic completeForecastArithmetic
	Union      completeForecastUnion
	Codec      completeForecastCodec
	Layout     []completeForecastLayoutStage
}

func (c completeForecastCosts) coefficient(o StreamingClientOptions, response float64, t completeForecastTransfers, residual bool) float64 {
	a := c.Arithmetic
	a.ArithmeticSavingsSeconds *= t.Arithmetic
	seconds := completeForecastCacheCoefficient(c.Base, response, t.NativeShare, a, o.CPUArithmetic, residual)
	seconds = completeForecastUnionCoefficient(seconds, response, t.Union, c.Union, o)
	seconds = completeForecastCodecCoefficient(seconds, response, t.Union, t.Codec, c.Union, c.Codec, o)
	stages := append([]completeForecastLayoutStage(nil), c.Layout...)
	for i := range stages {
		stages[i].ArithmeticSavingsSeconds *= t.Arithmetic
	}
	return completeForecastLayoutCoefficient(seconds, response, t.NativeShare, t.Layout, stages, o, residual)
}

type completeForecastInput struct {
	Items []struct {
		Layout                      []completeForecastLayoutStage
		Codec                       completeForecastCodec
		Union                       completeForecastUnion
		Arithmetic                  completeForecastArithmetic
		S                           int
		Backend, Family, HeaderPath string
		CurveSourceS                int
		CurveProvenance             string
		Header                      ScalingCodeHeader
		Options                     StreamingClientOptions
		Baseline                    completeForecastBaseline
		Curves                      map[string][]completeForecastPoint
	}
	CacheComposition       string
	VectorLayout           string
	LayoutGainTransfer     float64
	FieldCodec             string
	CodecGainTransfer      float64
	TaylorGainTransfer     float64
	NativePhaseShare       float64
	RAMGiB                 []uint64
	CombinedFileBytes      uint64
	AllowProjectionConfigs bool
	Revision               string
}

// Offline hypothesis,not a measured large-RAM speedup: transfer normalized
// coupled coefficient response across geometry/field with exact resource admission.
func completeForecastRatio(points []completeForecastPoint, coverage float64) float64 {
	for i, p := range points {
		if coverage == p.Fraction {
			return p.Ratio
		}
		if coverage < p.Fraction && i > 0 {
			a := points[i-1]
			fraction := (coverage - a.Fraction) / (p.Fraction - a.Fraction)
			return (1-fraction)*a.Ratio + fraction*p.Ratio
		}
	}
	return math.NaN()
}

// Preserve64-MiB tiles when wider geometry makes the prior fused block too
// large. The shared validator determines fit; the changed target schedule is
// explicitly a projection,not an unchanged measured tuning.
func completeForecastSchedule(h ScalingCodeHeader, o StreamingClientOptions) (StreamingClientOptions, bool, error) {
	original := o
	for {
		trial := o
		trial.HostBufferLimit = 16 << 30
		_, err := PlanStreamingClient(h, trial)
		if err == nil {
			o.HostBufferLimit = 0
			return o, o.Prefix.FuseLevels != original.Prefix.FuseLevels || o.Full.FuseLevels != original.Full.FuseLevels, nil
		}
		if err.Error() != "file FFT vector/fused block capacity" || (o.Prefix.FuseLevels == 0 && o.Full.FuseLevels == 0) {
			return o, false, err
		}
		o.Prefix.FuseLevels = max(0, o.Prefix.FuseLevels-1)
		o.Full.FuseLevels = max(0, o.Full.FuseLevels-1)
	}
}

func TestStreamingCompleteForecastGrid(t *testing.T) {
	manifest, out := os.Getenv("PIR_COMPLETE_FORECAST_INPUT"), os.Getenv("PIR_COMPLETE_FORECAST_OUT")
	if manifest == "" || out == "" {
		t.Skip("explicit complete forecast,never executes numerical encoding")
	}
	raw, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	var input completeForecastInput
	if err = json.Unmarshal(raw, &input); err != nil {
		t.Fatal(err)
	}
	if len(input.RAMGiB) == 0 {
		input.RAMGiB = []uint64{16, 24, 32, 48, 64}
	}
	for _, ram := range input.RAMGiB {
		if ram < 16 || ram > 128 {
			t.Fatal("forecast RAM outside16..128GiB")
		}
	}
	if input.NativePhaseShare < 0 || input.NativePhaseShare > 1 || input.TaylorGainTransfer < 0 || input.TaylorGainTransfer > 1 || input.CodecGainTransfer < 0 || input.CodecGainTransfer > 1 || input.LayoutGainTransfer < 0 || input.LayoutGainTransfer > 1 {
		t.Fatal("native phase share outside0..1")
	}
	if input.FieldCodec != "" && input.FieldCodec != "go" && input.FieldCodec != "native" && input.FieldCodec != "native-decode" {
		t.Fatal("unsupported forecast codec cohort")
	}
	if input.CacheComposition != "" && input.CacheComposition != "legacy" && input.CacheComposition != "residual-native" {
		t.Fatal("cache composition")
	}
	if input.VectorLayout != "" && input.VectorLayout != "scalar" && input.VectorLayout != "native" {
		t.Fatal("layout cohort")
	}
	residualCache := input.CacheComposition == "residual-native"
	combined := make(map[string][]StreamingRangeClientConfig)
	var rows []map[string]any
	for _, item := range input.Items {
		h := item.Header
		if item.HeaderPath != "" {
			f, e := os.Open(item.HeaderPath)
			if e != nil {
				t.Fatal(e)
			}
			h, e = ReadScalingCodeHeader(f)
			info, statErr := f.Stat()
			f.Close()
			if e != nil || statErr != nil || uint64(info.Size()) != h.Bytes {
				t.Fatal("header-only cached artifact", e, statErr)
			}
		}
		if h.Spec.FieldDegree != item.S {
			t.Fatal("source header degree")
		}
		code, message := completeForecastReaders(t, h)
		for _, ram := range input.RAMGiB {
			for _, reservePercent := range []uint64{10, 20, 30} {
				total := ram << 30
				budget := StreamingRangeMemoryBudget{Memory: StreamingMemoryBudget{TotalBytes: total, HeadroomBytes: max(2<<30, total*reservePercent/100)}, TransportBytes: 256 << 20}
				o, adjusted, scheduleErr := completeForecastSchedule(h, item.Options)
				if scheduleErr != nil {
					t.Fatal(scheduleErr)
				}
				variants := []StreamingClientOptions{o}
				if item.Family == "compact" {
					for _, format := range []string{"serialized", "native"} {
						v := o
						v.ResidentScope = "pipeline"
						v.ResidentFormat = format
						variants = append(variants, v)
					}
				}
				if item.Arithmetic.ArithmeticSavingsSeconds > 0 {
					portable := append([]StreamingClientOptions(nil), variants...)
					for _, v := range portable {
						v.CPUArithmetic = "clmul"
						variants = append(variants, v)
					}
				}
				if item.Union.SavingsSeconds > 0 {
					packed := append([]StreamingClientOptions(nil), variants...)
					for _, v := range packed {
						if item.Backend == "cpu" && v.CPUArithmetic != "clmul" {
							continue
						}
						v.CPUArithmetic = "clmul" // Coupled evidence used this same immutable host policy.
						v.Prefix.TaylorSnapshot = "union"
						v.Full.TaylorSnapshot = "union"
						if item.Codec.Ratio > 0 {
							v.FieldCodec = input.FieldCodec
							if input.VectorLayout == "native" && len(item.Layout) > 0 && completeForecastLayoutEligible(v) {
								v.VectorLayout = "native"
							}
						}
						variants = append(variants, v)
					}
				}
				key := func(o StreamingClientOptions) StreamingClientOptions {
					o.HostBufferLimit = 0
					o.CPUArithmetic = ""
					o.FieldCodec = ""
					o.VectorLayout = ""
					o.Prefix.TaylorSnapshot = ""
					o.Full.TaylorSnapshot = ""
					o.ResidentScope = ""
					o.ResidentFormat = ""
					o.Prefix.ResidentBytes = 0
					o.Full.ResidentBytes = 0
					return o
				}
				original := key(o)
				costs := completeForecastCosts{item.Baseline.CoefficientSeconds, item.Arithmetic, item.Union, item.Codec, item.Layout}
				transfers := completeForecastTransfers{NativeShare: input.NativePhaseShare, Arithmetic: 1, Union: input.TaylorGainTransfer, Codec: input.CodecGainTransfer, Layout: input.LayoutGainTransfer}
				coefficient := func(p StreamingRangePlan, response float64) float64 {
					return costs.coefficient(p.Numerical.Options, response, transfers, residualCache)
				}

				ratio := func(p StreamingRangePlan) (float64, error) {
					options := p.Numerical.Options
					if options.VectorLayout != "" && options.VectorLayout != "scalar" && (options.VectorLayout != "native" || len(item.Layout) == 0 || !completeForecastLayoutEligible(options)) {
						return 0, ErrStreamingRuntimeUncalibrated
					}
					if options.FieldCodec != "" && options.FieldCodec != "go" && (item.Codec.Ratio <= 0 || options.FieldCodec != input.FieldCodec || options.CPUArithmetic != "clmul" || options.Prefix.TaylorSnapshot != "union" || options.Full.TaylorSnapshot != "union") {
						return 0, ErrStreamingRuntimeUncalibrated
					}
					if key(options) != original {
						return 0, ErrStreamingRuntimeUncalibrated
					}
					if p.Numerical.ResidentPoolBytes == 0 {
						if options.Prefix.ResidentBytes != 0 || options.Full.ResidentBytes != 0 {
							return 0, ErrStreamingRuntimeUncalibrated
						}
						return 1, nil
					}
					if item.Family != "compact" || options.ResidentScope != "pipeline" {
						return 0, ErrStreamingRuntimeUncalibrated
					}
					width := uint64((2*item.S + 7) / 8)
					if options.ResidentFormat == "native" {
						width = uint64(h.ExtensionBytes)
					}
					value := completeForecastRatio(item.Curves[options.ResidentFormat], float64(p.Numerical.ResidentPoolBytes)/float64(h.N*width))
					if !finiteRuntime(value, false) {
						return 0, fmt.Errorf("invalid projected response")
					}
					return value, nil
				}
				estimator := func(p StreamingRangePlan) (StreamingRuntimeEstimate, error) {
					response, e := ratio(p)
					if e != nil {
						return StreamingRuntimeEstimate{}, e
					}
					traffic, e := PlanStreamingRangeInputTraffic(p)
					if e != nil {
						return StreamingRuntimeEstimate{}, e
					}
					// Hypothetical effective100-MiB/s fetch+verification and upload,5-ms fetch
					// call overhead and50-ms commit. No overlap or consumer bandwidth claim.
					transport := (float64(traffic.Code.Bytes)+float64(traffic.Message.Bytes)+float64(p.Numerical.PackedOutputBytes))/(100<<20) + float64(traffic.Code.Calls+traffic.Message.Calls)*.005 + .05
					seconds := item.Baseline.SetupSeconds + coefficient(p, response) + item.Baseline.OutputSeconds + transport
					return StreamingRuntimeEstimate{Seconds: seconds, Provenance: item.Baseline.Provenance + "; " + item.CurveProvenance + "; coverage/geometry transfer and hypothetical transport;runtime callback evidence96891 and Taylor-only96922 and optional codec96926/96928/layout97034;explicit native-share/cache-composition/gain-transfer assumptions", Uncertainty: fmt.Sprintf("Source field s%d applied to target s%d;NlogN/coverage transfer,not measured target RAM speedup;synthetic generator/geometry and warm HPC storage;unisolated input service may be overcounted;component-informed native share remains a whole-workload hypothesis;Taylor/codec/layout transfer,prefix geometry and cache interaction uncertain;HPC PCLMUL required for clmul;not a confidence/RSS bound", item.CurveSourceS, item.S)}, nil
				}
				ranked, e := RankStreamingRangeClientMemory(code, message, variants, budget, estimator)
				if e != nil || len(ranked.Choices) == 0 {
					t.Fatal("forecast admission", item.S, item.Backend, item.Family, ram, e, ranked.Rejected, ranked.Uncalibrated)
				}
				chosen := ranked.Choices[0]
				packedAlternative := chosen
				for _, v := range ranked.Choices {
					if v.Plan.Numerical.Options.Prefix.TaylorSnapshot != "union" && v.Plan.Numerical.Options.Full.TaylorSnapshot != "union" {
						packedAlternative = v
						break
					}
				}
				base, e := PlanStreamingRangeClient(code, message, ranked.Choices[0].Plan.Numerical.Options)
				if e != nil {
					t.Fatal(e)
				}
				for _, v := range ranked.Choices {
					if v.Plan.Numerical.ResidentPoolBytes == 0 && v.Plan.Numerical.Options.CPUArithmetic != "clmul" {
						base = v.Plan
						break
					}
				}
				baseEstimate, e := estimator(base)
				if e != nil {
					t.Fatal(e)
				}
				response, e := ratio(chosen.Plan)
				if e != nil {
					t.Fatal(e)
				}
				traffic, e := PlanStreamingRangeInputTraffic(chosen.Plan)
				if e != nil {
					t.Fatal(e)
				}
				if chosen.Plan.HostBytes+budget.Memory.HeadroomBytes+budget.TransportBytes > total {
					t.Fatal("budget escaped")
				}
				record := map[string]any{"curve_source_s": item.CurveSourceS, "curve_provenance": item.CurveProvenance, "target_schedule_adjusted": adjusted, "s": item.S, "backend": item.Backend, "family": item.Family, "RAM_GiB": ram, "reserve_percent": reservePercent, "budget": budget, "nominal_choice": chosen, "baseline_choice": base, "baseline_complete_seconds": baseEstimate.Seconds, "no_cache_response_seconds": baseEstimate.Seconds, "half_response_seconds": (baseEstimate.Seconds + chosen.Estimate.Seconds) / 2, "projected_coefficient_response": response, "traffic": traffic, "calibrated_hypothesis_choices": len(ranked.Choices), "uncalibrated": ranked.Uncalibrated, "rejected": ranked.Rejected, "baseline": item.Baseline, "arithmetic_native_phase_share": input.NativePhaseShare, "recommendation": "Retain the known fitting path;nominal projected winner is exploratory until decision-changing uncertainty is resolved."}
				selectedCoefficient := coefficient(chosen.Plan, response)
				sensitivity := func(t completeForecastTransfers) float64 {
					return chosen.Estimate.Seconds + costs.coefficient(chosen.Plan.Numerical.Options, response, t, residualCache) - selectedCoefficient
				}
				zeroArith := transfers
				zeroArith.Arithmetic = 0
				record["zero_arithmetic_gain_seconds"] = sensitivity(zeroArith)
				record["arithmetic_savings_seconds"] = sensitivity(zeroArith) - chosen.Estimate.Seconds
				zeroNative := transfers
				zeroNative.NativeShare = 0
				fullNative := transfers
				fullNative.NativeShare = 1
				record["zero_native_share_seconds"] = sensitivity(zeroNative)
				record["full_native_share_seconds"] = sensitivity(fullNative)
				record["full_phase_arithmetic_gain_seconds"] = sensitivity(fullNative) // Historical alias;native-share endpoint.
				record["packed_alternative"] = packedAlternative
				record["taylor_gain_transfer"] = input.TaylorGainTransfer
				zeroUnion, fullUnion := transfers, transfers
				zeroUnion.Union = 0
				fullUnion.Union = 1
				record["union_zero_gain_seconds"] = sensitivity(zeroUnion)
				record["union_full_gain_seconds"] = sensitivity(fullUnion)
				record["field_codec_cohort"] = input.FieldCodec
				record["codec_gain_transfer"] = input.CodecGainTransfer
				record["codec_phase_ratio"] = item.Codec.Ratio
				zeroCodec, fullCodec := transfers, transfers
				zeroCodec.Codec = 0
				fullCodec.Codec = 1
				record["codec_zero_gain_seconds"] = sensitivity(zeroCodec)
				record["codec_full_gain_seconds"] = sensitivity(fullCodec)
				record["cache_composition"] = input.CacheComposition
				record["layout_gain_transfer"] = input.LayoutGainTransfer
				zeroLayout, fullLayout := transfers, transfers
				zeroLayout.Layout = 0
				fullLayout.Layout = 1
				record["layout_zero_gain_seconds"] = sensitivity(zeroLayout)
				record["layout_full_gain_seconds"] = sensitivity(fullLayout)

				if reservePercent == 20 && input.AllowProjectionConfigs {
					model := StreamingRangeRuntimeModel{Version: 1, Boundary: "range-encode", Environment: completeForecastEnvironment(item.CurveSourceS, input.NativePhaseShare, input.TaylorGainTransfer, input.CodecGainTransfer, input.LayoutGainTransfer, input.CacheComposition), Code: StreamingRangeServiceCost{100 << 20, .005}, Message: StreamingRangeServiceCost{100 << 20, .005}, Upload: StreamingRangeServiceCost{100 << 20, 0}, CommitSeconds: .05, Provenance: "hypothetical100MiB/s service,5ms/fetch,50ms commit", Uncertainty: "Not measured network;baseline retains unseparated warm source service"}
					for _, choice := range ranked.Choices {
						p := choice.Plan
						factor, e := ratio(p)
						if e != nil {
							t.Fatal(e)
						}
						d, e := PlanStreamingRangeInputTraffic(p)
						if e != nil {
							t.Fatal(e)
						}
						model.Cases = append(model.Cases, StreamingRangeRuntimeCase{Header: h, Options: p.Numerical.Options, CodeChunkBytes: p.CodeChunkBytes, MessageChunkBytes: p.MessageChunkBytes, LocalSeconds: item.Baseline.SetupSeconds + coefficient(p, factor) + item.Baseline.OutputSeconds, Code: d.Code, Message: d.Message, Upload: StreamingRangeTraffic{1, p.Numerical.PackedOutputBytes}, Provenance: choice.Estimate.Provenance, Uncertainty: choice.Estimate.Uncertainty})
					}
					config := StreamingRangeClientConfig{Version: 1, Environment: model.Environment, Revision: input.Revision, Budget: budget, Variants: variants, Model: model}
					group := fmt.Sprintf("s%d-%dGiB", item.S, ram)
					combined[group] = append(combined[group], config)
					client, e := NewStreamingRangeClient(config)
					if e != nil {
						t.Fatal(e)
					}
					replay, e := client.Rank(code, message)
					if e != nil || math.Abs(replay.Choices[0].Estimate.Seconds-chosen.Estimate.Seconds) > 1e-8 {
						t.Fatal("exported config forecast differs", e)
					}
					name := fmt.Sprintf("projection-s%d-%s-%s-%dGiB.json", item.S, item.Backend, item.Family, ram)
					bytes, e := json.MarshalIndent(config, "", "  ")
					if e != nil {
						t.Fatal(e)
					}
					if e = os.WriteFile(filepath.Join(out, name), append(bytes, '\n'), 0600); e != nil {
						t.Fatal(e)
					}
					record["explicit_projection_config"] = name
				}
				rows = append(rows, record)
			}
		}
	}
	if input.AllowProjectionConfigs {
		completeForecastCombined(t, out, combined, input.CombinedFileBytes)
	}
	bytes, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(out, "grid.json"), append(bytes, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestStreamingCompleteForecastResponse(t *testing.T) {
	curve := []completeForecastPoint{{0, 1}, {.25, .9}, {1, .5}}
	if completeForecastRatio(curve, .125) != .95 || completeForecastRatio(curve, 1) != .5 || !math.IsNaN(completeForecastRatio(curve, 1.1)) {
		t.Fatal("normalized coupled interpolation")
	}
}

func TestStreamingCompleteForecastSchedule(t *testing.T) {
	h, _, err := canonicalScalingCodeHeader(18, 5, (uint64(1)<<36)/5, uint64(1)<<36)
	if err != nil {
		t.Fatal(err)
	}
	for _, backend := range []string{"cpu", "cuda"} {
		o := smallPublicClientOptions(backend, "/trusted/plugin.so")
		o.Prefix.TileBytes, o.Full.TileBytes = 64<<20, 64<<20
		o.Prefix.FuseLevels, o.Full.FuseLevels = 7, 6
		o.Output = StreamingOutputOptions{Mode: "bucket", BucketBits: 12, TagBytes: 4 << 20, BucketBytes: 256 << 10, ChunkBytes: 64 << 10, RecordPacking: "byte"}
		o.DiskMode, o.FieldPacking = "reuse", "byte"
		got, changed, err := completeForecastSchedule(h, o)
		if err != nil || !changed || got.Prefix.FuseLevels != 6 || got.Full.FuseLevels != 5 || got.Prefix.TileBytes != o.Prefix.TileBytes {
			t.Fatal("s18 fixed-tile admission", backend, got, changed, err)
		}
		_, again, err := completeForecastSchedule(h, got)
		if err != nil || again {
			t.Fatal("schedule unstable", err)
		}
		got.Full.TaylorReads = "invalid"
		if _, _, err = completeForecastSchedule(h, got); err == nil {
			t.Fatal("unrelated invalid option swallowed")
		}
	}
}

// Merge exact per-family costs into the existing public selector. Availability
// stays explicit:CPU-only excludes every CUDA variant;GPU-available compares CPU
// and CUDA without initializing either. This is projection opt-in,not promotion
// to the library defaults. File caps filter choices without altering layouts.
func completeForecastCombined(t *testing.T, out string, groups map[string][]StreamingRangeClientConfig, diskCap uint64) {
	t.Helper()
	var selections []map[string]any
	for group, configs := range groups {
		for _, available := range []string{"cpu-only", "gpu-available"} {
			c := configs[0]
			c.Variants = nil
			c.Model.Cases = nil
			c.Budget.LocalFileBytes = diskCap
			c.Environment = "projected-HPC-four-workers-" + available
			c.Model.Environment = c.Environment
			seen := make(map[StreamingClientOptions]bool)
			cases := make(map[rangeRuntimeKey]bool)
			for _, source := range configs {
				if available == "cpu-only" && source.Variants[0].Backend != "cpu" {
					continue
				}
				for _, v := range source.Variants {
					if !seen[v] {
						seen[v] = true
						c.Variants = append(c.Variants, v)
					}
				}
				for _, sample := range source.Model.Cases {
					key := rangeModelKey(sample.Header, sample.Options, sample.CodeChunkBytes, sample.MessageChunkBytes)
					if !cases[key] {
						cases[key] = true
						c.Model.Cases = append(c.Model.Cases, sample)
					}
				}
			}
			// Metadata-only source ledgers match those used for family forecasts.
			// No fake reader is exposed to numerical encoding or exported.
			sample := c.Model.Cases[0]
			reader := func(size, chunk uint64) *StreamingRangeReader {
				bytes, e := rangeShape(size, chunk, int((size-1)/chunk+1), math.MaxUint64)
				if e != nil {
					t.Fatal(e)
				}
				return &StreamingRangeReader{size: size, chunkBytes: chunk, hostBytes: bytes}
			}
			code := &StreamingCodeRanges{header: sample.Header, source: reader(sample.Header.Bytes, sample.CodeChunkBytes)}
			message := reader((sample.Header.K*uint64(sample.Header.Spec.FieldDegree)+7)/8, sample.MessageChunkBytes)
			client, e := NewStreamingRangeClient(c)
			if e != nil {
				t.Fatal(e)
			}
			ranking, e := client.Rank(code, message)
			if e != nil {
				t.Fatal(e)
			}
			if len(ranking.Choices) == 0 {
				t.Fatal("combined projection has no fitting cost", group, available, diskCap)
			}
			choice := ranking.Choices[0]
			if diskCap != 0 && choice.Plan.LocalFileBytes > diskCap {
				t.Fatal("combined disk cap escaped")
			}
			if available == "cpu-only" && choice.Plan.Numerical.Options.Backend != "cpu" {
				t.Fatal("CUDA entered CPU-only selection")
			}
			// Round-trip the exported config through the actual strict reader.
			raw, e := json.MarshalIndent(c, "", "  ")
			if e != nil {
				t.Fatal(e)
			}
			loaded, e := ReadStreamingRangeClient(bytes.NewReader(raw), 16<<20)
			if e != nil {
				t.Fatal(e)
			}
			replay, e := loaded.Rank(code, message)
			if e != nil || replay.Choices[0].Estimate.Seconds != choice.Estimate.Seconds {
				t.Fatal("combined config replay", e)
			}
			name := "selection-" + group + "-" + available + ".json"
			if e = os.WriteFile(filepath.Join(out, name), append(raw, '\n'), 0600); e != nil {
				t.Fatal(e)
			}
			selections = append(selections, map[string]any{"group": group, "available": available, "config": name, "choice": choice, "choices": len(ranking.Choices), "uncalibrated": ranking.Uncalibrated, "rejected": ranking.Rejected, "scope": "Hypothesis-based automatic selection among explicit admitted choices;not measured hardware calibration or a global optimum"})
		}
	}
	sort.Slice(selections, func(i, j int) bool { return selections[i]["config"].(string) < selections[j]["config"].(string) })
	raw, e := json.MarshalIndent(selections, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(out, "selection.json"), append(raw, '\n'), 0600); e != nil {
		t.Fatal(e)
	}
}

func TestStreamingCompleteForecastArithmetic(t *testing.T) {
	a := completeForecastArithmetic{EligibleSeconds: 40, ArithmeticSavingsSeconds: 20}
	for _, c := range []struct {
		response, share, want float64
		mode                  string
	}{
		{1, .5, 90, "clmul"}, {1, .5, 100, "portable"}, {.5, .5, 40, "clmul"},
		{.1, 1, 6, "clmul"}, {1, 0, 100, "clmul"}, {1, 1, 80, "clmul"},
	} {
		if got := completeForecastCoefficient(100, c.response, c.share, a, c.mode); math.Abs(got-c.want) > 1e-10 {
			t.Fatalf("%+v: %g", c, got)
		}
	}
}

func TestStreamingCompleteForecastUnion(t *testing.T) {
	u := completeForecastUnion{EligibleSeconds: 40, SavingsSeconds: 20}
	o := StreamingClientOptions{}
	o.Prefix.TaylorSnapshot = "union"
	o.Full.TaylorSnapshot = "union"
	for _, c := range []struct{ seconds, response, transfer, want float64 }{{100, 1, .5, 90}, {100, 1, 0, 100}, {100, 1, 1, 80}, {5, .1, 1, 1}, {2, .1, 1, 0}} {
		if got := completeForecastUnionCoefficient(c.seconds, c.response, c.transfer, u, o); math.Abs(got-c.want) > 1e-10 {
			t.Fatalf("%+v: %g", c, got)
		}
	}
	o.Full.TaylorSnapshot = ""
	if got := completeForecastUnionCoefficient(100, 1, 1, u, o); got != 100 {
		t.Fatal("unmeasured mixed mode priced", got)
	}
}

func TestStreamingCompleteForecastCodec(t *testing.T) {
	u := completeForecastUnion{EligibleSeconds: 40, SavingsSeconds: 20}
	c := completeForecastCodec{Ratio: .8}
	o := StreamingClientOptions{FieldCodec: "native", CPUArithmetic: "clmul"}
	o.Prefix.TaylorSnapshot = "union"
	o.Full.TaylorSnapshot = "union"
	// 40 eligible - 10 union saving leaves 30; half of20% is3 seconds.
	if got := completeForecastCodecCoefficient(90, 1, .5, .5, u, c, o); math.Abs(got-87) > 1e-10 {
		t.Fatal("double-counted union", got)
	}
	// Cache and union may exhaust the eligible phase; do not touch other work.
	if got := completeForecastCodecCoefficient(5, .1, 1, 1, u, c, o); got != 5 {
		t.Fatal("exhausted phase", got)
	}
	c.Ratio = 1.2
	if got := completeForecastCodecCoefficient(90, 1, .5, .5, u, c, o); math.Abs(got-93) > 1e-10 {
		t.Fatal("lost regression", got)
	}
	c.Ratio = .8
	for _, mode := range []string{"", "go", "native-decode"} {
		o.FieldCodec = mode
		want := 90.0
		if mode == "native-decode" {
			want = 87
		}
		if got := completeForecastCodecCoefficient(90, 1, .5, .5, u, c, o); math.Abs(got-want) > 1e-10 {
			t.Fatal(mode, got)
		}
	}
	o.Full.TaylorSnapshot = ""
	if got := completeForecastCodecCoefficient(90, 1, .5, .5, u, c, o); got != 90 {
		t.Fatal("unmeasured mixed snapshot", got)
	}
}

// Metadata-only reader ledgers for offline model replay. They allocate no
// digest/domain arrays, perform no source reads and must never reach Encode.
func completeForecastReaders(t *testing.T, h ScalingCodeHeader) (*StreamingCodeRanges, *StreamingRangeReader) {
	t.Helper()
	reader := func(size uint64) *StreamingRangeReader {
		const chunk = 4 << 20
		bytes, e := rangeShape(size, chunk, int((size-1)/chunk+1), math.MaxUint64)
		if e != nil {
			t.Fatal(e)
		}
		return &StreamingRangeReader{size: size, chunkBytes: chunk, hostBytes: bytes}
	}
	return &StreamingCodeRanges{header: h, source: reader(h.Bytes)}, reader((h.K*uint64(h.Spec.FieldDegree) + 7) / 8)
}

// Separate incompatible scenario assumptions while preserving old default names.
func completeForecastEnvironment(source int, native, union, codec, layout float64, cache string) string {
	base := fmt.Sprintf("projected-HPC-four-workers-warmNFS-source-s%d", source)
	if native == .5 && union == .5 && codec == .5 && layout == .5 && (cache == "" || cache == "legacy") {
		return base
	}
	return fmt.Sprintf("%s;native=%g;union=%g;codec=%g;layout=%g;cache=%s", base, native, union, codec, layout, cache)
}

func TestStreamingCompleteForecastPhaseComposition(t *testing.T) {
	a := completeForecastArithmetic{EligibleSeconds: 80, ArithmeticSavingsSeconds: 40}
	// Cache removes other work,not the64 seconds of native callbacks.
	if got := completeForecastCacheCoefficient(100, .5, .8, a, "clmul", true); got != 50 {
		t.Fatal("cached native work twice", got)
	}
	if got := completeForecastCacheCoefficient(100, 0, .8, a, "clmul", true); got != 32 {
		t.Fatal("lost callback floor", got)
	}
	o := StreamingClientOptions{CPUArithmetic: "clmul", FieldCodec: "native", FieldPacking: "byte", VectorLayout: "native"}
	o.Prefix.TileBytes = 64 << 20
	o.Full.TileBytes = 64 << 20
	stages := []completeForecastLayoutStage{{100, 80, 40, .5}}
	if got := completeForecastLayoutCoefficient(50, .5, .8, 1, stages, o, true); got != 32 {
		t.Fatal("layout removed callback work", got)
	}
	o.Full.VectorWords = 1 << 20
	if got := completeForecastLayoutCoefficient(50, .5, .8, 1, stages, o, true); got != 50 {
		t.Fatal("unmeasured small batch priced", got)
	}
	costs := completeForecastCosts{Base: 100, Arithmetic: a}
	t0 := completeForecastTransfers{NativeShare: .8, Arithmetic: 0}
	if got := costs.coefficient(StreamingClientOptions{CPUArithmetic: "clmul"}, .5, t0, true); got != 82 {
		t.Fatal("arithmetic sensitivity changed native floor", got)
	}
	if completeForecastEnvironment(17, .5, .5, .5, .5, "legacy") == completeForecastEnvironment(17, .93, .5, .5, .5, "residual-native") {
		t.Fatal("conflicting scenarios mixed")
	}
}
