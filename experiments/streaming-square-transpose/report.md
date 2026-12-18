# Blocked local transpose of private encoding tiles

STREAM-123, December 18, 2026 UTC. Implemented; paired CPU/GPU job **97090 submitted**.
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller checks](test_controller.py),
[shared implementation](../../encoding/liftrs-shared/streaming_inplace.go),
[independent reference and kernel tests](../../encoding/liftrs-shared/streaming_square_slots_test.go).

## Decision and implementation

[Worker comparison97087](../streaming-coefficient-workers/report.md#verified-result97087)
passed all CPU/GPU oracle/resource/source proofs. CPU Taylor/row/column work scales
well across one to four workers; shared file transpose scales weakly. Transpose
accounts for roughly half of these four-worker CPU coefficient components and
most GPU components. This bounded shape is not the complete workload; do not
transfer those shares to full s18 encoding without matching geometry.

The shared in-place transpose used a strided upper-triangle traversal with one
swap per byte. Replace its local tile movement with **32-by-32 blocks and whole
4- or 8-byte slot swaps**, using portable Go standard-library loads/stores. Read
both values before writing either; diagonal blocks swap only above the diagonal.
Off-diagonal blocks visit every transposed pair once. Values are opaque bytes;
field arithmetic, canonical representation, secret permutation and encoded record
packing do not change. Narrow private fields still use their existing conversion
at the file-region boundary. The 2:1 row shuffle and failure behavior stay intact.

No new buffer, allocation, file extent, field transform, device operation or I/O
call is added. Both CPU-only and GPU-assisted encoding use the same helper. This
is not another memory-saving mode or a runtime-for-memory trade-off. Complete
runtime benefit remains unmeasured; the change is under validation and forecasts
receive **no new gain**. There is no new CUDA/native-library requirement or public
flag. Existing layout/cache/backend choices remain explicit and unchanged.

## Comparison methodology

Use the existing selected four-worker union/clmul/native-codec scalar small-batch
coefficient operation. Real fields17/18, bounded full2^22/prefix2^21 domain, zero
and30%/16% serialized pipeline cache, CPU and GPU: eight cases per implementation.
All five FFTs and final cache flush/fsync are timed. Fixture creation, reference
oracle and hashes are outside the operation clock; CPU profiles include them.
Use independent Go convolution, full coefficient hashes and unchanged logical I/O,
cache/device ownership as correctness/resource controls. Existing tiny canonical
CPU/GPU tests remain in the launcher. No full database benchmark is proposed.

The baseline binary makes **one exact experiment-only call substitution** in a
frozen source snapshot: replace `transposeSquareSlots(raw, edge, p.Width)` by
`referenceSquareSlots(raw, edge, p.Width)`. The reference test helper is the exact
prior byte loop. The candidate restores the frozen production call. Save each
source's full bytes and hashes; the analyzer reconstructs this substitution from
the Git revision. No global mutable test hook, runtime environment switch or
production legacy implementation is added. The rest of the file/FFT/backend code
is identical. Source restoration is asserted after both builds.

Also benchmark the two local loops at4/8-byte widths and256/2048 edges twice in the
same candidate binary, with allocation counts. This separates CPU rearrangement
from private I/O and checks the edge used by larger client forecasts. Fixed-order
warm HPC storage and noisy system effects remain limitations. Retain all outcomes;
a local-kernel speedup is not a full-encoder speedup or a consumer prediction.

## Resources and preflight

Within existing admission: **four CPU cores, one H200,16 GiB requested RAM**,12 GiB
process RSS guard,8 GiB Go soft cap,512 MiB owned GPU cap(context extra),2 GiB new
retained/4 GiB scratch,1200-second controller/1800-second scheduler,no requeue.
Two comparable modes should retain about602 MiB payload plus binaries/snapshots,
versus902 MiB for97087's three modes. Expected6–10 minutes after allocation,
not a bound;450-second numerical deadlines per mode remain inside the controller.

Local Go-only checks cover opaque byte equality, inverse recovery, block boundaries,
unaligned small edges, square/rectangular in-place file transposes, guards, wide
offsets and I/O failures. Existing four/eight-byte and compact-field tests remain.
Controller regressions reject nonunique source patches and changed coefficient
hashes. The allocation validates both backends and retains CPU profiles, source,
plugin/binary seals, data checksums, phase clocks and timestamped progress. No job
monitoring after submission; the ignored completion notifier remains outside Git.

The short local screening on the **HPC login Xeon Silver4516Y+**, Go1.27.3,
GOMAXPROCS2,50-ms benchmark target,shows all four cases faster with **zero allocations**:

| Slot width / tile edge | Earlier local loop | Blocked local loop |
|---|---|---|
|4 bytes /256 |171843 ns/op |62648 ns/op |
|4 bytes /2048 |21563178 ns/op |15348823 ns/op |
|8 bytes /256 |298603 ns/op |166233 ns/op |
|8 bytes /2048 |46562624 ns/op |17422249 ns/op |

These are a single short screening, not compute-node calibration or a confidence
bound. [Local preflight](local-preflight.json) preserves exact commands/output.
The paired allocation is necessary to determine benefit around both complete
coefficient operators; no complete database run is needed for this decision.

```sh
python3 -B -m unittest discover -s experiments/streaming-square-transpose -p test_controller.py
python3 -B experiments/streaming-square-transpose/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-square-transpose/slurm-%j.log experiments/streaming-square-transpose/run.sbatch transpose-01 --revision <full-commit>
python3 -B experiments/streaming-square-transpose/analyze.py
```

Expected results: `runs/transpose-01/`; reusable binary/data cache:
`.cache/liftrs/streaming-square-transpose/transpose-01/`.

## Submission97090

[Receipt](submission.json), [frozen-source preflight](submission-preflight.json).
Source `72f21e566724491e2c4947c4ae802d9a5cb1234b`.
Results: `runs/transpose-01/`; log: `slurm-97090.log`.
Frozen ordinary Go square/inverse/file/offset/error checks passed before submission.
Resources remain the admitted four cores/one H200/16 GiB host and guards above.
Ignored completion notifier registered; no scheduler/log monitoring or result claim.
