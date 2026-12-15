# Complete runtime-model composition and CLI selection

STREAM-086, December15,2026. **95580 passed and independently verified on CPU and GPU.**
[Runner/exporter](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller tests](test_controller.py),
[model API](../../encoding/liftrs-shared/streaming_runtime_model.go),
[model tests](../../encoding/liftrs-shared/streaming_runtime_model_test.go),
[CLI reader](../../cmd/pir-encode/runtime.go), [CLI tests](../../cmd/pir-encode/runtime_test.go),
[shared client harness](../streaming-client-cli/run.py),
[preceding ranking policy](../streaming-runtime-ranking/report.md).
Submission receipt will pin source revision/commands/result locations.

## Model and implementation

Version1/api-total composes fixed complete-client overhead plus two prefix forward
FFTs,one prefix inverse,one full forward and one full inverse. The call counts
match the existing shared coefficient executor. New five-call component clocks
include resident preload/final flush. Fixed overhead is complete API TotalSeconds
minus those clocks:source verification,setup,input/preparation,products,output and
publication remain included. CLI startup/profile shutdown lie outside this boundary.
No arithmetic/storage schedule is replaced. Clock instrumentation adds five timing
records and negligible but unisolated timer/serialization cost included in timing.

A case binds the exact header and all scheduling/backend/worker/plugin options
except the host admission cap and retained capacities. Separate prefix/full
curves interpolate only within measured serialized-byte ranges;no field,domain,
worker,storage/backend extrapolation. Environment is an explicit caller-supplied
calibration identity,not automatic detection. Provenance and uncertainty are
required;estimates are not confidence bounds. Model validation checks finite
positive durations,nonnegative fixed cost,strict curve order/extent,duplicates
and bounded case/point counts. Compiled estimators snapshot their input.

CLI optional `-runtime-model`, `-runtime-environment`, `-ram-bytes` and explicit
`-ram-headroom-bytes` enable selection. Dry run prints the chosen plan/ranking
without numerical initialization or writes;normal invocation executes that plan.
Unknown candidates are counted;zero supported choices is an error. Models are
regular strict JSON files <=4 MiB;unknown fields/trailing values are rejected.
No-model behavior/defaults remain unchanged. CPU requires no CUDA dependency.
Full-size s16–18 cost models are not supplied or validated by this small run.

Adding timing records exposed a checkpoint comparison that compared resident
statistics pointers by identity after separate JSON reads. Recovery now compares
all metadata values;ordinary regression checks successful nested metadata recovery
and rejection of changed nested content. This also supports the new timing list.
No checksum/binding validation is removed.

## Controlled numerical validation

Genuine s10/t5,N1048576,K146641,retained verified preprocessing from
`distributed-discovery-restart/recovery-01/cold`;independent Go packed-output
oracle. Same4 workers/1-MiB tiles/fusion8/edge512/coalesced/byte fields+records/
reuse storage;CPU-only and GPU-block hybrid. Per backend three measured recipes:

| Recipe | Prefix retained RAM | Full retained RAM | Purpose |
|---|---:|---:|---|
|baseline|0 MiB|0 MiB|Fixed-overhead/zero-retention calibration|
|full|1.5 MiB|3 MiB|Full-retention transform calibration|
|half|0.75 MiB|1.5 MiB|Held-out complete composition prediction|

Six complete encodings plus two actual model-selected encodings =eight encodings.
All use independent canonical output hash,complete source/commit checks,CPU
profiles,ordinary no-CUDA completed recovery and identical fresh/recovery stats.
Each successful result must contain exactly the five positive component clocks,
whose sum does not exceed complete API time. Prefix forward cost averages its two
calls,so endpoint composition preserves their sum.

Export a model from baseline/full component clocks and baseline fixed cost only;
the half recipe is held out. Compare predicted/observed API totals at endpoints,
half and selected recipes,record residuals and fixed-cost variability without
assuming a negligible error or enforcing a performance pass threshold. Actual
CLI selected plans must equal ordinary dry ranking's first choice;selected output
and ordinary recovery must pass. Resolved options are retained for deterministic
recovery rather than reranking a completed session. In this gate total planning
RAM1 GiB minus992 MiB explicit headroom leaves the original32-MiB principal cap;
this is a conservative test allowance,not measured minimum client RSS.

## Resources, preflight and reproducibility

Unchanged HPC envelope:one node/one H200/4 CPU cores/16 GiB requested host RAM,
12 GiB process RSS guard,8 GiB Go soft cap,512 MiB owned device cap (context extra),
2 GiB new retained cache,4 GiB scratch,1200-second controller/1800-second scheduler,
no requeue. Each CLI command has300-second cutoff. Final small sessions/source/
oracle data plus binaries fit the2-GiB cap with ample margin (individual workspace
3 MiB,including1.25-MiB output). No cache/profile deletion. Go1.27.3/GCC14.2.0/
CUDA12.9.1(sm90),profiled warm HPC NFS. Prior95011 six complete cases and95052
build/component costs support a roughly4–8 minute estimate,not a bound. No long
full database encoding at every RAM point is scheduled.

Ordinary model/ranking/planning/vector/cache/recovery/CLI tests passed in
0.056 s library/0.013 s CLI,two controller checks passed. Selection rejects invalid
budgets,environment/range/settings,malformed model JSON and unsupported plans;
interpolation/snapshot and complete-clock aggregation/error paths are covered.
Snapshot tests requiring historical results are explicitly excluded from the
allocation's frozen-source quick checks. Source/tool/path/fresh namespaces/free
space and exact scheduler admission are checked before submission. No ownership
concurrency changed,so no repeated race suite after95050's pass.

Timestamped counted native CPU/GPU/phase work and bounded resource observations
remain enabled. Results/profiles save per phase;later failure retains earlier
checks separately. Complete clocks include instrumentation;no unprofiled latency
claim. Completion notifier stays outside Git;no agent polling after submission.

```sh
python3 -B -m unittest discover -s experiments/streaming-runtime-model -p test_controller.py
python3 -B experiments/streaming-runtime-model/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-runtime-model/slurm-%j.log experiments/streaming-runtime-model/run.sbatch model-01 --revision <full-commit>
python3 -B experiments/streaming-runtime-model/analyze.py
```

Expected results/model `runs/model-01/`,log `slurm-<job>.log`,large reusable code/
input/session cache `.cache/liftrs/streaming-runtime-model/model-01/` outside Git.
Receipt/worker records exact revision,environment,commands,source/plugin/payload
hashes and resource observations. Verify saved evidence after terminal notice.


## Submitted95580

[Receipt](submission.json), literal source
`c0246a9a3222cdff2adcf342d741a336c8ecc12b`,1380 immutable build inputs checked.
Ordinary model/ranking/planning/vector/cache/metadata-recovery/CLI tests,controller
and prior shared-runner regressions passed;gofmt,whitespace,local Markdown file
links,shell syntax,frozen quick selectors,verified preprocessing hashes,tools,
fresh namespaces/free space and exact Slurm preflight passed. Results/model:
`runs/model-01/`;log: `slurm-95580.log`;cache:
`.cache/liftrs/streaming-runtime-model/model-01/`. Existing bounded resources;
no full-size job or larger cap. Notifier registered outside Git;no agent polling.
Native complete composition,held-out residuals,selected output/recovery and
resource evidence remain pending the completion notice.


## Verified result95580

[Raw results](runs/model-01/results.json), [complete evidence analysis](runs/model-01/analysis.json),
[model residuals](runs/model-01/model-analysis.json), [exported model](runs/model-01/runtime-model.json),
[actual selected runs](runs/model-01/selected.json), [scheduler log](slurm-95580.log).
Source1380 files match immutable `c0246a9a3222cdff2adcf342d741a336c8ecc12b`;
plugin and all saved code/input/session/oracle seals passed.32 commands zero,
no guard events. Six calibration/held-out plus two selected outputs matched the
independent Go canonical reference;ordinary recovery passed all eight,including
resident statistics and five-call clocks. Selected ordinary dry plans matched
actual native execution exactly. Final payloads17.151 MiB plus existing source
checks;profiles/preprocessing retained. Controller155.900 seconds (2 min35.900 s).
Maximum process-group RSS598.695 MiB was during build,not client encoding.

| Complete API boundary | CPU | GPU-assisted |
|---|---:|---:|
|Baseline measured|9.846261 s|8.783929 s|
|Full retention measured|5.964463 s|5.710479 s|
|Held-out half predicted|7.967221 s|7.259585 s|
|Held-out half measured|7.860140 s|7.558666 s|
|Half prediction error|+1.36%|-3.96%|
|Model-selected predicted|6.088182 s|5.735241 s|
|Model-selected actual|6.075407 s|5.633415 s|
|Selected prediction error|+0.21%|+1.81%|
|Selected sampled RSS|41.016 MiB|168.008 MiB|

Full retention reduces observed API total39.42% CPU/34.99% GPU on this small
fixed-order profiled warm-NFS case,with up to3 MiB extra serialized RAM;this is
not a full-size speedup. Selected principal+managed host18.237 MiB on both,
owned GPU4.093 MiB unchanged (zeroCPU),context extra. Workspace3 MiB includes
1.25-MiB tight output. Fixed baseline overhead4.539086 s CPU/5.205555 s GPU;
full fixed overhead varied enough to yield2.07%/0.43% composed endpoint residuals.
Observed residuals are not confidence bounds. Eight tile/fusion candidates per
backend lacked calibration and were left unranked. Wider independent phase
combinations are validated separately with saved evidence and ordinary policy tests.

This validates component composition and CLI selection at the exact small setup,
not across field/domain/worker/storage changes. Continue with independent prefix/
full retention choices and [reuse older full measurements as exact anchors](../streaming-runtime-anchors/report.md),
without rerunning full encoding at every RAM point. Keep full-size curves and
s18 runtime/automatic deployment claims uncalibrated;no default promotion.
