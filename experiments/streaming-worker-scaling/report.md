# CPU worker scaling within client RAM limits

STREAM-136,December21,2026. **97677 passed coefficient and actual-width CPU/GPU proofs.**
[Runner](run.py),[scheduler wrapper](run.sbatch),[analyzer](analyze.py),
[proof/admission regression](test_controller.py),
[combined numerical profile](../../encoding/liftrs-shared/streaming_worker_scaling_profile_test.go).
Source revision/commands/resource preflight are saved below before admission.

## Decision and implementation

97538 resolves partial native RAM without promotion. The next useful question is
whether more CPU workers materially improve runtime at modest RAM. Existing1/2/4
worker measurements show substantial CPU computation gains but cannot price8/16
workers;synthetic geometry alone cannot establish real s18 vector scaling.
One combined suite covers both gaps instead of full encoding or separate jobs.

Only test/experiment configuration changes:production kernels,client API and
numerical options already support larger worker counts. Existing profiles keep
four workers by default. Explicit8/16-worker profiles require
`SLURM_CPUS_PER_TASK` at least that large;metadata tests verify rejection outside
that allocation without executing larger native teams locally. Ordinary builds
and CUDA-optional client behavior are unchanged.

One build,one numerical process,4/8/16 native workers within a fixed16-core
allocation. Go GOMAXPROCS stays4 as in existing probes;this measures the native
worker option,not a one-for-one complete-client core allocation curve.
All use clmul arithmetic;coefficient phases also use union Taylor reads and native
private-field conversion. Both CPU-only and GPU-assisted cases are included.

- 24 complete bounded coefficient samples:real s17/s18 fields,2^22 full/2^21 prefix
 domains,zero and serialized30%/16% cache. Timers include preparation,five FFTs,
 products,promotion,final flush/fsync;setup/oracle separate. Reuse dense P/message,
 sparse generator and the independent resident/Go-product reference. This is a
 synthetic component,not a valid full preprocessing artifact.
- 24 actual-width vector cases,each CPU/GPU forward/inverse (96 callbacks):s17/s18
 row/column lengths,64-MiB batches,first/end affine origins. Independent Go Horner
 spots,full cross-backend/worker hashes and inverses check output. These clocks
 contain callbacks only,not layout,private storage,upload or full encoding.

Coefficient/vector evidence is verified separately before source/plugin/payload
seals. Same logical I/O,cache capacities and owned device bytes must hold across
worker counts. Do not copy complete warm-NFS coefficient ratios into local storage
models or infer a whole-client speedup from callback speed alone. Runtime selection
continues using existing offered prices until this evidence is verified and any
new transfer assumptions are explicit. No API/default or worker-price promotion.

## Concrete resource request

**User admitted the increase from4 to16 CPU cores on December21,2026.**
Other bounded-client limits stay unchanged:one H200,16 GiB requested host RAM,
12 GiB RSS guard,8 GiB Go soft cap,512 MiB owned device cap (driver/context extra),
2 GiB new retained cache,4 GiB scratch,1200-second controller,600-second numerical
cutoff and30-minute Slurm limit,no requeue. No node count increase.

Six retained input/oracle fixtures total422.4 MiB;24 in-place coefficient files
add480 MiB,for **902.4 MiB numerical payload**. Vector64-MiB data uses deterministic
seeds and complete hashes rather than duplicate large files. Binaries/profile/
metadata remain below2 GiB. Largest retained coefficient cache is6 MiB;the largest vector's three
arrays total192 MiB. Two backend owners retain more CPU scratch at higher worker
counts (up to128 MiB combined at16 workers);this is additional host memory,not a
claimed RAM saving. Existing actual-width owned-device evidence is198.138 MiB,
below512 MiB. Actual RSS/resources remain measured by the controller.

Prior97087 four-worker coefficient command took92.9 seconds including setup/checks;
three such groups suggest about279 seconds before higher-worker gains. The prior
actual-width selected32 vector calls total28.9 timed seconds;three groups add about
87 seconds plus hashes/oracles/setup. Expected total **6–10 minutes after allocation**,
with numerical work expected below600 seconds and overall guard1200 seconds.
These are estimates,not bounds;completed samples/profiles persist if later work fails.
The30-minute scheduler cutoff is unchanged. At its cutoff the allocation uses at
most0.5 GPU-hours and8 CPU-core-hours;typical use should be substantially less.

## Preflight and reproduction

```sh
python3 -B -m unittest discover -s experiments/streaming-worker-scaling -p test_controller.py
python3 -B experiments/streaming-worker-scaling/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
# Submit only after the16-core request is admitted:
sbatch --parsable --output=experiments/streaming-worker-scaling/slurm-%j.log \
 experiments/streaming-worker-scaling/run.sbatch scaling-01 --revision <full-commit>
python3 -B experiments/streaming-worker-scaling/analyze.py
```

Expected results:`runs/scaling-01/`;cache:`.cache/liftrs/streaming-worker-scaling/scaling-01/`.
The shared guarded runner checks tools/source/path/fresh namespaces on the assigned
node,records timestamped phase/vector progress and retains profiles and payloads.
Source-freeze and scheduler-only preflight preceded CPU admission and allocated
no GPUs/cores. User admission is now recorded by the submission receipt below.
Completion notifier is registered outside Git;no agent polling is authorized.

Local checks:one proof/tamper/admission regression and two backwards-compatible
vector-phase verifier checks pass. Larger-worker admission parser plus existing
four-worker tiny CPU vector/coefficient references pass2.026 seconds. No8/16-worker
native computation or actual GPU numerical work ran locally. Initial metadata
checks caught a helper-edit syntax error and an outdated fixture schema;both were
fixed before frozen/scheduler preflight. Existing defaults preserve older results.


## Pre-admission readiness

[Local checks](local-preflight.json),[frozen-source and scheduler-only preflight](submission-preflight.json).
Pinned source `63a0f13861f06e2e6380f6bc35ae29c8e9c7d78b`;1626 source inputs and
required fixture/script paths verified. Target result/cache namespaces are fresh;
GCC/G++/NVCC/Slurm paths and free storage checked. `sbatch --test-only` accepted the
request and allocated nothing. Final worker-bound parser check passes0.004 seconds.
At this pre-admission checkpoint,no8/16-worker numerical computation or job
submission had occurred. The later user admission/submission is recorded below.


## Submitted97677

[Receipt](submission.json) records user admission of16 CPU cores,with all other
limits unchanged. Producing source `63a0f13861f06e2e6380f6bc35ae29c8e9c7d78b`.
Previously verified1626 frozen inputs and paths remain pinned;live code/wrapper
match that revision. Fresh result/cache namespaces and required tools rechecked
before the exact prepared command was submitted. No redundant numerical reruns.

Results:`runs/scaling-01/`;log:`slurm-97677.log`;
cache:`.cache/liftrs/streaming-worker-scaling/scaling-01/`.
Expected6–10 minutes after allocation;30-minute scheduler cutoff. Completion
notifier registered outside Git. No scheduler state,live logs,results or other
jobs inspected after submission. Await completion notice before verification and
worker-price decisions. Submission is not evidence that the experiment passed.


## Verified result97677

[Receipt](submission.json),[results](runs/scaling-01/results.json),
[verified analysis](runs/scaling-01/analysis.json),[24 coefficient cases](runs/scaling-01/cases.json),
[24 actual-width cases/96 callbacks](runs/scaling-01/vectors/cases.json),
[phase-response publication](publish.py),[published responses](runs/scaling-01/worker-response.json),
[CPU profile](runs/scaling-01/profile.log),[Slurm log](slurm-97677.log).
1626 pinned source inputs,library and72 retained payloads passed seals. All commands
exited0 with no guard events. Independent coefficient/Horner/inverse/cross-worker/
CPU-GPU hashes,logical I/O,cache and device ledgers passed. Controller404.685 seconds
(6 min45 s);numerical command314.63 seconds. HPC Xeon6710E,16 allocated CPU cores,
one H200,16 GiB requested RAM;GOMAXPROCS4. Maximum sampled numerical RSS732.57 MiB,
owned GPU198.138 MiB (context extra);902.4 MiB numerical payload retained outside Git.

Complete bounded coefficient timings include final flush/fsync;setup/oracles are
outside these clocks. They are not full encoding or actual whole-domain FFTs.

| Field / backend / cache |4 workers |8 workers |16 workers |
|---|---|---|---|
|s17 / CPU / 0% |11.973 seconds |11.749 seconds |11.361 seconds |
|s17 / CPU / 30% |10.440 seconds |10.132 seconds |9.010 seconds |
|s17 / GPU-assisted / 0% |9.522 seconds |10.768 seconds |9.521 seconds |
|s17 / GPU-assisted / 30% |6.590 seconds |5.901 seconds |5.964 seconds |
|s18 / CPU / 0% |12.602 seconds |11.092 seconds |11.210 seconds |
|s18 / CPU / 16% |11.776 seconds |10.502 seconds |10.515 seconds |
|s18 / GPU-assisted / 0% |9.411 seconds |9.510 seconds |9.645 seconds |
|s18 / GPU-assisted / 16% |7.969 seconds |8.030 seconds |7.084 seconds |

Actual-width vector callback totals below sum rows/columns,first/end origins and
both directions per field/backend (16 callbacks). Private I/O/layout/fsync/setup
are outside these callback-only clocks;they cannot establish whole-client gain.

| Field / backend |4 workers |8 workers |16 workers |
|---|---|---|---|
|s17 / CPU |11.781 seconds |5.851 seconds |3.377 seconds |
|s17 / GPU-assisted |0.324 seconds |0.325 seconds |0.323 seconds |
|s18 / CPU |13.410 seconds |6.743 seconds |3.934 seconds |
|s18 / GPU-assisted |0.340 seconds |0.339 seconds |0.341 seconds |

CPU vector callbacks improve about2x at8 workers and3.45x at16 overall. Taylor
phase totals improve only9–10% at8 workers and11–12% at16. Fixed-order samples,
warm NFS and unchanged transpose/storage variation limit complete coefficient
benefit;16 workers are not always the fastest complete sample. Do not rank whole
client configurations by copying those total ratios. Additional worker counts
also need their existing extra scratch and thread/runtime headroom admitted.

GPU callbacks remain essentially flat across worker counts. Retain four GPU host
workers;do not credit storage-time fluctuations as GPU compute improvement. For
CPU selection,offer4/8/16 within the caller's compute cap with explicit phase-only
transfer assumptions,retaining smaller counts and four-worker price controls.
No API default or full s18 runtime is promoted. The next implementation composes
these responses with existing row/column native floors and residual Taylor costs,
without new numerical benchmarks or storage/output/transport gains.
