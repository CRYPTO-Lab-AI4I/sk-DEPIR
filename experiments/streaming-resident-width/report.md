# RAM-retention calibration across field widths

STREAM-084, December14,2026. **95052 passed and independently verified on CPU and GPU.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller tests](test_controller.py),
[shared width-aware fixture](../../encoding/liftrs-shared/streaming_resident_profile_test.go),
[shared exact-I/O verifier](../streaming-resident-memory/run.py),
[verified first curve95050](../streaming-resident-memory/report.md#verified-result95050),
[RAM-budget plan](../../docs/streaming-optimization.md#ram-budget-driven-execution-stream-083).
A submission receipt will pin the complete immutable source revision and results.

## Why this component measurement

95050 verified that extra serialized RAM removes backing requests with modest CPU
and larger GPU-assisted benefits. Its small 20-MiB stored region and single wide
field are insufficient calibration for choosing client schedules. Measure a four
times larger domain and both arithmetic widths without full database runs. No new
arithmetic, cache lifecycle or resource increase. Do not extrapolate a universal
RAM-to-runtime curve or infer s17/18 benefit from s16 timing.

The shared public `PlanStreamingClientMemory` now enumerates retention as well
as tile/fusion choices: for each existing tile schedule, find each phase's maximum
additional retention through the normal complete-client resource validator. Offer
quarter/half/all of that additional capacity, validating combined phases and
removing duplicates. Explicit retention is a floor; the baseline is unchanged.
CPU/GPU owners,workers,file capacity and representation are unchanged at fixed
tiles. This is feasible configuration enumeration, not runtime ranking. A caller
must reserve RSS/GC/page-cache headroom outside the principal-buffer cap. The
fixture checks shared execution; ordinary tests check maximum admission and CLI
behavior. The calibrated fastest selector remains future work.

## Fixed workload and trade-offs

Two synthetic fields, s16 and s18, each dimension24 (2^24 elements), four CPU
workers,2^20-value file/vector batches,5 fused Taylor levels,edge512,coalesced reads,
in-place storage and byte temporary fields. CPU scalar and GPU-block hybrid
forward/inverse at0/quarter/half/all stored-region retention:32 complete transforms.
Exact input/oracle hashes,logical I/O,callback words/counts and GPU transfers/owned
memory must match across each field's retention settings. All decoded forward
outputs/inverses compare against the independent resident scalar oracle/input.
Save each case/check before reusing its deterministic working files. The unchanged
shared cache/executor handles both native32/64-bit arithmetic widths; no duplicate
encoder or GPU dependency for ordinary builds.

| Field | Native logical array | Stored extent | Extra resident RAM | Planned file-executor buffers |
|---|---:|---:|---:|---:|
|s16|64 MiB|64 MiB (4 bytes/value)|0 /16 /32 /64 MiB|24 /40 /56 /88 MiB|
|s18|128 MiB|80 MiB (5 bytes/value)|0 /20 /40 /80 MiB|48 /68 /88 /128 MiB|

Device allocations must stay constant across retention points, measured by worker;
CPU owns zero GPU memory,driver/context extra. Combined final caches:16 files,
1056 MiB (384+672),plus256-MiB binary allowance <2-GiB retained cap. File extents
are not reduced by this RAM cache. Full pipeline lifetime/pooling remain future
work. Initial preload,final dirty flush,extra memory copies/locking/conversion and
GC can offset saved file I/O. Complete transform time includes load,flush and
fsync;named FFT clocks exclude load/flush. Oracle/verification occur outside those
samples but inside controller limits. Raw durations are nanoseconds; analyzer
outputs seconds and MiB. Backing requests may hit OS cache,not physical disk traffic.
CPU profiling and native bounded progress instrumentation remain enabled. This
is warm HPC NFS screening,one forward/inverse per point in fixed order;not laptop
SSD,consumer GPU,full global32/36 encoding,statistical bound or minimum RSS.

## Validation and resources

Ordinary no-CUDA resource-family/public/CLI tests passed (library0.022 s,CLI0.005 s).
They check retained bytes without tile/GPU/file/worker changes,exact maximum
admission,duplicate removal,old baseline,caller immutability and explicit options.
Two new controller tests cover field grouping,old exact curve and resource envelope;
two prior cache controller tests still pass. The generalized stored-width verifier
keeps s18 results identical and admits the actual four-byte s16 field representation.
Focused cache/read-ahead race checks already passed95050; no shared concurrency
implementation changed,so no repeated race/sanitizer suite. Native CPU/GPU output
and complete component timing are pending the allocation.

Same admitted envelope:one HPC node,one H200,4 CPU cores,16 GiB requested RAM,
12 GiB process RSS guard,8 GiB Go soft cap,512 MiB owned device cap (context extra),
2 GiB new retained cache,4 GiB scratch,600-second numerical cutoff plus15-second
shutdown,1200-second controller/1800-second scheduler,no requeue. File fixture
buffers capped256 MiB. Go1.27.3/GCC14.2.0/CUDA12.9.1(sm90). Prior95050 numerical
suite49.351 s/controller147.192 s with404.914-MiB sampled numerical RSS. New domain
4× larger,two widths (narrow cheaper),no repeated race command; estimate roughly
4–8 minutes overall,not a bound.600-second numerical/20-minute controller have
headroom based on this evidence. Node/tool/path/source/scratch/free-space checks
precede expensive phases. Results/profiles and shared caches remain retained.
Progress is timestamped counted phase/block work including native CPU/GPU and
load/flush,with bounded resource observations. No agent monitoring after submit.

```sh
python3 -B -m unittest discover -s experiments/streaming-resident-width -p test_controller.py
python3 -B experiments/streaming-resident-width/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-resident-width/slurm-%j.log experiments/streaming-resident-width/run.sbatch width-01 --revision <full-commit>
python3 -B experiments/streaming-resident-width/analyze.py
```

Expected results `runs/width-01/`,log `slurm-<job>.log`,cache
`.cache/liftrs/streaming-resident-width/width-01/`. Receipt/worker records revision,
commands,source/plugin/payload hashes,limits and observations. Cache is outside Git;
regenerate using the pinned command. Verify saved evidence after terminal notice.


## Submitted95052

[Receipt](submission.json), literal source
`c2bf9a01f41cbf9e8b275f73698935cbadc3737d`,1369 immutable build inputs checked.
Ordinary planner/public/CLI tests,controller/legacy curve controls,selector
separation,shell syntax,gofmt,whitespace/local Markdown targets,tool/path/fresh
namespace/free-space and exact Slurm preflight passed. Results: `runs/width-01/`;
log: `slurm-95052.log`; cache: `.cache/liftrs/streaming-resident-width/width-01/`.
Same resource envelope;no full database or larger request. Completion notifier
registered outside Git. No agent monitoring;verify evidence after terminal notice.


## Verified result95052

[Raw results](runs/width-01/results.json), [independent analysis](runs/width-01/analysis.json),
[cases](runs/width-01/cases.json), [profile](runs/width-01/profile.log),
[scheduler log](slurm-95052.log). Source1369 files match immutable
`c2bf9a01f41cbf9e8b275f73698935cbadc3737d`;plugin and16 retained payload hashes
(1056 MiB),32 CPU/GPU forward/inverse checks and exact per-width logical-I/O,
callback arithmetic/transfer/device controls passed. Seven commands zero,no guards.
Controller515.558 s (8 min35.558 s);numerical435.726 s;sampled numerical peak
RSS1446.367 MiB includes references/runtime,not per-case client RSS. Profiles and
both reusable synthetic caches retained.95050 race remains valid;no concurrency
implementation changed or repeated race allocation.

| Field | Extra retained RAM | Principal file buffers | CPU mean complete transform | GPU-assisted mean complete transform | Backing read+write requests |
|---|---:|---:|---:|---:|---:|
|s16|0 MiB|24 MiB|16.118062 s|6.280268 s|2365.674 MiB|
|s16|16 MiB|40 MiB|15.954757 s|6.046189 s|1903.971 MiB|
|s16|32 MiB|56 MiB|15.792918 s|5.981385 s|1352.443 MiB|
|s16|64 MiB|88 MiB|15.679089 s (2.72% lower)|5.767431 s (8.17% lower)|128 MiB|
|s18|0 MiB|48 MiB|15.845000 s|5.015389 s|2957.093 MiB|
|s18|20 MiB|68 MiB|15.587626 s|4.897174 s|2379.963 MiB|
|s18|40 MiB|88 MiB|15.445267 s|4.715353 s|1690.553 MiB|
|s18|80 MiB|128 MiB|15.184502 s (4.17% lower)|4.438720 s (11.50% lower)|160 MiB|

Forward/inverse means,fixed order,profiled warm HPC NFS,all include preload,dirty
flush and fsync. Owned GPU remains8.785 MiB at s16/19.069 MiB at s18,zeroCPU,
context extra. Full retention reduces backing requests94.59%,but CPU rows+columns
still take8.61 s at s16/8.99 s at s18. Retention does not remove arithmetic,
packing/conversion or GPU transfers. This confirms width/size-specific costs and
modest CPU benefits;do not multiply a small-curve reduction into full s18 runtime.
Different logical/serialized tile sizes mean cross-field times do not isolate
field multiplication cost. No global32/36 encoding was run.

Continue with [runtime ranking policy and offline calibration checks](../streaming-runtime-ranking/report.md).
Use full-client anchors for complete prediction and component curves only within
their supported scope. No additional encoding run is needed to validate sorting,
RAM admission and missing-calibration handling. Larger native-RAM/cache lifetimes
and CPU arithmetic remain potential mechanisms;no default or full-size ETA change.
