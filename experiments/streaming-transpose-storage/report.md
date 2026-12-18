# Shared transpose storage and conversion costs

STREAM-124, December 18, 2026 UTC. **Verified97094**; all coordinate/clock/I/O/source controls passed.
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller checks](test_controller.py),
[shared optional observation](../../encoding/liftrs-shared/streaming_inplace.go),
[coordinate/clock/I/O probe](../../encoding/liftrs-shared/streaming_transpose_storage_test.go).

## Decision

[97090](../streaming-square-transpose/report.md#verified-result97090) passes all
CPU/GPU correctness/resource controls. Its local transpose loop is faster, but
complete coefficient results are mixed, including CPU regressions. The existing
whole-transpose phase combines reads, compact-field conversion, allocation,
local swaps, writes, row shuffling and filesystem effects. Kernel speedup alone
cannot identify which of those costs matters. Keep complete forecasts unchanged.

Separate **read including conversion/allocation**, **local layout**, and **write
including conversion/allocation** clocks around the shared in-place transpose.
The ordinary CPU/GPU entry point passes observation=false and performs no diagnostic
clock reads. Observation is internal to this opt-in probe, not a new client mode,
public option or changed numerical algorithm. The observed clocks are disjoint;
setup, coordinate verification and final flush/fsync are outside them. Residual
whole-operation time includes tile setup, shuffle indexing/progress and timers.
Shuffle read/write costs are included in those read/write clocks. Neither clock
isolates physical disk latency or native codec time; region conversion here is
still the shared Go byte view, independent of the selected FFT codec.

This measurement determines whether to prioritize fewer/larger private I/O calls,
conversion/allocation reuse, or further local rearrangement. It also checks whether
an existing larger tile is worth its added RAM. Do not select a larger-memory mode
or change the latency model before reporting its measured costs and limitations.
No database-scale encoding run is needed to resolve this component question.

## Shapes, proof and timing perturbation

Square4096-by-4096 and rectangular2048-by-4096 logical eight-byte slots. Edges256
and half the shorter dimension give **noncontiguous row reads** in both cases;
a full-square contiguous shortcut would misrepresent larger encoding layouts.
Compare eight-byte native files with s18-width36-bit fields stored in five bytes,
zero and16% serialized-prefix cache. Sixteen cases, four passes each: forward/inverse
with clocks disabled/enabled, reversing observation order between cache settings.
Each inverse restores the original file. This is a fixed-order diagnostic, not
statistical latency calibration or a controlled physical-RAM benchmark.

Every persisted slot is checked by independent coordinate mapping after flushing
any dirty prefix and reading through the generic Go file view without the cache.
Check logical read/write calls and serialized bytes exactly, including the extra
row-shuffle pass for2:1 rectangles; enabled/disabled observation must preserve them.
Clock-off durations must be zero; clock-on read/layout/write sums must fit the
whole operation. Record allocation totals/counts and resident cache counters.
Allocation counters include the probe's bounded progress logging and are diagnostic,
not principal-buffer admission or RSS. Save final payload hashes, source/binary
seals, CPU profile and all completed cases before later work.

No numerical CPU/GPU backend is invoked. Both complete backend paths were validated
by97090; this change adds opt-in clocks to their shared host stage without changing
operations or production timing mode. CUDA numerical validation is therefore
**not repeated** in this zero-GPU diagnostic. It does not claim another CPU/GPU
encoding speedup. Any subsequent implementation optimization will again validate
both backend paths as applicable.

## Resources and explicit trade-offs

HPC allocation within existing admission: **four CPU cores, zero GPUs,16 GiB
requested RAM**,12 GiB process RSS guard,8 GiB Go soft cap,2 GiB new retained/4 GiB
scratch,1200-second controller/1800-second scheduler,no requeue. Numerical/file probe
timeout600 seconds; build180 seconds, focused checks30 seconds, profile60 seconds.
Expected4–10 minutes after allocation, not a bound. Existing timestamped progress
reports completed/total logical slots per transpose; resource heartbeats are not
forward progress. Submit and yield with ignored notifier; no job monitoring.

Paired tile buffers use1 MiB at edge256,16 MiB at edge1024 and64 MiB at edge2048.
The larger existing edge therefore costs15 or63 MiB extra tile RAM while reducing
row I/O calls. These are probe comparisons, not newly selected client configurations.
All cases have a separate1-MiB setup/verification chunk; the largest16% serialized
cache is20.48 MiB. Compact row views may allocate temporary conversion buffers;
record their cumulative allocation separately. No production host ledger changes.

Retained matrices total **1248 MiB**, plus the binary/profile/source snapshot,
inside the2-GiB retained cap. The file set is shared across forward/inverse and
observed/unobserved passes, rather than copying inputs for each measurement.
Keep it outside Git with checksums and regeneration command here. Private storage
is warm HPC shared storage; larger client matrices, NFS contention, laptop SSDs,
physical page cache and transport remain uncalibrated. No s17 timing is inferred
from the s18-width conversion measurement.

```sh
python3 -B -m unittest discover -s experiments/streaming-transpose-storage -p test_controller.py
python3 -B experiments/streaming-transpose-storage/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0
sbatch --parsable --output=experiments/streaming-transpose-storage/slurm-%j.log experiments/streaming-transpose-storage/run.sbatch storage-01 --revision <full-commit>
python3 -B experiments/streaming-transpose-storage/analyze.py
```

Expected results: `runs/storage-01/`; reusable binary/payload cache:
`.cache/liftrs/streaming-transpose-storage/storage-01/`.
[Local preflight](local-preflight.json) records ordinary clock/coordinate/I/O/file
checks, enabled/disabled controls, controller rejection tests and declared budget.

## Submission97094

[Receipt](submission.json), [frozen-source preflight](submission-preflight.json).
Source `ef855dadb8444652dc9cadf41968b835649a2654`.
Results: `runs/storage-01/`; log: `slurm-97094.log`.
Frozen ordinary Go coordinate/inverse/clock/I/O/file/offset/error checks passed.
Four CPU cores, zero GPUs,16 GiB requested RAM; all declared guards remain active.
Ignored completion notifier registered; no scheduler/log monitoring or result claim.

## Verified result97094

[Receipt](submission.json), [results](runs/storage-01/results.json),
[analysis](runs/storage-01/analysis.json), [all16 cases](runs/storage-01/cases.json),
[CPU profile](runs/storage-01/profile.log), [Slurm log](slurm-97094.log).
Source `ef855dadb8444652dc9cadf41968b835649a2654`. All16 shapes/64 passes verify every
persisted coordinate, exact serialized bytes/calls, inverse and clock-on/off behavior.
1576 frozen source inputs/16 payloads verified; six commands exit0, no guards.
Controller63.436 seconds; numerical29.875 seconds, maximum numerical RSS169.742 MiB,
maximum command RSS358.387 MiB(build). Zero GPUs;HPC4 CPU cores/16 GiB requested RAM.
Raw matrices1248 MiB remain outside Git with checksums; profile/binary retained.

Times below sum observed forward+inverse, excluding final flush and verification.
Allocation is cumulative Go bytes, not peak memory or a client requirement.

| Shape / edge / stored field / cache | Read incl. conversion | Local layout | Write incl. conversion | Whole transpose pair | Allocated data |
|---|---|---|---|---|---|
|4096x4096 / 256 / native / 0% |0.102 seconds |0.112 seconds |0.114 seconds |0.342 seconds |2.01 MiB |
|4096x4096 / 256 / native / 16% |0.116 seconds |0.113 seconds |0.273 seconds |0.515 seconds |2.01 MiB |
|4096x4096 / 256 / five-byte / 0% |0.230 seconds |0.113 seconds |0.240 seconds |0.598 seconds |322.01 MiB |
|4096x4096 / 256 / five-byte / 16% |0.214 seconds |0.112 seconds |0.354 seconds |0.695 seconds |322.01 MiB |
|4096x4096 / 2048 / native / 0% |0.052 seconds |0.127 seconds |0.077 seconds |0.268 seconds |128.01 MiB |
|4096x4096 / 2048 / native / 16% |0.053 seconds |0.126 seconds |0.068 seconds |0.259 seconds |128.01 MiB |
|4096x4096 / 2048 / five-byte / 0% |0.175 seconds |0.130 seconds |0.172 seconds |0.501 seconds |448.01 MiB |
|4096x4096 / 2048 / five-byte / 16% |0.213 seconds |0.131 seconds |0.249 seconds |0.602 seconds |448.01 MiB |
|2048x4096 / 256 / native / 0% |0.060 seconds |0.056 seconds |0.076 seconds |0.200 seconds |2.08 MiB |
|2048x4096 / 256 / native / 16% |0.065 seconds |0.056 seconds |0.072 seconds |0.201 seconds |2.08 MiB |
|2048x4096 / 256 / five-byte / 0% |0.206 seconds |0.057 seconds |2.122 seconds |2.395 seconds |322.09 MiB |
|2048x4096 / 256 / five-byte / 16% |0.191 seconds |0.056 seconds |2.005 seconds |2.262 seconds |322.08 MiB |
|2048x4096 / 1024 / native / 0% |0.047 seconds |0.063 seconds |0.060 seconds |0.179 seconds |32.08 MiB |
|2048x4096 / 1024 / native / 16% |0.043 seconds |0.063 seconds |0.061 seconds |0.173 seconds |32.08 MiB |
|2048x4096 / 1024 / five-byte / 0% |0.178 seconds |0.063 seconds |0.229 seconds |0.480 seconds |360.09 MiB |
|2048x4096 / 1024 / five-byte / 16% |0.172 seconds |0.063 seconds |0.170 seconds |0.414 seconds |360.08 MiB |

Compact pairs allocate approximately320 MiB more than native pairs in each shape,
consistent with repeated row-conversion staging. Observed local swapping is a
small fraction in slow compact cases. The rectangular edge256 writes are much
slower than edge1024 in this run; that changes call count and memory, so it is
not evidence of a pure kernel or allocation effect. Native/compact differ in
file bytes and conversion; do not identify their delta as conversion time alone.
Observation order/cache/storage effects vary; clock-on/off differences are not a
confidence bound for instrumentation overhead. No physical-disk,consumer or full
encoding gain is established;97080 forecasts stay unchanged.

Next [reuse compact conversion storage within existing phase peaks](../streaming-transpose-buffer/report.md).
This targets the source-confirmed per-transfer allocation without selecting larger
tiles, increasing admitted buffers or changing logical I/O. Validate both CPU/GPU
coefficient operations and record actual allocation/runtime effects independently.
