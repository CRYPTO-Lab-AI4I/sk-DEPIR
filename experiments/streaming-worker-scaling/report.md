# CPU worker scaling within client RAM limits

STREAM-136,December21,2026. **Submitted97677 after user admission;results pending.**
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
