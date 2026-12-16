# Typed native coefficient workspace

STREAM-089, December16,2026. **Submitted95609; native CPU/GPU timings pending.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller tests](test_controller.py),
[typed storage](../../encoding/liftrs-shared/streaming_native_workspace.go),
[ordinary tests](../../encoding/liftrs-shared/streaming_native_workspace_test.go),
[CPU/GPU coefficient and independent prefix fixture](../../encoding/liftrs-shared/streaming_workspace_cuda_test.go),
[host storage probe](../../encoding/liftrs-shared/streaming_native_workspace_profile_test.go).
Source revision, resource preflight and result locations are pinned by the
submission receipt when submitted. This extends the [verified serialized
workspace95592](../streaming-workspace/report.md#verified-result95592), reusing
its runner and independent retained s10 code/input/canonical output oracle.

## Implementation and resource trade-off

Explicit pipeline `ResidentFormat: native` / CLI `-resident-format native` keeps
32/64-bit arithmetic arrays instead of serialized bytes. Cached typed reads/writes
copy directly; uncached words use existing checked field codecs. Views share one
allocation across preparation, five FFTs, products and promotion. Final flush uses
bounded staging and writes the existing packed representation before output sorting.
No arithmetic duplication, extra whole-domain conversion array, CUDA requirement
for ordinary builds, disk extent reduction or output-layout change.

Actual host capacity rounds down to whole native words, clips to N values and is
charged throughout admission in addition to existing phase buffers/metadata/reserves.
At s10, matching coverage costs4 versus3 bytes per value (+33.3% cache RAM); at s18,
8 versus5 (+60%); at s16 both use4. Equal RAM therefore retains fewer packed-field
values (s18:37.5% fewer), potentially increasing backing reads/writes. Native cached
values avoid repeated packed conversion; actual runtime benefit remains unknown.
Serialized pipeline and transform-scope alternatives remain selectable; defaults
are unchanged. Serialized95592's partial-cache CPU regression demonstrates why
coverage and all coefficient operations must be included in this comparison.

Typed adapters check bounds, alignment, word widths and field values before
mutation. Partial raw reads/padding errors preserve typed destinations. Packed
uncached writes use owned staging because the ordinary endian helper may return
a caller-word alias; compaction must not modify the source. Byte views preserve
padding checks and cannot bypass the RAM owner through raw physical access.
Write-before-read avoids initial loading. Dirty flush errors prevent publication;
failed work is not a restart checkpoint. A mutex and existing read-ahead joins
preserve ownership; no new asynchronous operation or unsafe cast is introduced.
Full-width field-byte copies avoid redundant per-byte codec loops on either backend;
packed fields retain validation. `ResidentBytes` counts actual RAM; cached and flush
counters count serialized backing bytes. See [API/flags](../../docs/streaming-client.md#typed-native-ram-values).

## Measurement design

Four CPU workers, one H200 for GPU-assisted samples, reuse storage, byte backing
fields/output records, coalesced Taylor reads, fusion8, edge512, small default
Taylor batches and GPU blocks for CUDA. Same genuine s10 code/input from95580;
no expensive preprocessing or new reference generation. Six choices per backend:

| Choice | RAM | Purpose |
|---|---:|---|
|serialized-partial|0.75 MiB|Partial baseline|
|native-partial-budget|0.75 MiB|Same RAM, fewer cached values|
|native-partial-coverage|1 MiB|Same cached values as baseline|
|serialized-full|3 MiB|Whole domain baseline|
|native-full-budget|3 MiB|Same RAM, partial coverage|
|native-full-coverage|4 MiB|Whole domain, same cached values|

Coefficient timers include preparation, five transforms, two products, promotion,
final cache flush and fsync. Backend setup is timed separately. Canonical output
construction/oracle verification and retained coefficient copies are outside the
coefficient interval. All twelve samples must match independent coefficient and
canonical-output hashes, logical I/O and device allocations. Whole-domain choices
must have zero private backing reads and a single3-MiB final serialized extent
(the native flush may use several bounded writes). No full-client latency claim.
Raw `Resident` covers the private coefficient sequence; total logical I/O also
includes immutable inputs. The analyzer normalizes complete private backing traffic,
not physical hardware I/O, and reports equal-budget and equal-coverage comparisons.

Independent quadratic prefix convolution checks s4/s18 fields, both CPU/GPU
arithmetic, native/packed backing layouts and cached boundaries through both operand
views. Ordinary tests cover mixed cached/file words, byte views, endian staging,
invalid values, short reads, flush failures, concurrency and host admission. Public
source binding/recovery includes pipeline-native storage. Focused race checks run
inside the admitted allocation. CUDA results remain pending until execution.

A separate **host storage component probe**, common to both backends, performs32
read/modify/write passes over2^20 values in s16/s18 widths (tile2^16). Compare
serialized-full, native-budget and, when widths differ, native-coverage. Keep
population and final independent readback outside timers; report repeated passes
and passes+flush/fsync separately. Resident counters include population and must
not be interpreted as timed-only traffic. Even pass count restores original values;
uncached readback must match every word. This isolates representation overhead,
not full-width polynomial encoding or a consumer CPU/GPU projection. Fixed-order,
profiled warm HPC storage samples screen choices; they are not statistical bounds.

## Budget, checks and reproduction

Unchanged HPC admission: one node, one H200, four CPU cores,16 GiB requested RAM,
12 GiB process RSS guard,8 GiB Go soft cap,512 MiB owned GPU cap (context extra),
2 GiB new retained cache,4 GiB scratch,600-second numerical test plus15-second
shutdown,1200-second controller and1800-second scheduler, no requeue.
Go1.27.3/GCC14.2.0/CUDA12.9.1(sm90). Previous95592 controller took168.617 s for ten
coefficient samples, references and race checks. Twelve samples plus the five
small host cases are expected to fit3–10 minutes, an estimate rather than a bound.
Completed samples/profiles persist before later checks; retained source/inputs,
coefficients, outputs and host files remain outside Git. Small logs/JSON/profile
are committed after verification. Counted native phases and host pass progress,
periodic resource observations and automatic guards remain active; no agent polling.

Focused ordinary Go tests passed: library0.077 s and CLI0.014 s with CUDA disabled.
Two native-controller and two shared-controller tests passed. Shared95592 analyzer
reverified frozen source, independent reference, native library and payload seals.
Local checks also include gofmt, whitespace, Markdown targets and wrapper syntax.
Before submission verify the exact frozen source, input hashes, executable tools,
fresh cache/results paths, free space and scheduler request. Native compilation,
reference/race/component execution belong to the admitted allocation.

```sh
python3 -B -m unittest discover -s experiments/streaming-native-workspace -p test_controller.py
python3 -B experiments/streaming-native-workspace/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-native-workspace/slurm-%j.log experiments/streaming-native-workspace/run.sbatch native-01 --revision <full-commit>
python3 -B experiments/streaming-native-workspace/analyze.py
```

Expected results `runs/native-01/`, log `slurm-<job>.log`, retained cache
`.cache/liftrs/streaming-native-workspace/native-01/`. Receipt pins literal source
revision; worker records exact commands, environment, source/library/reference/
payload seals, resource observations and measurement boundaries. After terminal
notice verify these before continuing safe cached-tile borrowing and bounded
staging reuse. No default promotion, full-size RAM curve or new s18 ETA yet.


## Submitted95609

[Receipt](submission.json) pins literal source
`ad6db42cefddaf925e853e96380cdfa44d7b287f`;1395 frozen build inputs checked.
Tools, source paths, independent code/input hashes, fresh namespaces, free space,
local tests, shell syntax and exact scheduler preflight passed. Source changes are
committed separately from verified95592 evidence. Same admitted resources above.

Results: `runs/native-01/`; log: `slurm-95609.log`; cache:
`.cache/liftrs/streaming-native-workspace/native-01/`. Automatic completion notifier
registered outside Git. No agent monitoring or result inspection after submission.
After terminal notice verify source/library/reference/payload seals, references,
races, coefficient/output hashes, I/O and timing boundaries, then continue safe
cached-tile borrowing and staging reuse using the measured coverage trade-offs.
