# sk-DEPIR: Lifted Reed-Solomon Secret-Key PIR

Phase-informed forecast replay **97080 passed**:[controls and evidence](experiments/streaming-phase-forecast/report.md#verified-result97080).
Four-worker NFS reference predictions at16–64 GiB RAM are **61.03–62.49 hours CPU**
and **22.77–25.71 hours GPU-assisted**;these are not full encoding measurements.
The[RAM table](docs/encoding-budget-forecasts.md) retains the legacy scenario separately.
[Worker-aware local CPU/GPU projections](docs/encoding-budget-forecasts.md#worker-aware-local-projections)
now cover4/8/16 CPU choices separately;these are hypotheses,not full measurements.


This repository implements the **Lift-RS online construction** from the accompanying [paper](paper.pdf), *Doubly-Efficient Secret-Key PIR with Low Storage Overhead*. It is being prepared as a readable, documented, and auditable open-source library. The paper also describes a Reed-Muller construction decoded along concatenated curves; that protocol is outside this repository's scope.

The client follows the permuted smooth-code blueprint: it queries the other `q-1` points on a degree-`t` curve through the requested location, using a secret permutation and masks. The Go implementation is `pir.LiftedRS`. `pir.NewPIR` remains as a compatibility alias for `pir.NewLiftedRS`.

Contributors and collaborating agents must follow [AGENTS.md](AGENTS.md), record every change in the [message board](message-board/README.md), and use the [experiment conventions](experiments/README.md) for new measurements. Check this README with every change. During optimization,
[retain preprocessing and CPU profiles](experiments/README.md#profiling-and-preprocessing-retention)
by default; keep large local caches outside Git and report instrumentation overhead.

The current development target is **TRL 5**: a usable, validated client and preprocessing library. The [roadmap](ROADMAP.md) gives the ordered tasks and acceptance criteria. Storage is treated as a plain I/O endpoint returning requested records; server-side protocol computation is outside the scope. TRL 6 acceptance is deferred; evaluating encoding-efficiency improvements remains in scope.

## Maintained implementation

Start with the[workflow and directory map](docs/implementation.md). Shared APIs,
CPU/GPU kernels and MPI transport live under `encoding/`;commands live under
`cmd/`. Client configuration/profile models are now in
[`tools/encoding_config`](tools/encoding_config/README.md),with sealed calibration
data and no runtime dependency on `experiments/`. Historical entry paths are thin
compatibility shims;benchmarks,Slurm controllers and evidence remain experimental.
This organization does not change algorithms/defaults or promote validation status.

## Current scaling checkpoint

[Full s18 streamed-input CPU/GPU integration](experiments/streaming-s18-full/report.md)
has verified shared input preparation97915 (**31 minutes28 seconds**). CPU-only97916
and one-H20097917 were submitted with that dependency and can run in parallel;their
outcomes await completion notices. Sources/sink use bounded NFS ranges/sequential output,with
node-local SSD work;this is not an Internet/provider benchmark. Full encoding
has no completed result yet. [Resources,readiness and restart limitation](experiments/streaming-s18-full/report.md#resources-and-retention).


**Portable calibration97901 passed** on both backends;the
[verified HPC reference profile](experiments/streaming-hardware-calibration/runs/calibration-01/profile.json)
is now available. `cmd/pir-calibrate` measures existing
CPU/optional GPU kernels and workspace service. Feed matching source/target
profiles to the local config generator. Worker interpolation stays within measured
endpoints;component scaling assumptions remain explicit. [Measured resources and qualified selection costs](experiments/streaming-hardware-calibration/report.md#verified-result97901),[laptop task for later](docs/tasks/laptop-calibration.md).
This does not require full encoding per RAM point or establish universal fastest
selection. Full s18 encoding remains unrun.


Applications can now call `liftrs.RunStreamingEncoding` with verified input readers,
RAM/disk limits,available CPU/GPU resources,a fresh workspace and a generic upload
adapter. It selects/reports a configuration and executes the existing encoder;
preview creates no files. [Usage and ownership/publication contracts](docs/streaming-client.md#single-selection-and-encoding-entry-point),
[focused validation](experiments/streaming-client-entry/report.md).


Current delivery follows a [bundled implementation plan](docs/streaming-optimization.md#active-delivery-plan-stream-130),
using existing evidence rather than a new job per tuning choice. The
[maintained configuration generator](tools/encoding_config/README.md)
accepts RAM,disk and transport inputs and exports CPU/optional GPU configurations
for the shared range-client selector. Local exports now compare serial/4/16 readers
and existing serialized RAM caches against no-cache alternatives. The optional
cache model charges preparation/final flush and labels read savings as hypotheses;
[local RAM tables and limits](docs/encoding-budget-forecasts.md#local-ram-selection-with-explicit-cache-costs)
remain separate from NFS forecasts. Focused CPU/GPU planning checks pass;97172
provides existing numerical/cache evidence. These are qualified projections,not
arbitrary-hardware optimality claims.


Native RAM final flush now honors the selected host codec; successful native
conversion no longer allocates a diagnostic buffer per call. [Focused checks and
bounded host timings](experiments/streaming-workspace-codec/report.md) apply to the
shared CPU/GPU host path,not a new full-size encoding result. Native RAM remains optional. A [bounded current-codec CPU/GPU comparison](experiments/streaming-native-cache-policy/report.md)
passed97538:partial native RAM did not win at equal budget or coverage. Full native
coverage was faster with60% more cache RAM;this is bounded coefficient evidence,not
a new full encoding time. The [worker-scaling comparison](experiments/streaming-worker-scaling/report.md)
passed97677 on both backends. CPU vector callbacks scale about2x at8 workers
and3.45x at16;Taylor scales modestly,GPU callbacks stay flat. Worker-price integration
now exports explicit4/8/16 CPU configurations within a caller cap,using these
component responses rather than complete-run speed ratios. `--cpu-workers 16`
offers known counts through16;the default cap stays4. [Usage and compute admission](experiments/streaming-local-config/report.md#worker-aware-selection-stream-137).

Explicit `-transpose-readers` / per-transform `TransposeReaders` adds bounded
concurrent host reads for CPU/GPU reuse encoding;serial remains default.
[Usage,admission and current validation limits](docs/streaming-client.md#explicit-in-place-transpose-readers).

The [RAM/runtime forecast table](docs/encoding-budget-forecasts.md) compares
CPU-only and GPU-assisted streaming encoding through s=18, including explicit
CPU arithmetic choices and their uncertainty. [Runtime arithmetic validation](experiments/streaming-runtime-arithmetic/report.md#verified-result96891)
passed both backends; callback gains are distinguished from projected complete
encoding times. These optional choices do not change library defaults. The
[coefficient/cache check96893](experiments/streaming-coupled-arithmetic/report.md#verified-result96893)
also passed both backends; CPU component timings improve14–17% with/without cache.
The [Taylor audit96906](experiments/streaming-taylor-transfer/report.md#verified-result96906)
passed, finding40% potential input-payload reduction. A bounded
[CPU/GPU union-snapshot prototype](experiments/streaming-taylor-union/report.md)
passed [window validation96918](experiments/streaming-taylor-union/report.md#verified-result96918).
The [explicit client snapshot option](docs/streaming-client.md#explicit-taylor-snapshot-selection)
now retains both modes; [coupled I/O validation96922](experiments/streaming-union-client/report.md#verified-result96922)
passed both backends, reducing Taylor-phase time 15–17% CPU / 36–39% GPU.
The RAM table now includes conditional Taylor-only projections and packed
alternatives. No new encoder default or measured full-size speedup is claimed. The
[conversion comparison96926](experiments/streaming-union-codec/report.md#verified-result96926)
passed both backends; [explicit codec options](docs/streaming-client.md#explicit-private-field-codec-selection)
retain Go defaults; [client integration96928](experiments/streaming-codec-client/report.md#verified-result96928)
passed all six CPU/GPU codec combinations and ordinary Go-only output recovery.
The [offline codec/RAM comparison](experiments/streaming-codec-forecast/report.md)
passed all432 planning scenarios and controls. The RAM table now includes
conditional codec prices; Go controls and implementation defaults remain.
The [shared configuration selector](docs/streaming-transport.md#retaining-known-fitting-configurations)
now preserves faster fitting plans as RAM grows; [97030 passed](experiments/streaming-config-selection/report.md#verified-result97030)
both actual CPU/GPU output checks and all30 retained-forecast selections.
[Actual-width file/vector phases97032 passed](experiments/streaming-vector-phase/report.md#verified-result97032):
CPU callbacks take93–94% of warm phase time;the selected CPU policy reduces those
phases44–47%. Full-workload transfer remains conditional.
[Native host layout97034 passed](experiments/streaming-vector-layout/report.md#verified-result97034):
64-MiB phases improve on both backends;8-MiB batches often regress,so scalar remains
default. The [qualified phase-informed forecasts](experiments/streaming-phase-forecast/report.md#verified-result97080) now pass all controls,
retaining legacy controls and separating cache response from native computation.
Next: [CPU/GPU native-worker response](experiments/streaming-coefficient-workers/report.md),
using bounded coefficient operations rather than another full database.
Job **97087 passed**;[results and resource evidence](experiments/streaming-coefficient-workers/report.md#verified-result97087).


**s=18 preprocessing passed job 85695**, completed **December 5, 2026 at
02:08 CET**. CPU and optional GPU database encoding are validated through **s=17**;
**s=18 database encoding remains unrun**.

| s=18 preprocessing measurement | Result |
|---|---|
| Allocation wall time | **80 h 41 min 43 s** |
| HPC resources | **16 H200 GPUs across 8 nodes, 64 CPU cores** |
| Maximum reported host RSS | **129.573 GiB per worker** |
| Final reusable preprocessing data | **889.446 GiB** |
| Allocated GPU time | **1291.12 GPU-hours** |

All 36 generator rounds, the final polynomial identity and independent file
checksum readback passed. This run reused previously completed discovery;
its timing includes recovery, setup and final readback. RSS is per process,
not whole-node memory; requested host RAM was 864 GiB per node.

The **[current s=18 summary](docs/encoding-status.md#current-s18-results)** links
to the [maintained results and capacity tables](docs/encoding-status.md#preprocessing),
[verified report and evidence](experiments/distributed-s18-full-preprocessing/report.md#verified-full-s18-result85695-scaling-203)
and [retained artifact locations](experiments/distributed-s18-full-preprocessing/report.md#retained-artifacts-and-reproduction).
Next is the **[low-memory CPU/CUDA streaming client](docs/encoding-scaling.md#low-memory-streaming-client-plan-scaling-205)**:
bounded RAM, SSD-backed transforms, verified preprocessing downloads and tightly
packed output chunks. The initial target is16 GiB client RAM with4–8 CPU workers;
current modeled s18 local storage reserve is about 1.31 TiB native or 1.16 TiB
with optional packed fields, including the public code/input cache and 20% headroom.
[Current storage assumptions and runtime goals](docs/streaming-optimization.md).
Full s18 streaming remains unvalidated. **Fast complete encoding within that memory
budget is the objective:** optimize I/O, CPU/GPU transfers and output ordering
throughout development. The naive days-to-weeks estimate is a warning baseline,
not an accepted runtime target. [Resource estimates and assumptions](experiments/streaming-client-plan/report.md).
CPU and optional local CUDA tiles share storage and the encoding schedule from
the initial work; Metal is a later backend. [Immediate implementation tasks](docs/encoding-scaling.md#next-concrete-work-packages-scaling-206)
start with a bottleneck/pass-cost audit, then resource planning and measured
bounded CPU/CUDA operations. Larger runs require a credible complete-runtime
projection and an acceptable-latency decision; fitting in RAM alone is insufficient.
Complete-client streaming CPU and GPU results are independently verified through
s17 (CPU94945/audit95009, GPU94946/audit94972; native GPU94900/audit94938). Consumer-GPU and full s18 costs remain unmeasured. Secret permutation/masking remain
deferred until feasible mathematical encoding.

The [streamed transport API](docs/streaming-transport.md) now supports verified
HTTP range inputs and generic provisional uploads. Small CPU/GPU HTTP encoding
and chunk probes [passed95786](experiments/streaming-http-input/report.md#verified-result95786).
[RAM/runtime selection](docs/streaming-transport.md#ram-and-runtime-selection)
accounts for source caches, transport buffers and headroom before executing a
calibrated fitting configuration. Selected low/high-RAM CPU/GPU execution
[passed95805](experiments/streaming-range-policy/report.md#verified-result95805);
[component forecasts](docs/streaming-transport.md#explicit-component-forecasts) keep
numerical and transport costs explicit. [Trusted client configuration](docs/streaming-transport.md#reusable-client-configuration)
binds the budget,available backends and model to shared ranking/execution. [Measured transform RAM curves](experiments/streaming-memory-spectrum/report.md#verified-result96202)
and [component calibration](experiments/streaming-transform-calibration/report.md)
remain distinct from complete-client forecasts. Full-size remote performance and cloud-specific
upload remain unvalidated; existing full-size results use local-file inputs/output.

Current priority is [complete CPU/GPU forecasts and useful RAM-budget selection](docs/streaming-optimization.md#complete-client-models-and-modest-ram-budgets-stream-100),
with detailed coverage at **24,32,48 and64 GiB**,retaining the16-GiB baseline.
Reuse existing full runs and decision-changing microbenchmarks before further
isolated optimization;broader hardware calibration follows the HPC model.
[Complete forecast methodology and evidence](experiments/streaming-complete-forecast/report.md)
separates exact capacity plans from RAM/runtime hypotheses.
[RAM-budget forecast tables](docs/encoding-budget-forecasts.md) cover16–64 GiB,
with projected modes and uncertainty distinct from verified full-size results.
[Wide coupled-cache measurements96875](experiments/streaming-coupled-cache/report.md#verified-result96875)
now replace the initial s10 cache-response hypothesis where fields match.
The [direct s17 and repeated s18 CPU/GPU probe96878](experiments/streaming-coupled-s17/report.md#verified-result96878)
passed. Opt-in [combined selection configurations](experiments/streaming-complete-forecast/report.md#direct-field-and-combined-selection-update-stream-103)
compare available CPU/GPU paths with RAM and private-disk constraints;these retain
explicit projection uncertainty and do not change defaults.
The [scalar arithmetic comparison96880](experiments/streaming-arithmetic/report.md#verified-result96880)
passed correctness on both backends;CPU arithmetic phases improved,while GPU
complete timings were mixed. Optional [wider constant-product tables96882](experiments/streaming-product-tables/report.md#verified-result96882)
passed correctness but gave mixed complete timings,so four-bit tables remain default.
The [CPU carryless-product comparison96884](experiments/streaming-field-clmul/report.md#verified-result96884)
passed and improved CPU coefficient time8–17%;it is the leading CPU candidate.
The [full-geometry check96887](experiments/streaming-vector-geometry/report.md#verified-result96887)
passed:CPU rows~41% and columns32–35% faster;GPU arithmetic unchanged.
[Per-client CPU arithmetic](experiments/streaming-runtime-arithmetic/report.md)
now exposes portable/clmul choices without special builds;integration validation
is pending. These kernel gains are not full encoding speedups.

The [first bottleneck audit](experiments/streaming-bottleneck-audit/report.md)
found one-vector batches limiting old disk-transform parallelism.
[`PlanStreamingEncoding`](encoding/liftrs-shared/README.md#streaming-client-resource-planning)
now exposes CPU/CUDA buffer requirements and batch capacity without allocating
payloads; streaming execution remains under development.
[Bounded CPU validation90560](experiments/streaming-batch-cpu/report.md#verified-result90560)
passed with10.4×/15.4× vector-batch improvements at s16/s18, respectively;
these are component timings, not full encoding speedups. The optional parallel
[GPU tile variant passed90693](experiments/streaming-batch-gpu/report.md#verified-result90693),
including CPU-oracle/high-origin checks and clean small sanitizers. A matching
bounded CPU batch API is implemented. Next is the
[dense file-fed CPU/CUDA comparison passed90698](experiments/streaming-file-tiles/report.md#verified-result90698):
s18 tiles took2.14–2.35s onCPU and0.44–0.47s onCUDA, including file/layout/writeback
costs on warm HPC NFS. Matching hashes pass; these are not full encoding or laptop
results. The [matched layout comparison90702](experiments/streaming-file-tiles/report.md#verified-result90702)
also passed; blocking showed no consistent copy gain, so the simpler scalar
traversal is retained. [Bounded Taylor stage fusion90705 passed](experiments/streaming-taylor-blocks/report.md#verified-result90705):
four local s18 stages took0.14–0.21 s versus0.65–0.71 s with intermediate writes,
using identical128 MiB host payloads. [Bounded file transposes90706 passed](experiments/streaming-file-transpose/report.md#verified-result90706):
64-bit complete time fell3.91–3.97→0.164–0.166 s with workspace1→64 MiB and equal
file traffic. The [composed file-backed FFT90709 passed](experiments/streaming-file-fft/report.md#verified-result90709)
CPU and explicit CPU/CUDA hybrid oracle/inverse checks on small full domains and
bounded s16/s18 subdomains. [Streamed spectrum products90832 passed](experiments/streaming-file-product/report.md#verified-result90832)
CPU/hybrid FFT-product-inverse checks against independent scalar convolution.
[Two-file prefix products90923 passed](experiments/streaming-prefix-product/report.md#verified-result90923)
CPU/hybrid truncated-convolution, zero-tail and sibling-file checks. The [verified-code coefficient pipeline91041 passed](experiments/streaming-verified-coefficients/report.md#verified-result91041)
genuine small CPU/hybrid checks. [Canonical tightly packed output91135 passed](experiments/streaming-canonical-output/report.md#verified-result91135)
genuine small CPU/hybrid codeword/byte oracles; synthetic bucket ordering reduced
logical traffic69.25→37.25 MiB and was faster in both small paired samples.
Its projected s18 RAM/I/O trade-off remains unmeasured; no large default is selected.
[Coalesced Taylor reads91181 passed](experiments/streaming-taylor-reads/report.md#verified-result91181)
with22% fewer read calls/bytes, but mixed complete runtime and unchanged GPU traffic;
it stays optional. [Bounded tile/fused-stage comparison91183 passed](experiments/streaming-tile-schedule/report.md#verified-result91183):
hybrid calls7743→76 with matching outputs, more bounded memory and lower complete
times; medium/larger settings remain explicit candidates. [Packed message input91185 passed](experiments/streaming-packed-input/report.md#verified-result91185)
genuine CPU/hybrid input→packed-output oracles without expanded production input.
[Complete local-file composition91225 passed](experiments/streaming-local-client/report.md#verified-result91225)
small genuine CPU/hybrid cases with a combined resource inventory and one execution
clock. [Managed output publication/recovery91281 passed](experiments/streaming-output-recovery/report.md#verified-result91281)
source/options/revision-bound CPU/hybrid output and verified reuse without encoding.
The [experimental public Go client API](docs/streaming-client.md) now plans and owns
the local execution/workfiles. [Public CPU/CUDA and separate ordinary-binary recovery91327 passed](experiments/streaming-client-api/report.md#verified-result91327).
The [pir-encode command](docs/streaming-client.md#command-line-wrapper) adds explicit
JSON configuration, header-only dry run and retained profiles.
[Complete s8 CLI validation91430 passed](experiments/streaming-client-cli/report.md#verified-result91430)
CPU/CUDA encoding and ordinary-build recovery against an independent Go reference.
[Complete s10 validation93924 passed](experiments/streaming-client-s10/report.md#verified-result93924)
tightly packed10-bit CPU/CUDA output against the independent Go reference, plus
ordinary-build recovery. GPU encoding took0.836 seconds versus CPU1.716 seconds;
setup-inclusive CLI took1.961/1.760 seconds respectively on HPC. The
[shared I/O optimization93930 passed](experiments/streaming-contiguous-io/report.md#verified-result93930):
coefficient reads15157→488/writes14510→97 with identical bytes/output; encoding
CPU1.477 seconds/GPU0.567 seconds at larger explicit bounded tiles. The
[matched Taylor comparison94084 passed](experiments/streaming-taylor-schedules/report.md#verified-result94084):
s10 encoding CPU1.425 seconds/GPU0.465 seconds with10 fused stages at unchanged
buffer capacity. [Complete s13 CPU streaming94092 passed](experiments/streaming-client-s13/report.md#verified-result94092):
2 min23 seconds encoding,66.688 MiB sampled process RSS,104 MiB tightly packed
output agreeing with a separate resident native reference (shared arithmetic).
[Complete s13 GPU streaming94093 passed](experiments/streaming-client-s13-gpu/report.md#verified-result94093):
44.786 seconds encoding,186.469 MiB sampled host RSS and16.257 MiB owned GPU memory,
matching CPU output. The [explicit larger-buffer trial94094 passed](experiments/streaming-s13-large-tiles/report.md#verified-result94094):
40.093 seconds encoding,743.926 MiB host RSS/256.257 MiB owned GPU, a10.5% gain
for much more memory; both settings remain explicit. [Next s14 scripts and resource plan](experiments/streaming-client-s14/report.md)
are ready for storage/deadline agreement, with retained laptop preprocessing/output
and bounded seed-matched input generation, no new reference encoding.
Retained-data budgets mean **disk space**, separate from RAM; see the
[RAM/disk sizing clarification](experiments/streaming-client-plan/report.md#ram-versus-disk-clarification-2026-12-08). Unfinished
numerical restart and remote adapters remain unfinished. The code reader uses bounded checksum/range scans,
retaining no P/spectrum payload arrays.
**Current priority: reduce complete streaming runtime within bounded RAM/storage.**
The [concrete optimization plan](docs/streaming-optimization.md) sets provisional
s18 GPU-assisted 24-hour and CPU-only 4-day goals, with stretch 12-hour/48-hour goals.
These are engineering objectives, not measured feasibility or job admission. The
[storage study](experiments/streaming-workspace-study/report.md) projects working
payload of 32/128/512 GiB at s16/17/18 by combining in-place transforms with
consuming bucket output. The [optional reuse prototype and validation results](
experiments/streaming-disk-reuse/report.md) implement that combination through
`pir-encode -disk-mode reuse -config recipe.json` (bucket ordering required).
The [s10 comparison94476](experiments/streaming-disk-scale/report.md#verified-result-94476)
passed CPU/CUDA correctness and ordinary recovery, but reuse was slower than
standard, mainly output ordering. [Byte records94477 passed](experiments/streaming-byte-records/report.md#verified-result-94477):
s10 work fell another 8→4 MiB with similar profiled encoding time (CPU 5.385→5.473
seconds / GPU 4.366→4.284 seconds, two warm HPC NFS trials). Standard stays default.
[Byte field storage94478 passed](experiments/streaming-byte-fields/report.md#verified-result-94478):
s10 work 4→3 MiB, mean CPU 5.408→6.265 seconds / GPU 4.366→5.305 seconds with 4 MiB
extra principal host scratch; immutable artifacts/native arithmetic unchanged.
[Chunk batching94479 passed](experiments/streaming-output-chunks/report.md#verified-result-94479):
s10 encoding CPU 6.273→2.809 seconds / GPU 5.344→1.827 seconds, same3 MiB work,
queue RAM1→8 MiB but unchanged principal phase maximum. [Complete s13 disk saving94480 passed](experiments/streaming-disk-s13/report.md#verified-result-94480):
work 1 GiB→256 MiB, batched encoding 156 seconds CPU /55 seconds GPU, sampled
RSS85.609/205.457 MiB, matching the retained canonical output.
[GPU s14 disk saving94483 passed](experiments/streaming-disk-s14-gpu/report.md#verified-result-94483):
encoding 278.886 seconds, sampled host RSS780.992 MiB, owned GPU 256.444 MiB and
1 GiB work, matching retained 448 MiB output. Code was borrowed read-only; no
preprocessing/reference rerun. [Fixed-RAM bucket batching 94484 passed](experiments/streaming-s14-buckets/report.md#verified-result-94484):
encoding fell to 224.483 seconds, output calls 139756→40428, sampled host RSS
781.785 MiB; same 1 GiB work and 256.444 MiB owned GPU memory. Full output and
ordinary recovery match. [Complete s15 GPU encoding passed 94536](experiments/streaming-disk-s15-gpu/report.md#verified-result-94536):
encoding **17 min 20 s**, sampled host RSS **1592.770 MiB**, owned GPU memory
**256.819 MiB**, working disk **5 GiB**, full canonical output and recovery matched.
[Coefficient diagnostic 94581 passed](experiments/streaming-coefficient-profile/report.md#verified-result-94581):
s18-width five-byte fields reduced file bytes 37.5% but increased sampled complete
CPU/hybrid transform time 35%/89%. [Shared field codec 94603 passed](experiments/streaming-field-codec/report.md#verified-result-94603):
bounded s18-width packed transforms improved **15.6% CPU /25.9% hybrid**, with
identical format, I/O and GPU work. [Direct field-word transfers 94610 passed](experiments/streaming-field-words/report.md#verified-result-94610):
another **14.6% CPU /29.5% hybrid** reduction in the paired packed-field transform,
with the same format, I/O and GPU work. [GPU Taylor target return 94618 passed](experiments/streaming-taylor-return/report.md#verified-result-94618):
s18-width return payload fell88.4%, with bounded hybrid time reductions14.1%
(native fields)/8.0% (packed fields), unchanged upload/file work.
[Complete s15 GPU integration94621 passed](experiments/streaming-s15-integration/report.md#verified-result-94621):
encoding 16 min 41 s→15 min 34 s (6.73% faster), sampled host RSS 1599.695 MiB,
owned GPU 256.819 MiB, 5 GiB work; full output and ordinary recovery agree. The
bounded RSS increase did not recur. [Complete CPU-only s15 measurement94713 passed](experiments/streaming-s15-cpu/report.md#verified-result-94713):
encoding **53 min 58 s**, sampled host RSS **1480.527 MiB**, zero GPU memory and
**5 GiB work**, with the same complete output and ordinary recovery. This is a
profiled HPC four-core measurement, not a laptop/SSD estimate.
[Complete GPU s16 streaming94747 passed independent audit94753](experiments/streaming-s16-gpu/report.md#verified-result-94747-audit-94753):
encoding **1 h 19 min 12 s**, sampled host RSS **1379.590 MiB**, owned GPU memory
**257.569 MiB**, working disk **20 GiB**, full tight output **8 GiB**. Full source/
plugin/file/output/recovery checks passed. [Larger bounded Taylor batches](experiments/streaming-taylor-batches/report.md)
passed correctness in94754 but had mixed whole-transform timings (s16 GPU7.7% faster;
large CPU/wide-GPU regressions coincided with unchanged-transpose spikes). The
validated smaller batch remains default; [`TaylorWords` tuning](docs/streaming-client.md#explicit-taylor-batch-tuning)
is explicit and backend independent. [Full s16 pair94755 passed independent audit94768](experiments/streaming-s16-batches/report.md#verified-result-94755-audit-94768):
78 min 31 s for small batches versus90 min 32 s for large (15.3% slower), with
matching output and equal planned allocations/data bytes. Small batches stay default.
[Full s17 GPU streaming94900 passed independent audit94938](experiments/streaming-s17-gpu/report.md#independently-verified94900-after-audit94938):
encoding6 h3 min35 s, CLI6 h7 min18 s, sampled process RSS1.352 GiB,
owned GPU259.138 MiB,128 GiB peak work including growing output,34 GiB tight output.
Reference checksum,ordinary recovery and independent252.113-GiB readback passed.
HPC one H200/four CPU cores/16 GiB requested RAM. Full CPU-only s17 candidate94945
passed independent audit95009 (20 h38 min1 s,2.205 GiB sampled RSS,80 GiB work). Full s18 streaming and consumer-GPU performance remain unmeasured.
Combined byte layouts measured80 GiB work at s17 and project384 GiB at s18. Dense18/78/336 GiB remains a design.
The older standard-layout s14 resource request remains deferred.
The [optimization plan and first native I/O candidate](docs/streaming-optimization.md)
prioritize serialization, Taylor traffic, file passes and remaining CPU work.
No further batch-only sweep is planned. Current s18 GPU-block model is about26 hours from measured wide-field s17
(coarse24–80 hours), CPU ~87.4 hours (3.6 days) from full s17 worker94945;compact/coalesced GPU model~30h. Full s18 streaming remains unrun.
The first native-I/O comparison94774 stopped at a quick-test selection error
after its baseline passed. [Correction and preserved partial evidence](experiments/streaming-native-io/report.md#failed94774-preserved-partial-evidence-and-selector-correction);
[Retry94775 passed](experiments/streaming-native-io/report.md#verified-result94775):
native bounded complete CPU transforms were5–11% faster, hybrid12–24%; compact
controls were essentially unchanged. These fixed-order subdomain results do not
establish full s18 speedup. [Taylor source comparison94776 passed](experiments/streaming-taylor-sources/report.md#verified-result94776):
41–55% fewer read bytes with4/8 MiB extra staging, but mixed complete timings;
packed remains default. [Row/product fusion94777 passed](experiments/streaming-rows-product/report.md#verified-result94777)
correctness and exact I/O checks,with mixed timings (native s18 CPU6.8%/hybrid5.1%
faster; s16 CPU/compact regressions); it remains an internal prototype.
[GPU fused blocks94797 passed](experiments/streaming-gpu-blocks/report.md#verified-result94797):
complete bounded hybrid transforms improved43.4% at s16,15.8% at s18/native,
13.1% at s18/five-byte,including extra transfers;native parity/global36 metadata
and memcheck passed. [Explicit client option GPUBlocks](docs/streaming-client.md#explicit-gpu-fused-taylor-blocks)
is implemented;[complete s10 CLI/recovery94838 passed](experiments/streaming-client-blocks/report.md#verified-result94838)
against independent output and non-CUDA recovery (encoding0.778→0.710 seconds).
[Full s16 pair94839 passed independent audit94855](experiments/streaming-s16-blocks/report.md#verified-result94839-after-audit94855):
CPU-block encoding1 h6 min31 s versus GPU-block51 min58 s (21.9% lower time),
with equal257.569 MiB owned GPU/20 GiB work and verified full output/recovery.
The [full s17 native GPU-block result94900](experiments/streaming-s17-gpu/report.md#worker-result94900-and-independent-audit)
uses native temporary fields, explicit GPU blocks, reuse and byte records.
The updated s18 model is~26 hours (coarse24–80 hours,not bounds),without a second
wide-slot penalty. CPU blocks remain available/default;full s18 is unrun.
The [four-way compact-field/read comparison](experiments/streaming-compact-reads/report.md)
passed94940: native coalesced reads lowered complete hybrid transform time14.7%;
compact+coalesced was4.1% slower than native+coalesced while reducing private field
bytes37.5%. These are bounded profiled means,not a full-size speedup;the two choices
add8/16 MiB principal host buffers over native/packed. Full compact/coalesced GPU validation94946 passed independent audit94972; CPU94945 passed independent audit95009.
[Full GPU compact/coalesced94946 passed independent audit94972](experiments/streaming-s17-candidate/report.md#independently-verified-gpu94946-after-audit94972):
encoding7 h0 min7 s,80 GiB peak work,2.320 GiB sampled RSS,259.138 MiB owned GPU.
Versus native/packed baseline:37.5% less working disk,15.55% longer observed encoding;
independent252.113-GiB readback passed. CPU94945 worker output/recovery also passed:
20 h38 min1 s encoding,2.205 GiB sampled RSS,zero GPUs,80 GiB work;independent audit95009 passed.
[Verified CPU evidence](experiments/streaming-s17-candidate/report.md#independently-verified-cpu94945-after-audit95009). Both configurations remain explicit.

**Current low-memory candidate default:** compact temporary fields/records,
disk reuse,coalesced reads and small Taylor batches,with GPU blocks when using
CUDA. [Paired full CPU-only/GPU-assisted s17 validation](experiments/streaming-s17-candidate/report.md)
is independently verified on both backends: CPU94945/audit95009 and GPU94946/audit94972. Existing API defaults are unchanged. [CLI overrides and paired-validation rule](docs/streaming-client.md#current-candidate-default-and-alternatives).
The [optional-mode index](docs/streaming-client.md#optional-modes-and-experiment-selection)
shows exact invocation,which experiments exercised each setting,measured/unknown
RAM/VRAM/disk/time costs,and whether94900 enables it. Optional settings are not
all turned on together;private prototypes and unimplemented designs are labeled.

[Native vector rearrangement prototype](experiments/streaming-native-layout/report.md)
passed94948: compact wide-GPU bounded transforms8.8% faster,CPU0.6% faster
(inconclusive),s16 GPU essentially unchanged. It reuses existing tiles;production
selection stays unchanged pending stronger evidence.

[Selective snapshot padding prototype](experiments/streaming-snapshot-padding/report.md)
passed94950: compact wide bounded transforms1.7% faster on CPU/1.6% on GPU,
with mixed s16 results and unchanged buffers/I/O;it remains private/default-false.

[Bounded vector read-ahead prototype](experiments/streaming-vector-read-ahead/report.md)
passed race/correctness94952 but showed no wide complete benefit (CPU flat,
GPU4.8% slower with16 MiB extra buffers). Synchronous remains default.

[Explicit native vector layout](docs/streaming-client.md#explicit-experimental-vector-layout)
is available with `-vector-layout native` on either backend;scalar stays default.
[Complete paired CPU/GPU client validation94954 passed](experiments/streaming-client-layout/report.md#verified-result94954),
including independent output and ordinary recovery. Small encoding times were
CPU9.343→10.239 seconds/GPU8.067→8.088 seconds;no end-to-end speedup or default
promotion. CPU94945 is now independently verified by audit95009.

[Native five-byte codec prototype](experiments/streaming-native-field-codec/report.md)
passed94975:bounded complete s17/s18-width GPU transforms9.6–10% faster,CPU1.5–3.3%
faster,without extra principal buffers/I/O. Native decode is faster but encode
slower in64MiB kernels;Go remains default.

[Matched codec-direction choice](experiments/streaming-field-codec-choice/report.md)
passed94979: native both directions reduced bounded complete CPU time1.5–2.2%
and GPU time3.2–6.1%;mixed conversion was not a consistent GPU winner.
[Exact matrix and decision](experiments/streaming-field-codec-choice/report.md#verified-result94979).
Private choices remain experimental;no public codec flag or full-size/default promotion.

[Offline native CPU profile analysis](experiments/streaming-native-profile/report.md)
identifies general/fixed-coefficient multiplication as28.9%/19.7% of aggregate
CPU samples in94945. Next target is native arithmetic, with explicit buffer/fusion
tuning considered separately. No new profiling run or predicted speedup is implied.

The [shared memory-budget planner](docs/streaming-client.md#memory-budget-schedules)
is implemented: `PlanStreamingClientMemory` / CLI `-memory-plans` lists larger
explicit tile/fusion settings under unchanged budgets, using the existing CPU/GPU
encoder. It does not choose the fastest plan or change defaults. [Resource
catalogue and first complete paired validation](experiments/streaming-memory-client/report.md)
passed95011 on both backends:CPU small-case encoding5.5–6.7% lower with6 MiB
extra planned host memory;GPU timing near-flat. These are integration/screening
results,not full s17/18 speedups. Header-only s16–18 capacity stays separate.
Wide-field comparison95013 passed but128-MiB tiles were1.4–4.4% slower on CPU
and6.8–12.3% slower with GPU assistance;keep64-MiB defaults. [Exact wide matrix](experiments/streaming-memory-width/report.md#verified-result95013).
Separating vector batches from storage/fusion tiles passed95028:bounded wide
CPU/GPU transform means2.2%/5.7% lower than baseline,with explicit
`VectorWords` / `-vector-words`. [Exact controlled result](experiments/streaming-vector-limit/report.md#verified-result95028).
The full s16 schedule comparison is deferred.
[RAM retention passed95050 on both backends](experiments/streaming-resident-memory/report.md#verified-result95050):
20 MiB extra RAM reduced bounded mean transform time6.6% CPU/15.2% GPU-assisted,
including load/flush; backing requests fell574.7→40 MiB. These are warm HPC NFS
component results,not full encoding gains. `-memory-plans` now also enumerates
feasible intermediate-retention sizes without changing tiles or GPU allocations.
[Larger s16/s18-width calibration95052 passed](experiments/streaming-resident-width/report.md#verified-result95052):
full retained regions lowered CPU transform means2.7%/4.2%,GPU8.2%/11.5%.
These remain component costs,not full-size runtime estimates.
[The revised plan](docs/streaming-optimization.md#ram-budget-driven-execution-stream-083)
targets selection of the fastest calibrated configuration under a user RAM limit,
using component measurements and the existing full-run endpoints. `RankStreamingClientMemory` now ranks feasible plans under a RAM allowance with
explicit headroom and a supplied complete-cost estimator. Unsupported calibration
is counted,not guessed. [API and validation](docs/streaming-client.md#runtime-ranking-under-a-ram-allowance).
Optional model-based CLI selection is now implemented with `-runtime-model`,
`-runtime-environment`, `-ram-bytes` and `-ram-headroom-bytes`.
[Complete-cost schema and small CPU/GPU validation](experiments/streaming-runtime-model/report.md)
include fixed overhead and five transform clocks. **95580 passed** all eight
complete CPU/GPU output/recovery checks;held-out total-time errors+1.36% CPU/−3.96%
GPU. This validates the small setup,not full-size runtime curves.
Independent phase-retention choices and [exact historical full-size anchors](experiments/streaming-runtime-anchors/report.md)
extend the planner without numerical reruns. Larger-memory full-size curves and
hard RSS enforcement remain future work;defaults unchanged.

The next execution change is implemented as an explicit
[persistent coefficient workspace](experiments/streaming-workspace/report.md):
`-resident-scope pipeline` keeps one admitted RAM allocation across preparation,
transforms,products and promotion,then flushes once before output ordering.
CPU/GPU component validation95592 passed. Full caching reduced coefficient time
by5.4% CPU/7.5% GPU; partial CPU caching regressed12.8%, so defaults remain
unchanged. Explicit `-resident-format native` retains typed RAM values under pipeline scope:
[equal-budget/coverage validation95609](experiments/streaming-native-workspace/report.md#verified-result95609)
passed. Full native caching reduced coefficient time22% CPU/62% GPU with33% more
cache RAM; partial coverage regressed. Optional `-resident-borrow` now lets kernels
use fully cached native tiles directly; [95611 passed CPU/GPU validation](experiments/streaming-borrowed-tiles/report.md#verified-result95611).
Its full-cache gains were only0.6–1.3%, and partial coverage regressed, so it remains
optional. [Vector packing scratch reuse](experiments/streaming-vector-scratch/report.md)
now reduces repeated allocation under the same peak budget; **95616 passed**
both-backend integration, without a demonstrated general runtime speedup.
The new [range-input/provisional-upload API](docs/streaming-transport.md) shares
that schedule and removes complete local source/output copies. [95770 passed](experiments/streaming-range-client/report.md#verified-result95770)
local/range CPU/GPU integration and all corruption/write/commit-failure checks.
An optional [bounded HTTP range source](docs/streaming-transport.md#http-range-input)
is now implemented; loopback HTTP CPU/GPU validation and chunk-size measurements
are pending. Upload stays generic until a storage service is chosen.

## Implementation and validation history

The [complete four-worker cold/restart pipeline](experiments/distributed-pipeline-four/report.md)
passed for genuine s4/s6 on four workers sharing two H200s across two HPC nodes,
including partitioned discovery and hierarchical roots.
[Wide adapter validation](experiments/distributed-pipeline-wide/report.md) also passed.
[Owned root execution](experiments/distributed-owned-roots/report.md) also passed.
[Compact checkpoint validation](experiments/distributed-prefix-checkpoints/report.md) passed, including fresh-process restart;
the [larger genuine s8/curve5 cold/restart measurement](experiments/distributed-pipeline-scaling/report.md)
passed **81286**; [bounded GPU spectrum publication](experiments/distributed-spectrum-publication/report.md)
passed **81365**,including a matched resident-default comparison;
[bounded discovery-result consumption](experiments/distributed-discovery-results/report.md)
passed **81454**; the [full-size allocation audit](experiments/distributed-fullsize-audit/report.md)
records remaining limits,with [Newton prefix-input validation](experiments/distributed-prefix-inputs/report.md)
passed **81729**; [bounded proof/native progress recording](experiments/distributed-proof-recording/report.md) passed **81738**; explicit [bounded diagnostic serialization](experiments/distributed-diagnostic-writes/report.md)
passed through **81744 partial results plus81746 wide validation**;
[coordinated restart support verification](experiments/distributed-restart-binding/report.md) passed **81750**;
[shared MPI/GPU runtime extraction](experiments/distributed-runtime/report.md) passed **81763**;
[shared reciprocal orchestration](experiments/distributed-reciprocal/report.md) passed **81777**;
[shared root runtime and count admission](experiments/distributed-root-runtime/report.md) passed **82085**;
[shared discovery GPU session](experiments/distributed-discovery-runtime/report.md) passed **82096**;
[explicit-policy discovery runtime](experiments/distributed-discovery-loop/report.md) passed **82097**;
[reference-independent runtime workflow](experiments/distributed-workflow/report.md) has **verified82099 execution results** after a controller-review correction (original job status remains failed);
[final publication commit](experiments/distributed-publication-commit/report.md) passed **82100**;
[durable assembled prefix commits and fresh-process file reload](experiments/distributed-workflow-checkpoints/report.md) passed **82101**;
[assembled arithmetic resume](experiments/distributed-workflow-resume/report.md) passed **82102**;
[parameterized MPI server command](cmd/pir-preprocess-mpi/README.md) passed **82181**;
[named host-phase admission and eight-worker validation](experiments/distributed-host-admission/report.md) passed **82194**;
[completed-discovery/root recovery and larger s10 validation](experiments/distributed-discovery-restart/report.md) passed **82199** (all four s10 cold/recovery cases) within the same resource ceilings.
The [retained s17 ownership audit](experiments/distributed-fullsize-plan/report.md#verified-outcome82200) passed **82200**.
Full s18 preprocessing subsequently **passed85695**; the
[current scaling checkpoint](#current-scaling-checkpoint) above summarizes the
measured result. The linked report preserves earlier failed attempts and bounded
validation separately.

**Encoding scaling:** the [maintained results and capacity tables](docs/encoding-status.md)
are the reference for preprocessing and CPU/GPU encoding modes, including
multi-GPU estimates. The [current s17 summary](docs/encoding-status.md#current-s17-results)
shows the passed preprocessing, CPU and four-H200 GPU runs at s17. Detailed
mode tables put the measured resident path first; unmeasured alternatives are
explicit projections. Superseded plans/calibration tables live in the separate
[scaling history](docs/encoding-history.md). The performance goal is **s≤18**; **s=19–20** remain
exploratory. Standalone CPU and four-H200 GPU encoding now pass through s=17 in resident
reuse mode, with identical canonical and packed output hashes. Other larger encoding rows
remain unvalidated projections. Update the reference as
scaling progresses; the [scaling plan](docs/encoding-scaling.md) tracks the work.
The [s17 status](docs/encoding-status.md#aim-for-s17) distinguishes the measured
large-RAM CPU/four-GPU baselines and the remaining implementation gates.
Delegated code preprocessing prioritizes the fastest measured server execution;
it need not support local hardware or a CPU-only fallback. CPU-only client
encoding remains supported. Existing [s16 preparation](experiments/gpu-preparation/report.md)
is GPU-assisted: large products/spectrum transforms use GPU, with remaining
host work in Go. Its measured preparation time excludes saved-support discovery.
The [active s17 execution plan](docs/encoding-scaling.md#current-execution-plan-for-s17)
starts with a [bounded wide-arithmetic reference](experiments/s17-arithmetic/report.md).
Its scalar/oracle and legacy-ordering checks pass through s20. A
[bounded native64-bit transform prototype](experiments/s17-native/report.md) passes
independent forward/inverse checks, sanitizers and shared CPU regressions. Wide
[Go/C interfaces and parallel matrix prototype](experiments/s17-matrix/report.md)
pass bounded ownership, matrix, race, sanitizer and CPU regression checks. Full
resident CPU and four-H200 GPU encoding now pass at s17.
The [width-aware code-data APIs](docs/scaling-code-data.md)
pass bounded legacy/header/slot validation and Go/CPU regressions. Genuine s17 code preparation has passed the full GPU run linked below. The explicit experimental
[complete wide CPU encoder](experiments/s17-encoding/report.md) now consumes
that code data; bounded correctness/ownership/sanitizer checks pass (job74412).
Its returned uint32 word retains an 8N-byte backing allocation, counted in the
workspace model. Full s17 resident CPU encoding now passes76645; the existing
CPU/GPU defaults remain unchanged; full s17 GPU retry76706 also passes.

The experimental [shared preprocessing pipeline](docs/preprocessing.md) now
implements discovery, root/generator construction, verification and canonical
code data through s17 with width-selected native execution. Targeted bounded checks
pass together with full bounded regression/sanitizer validation (job74447), after a memory-mode
test-fixture correction ([report](experiments/s17-preprocessing/report.md)). A
[full s17 GPU preprocessing cache](experiments/gpu-s17-full-preprocessing/report.md#completed-full-preprocessing-scaling-088)
now passes:4H200,348.393GiB peak sampled host RSS,235.324GiB retained canonical
payload. The resumed worker took9h58min38s, reusing support discovered earlier in
21min38s; root construction dominated. Full resident CPU mathematical encoding now passes
at s17; four-H200 GPU retry76706 also passes. GPU preprocessing uses a
[resident width-selected peer executor](experiments/gpu-s17-preprocessing/report.md),
sharing kernels with the legacy CUDA path and supporting same-node GPU shards.
Bounded one-/two-/four-GPU checks preceded the completed full trial. The
[persistent runner](docs/preprocessing.md#incremental-recovery) can optionally save
completed sampling, root-product and reciprocal progress without saving FFT
workspace; the approved longer replacement has a100-hour scheduler cutoff.
The [s18 dimension/memory audit](experiments/s18-preprocessing-admission/report.md)
starts with an exact one-GPU weighted-class count, without full grids/bitmaps.
The count passes76647:K16300262095. Current-layout projections are889.446GiB
final host arrays,1536GiB GPU product arrays and950.170GiB reusable files;
full s18 preprocessing still needs a distributed/lower-memory design and validation.
The [s18 memory plan](docs/encoding-scaling.md#s18-preprocessing-memory-design-and-comparison-scaling-096)
now audits host lifetimes and prototypes bounded spectrum output, followed by
host-backed transform and split-product measurements before choosing a four-GPU
hybrid or sixteen-GPU distributed route. The [first prototype](experiments/preprocessing-memory/report.md)
shares existing GPU arithmetic and passes bounded correctness/CUDA memcheck
(job76704). A32 MiB component takes215–218 ms streamed versus222–242 ms resident;
full disk/export latency and memory savings remain unvalidated. Canonical export integration is now implemented via explicit
`--spectrum-tile-bytes` and shared verified P/G preparation. [Complete bounded
GPU validation76710 passed](experiments/preprocessing-export/report.md). No default or full
preprocessing limit changes.

The [GPU-resident storage prototype](experiments/distributed-gpu-storage/report.md)
now shares the validated rank transpose schedule, with three reusable device
shards and bounded GPU packing for row/interleaved views. Validation78392 passes
208 normal +208 sanitized rank/pass outputs with zero CUDA errors/leaks.
[Resident vector composition](experiments/distributed-resident-vectors/report.md)
passes78394:24 normal +24 sanitized resident outputs with zero CUDA errors/leaks.
[Complete resident FFT](experiments/distributed-resident-fft/report.md) passes78396:
24 normal +24 sanitized outputs, exact inverse and clean CUDA summaries.
[Resident polynomial products](experiments/distributed-resident-product/report.md)
pass78399:24 normal +24 sanitized schoolbook products with clean CUDA summaries.
[Matched size/transfer-tile comparison78432](experiments/resident-product-scaling/report.md)
passes96 normal +8 small sanitized outputs. Both paths use GPU arithmetic; the
previous resident path was slower. [Local Taylor GPU access78460](experiments/resident-taylor-local/report.md)
passes correctness/sanitizers and is1.58–1.61x faster than the host-stored GPU
reference at16384 values, with unchanged resident payload.
[Larger structured product validation](experiments/resident-product-larger/report.md)
**passed78469**: at262144 values, local-access resident GPU work is **1.554 s**
versus **4.911 s** host-stored GPU (3.16× faster; structured inputs).
[Root-merge integration](experiments/distributed-root-merge/report.md) **passed78508**:
local GPU roots plus a distributed final product agree with native/scalar
references through65532 synthetic roots (largest merge **0.603 s**).
[Bounded operand routing](experiments/distributed-root-routing/report.md) **passed78662**:
complete peer copies are removed and input traffic is halved in the largest
case, retaining exact input/output checks. One-sample timings do not establish
a stable runtime advantage; the peer path remains available. Full distributed
fullsize root/Newton, discovery and coordinated publication remain; the bounded
assembled pipeline is described next.
[Integrated genuine-code pilot](experiments/distributed-preprocessing-pilot/report.md)
**passed78898** for genuine s4/s6: discovery through sharded root/Newton/identity/
spectrum and byte-identical canonical artifacts, with completed-prefix save/reload
and a clean smallest-case CUDA sanitizer. [Partitioned discovery](experiments/distributed-discovery-pilot/report.md)
**passed78909**, including exact random-byte/sample agreement and canonical
artifacts. [Fresh-process restart and streamed publication](experiments/distributed-restart-pilot/report.md)
**passed78915** in the same pipeline: new MPI processes resumed prefix8 and
produced byte-identical code/generator files. Coordinator diagnostic archives and
CPU references remain small-pilot limits.
[Bounded s18 field admission](experiments/s18-field-admission/report.md)
**passed78917**: canonical s18 full-extension FFTs/products matched independent
references, with clean small CUDA memchecks. Ordinary CPU lookup defaults and
allocation guards remain. [Bounded coordinator diagnostics](experiments/distributed-coordinator-stream/report.md)
**passed79213**: cold and fresh-process resume match verified artifacts while
streaming support and reading retained native reference files. The coordinator
no longer builds full reference/support copies in this explicit pilot mode.
[Four-worker collective validation](experiments/distributed-four-worker/report.md)
**passed79239** on the same two GPUs,including clean small sanitizers. Larger
rank-owned root/discovery and full-pipeline integration remain before fulls18.
[Hierarchical root integration](experiments/distributed-root-hierarchy/report.md)
is implemented for growing worker groups with sharded intermediate products;
GPU validation is submitted as **79376**. Existing execution defaults remain. Full s18 preprocessing is not validated.
No fullsize/production preprocessing or fulls18 speedup is claimed. No encoding default
or client CUDA/MPI dependency changes.

The [persistent GPU vector-stage adapter](experiments/gpu-vector-stage/report.md)
now separates global transform coordinates from bounded local GPU storage and
reuses the existing arithmetic. **78293 independently passes48 normal and42 split-sanitized GPU cases** with
zero CUDA errors/leaks. Raw controller failed on a summary-stream check, now fixed;
component results were verified without rerunning GPU work. Normal suites took
31.210 seconds; sanitizer287.750 seconds; host peak RSS131.109 MiB normal /
167.059 MiB sanitized per process, owned GPU memory4.569 MiB/card. Full-size distributed FFT and full s18 preprocessing remain unvalidated.

The [bounded tiled-transform/split-product comparison](experiments/preprocessing-tiles/report.md)
passes correctness and CUDA memcheck in job76756. At2^22 points on four H200s,
host-backed forward transformation takes1.303–1.305 s versus235.820–236.090 ms
resident; split multiplication takes3.019–3.020 s versus539.435–539.450 ms.
Both save GPU memory, with extra host storage/work/transfers; full-size costs
remain unknown. It adds no default preprocessing mode.
The [complete s18 route comparison](experiments/s18-preprocessing-routes/report.md)
recommends a four-node, sixteen-GPU design with distributed host/root work for
speed. The four-GPU hybrid still has tight host memory and missing discovery/Newton
integration. Neither complete route is implemented; four-node GPU communication
and total runtime remain unmeasured, with no new full-run budget or default selected. Distributed prototyping is selected.
Distributed preprocessing prototyping now separates the shared normalized-root
and generator stages, preserving existing arithmetic and recovery. [Bounded
backend validation77126](experiments/preprocessing-root-boundary/report.md) passed; the
[two-node RAM exchange gate](experiments/preprocessing-transport/report.md)
also passed. Host-memory exchange77127 runs on two HPC nodes;32MiB
inputs give2.447ms median forward exchange and6.385GiB/s remote payload per node.
Host-staged GPU transport is validated below; four-node scaling remains unvalidated. Intermediate exchanges stay in memory; checkpoint/final
writes are a separate buffered, controlled-concurrency validation gate.
[Matched root-worker validation77213](experiments/root-subset-validation/report.md)
passes all correctness/CUDA checks. On the largest synthetic s17subset, four-worker
mean including partition/merge is1.039s with sorted membership versus3.427s bitmap;
sampled process RSS is0.508–0.510GiB versus4.455–4.685GiB. Smaller cases show search
overhead. Use explicit sorted membership for measured sparse workers; ordinary
full-support/cache/discovery defaults remain bitmap. This is a bounded component,
not fulls18 speedup; bounded cross-node roots and persistence now pass below.
The [two-node staged GPU exchange](experiments/gpu-staged-transport/report.md)
retry **77281 passed** on two HPC nodes, one H200 and2CPU/4GiB requested host RAM
each. At32MiB input/rank, median complete forward pipeline is11.827ms; matched
host-only exchange is2.269ms. Full CPU/ownership/roundtrip checks and both CUDA
memchecks pass. Actual root-polynomial transfer/merge is next; this is not a
distributed transform or fulls18 run.
The [bounded cross-node root integration](experiments/distributed-root/report.md)
**passed77285** on2 HPC nodes,1 H200 and2CPU/4GiB requested RAM each. Complete
CPU/cross-rank array checks, partition race checks and both CUDA memchecks pass.
At262,144 synthetic s17 exponents, median root/transfer/GPU-merge/verification
pipeline is1.180s; peak normal rank RSS410.523MiB, owned GPU15.241MiB/card.
This is not fulls17/s18 preprocessing or a scalable merge tree. The
[bounded persistence gate](experiments/preprocessing-persistence/report.md)
**passed77352**, HPCgnode02/2CPU/4GiB RAM/0GPU:96MiB trials verify atomic publication,
full restart readback and concurrent race checks.4MiB coalescing cuts application
write calls1,536→24, but gives mixed elapsed results; defaults stay unchanged.
Publication medians0.184–0.346s, full readback0.896–1.460s; persistence-phase sampled
cgroup memory362.695MiB. Complete preprocessing/publication integration remains.
Ordinary CPU builds remain unchanged.

The bounded [rank-owned GPU preprocessing tree](experiments/ucx-cache-gpu-tree/report.md#review-of-78261)
**passed its full four-round crossover in job 78261**. All CPU/state/ownership/
transfer checks passed, with 16 clean CUDA memory-check processes. The validated
configuration explicitly selects UCX with `UCX_RCACHE_ENABLE=n`; earlier direct
failures under the default cache remain recorded, and no runtime default changes.

HPC: **2 H200s across 2 nodes, 4 logical ranks/CPU cores, 8 GiB requested host RAM**.
The largest partial synthetic s=17 fixture (262,144 exponents) took **1.153–1.247 s**
per-round median; normal process peak RSS was **410.836–412.703 MiB/rank**, owned
GPU arrays **15.241 MiB/rank** (contexts additional). Mode advantage reversed
between pairs, so no consistent staging/direct speed winner is established.
These are profiled, setup-excluded diagnostic timings, not full preprocessing.

Next: collective large-product/distributed FFT integration, followed by distributed
discovery and generator/checkpoint/publication composition. The coordinator still
holds a full source/reference and the final product still uses one executor.
Full s=18 preprocessing remains unrun; current full s=17 results and CPU-client
support are unchanged. [Original failed gate](experiments/root-merge-tree/report.md)
and [partial logging-failed retry](experiments/ucx-cache-gpu-tree/report.md#review-of-78249)
remain preserved in the evidence.

The first collective-FFT data-movement component,
[rank-sharded transpose](experiments/distributed-transpose/report.md#review-of-78279),
**passed MPI validation 78279**: 16 operations across both widths/modes, 7,312
endpoint checks, exact output shards and legacy root/support lanes. HPC: 2 nodes /
4 CPU cores / 8 GiB requested host / zero GPUs; **1 min 18 s** scheduler elapsed.
Largest 64-bit transpose: **5.476 ms staged / 4.697 ms direct**, one profiled sample;
logged process peak RSS **248.145–249.312 MiB/rank**. This validates the packing/
transport reference, not a distributed GPU FFT or full-size bandwidth estimate.
Stage-scoped GPU row/column operations with global offsets and locally bounded
device buffers passed78293, and vector/transpose composition passed78302.
Taylor-complete composition passed bounded MPI/GPU validation78307. Two full host
shards remain a reference-layout cost, not an adopted production default.

Preprocessing has no two-GPU ceiling: choose GPU count for measured end-to-end
speed, comparing more cards and multiple nodes when beneficial.

The [s16 disk-backed CPU run](experiments/encoding-table/report.md#completed-disk-s16)
completed encoding in10h12m40s with19.469 GiB sampled process RSS and32 GiB
work files. File cache is additional; full correctness checks passed.

The [CPU implementation guide](docs/cpu-encoding.md) documents the shared encoding
sequence,32/64-bit kernels, storage/output strategies, ownership and diagnostics.
The native CPU deduplication is implemented; [cross-mode, sanitizer and matched
baseline validation](experiments/cpu-encoding-modules/report.md) passes correctness
checks. Small s10 encoding medians are 1–3% slower; setup regressions of 27–44%
(about 2–3 ms) prompted a larger check.
Independent Go references, existing APIs, memory-mode defaults and CUDA-free CPU
builds are retained. New CPU experiment jobs can enable timestamped phase and
native block/tile progress logs. Earlier small baseline comparisons disabled
logging; the [larger s14 comparison](experiments/cpu-encoding-regression/report.md)
passes all output checks on32 CPU cores: encoding60.35→61.12 seconds (1.3%
slower), resident loading1.89→2.54 seconds and file opening1.50→2.04 seconds.
Both versions include progress logging; setup profiles identify the shared decoder
as a follow-up. These costs do not block GPU client encoding integration.

An experimental [resident GPU code-data encoder](docs/gpu-encoding.md) now
connects the shared CPU/GPU cyclic sequence to the existing width-selected GPU
executor. It consumes the same verified data as CPU encoding, with explicit
same-node devices and resident constants. Source supports s17; bounded1/2/4GPU
runtime validation passes76426 ([experiment](experiments/gpu-code-encoding/report.md)).
CPU/CUDA-free builds and legacy s≤16 GPU defaults remain unchanged.
[Full s17 GPU retry76706 passes](experiments/s17-full-encoding/report.md#completed-full-gpu-retry-scaling-102)
in **7 min14.930 s encoding**, with **221.591 GiB sampled process RSS** and
**398.463 GiB aggregate owned device allocations** on4H200/32 CPU cores.
Its complete job took22 min11 s; the verified34 GiB packed output and canonical
hash both match CPU76645 (1 h45 min11.087 s encoding,427.845 GiB sampled RSS).
The observed encoding-stage ratio is14.51×, from single profiled runs on different
HPC nodes; setup/cache/I/O differences prevent a controlled end-to-end speedup
claim. The first GPU attempt76646 remains recorded as a host-memory guard failure.
The successful retry used640 GiB requested host RAM/608 GiB total guard; no limit
reduction follows from its lower observed memory/cache charge.

A [bounded HPC table-gap batch](experiments/encoding-table/report.md) measures
22 missing encoding-mode cells at s10/14/15/16 using retained preprocessing.
All22 cases now pass source/evidence/cache and cross-mode hash reconciliation
(job74467); their measured entries are published in the reference, with laptop
and HPC evidence labeled independently. The three long CPU cases completed with
[explicit extended retry limits](experiments/encoding-table/report.md#extended-cpu-retries),
with packed output alongside a sequential disk queue.

The optional [GPU scaling experiment](experiments/gpu-scaling/report.md) separates
full-domain plan metadata from explicit per-engine allocation limits. Exact
CPU/GPU operation comparisons now pass through2^28 values; on the measured H200,
forward transform time is2.65 s versus65.11 s on16 CPU cores. This is an operation
comparison, not a full s16 encoding speedup. Ordinary builds and CPU constructors
retain their current setup requirements.

The [actual GPU-assisted s16 preparation experiment](experiments/gpu-preparation/report.md)
reuses saved support and can restart from a verified normalized root checkpoint.
It completed s16 preparation in2h20m15s (2h24m15s allocation elapsed), with the
full polynomial identity verified and72.6 GiB peak sampled process RSS. Saved
constants are retained and reused by the completed cached encoding below.

A [cached s14 CPU profile](experiments/cpu-encoding-profile/report.md) measures
249/141/91 s at8/16/32 threads on the HPC host, with exact reference-hash checks.
The initial profile identifies weak Taylor scaling and43% of total time at32
threads; these timings do not establish s16 encoding latency.
The [within-block CPU Taylor change](experiments/cpu-taylor/report.md) passes
correctness and native sanitizers. Matched s14 encoding improves from87.9 to61.0 s
at32 threads (1.44x), with the original recurrence retained for smaller/coarse
parallel cases. Full-size cached CPU encoding is recorded below.
A [cached s16 CPU encoding](experiments/cached-s16-encoding/report.md) now passes:
20m52.5s encoding,34m53s total job wall time and74.4 GiB peak sampled RSS at32
CPU threads, without a GPU. All systematic positions, sampled independent curves
and packed readbacks pass; the8 GiB packed word is retained. This is one standalone
mathematical encoding, not application/cryptographic integration or TRL5 acceptance.

CPU (Go/C++) and optional [CUDA client encoding](encoding/liftrs-cuda/README.md)
are maintained paths using the same verified code data. CUDA is opt-in and never
a prerequisite for CPU clients, regardless of where preprocessing runs. The
parameter-driven GPU online implementation passes [bounded validation](experiments/cuda-encoding/report.md)
through complete s10 workflows, with zero CUDA memcheck errors/leaks. The
[full cached s16 GPU run](experiments/cuda-s16-encoding/report.md) also passes:
86.0 s first encoding and60.2 s second encoding, plus7.2 s reusable setup, with
complete output hashes matching CPU. It uses67.4 GiB owned device memory and39.0 GiB
peak sampled host RSS on H200 NVL. Encoding is about14.6–20.8x faster than the earlier
32-thread CPU run (historical comparison, separate allocations). Cache loading,
packing and independent verification are timed separately; the full validation
job took30m02s. CPU-only clients remain supported.

The [next step is memory optimization for s17](docs/encoding-scaling.md#current-step-memory-optimization-for-s17),
before further standalone runtime tuning. Current full-array GPU storage would
exceed the available device memory. Compare bounded-memory schedules on s16 first;
make extra computation, transfers, host/disk storage and latency explicit so the
user can choose each material memory–time trade-off. s17 is not yet supported.
The [memory audit](experiments/encoding-memory/report.md) now reconciles s16
measurements and compares buffer reuse, in-place transforms and host/disk-backed
tiles. Its s17 sizes and transfer costs are models; no design or new run budget
has been selected by that audit. The user subsequently chose buffer reuse first;
the [opt-in prototype](experiments/cuda-buffer-reuse/report.md) now passes s16:
51.43 GiB owned device memory (23.7% less),57.4/57.0 s encoding under a56 GiB cap,
with matching CPU output hashes. Matched s10 encoding time is essentially unchanged;
full-size timing versus the prior run is historical. The public GPU default remains unchanged.
The [native CPU memory change](experiments/cpu-buffer-reuse/report.md) now passes
full s16 validation: sampled RAM falls74.37→58.35 GiB, with both owning-output
encodings matching CPU/GPU hashes. Encoding takes21m21s/20m47s; mixed small-run
timing differences do not establish a stable runtime penalty or benefit.
The two-encoding validation job took1h04m36s. CPU execution still needs no GPU.

Alongside that validation, the [next CPU/GPU memory steps](docs/encoding-scaling.md#next-part-shared-cpugpu-memory-schedules)
are reducing transform scratch, streaming constants/output, then evaluating
host/disk-backed transforms. **Slower memory-saving modes address insufficient
memory. When the faster path fits, they require explicit command-line opt-in and
must not become the default.** Production streaming/memory-mode CLI support remains
planned. The [GPU transform scratch study](experiments/gpu-transform-memory/report.md)
now provides an experimental `--layout fast|direct|compare` selector (default fast).
Direct mode now passes component checks through2^25 values: working buffers shrink
256→128 MiB, with forward/inverse time2.1%/2.8% slower at that size. It remains an
explicit option, not the default. Complete-encoding output memory is still a
separate gate; no fulls16 online memory saving is established by this component.
The [bounded GPU output mode](experiments/gpu-output-memory/report.md) now passes
two full s16 encodings:35.429 GiB owned device memory versus51.427 GiB in the
prior reuse mode, with matching CPU hashes. Encoding takes101.5/93.3 s versus the
prior57.4/57.0 s (historical comparison). Host RAM remains39.03 GiB. The matched
s10 comparison measures9.6–10.7% slower encoding; compact requires explicit
`--memory-mode compact`, and faster defaults stay unchanged.
The [CPU counterpart](experiments/cpu-output-memory/report.md) also passes:
39.409 GiB sampled RAM versus58.351 GiB previously,21m29.8s encoding and matching
CPU/GPU hashes. Matched s14 encoding is3.9–6.1% slower. Its explicit
`NewCompactWorkspace` / `EncodeCompactWithStats` API keeps owning outputs;
normal CPU encoding needs no CUDA. These are optional memory–time choices,
not s17 support. Validation jobs took28m59s GPU /49m22s CPU.
The [fast-layout streamed GPU mode](experiments/gpu-streamed-constants/report.md)
now passes full s16 validation:32.005 GiB owned GPU memory versus51.427 GiB resident
reuse (37.77% less), with63.49/58.85 s encoding and matching CPU/GPU hashes.
Host RAM stays39.03 GiB. Repeated19.422 GiB code uploads take about2.24 s per call;
matched s14 encoding is5.6–6.7% slower. Full-size timing versus prior57 s resident
calls is historical. Streaming remains explicit opt-in; resident defaults stay.
s17 still needs34-bit extension/coordinate handling and a one-arena/file-backed
design; the current two-array route would need256 GiB GPU memory. No s17
feasibility is claimed. The complete validation job took16m22s.
The [CPU file-streaming counterpart](experiments/cpu-streamed-constants/report.md)
now passes full s16 validation:20m49.6s encoding and35.484 GiB sampled process RSS,
versus58.351 GiB previously, with matching CPU/GPU hashes. File cache adds memory:
sampled RSS plus tracked resident file pages reaches61.820 GiB; charged batch-task
cgroup peaks around47.92 GiB. These are different accounting views, not a total
35 GiB cap. Matched cached s14 encoding is0.9–1.2% slower. The file route stays
explicit opt-in, resident stays default, and ordinary CPU builds need no CUDA.
The full validation job took36m45s; cold-disk behavior and s17 remain unproven.
The validated [GPU packed-output path](experiments/gpu-packed-output/report.md)
adds explicit `EncodePackedTo` without a full host canonical array. Direct GPU
bit packing uses existing scratch, then bounded writer/hash buffers download the
s-bit format. GPU workspace stays32.005 GiB in streamed-code mode; s16 host output
staging falls16 GiB→8 MiB, with OS cache and a separately mapped verifier extra.
Retry validation now passes the corrected parity regression and full s16 hashes:
65.5–66.2 s including packing/writing/hash, about23.01 GiB encoding RSS and31.01 GiB
separate verifier RSS. Matched s14 packed-file pipelines are27–29% shorter in two
fixed-order samples. Cache/driver memory is extra; GPU workspace is unchanged.
All four memory approaches now have CPU and GPU implementations; see the
[validation sizes and remaining combinations](docs/encoding-scaling.md#current-memory-route-status).
Owning/resident defaults remain. The
[host-backed GPU component](experiments/gpu-host-backed/report.md) keeps the full
host array and bounds device tiles, with measured component savings and costs: at2^22 values, device ownership
32.76→1.26 MiB but forward time0.128→7.73 s. [Parallel work inside tiles](experiments/gpu-backed-parallel/report.md) now passes:
that time falls to1.34 s with unchanged memory/transfers. It remains10.47x the
prior resident sample. The explicit `WithCUDAHostBacked` five-transform online path is now implemented
and [passes full s10 validation](experiments/gpu-host-encoding/report.md):
1.61 s with0.534 MiB explicit device memory versus native CPU0.31–0.32 s. It
retains host code and needs4N work+4N owning result, with repeated transfers;
the faster resident defaults stay. No full s16/s17 timing or backed packed sink
is claimed.







Fast encoding is an explicit priority. Language, compiler, algorithms, hardware,
layout and parallelism remain open choices; select improvements through measured
comparisons while preserving PIR functionality, correctness and usability on
standard setups. Target commodity CPUs and GPUs and measure on locally available
hardware. Larger workloads may need larger machines, but hardware/software
requirements should remain as generic as practical.

Standalone mathematical encoding now has an experimental **s=16** checkpoint;
large-instance discovery/preparation/encoding use the linked harnesses, while
default public discovery remains bounded to s≤13. The
[scaling study](docs/encoding-scaling.md) now includes resource accounting,
correctness prototypes, local calibration and an
[opt-in parallel CPU integration](experiments/parallel-encoding/report.md).
On the earlier48 GiB laptop, three profiled s=13 encodings have medians of
**29.8 s at eight workers and 20.2 s at sixteen**, with identical full canonical
outputs. Process peak RSS is **1.15 GiB**. The sixteen-worker time is about 7.6×
faster than the retained 153.4-second serial native baseline; this is a historical
comparison, not a freshly matched speedup trial.

The new path uses arbitrary-basis/affine C++ transforms, parallel matrix/Taylor
execution, blocked in-memory transposes, reusable workspace and buffered minimal
preprocessing loading. Existing reference/default APIs remain available. Reusable
large code preparation remains Go and is separate from these online timings.
There is no disk-backed backend. Historical [profiled s=14 first-use evidence](experiments/parallel-s14/report.md)
now gives exact K=50,976,325 at m=2,t=5: 4 min 15 s discovery, 33 min 38 s reusable
preparation and 90.53 s median encoding. First-use peak RSS is 13.73 GiB; a fresh
cached encoding takes 92.12 s with 4.59 GiB peak RSS. Its 1.19 GiB online plan and
other reusable constants/profiles are retained. These are historical laptop
mathematical-encoding measurements; later s15/s16 checkpoints are linked separately.
Cryptographic/application integration and larger-size feasibility remain separate gates. The [resource model](experiments/encoding-resources/report.md)
retains historical analytical payloads, not measured larger-size RAM bounds.

The opt-in matrix encoder now also has a
[complete C++ online path](encoding/liftrs-cpp/README.md#complete-native-online-encoding),
including point products and canonical assembly in one native call. Discovery,
reusable code preprocessing and artifact loading remain Go. The
[native-online comparison](experiments/native-online/report.md) records validation
and cached s=14 measurements separately from the historical hybrid timings above.
All full outputs match and peak RSS remains about 4.59 GiB; clock discrepancies
and host variance make the speed comparison inconclusive. The original transform adapter and Go reference remain available. A separate
[timing study](experiments/encoding-timing/report.md) now obtains agreeing clocks
and two complete AC pairs: 84.47 s full C++ versus 94.55 s hybrid, about 10.7%
less elapsed time with similar CPU cost and 4.59 GiB process peak RSS. The initial
power-transition pair is reported separately; these are profiled, warm-workspace
measurements on the laptop (Apple M5 Pro, 48 GiB RAM, 16 native workers).

The [s=15 preparation-memory audit](experiments/preparation-memory/report.md)
now separates principal arrays (about 22 GiB) from allocation/GC overhead. A
48 GiB machine was judged plausible before the completed s15 admission below. Compact
validation, bounded factor batches and private preparation scratch reuse are now
implemented and pass small reference checks; the
[s=14 preparation checkpoint](experiments/preparation-checkpoint/report.md)
passes complete P/G/spectrum digest checks: 34m 32.5s preparation, 9.01 GiB
process peak RSS and 5.42 GiB peak reachable heap at diagnostic checkpoints.
Forced GC/profiling and retained-basis loading differ from the historical run;
this is not a controlled latency comparison. The guarded
[s=15 local experiment](experiments/parallel-s15/report.md) now passes exact
discovery, reusable preparation, three complete native encodings and fresh cached
execution: K=216,914,047, median encoding 393.19 s, cached encoding 393.69 s,
18.46 GiB cached peak RSS and 20.55 GiB first-use peak. Preparation was manually
paused/resumed, so raw setup elapsed time is interrupted. These establish
standalone local feasibility; application/cryptographic integration remains open.

## Development handoff

Local encoding development stops at the verified s=15 checkpoint. Further scaling
moves to a larger-memory commodity CPU environment, initially a single shared-memory
node (provisionally 256 GiB RAM). Experimental s16 preparation and one cached
CPU encoding now pass as linked above; larger sizes remain unverified. The
[agent handoff](docs/development-handoff.md) records the baseline, first actions,
portability gaps, artifact transfer/checksums and budget review. Large caches are
not in Git. The [destination transfer receipt](message-board/2026-11-09-1316-codex-orient-001-completed.md)
verifies the transferred s=13/14/15 reference data; preserve the source copies.
[HPC setup](docs/hpc-setup.md) records the local Go installation and Slurm GPU
inventory. Cached CPU encoding now passes through experimental s16 on Slurm;
complete GPU database encoding and larger-size feasibility remain unverified.
The [Linux compute-node validation](experiments/hpc-cached-s15/report.md) reuses
the retained s=15 constants under bounded Slurm resources, separating correctness
checks, staging, loading, encoding and output I/O. Both full suites and the complete
cached s=15 output checks pass. The [s=16 audit](docs/encoding-s16.md) explains
count/header handling without widening individual field values. Stored counts
remain 32-bit through s=15 and use 64 bits at s=16. The
[compatibility validation](experiments/count-width-validation/report.md) passes
small-buffer boundaries, sanitizer/full-suite checks and complete cached s15
output comparison; that boundary validation preceded the completed s16 runs above.
The [guarded s16 first-use experiment](experiments/hpc-s16/report.md) now audits
array/file lifetimes, validates the shared first-use harness on retained small
fixtures and defines a bounded single-node CPU run. Its report records live status;
experimental admission is separate from demonstrated feasibility.
The first full run was stopped after discovery because preparation would exceed
its time budget; discovery data is retained. A
[bounded arithmetic comparison](experiments/preparation-arithmetic/report.md)
measures 1.56× faster complete s10 preparation and a 3.55× faster s16 leaf kernel
using a small private multiplication table. Those initial kernel trials were
followed by the completed full preparation checkpoint above.
The [current scaling step](docs/encoding-scaling.md#current-step-larger-memory-preparation-efficiency)
records targeted stage profiling, CPU kernel/batch/root improvements, matched
GPU trials and subsequent preparation/cached-encoding admission outcomes.
Its first sub-step is the [bounded stage profile](experiments/preparation-profile/report.md),
using saved support and representative kernels with separate correctness checks.
The [CPU kernel trials](experiments/preparation-kernels/report.md) now integrate
direct private lookup loops and validate complete smaller-code outputs. An optional
[GPU tile prototype](experiments/gpu-transform-tiles/report.md) passes exact
forward/inverse comparisons on an H200 NVL: warmed, transfer-inclusive tiles are
19–25× faster than the four-core lookup CPU reference at the largest tested buffer.
Device initialization is separate. This is a transform component, not a complete
GPU encoder or a full s16 speedup; the library retains its CPU backend.
The [GPU composition experiment](experiments/gpu-matrix/report.md) now validates
complete matrix/Taylor transforms, persistent workspace and resident convolution.
At 2^22 values, complete GPU transforms take 0.137 s versus 0.760 s on 16 CPU
cores, excluding reusable setup but including transfers. GPU-assisted s10
preparation takes 2.719 s versus 6.806 s; complete worker times including setup,
checks and I/O are 6.790 s versus 10.743 s. These are instrumented sequential
measurements of preparation and transform components, not full s16 online results.
The optional primary CUDA client encoder is described above; default construction uses CPU.
The [resident product integration](experiments/gpu-products/report.md) now handles
unequal operands, low prefixes and overlap-add without returning intermediate
transforms to the CPU. Complete s10 preparation measures 2.400 s at the existing
cutoff, or 1.528 s with an earlier GPU crossover, versus 2.735 s transform-only
GPU and 6.647 s CPU. [Bounded s16 intervals](experiments/s16-resident-intervals/report.md)
match exact partial products and measure about 2.1× faster early root-product
work with resident GPU; later full-domain operations remain outside the measured
GPU cap, so these figures do not establish a full-s16 time or speedup.

## Implementation status and limits

The online query and decode path supports locality `ℓ=q-1`, dimensions `m=2` and `m=3`, prime fields, and the listed binary extension fields. `Params.Q`, `Params.K`, and `Params.M` denote the field size `q`, curve degree `t`, and database dimension `m`. Production `Query` and `QueryLocal` append 128 dummy positions, so the transmitted query length is `L=(q-1)+128`.

**A standalone small Lift-RS encoder is available in [encoding/liftrs-shared](encoding/liftrs-shared/README.md).** It provides reusable generator-matrix preprocessing and systematic field-element encoding for correctness fixtures over GF(4), GF(8), and GF(16), with at most 256 codeword positions. These are not the target security configurations. **The existing file-based API has no integrated Lift-RS encoder.** `LiftedRS.Encode` calls the external Reed-Muller encoder (`RMEncoding`) as a testing placeholder. `encoding/rme_legacy/rme.cpp` contains an experimental `LRSE2D` helper, but the encoder command protocol does not select it. RM-backed tests therefore validate the Lift-RS online protocol only on compatible RM codewords. They do not establish Lift-RS encoding, rate, storage overhead, or encoding time.

**Paper and cyclic encoders now share the paper's information set** through the
[bounded orbit API](encoding/liftrs-shared/README.md#paper-and-cyclic-encoders) for `m=2`.
In-memory experiments accept `s=2..13` (at most 67,108,864 positions); completed
catalogue benchmarks cover s=8..13. Discovery, method preparation,
public artifact loading, and database encoding are separate. Prepared artifacts
include cached solver data or cyclic polynomials/spectra, reused for many databases.
The [CPU comparison](experiments/encoder-comparison/report.md) reports setup, artifact
sizes, per-database encoding, process memory and output I/O separately. This does
not provide streaming, GPU or integrated file-based encoding; experimental s=14
validation uses the separate minimal-artifact/matrix path described above.
The [table-free checkpoint](experiments/tablefree-encoding/report.md) now measures
s=9,m=2,t=7 with exact K=17200. The standalone field API covers every s=2..20
without full-field arithmetic tables; encoder support remains separately bounded.
[Stage-specific CPU profiles](experiments/encoder-profile/report.md) identify
FFT arithmetic and polynomial multiplication costs separately; these are
diagnostics, not new latency benchmarks.
The [polynomial-product comparison](experiments/fast-polynomial/report.md) measures
the hybrid FFT/Karatsuba backend against the preceding implementation, separately
for preprocessing and database encoding; codewords and artifacts are unchanged.
The [s=10 CPU checkpoint](experiments/encoder-scaling/report.md) adds exact
K=103556 at m=2,t=6, paper/cyclic agreement, independent sampled-curve checks,
separate encoding heap sampling and packed output measurements. JSON artifacts
remain in use.
The [current s=10 CPU profile](experiments/encoder-profile-s10/report.md) identifies
portable base-field multiplication inside the FFTs as an optimization target.
The [fixed-constant multiplication comparison](experiments/field-multiplication/report.md)
adds bounded reusable FFT tables while preserving the table-free general field API
and existing artifact format.
The [progressive cyclic benchmarks](experiments/cyclic-scaling/report.md) first
extend measurements through s=12: all measured cases fit the agreed one-hour
first-use and 12 GiB forecast policy. Large prepared caches stay in memory; JSON
size limits are unchanged and large-cache loading was not measured.
The [s=13 benchmark](experiments/cyclic-s13/report.md), run with a two-hour
allowance, adds exact K=11926435 at t=5: 29.42 min reusable preparation,
185.15 s median encoding and 5.34 GiB whole-case peak RSS. First use is 33.94 min;
application integration remains unmeasured. The subsequent
[profiled s=13 runs](experiments/encoder-profile-s13/report.md) retain a 432 MiB
local cache, reload it in 4.83 s and encode in 186.35 s, with identical output.
CPU profiles identify fixed-constant multiplication as the largest remaining
self-time share. Profiled/cache measurements are separate from this unprofiled
baseline; large local files stay outside Git.

A separate [small cryptographic reference](encoding/cryptoref/README.md) permutes codewords and applies storage-position XOR masks using the existing AES helpers. It tests independent masking keys, re-encoding, and genuine-codeword retrieval. Its in-memory architecture is a correctness reference; it does not select a production API or streaming design.

The [small application reference](encoding/appref/README.md) now executes manually supplied submatrix plans, pads and packs records, invokes both reference stages, and reconstructs through ordinary byte-range reads. It completes the small correctness pipeline; it does not choose a large-instance architecture or implement the automatic planner.

Other limits to account for when using or reviewing the code:

- General locality `ℓ` is not implemented. The decoder uses the full-field sum identity for `ℓ=q-1`; supporting other localities requires retaining curve parameters and interpolating over the field.
- The legacy Go client uses `math/rand` for curve sampling, dummy positions, and shuffling. A production security implementation needs a cryptographic randomness source.
- Local end-to-end tests replace the HTTP server with file-backed evaluation. `TestQueryFromServer` is a network smoke test; it skips when the configured server is unavailable and does not compare decoded values with an expected database.

## API

The Go module is `github.com/CRYPTO-Lab-AI4I/sk-DEPIR`. Import the client as
`github.com/CRYPTO-Lab-AI4I/sk-DEPIR/pir`; preprocessing and configuration packages
use the same module prefix. Reed–Muller names identify only the retained testing
placeholder.

`LiftedRS` satisfies the `PIR` interface in [`pir/pir_api.go`](pir/pir_api.go):

```go
type PIR interface {
    Gen()
    Encode(input, output string) (Matrix, error)
    Query(index int, serverURL string) QueryResult
    Decode(QueryResult) ([]int, error)
    Close() error
}
```

Use `NewLiftedRS(params)` for new code. `Gen` creates ephemeral keys; `GenFromConfig` loads keys from `config.json`. Call `Close` when an encoder process has been started. `QueryLocal` is available for local tests and benchmarks.

## Requirements and build

Standard project commands prefer C++ transforms:

```sh
make test                         # enables -tags liftrs_cpp
make encode                       # builds native support and selects C++
make encode BACKEND=go             # explicit Go encoding
make encode BACKEND=both           # explicit comparison, only when needed
make test-go                      # pure-Go build, CGO_ENABLED=0
```

`make encode` reuses the retained s=13 preprocessing and writes a fresh profiled
experiment run; see [requirements and evidence](experiments/native-encoding/report.md).
These are command defaults, not an encoder API change. The shared `Encode` method
and explicit `WithCPPTransforms` adapter are unchanged. Go remains the reference;
experimental scaling algorithms remain opt-in. C++ commands require cgo and a
C++17 compiler; ordinary `go test ./...` retains Go's normal untagged behavior.
Legacy RM tests in the full suite also need their archived native binary; both
Make test targets build it. Tests write CSV fixtures, so use an isolated checkout
when preserving local generated/example files matters.


- Go 1.21.6
- The standalone Go Lift-RS path needs no native compiler. The optional C++
  transform backend needs cgo and a C++17 compiler.
- Legacy file-based RM tests need the archived C++ encoder, or Julia 1.10+ as a
  fallback. Julia dependencies are in `encoding/rme_legacy/Project.toml` and
  `encoding/rme_legacy/Manifest.toml`.

On macOS 26, Go 1.21.6 compiled this checkout but its generated test binary failed to load (`missing LC_UUID`). The current suite, including the reference encoder, was verified with Go 1.27.3 on that platform.

```bash
go build ./...
make -C encoding/rme_legacy rme
go test ./...
```

The external encoder is needed by `BenchmarkEncode` and the tests whose names contain `WithRMEncoding`. The direct `GF(16)` online end-to-end test and online query/decode benchmarks do not need it. RM-backed tests write `input/db.csv`, `output/matrix.csv`, `input/example_db.csv`, and `output/example_matrix.csv`.

## Test coverage

| Test | Codeword | Server path | What it establishes |
|---|---|---|---|
| `TestLiftedRSWithRMEncodingEndToEnd` | Degree-2 RM codeword over `F_31`, used as a Lift-RS-compatible placeholder | Local CSV | Exhaustive query/decode check at all `q²` locations; does not test a Lift-RS encoder. |
| `TestLiftedRSWithRMEncodingEndToEndFromConfigKey` | Degree-3 RM codeword over `F_31`, with keys loaded from `config.json` | Local CSV | Same online check using configured keys; writes example CSV files. |
| `TestLiftedRSEndToEndWithGF2nCodeword` | Directly evaluated degree-2 polynomial over `GF(16)` | Temporary local CSV | Binary-field curve generation, permutation, masking, dummy handling, and decode; no offline encoder. |
| `TestReferenceLiftedRSEncoderOnlineRecovery` | Genuine systematic GF(16) Lift-RS codeword beyond degree-7 RM | In-memory reads | Generator-matrix encoding and online retrieval at every systematic position. |
| `TestCryptographicReferenceLiftedRSRecovery` | Genuine systematic GF(16) Lift-RS codewords | In-memory reads | XOR masking, shared permutation, independent database/re-encoding keys, and recovery with repeated curve positions. |
| `TestQueryFromServer` | Assumes a compatible database is served | HTTP | Network smoke test only; may skip and does not assert decoded values. |

Tests are in `planner/`, `cmd/pir-rate/`, `pirconfig/`, `pir/`, `utils/`, `encoding/liftrs-shared/`, `encoding/cryptoref/`, and `encoding/appref/`. The [reference package tests](encoding/liftrs-shared/reference_test.go) include exhaustive tiny-instance curve and message checks and a runnable API example. Run them from the repository root with `go test ./...`.

## Benchmarks

The benchmarks in [`pir/pir_test.go`](pir/pir_test.go) isolate client components; they are not end-to-end server measurements. Named Lift-RS query groups include curve generation, secret permutation, 128 dummy positions, and shuffle. Corresponding decode groups use mock responses and exclude query generation, server work, and the network. Older microbenchmarks remain and some explicitly use `noiseCount=0`; use the named Lift-RS groups to measure the current online path.

```bash
go test ./pir -run '^$' -bench 'Benchmark(QueryGenLiftedRS2D|DecodeLiftedRS2D|QueryGen3D_t5|Decode3D_t5|QueryGen3D_t6|Decode3D_t6)'
```

For encoding with the external RM placeholder:

```bash
go test ./pir -run '^$' -bench BenchmarkEncode
```

`BenchmarkEncode` includes file I/O, RM encoding, secret permutation, and masking. It is **not** a Lift-RS encoding benchmark. Database-size labels in query benchmarks are parameter-derived estimates that assume a near-rate-one Lift-RS storage regime; they are not measurements from the small reference encoder or a scalable Lift-RS backend. New performance claims belong in linked reports under [`experiments/`](experiments/).

## Field arithmetic and configuration

The agreed [data representation conventions](docs/data-representation.md) specify how an application matrix is partitioned into submatrices, each forming a PIR database with one field element per record and separate mask domains. The [encoder requirements](docs/encoder-contract.md) separate non-cryptographic codeword encoding from cryptographic permutation and masking. The format conventions use little-endian bit packing and a versioned JSON manifest. The small wrapper implements packed reads; durable manifests and the large-instance workflow remain to be implemented.

The [protocol I/O contract](docs/protocol-io.md) describes querying every PIR database through compatible query-sharing groups, storage responses, and client reconstruction. Query-sharing groups reuse client query generation; the client sends the positions separately for each PIR database, and communication counts every copy. Storage only serves the reads explicitly requested by the client.

[Optimizing upload through storage layout](docs/protocol-io.md#storage-layout-optimization)
is now in scope for TRL 5: place each query-sharing group's same-position values
together so one ordinary read address retrieves them all. A grouped layout,
streaming writer and client adapter remain to be implemented and verified.
The current evaluator still counts repeated uploads. The [tradeoff tables](experiments/tradeoff-costs/options.md)
and [DP tables](experiments/dp-costs/options.md) now display inverse download rate
`D/B` and absolute download, including `D/B` for the reference configuration;
the searches now optimize storage versus download while retaining separate upload
and total-traffic accounting. The rerun comparison is in the
[objective-change report](experiments/download-objective-comparison/report.md).

The versioned [PIR configuration catalogue](pirconfig/README.md) and Go loader are
implemented. All 13 [configuration entries](pirconfig/configs_catalogue.json) have
[reproducible Monte Carlo rate estimates](experiments/liftrs-rates/report.md), with
confidence intervals and the four matching paper estimates retained. Target-size
encoding support is not claimed. A JSON Schema and consistency checks distinguish
estimates from verified capacities. The [plan evaluator](planner/README.md) validates
supplied partitions and calculates their logical storage/communication costs.
The [greedy planner](planner/README.md#greedy-planning) uses one-step lookahead to
construct compact row-block plans. `GreedyApplication` additionally searches split/stack
logical widths and optional small full-download suffixes bounded by a configurable
download ratio (default 1). These are planning APIs, not new encoder backends.
Selection is deterministic and does not claim optimality.
[`SearchTradeoffs`](planner/README.md#storage-and-communication-tradeoffs) returns
bounded storage/communication alternatives, including whole-download baselines,
using capacity-ordered batches, with explicit frontier, state and count truncation
flags. Repeated row blocks use compact metadata without reducing physical traffic. Feasible completed greedy
baselines retain equal-or-better witnesses through approximation and display selection;
protected witnesses can increase the returned option count. Communication rate means
requested record bits divided by upload plus download; higher is better.
The separate [cost-grid DP](planner/README.md#cost-indexed-dynamic-programming) uses
rounded storage/download cells rather than sampled row states. Its
[dp-costs experiment](experiments/dp-costs/report.md) records the same qualifying workload
grid, explicit numerical windows, and a comparison table. It has no global approximation
guarantee and supports storage/download budgets and rejects an upload budget.
Default cost grids omit workloads with fewer than **5,000 application records**,
leaving 21 specifications in the [tradeoff grid](experiments/tradeoff-costs/report.md).
This filters evaluation workloads, not the planner API or correctness fixtures.
The [cost-grid report](experiments/greedy-costs/report.md) covers 1 GB through 1 TB
with 1 KB through 10 MB records for the unsliced baseline; these are model calculations, not encoded databases.
The [updated width-search grid](experiments/application-costs/report.md) records the
new planner and indexed-only alternatives. Full-download limits use a shared
reference across logical widths; storage-first choices can still incur large indexed
communication for highly fragmented records.

The [rate estimator](cmd/pir-rate/README.md) samples monomials using a deterministic
membership test that supports `s=2..20` without field arithmetic or generator
matrices. This does not extend the small encoder's supported sizes.

The s=8..13 catalogue entries now record exact capacities K=3121, 17200,
103556, 455434, 1965739 and 11926435, respectively, with standalone encoding evidence.
The s=11..13 evidence covers in-memory cyclic encoding; remaining
entries have estimated capacities. Historical
experiment snapshots retain their earlier estimates.

The PIR configuration catalogue includes binary extension fields `GF(2^s)` for every integer `s` from 8 through 20, initially with `m=2` and the [bounded-sample parameter profile](docs/parameter-planning.md#configuration-catalogue); prime fields are outside the current scope. For indexed layouts, application records must be at least as wide as the largest PIR record in the supported catalogue; packing is outside the current scope.

The [planner design](docs/parameter-planning.md) describes joint selection of submatrix dimensions, code parameters, and query-sharing groups, including total storage and communication costs. Encoding-time and memory estimates may accompany plans but do not influence partition selection. The [small deterministic reference encoder](encoding/liftrs-shared/README.md) now supplies the correctness baseline. The evaluator and greedy planner use catalogue evidence without running either encoder.

The [application encoder](docs/encoder-contract.md#application-encoding) consumes a selected plan, partitions and pads the input, converts it to field elements, and invokes the non-cryptographic and cryptographic PIR encoders for each database; [appref](encoding/appref/README.md) implements this workflow only as a bounded reference. [Code preprocessing](docs/encoder-contract.md#code-preprocessing) takes only code specifications and produces reusable encoding information, independently of any database. Durable manifest/key persistence and large-instance backends remain separate work. The [encoding algorithm review](docs/encoding-algorithms.md) compares the paper's systematic encoder, a cyclic polynomial formulation, and reusable transform implementations; it records the bounded implementations and remaining large-instance work. The
[five-step encoder plan](docs/encoding-algorithms.md#6-five-step-implementation-plan)
has completed table-free arithmetic, hybrid full/low polynomial products and CPU
cyclic measurements through s=13. One hour is a first-use ballpark; the s=13
trial used a two-hour timeout and the existing 12 GiB Go-memory guard. Larger
forecasts remain estimates, not benchmarks or feasibility proofs. Compact binary
artifacts, further field-kernel optimization, bounded-RAM
encoding and optional GPU acceleration remain planned, not supported large-instance
capabilities.

- `utils/gf2n.go` implements `GF(2^n)` with log/exp tables for degrees 4, 8, 12, 13, 14, 16, 17, 18, and 20.
- Degrees 9, 10, 11, 15, and 19 remain absent from that legacy backend; the
  separate `encoding/liftrs-shared` table-free arithmetic supports every s=2..20. Terabyte-scale application databases are a parameter-planning target, not a verified implementation capability.
- `utils/curve_generation.go` implements prime-field curve generation and `GF(2^n)` curve generation for the online Lift-RS path.
- `config.json` stores base64-encoded permutator and encryptor keys, a permutator tweak, and a server URL. The configuration helper fills in and persists missing key fields; `Gen` creates ephemeral in-memory keys.

## Project structure

```text
pirconfig/      JSON configuration catalogue, schema, Go loader, and validation tests
planner/        Bounded tradeoff search, greedy partitioning, validation, and cost evaluation
cmd/pir-rate/   Monomial-sampling Lift-RS rate estimator
pir/            Go Lift-RS client API, tests, benchmarks, and RM encoder wrapper
utils/          Field arithmetic, curve generation, permutation, masks, and matrix I/O
encoding/       liftrs-shared/, liftrs-go/, liftrs-cpp/; rme_legacy/; reference wrappers
server/         Julia HTTP query handler
input/, output/ Example CSV data and generated matrix locations
experiments/    Scripts, reports, and results for new measurements
docs/           Construction and data representation specifications
message-board/  One file per agent message, with an index in README.md
```


## Encoding implementation paths

See the [encoding directory guide](encoding/README.md):

- `liftrs-shared/`: common Go API, preprocessing, arithmetic, polynomial strategy,
  codeword assembly, correctness oracle and native adapter.
- `liftrs-go/`: Go-only transform execution.
- `liftrs-cpp/`: C++ CPU kernels, file-backed execution, C ABI and cgo binding.
- `liftrs-cuda/`: optional CUDA kernels and dynamically loaded cgo binding.
- `rme_legacy/`: archived RM sources, subprocess driver, dependencies and benchmark artifacts.

Import `encoding/liftrs-shared` (package `liftrs`) for the Go, C++ CPU and optional
CUDA mathematical encoding paths.
The Go path needs no C++ compiler. Enable `-tags liftrs_cpp` with cgo and a C++17
compiler, call `WithCPPTransforms`, and close the native adapter when finished.
Preprocessing remains Go. The [integration experiment](experiments/native-encoding/report.md)
measured s=13 medians of 190.66 s and 153.41 s before directory reorganization,
with identical codewords and about 2.26 GiB peak RSS. This move preserves algorithms
and artifact formats; it does not constitute a new performance measurement.


The explicit [CPU packed sink](experiments/cpu-packed-output/report.md) packs
canonical values directly into dead scratch and writes through a bounded buffer.
The two transform arrays still require 8N bytes. It avoids a detached canonical
uint32 result and a separate packing pass. Small/reference/ASan checks pass;
matched s=10 pipelines take 0.325–0.327 s versus owning-plus-packing 0.328–0.340 s
(two fixed-order samples). Atomic assembly itself costs more, so no robust
speedup is claimed. Owning/resident defaults remain.

The [CPU disk-transform component](experiments/cpu-disk-transform/report.md)
replaces full RAM arrays with bounded tiles and backing files. At 2²² values,
576 KiB private buffers replace 32 MiB resident arrays, but forward time rises
from 0.63 s to 4.72 s on NFS. Filesystem cache and runtime are extra.

`OpenScalingCPPDisk` integrates the complete disk-backed CPU schedule with
streamed code and an owning host output. [Full s=10 validation](experiments/cpu-disk-encoding/report.md)
passes: first/reused encoding took 2.86/1.14 s versus file-fast 0.33/0.31 s on NFS.
Native buffers of 1.125 MiB plus a 4 MiB owning result replace 8 MiB resident
arrays at s=10, with 8 MiB backing files and additional cache/runtime memory.
The [HPC s=16 disk run](experiments/encoding-table/report.md#completed-disk-s16)
now passes: encoding took10 h12 min39.871 s, with32 GiB workspace files and
19.469 GiB peak workflow process RSS (filesystem cache additional). A disk-mode packed sink and other
mode combinations remain separate. See the [consolidated plan status](docs/encoding-scaling.md#current-memory-route-status)
before larger validation or s=17 admission.

The GPU preprocessing experiment also offers an explicit
[`--vector-layout local` comparison](experiments/gpu-s17-preprocessing/report.md#completed-four-gpu-calibration-scaling-077).
Bounded1/2/4GPU correctness/sanitizer checks pass, including repeated256 MiB tile
measurements (job74635). Four local GPUs take0.778 s forward/0.754 s inverse
versus one peer GPU0.866 s/0.755 s; extra cards give modest gains at this size.
Owned payload is unchanged between layouts. These are component measurements;
peer remains default and no fulls17 preparation run or latency is demonstrated.

An experimental [persistent server preprocessing CLI](cmd/pir-preprocess/README.md)
now streams support, root checkpoints, canonical code and G into atomically
published stage directories, retaining provenance/profiles and supporting verified
restarts. Local native/Go-reference, race/ASan and failure-path tests pass. Complete1/4GPU
peer/local fresh and checkpoint workflows now pass ongnode04 (job75342), including
CUDA-free readback and zero CUDA errors/leaks; see the
[completed validation](experiments/gpu-preprocessing-workflow/report.md#completed-persistent-workflow-validation-scaling-080).
The earlier gnode03 GPU-reset cause remains unresolved and its evidence is retained.
Fulls17 preprocessing is not admitted. Eight/sixteen GPUs remain eligible options,
but using them across the HPC system's four-GPU nodes needs cross-node execution
support; the present command uses one node.

The [s17 admission step](experiments/s17-preprocessing-admission/report.md) adds
`CountCodeMonomials` and `pir-preprocess --dimension-only`: exact GPU/native counts
without the full host grid/index list. GPU count-only validation passes job75810: exact s17 K=3876566203;
retained preprocessing files calculate to235.324 GiB. Normal preprocessing array
checks/defaults are unchanged. A count is not certified support or prepared code.

The [full s17 launch configuration](experiments/gpu-s17-full-preprocessing/report.md)
is prepared with explicit resource/time/checkpoint guards and advancing long
host-scan counters. Independent reference/progress/controller checks pass; it is
approved for the first guarded local-layout trial. Full peak memory and latency
remain unmeasured until the job completes and its evidence is reviewed.

The [GPU vector/transpose composition](experiments/distributed-gpu-vectors/report.md) is implemented with
bounded local tiles and independent ownership/order tests. **78302 passed**:
24 normal /24 sanitized rank/pass results and480 transfer-proof endpoints,
2.722s normal /3.826s sanitizer,372.113 MiB normal /412.508 MiB sanitized host RSS
per process and1.571 MiB owned GPU/card on two HPC H200 nodes. The control layout
adds transfers and is not selected for full-size preprocessing or changed defaults.

The [Taylor-complete distributed FFT gate](experiments/distributed-gpu-fft/report.md) is now implemented, with
independent CPU/scalar and CUDA checks; **78307 passed** all small forward/inverse
results and transfer checks. Distributed polynomial products **passed bounded validation78321**. Next is GPU-resident working storage;
large-product scaling, s18 arithmetic and preprocessing integration remain pending.


Worker response **97087 passed**: [CPU/GPU phase results](experiments/streaming-coefficient-workers/report.md#verified-result97087).
CPU coefficient work benefits from four native workers; shared host transpose is
less responsive. Existing four-worker full-cost projections stay unchanged.
Next: [blocked local transpose, with no added buffers or I/O](experiments/streaming-square-transpose/report.md),
validated against the earlier loop on both backends before claiming a complete gain.

Paired transpose validation **97090 passed correctness**; [mixed complete timings and resource evidence](experiments/streaming-square-transpose/report.md#verified-result97090).


Shared transpose **97090 passed correctness**: [paired CPU/GPU results](experiments/streaming-square-transpose/report.md#verified-result97090).
Local loops improve with zero allocations, but complete coefficient timings are
mixed, including CPU regressions. **No complete-cost forecast gain is credited.**
Next: [shared host storage/conversion clocks](experiments/streaming-transpose-storage/report.md),
with production clocks disabled and larger-tile RAM costs explicit.

Shared host transpose diagnostic **97094 passed**; [results and allocation costs](experiments/streaming-transpose-storage/report.md#verified-result97094).


Shared storage diagnostic **97094 passed**: [phase/allocation evidence](experiments/streaming-transpose-storage/report.md#verified-result97094).
Compact row transfers allocate roughly320 MiB more temporary data per measured
forward/inverse pair than native files. This is cumulative allocation, **not RAM
required by the client**. Next: [phase-owned conversion buffer reuse](experiments/streaming-transpose-buffer/report.md),
with the existing maximum-transfer footprint and paired CPU/GPU validation.
Complete s18 runtime projections remain unchanged pending applicable evidence.

Paired CPU/GPU conversion-buffer validation **97098 passed**; [allocation and mixed timing evidence](experiments/streaming-transpose-buffer/report.md#verified-result97098).


Conversion-buffer validation **97098 passed**: [allocation/runtime/RSS results](experiments/streaming-transpose-buffer/report.md#verified-result97098).
Cumulative Go allocation falls81–82% on both backends; complete runtime is mixed
and sampled peak RSS rises455→477 MiB. No full-size speedup or RAM saving is claimed.
Next: [same-code shared/local workspace comparison](experiments/streaming-workspace-filesystem/report.md)
before further loop tuning. Current complete-cost projections remain unchanged.

CPU/GPU shared/local workspace comparison **97101 passed**; [timings and durable evidence](experiments/streaming-workspace-filesystem/report.md#verified-result97101).


Workspace comparison **97101 passed**: [same-code CPU/GPU shared/local results](experiments/streaming-workspace-filesystem/report.md#verified-result97101).
Warm local XFS reduces bounded coefficient time42–52% CPU and69–82% GPU,mainly in
transpose I/O. **These ratios are not full s18 speedups.** Current complete-cost
tables retain their shared-NFS workspace basis;local cache curves are not calibrated.
Next: [actual-stride local tile I/O](experiments/streaming-local-stride/report.md)
with warm and private-file eviction advice within existing resource limits.

Local true-stride diagnostic **97103 passed**; [warm/advised-read evidence](experiments/streaming-local-stride/report.md#verified-result97103).


Actual-stride local probe **97103 passed**: [phase timings and cache caveats](experiments/streaming-local-stride/report.md#verified-result97103).
At s18 spacing,40-MiB reads average34 ms warm versus419 ms after accepted private-file
cache advice. Next: [experimental1/4/16 in-flight row reads](experiments/streaming-local-reads/report.md).
No production concurrency/default change;NFS-based budget forecasts stay separate.

Concurrent local-read diagnostic **97113 passed**; [actual-stride timings](experiments/streaming-local-reads/report.md#verified-result97113).


Concurrent-read probe **97113 passed**: [actual-stride1/4/16 timings](experiments/streaming-local-reads/report.md#verified-result97113).
At s18,four readers reduce warm40-MiB reads32→9 ms;16 reduce advised reads425→71 ms.
[Explicit production transpose readers](experiments/streaming-transpose-readers/report.md)
now admit extra host storage and retain serial defaults;paired CPU/GPU validation
is pending. No new full-encoding forecast gain is priced from these I/O ratios.

Paired CPU/GPU transpose-reader validation **97172 passed**,including the race check;
[verified results](experiments/streaming-transpose-readers/report.md#verified-result97172).
