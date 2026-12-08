# Contiguous transpose I/O in complete s10 encoding

STREAM-021. **Complete CPU/CUDA validation passed93930.** [Runner](run.sbatch),
[configuration](run.py), [controller regression](test_controller.py),
[shared CLI controller](../streaming-client-cli/run.py), [analyzer](analyze.py),
[shared transpose](../../encoding/liftrs-shared/streaming_transpose.go),
[regressions](../../encoding/liftrs-shared/streaming_transpose_test.go).

## Method and source

Reuse genuine s10,t5,N1048576,K146641 preprocessing from verified82199, unchanged
code/support SHA and seed530019 dense message, exactly as
[93924](../streaming-client-s10/report.md#verified-result93924).
[Shared configuration](../streaming-client-s10/run.py) pins both artifact hashes,
paths and producing provenance; old caches read-only. Independent Go orbit/prefix/
array-FFT/canonical-map/bit oracle remains separate from production streaming code.
Input183302/output1310720 bytes, tightly packed10-bit values. No preprocessing.

Shared transpose now reads complete contiguous source rows together and writes
complete contiguous destination rows together, using the existing tile buffers.
Partial strided tiles retain row I/O. For a fixed schedule slot bytes, byte traffic,
layout computation, buffer capacity and progress totals are unchanged; actual
logical call counters change. Tests cover4/8-byte slots, full spans/read-only/write-
only coalescing, partial tail bands, round trips, exact calls/bytes, short/error/
complete-EOF cases, alias admission and offsets beyond4 GiB. Ordinary/native builds
remain independent of CUDA by default. Previous experiments retain producing counts.

Run the existing complete CLI CPU then CPU/CUDA, each ordinary dry-run first and
CGO-disabled completed-output recovery last, source/revision/input/commit/SHA/
profile/resource checks identical to93924. Explicit4 MiB tiles,1024 transpose edge,
8 fused levels; same32 MiB principal cap/8 MiB backend host reserve,512 MiB GPU cap/
64 MiB reserve,4 CPU workers, packed Taylor reads, bucket8/64 KiB tag/chunks/4 KiB
queues. At this size both transpose shapes fit whole, yielding one logical read
and write each; values still transpose in the existing bounded CPU layout loop.
No duplicate encoding algorithms or command API changes.

## Memory/time trade-off and limits

Preflight public planner: principal host25414663 bytes (24.237 MiB), unchanged
1 MiB managed reserve; GPU79691776 bytes (76 MiB) including64 MiB reserve; context/
runtime/filesystem cache extra. Relative to93924: **12 MiB more principal host
capacity and8 MiB more GPU capacity**, no extra transforms, workfile extent or
transpose byte traffic. Larger batches can change native/GPU call/transfer counts;
measure complete counters and latency rather than assuming a speedup. Schedule
remains explicit; no larger/slower schedule becomes a default. Workfiles16 MiB per
backend, local-file plan23445351 bytes, raw retention under64 MiB plus binaries/
plugin. Exact actual ownership/RSS must be recorded separately from these plans.

Existing approved HPC1 H200,4 cores/16 GiB requested RAM,12 GiB process RSS guard,
8 GiB Go soft cap,512 MiB aggregate owned-device cap,2 GiB new cache/4 GiB scratch,
20-minute controller/30-minute scheduler. Go1.27.3/GCC14.2.0/CUDA12.9.1 sm90.
Reference120-second/CLI300-second cutoffs have ample93924 measured headroom;
controller estimate1–4 minutes excluding queue (projection). Retain phase/native
logs, profiles and completed results. No extra kernel/synthetic/sanitizer suite
for a storage-only change. Numerical restart/remote/full s16–18 remain unvalidated.

CLI includes preflight/profile flush; API includes source scan/setup, encoding
excludes them. Go array reference/build/hashes are outside CLI clocks and inside
controller/RSS. Warm fixed-order profiled HPC NFS, not SSD/laptop/consumer-GPU data.
93924 is a prior measured baseline, not a contemporaneous repeated pair; both I/O
coalescing and explicit tiles change. Counter reductions are exact; a time change
cannot isolate those two effects or establish a universal/full-size speedup.

```sh
python3 -B experiments/streaming-file-transpose/test_controller.py
python3 -B experiments/streaming-contiguous-io/test_controller.py
python3 -B experiments/streaming-contiguous-io/run.py --check
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-contiguous-io/slurm-%j.log \
 experiments/streaming-contiguous-io/run.sbatch io-01 --revision COMMITTED_REVISION
```

After terminal notice, reconcile frozen source/reference/packed output/commit/
profile/resource evidence; compare whole pipeline times, transpose/call/traffic
counters and actual memory with93924. Update the primary scaling reference before
selecting the next bottleneck or a larger complete shape within resource admission.

## Submission93930

[Immutable receipt](submission-io-01.json), source2131537e,
1121 committed inputs and retained code/support hashes passed preflight.
[Results](runs/io-01/), [Slurm log](slurm-93930.log), raw retained data
`.cache/liftrs/streaming-contiguous-io/io-01/`. Existing admitted limits unchanged;
actual reference/encoding/memory/runtime results verified below. Estimate1–4 minutes
after start excluding queue. Register ignored notifier and yield, no agent polling.

## Verified result93930

[Independent analyzer](analyze.py), [analysis](runs/io-01/analysis.json),
[saved results](runs/io-01/results.json), [comparison script](compare.py),
[93924 comparison](runs/io-01/comparison.json), [profiles/logs](runs/io-01/).
All1121 frozen source inputs,43633433 raw retained bytes, independent Go output,
source/input/commit/profile/resource checks pass. Both tightly packed1310720-byte
outputs match93924 and the independent bit oracle; ordinary recovery passes.
Controller74.298 seconds includes builds/reference/checks, outside CLI clocks.

| HPC backend | Initial CLI runtime | Encoding runtime | Setup runtime | Ordinary recovery CLI runtime | Sampled peak process-group RSS | Owned GPU memory |
|---|---|---|---|---|---|---|
| CPU,4 workers |1.52326 seconds |1.47716 seconds |0.00342 seconds |0.03240 seconds |53.441 MiB |0 MiB |
| CPU/CUDA,1 H200 |1.58827 seconds |0.56654 seconds |0.98340 seconds |0.03343 seconds |167.023 MiB |12.093 MiB |

Backend-owned host capacities244.242/256.234 KiB; runtime/context/cache extra.
Principal plan24.237 MiB plus1 MiB managed reserve; GPU plan76 MiB includes64 MiB
reserve. Work storage16 MiB/backend unchanged; all raw retained payloads41.612 MiB.
These are distinct measures; unsampled short-process RSS is not zero RAM.

Coefficient read calls15157→488 and write calls14510→97 for both backends;
read bytes170568140 and write bytes105893888 are identical. Transpose runtime
CPU0.33222→0.08200 seconds, GPU0.36475→0.08345 seconds. Encoding CPU1.71567→1.47716
seconds, GPU0.83598→0.56654 seconds. This is a prior baseline with both tile size
and storage coalescing changed, not a contemporaneous repeated/isolated speedup.
The extra bounded memory is explicit; resident/scheduling defaults unchanged.

GPU Taylor runtime0.23796 seconds now exceeds transpose0.08345 seconds and combined
rows/columns0.08857 seconds. Next [matched fusion schedules](../streaming-taylor-schedules/report.md)
compares8 vs10 fused Taylor levels with identical tiles/caps/code/message. It trades
remaining GPU-window/file work for CPU block work, with no additional buffer or
workfile capacity. Runtime effect is unknown; no new default until measured.
Full s16–18 streaming/remote adapters/numerical restart remain unvalidated.
