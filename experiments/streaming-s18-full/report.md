# Full s18 streamed-input CPU/GPU encoding

STREAM-140,December21,2026. **Input preparation97915 verified;CPU97916/GPU97917 outcomes await their notices.** User authorizes one
full GPU-assisted encoding and a parallel CPU-only run in the streaming-input
setting. [Runner](run.py),[preparation wrapper](prepare.sbatch),[CPU wrapper](cpu.sbatch),
[GPU wrapper](cuda.sbatch),[terminal verifier](analyze.py),[source/scheduler preflight](preflight.py),[controller checks](test_controller.py),
[experiment-only Go entry/adapter](../../encoding/liftrs-shared/streaming_full_run_test.go).
No production numerical encoder changes.

## What is streamed

Both jobs call the same `RunStreamingEncoding` library API. They fetch **verified
4-MiB ranges** of the existing immutable code and packed database from **HPC shared
NFS**,and sequentially write provisional tightly packed output back to shared NFS.
The client holds bounded range caches and private random-access work on node-local
SSD;it makes no complete local code,input or output copy. This exercises streamed
input/output semantics,**not HTTP,Hugging Face,Internet latency or a cloud provider**.
The generic upload interface remains provider-independent.

The published s18 code is reused read-only:
`.cache/liftrs/distributed-s18-full-preprocessing/full-03/s18/s18-code.bin`,
614956862325 bytes (572.723 GiB),SHA256
`9cbaa7158f2d74e054d67cc3f84969154cf30ca66af47e12d6651edd6f9358ff`.
[Verified preprocessing publication](../distributed-s18-full-preprocessing/runs/full-03/publication.json)
binds s18,t5,k16300262095,n68719476736. No preprocessing rerun or code copy.

One separate CPU preparation job verifies the complete code digest while building
chunk hashes,then generates the existing deterministic **seed71 benchmark database**
in bounded buffers and publishes its chunk manifest. This is synthetic experiment
input,not protocol randomness. The packed plaintext is36675589714 bytes (34.157 GiB),
shared by both clients. Preparation uses existing tested seeded-packing helpers.
Small phase summaries/manifests survive later failure;the ready marker appears
only after source/input completion. Clients bind that producer/revision and both
manifests,check the code file identity/header,and verify every fetched chunk.

CPU and GPU jobs are submitted with `afterok` dependencies on preparation,then
can run **in parallel**. A failed preparation prevents expensive encoding. No
GPU is allocated to preparation or CPU-only encoding. No agent monitoring;the
existing per-job notifier is registered for all three receipts.

## Numerical configuration and validation boundaries

Shared byte temporary fields,byte output records,disk reuse,coalesced union Taylor
reads,small Taylor batches,native field codec/vector layout,and clmul arithmetic.
CPU uses16 native workers;GPU uses one H200 and4 host workers with explicit GPU
blocks. Same verified code,message and canonical packed representation.
A profile-backed **advised-read,no-extra-cache** scenario selects16 transpose
readers for both. Library payload cap is2 GiB;no slower extra-cache hypothesis is
activated merely because the allocation has memory. Existing defaults stay intact.

HPC97901 measurements and prior full s17 results justify this integration run;
no additional full end-to-end calibration matrix. [CPU preview](readiness/cpu-preview.json)
and [GPU preview](readiness/cuda-preview.json) validate true s18 metadata/limits
without numerical allocation. Planned payloads are1.329/1.282 GiB host and0/320 MiB
owned GPU,plus runtime/transport/context. **2 GiB is not a hard RSS promise.**
Hypothetical100-MiB/s transport and explicit component assumptions predict
**52.43 hours CPU /30.40 hours GPU** for these no-cache advised-read schedules.
Actual NFS streaming and whole-workspace SSD costs remain unmeasured;this is not
an ETA guarantee. Warm-local forecasts elsewhere describe different assumptions.

Each allocation checks paths,filesystem,CPU/GPU/compiler,configuration and tiny
independent reference/upload cases before full work. Selection/plan is saved
before private files appear. Profiles and timestamped counted phase/pass progress
remain active;controller RSS/storage observations occur every30 seconds. Shared
guards sample RSS/logical storage each second;observed maxima are saved without
extra scans. Measurements include native setup,verified range reads,encoding and
synchronous output/commit. Source/manifest admission is separately timed and added
to the complete-client total;API-only time stays visible. Code/input manifest
preparation is delegated and separate.

The upload adapter hashes bytes independently while writing,checks exact size and
encoder digest,syncs and closes output,then publishes a durable commit marker.
On an ambiguous commit error it retains evidence and does not retry/undo publication.
A separate **complete output readback** validates storage SHA256 after saving the
encoding result;its time is separate from encoder latency. Final CPU/GPU hashes
will be compared once both jobs finish. Agreement is independent backend execution,
not an independent full-algorithm implementation. Existing small scalar references
remain the independent arithmetic/canonical-order evidence. Full s18 is unrun.

## Resources and retention

| Role | HPC allocation | Guards/caps | Deadlines |
|---|---|---|---|
|Shared input preparation |1 node,4 CPUs,16 GiB requested RAM,zero GPUs |12 GiB RSS,8 GiB Go soft cap,64 GiB new retained,4 GiB scratch |6 h test /7 h controller /8 h Slurm |
|CPU-only encoding |1 node,16 CPUs,32 GiB requested RAM,zero GPUs |24 GiB RSS,8 GiB Go soft cap,2 GiB client payload,256 GiB new retained,512 GiB local scratch |94 h test /99 h controller /100 h Slurm |
|GPU-assisted encoding |1 node,4 CPUs,32 GiB requested RAM,one H200 |Same host/storage;512 MiB owned device cap,context extra |94 h test /99 h controller /100 h Slurm |

100 h is the observed gpuq partition limit (4 days4 hours);no requeue or time-limit
extension is assumed. The long cutoff gives roughly1.8x CPU/3x GPU forecast headroom,
not a resource-use target. One GPU means an upper allocation bound of100 GPU-hours;
expected runtime is about30 hours plus setup/readback,subject to uncertainty.
Queued dependency time does not consume an allocation.

Expected **384 GiB peak private work per encoding job**,and **144 GiB retained
packed output per job** on shared storage. Thus roughly768 GiB combined peak local
work and288 GiB combined output,plus34.157 GiB shared plaintext,logs/profiles/builds.
Maximum new-retained caps total576 GiB;existing572.723-GiB code is borrowed.
The output sink's144 GiB is remote/shared storage,not client SSD. Planned source
artifact sizes in the local-file comparison ledger must not be added to client
range-workspace use. Filesystem capacity and budgets are distinct from allocations.

Node-local admission requires600 GiB free and coordinates two512-GiB promises
under a per-UID local lock,subtracting other active runs' promised-but-unallocated
space and leaving128 GiB headroom. It cannot reserve disk against other users.
Jobs may share a node/SSD if capacity admits them;recorded runtimes then include
contention. There is no exclusive-node requirement or fixed node list.

**Unfinished-transform restart is not implemented.** The previous suggestion of
recoverable checkpoints overstated this client's capabilities. Workfiles,logs,
profiles and completed metadata are retained,with source-bound final commits;
partial transforms cannot automatically resume. Node-local SSD is not a durable
checkpoint against node failure. Copying whole workspace checkpoints would add
hundreds of GiB of transfer/I/O and was not silently enabled. Generous deadlines
reduce timeout risk but cannot eliminate failures. This limitation remains visible.
No secret permutation/masking or production-security claim is added.

Run receipts/result paths are added upon submission. Large sources,manifests,
plaintext,outputs,binaries and private work remain outside Git;small metadata,
profiles,commands,resource observations and analysis are committed after completion.
The code/output is never deleted automatically. Node scratch paths are recorded in
results;their lifetime follows HPC temporary-storage policy,not durable NFS policy.

## Focused readiness checks

```sh
python3 -B experiments/streaming-s18-full/test_controller.py
python3 -B experiments/streaming-s18-full/run.py --role cpu --check
python3 -B experiments/streaming-s18-full/run.py --role cuda --check
# Actual submission commands/source revision and frozen-input checks go in preflight.json.
```

Ordinary Go upload/metadata checks pass. Native tiny CPU client and union
coefficient/oracle checks pass;GPU equivalents run in its admitted allocation
before full-sized work. Missing GPU validation locally is explicit,not inferred
from CPU timing. No extra calibration job. Full resources are authorized by the
user's explicit request to launch streamed-input s18 GPU and parallel CPU jobs.


## Submitted jobs

Pinned source:`bc20bf9dc6a572dba8455b2998616835c3c60eff`.
[Read-only frozen-source/scheduler preflight](preflight.json) verified1648 source
inputs,17 model/provenance inputs,source size/access,shared storage headroom and
all three scheduler requests. No fixed/exclusive node or temporary-disk scheduler
constraint was added. The100-hour requests passed admission.

| Role | Job | Receipt | Dependency | Result directory |
|---|---|---|---|---|
|Input manifests and synthetic packed input |97915 |[preparation receipt](submission-prepare.json) |None;zero GPUs |`runs/prepare-01/` |
|Full CPU-only streamed encoding |97916 |[CPU receipt](submission-cpu.json) |afterok97915 |`runs/cpu-01/` |
|Full GPU-assisted streamed encoding |97917 |[GPU receipt](submission-cuda.json) |afterok97915 |`runs/cuda-01/` |

Both encoding jobs use `--kill-on-invalid-dep=yes`;a failed producer cannot leave
permanently waiting expensive dependents. They have no dependency on each other.
Independent completion notifiers are registered outside Git with240-hour observer
lifetimes to cover queue/dependency delay plus execution;no agent polling.
Slurm logs:`slurm-prepare-97915.log`,`slurm-cpu-97916.log`,`slurm-cuda-97917.log`.
Shared input/binaries/outputs are under `.cache/liftrs/streaming-s18-full/`;
private local work paths are saved in each job's result record.

Only after its terminal notice,verify the named role:
`python3 -B experiments/streaming-s18-full/analyze.py prepare` (or `cpu`/`cuda`).
When both full outputs finish,compare their canonical byte count,SHA256 and input
manifest identities. Submission is not a pass. Update maintained scaling results
with actual profile/resource/timing boundaries,including contention if colocated.
No code-preprocessing rerun is scheduled;97915 only publishes stream-verification
metadata and the common benchmark plaintext.


## Verified input preparation97915

[Preparation analysis](runs/prepare-01/analysis.json),[complete command/resource record](runs/prepare-01/results.json),
[code-manifest phase](runs/prepare-01/code-phase.json),[message phase](runs/prepare-01/message-phase.json),
[progress](runs/prepare-01/progress.jsonl),[counted worker log](runs/prepare-01/prepare.log),
[CPU profile](runs/prepare-01/cpu.pprof),[Slurm log](slurm-prepare-97915.log).
Sourcebc20bf9d and all1648 frozen inputs match the receipt. Every command passed
without guards;the saved binary checksum,ready/range-manifest seals,phase digests
and exact packed input extent verified. No second large source/database scan was
added during this review;the producer already checked the complete source SHA256,
computed chunk hashes,and checked the packed message against its writer digest.
Consumers verify each accessed range again.

| Measurement | Result |
|---|---|
| Complete preparation workflow,including build/check/profile extraction |1887.577 seconds (**31 minutes28 seconds**) |
| Code read/full SHA256/chunk-manifest phase |1546.687 seconds (25 minutes46.687 seconds) |
| Seed71 generation,packed write/sync and input-manifest phase |309.241 seconds (5 minutes9.241 seconds) |
| Preparation process,including profiling finalization |1856.734 seconds |
| Preparation peak sampled RSS |79.914 MiB |
| Build-inclusive maximum sampled RSS |359.891 MiB |
| Peak new retained logical bytes,including packed plaintext/manifests/build |34.194 GiB |
| Peak node-local scratch logical bytes,including build/source/cache |0.241 GiB |
| Allocation |HPC:4 CPU cores,16 GiB requested RAM,**zero GPUs** |

Runtime/RSS values come from the labeled command records;byte maxima come from
existing guard scans,divided by2^30. They are logical file sizes,not simultaneous
filesystem block reservations. Source-file size is572.723 GiB;its known digest
remains unchanged. The new packed input is**36675589714 bytes (34.157 GiB)** with
SHA256`8ba839b4ac5140d9fc508afa83c256b7526f67e32bf34d8072797b355c836dcd`.
Profiling/logging were enabled;this is not an unprofiled latency baseline.

Large reusable input and chunk manifests remain under
`.cache/liftrs/streaming-s18-full/prepare-01/inputs/`. The record includes checksums
of `ready.json`,`code-ranges.json`,`message-ranges.json`;the binary and cache remain
retained. Only small phase metadata,logs,profile and analysis are committed.
This verifies input publication only;the common runner's generic scope string does
not establish a completed encoding. CPU97916/GPU97917 were submitted with afterok
97915 dependencies,now satisfied. Their scheduler state,logs and results were
**not inspected** during this preparation review;wait for each completion notice.
No additional job/resource change is needed. The~52h CPU/~30h GPU encoding forecasts
remain projections and exclude this shared preparation and queueing.
