# Concurrent row reads for local streaming work files

STREAM-128, December18,2026 UTC. **Verified97113**; all concurrency/coordinate/source/payload controls passed.
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller checks](test_controller.py),
[shared test helper](../../encoding/liftrs-shared/streaming_strided_io_test.go),
[transpose-only sensitivity](sensitivity.py).

## Decision and scope

[97103](../streaming-local-stride/report.md#verified-result97103) passes every
coordinate/inverse/source/payload check. At actual s18 spacing,40-MiB reads take
about34 ms warm versus419 ms after accepted private-file eviction advice. Writes
remain about36–37 ms;local layout about32 ms. Reads serialize4096 short requests
with1280-KiB gaps. This may limit a client whose database exceeds RAM even when a
warm bounded workspace runs quickly. Advice is not proof of cold device caches.

Compare **1,4,16 in-flight row reads** on the same s17/s18 tile pairs,warm and
advised-eviction,holding the four-core allocation/Go scheduler. These are blocked
I/O goroutines,not16 CPU cores or GPUs. Each reader owns a conversion buffer and
a disjoint destination row. Join every reader before layout/write;joined error
paths cannot strand a producer. Keep conversion checks,serialized bytes,read/write
call counts,layout,write and fsync unchanged. Per-pass worker/queue setup is included
in read time,so no unpriced persistent pool is assumed.

This change exists **only in the experiment test helper**. Production encoder,
CPU/GPU numerical backends,APIs,configuration/defaults and their memory ledgers
are unchanged. CPU/GPU integration already passed97101;this is a zero-GPU host
I/O diagnostic. If useful,promote a configurable bounded reader policy separately
and validate complete coefficient/output behavior on both backends. Do not silently
enable extra concurrency or claim this route is implemented for client use.

## Memory,storage and timing

Same existing admission: **four CPU cores, zero GPUs,16 GiB requested RAM**,12 GiB
process RSS guard,8 GiB Go soft cap,2 GiB new retained/4 GiB scratch,1200-second
controller/1800-second scheduler,no requeue. Sparse working extent remains at most
2.5 GiB and is reused only after active capture. Twelve active40-MiB payloads total
**480 MiB** in durable shared cache,outside Git. Native tile pair64 MiB unchanged.

Concurrent read conversion storage is10/40/160 KiB for1/4/16 readers. Multiple
readers also use a32-KiB bounded row-index queue and goroutine stacks/runtime
metadata. The serial branch retains its original direct loop. Separate write
staging10 KiB is shared as before. Report this added bounded memory with runtime;
no production memory cap or mode changes. Warm reads could lose to scheduling
cost;retain all cases and do not choose a count before measurement.

Same-band side-by-side synthetic layout preserves row spacing but differs from
two full-domain row bands. Fixed ordering and repeated private-file cache advice
remain limitations;record errno and actual node filesystem. Linux/amd64 probe only,
not a portable-client requirement. All active coordinates verify after each pass,
and every durable payload must match the independent full pattern. Preserve profiles,
completed cases and recipes. Profiles include setup/oracle/GC/persistence work.
Read/layout/write/fsync clocks remain separate from setup/validation/capture.

Expected1–5 minutes after allocation,not a bound. Numerical cutoff300 seconds;
build180,ordinary checks30,profile60 seconds within the controller. Timestamped
pass progress remains active. Submit then yield with ignored notifier;no monitoring.

## Existing transpose-only storage sensitivity

The[offline script](sensitivity.py) holds every nontranspose full-anchor cost,
explicit arithmetic/union/codec/layout assumption,setup,output and hypothetical
transport fixed. It replaces only the old full transpose clock,using97103's
per-pair read/layout/write rates. **No NFS cache-response curve or whole97101
component ratio is transferred.** No extra cache is assumed;these are not the
fastest16–64-GiB local configurations and are not exported selector calibration.

Three prefix FFTs and two full FFTs each transpose twice:tile work is6L+4N values,
whereL is the next power of two covering2K−1. For a rectangular prefix,include
six additional full prefix read/write row shuffles. Those large row transfers use
the measured strided per-byte rate as an explicit **unmeasured shuffle proxy**;
request size/cycle locality differ. Exclude per-tile fsync because actual transpose
phase clocks do not fsync each tile;retain existing final nontranspose costs.

The resulting no-extra-cache complete-cost sensitivities,including the earlier
hypothetical100-MiB/s input/output service,are:

| Field | CPU warm | CPU advised-read rate | GPU warm | GPU advised-read rate |
|---|---|---|---|---|
|s17 |14.13 hours |16.35 hours |5.74 hours |7.96 hours |
|s18 |59.77 hours |68.54 hours |24.40 hours |33.17 hours |

These are **conditional phase replacements,not bounds or measured local encodings**.
Most full-workload costs are deliberately unchanged;the earlier full anchors already
use larger transpose tiles than the bounded coefficient probes. Consequently the
large97101 component ratio does not translate to that full-workload speedup. Local
cache coverage,prefix/shuffle geometry,cold device bandwidth and all other local
I/O costs remain uncertain. Keep the primary NFS budget table separately labeled.
Concurrent-read measurements may reduce the advised-rate component;do not price
that improvement until verified. No full-size benchmark is needed at this point.

```sh
python3 -B -m unittest discover -s experiments/streaming-local-reads -p test_controller.py
python3 -B experiments/streaming-local-reads/sensitivity.py
python3 -B experiments/streaming-local-reads/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0
sbatch --parsable --output=experiments/streaming-local-reads/slurm-%j.log experiments/streaming-local-reads/run.sbatch reads-01 --revision <full-commit>
python3 -B experiments/streaming-local-reads/analyze.py
```

Metadata:`runs/reads-01/`;durable active data/binary:
`.cache/liftrs/streaming-local-reads/reads-01/`.
[Local preflight](local-preflight.json) preserves exact checks and source hashes.

## Submission97113

[Receipt](submission.json), [frozen-source preflight](submission-preflight.json).
Source `ae96da54de4cf4ba66e86135f8551b1cda1b8454`.
Results:`runs/reads-01/`;log:`slurm-97113.log`.
Frozen tiny Go serial/concurrent coordinate/inverse/error-join checks passed.
Four cores,zero GPUs,16 GiB requested RAM and all declared guards remain active.
Ignored completion notifier registered;no scheduler/log monitoring or result claim.

## Verified result97113

[Receipt](submission.json), [results](runs/reads-01/results.json),
[analysis](runs/reads-01/analysis.json), [all12 cases](runs/reads-01/cases.json),
[Slurm log](slurm-97113.log). Source `ae96da54de4cf4ba66e86135f8551b1cda1b8454`.
All12 cases/24 passes verify every active coordinate and inverse;1595 frozen source
inputs,binary/profile and12 captured40-MiB payloads verify against the independent
full pattern. Six commands exit0,no guards. Controller40.465 seconds;numerical9.701
seconds;maximum numerical RSS145.039 MiB,maximum command RSS302.285 MiB(build).
HPC4 CPU cores,zero GPUs,16 GiB requested RAM;local XFS. Active payload480 MiB and
recipes retained outside Git;one2.5-GiB maximum regenerable sparse scratch band.

Times below average forward/inverse read cost for40 MiB;all advice errno0,not a
cold-device guarantee. Unchanged layout/write/fsync are retained in the raw rows.

| Field / mode |1 reader |4 readers |16 readers |
|---|---|---|---|
|s17 / warm |33.72 ms |8.84 ms |10.46 ms |
|s17 / advised-eviction |423.22 ms |133.53 ms |75.06 ms |
|s18 / warm |32.19 ms |8.75 ms |9.49 ms |
|s18 / advised-eviction |425.44 ms |136.40 ms |71.37 ms |

Four readers give about3.7x warm read throughput versus serial;16 give about6x
advised-eviction read throughput. Four is slightly faster than16 when warm.
No universal optimum or full encoding gain follows. Memory/queue/runtime costs
above are explicit;warm/advised device-cache and same-band locality limitations remain.

Proceed with [explicit production transpose readers](../streaming-transpose-readers/report.md),
serial defaults,resource admission and exact cost binding. Validate both CPU/GPU
coefficient paths and native cached views before any automatic policy/default or
complete-runtime claim. The earlier transpose-only sensitivity remains separate
and uses serial97103 rates;it has not silently gained the measured reader speedup.
