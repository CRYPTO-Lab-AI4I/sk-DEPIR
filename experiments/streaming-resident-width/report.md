# RAM-retention calibration across field widths

STREAM-084, December14,2026. **Submitted95052; numerical results pending.**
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
