# Streaming-client bottleneck audit

STREAM-000, 2026-12-07. [Runnable analysis](analyze.py), [results](analysis.json),
[retained pprof summary](pprof-top.txt),
[next bounded comparison](../streaming-batch-cpu/report.md).
This reviews existing evidence, not a new performance measurement.

## Provenance and reproduction

Baseline review revision: bf5f18d. The source-producing CPU revision is
4f8041c78f7c6edb18ca108472a10a011a23e4be, job74253, HPCgnode17,
32 allocated cores/16 native workers/128 GiB requested RAM, s16,m2,t5,
K918672421,N2^32. [Original results](../encoding-table/runs/fill-02/cpu-disk-s16/results.json),
[phases](../encoding-table/runs/fill-02/cpu-disk-s16/workflow/disk/phases.json),
[profile](../encoding-table/runs/fill-02/cpu-disk-s16/workflow/disk/encode-0.pprof).
The analyzer checks recorded phase/profile SHA values and the exact historical
`disk.hpp`/`transform.hpp` Git blobs. Those measured disk implementations predate
the later split into disk_matrix/disk_online/file_io; provenance is not inferred
from current filenames. It does not reread large retained workspace payloads.

```sh
python3 -B experiments/streaming-bottleneck-audit/analyze.py
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off \
 .cache/liftrs/toolchains/go1.27.3-linux-amd64/go/bin/go tool pprof \
 -top -nodecount=12 \
 experiments/encoding-table/runs/fill-02/cpu-disk-s16/workflow/disk/encode-0.pprof
```

GPU evidence is the earlier matched small s10 host-backed CPU/CUDA job74129:
[reviewed results](../gpu-host-encoding/runs/online-01/analysis.json),
[resource/method report](../gpu-host-encoding/report.md).
Its shape/layout differs from the disk s16 run; comparisons are only within
that small matched case, not across the two experiments. No GPU speedup for
an SSD streaming client is inferred. No jobs or scheduler checks in this audit.

## Findings

| s16 measurement | Result | Interpretation |
|---|---:|---|
| Encoding wall time |36759.871 s (10 h12 min40 s) |Profiled mathematical encoding, excludes load/packing |
| Process CPU time delta |46215.600 CPU-seconds |About1.257 average process cores across the encoding, despite16 native workers |
| Rows |13707.998 s /37.29% |Large vector arithmetic phase; includes its file I/O |
| Columns and transposes |16307.535 s /44.36% |Combined phase; no independent transpose/native-arithmetic attribution |
| Taylor |6327.662 s /17.21% |Includes repeated dependent file reads/writes |
| Timed reads+writes |5838.190 s /15.88% |Nested in the phase totals above; includes serialization/range checks, not just SSD wait |
| File calls |137344658 reads /129293045 writes |Approximately267 million logical syscall attempts |
| Mean transfer size |30.32 KiB/read,6.71 KiB/write |Small fragments despite multi-TiB traffic |

**Batch starvation is directly visible in the measured source.** Tile65536
words equals a full row or column vector at s16. The vector loop dispatches
`min(workers, tile/vector_length)` jobs, so full transforms offer only one job
per batch. Prefix vectors offer one or two. The serial recurrence inside each
vector cannot use the other workers. This supports larger useful batches as a
first candidate, rather than assuming raw disk bandwidth dominates every phase.

A64 MiB four-byte tile would hold256 full s16 vectors and permit16 workers;
the old nested four-tile inventory would rise from1.125 MiB to256.125 MiB.
This increases private memory but remains well below the proposed4 GiB host pool.
At s18 the same tile holds32 eight-byte262144-word vectors. Available jobs are
not a measured speedup; cache, thread dispatch, dependencies and I/O still matter.
The [resource planner](../../encoding/liftrs-shared/streaming_plan.go) now exposes
these counts instead of silently reporting the configured worker count as capacity.

The write helper also splits every large contiguous write into≤64 KiB pieces.
Transpose blocks in the old small-tile case produce1 KiB fragments. Larger vector
batches alone do not eliminate those fragmentation constraints or Taylor rereads.
A conditional zero-cost-timed-I/O illustration would improve wall time only1.19x
if all other costs were fixed; this is not a general speedup bound, because a
better schedule can change concurrency and arithmetic as well as file traffic.

The Go profile agrees on approximately1.27 sampled CPU cores, but about73% of
samples appear in `runtime.cgocall`; it cannot identify individual native loops.
Use stage counters/source analysis here, not claims about exact native instruction
hotspots. Native sampling is justified only if needed after the batching comparison.

For matched s10 host-backed GPU work, CPU encoding took0.313–0.319 s and CUDA
1.606–1.617 s. Its first encode copied456069120 bytes H2D and128913404 bytes D2H
for a4194304-byte canonical output:139.47 times output size. Timed copies alone
were0.455 s. Repeated staging and Taylor transfers must be reduced; replacing
CPU kernels with GPU kernels without data reuse can make the complete run slower.

## Ranked next changes and explicit trade-offs

| Priority | Candidate | Benefit to measure | Memory/storage/setup costs and unknowns |
|---|---|---|---|
| 1 |Batch enough complete local vectors to use workers; reuse the native immutable plan |Remove the one-vector dispatch restriction; measure serial-vs-batched identical row operations |Candidate64 MiB tiles raise the four-host-tile inventory to256.125 MiB. No new full domains or SSD capacity; speedup unknown |
| 2 |Batch contiguous I/O and avoid64 KiB write splitting where safe; larger transpose blocks |Reduce syscall/serialization overhead without dropping endian/range validation |Larger bounded staging and possibly more resident source windows; physical I/O must be measured, not inferred from logical counters |
| 3 |Reuse dependent Taylor windows and GPU-resident tiles before transfer/writeback |Reduce multi-pass rereads and the139x small-case transfer amplification |Must respect sparse dependencies; additional cache/device buffers compete with the same caps; fewer passes not yet proved |
| 4 |Compare canonical ordering/packing before fixing the external-radix route |Avoid adding the modeled6.64 TiB at s18 if a better route is supported |Alternative scatter/sort layout can alter work-file extents and temporary bytes; update resource model before adoption |
| 5 |Optional public prefix-transform preparation/cache |Remove repeated public-code FFT work from the client |An additional eight-byte s18 half-domain spectrum is256 GiB. If added to the current artifact, cold transfer alone is~6.1 h at100 Mbit/s or36.7 min at1 Gbit/s, plus SSD space. Cold GPU use may lose; warm repeated encodes may gain. No artifact format change selected |

## First implementation and measurement

The new [planning-only API](../../encoding/liftrs-shared/streaming_plan.go) rejects
invalid widths/shapes/caps, accounts for nested/pinned/device buffers and reports
per-transform vector batch capacity. It neither creates work files nor implements
streaming encoding. CPU/CUDA plans share shape/ordering; neither native memory
nor contexts are initialized during planning. Tests cover failed admission,
wide cardinalities, constant-prefix no-ops, old one-vector starvation and zero
payload allocations at the full s18 count.

The next [bounded CPU batch experiment](../streaming-batch-cpu/report.md) isolates
priority1 on actual s16/s18 row lengths with the existing wide native kernels.
It compares byte-identical forward output and inverse recovery while changing
only available vector concurrency. This is cheaper and more informative than a
new full disk encode; it does not validate SSD traffic or CUDA. CUDA execution
and the shared streaming driver still follow the plan's checked tile contract.

The old~15-day s18 extrapolation is unchanged historical evidence, not a new ETA.
Its low CPU utilization exposes potential improvement but does not support a
numerical whole-encoding speedup before the component and integrated measurements.
