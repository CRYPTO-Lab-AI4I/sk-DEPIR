# Reused vector packing scratch

STREAM-091, December16,2026. **95616 passed CPU/GPU integration and allocation/race/integrity checks.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller tests](test_controller.py),
[shared packing helper](../../encoding/liftrs-shared/distributed_vectors.go),
[file batches](../../encoding/liftrs-shared/streaming_vector_reads.go),
[ordinary allocation/layout/tail/error tests](../../encoding/liftrs-shared/streaming_vector_scratch_test.go),
[CPU/GPU coefficient and independent prefix fixture](../../encoding/liftrs-shared/streaming_workspace_cuda_test.go).
Source revision/commands/environment and result locations are pinned by the
submission/worker records. Reuses the [verified95611 fixture](../streaming-borrowed-tiles/report.md#verified-result95611)
and retained genuine s10 code/input/independent canonical oracle from95580.

## Change and ownership

The file vector executor now allocates its existing interleaving tile once per
vector stage, reusing it for every storage batch. The shared scratch-aware helper
keeps the existing arithmetic and scalar/native layout callbacks; the old wrapper
supplies nil scratch and preserves allocation-per-call behavior for other callers.
Supplied scratch must be disjoint from data. The active prefix is fully overwritten
before use, including a short final batch. Callbacks complete synchronously and
cannot retain either buffer. Backend/layout errors propagate as before.

Read-ahead's background reader uses separate byte/word staging. Only the main
thread uses packing scratch; joins and error paths remain unchanged. Borrowed
native cached tiles remain owned through synchronous callback completion. No extra
parallel worker, asynchronous lifetime, numerical representation or encoder path.

Peak principal buffers, vector batch capacity, cache coverage, field packing,
logical/private I/O, file/device sizes and CPU workers stay unchanged. Scratch
remains allocated for the stage rather than being repeatedly allocated/cleared for
storage batches. This reduces allocation churn, not the admitted peak RAM or disk
requirement. No new public mode/flag: there is no material memory–time trade-off.
Keep copy/borrow, serialized/native and transform/pipeline alternatives unchanged.
Actual speedup remains unmeasured; allocation reduction is not an ETA.

## Checks and component measurement

Ordinary32/64-bit tests establish identical data for allocating/reused scratch,
scalar/layout callbacks, nonzero vector coordinates, short tails, insufficient
scratch before mutation and callback errors. An isolated16-call check measures
**16 transient packing allocations versus0 with supplied scratch** for each word
width. This is measured allocation count, not a native/GPU timing. Existing vector
batch-limit/read-ahead/ownership tests and distributed matrix-vector/layout tests
pass. Main/library README and streaming API/scaling documentation describe the
new lifetime and avoid a full-size performance claim.

The native worker reuses95611's eight **coefficient-stage** samples: CPU-only and
GPU-assisted, partial1-MiB/full4-MiB native cache, explicit copy/borrow settings.
The purpose is shared integration correctness, resource/I/O controls and profiling;
not a full-client encoding at every memory point. Timers include preparation,
five FFTs, products, promotion, final flush and fsync. Backend setup is separate;
canonical output oracle verification and retained coefficient copies are outside.
Both backends must match independent coefficient/canonical hashes; s4/s18 prefix
convolution, ordinary checks and joined reader/borrowed writer race checks run.
Each completed sample and profile remains saved before later phases.

The analyzer binds the prior95611 record by SHA256 and checks identical plans,
hashes, device allocations and logical/private I/O. It labels timing differences
**cross-job profiled screening**, not isolated causal speedup or statistical bounds.
Same four CPU workers/H200/software; shared storage and load can differ. The
ordinary allocation assertion provides direct evidence for the intended mechanism.
No new full-size result, s18 ETA, memory-dependent curve or default promotion.

## Budget, preflight and reproduction

Unchanged HPC admission: one node/one H200/four CPU cores/16 GiB requested RAM,
12 GiB process RSS guard/8 GiB Go soft cap/512 MiB owned GPU cap (context extra),
2 GiB new retained cache/4 GiB scratch,600-second numerical test plus15-second
shutdown,1200-second controller/1800-second scheduler, no requeue.
Go1.27.3/GCC14.2.0/CUDA12.9.1(sm90). Prior95611 controller took143.247 seconds;
this same-sized suite is estimated at3–8 minutes overall, not a bound. No discovery
or expensive preprocessing/reference generation. Retain source/data/outputs outside
Git; commit small evidence after verification. Counted native phases, periodic
resource observations, automatic guards and notification handoff stay active.

CUDA-free focused library/CLI checks passed0.079/0.015 s. Additional distributed
matrix-vector/transpose/scratch checks passed0.015 s, confirming16→0 allocations
on both widths. Two controller checks passed. Before submission check frozen
source paths, input seals, tools, fresh cache/output paths, free space, wrapper
syntax and exact scheduler request. Native compilation and CPU/GPU numerical/
race/integration timings run inside the admitted allocation. No agent polling.

```sh
python3 -B -m unittest discover -s experiments/streaming-vector-scratch -p test_controller.py
python3 -B experiments/streaming-vector-scratch/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-vector-scratch/slurm-%j.log experiments/streaming-vector-scratch/run.sbatch scratch-01 --revision <full-commit>
python3 -B experiments/streaming-vector-scratch/analyze.py
```

Expected results `runs/scratch-01/`; log `slurm-<job>.log`; retained cache
`.cache/liftrs/streaming-vector-scratch/scratch-01/`. Verify source/library/reference/
payload seals and saved checks after completion notice, then continue streamed
source/sink composition using bounded/fault-injected I/O fixtures. Separate
random-access private work from transport; do not claim remote integration yet.


## Submitted95616

[Receipt](submission.json) pins literal source
`be6ad78a7ae7be91e3f8cd50b97b74eb3c8bae32`;1405 frozen build inputs checked.
Tools, independent input seals, source paths, fresh namespaces, free space,
local tests, shell syntax and exact scheduler preflight passed. Unchanged admitted
budget above; no full-client/full-size benchmark. Results `runs/scratch-01/`; log
`slurm-95616.log`; cache `.cache/liftrs/streaming-vector-scratch/scratch-01/`.
Notifier registered outside Git; no post-submission agent monitoring or result
inspection. Terminal notice resumes saved-evidence verification and streamed
source/sink work. Keep cross-job timing and allocation-count claims distinct.


## Verified result95616

[Raw results](runs/scratch-01/results.json), [cases](runs/scratch-01/cases.json),
[analysis](runs/scratch-01/analysis.json), [profile](runs/scratch-01/profile.log),
[Slurm log](slurm-95616.log). All worker commands passed without resource guards;
1405 frozen inputs, library/prior-reference/payload seals verified. Independent
coefficient/canonical hashes, s4/s18 prefix arithmetic,32/64-bit16→0 packing
allocation checks and read-ahead/borrowed writer race checks passed. Controller
runtime143.162 seconds;40,615,783 retained payload bytes.

Cross-job comparison initially rejected differing run-local `CUDAPath` strings.
The analyzer now normalizes only that pathname; each job's library remains sealed
and other options/plans must still match. Added a regression proving worker/resource
changes are not normalized. No worker rerun was needed; three controller tests pass.

HPC/four CPU workers/one H200 for GPU-assisted samples, s10 coefficient-stage times:

| Native cache/access | Prior CPU | Current CPU | Prior GPU | Current GPU |
|---|---:|---:|---:|---:|
|Partial1 MiB/copy|3.965 s|4.000 s|2.787 s|2.762 s|
|Partial1 MiB/borrow|4.001 s|4.290 s|2.981 s|3.265 s|
|Full4 MiB/copy|1.227 s|1.206 s|0.1900 s|0.1907 s|
|Full4 MiB/borrow|1.211 s|1.207 s|0.1890 s|0.2191 s|

Plans (except sealed plugin location), output hashes, device allocations and
logical/private I/O matched. Timings are mixed cross-job screening, not an isolated
causal estimate. The allocation reduction is established; a general runtime gain
is not. No new full-size result or ETA, and no borrowing promotion. Continue the
[verified transport boundary](../streaming-range-client/report.md) using the same
numerical schedule, preserving faster fitting alternatives and bounded budgets.
