# Local tile I/O at actual s17/s18 row spacing

STREAM-127, December18,2026 UTC. Submitted **97103**; results pending.
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller checks](test_controller.py),
[bounded transfer/coordinate probe](../../encoding/liftrs-shared/streaming_strided_io_test.go).

## Decision and scope

[97101](../streaming-workspace-filesystem/report.md#verified-result97101) verifies
same-code shared/local coefficients. Local XFS reduces those bounded CPU times
42–52% and GPU-assisted69–82%, mainly by reducing transpose time. The entire active
workspace fits comfortably in RAM, so this cannot establish large s18 disk cost.
Before transferring that result into a complete-cost scenario, measure the actual
**serialized row spacing and tile size**, with warm and advised-eviction reads.
No database-scale encoding or new numerical algorithm is needed.

Use2048-by-2048 eight-byte logical tiles, serialized into five-byte fields, with
row stride2^17 or2^18 values:640 KiB or1280 KiB physical bytes per row. Read two
active tiles, transpose/exchange them using the existing helper, write and fsync,
then repeat to recover the input. Verify every persisted active coordinate through
the independent Go field view. Separate read/conversion,local layout,write/conversion
and fsync. Both numerical backends use this host stage; the current full coefficient
CPU/GPU integration already passed97101. This diagnostic invokes **zero GPUs** and
does not claim another backend optimization or full encoding validation.

The tiles are side by side in **one bounded row band**, rather than in two complete
full-domain row bands. This preserves transfer size/stride but not all cross-band
seek/device locality. Synthetic values and sparse holes also differ from dense
production work. Results constrain a local I/O scenario; they are not whole-matrix
latency, extrapolated full SSD bandwidth, or an exact full s18 runtime.

## Cache observations and retained data

Warm mode explicitly reads the active rows before timing. Advised-eviction mode
fsyncs then requests Linux/amd64 `POSIX_FADV_DONTNEED` for **only this private file**.
No system-wide cache drop or other user's data is touched. Record the syscall errno;
accepted advice is **not proof** of cold OS/device/controller caches. Validation
runs after timing, and another eviction request precedes the inverse measurement.
A small active payload may remain in device caches despite the advice.

A single sparse working file occupies at most **2.5 GiB logical extent**, reused
between field/cache cases. Each active pair holds40 MiB serialized values,64 MiB
native tile buffers and10 KiB conversion staging. Before replacing the working
band, save every active byte to the admitted shared cache plus its stride/layout
recipe and SHA-256. All four active payloads total **160 MiB**. Unused sparse holes
carry no information; retaining full sparse extents would exceed the retained cap
without preserving more useful input. The report/runner fully regenerate each band
from captured active rows and the deterministic coordinate formula. Do not retain
or depend on node-local paths after allocation.

## Resources, environment and validation

Within existing admission: **four CPU cores, zero GPUs,16 GiB requested RAM**,12 GiB
process RSS guard,8 GiB Go soft cap,2 GiB new retained/4 GiB scratch,1200-second
controller/1800-second scheduler,no requeue. The2.5-GiB maximum sparse extent plus
source/binary/Go cache must stay within4 GiB scratch. Require local free capacity
before work; record actual allocated-node mounts and skip if scratch is NFS.
Filesystem type alone does not identify a consumer SSD or tight physical RAM.

The new code is a Linux/amd64 experiment test only; production library algorithms,
APIs,admission,CPU/CUDA options and portable builds are unchanged. Existing ordinary
Go checks validate tiny warm/advised transfer pairs,inverse and every coordinate.
The analyzer validates frozen source,binary/profile and each active payload against
an independently generated complete pattern. Controller tests reject wrong stride
and verify exact byte/call/extent ledgers. Profiles include fixture/verification/GC
work; phase clocks exclude those and final payload publication. Explicit GC precedes
measurements to reduce accumulated temporary garbage, not to control OS cache.

Expected1–5 minutes after allocation, not a bound. Numerical cutoff300 seconds;
build180 seconds, focused checks30 seconds, profile60 seconds. Timestamped progress
records completed/total tile-pair passes; no ETA is inferred from a heartbeat.
Save completed cases and active payloads before later work. Submit then yield with
ignored completion notifier registered; no job monitoring.

```sh
python3 -B -m unittest discover -s experiments/streaming-local-stride -p test_controller.py
python3 -B experiments/streaming-local-stride/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0
sbatch --parsable --output=experiments/streaming-local-stride/slurm-%j.log experiments/streaming-local-stride/run.sbatch stride-01 --revision <full-commit>
python3 -B experiments/streaming-local-stride/analyze.py
```

Expected metadata: `runs/stride-01/`; durable active data/binary:
`.cache/liftrs/streaming-local-stride/stride-01/`. Local scratch path is recorded in
commands; its final sparse working band is regenerable and is not durable evidence.
[Local preflight](local-preflight.json) preserves exact checks and source hashes.

## Submission97103

[Receipt](submission.json), [frozen-source preflight](submission-preflight.json).
Source `c1d4cbb6df80350fa84ce51f45b7ee737f66fd7a`.
Results: `runs/stride-01/`; log: `slurm-97103.log`.
Frozen tiny Go warm/advised coordinate/inverse checks passed before submission.
Four cores,zero GPUs,16 GiB requested RAM and all declared guards remain active.
Ignored completion notifier registered; no scheduler/log monitoring or result claim.
