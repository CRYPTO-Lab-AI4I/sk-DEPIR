# Shared transpose storage and conversion costs

STREAM-124, December 18, 2026 UTC. Submitted **97094**; results pending.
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
