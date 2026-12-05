# First full distributed s18 preprocessing trial

SCALING-197; completed review SCALING-203. **Full s18 preprocessing passed job
85695, completing December 5 at 02:08 CET.** This recovery reused completed
discovery from node-interrupted 84805, rebuilt roots and completed generation,
verification and publication. See [verified results](#verified-full-s18-result85695-scaling-203).
[Budget](budget.json), [runner](run.py), [Slurm entry](run.sbatch),
[each-node preflight](node.sh), [no-GPU checks](test_plan.py), [check result](checks.json).
This runs the existing shared server command, not another arithmetic implementation.
CPU and optional GPU client encoding are unchanged.

## Why eight nodes for sixteen GPUs

[Retained s17 ownership82200](../distributed-fullsize-plan/runs/owners-01/analysis.json)
verified3,876,566,203 support indices in143.040 seconds, with14.785 MiB peak RSS.
For16 workers, the largest list has482,718,852 indices, **1.992 times the average**.
It occupies3.597 GiB as raw indices;32 workers have a2.261-times maximum/average
ratio. These are s17 measurements, not s18 bounds.

The s18 setup below admits **4,294,967,295 roots per worker**, leaving the extra
polynomial coefficient within the4,294,967,296-word shard cap. This is over four
uniform-average lists and over twice the largest list projected by scaling the
s17 counts by K18/K17 (about2.030 billion). That projection is not a proof.
Actual counts and rounded hierarchy domains are checked before root GPU work.
Discovery is sealed before root admission; if the unexpected distribution exceeds
this cap, the completed archive survives for an explicitly redesigned retry.

With worst admitted append capacities, discovery has at most about **176.516 GiB
of named host arrays per worker**, including scratch: grid, bitmap, good-list
capacity, raw indices, routed-root capacity and bounded result tiles. Reserve
**192 GiB/worker** separately for native/MPI/CUDA context, Go runtime/allocator/GC
and prior allocations. Named plus reserve is below **368.516 GiB/worker**, leaving
another31.484 GiB before the **400 GiB RSS guard**. This is a source-derived
inventory with an explicit allowance, not a measured peak bound.

Four such workers cannot safely share a906.8 GiB configured-memory node. Use
**two workers/two H200s per node across eight nodes**. Two RSS caps total800 GiB;
request864 GiB/node, leaving64 GiB of allocation headroom. A no-GPU each-node
preflight also checks832 GiB actually available before work, node-local scratch,
shared binary/library/config/output paths, dynamic linkage and command policy.
The allocation has64 active CPU cores total,4 per worker. This avoids a memory
strategy that would silently trade runtime for fewer nodes. Eight-node network
performance is unmeasured; more nodes can increase communication costs.

GPU principal arrays are **96 GiB/card**, with a **112 GiB owned-device cap**,
plus physical H200 capacity outside that cap for driver/context headroom. Local
root domains and every rounded subgroup shard fit the same word cap when all
admitted leaf counts fit: subgroup count is at most(group size × shard cap),
whose power-of-two ceiling is no larger than that product. Lazy local executors
are closed before shared full-domain sessions; no duplicate full executor is
intentionally retained. Full-size allocations remain unmeasured.

## Selected modes and costs

- **Resident GPU arithmetic**, existing prefix-input Newton:64 GiB/worker in
  base host arrays. No dense root clone or extra transforms; prefix inputs avoid
  uploading known zero padding. No fullsize speedup estimate is claimed.
- **Resident host spectrum**: the faster validated default is retained because
  its extra32 GiB/worker fits. Its named final-phase inventory is about80 GiB,
  below the worst discovery inventory. The streamed spectrum alternative saved
  that32 GiB but was3.545% slower in one matched small-case sample; its fullsize
  penalty is unknown, so it is not selected here.
- **Explicit streamed discovery results/archive**: resident archive allowance
  would add about243 GiB/worker under the current conservative inventory and
  exceed the400 GiB RSS policy. Streamed mode downloads bounded tiles instead;
  fullsize runtime/overlap penalty is unknown. Total canonical output is unchanged.
- **Summary proof diagnostics** retain runtime descriptor/payload checks, ordered
  summary digests and full identity verification; raw proof rows are omitted.
  Summary versus trace has already been checked on bounded cases; independent
  full raw-transcript replay is not claimed for this full-size shape.

No library default changes. These are explicit job configuration values, not
automatic fallbacks based on s or backend.

## Storage, logging and recovery

Request a **2 TiB logical output/checkpoint cap**, **2.25 TiB total new retained
cap** including binaries/logs/profiles, **8 GiB head-node scratch**, and768 GiB
maximum individual payload file. Require2.5 TiB initially free and keep128 GiB
free. Model: about1.37 TiB physical /1.49 TiB logical for canonical code, generator,
support and all compact prefixes (support/archive names are hardlinks). Storage
is shared; no complete grid or support is exchanged through files between ranks.
All useful caches and profiles remain outside Git, with manifests/results in Git.

The job writes final payload hashes and full polynomial identity evidence, then
independently streams each final payload once to reconcile its hash/size with the
publication manifest. This is about **889 GiB of extra read I/O**, no retained
payload copy. It is included in controller time and logged as a separate phase.
The source archive scan's roughly207 MiB/s inclusive read/hash/count rate suggests
about73 minutes for that read volume, but is not a filesystem bandwidth guarantee.
Checkpoint writes and fsyncs are included in preprocessing, not excluded costs.

Saved progress includes native transform/pass/tile identifiers and completed/total
work, timestamps and resource observations. Controller observations are labeled as
such, not forward progress. CPU profiles are mandatory per rank and preserved.
Successful discovery, root and Newton-prefix commits survive later failure; root
subtrees and partial sampling are not restartable. No claim of failed-node recovery
or automatic resharding. A new resume invocation must bind verified source metadata
and use a fresh output namespace; this first-trial runner starts cold only.

## Deadlines and uncertainty

The live gpuq partition limit was checked on2026-11-23: **100 hours**. Sixteen
eligible H200 node types are configured with4 cards and928610 MiB RAM each; capacity
is not current availability or guaranteed account/QoS admission. gnode03 remains
excluded. No other jobs were queried.

Use **94-hour worker /99-hour controller /100-hour scheduler** cutoffs. This is
five hours after the worker cutoff for verification/flush, plus scheduler margin;
these cutoffs are not a runtime estimate. The prior single-node s17 resident
preprocessing measured about10 hours, dominated by an8.57-hour root product; s18
has4 times the grid and a new distributed execution schedule, so extrapolating
that time by GPU count is unreliable. Full-size runtime and network throughput are
**unknown**; allow several days and use logged completed-work counters for an ETA
once meaningful progress is available. Do not promise completion within100 hours.
Completed durable stages are retained if a cutoff or guard is reached.

## Preflight and validation boundary

Before full arrays, the same allocation runs **one genuine s8 cold case on all
16 workers/eight nodes**, using only32 MiB GPU/worker and1 GiB RSS/worker. Internal
full identity and independent saved native canonical hashes must match. This
checks actual rank/node mapping,16-worker collectives, publication and profiles
inside the admitted full allocation; no separate calibration queue round trip.

The prepared policy/configs passed the actual retained MPI command's no-GPU
`--check-config` for s8 and s18. Six unsafe-budget cases were rejected, shell syntax
passed and unadmitted launch is rejected before directories/allocation work.
No live GPU, MPI or fullsize allocation was tested locally; topology preflight
remains inside the proposed job. Source is frozen from the submitted Git revision
using the existing bounded source-snapshot helper; every build-input hash is saved.

```sh
module load gcc/14.2.0 openmpi/gcc/64/4.1.8 cuda12.9/toolkit/12.9.1
python3 -B experiments/distributed-s18-full-preprocessing/test_plan.py
python3 -B experiments/distributed-s18-full-preprocessing/run.py --check
# Only after explicit agreement: record admitted=true in budget.json and commit.
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/distributed-s18-full-preprocessing/slurm-%j.log \
 experiments/distributed-s18-full-preprocessing/run.sbatch full-01
```

Expected results: `runs/full-01/`; reusable data/profiles linked from metadata under
`.cache/liftrs/distributed-s18-full-preprocessing/full-01/`. No job submitted.
AGENTS.md resource agreement was obtained2026-12-01 for these exact nodes, GPUs,
CPU, host/device RAM, storage and deadline ceilings. No further resource increase
is authorized by capacity estimates alone.

### Prepared-source checkpoint

Prepared implementation **ff99e37**. [Frozen-source path check](source-checks.json)
selected959 build inputs and verified the command, rank/node wrappers, native s8
reference and CUDA translation units against the committed tree. No MPI/GPU was
initialized for this check. Resource agreement is pending; admitted=false and
no fulljob submitted. Partition capacity was queried without inspecting jobs.

## Admission2026-12-01 (SCALING-198)

User authorized launch after confirming quota/readiness. Live H200 QoS now has
120000GPU-minutes=2000GPU-hours,zero reported usage;16cards×100h maximum1600GPU-hours
fits with400GPU-hours spare. Shared filesystem free space12805.2GiB exceeds the
2560GiB initial requirement; this is filesystem capacity, not a separately reported
user disk quota (quota returned no entry). Prepared implementation is unchanged.
Budget admitted=true, all numerical ceilings unchanged. Denied-budget regression
now uses an isolated fixture so recording real admission cannot disable its check.
Current status supersedes the earlier prepared-source checkpoint's pending status.

## Submission84718

[Receipt](submission.json). Submitted from **112783b**, approved budget unchanged.
Results `runs/full-01/`; Slurm log `slurm-84718.log`; reusable outputs/cache
`.cache/liftrs/distributed-s18-full-preprocessing/full-01/`. Source revision and
build-input hashes are also saved by the job. Receipt/config/source plus actual
rank/node/resource/native preflight evidence must be verified after terminal notice.
No success claimed from submission. Completion notification registered locally;
no agent polling or result inspection after submission. Full runtime remains
unmeasured; earlier24–48h planning range is rough, not an observed latency.

## Verified partial outcome84718 and correction (SCALING-199)

[Analysis script](analyze.py), [saved review](runs/full-01/analysis.json),
[accounting](runs/full-01/accounting.json), [raw controller result](runs/full-01/results.json),
[original receipt](submission-full-01.json). Producing revisionb26d5bb; all959
frozen-source hashes reconcile with Git. Job state remainsFAILED1:0; partial
passes are not an overall pass.

| Phase | Result | Runtime /memory |
|---|---|---|
| Build and each-node preflight | Passed on all8nodes | CUDA build20.071s; command build21.481s; node preflight0.968s |
| Genuine s8 on16workers/eight nodes | Passed; full identity and independent native canonical hashes match | Launcher8.218seconds; all16 CPU profiles saved |
| Fulls18 local good enumeration | Completed all68,719,476,736 positions across16workers | Included in408.590-second failed launcher; maximum logged enumeration RSS39.033GiB/worker |
| GPU discovery/root/generator/publication | Not reached | No large GPU-session allocation or completed s18 checkpoint |
| Controller/allocation | Failed | Controller470.526s; Slurm471s, about2.093GPU-hours by elapsed×16; minute-rounded QoS usage2.083GPU-hours |

Every worker crashed while dereferencing the nil result of the ordinary
`newPreparationProducts`, whose deliberate limit is s17. The server had admitted
s18 but reused that narrower constructor. The small s8 topology preflight could
not catch this field-boundary defect. This was an avoidable software omission,
not an RSS/device guard, quota exhaustion or a two-day numerical run.

The shared server now uses an explicitly bounded18-degree field/table helper,
checked **before enumeration**. Header polynomial binding is checked afterward;
CPU/client lookup policy stays at17. The exact server helper is exercised at
s8/s17/s18 with table extents and independent table-free arithmetic checks, and
rejects unsupported degrees. This CPU-only regression also runs inside the
allocation before numerical work. [Regression](../../encoding/liftrs-shared/distributed_discovery_runtime_test.go).
No alternate discovery or numerical algorithm is introduced.

Enumeration emitted65,536 progress rows/worker (one per65536-position block),
about250.096MiB of stdout across16workers. That is excessive at fullsize. It now emits
start/end and bounded30-second completed-work updates; payload/proof/identity
checks remain. Logging overhead changes, so do not compare this instrumented
failed scan as a latency baseline. Large logs are losslessly compressed using
[archive script](archive_logs.py), with [raw/compressed SHA manifest](runs/full-01/log-archive.json).
Original raw bytes remain at `.cache/liftrs/distributed-s18-full-preprocessing/full-01/raw-evidence/`.
The analyzer reads either representation. All16 s18 CPU profiles are empty after
the fatal signal; preserve them as evidence, not useful profiles. S8 profiles
remain valid. Empty partial publication reservations are retained; no completed
s18 discovery/root/prefix data exists to resume.

Slurm also warned that the node-local source working directory was absent on
remote nodes. S8 succeeded despite its fallback, so this is not the crash cause.
Both launcher steps now explicitly select the shared repository working directory.
The retry pins numerical/build source with `--revision` at submission, while
retaining source hashes and existing cache/profile namespacing.

[Readiness checks](readiness-02/): focused tagged CPU test, race test, corrected
command build and actual s18 no-GPU policy preflight, plus six unsafe-budget and
isolated denied-admission cases all passed. No new GPU experiment or unrelated
suite was run. Existing actual-topology s8/native checks remain inside the retry.
The measured39.033GiB covers enumeration only; it cannot establish a full phase
peak or safe four-node packing. No memory-time strategy or default changes.

Retry full-02 remains **16H200/8nodes/64cores**,864GiB host request/node,
400GiB RSS/worker,192GiB host allowance/worker,112GiB ownedGPU/card; same storage
and94/99/100-hour limits. Remaining H200 quota1997.917GPU-hours still covers the
1600GPU-hour maximum. No resource increase requested or granted. All old caches
and evidence preserved. Submit after committing the corrected source, then yield.

## Corrected retry84805

[Receipt](submission-full-02.json), source and submission **70a6530**, numerical/
build inputs pinned with `--revision`. Results `runs/full-02/`, log
`slurm-84805.log`, cache `.cache/liftrs/distributed-s18-full-preprocessing/full-02/`.
Same approved8nodes/16H200/64cores/host/device/storage/time limits. Exact server
s18 field regression and genuine actual-topology s8/native preflight precede large
arrays. Prior full-01 data preserved. Completion notification registered locally;
no agent monitoring. Submission is not a pass; full peak/runtime and four-node
packing remain unmeasured. Await this job's terminal notice before inspection.

## Bounded MPI diagnostics and checkpoint restart (SCALING-200)

User authorized removing uninformative logging at a safe checkpoint. At a live
inspection full-02 had about61.850GiB native stderr, including a completion record
for each4096-word call split into1024-word chunks. The C loop's timer was scoped
to one call, and its unconditional per-call completion defeated bounded logging.
This was independent of `LIFTRS_CPU_PROGRESS`; disabling CPU profiling/progress
would not disable that C emitter. Full sampling completed in2h15min; live evidence
remains provisional until the stopped/completed allocation is independently reviewed.

[Native time gate](../distributed-root/mpi/progress.h) now emits only30-second
long-call progress and completion when a call itself lasts30seconds. Parent Go
phase/pass/completed-total counters, resource observations, errors, exact MPI count
checks, payload/descriptor validation and ordered proof summaries remain. No
packet-size, MPI staging, algorithm, field or memory policy changed. There is no
new trace mode or dependency. CPU/I/O savings and new fullsize runtime are
unmeasured; earlier70–95h projections included verbose transport logging.

Periodic deletion is not the selected solution: it preserves formatting/write
cost, and unlinking an open log may retain disk use until close. Truncation can
leave the live writer's offset beyond EOF. No active log, checkpoint or profile
is deleted or truncated. Old diagnostics remain available; optional compression
can be considered after writers close, with retention/source records preserved.

[Checkpoint control](stop_at_checkpoint.py) runs as a one-shot step **inside the
existing84805 allocation**, with one overlapping CPU core,128MiB process/step
allowance and **no GPU**; it adds no allocated node, GPU or CPU core. It selects
the next future root/Newton commit, preserving work currently underway. It checks
the run/job/directory identity, source/header/manifest bindings and every payload
extent, syncs the checkpoint directory, then fsyncs an intentional-stop receipt
before calling `scancel` on its own job. Native recovery subsequently verifies
full payload checksums before GPU work. Checksums are corruption checks, not
external authentication. Missing or malformed commits cannot trigger cancellation.
If all generator checkpoints already exist, it leaves the job to finish.

The control logs bounded waiting observations without claiming numerical progress;
there is no model polling or cross-account/job inspection. The existing receipt-
bound completion notifier will report the terminal allocation. A CANCELLED result
with this intent receipt is an operational checkpoint stop, not a numerical pass
or failure. Preserve completed data and best-effort flushed profiles.

### Resume after the intentional stop

Use the exact binding in `runs/full-02/checkpoint-stop.json` for a fresh full-03
namespace. The runner now accepts `--resume-directory`, `--source-sha256` and
`--known-prefix`, selecting existing shared recovery; no duplicate numerical path.
Before fulls18 it runs native C-policy/field tests and genuine s8 cold **and matching
recovery** on the actual16-rank/eight-node topology, checking native canonical
hashes and all per-rank profiles. Root/prefix recovery omits discovery and already
committed root work; discovery-only recovery remains available when explicitly
selected. Recovery adds a support hash read (about121GiB), compact root read
(about61GiB at s18), and optional prefix read. Cost is projected tens of minutes
on the observed storage, not a measured cost-free restart. Existing data are
hardlinked where appropriate; no second retained support payload is intended.

Keep the original cumulative allocated-time ceiling: after84805 terminates,
compute `H=floor(100-elapsed_seconds/3600)` from its accounting record and pass
both `sbatch --time=H:00:00` and runner `--scheduler-hours H`. The runner reduces
worker/controller deadlines toH−6/H−1 hours, preserving verification/shutdown
margin and all resource ceilings. Confirm16H fits remaining quota before submit.
If H<7 or insufficient quota remains, do not submit automatically. Queue delays
are separate from allocated GPU-hours. No additional GPU/time budget is inferred.

Example after terminal notice (substitute the saved binding and remaining H):

```sh
sbatch --parsable --time=H:00:00  --output=experiments/distributed-s18-full-preprocessing/slurm-%j.log  experiments/distributed-s18-full-preprocessing/run.sbatch full-03  --revision COMMITTED_FIX --scheduler-hours H  --resume-directory VERIFIED_DIRECTORY --source-sha256 SOURCE_SHA  --known-prefix SAVED_PREFIX
```

[Readiness03](readiness-03/): native million-call/long-call timing regression,
complete transport unit/race tests, actual CLI discovery/root/prefix policy checks,
shortened-time policy, and immutable native checkpoint gate/rejection tests pass.
A local expected-JSON assertion initially overlooked Go's omitted zero prefix;
the fixture was corrected and all cases pass. No Slurm job failed for that issue.
No extra GPU test was launched; actual matching recovery is tested in the resumed
allocation. Fulls18 throughput/memory and four-node feasibility remain unmeasured.

### Control step84805.3 armed

[Control receipt](checkpoint-control.json), source **22effef**. Initial registration
acknowledges `stage=root`; no completed root checkpoint was present at arming.
Step84805.3 runs within the existing allocation and adds no allocated nodes/GPUs/
cores. It will save `runs/full-02/checkpoint-stop.json`, then cancel84805 at the
committed root boundary. Waiting log `runs/full-02/checkpoint-stop.log`.
The existing allocation completion notifier remains registered. No model polling
or deletion of live logs. If the user revokes the planned restart, stop only
control step84805.3; do not cancel the parent allocation accidentally.
After terminal notice, verify the intent receipt and committed source/root data,
then submit full-03 with pinned22effef-or-later corrected source and only the
remaining original allocated hours. No resumed GPU job is submitted yet.

## Node-interrupted84805; discovery recovery (SCALING-201)

[Partial review](review_full02.py), [analysis](runs/full-02/analysis.json),
[accounting](runs/full-02/accounting.json), [saved source/recovery binding](recovery-full-03.json).
All961 producing70a6530 build-input hashes match Git; s8 native/canonical files
still match. This was **not** the planned root-checkpoint stop: no intent receipt
or root commit exists. The control step was killed by the same node failure.

Slurm reports `Node failure on gnode10`. Its boot time was16:53:14CET on2026-12-01,
followed by original allocationNODE_FAIL at16:54:09CET after16458seconds.
The reboot's cause is **unknown**; only administrators can establish whether it
was maintenance, hardware or another system event. The application's RSS/storage
watchdogs did not report a limit breach. No other jobs were inspected.

Slurm then automatically requeued84805. The replay failed in1second because the
runner correctly refused the existing full-02 output namespace. A default
`sacct -X` hid the original long attempt; **use `sacct --duplicates -j84805`** for
this evidence. Combined recorded allocation seconds16459 imply95 whole hours
remaining from the original100h ceiling. The new job disables automatic requeue
and explicitly rejects `SLURM_RESTART_COUNT>0`; recovery must select a fresh
namespace and verified source. gnode10 is temporarily excluded for the retry,
not declared permanently faulty. gnode03 remains excluded as before.

| Verified partial stage | Result / boundary |
|---|---|
| Actual16-rank/eight-node s8 preflight | Passed6.87seconds; native canonical hashes match |
| Fulls18 sampling | Two samples completed; all16,300,262,095 support indices found |
| Completed discovery | Durable source descriptor and130,402,096,760-byte archive exist; metadata sourceSHA `d1cc45139fffe3ef54ea7f5487f5cbf448d554ea14a066ecf5d9a383c0d178a6` |
| Archive producer SHA256 | `3b7d1280bd96f2eacae7ac8e802e24397fbd3f57bab105c64d8d2e508f22d590`; full archive rehash occurs once in resumed coordinator before numerical GPU work |
| Root | Partly computed, no completed checkpoint; lost partial work must be rebuilt |
| Logged host RSS | Maximum69.856GiB/worker over partial discovery/local-root work; **not full pipeline peak or four-node proof** |
| CPU profiles |14 nonempty; two on rebooted node empty; all preserved |
| Original controller |16459.324seconds (4h34min19.324s); terminated by node failure |

Native per-tile MPI noise was already fixed in22effef. The root stage also exposed
rapid per-kernel GPU `started/completed` messages. The shared CUDA executor now
uses a thread-safe host [event gate](../../encoding/liftrs-cpp/progress.hpp): at
most one ordinary native diagnostic per30s per executor across short calls;
failures and long-call completions remain immediate. High-level phase/count
progress, payload/descriptor/field checks, ordered proofs and final identity are
unchanged. No CUDA kernel/arithmetic or client API change. Ordinary client builds
still require no CUDA/MPI. CPU profiles remain enabled.

[Actual host policy test](native_logging_test.cpp) covers a million fast calls,
long progress/completion, errors and concurrent callers without a GPU. The CUDA
shared library compiles locally; existing transport/field/CLI/recovery tests pass
([readiness04](readiness-04/)). Matching s8 cached-discovery recovery and native
canonical checks run inside the admitted allocation before full-sized recovery.
No extra GPU calibration job was submitted.

The closed65.234GiB native diagnostic files are retained unchanged under
`.cache/liftrs/distributed-s18-full-preprocessing/full-02/raw-evidence/`.
[Retention script](retain_stderr.py), [durable paths/sizes and excerpt hashes](runs/full-02/native-stderr.json).
Original stderr paths now contain small references; head/tail excerpts are tracked.
No extra whole-log hash pass was added for diagnostic-only files; byte-preserving
moves avoid reading65GiB merely to retain it. Checkpoints, payloads and profiles
were not deleted or overwritten. Full archive integrity is separately verified by
native recovery. This is post-termination retention, not deletion under a writer.

### Prepared full-03 recovery policy

Use existing `known_prefix=0` completed-discovery recovery, source bound above;
skip good enumeration, random sampling and their GPU transforms. Old root work
was not durable and cannot be reused. Same16H200/8nodes/64cores,864GiB host request
per node,400GiB RSS/worker,192GiB native/runtime allowance and112GiB ownedGPU/card;
no denser packing or slower memory mode. Same storage caps, old data retained.

**95h scheduler /94h controller /89h worker**, passed via both sbatch time override
and runner `--scheduler-hours95`. Original16459seconds plus95h remains below100h
allocated time (queue delays separate). At inspection1920.3H200GPU-hours remained;
new maximum1520GPU-hours fits. No extra quota/time/resource admission inferred.
New quieter-logging runtime remains unknown; prior70–95h projections included
verbose logging. Fulls18 preprocessing/encoding remain unvalidated.

## Discovery recovery85695 submitted

[Immutable receipt](submission-full-03.json), source/submission **5b4a403**.
Results `runs/full-03/`; Slurm log `slurm-85695.log`; reusable outputs/cache
`.cache/liftrs/distributed-s18-full-preprocessing/full-03/`. Explicitly resumes
full-02 sourceSHA above with known_prefix0, so no repeated discovery sampling.
Root partial work must be rebuilt. Native coordinator verifies the complete
archive checksum/ranges/order/ownership before numerical GPU work; s8cold and
matching recovery/native preflight run first. Quiet MPI/GPU policies are tested.

Same8nodes/16H200/64cores/host/device/storage limits; **95h scheduler/94h controller/
89h worker**, within remaining original allocated time. No automatic requeue;
gnode10 temporarily excluded. No new resource approval needed or inferred.
Submission is not success. Existing local completion notification registered;
no agent monitoring after submission. Preserve old caches/profiles/diagnostics.


## Progress snapshot 2026-12-04 (SCALING-202)

[Snapshot JSON](progress-2026-12-04.json), [review script](progress_snapshot.py),
[actual runner](run.py), [submission receipt](submission-full-03.json).
Producing revision: **5b4a403**. HPC resources remain 16 H200 GPUs / 8 nodes /
64 CPU cores, 864 GiB requested host RAM per node, 400 GiB RSS guard per worker
and 112 GiB owned GPU cap per card. No allocation or numerical code was changed.

One user-requested scheduler check at **2026-12-04 11:06 CET** found RUNNING,
zero restarts, **65 h 39 min 36 s elapsed**. Historical rank-0 events through
236300 seconds show the root commit at 17.1704 rank-hours and **29 of 36 Newton
refinement commits**, through prefix 536870912; round 30 was underway.
The seven latest completed rounds took **99.24–102.98 minutes** (median 99.63).
No independent payload checksum replay or final success is claimed by this review.

The recent cadence gives about 10.2 hours of remaining generator work; allowing
growth gives **10–12 hours**. Verification, spectrum construction, publication
and independent final readback still remain. Allowing several hours for those
phases gives a provisional **15–20 hours remaining**, or **December 5,
02:00–07:00 CET**, approximately 81–86 hours total for this allocation.
Final I/O and late-prefix costs remain uncertain; this is not a conservative
upper bound. Worker/controller/scheduler limits remain 89/94/95 hours;
the scheduler deadline is December 5, 16:26:42 CET.

Reproduce the fixed historical-prefix analysis (no scheduler queries or waits):

```sh
python3 -B experiments/distributed-s18-full-preprocessing/progress_snapshot.py \
  --cutoff 236300 --allocation-elapsed 236376 \
  --output experiments/distributed-s18-full-preprocessing/progress-2026-12-04.json
```

Inputs remain with the live run: `runs/full-03/results.json` and
`runs/full-03/s18-0.stdout.log`. The script checks that completed refinement
prefixes are the expected contiguous sequence and records the cadence calculation.
The log cutoff fixes the analysis boundary even after the job advances. Reading
saved logs did not instrument or alter the measured job; no ongoing monitoring
or additional jobs were started.


## Verified full s18 result85695 (SCALING-203)

**Passed**, producing revision **5b4a4034b87712ba49789174c91d6d6b85d8b67f**.
[Immutable receipt](submission-full-03.json), [actual runner](run.py),
[Slurm launcher](run.sbatch), [saved results](runs/full-03/results.json),
[review script](review_full03.py), [review results](runs/full-03/analysis.json),
[Slurm accounting](runs/full-03/accounting.txt),
[publication and payload SHA-256 values](runs/full-03/publication.json),
[raw log/profile index](runs/full-03/raw-evidence.json).

The allocation ran from **December 1, 17:26:42 to December 5, 02:08:25 CET**,
with COMPLETED/0:0 accounting and no replay. Environment: HPC, **16 H200 GPUs
across 8 nodes, 64 allocated CPU cores**, 864 GiB requested host RAM per node,
400 GiB RSS guard per worker and 112 GiB owned-device cap per card. GCC 14.2,
OpenMPI 4.1.8, CUDA 12.9.1 and Go 1.27.3 were used. Allocated GPU time is
**1291.12 GPU-hours** (16 cards times allocation wall time), not utilization.
Earlier failed allocations are additional and remain separately documented.

| Measurement | Measured result and boundary |
|---|---|
| Allocation wall time | **80 h 41 min 43 s**; builds, preflight, recovery, numerical work and final readback included; queue wait excluded |
| Controller wall time | 80 h 41 min 42.241 s |
| Full s18 command | 80 h 7 min 0.084 s; recovery/checks, roots, generator, identity, spectrum and publication included; final independent readback excluded |
| Root checkpoint | 17 h 10 min 13.468 s from rank-0 command start, including recovered-source verification and preparation |
| All 36 generator rounds | 59 h 24 min 48.094 s after the root checkpoint |
| Final identity, spectrum and publication | 3 h 31 min 44.005 s after the last generator commit |
| Independent final payload SHA readback | 33 min 18.965 s |
| Maximum reported host RSS | **129.573 GiB per worker**; rank 0; scheduler step MaxRSS agrees at rounded precision |
| Host allocation / device policy | 864 GiB requested RAM/node; 112 GiB owned GPU cap/card. These are limits, not measured peaks |
| Final reusable payloads | **889.446 GiB total**; see individual files below |

This was a **completed-discovery recovery**, not a fresh cold preprocessing
measurement. The runner verified the retained support archive before GPU work;
root construction was restarted from scratch, then all 36 refinement commits,
the polynomial identity, resident final spectrum and canonical publication passed.
Small actual-topology s8 cold and matched discovery recovery also passed, with
canonical files matching the independent reference. All 16 full s18 CPU profiles
are nonempty. The review reconciles 969 pinned source inputs, all-worker result,
checkpoint and proof-summary events, publication metadata and saved verification
completion. The runner performed a separate streaming SHA-256 readback of every
final payload; the review does not repeat that approximately 889 GiB read.

Per-worker RSS is a process high-water measurement. The sum of individual worker
peaks (972.406 GiB) is **not a simultaneous aggregate or whole-node peak**. Driver,
page-cache and controller memory are not included. GPU arrays model 96 GiB/card;
actual device high-water usage was not independently sampled. This result proves
the admitted eight-node layout worked, not that denser packing is already validated.
Profiling, progress logging, checks and persistence were enabled; this is not an
unprofiled latency baseline or a claim of production PIR security.

### Retained artifacts and reproduction

Reusable artifacts are retained under:

```text
/hpc/home/crypto/tmour/sk-DEPIR/.cache/liftrs/distributed-s18-full-preprocessing/full-03/s18/
```

| File | Size | Purpose |
|---|---|---|
| `s18-code.bin` | 572.723 GiB | Canonical immutable coefficients and extension-field spectrum for subsequent encoders |
| `s18-generator.bin` | 195.277 GiB | Generator coefficients |
| `s18-archive.raw` | 121.446 GiB | Verified support archive |

These are **preprocessing data, not an encoded plaintext database**. Packed s18
database output would occupy 144 GiB. Source-bound root/Newton commits and shards,
small reference cases, build products and profiles remain retained. The complete
full-03 cache occupied approximately 1522.905 GiB logical bytes at review; that
inventory is distinct from final payload size and physical storage allocation.
Closed raw logs/profiles remain at their original HPC paths listed with lengths
and SHA-256 in `raw-evidence.json`; they are excluded from Git, not deleted.
Small results, manifests, accounting and analysis are committed.

Review (about 3 seconds on HPC; reads logs, source and small reference payloads,
not full s18 payloads; makes no scheduler calls):

```sh
python3 -B experiments/distributed-s18-full-preprocessing/review_full03.py
```

For regeneration use the exact source pin and submission command in the immutable
receipt with a **fresh output name and explicit resource admission**. The stored
command depends on the retained full-02 discovery source, whose binding is in the
receipt; it is a recovery command, not a cold-run recipe.

### Next: s18 encoding readiness

The primary preprocessing table now records a full pass. **All s18 database
encoding modes remain unrun.** The existing full encoding harness explicitly
checks s17 and its old manifest; increasing a flag cannot make it a safe s18 run.
[Wide CPU workspace](../../encoding/liftrs-shared/scaling_wide_cpp.go) and
[native arena](../../encoding/liftrs-cpp/wide_online.hpp) formulas project
**1718.170 GiB principal resident CPU arrays**: 572.723 GiB immutable code,
1084.723 GiB workspace (including output backing), and 60.723 GiB input. Metadata,
runtime and headroom are extra. Streaming only the immutable code would still
leave **1145.446 GiB** principal arrays. Existing compact/disk client modes use
the narrower s≤16 implementation, and GPU client encoding uses node-local
multi-GPU execution rather than the distributed preprocessing executor.

Next implementation work is to select and integrate a lower-memory wide CPU
schedule and a corresponding GPU route against the same published code. First
reuse the storage/scheduling components already validated at smaller sizes and
prepare a source-derived live-buffer/transfer/I/O inventory. Present any material
memory/time trade-off before adopting it; preserve resident defaults and explicit
CPU/GPU selection. A bounded canonical comparison must precede a new full s18
encoding allocation. No new job or resource increase follows automatically from
this preprocessing result. Full encoding runtime remains unknown.
