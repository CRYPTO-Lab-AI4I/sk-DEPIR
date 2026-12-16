# Persistent coefficient workspace

STREAM-088, December16,2026. **95592 passed CPU/GPU correctness, race and I/O checks.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller tests](test_controller.py),
[workspace owner](../../encoding/liftrs-shared/streaming_workspace.go),
[shared cache](../../encoding/liftrs-shared/streaming_resident.go),
[ordinary tests](../../encoding/liftrs-shared/streaming_workspace_test.go),
[CPU/GPU reference and timing fixture](../../encoding/liftrs-shared/streaming_workspace_cuda_test.go),
[retained independent source/oracle95580](../streaming-runtime-model/report.md#verified-result95580).
[Receipt](submission.json) pins source revision and results.

## Execution change and invariants

An explicit `ResidentScope: "pipeline"` / `-resident-scope pipeline` gives the
coefficient executor one shared serialized prefix of its private working file.
It survives preparation,two prefix forwards,the prefix product/inverse,promotion,
the full forward,spectrum product and full inverse. The allocation does not change
when switching operand views or stages. It flushes once on leaving coefficients,
before canonical output ordering. Empty/transform scope retains the old per-FFT
cache as a reference and explicit alternative. No arithmetic or backend duplicated.

Prefix/full requested retained bytes choose the shared allocation's maximum,
clamped to the complete stored domain. That capacity is charged conservatively
throughout client phase admission,including output. It does not impose separate
smaller per-phase limits in pipeline mode. Shared capacity is additional to the
usual input,worker,metadata and phase buffers. GPU allocations,file extents and
canonical output packing stay unchanged. Pipeline scope requires reuse storage.
Actual runtime/GC/page-cache headroom remains additional to principal plans.

Preparation overwrites both prefix operands before reading them. Promotion preserves
the live K coefficients and overwrites the entire remaining tail before full-domain
reads. This write-before-read invariant allows zero initial cache load,even when
the cache extends beyond the prefix operands. Views have region-relative native
offsets but share the parent's physical stored-byte cache,including packed slots
crossing the capacity boundary. Alias/field/extent checks remain active. Cache
ownership uses containment rather than requiring identical full-region metadata.

All prefix/full FFT,product and promotion access goes through the same view/store
routines. Dirty flush also runs after a numerical error;flush failure propagates
and cannot publish a valid result. Partial private files are diagnostic work,not
restart checkpoints. Shared read-ahead uses the existing join and locked cache
access;no new asynchronous ownership is introduced. Counts are backing requests,
not physical hardware traffic. Pipeline `Resident` covers private workspace I/O
across coefficient operations;immutable code/input I/O stays outside those counters.
LoadBytes must be zero;FlushBytes is one cache extent on success. A fully cached
private domain must have zero backing reads and one final write of that domain.

This first persistent representation is serialized. It does not remove field
conversion,reclaim backing disk extents,retain coefficients into output sorting or
supply remote upload/download adapters. Native RAM values and those lifetimes are
following execution work,not another selector-only milestone. Independent-transform
cost curves cannot predict this lifetime;composed JSON models reject pipeline
scope until specifically calibrated (exact measured anchors/custom estimators remain
available). No automatic default promotion or cost-free speedup is assumed.

## Focused validation and component timings

Ordinary view tests verify disjoint operands,read/write visibility across capacity
boundaries,same allocation through promotion,delayed flush,zero preload,exact host
admission and invalid modes. CLI dry override checks both lifetimes without CUDA.
Existing cache/region/runtime/planning/public recovery checks remain applicable.
New focused native CPU/GPU prefix tests compare independent quadratic convolution
inside s4 and s18 fields,32/64-bit arithmetic,native/packed slots and capacities
cutting fields/operand boundaries. This tests wide-field storage without a huge
full database. Focused race checks cover shared view/error paths.

Timing uses genuine retained s10 code/input and the independent packed oracle
from95580. Five choices,each CPU-only/GPU-assisted:

| Choice | Requested retained bytes | Lifetime |
|---|---:|---|
|file|0 MiB|Existing uncached execution|
|transform-partial|1 MiB per FFT|Load/flush at each FFT|
|pipeline-partial|1 MiB shared|Preparation through final inverse|
|transform-full|3 MiB requested per FFT|Prefix clamped to1.5 MiB;full3 MiB|
|pipeline-full|3 MiB shared|Whole private domain through all coefficient stages|

Four workers,1-MiB storage tiles,fusion8,edge512,coalesced reads,byte fields and
records,reuse storage;GPU blocks for CUDA. Same schedule/arithmetic/device buffers,
with strict matching logical I/O,coefficient hashes and final oracle hashes across
choices/backends. Timed boundary:preparation,five FFTs,two products,promotion,
final cache flush and fsync. Backend setup is timed separately. Preserve coefficient
snapshots and perform canonical reference verification outside the timed interval.
This is a coefficient-stage microbenchmark,not a full-client latency benchmark or
full-size encoding at every RAM point. Timings are profiled,fixed-order warm HPC NFS
screening;no consumer-storage or statistical-bound claim.

## Resources and reproduction

Unchanged HPC envelope:one node/one H200/4 CPU cores/16 GiB requested RAM,
12 GiB process RSS guard,8 GiB Go soft cap,512 MiB owned device cap (context extra),
2 GiB new retained cache,4 GiB scratch,600-second numerical cutoff plus15-second
shutdown,1200-second controller/1800-second scheduler,no requeue. Prefix reference
checks120-second test cutoff plus15 s shutdown;race60 s test/240 s command cutoff.
Go1.27.3/GCC14.2.0/CUDA12.9.1(sm90). Existing95580 eight complete encodings took
155.900 s controller and race95050 took17.757 s. This suite omits full-client setup/
publication/recovery per sample,adds small wide-field checks and coefficient copies;
estimate3–8 minutes overall,not a bound. Retained coefficient snapshots30 MiB,
packed outputs12.5 MiB,inputs<5 MiB and binaries fit2 GiB with ample headroom.
No code discovery or new expensive preprocessing/reference generation.

Ordinary Go library/CLI tests passed0.064/0.013 s;two controller regressions passed.
The native CPU/GPU suite passed in95592. Sources/preprocessing hashes,tools,fresh paths/free
space,shell syntax and scheduler request are checked before submission. Quick
selectors explicitly exclude historical-result tests. Timestamped counted native
phase progress and bounded resource observations remain active. Results/profiles
save per completed sample;no agent polling after submission. Reusable data is
retained outside Git and small evidence is committed after verification.

```sh
python3 -B -m unittest discover -s experiments/streaming-workspace -p test_controller.py
python3 -B experiments/streaming-workspace/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-workspace/slurm-%j.log experiments/streaming-workspace/run.sbatch workspace-01 --revision <full-commit>
python3 -B experiments/streaming-workspace/analyze.py
```

Expected results `runs/workspace-01/`,log `slurm-<job>.log`,source/input/coefficient/
output cache `.cache/liftrs/streaming-workspace/workspace-01/`. Exact revision,
commands,source/plugin/payload/reference seals and resource observations are in
the submission/worker records. Verify saved evidence after terminal notice,then
continue execution improvements without requiring full-size timing at every point.


## Submitted95592

[Receipt](submission.json), literal source
`82211fb4261ada656fb2f0b7d1a3a4243d1848a9`,1388 immutable build inputs checked.
Ordinary scope/view/flush-error/resource/recovery/CLI and existing cache/planner
regressions passed0.064/0.013 s;two controller checks passed. gofmt,whitespace,
local Markdown targets,shell syntax,frozen source/native API references,verified
retained code/input hashes,tools,fresh namespaces/free space and exact Slurm
preflight passed. Results: `runs/workspace-01/`;log: `slurm-95592.log`;cache:
`.cache/liftrs/streaming-workspace/workspace-01/`. Same admitted bounded resources,
no full-client benchmark or full-size job. Native reference/race/coefficient results passed; see the verified evidence below.
The notifier remains outside Git. Native RAM representation and bounded scratch
reuse follow this execution gate.


## Verified result95592

[Raw results](runs/workspace-01/results.json), [cases](runs/workspace-01/cases.json),
[analysis](runs/workspace-01/analysis.json), [profile](runs/workspace-01/profile.log),
[Slurm log](slurm-95592.log). Source/library/reference/payload seals verified;
1388 source files and49,528,679 retained payload bytes. All commands passed without
resource-guard events; controller runtime168.617 seconds. Both backends matched
independent coefficient and canonical-output hashes. Independent s4/s18 prefix
convolutions and focused race checks passed.

| RAM cache | CPU transform scope | CPU pipeline scope | GPU transform scope | GPU pipeline scope |
|---|---:|---:|---:|---:|
|Partial1 MiB|3.689 s|4.160 s (12.8% slower)|2.878 s|2.776 s (3.6% lower)|
|Full3 MiB requested|1.632 s|1.544 s (5.4% lower)|0.583 s|0.539 s (7.5% lower)|

These are **coefficient-stage** times on HPC with four CPU workers and one H200
for the GPU-assisted samples, not complete-client timings or full-size projections.
The shared prefix competes between operands at partial capacity: unlike the
per-transform cache, it cannot move its allocation to cover the second operand.
Across the entire coefficient sequence, logical private backing reads+writes were
111.065 MiB transform versus115.533 MiB pipeline at partial capacity, and37.920 MiB
versus3 MiB at full capacity (same counts for both backends). Raw `Resident`
counters have different scopes: transform covers cached FFTs; pipeline covers
all private coefficient operations. The analyzer subtracts immutable input/code
reads from total logical I/O and adjusts avoided/cache load/flush bytes before
comparing those totals. These are file requests, not measured physical storage I/O.

Principal+managed host admission was16.238 MiB for either partial choice and
18.237 MiB transform versus18.238 MiB pipeline for full capacity. These are planned
bytes, not peak RSS. Backing-file/output extents and device allocations are unchanged.
Partial CPU regression prevents unconditional promotion: keep transform scope as
an explicit faster alternative and retain current defaults. Full caching motivates
[typed native RAM measurement](../streaming-native-workspace/report.md), testing
conversion savings against reduced coverage under the same byte budget.
