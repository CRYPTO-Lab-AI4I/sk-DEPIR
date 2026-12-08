# Bounded file transpose

STREAM-007. **90706 passed independent source/file/profile review.** [Receipt](submission-transpose-01.json) pins
the producing revisionf97bff2. This is a storage-layout component, not a full s16/s18
transform, encoder or GPU measurement.

## Implementation

[Shared plan/executor](../../encoding/liftrs-shared/streaming_transpose.go),
[coordinate/error/overflow tests](../../encoding/liftrs-shared/streaming_transpose_test.go),
[worker and file preflight](../../encoding/liftrs-shared/streaming_transpose_bench_test.go),
[controller](run.py), [Slurm runner](run.sbatch), [controller regression](test_controller.py).

An allocation-free plan checks shape,4/8-byte slot width, signed64-bit file
extents, two-tile host buffer cap and logical I/O calls/bytes. Execution reads a
rectangular tile in row runs, transposes slot bytes in bounded cache blocks,
and writes output column runs. It reads/writes each slot once, uses no full
coordinate/index map, and retains no domain-sized payload. Source and output
are separate stores. Real-file inode aliases and truncated input are rejected
before writes; other ReaderAt/WriterAt implementations must preserve disjoint
backing stores. Short I/O and injected failures return partial-output errors.
No output is published or implicitly checkpointed; caller owns final fsync.

This is shared storage machinery for CPU and optional GPU schedules, not a
second encoding algorithm or CUDA dependency. It preserves canonical slot bytes
and assumes upstream provenance/field checks; it does not validate field values,
perform FFT arithmetic or pack s-bit records. Full scalar byte coordinate checks
and inverse tests include odd shapes and offsets beyond4 GiB without allocating
large files. ReaderAt's complete-read-with-EOF case is tested explicitly.

## Question, shapes and trade-off

Compare256×256 tiles (the old65536-word disk-buffer capacity) with2048×2048 tiles on the **same2048×4096** rectangle, at both
slot widths. This shape is a bounded layout workload, not either complete s16
or s18 domain. One synchronous I/O worker; memory layout work is CPU-only.

| Slot width | Input/output file each | Small workspace (two tiles) | Batched workspace (two tiles) | Small read+write calls | Batched read+write calls |
|---|---|---|---|---|---|
|4 bytes |32 MiB |512 KiB |32 MiB |32768+32768 |4096+4096 |
|8 bytes |64 MiB |1 MiB |64 MiB |32768+32768 |4096+4096 |

**Explicit memory–time trade-off:** batched layout needs more RAM but plans8×
fewer calls. Both modes read and write identical bytes, with no extra file pass,
GPU transfer, persistent file or arithmetic. Larger tiles are within the proposed
client buffer cap; a constrained client can explicitly choose smaller tiles.
Measured runtime is below; the planned call ratio alone was not a speedup claim.
No existing encoding default/backend is changed or slower mode auto-selected.
An admitted matrix/tiling plan is explicit; future driver must select using
complete measurements and leave headroom for runtime, metadata and OS cache.

Input values are direct deterministic SplitMix-style functions of global index,
masked to32 or36 bits to match typical extension slots. These public fixtures
are not secret randomness. Generate/write/fsync input in64 KiB chunks. During
readback, independently regenerate each expected output coordinate in bounded
chunks; no full reference matrix is allocated. Two reversed-order repeats per
width/mode must have identical SHA-256 outputs. Test suite uses a smaller odd
rectangle to preflight exactly the same file worker before allocation.

## Resource admission and timing

Use a subset of the admitted16-core CPU ceiling: one HPC node,4 allocated cores, one active
synchronous I/O/layout worker (Go runtime additional),16 GiB requested RAM,
12 GiB process RSS guard/8 GiB Go soft cap,2 GiB new cache/4 GiB scratch,
10-minute test/20-minute controller/30-minute scheduler. **Zero GPUs.** No new
resource approval or larger budget. Go1.27.3, `CGO_ENABLED=0`, `GOMAXPROCS=4`; ordinary build needs
no C++/CUDA/MPI. GCC module in wrapper follows the validated launcher environment.

Maximum explicit transpose payload workspace64 MiB plus small validation/I/O
buffers. Retain one input and four outputs/width:480 MiB total, outside Git under
`.cache/liftrs/streaming-file-transpose/transpose-01/data/`. Runtime/heap-retention
and OS page cache are separate from logical live buffers; complete sampled
process RSS is guarded and reported. File extents, profiles and build caches
remain inside storage caps. Failed partial outputs are retained, never published.

Sample latency includes two-tile allocation, all read/layout/write operations,
progress-callback overhead and final fsync. File create/close, input generation,
SHA/coordinate readback, setup/build and profile reporting are outside sample
latency but inside controller time. Record read/layout/write/sync separately,
plus logical call/byte counts. Logical calls are not physical disk requests;
physical cache traffic is unknown. Source generation/readback warms the source;
record `df -T`, clearly labeling shared HPC NFS versus local SSD if applicable.
No laptop/NVMe/full-size ETA follows from shared filesystem timings.

Worker emits timestamped phase/tile completion counters, updates at most every
30 seconds plus boundaries, and separates tiles-written from final fsync and
verified output. Controller resource observations are not forward progress.
Retain Go CPU profile; timings are profiled diagnostics, not latency baselines.
Pure Go test framework flushes the profile on normal completion; controller
retains completed first-width JSON and partial files after failures. A forced
kill can interrupt profile finalization. No separate calibration job is needed:
small file preflight plus known65536-call/memory bounds budget the admitted suite
with headroom; hard deadlines and partial evidence remain active.

## Reproduction and evidence

```sh
python3 experiments/streaming-file-transpose/test_controller.py
python3 experiments/streaming-file-transpose/run.py --check
CGO_ENABLED=0 go test ./encoding/liftrs-shared \
  -run '^TestStreaming(FileTranspose|TransposeFileWorker)' -count=1 -timeout=20s
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-file-transpose/slurm-%j.log \
  experiments/streaming-file-transpose/run.sbatch transpose-01 --revision COMMITTED_REVISION
```

Receipt/results are retained here under `runs/transpose-01/`; controller
verifies pinned source, paths/environment, sample/coordinate/hash coverage,
planned buffer/call/byte counts, every retained file size/SHA and nonempty profile.
Regenerate with the pinned command and a fresh namespace. Submit then hand off;
no agent monitoring or other-job polling.

Next: use this result to choose tiling under the admitted memory cap, then compose
Taylor groups/high-level windows and vector stages with file transposes. Reconcile
complete I/O/call/pass counts and buffers before advancing to an integrated FFT.

## Submission90706

[Immutable receipt](submission-transpose-01.json), sourcef97bff2, fresh
`runs/transpose-01/`, [Slurm log](slurm-90706.log).4 CPU cores/16 GiB requested
host RAM/zero GPUs within existing CPU memory/storage/deadline limits. Exact
pinned source preflight passed1010 inputs. Ordinary Go correctness/file-preflight,
controller, vet and syntax checks passed before submission. Source and receipt
are committed separately; no agent monitoring. Submission is not success.

## Verified result90706

[Receipt](submission-transpose-01.json), [review script](analyze.py),
[analysis](runs/transpose-01/analysis.json), [raw results](runs/transpose-01/results.json),
[samples](runs/transpose-01/cases.json), [CPU profile](runs/transpose-01/cpu.pprof),
[profile summary](runs/transpose-01/profile.log), [filesystem](runs/transpose-01/filesystem.log),
[Slurm log](slurm-90706.log). Review with `python3 experiments/streaming-file-transpose/analyze.py`.

Pinnedf97bff2,1010 build inputs and480 MiB retained input/output hashes independently
verify. Coordinates, inverse/unit checks, sample coverage, planned I/O/buffers and
all command exit/guard checks pass. Controller41.684 s; worker16.110 s; sampled
worker RSS151.555 MiB. HPC4 allocated CPU cores, one synchronous I/O/layout worker,
16 GiB requested RAM,zero GPUs, warm shared **NFS**. Go CPU profiling enabled.

| Slots/input size | Small256×256 complete time | Batched2048×2048 complete time | Paired component improvement | Workspace trade-off |
|---|---|---|---|---|
|4 bytes /32 MiB |0.938–1.496 s |0.118–0.122 s |7.69–12.68× |512 KiB→32 MiB |
|8 bytes /64 MiB |3.905–3.973 s |0.164–0.166 s |23.84–23.96× |1 MiB→64 MiB |

Bytes stay identical (one whole input read/output write); logical I/O calls fall
65536→8192. At8-byte width the main reduction is write time3.70–3.76→0.029 s;
layout costs remain0.075–0.078 s. At4-byte width larger-tile layout is slower,
0.069–0.074 versus0.038 s, but complete time improves decisively. Final fsync is
included, setup/input generation/hash checks outside sample clocks. Two reversed
profiled samples on warm NFS do not establish SSD/laptop behavior or a full-size
speedup. Profile CPU seconds overlap validation and native/syscall activity.

**Decision:** retain the larger file tiles for the admitted fast schedule; keep
smaller tiling explicit when larger buffers cannot fit. This is a measured RAM
increase for lower complete time, no extra pass/file/bytes/GPU transfer. No
existing encoder defaults change. Continue [shared file FFT integration](../streaming-file-fft/report.md)
with identical stage order across CPU and explicit CPU/CUDA compositions.


STREAM-021 implementation update: complete contiguous row bands now use one
read/write per existing tile instead of one per row. Current runner expectations
reflect that change, while the independent analyzer reads the producing revision's
verifier to preserve90706's original counters and methodology. Its saved results
are historical and are not rewritten as measurements of the new implementation.
The [complete s10 follow-up](../streaming-contiguous-io/report.md) measures the new
storage calls; buffers/byte traffic/arithmetic are unchanged for a fixed schedule.
