# Shared versus node-local encoding workspace

STREAM-126, December18,2026 UTC. **Verified97101**; all numerical,filesystem and persistence controls passed.
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller tests](test_controller.py),
[shared experiment payload placement](../streaming-taylor-sources/run.py).

## Decision and unchanged implementation

[97098](../streaming-transpose-buffer/report.md#verified-result97098) passes both
backends and reduces cumulative Go allocations81–82%, but complete timings remain
mixed. The sampled process-group peak also rose455→477 MiB; fewer allocated bytes
are not demonstrated lower RSS. Do not assign a full-encoding speedup.

The client target streams verified input/output while using **local random-access
work files**. Current HPC anchors/components put those files on shared NFS. Local
storage behavior may change which remaining costs matter more than another loop
optimization. Compare the same coefficient operation on shared and node-local
files before choosing more implementation work. This is a material storage-model
uncertainty, not another full database baseline or an implementation speedup claim.

The local login environment reports XFS on `/dev/nvme0n1p3` at `/tmp` and NFS at
the repository. This is only preflight context; the allocated compute node's
mounts/types must be measured and retained. Filesystem type alone does not prove
SSD model, device bandwidth, cold-I/O performance or a consumer recommendation.
If no distinct non-NFS local filesystem exists, save an explicit skipped result
before builds/numerical work. If it is RAM-backed, report that rather than call it
SSD; the numerical result still cannot calibrate low-RAM consumer disk behavior.

Use the current four-worker clmul/union/native-codec scalar path and reused compact
transpose conversion storage in **both** builds. No factory/source-policy changes.
Fields17/18, full2^22/prefix2^21 synthetic coefficient operation, zero and30%/16%
serialized cache, both CPU and GPU: eight cases per location. Keep fixture values,
independent Go convolution/full hashes, logical I/O, cache/device payload, arithmetic,
profiles and flush/fsync identical. Code/message fixture inputs remain in memory;
only private data placement changes. This does not measure internet input/upload.

## Placement, persistence and timing

An experiment-only `PIR_STREAM_PRIVATE_DATA` override chooses a payload directory
strictly below the controller's guarded `TMPDIR`. Empty retains the historical
shared-cache directory. Reject the scratch root itself and paths escaping it.
Ordinary experiment launch behavior and production client APIs remain unchanged.
The client already accepts its workspace directory; no new encoding option is added.

Compilation, plugin, logs, CPU profiles and output metadata remain on shared storage
for both variants. Only the numerical fixture/work files move. Check actual node
mounts and free scratch before expensive work. The baseline uses shared files; the
candidate uses private node scratch. Fixed order and warm OS caches remain limitations.
Record setup, all five-FFT coefficient phases, final flush/fsync, complete operation,
Go allocation totals, resource observations and exact filesystem metadata.

**After** numerical work and validation, copy node-local payloads back to the admitted
shared cache and verify every size/SHA-256. Save original measured paths as provenance,
but durable evidence must never depend on node-local `/tmp` after allocation. Copy/
verification are persistence overhead outside coefficient latency and inside job wall
time. Controllers test persistence independently, including removing the original
test payload before checking its durable copy. No reusable evidence is discarded.

## Resources and limits

Within existing admission: **four CPU cores, one H200,16 GiB requested RAM**,12 GiB
process RSS guard,8 GiB Go soft cap,512 MiB owned GPU cap(context extra),2 GiB new
retained/4 GiB scratch,1200-second controller/1800-second scheduler,no requeue.
Each location retains about300.8 MiB data; combined durable payload about601.6 MiB.
During persistence one local copy also remains in node scratch. Source/Go build
cache plus local payload stay inside4 GiB; retained data/binaries stay inside2 GiB.
No host/device or maximum-transfer buffer increase is introduced.

Local filesystem writes may consume OS page cache beyond process RSS; neither RSS
nor principal buffers establishes physical memory required for the observed speed.
The16-GiB request is not a controlled16-GiB physical-cache benchmark. A faster warm
local result is not proof of cold laptop SSD throughput or a new client RAM bound.
Any subsequent full-cost transfer must state geometry/cache/hardware uncertainty.

Existing matched two-mode97098 took363.931 seconds. Expected6–10 minutes after
allocation, not a bound;450-second numerical deadlines per mode remain active.
Useful timestamped phase progress and CPU profiles are retained. Submit then yield
with ignored completion notifier; do not monitor other jobs.

```sh
python3 -B -m unittest discover -s experiments/streaming-workspace-filesystem -p test_controller.py
python3 -B experiments/streaming-workspace-filesystem/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-workspace-filesystem/slurm-%j.log experiments/streaming-workspace-filesystem/run.sbatch filesystems-01 --revision <full-commit>
python3 -B experiments/streaming-workspace-filesystem/analyze.py
```

Expected results: `runs/filesystems-01/`; durable binary/payload cache:
`.cache/liftrs/streaming-workspace-filesystem/filesystems-01/`.
[Local preflight](local-preflight.json) records path/persistence controls, runner
source bindings and declared budget. No full-size encoding was run for this plan.

## Submission97101

[Receipt](submission.json), [frozen-source preflight](submission-preflight.json).
Source `bb5405ce41e01fc2705cc1158149a50bab6f869b`.
Results: `runs/filesystems-01/`; log: `slurm-97101.log`.
Frozen controller tests pass for guarded/default placement, durable copy/hash and
wrapper metadata bindings. Allocation checks its actual mounts before numerical
work. Four cores/one H200/16 GiB requested RAM and all declared guards remain active.
Ignored completion notifier registered; no scheduler/log monitoring or result claim.

## Verified result97101

[Receipt](submission.json), [results](runs/filesystems-01/results.json),
[analysis](runs/filesystems-01/analysis.json), [all16 cases](runs/filesystems-01/cases.json),
[actual mounts](runs/filesystems-01/mounts.log), [local persistence](runs/filesystems-01/candidate/persistence.json),
[Slurm log](slurm-97101.log). Source `bb5405ce41e01fc2705cc1158149a50bab6f869b`.
All coefficient/oracle/hash/I/O/device/cache controls pass.1585 frozen source inputs,
48 durable payloads,all23 command exits and resource guards verify. Local data was
copied/hashed to shared storage after timing, taking1.557 seconds; no surviving
node-local path is required by the analyzer. Payload601.600 MiB retained outside Git.

Actual allocated-node storage is shared NFS versus local XFS on `/dev/nvme0n1p3`.
HPC4 CPU cores/one H200/16 GiB requested RAM. Controller311.289 seconds; maximum
sampled numerical process-group RSS483.461 MiB(shared) and475.828 MiB(local),
maximum command RSS647.375 MiB(build). Owned GPU14.138 MiB plus context. Profiles,
plugins,binaries and exact metadata remain retained.

| Field / backend / serialized cache | Shared NFS coefficient time | Local XFS coefficient time | Local transpose time |
|---|---|---|---|
|s17 / cpu / 0% |13.075 seconds |6.547 seconds |0.513 seconds |
|s17 / cuda / 0% |10.283 seconds |1.895 seconds |0.501 seconds |
|s17 / cpu / 30% |11.292 seconds |6.565 seconds |0.466 seconds |
|s17 / cuda / 30% |6.048 seconds |1.865 seconds |0.462 seconds |
|s18 / cpu / 0% |13.833 seconds |6.596 seconds |0.511 seconds |
|s18 / cuda / 0% |10.134 seconds |1.913 seconds |0.505 seconds |
|s18 / cpu / 16% |12.663 seconds |6.635 seconds |0.492 seconds |
|s18 / cuda / 16% |8.567 seconds |1.883 seconds |0.484 seconds |

Local files reduce complete bounded coefficient time42–52% CPU and69–82% GPU.
Transpose drops from4.4–8.6 seconds to0.46–0.51 seconds; arithmetic phase changes
are much smaller/mixed. Partial-cache benefit is small on the warm local fixture,
so the **NFS cache-response curve must not be blindly applied to local storage**.
No code optimization or larger RAM/device allocation caused this difference.

This explains why another local-loop improvement may have little visible effect
on the shared-file total. It does not establish cold consumer SSD performance or
full s18 speedup:the active files fit in memory,vector geometry is bounded,and
OS/device caches are not controlled. Keep the existing NFS-based complete forecasts
as a labeled reference;do not multiply their totals by these ratios.

Next [actual-stride local tile I/O](../streaming-local-stride/report.md) constrains
a separate warm/advised-eviction storage scenario using existing tile size and
s17/s18 row spacing. It fits current scratch/storage admission and needs no GPU
or full database. Use that result before calibrating local workspace/cache costs.
