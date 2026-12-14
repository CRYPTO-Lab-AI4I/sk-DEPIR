# RAM-retained intermediate FFT storage

STREAM-083, December14,2026. **95050 passed and independently verified on CPU and GPU.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller regressions](test_controller.py),
[numerical fixture](../../encoding/liftrs-shared/streaming_resident_profile_test.go),
[shared fixture](../../encoding/liftrs-shared/streaming_fft_cuda_test.go),
[cache implementation](../../encoding/liftrs-shared/streaming_resident.go),
[ordinary ownership/error tests](../../encoding/liftrs-shared/streaming_resident_test.go),
[public usage](../../docs/streaming-client.md#retaining-intermediate-data-in-ram),
[revised plan](../../docs/streaming-optimization.md#ram-budget-driven-execution-stream-083).
Submission receipt will pin the complete immutable source revision and results.

## Purpose and one shared mechanism

The user prioritized the RAM/runtime continuum over another full s16 schedule
comparison. That proposal is deferred, not submitted. Calibrate extra RAM with
component measurements and existing complete low-memory/resident endpoints; do
not require end-to-end encoding at each RAM point. The resident CPU endpoint used
32 workers versus4 for streaming, so their difference is not a pure RAM effect.

A fixed serialized prefix of one private in-place FFT region is retained across
Taylor, transpose and vector stages. Uncached bytes use existing file access.
The cache is loaded before stages and dirty bytes flushed before returning,
including errors. It avoids scan eviction without LRU metadata, and shares the
same field conversion, numerical callbacks, coordinates and scheduling on both
backends. Option zero keeps previous JSON/source identity and behavior. Positive
`Prefix.ResidentBytes` / `Full.ResidentBytes`, also CLI `-resident-bytes`, require
in-place/reuse storage and sufficient principal host-buffer admission.

This first scope does not persist across separate FFTs, remove file extents,
reduce checkpoint requirements or avoid serialized field conversion. Extra copies,
locking, allocation/GC and initial load/final flush can make partial retention
slower. No automatic fastest selector, hard process-RSS promise, new default,
full-database speedup or revised s18 ETA is claimed. Extend lifetime/pooling and
calibrate selection in the recorded plan after this evidence.

## Matched workload and expected resource ledger

Synthetic s18 field, dimension22 (not global dimension36), 2^22 native64-bit values:
32 MiB logical array,20 MiB five-byte field extent. Same deterministic input and
resident scalar forward oracle at every point; native CPU and CPU/CUDA hybrid
forward/inverse compare decoded output before cache files are reused. Four CPU
workers,8-MiB storage/vector tiles (2^20 values),5 fused Taylor levels,edge512,
coalesced reads,in-place storage,scalar vector layout,full clearing,synchronous
execution,GPU blocks on the hybrid backend. Four points × four transforms =16
complete transforms, in fixed order; only serialized resident capacity changes.

| Serialized retained RAM | Fraction of stored domain | Planned file-executor buffers |
|---|---:|---:|
|0 MiB|0|48 MiB|
|5 MiB|one quarter|53 MiB|
|10 MiB|one half|58 MiB|
|20 MiB|all|68 MiB|

CPU owned device memory is zero; hybrid owned device memory must stay identical
at all points (about19.069 MiB, measured by the worker). GPU context/driver extra.
Oracle/verification/runtime/allocator/page-cache RAM are outside principal file
buffers and included where observable in suite RSS. Shared final synthetic files:
8 files totaling168 MiB,plus256-MiB binary allowance <2-GiB retained budget.
No useful preprocessing/profile is deleted; one final deterministic cache is
retained and every point's outputs/checks are saved before reusing its files.

Logical file calls/bytes, arithmetic words/callback counts, GPU transfers/owned
memory and input/oracle hashes must be identical across points. `resident_io`
records peak retained bytes,cache-served bytes,backing calls/bytes and preload/flush
bytes/durations. At successful full-domain retention, backing read and write each
must equal one20-MiB extent. Exact checks for every positive point:

```
backing reads  = logical reads  - cache-served reads  + initial load
backing writes = logical writes - cache-served writes + final flush
```

These are backing-file requests, not physical hardware traffic; the OS may serve
file requests from page cache. Raw JSON times are nanoseconds; analyzer converts
complete samples to seconds. Complete transform time includes load,flush and
fsync; named arithmetic phase clocks exclude load/flush. Oracle preparation and
verification are outside that timer and inside controller/runtime/resource limits.
CPU profiling/callback attribution is enabled and retained, so these are profiled
warm HPC NFS component timings, not laptop SSD/consumer GPU or unprofiled latency.
One forward/inverse per point is screening evidence, not a statistical bound.

## Validation and admitted envelope

Ordinary no-CUDA cache/packed-slot boundary, ownership, short initial read, dirty
flush retry, final-flush error propagation, synchronous/read-ahead, byte accounting,
exact host admission/clamping, aggregate stats, API/CLI override/reset and ordinary
completed recovery checks passed (library0.044 s,CLI0.004 s). Two Python controller
regressions check the exact ledger/corruption rejection, historical verifier
compatibility and existing budget. Source selection explicitly excludes numerical
benchmarks from quick checks. Native CPU/GPU numeric validation is pending the job.
A focused ordinary race test runs in the admitted allocation before numerical work;
prior same-toolchain read-ahead race94952 took18.819 s, so its240-second command
cutoff has headroom. New shared mutable state warrants that check; no broad
sanitizer suite is added.

Unchanged bounded allocation: one HPC node,one H200,4 CPU cores,16 GiB requested
host RAM,12 GiB process RSS guard,8 GiB Go soft cap,512 MiB owned device cap
(context extra),2 GiB new retained cache,4 GiB scratch. Numerical fixture uses a
256-MiB file-buffer limit; the runner's overall bound remains2 GiB. Numerical
cutoff600 s plus15 s shutdown,1200 s controller/1800 s scheduler,no requeue.
GCC14.2.0/CUDA12.9.1(sm90)/Go1.27.3. Prior dimension25 suite95028 took448.842 s
including build and checks; this dimension22 domain is eight times smaller and
has4 rather than3 paired points,with a focused race check added. These bounds
have headroom; a precise runtime is unmeasured. Expected minutes,not a full-run
resource increase. Preflight pins source snapshot,checks fresh paths/tools/free
space and exact scheduler request; workers validate environment before kernels.

Progress uses timestamped counted phase/block events, including preload/flush,
native CPU/GPU work; retained phase logs and CPU profile include instrumentation
cost. Existing bounded progress cadence avoids per-transfer output. Automatic
guards/deadlines remain active; no agent monitoring after submission.

```sh
python3 -B -m unittest discover -s experiments/streaming-resident-memory -p test_controller.py
python3 -B experiments/streaming-resident-memory/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-resident-memory/slurm-%j.log experiments/streaming-resident-memory/run.sbatch resident-01 --revision <full-commit>
python3 -B experiments/streaming-resident-memory/analyze.py
```

Keep results/profiles under `runs/resident-01`, log `slurm-<job>.log` and reusable
local data under `.cache/liftrs/streaming-resident-memory/resident-01`. The exact
cache path, checksums, revision, commands and machine observations are written by
the runner. Large cache remains outside Git; regenerate with the pinned command.
After a completion notice, independently inspect receipt/source/plugin/cache seals,
all numerical/inverse checks, limits, I/O controls and saved command results before
calling this a pass or fitting costs. No full-size extrapolation from capacity alone.


## Submitted95050

[Receipt](submission.json), literal source
`bd16455686c1bad3d58ec400d21eb9d91c5d4c35`,1365 immutable build inputs checked.
Ordinary tests,controller and historical verifier controls,selector separation,
shell syntax,local documentation targets,source/tool/fresh-path/free-space checks
and exact scheduler preflight passed. Job95050 results: `runs/resident-01/`;
log: `slurm-95050.log`; cache: `.cache/liftrs/streaming-resident-memory/resident-01/`.
Same bounded allocation; no larger/full job submitted. Numerical/race/complete
CPU/GPU timing results are pending completion. Authorized notifier registered
outside Git; no agent monitoring. The next dependent step is independent evidence
review and cost-curve interpretation, then lifetime/pooling and selector work.


## Verified result95050

[Raw results](runs/resident-01/results.json), [independent analysis](runs/resident-01/analysis.json),
[cases](runs/resident-01/cases.json), [profile](runs/resident-01/profile.log),
[scheduler log](slurm-95050.log). All1365 source hashes match immutable
`bd16455686c1bad3d58ec400d21eb9d91c5d4c35`;plugin and8 cache payload hashes
(168 MiB),16 CPU/GPU forward/inverse checks,exact I/O/callback/transfer controls
and focused ordinary cache/read-ahead race checks passed. Eight commands zero,
no guard events. Controller147.192 s; numerical49.351 s, sampled numerical peak
RSS404.914 MiB includes references/runtime and is not per-case client RSS. Race
command17.757 s. Reusable cache and CPU profile retained. No repeated full readback.

| Extra resident RAM | Principal file buffers | CPU mean complete transform | GPU-assisted mean complete transform | Backing read+write requests per transform |
|---|---:|---:|---:|---:|
|0 MiB|48 MiB|3.591976 s|1.098644 s|574.727 MiB|
|5 MiB|53 MiB|3.474967 s (3.26% lower)|1.039287 s (5.40% lower)|461.013 MiB|
|10 MiB|58 MiB|3.387354 s (5.70% lower)|0.994254 s (9.50% lower)|329.812 MiB|
|20 MiB|68 MiB|3.355023 s (6.60% lower)|0.932107 s (15.16% lower)|40 MiB|

Means pool one forward and one inverse,profiled fixed-order warm HPC NFS.
Complete time includes load/dirty flush/fsync. Owned GPU is unchanged19.069 MiB,
zero on CPU,context extra. Logical I/O/callback work/GPU traffic is identical.
Full retention cuts backing requests93.04%,to one20-MiB read plus one20-MiB
write;this is not93% faster encoding or measured physical disk traffic. CPU
rows/columns remain near1 s each despite the saved requests: extra serialized
RAM does not remove arithmetic,packing or field conversion. No universal monotonic
speedup or full-database extrapolation follows from four screening points.

Continue with [larger two-width component calibration](../streaming-resident-width/report.md)
and feasible retention enumeration through the same complete-client planner.
No automatic fastest selection or default promotion. Wider lifetime/native-RAM
storage and CPU arithmetic remain routes to investigate after the cost breakdown.
