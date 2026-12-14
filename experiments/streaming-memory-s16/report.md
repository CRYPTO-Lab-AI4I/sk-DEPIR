# Full s16 CPU/GPU memory-schedule comparison

STREAM-082, December14,2026. **Deferred by the user; no jobs submitted.**
The active work is the [RAM-retention/cost-model plan](../../docs/streaming-optimization.md#ram-budget-driven-execution-stream-083),
using microbenchmarks instead of a full encoding at every memory point.
The following proposal is retained for provenance, not current resource admission.
[Shared preset/runner](run.py), [CPU wrapper](cpu.sbatch), [GPU wrapper](gpu.sbatch),
[header-only preflight](preflight.py), [saved resource plans](preflight.json),
[controller/compatibility tests](test_controller.py), [analyzer](analyze.py),
[shared CLI harness](../streaming-client-cli/run.py),
[verified vector-limit gate95028](../streaming-vector-limit/report.md#verified-result95028).
A future submission receipt must pin the final complete source revision.

## Decision and controlled settings

95028 passed complete s18-field subdomain CPU/GPU checks with2.18%/5.67% lower
transform time when larger storage/fusion kept64-MiB vector batches. A full comparison was proposed; the user instead prioritized implementing RAM-backed
intermediates and measuring their cost curve. No automatic default change follows.
Use s16 first as the less costly complete-pipeline gate;32-bit arithmetic is not
full wide s17/18 validation. Later full wide results still require their own work.

Full s16/m2/t5,N4294967296,K918672421,seed71. Reuse sealed94747 input/oracle/profile,
read original GPU preprocessing read-only;no new discovery or reference encoding.
Same input,code,canonical oracle,source revision and four CPU workers for all cases.
CPU-only builds use C++ kernels without CUDA;GPU job uses one H200 and GPU blocks.
Separate jobs, proposed **GPU first then CPU**, not concurrent disk-heavy runs.

| Setting, same on both backends | Prefix tile / fusion | Full tile / fusion | Vector batches |
|---|---|---|---|
|baseline|64 MiB /9|64 MiB /8|64 MiB (16777216 native32-bit values)|
|full-tile|64 MiB /9|128 MiB /9|Same64 MiB|

Keep byte fields/records,reuse,coalesced reads,small2^20-word Taylor batches,
edge2048,scalar vector layout,full clearing,synchronous I/O and output queues fixed.
Only full-transform storage tile/fusion changes. The asymmetric setting fits the
complete client's512-MiB device cap;128/128 MiB would require576 MiB and is not
silently enabled. CPU uses the same asymmetric setting for a matched backend
comparison;this does not claim it is the fastest CPU-specific configuration.

The shared harness now supports explicit `prefix_tile_bytes`, `vector_words` and
`prefix_vector_words`;defaults preserve old recipes. One `client_options` mapper
is reused by actual execution and preflight, avoiding a second configuration
implementation. Historical95011 six generated recipes match exactly as JSON
objects;historical verifier still passes and rejects prefix/vector drift.
Each admitted job will perform ordinary header-only plan, fresh profiled encoding,
full output/oracle/source/commit checks and ordinary no-CUDA completed recovery
per setting. Save each case/profile before the next,retaining partial evidence on
failure. No unfinished-transform restart;deadlines do not add checkpoint capability.

## Resource and storage proposal

[Actual header-only plans](preflight.json) used the original retained s16 code
header,ordinary current Go CLI,no payload hash scan or native/CUDA load. Planning
binary source revision is recorded in that JSON;no Go numerical code changed in
this work. All4 plans use **1121.688 MiB principal+managed host**,20 GiB work
including growing/final8-GiB output. The output phase currently dominates this
peak,so the larger transform fits the existing host envelope. This is not a
measured RSS minimum or runtime gain. Runtime,allocator,page-cache/context extra.

| Proposed per job | CPU-only | GPU-assisted |
|---|---:|---:|
|Nodes /CPU cores /requested RAM|1 /4 /16 GiB|1 /4 /16 GiB|
|Process RSS /Go soft /library-buffer cap|12 /8 /2 GiB|12 /8 /2 GiB|
|GPU /owned cap|0 /0|1 H200 /512 MiB,context extra|
|Planned device,baseline→new|0→0|320→448 MiB,reserve-inclusive|
|New retained data cap /scratch|**48 GiB** /4 GiB|**48 GiB** /4 GiB|
|Per-encoding CLI /controller /scheduler deadline|12 /30 /36 hours|6 /16 /20 hours|

Deadlines leave substantial headroom;they are not expected runtime or promised
bounds. Plan CPU pair roughly **6–12 hours**,GPU pair roughly **2–4 hours**,including
checks/recovery but excluding queue time. CPU estimate uses full s17 CPU20h38m
scaled down and earlier s15 CPU53m58s,not a measured full s16 CPU baseline. GPU
reference full s16 GPU-block encoding51m58s has different field/read settings;
new complete timing remains unknown. CPU resource requests do not reserve a GPU.
No fixed speedup is assumed from the2.18%/5.67% subdomain means.

Each job copies one8-GiB benchmark oracle and reuses the1.711-GiB packed input,
retains first8-GiB result while second20-GiB work/output peak is active: **37.711 GiB**
new payload plus1-GiB binary/profile margin,below48 GiB. Final benchmark data about
25.711 GiB/job. Original public code~19.422 GiB is borrowed read-only,not a new copy;
it remains part of total deployment storage. This benchmark oracle/extra result
is not client-required data. Two sequential jobs have at most one active node,
4 CPU cores,16 GiB requested RAM and1 GPU;retained caps total96 GiB across both
jobs (estimated sequential peak~63.4 GiB new data plus margins). Existing useful
code/caches/profiles are preserved. No enlarged RAM/VRAM cap or full s18 allocation.

**Admission pending:**current bounded envelope has2 GiB new retained data and a
30-minute scheduler cutoff. This proposal raises retention to48 GiB/job and uses
long deadlines. Historical full-s16 jobs used similar storage,but this new proposal
is explicitly not treated as admitted merely because capacity fits. Obtain agreement
for the two sequential jobs before submission. Exact scheduler checks and immutable
source/input-path/fresh-namespace/free-space preflight follow approval. No job IDs
or automatic completion notifiers exist for these prepared jobs yet.

## Verification and reproduction

Two new controller regressions passed:matched phase geometry/backend isolation,
CPU/GPU deadline/storage caps;historical recipe equality and rejection of changed
prefix tile/vector limit. Existing small memory-client/layout controller tests
passed. Shared recipe extraction changes no prior mapping. No numerical kernel
changed;95028 already validates both backends and ordinary recovery/source binding
for the limit. No repeated broad microbenchmark or sanitizer suite.

The header-only preflight builds an ordinary CLI from an unchanged committed Go
source tree,injects its full revision,checks small retained reference metadata and
file extents,then invokes4 dry plans with the same shared recipe mapper. It opens
no input/output or CUDA library and creates no session. Large source/payload hashes
are checked inside the future admitted allocation,not interactively. Saved paths
under the preflight temporary directory describe planning only,not runnable GPU
plugins or actual destinations.

```sh
python3 -B -m unittest discover -s experiments/streaming-memory-s16 -p test_controller.py
python3 -B experiments/streaming-memory-s16/preflight.py
python3 -B experiments/streaming-memory-s16/run.py --backend cpu --check
python3 -B experiments/streaming-memory-s16/run.py --backend cuda --check
# Only after resource admission and exact scheduler preflight:
sbatch --parsable --output=experiments/streaming-memory-s16/slurm-gpu-%j.log experiments/streaming-memory-s16/gpu.sbatch cuda-01 --revision <full-commit>
# After completion notice and evidence review, within the same agreed proposal:
sbatch --parsable --output=experiments/streaming-memory-s16/slurm-cpu-%j.log experiments/streaming-memory-s16/cpu.sbatch cpu-01 --revision <full-commit>
python3 -B experiments/streaming-memory-s16/analyze.py cuda
python3 -B experiments/streaming-memory-s16/analyze.py cpu
```

Expected results `runs/cuda-01/` and `runs/cpu-01/`;cache
`.cache/liftrs/streaming-memory-s16/<name>/`. Go1.27.3/GCC14.2/CUDA12.9.1 on HPC
warm NFS;no laptop/SSD/network/consumer-GPU projection. Phase/pass/block/byte logs
flush roughly30–60s with resource observations;profiles/reusable caches retained.
Long jobs are handed off without agent polling. Independent saved-file checksums
must finish before calling results verified;record memory-time-I/O trade-offs and
update the main reference before promoting any setting or proceeding to full s17.
