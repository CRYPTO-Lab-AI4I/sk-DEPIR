// pir-encode runs the experimental local mathematical Lift-RS streaming client.
// This explicit disk-stream command performs no permutation/masking or remote I/O.
package main

import (
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/pprof"
	"time"

	lrs "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-shared"
)

var sourceRevision = "unknown" // Inject exact producer revision with -ldflags.

type recipe struct {
	Version    int                        `json:"version"`
	MemoryMode string                     `json:"memory_mode"`
	Files      lrs.StreamingClientFiles   `json:"files"`
	Options    lrs.StreamingClientOptions `json:"options"`
}
type report struct {
	MemoryMode           string                       `json:"memory_mode"`
	Revision             string                       `json:"implementation_revision"`
	Version              int                          `json:"version"`
	Mode                 string                       `json:"mode"`
	HeaderOnlyUnverified bool                         `json:"header_only_unverified"`
	MemoryPlans          []lrs.StreamingClientPlan    `json:"memory_plans,omitempty"`
	RuntimeRanking       *lrs.StreamingRuntimeRanking `json:"runtime_ranking,omitempty"`
	Plan                 lrs.StreamingClientPlan      `json:"plan"`
	Result               *lrs.StreamingClientResult   `json:"result,omitempty"`
	Profile              string                       `json:"cpu_profile,omitempty"`
	WallSeconds          float64                      `json:"wall_seconds"`
}

func readRecipe(path string) (r recipe, err error) {
	info, err := os.Stat(path)
	if err != nil {
		return r, err
	}
	if !info.Mode().IsRegular() || info.Size() > 65536 {
		return r, fmt.Errorf("recipe must be a regular file <=64 KiB")
	}
	file, err := os.Open(path)
	if err != nil {
		return r, err
	}
	defer file.Close()
	decoder := json.NewDecoder(io.LimitReader(file, 65537))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&r); err != nil {
		return r, err
	}
	var extra any
	if err = decoder.Decode(&extra); err != io.EOF {
		return r, fmt.Errorf("recipe must contain exactly one JSON value")
	}
	if r.Version != 1 || r.MemoryMode != "disk-stream" {
		return r, fmt.Errorf("version1 recipe and explicit memory_mode=disk-stream required")
	}
	if r.Files.Revision == "" {
		r.Files.Revision = sourceRevision
	}
	if revision, e := hex.DecodeString(r.Files.Revision); e != nil || (len(revision) != 20 && len(revision) != 32) {
		return r, fmt.Errorf("explicit implementation revision or revision-injected build required")
	}
	if sourceRevision != "unknown" && sourceRevision != r.Files.Revision {
		return r, fmt.Errorf("recipe implementation revision differs from this build")
	}
	if digest, e := hex.DecodeString(r.Files.CodeSHA256); e != nil || len(digest) != 32 {
		return r, fmt.Errorf("trusted code SHA256 required")
	}
	if r.Files.CodeLimits.MaxElements == 0 || r.Files.CodeLimits.MaxPayloadBytes == 0 || r.Files.CodePath == "" || r.Files.MessagePath == "" || r.Files.Directory == "" {
		return r, fmt.Errorf("explicit code/input/directory and code limits required")
	}
	parent, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		return r, err
	}
	for _, value := range []*string{&r.Files.CodePath, &r.Files.MessagePath, &r.Files.Directory, &r.Options.CUDAPath} {
		if *value != "" && !filepath.IsAbs(*value) {
			*value = filepath.Join(parent, *value)
		}
	}
	return r, nil
}
func headerPlan(r recipe) (lrs.StreamingClientPlan, error) {
	info, err := os.Stat(r.Files.CodePath)
	if err != nil {
		return lrs.StreamingClientPlan{}, err
	}
	if !info.Mode().IsRegular() {
		return lrs.StreamingClientPlan{}, fmt.Errorf("code must be a regular local file")
	}
	file, err := os.Open(r.Files.CodePath)
	if err != nil {
		return lrs.StreamingClientPlan{}, err
	}
	h, err := lrs.ReadScalingCodeHeader(file)
	ce := file.Close()
	if err != nil {
		return lrs.StreamingClientPlan{}, err
	}
	if ce != nil {
		return lrs.StreamingClientPlan{}, ce
	}
	if info.Size() != int64(h.Bytes) || h.N > r.Files.CodeLimits.MaxElements || h.Bytes-h.POffset > r.Files.CodeLimits.MaxPayloadBytes {
		return lrs.StreamingClientPlan{}, fmt.Errorf("code extent/limits differ from header")
	}
	return lrs.PlanStreamingClient(h, r.Options)
}

func run(args []string, stdout, stderr io.Writer) (err error) {
	began := time.Now()
	f := flag.NewFlagSet("pir-encode", flag.ContinueOnError)
	f.SetOutput(stderr)
	config := f.String("config", "", "version1 JSON recipe; relative paths resolve beside it")
	dry := f.Bool("dry-run", false, "print unverified header/capacity plan; no backend, profile or output writes")
	memoryPlans := f.Bool("memory-plans", false, "list unverified larger tile/fusion plans within recipe budgets; no execution or runtime ranking")
	fieldPacking := f.String("field-packing", "", "explicit native/byte temporary field storage; byte requires disk-mode reuse and extra conversion work")
	recordPacking := f.String("record-packing", "", "explicit native/byte temporary records; byte requires disk-mode reuse")
	diskMode := f.String("disk-mode", "", "explicit standard/reuse working storage; reuse requires bucket ordering and may add I/O")
	runtimeModel := f.String("runtime-model", "", "version1 complete-cost model JSON; requires explicit RAM,headroom,environment")
	runtimeEnvironment := f.String("runtime-environment", "", "explicit hardware/storage calibration identity for runtime model")
	ramBytes := f.Uint64("ram-bytes", 0, "client RAM allowance for runtime selection; not OS RSS enforcement")
	ramHeadroom := f.Uint64("ram-headroom-bytes", 0, "explicit runtime/GC/queue/file-cache reserve within RAM allowance")
	residentBorrow := f.Bool("resident-borrow", false, "explicit synchronous kernel borrowing of fully cached native tiles; requires resident-format native")
	residentFormat := f.String("resident-format", "", "explicit serialized/native RAM values; native requires pipeline lifetime")
	residentScope := f.String("resident-scope", "", "explicit transform/pipeline cache lifetime; pipeline retains one workspace across coefficient stages")
	residentBytes := f.Uint64("resident-bytes", 0, "explicit retained RAM bytes; per transform or shared pipeline according to resident-scope; zero disables")
	transposeReaders := f.Int("transpose-readers", 0, "explicit0/1 serial or2..16 in-flight in-place transpose row reads; adds admitted staging/queues")
	vectorWords := f.Uint64("vector-words", 0, "explicit maximum native values per vector compute batch; zero uses the file tile")
	vectorLayout := f.String("vector-layout", "", "explicit scalar/native vector packing; native uses C++ transpose with existing tiles")
	fieldCodec := f.String("field-codec", "", "explicit go/native/native-decode private FFT conversion;native choices require byte fields")
	cpuArithmetic := f.String("cpu-arithmetic", "", "explicit portable/clmul native CPU policy;clmul requires local CPU support,including for CUDA host work")
	backend := f.String("backend", "", "explicit cpu/cuda backend; CUDA requires plugin/device configuration")
	taylorSnapshot := f.String("taylor-snapshot", "", "explicit packed/union snapshots for both transforms;union requires coalesced reads")
	taylorReads := f.String("taylor-reads", "", "packed/coalesced reads for both prefix and full transforms")
	gpuBlocks := f.Bool("gpu-blocks", false, "explicit CUDA Taylor blocks; use =false to override a recipe")
	resume := f.Bool("resume", false, "verify/reuse completed output; no unfinished numerical restart")
	profilePath := f.String("profile", "", "fresh CPU profile; default unique file beside destination")
	if err = f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 || *config == "" {
		return fmt.Errorf("-config is required; no positional arguments")
	}
	r, err := readRecipe(*config)
	if err != nil {
		return err
	}
	if *fieldPacking != "" {
		r.Options.FieldPacking = *fieldPacking
	}
	if *recordPacking != "" {
		r.Options.Output.RecordPacking = *recordPacking
	}
	if *diskMode != "" {
		r.Options.DiskMode = *diskMode
	}
	if *residentFormat != "" {
		r.Options.ResidentFormat = *residentFormat
	}
	if *residentScope != "" {
		r.Options.ResidentScope = *residentScope
	}
	if *vectorLayout != "" {
		r.Options.VectorLayout = *vectorLayout
	}
	if *fieldCodec != "" {
		r.Options.FieldCodec = *fieldCodec
	}
	if *cpuArithmetic != "" {
		r.Options.CPUArithmetic = *cpuArithmetic
	}
	if *backend != "" {
		r.Options.Backend = *backend
	}
	if *taylorSnapshot != "" {
		r.Options.Prefix.TaylorSnapshot = *taylorSnapshot
		r.Options.Full.TaylorSnapshot = *taylorSnapshot
	}
	if *taylorReads != "" {
		r.Options.Prefix.TaylorReads = *taylorReads
		r.Options.Full.TaylorReads = *taylorReads
	}
	// Omitted overrides preserve the recipe; explicit false/zero reset it.
	f.Visit(func(v *flag.Flag) {
		if v.Name == "resident-borrow" {
			r.Options.ResidentBorrow = *residentBorrow
		}
		if v.Name == "gpu-blocks" {
			r.Options.GPUBlocks = *gpuBlocks
		}
		if v.Name == "resident-bytes" {
			r.Options.Prefix.ResidentBytes, r.Options.Full.ResidentBytes = *residentBytes, *residentBytes
		}
		if v.Name == "transpose-readers" {
			r.Options.Prefix.TransposeReaders, r.Options.Full.TransposeReaders = *transposeReaders, *transposeReaders
		}
		if v.Name == "vector-words" {
			r.Options.Prefix.VectorWords, r.Options.Full.VectorWords = *vectorWords, *vectorWords
		}
	})
	if *resume {
		r.Files.Resume = true
	}
	usingRuntime := false
	f.Visit(func(v *flag.Flag) {
		switch v.Name {
		case "runtime-model", "runtime-environment", "ram-bytes", "ram-headroom-bytes":
			usingRuntime = true
		}
	})
	if usingRuntime {
		headroomSpecified := false
		f.Visit(func(v *flag.Flag) {
			if v.Name == "ram-headroom-bytes" {
				headroomSpecified = true
			}
		})
		if *runtimeModel == "" || *runtimeEnvironment == "" || *ramBytes == 0 || !headroomSpecified || *ramHeadroom >= *ramBytes || *memoryPlans {
			return fmt.Errorf("runtime selection requires model,environment,RAM and explicit smaller headroom; cannot combine with memory-plans")
		}
		cap := *ramBytes - *ramHeadroom
		if r.Options.HostBufferLimit == 0 || r.Options.HostBufferLimit > cap {
			r.Options.HostBufferLimit = cap
		}
	}
	plan, err := headerPlan(r)
	if err != nil {
		return err
	}
	var ranking *lrs.StreamingRuntimeRanking
	if usingRuntime {
		model, e := readRuntimeModel(*runtimeModel)
		if e != nil {
			return e
		}
		estimate, e := model.Estimator(*runtimeEnvironment)
		if e != nil {
			return e
		}
		choices, e := lrs.RankStreamingClientMemory(plan.Header, r.Options, lrs.StreamingMemoryBudget{TotalBytes: *ramBytes, HeadroomBytes: *ramHeadroom}, estimate)
		if e != nil {
			return e
		}
		if len(choices.Choices) == 0 {
			return fmt.Errorf("runtime model has no calibrated feasible configuration")
		}
		ranking = &choices
		plan = choices.Choices[0].Plan
		r.Options = plan.Options
	}
	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")
	if *memoryPlans {
		plans, e := lrs.PlanStreamingClientMemory(plan.Header, r.Options)
		if e != nil {
			return e
		}
		return encoder.Encode(report{MemoryMode: r.MemoryMode, Revision: r.Files.Revision, Version: 1, Mode: "memory-plans", HeaderOnlyUnverified: true, Plan: plan, MemoryPlans: plans, WallSeconds: time.Since(began).Seconds()})
	}
	if *dry {
		return encoder.Encode(report{MemoryMode: r.MemoryMode, Revision: r.Files.Revision, Version: 1, Mode: "dry-run", HeaderOnlyUnverified: true, Plan: plan, RuntimeRanking: ranking, WallSeconds: time.Since(began).Seconds()})
	}
	// This command owns its process logging policy. Library callers retain control.
	if os.Getenv("LIFTRS_CPU_PROGRESS") == "" {
		os.Setenv("LIFTRS_CPU_PROGRESS", "1")
	}
	if os.Getenv("LIFTRS_GPU_TAYLOR_PROGRESS") == "" {
		os.Setenv("LIFTRS_GPU_TAYLOR_PROGRESS", "bounded")
	}
	var profile *os.File
	if *profilePath == "" {
		profile, err = os.CreateTemp(filepath.Dir(r.Files.Directory), "pir-encode-*.pprof")
	} else {
		profile, err = os.OpenFile(*profilePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	}
	if err != nil {
		return err
	}
	if err = pprof.StartCPUProfile(profile); err != nil {
		profile.Close()
		return err
	}
	stopped := false
	stop := func() error {
		if stopped {
			return nil
		}
		stopped = true
		pprof.StopCPUProfile()
		return profile.Close()
	}
	defer func() {
		if e := stop(); err == nil {
			err = e
		}
	}()
	event := func(phase, kind string, done, total uint64) {
		json.NewEncoder(stderr).Encode(map[string]any{"utc": time.Now().UTC().Format(time.RFC3339Nano), "phase": phase, "event": kind, "completed": done, "total": total, "unit": "phase-work", "elapsed_seconds": time.Since(began).Seconds(), "cpu_profile": profile.Name()})
	}
	event("client", "started", 0, 1)
	last := time.Now()
	result, err := lrs.EncodeStreamingClient(r.Files, r.Options, func(phase string, done, total uint64) {
		if done == 0 || done == total || time.Since(last) >= 30*time.Second {
			event(phase, "progress", done, total)
			last = time.Now()
		}
	})
	if err != nil {
		event("client", "error", 0, 1)
		return err
	}
	if err = stop(); err != nil {
		return err
	}
	event("client", "completed", 1, 1)
	mode := "encoded"
	if result.Recovered {
		mode = "recovered"
	}
	return encoder.Encode(report{MemoryMode: r.MemoryMode, Revision: r.Files.Revision, Version: 1, Mode: mode, Plan: result.Plan, RuntimeRanking: ranking, Result: &result, Profile: profile.Name(), WallSeconds: time.Since(began).Seconds()})
}
func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if err == flag.ErrHelp {
			return
		}
		fmt.Fprintf(os.Stderr, "%s pir-encode: %v\n", time.Now().UTC().Format(time.RFC3339Nano), err)
		os.Exit(1)
	}
}
