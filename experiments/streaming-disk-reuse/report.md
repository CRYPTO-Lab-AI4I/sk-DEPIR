# Optional streaming disk reuse: shared CPU/CUDA prototype

STREAM-029. **Implemented prototype, validation pending.** No passing encoding or
large-size result is claimed. [Plan](../../docs/encoding-scaling.md#stream-019-implementation-sequence-after-the-disk-audit),
[capacity/audit](../streaming-workspace-study/report.md), [runner](run.py),
[Slurm wrapper](run.sbatch), [integration test](../../encoding/liftrs-shared/streaming_disk_cuda_test.go).
Submitted **94467**, pinned source `2574b7ae93f939e03b9562b0cc4e7a1651cb76a6`.
[Submission receipt](submission.json), [results destination](runs/reuse-01/),
[Slurm log destination](slurm-94467.log). These destination links may not exist
until the worker starts. No scheduler state or results inspected after submission;
local completion notifier registered outside Git.

## Implementation and invariants

[In-place storage movement](../../encoding/liftrs-shared/streaming_inplace.go)
reuses the existing [transform schedule](../../encoding/liftrs-shared/streaming_fft.go)
and prefix/full arithmetic callbacks. Square tile pairs are read before overwrite;
2:1 rectangles transpose two squares and cycle-shuffle whole rows (inverse in the
opposite order). Only row-level flags, two tiles or two row buffers are needed.
Region guards protect sibling prefix operands. No FFT/product is repeated.

[Consuming output](../../encoding/liftrs-shared/streaming_consuming.go) reads each
coefficient once in descending file order, tags it with the original native
mapping, retains parity and truncates its consumed suffix before routing records.
A fixed-chunk log carries full 64-bit tags; SHA-256 binds each complete chunk.
Stable node IDs and a slot-owner array permit tail relocation when a chunk is
consumed, with no sparse holes. Validate checksum, bucket ownership, counts,
range and duplicate/missing keys before packing; recheck source files before the
managed publication boundary. Errors leave partial private work and provisional
output; no numerical restart is claimed. Original code/message caches stay intact.

Public selection is `StreamingClientOptions.DiskMode="reuse"`, or
`pir-encode -config recipe.json -disk-mode reuse`. Bucket output and power-of-two
chunk/transpose sizes are required. Empty/standard mode retains the existing path.
CPU and optional CUDA share storage logic. CUDA is not required by ordinary builds.

## Resource and runtime trade-offs

New working payload projects 32/128/512 GiB at s16/17/18 versus 64/256/1024 GiB.
No full-size validation. Byte/dense packing is NOT implemented here. Native slots
and source artifact formats remain unchanged. The client plan conservatively adds
whole cache/input/output/metadata rather than removing output staging on speculation.

Queue/index cost is explicit: per-bucket chunk buffers, 64 bytes reserved per
chunk (48-byte Go node plus 8-byte slot owner, with spare), four bucket counter/link
arrays, one base-value bucket, input/tag tiles, two relocation buffers and packed
output buffer. FFT row flags are separately admitted. Allocator/heap/file cache and
CUDA context are additional, guarded by whole-process/resource limits.

Prefix rectangle movement adds a complete read/write per transpose, up to 3 TiB
aggregate I/O at s18 with native slots. Tail relocation moves at most one chunk per
release; removing the old unpartitioned-tag stream saves I/O, but hashes, indexing
and tile-stride changes add CPU/file calls. Full runtime and physical allocation
are unknown. No faster-mode/default claim follows from capacity projections.
Consume-mode planned ordering traffic is unknown (zero sentinel); execution counts
all logical calls/bytes. Peak counters sum live file extents, including provisional
packed output, not filesystem block allocation or snapshots.

## Bounded validation and methodology

HPC: one H200, 4 CPU cores, 16 GiB requested host RAM, 12 GiB process RSS guard,
8 GiB Go soft cap, 512 MiB aggregate owned-device cap, 2 GiB new cache and 4 GiB
scratch. Controller 20 minutes, worker 10 minutes, scheduler 30 minutes. Existing
streaming validation subset, no resource increase. Binaries/source snapshots,
preprocessing/oracle fixtures and profiles are preserved in the named cache.

Reuse the admitted controller and wrapper/module pattern. Preflight executable,
working/source/input paths and CUDA compiler in the allocation; snapshot the pinned
Git revision. Build errors stop before GPU tests. Expected input/data payload below
256 MiB; build artifacts stay under the 2 GiB cache guard. No s14 or larger run.

- Unit regressions: byte transposes/inverses at 4/8-byte widths and nonzero guarded
  offsets, 32/64-bit arithmetic versus scalar Horner/product oracles, malformed
  output/short sink/checksum failures, allocation-free s16–18 ledgers, CLI selection.
- Genuine small complete encoding: s4/s6, standard/reuse and CPU/CUDA, immutable
  code/message and independent packed oracle. Compare final hashes, phase clocks,
  host/device ledgers and logical I/O; no fixture restores between encoding stages.
- Transform comparison: s16/s18 arithmetic fields on dimension 10/11 domains
  (1024/2048 elements), square/2:1, forward/inverse, CPU/CUDA and standard/reuse.
  The existing resident oracle is supplemented by small scalar CPU checks.
- Managed CPU fresh execution and completed-output recovery, plus CGO-disabled
  planning/storage tests and CLI dry-run. No unfinished arithmetic recovery test
  can turn consumed intermediate values into a valid restart.

Keep timestamped phase/progress logs and completed-case JSON before subsequent
phases. One profiled invocation per setting is correctness/diagnostic evidence,
not an unprofiled latency baseline or a laptop/SSD performance measurement. Source
verification/backend setup/fixture creation are separately reported; encoding
includes actual storage movement and provisional output writes, with sink fsync
at the enclosing client boundary. Build/fixture/verification/profile summaries
are included in complete job/controller timing. No estimate from kernel time alone.

```sh
python3 -B experiments/streaming-disk-reuse/run.py --check
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-disk-reuse/slurm-%j.log \
 experiments/streaming-disk-reuse/run.sbatch reuse-01 --revision <commit>
```

Runner preflight (`--check`), shell syntax (`bash -n`), Go formatting and
`git diff --check` passed during preparation. Prior matched API integration used
21.4 seconds CUDA build, 28.9 seconds native build and 3.8 seconds small CPU/CUDA
work ([recorded evidence](../streaming-client-api/runs/api-01/results.json)); the
new suite retains existing 180/420/615-second phase bounds and controller headroom.
No extra calibration job is needed for these small existing workload shapes.
Actual Go/native/CUDA/ordinary-build execution awaits the submitted validation;
no benchmark result is implied. After the completion notice, inspect saved receipts,
logs, cases, profiles and hashes once, update the primary reference, then choose a
representative size within the existing budget before implementing packing.
