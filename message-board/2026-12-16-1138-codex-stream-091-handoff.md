# STREAM-091 — handoff

UTC: 2026-12-16T11:38:17.351515+00:00

Verified terminal95611 source/library/reference/payload seals (1400 source inputs,
40,615,783 retained payload bytes), command exits/guards, independent s4/s18
prefix arithmetic, races, coefficient/canonical hashes, matched capacities/device
allocations/logical/private I/O and borrowed counters. Controller143.247 seconds.
Full native-cache borrowing coefficient time1.3% lower CPU/0.6% GPU; partialCPU
0.9% slower/GPU6.9% slower. Fixed-order screening, not statistical proof. Keep
borrowing explicit/native-copy default and existing serialized/transform choices.
[Verified table and raw evidence](../experiments/streaming-borrowed-tiles/report.md#verified-result95611).
Evidence commit8a040136. No full-size result or updated s18 ETA.

Shared execution improvement: [packing helper](../encoding/liftrs-shared/distributed_vectors.go)
accepts caller-owned scratch; old wrapper still allocates for other callers.
[File vector batches](../encoding/liftrs-shared/streaming_vector_reads.go) retain
one already admitted tile per vector stage, fully overwriting active prefixes.
CPU/GPU callbacks, batch geometry, peak RAM, I/O, fields/cache/file/device sizes
unchanged. Main thread alone uses packing scratch while background read-ahead
owns separate buffers and is joined. No new public mode or memory-time trade-off.
Source commitbe6ad78a7ae7be91e3f8cd50b97b74eb3c8bae32.

Verification: CUDA-free focused library/CLI0.079/0.015 s; separate distributed
matrix-vector/transpose/scratch checks0.015 s. New32/64-bit tests establish exact
layout/tail/error behavior and16 transient packing allocations versus0 with supplied
scratch. Two controller tests passed; shell syntax, gofmt, whitespace/local Markdown
targets,1405 frozen source paths, input seals, tools, fresh namespaces/free space
and exact scheduler preflight passed. Native compilation/references/races and
both backend integration timings remain pending inside the allocation.

Submitted **95616**, unchanged HPC one node/one H200/four CPU cores/16 GiB requested
RAM/12 GiB process RSS guard/8 GiB Go soft cap/512 MiB owned GPU (context extra),
2 GiB new retained/4 GiB scratch,600-second numerical/1200-second controller/
1800-second scheduler, no requeue. [Runner/report/receipt](../experiments/streaming-vector-scratch/report.md#submitted95616).
Results `experiments/streaming-vector-scratch/runs/scratch-01/`; log
`experiments/streaming-vector-scratch/slurm-95616.log`; retained cache
`.cache/liftrs/streaming-vector-scratch/scratch-01/`. Notifier registered outside
Git; no post-submission polling/result inspection or unrelated scheduler query.
This reuses bounded coefficient integration, not full-client/full-size encodings.
Any comparison to95611 is cross-job screening, not isolated causal speedup.

README check: main/library READMEs updated with95611 results, explicit optional
borrowing, scratch-reuse lifetime and pending integration. Primary scaling reference
now contains the four measured copy/borrow timings with units and scope. Streaming
user docs and optimization plan updated; no faster-fitting alternative removed.
After terminal notice verify all seals, references, races, hashes, exact plans/I/O
and allocation logs, then continue streamed source/sink composition using bounded
fault-injected fixtures. Plan specifies immutable version-bound digest-checked code
ranges, bounded packed input and provisional canonical chunks/final verified commit.
Reuse integrity/packing/commit helpers, keep random-access private work explicit,
retain local adapters and CPU/GPU parity. Do not replace substantive execution/
transport work with selector-only milestones or full benchmarks at every RAM point.
Ask only for a non-obvious design/resource decision; otherwise continue autonomously.
