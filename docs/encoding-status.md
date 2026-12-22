# Encoding scaling reference

Phase-informed forecast replay **97080 passed**:[controls and evidence](../experiments/streaming-phase-forecast/report.md#verified-result97080).
Four-worker NFS reference predictions at16–64 GiB RAM are **61.03–62.49 hours CPU**
and **22.77–25.71 hours GPU-assisted**;these are not full encoding measurements.
The[RAM table](encoding-budget-forecasts.md) retains the legacy scenario separately.
[Worker-aware local CPU/GPU projections](encoding-budget-forecasts.md#worker-aware-local-projections)
now cover4/8/16 CPU choices separately;these are hypotheses,not full measurements.


The performance goal is **reasonable encoding performance through s=18 inclusive**
on the HPC system, retaining CPU and optional GPU paths. **s=19 and s=20 remain
exploratory targets**: keep their rows as algorithms, layouts and measurements
improve. This is the maintained capacity and results reference for the
[scaling plan](encoding-scaling.md), separate from TRL 5 acceptance.

Updated 2026-12-21; full s17 encoding source `ed0c026`; full s18 preprocessing source `5b4a403`.
**Resident CPU encoding76645 and four-H200 GPU encoding76706 both passed at s17**,
using the same verified preprocessing and deterministic database. Complete
canonical and tightly packed output hashes match. GPU retry76706 supersedes the
failed first GPU attempt76646. Low-memory native GPU streaming94900 also passed independent audit94938.
Other unmeasured s17 modes and s≥18 full encoding remain unvalidated; projections are not support. “Reasonable” has no agreed numerical
latency threshold yet; select it using measured setup, encoding, memory, I/O and
deployment costs before accepting a scaling milestone.

Latest implementation update: native RAM final serialization honors the selected
host codec on both CPU/GPU paths,with allocation-free successful native conversion.
[Focused validation and bounded host service](../experiments/streaming-workspace-codec/report.md)
show18.9–21.8% lower flush time on HPC Xeon Silver4516Y+;this is not a full encoding
speedup or a revised capacity estimate. Actual GPU numerical encoding was not rerun;
the shared host operation and GPU adapter policy were checked. Full result tables
and the separate forecast environments remain unchanged.
A [bounded modern native-RAM comparison](../experiments/streaming-native-cache-policy/report.md)
passed97538 on both backends. Partial native RAM did not win;full native coverage
was7.2–7.6% faster CPU/24.3–24.9% faster GPU with60% more cache RAM. These are
bounded coefficient timings,not new full encoding measurements or capacity changes.
The [4/8/16-worker comparison](../experiments/streaming-worker-scaling/report.md)
passed97677:CPU vector callbacks scale about2x/3.45x at8/16 workers,Taylor only
modestly;GPU callbacks stay flat. These are bounded component results;whole-encoding
prices remain conditional and no full s18 run was added. The [worker-aware selector export](../experiments/streaming-local-config/report.md#worker-aware-selection-stream-137)
is implemented;STREAM-137 conditional s18 CPU16 local costs are49.44 hours(warm)/
54.54–55.52 hours(advised-read,16–128 GiB RAM). No table entry becomes a measured
full result. GPU keeps4 host workers and its prior local prices.

A [short portable calibration/configuration mechanism](../experiments/streaming-hardware-calibration/report.md)
is now implemented:CPU/optional GPU component probes,within-range worker
interpolation and explicit hardware-scaled phase assumptions. Paired HPC validation
job97901 passed:43 points,CPU/GPU proofs and metadata selections. The
[verified reference profile and resources](../experiments/streaming-hardware-calibration/report.md#verified-result97901)
are published. The[user-owned laptop task](tasks/laptop-calibration.md) remains open.
No capacity/results row is promoted by a profile or projection;full s18 encoding
remains unrun. See[profile-backed RAM projections](encoding-budget-forecasts.md#portable-profile-backed-projections).

The separate profile-backed warm-local s18 scenario at32 GiB allowed RAM projects
**46.24 hours CPU16 /24.20 hours GPU-assisted4**,including hypothetical100-MiB/s
input/output. [Saved selections and model differences](../experiments/streaming-hardware-calibration/report.md#profile-backed-selection-replay)
retain principal RAM/device/disk accounting. This does not revise measured full
results or demonstrate a speedup over the earlier49.44-hour worker model;different
phase-response assumptions are priced. Unpriced variants remain visible.

[Full s18 streaming integration](../experiments/streaming-s18-full/report.md) is
submitted as CPU97916/GPU97917 after input preparation97915,which passed in
31 minutes28 seconds. Their outcomes remain uninspected;they were submitted for parallel
CPU16/one-H200 execution with shared verified range
inputs,local SSD work and NFS streamed output. No full-size encoding result is
available yet. Preparation and client clocks are separate;unfinished transforms
cannot resume. This is separate from unchanged resident-mode projections.

The[maintained implementation map](implementation.md) separates shared CPU/GPU
kernels,MPI transport,commands and configuration tooling from experiment drivers.
The extraction preserves all numerical options/prices;no measured result or
capacity estimate changes. Existing full s18 jobs retain their pinned source.

## Current s18 results

**Preprocessing passed85695;full streaming CPU97916/GPU97917 are submitted,with no completed encoding result verified yet. Input preparation97915 passed.**
Completed **December 5, 2026 at 02:08 CET**, using recovered discovery from84805.

| Measurement | Verified result |
|---|---|
| Allocation wall time | **80 h 41 min 43 s**, including setup, recovery and final checksum readback |
| HPC allocation | **16 H200 GPUs / 8 nodes / 64 CPU cores**; 864 GiB requested host RAM/node |
| Host memory | **129.573 GiB maximum reported RSS per worker**; whole-node/page-cache peak unmeasured |
| Final reusable preprocessing data | **889.446 GiB**; distinct from encoded database output |
| Allocated GPU time | **1291.12 GPU-hours**; earlier failed allocations are additional |
| Validation | All 36 generator rounds, final polynomial identity, publication and independent full-file SHA-256 readback passed |

[Preprocessing results table](#preprocessing),
[verified report and saved evidence](../experiments/distributed-s18-full-preprocessing/report.md#verified-full-s18-result85695-scaling-203),
[artifact paths and reproduction](../experiments/distributed-s18-full-preprocessing/report.md#retained-artifacts-and-reproduction),
[next encoding work](encoding-scaling.md#low-memory-streaming-client-plan-scaling-205).
The resident CPU encoding path projects **1718.170 GiB principal arrays** plus
runtime/headroom; the next priority is the shared CPU/CUDA SSD streaming client below. This
preprocessing result does not establish full s18 encoding or TRL 5 acceptance.

## Low-memory streaming-client target

Current delivery:[bundled configuration/selection plan](streaming-optimization.md#active-delivery-plan-stream-130).
The[local config generator](../experiments/streaming-local-config/report.md) exposes
existing qualified CPU/GPU local estimates with exact RAM/disk admission. It does
not change measured results,full s18 support or the main NFS-based forecast prices.
The [local RAM selection table](encoding-budget-forecasts.md#local-ram-selection-with-explicit-cache-costs)
now covers16–128 GiB with explicit serialized-cache preparation/flush costs and
read-only savings hypotheses. Both CPU-only/GPU-offered metadata selections pass;
no full encoding measurement is added. Private work/output remains80 GiB at s17,
384 GiB at s18. Broader client hardware calibration is deferred rather than blocking delivery.


Latest forecast evidence:97080 passed621 scenarios and30 retained selections,
including legacy/zero-layout/resource controls. CPU/GPU numerical integration
remains established by the linked component and complete-run evidence below.
[Current conditional RAM forecasts](encoding-budget-forecasts.md) include
explicit CPU arithmetic,phase-informed cache composition and64-MiB layout costs,
with retained legacy/Go/scalar controls and separate uncertainty. These
are bounded components/projections, not new full-size measurements. Shared
selection now retains faster fitting earlier configurations; [97030 passed
CPU/GPU execution and all30 retained selections](../experiments/streaming-config-selection/report.md#verified-result97030).

Current complete local-client measurements, **HPC4 CPU cores/16 GiB requested RAM**,
with **1 H200 for CUDA**. Runtime includes profile flush/setup unless labelled
encoding; RSS is sampled process-group memory, separate from principal buffers.

| s | CPU streaming | CPU/CUDA streaming | Evidence/status |
|---|---|---|---|
|8 |CLI1.431 seconds; encoding1.393 seconds; RSS28.805 MiB |CLI2.623 seconds; encoding1.426 seconds; RSS154.430 MiB |[Passed91430](../experiments/streaming-client-cli/report.md#verified-result91430) |
|10 |CLI1.467 seconds; encoding1.425 seconds; RSS55.027 MiB |CLI1.506 seconds; encoding0.465 seconds; RSS168.402 MiB |[Passed94084,10 fused levels](../experiments/streaming-taylor-schedules/report.md#verified-result94084) |
|10 candidate/layout pair |Passed94954:scalar encoding9.343 seconds/native10.239 seconds;CLI9.401/10.284 seconds;sampled RSS37.371/37.125 MiB;zero GPU |Passed94954:scalar encoding8.067 seconds/native8.088 seconds;CLI9.353/9.392 seconds;sampled RSS160.781/159.734 MiB;owned GPU4.093 MiB both |[Complete compact/coalesced independent output/commit/ordinary recovery](../experiments/streaming-client-layout/report.md#verified-result94954);work3 MiB/output1.25 MiB;different storage/schedule from older s10 rows,no full-size speedup/default promotion |
|10 memory schedules |Passed95011: encoding baseline9.815 seconds;larger tile9.273 seconds;extra fusion9.161 seconds. Sampled RSS36.469/41.832/41.617 MiB,respectively |Passed95011: encoding baseline7.812 seconds;larger tile7.768 seconds;extra fusion7.777 seconds. Sampled RSS166.500/165.699/167.645 MiB;owned GPU4.093/8.093/8.093 MiB,respectively |[Verified complete planner/output/recovery](../experiments/streaming-memory-client/report.md#verified-result95011);settings1-MiB/f8→2-MiB/f8→2-MiB/f9,4 workers,work/output3 MiB including1.25-MiB tight output. Fixed-order small-domain signal,not full-size benefit |
|10 RAM-model selection |Passed95580:selected encoding6.032080 s,complete API6.075407 s,sampled RSS41.016 MiB,zeroGPU |Passed95580:selected encoding4.957005 s,complete API5.633415 s,sampled RSS168.008 MiB,ownedGPU4.093 MiB |[Eight complete output/recovery/model checks passed](../experiments/streaming-runtime-model/report.md#verified-result95580);selected principal+managed18.237 MiB,extra serialized retention up to3 MiB,work3 MiB including1.25-MiB output. Held-out API prediction errors+1.36% CPU/−3.96% GPU;exact small setup only |
|13 |CLI143.550 seconds; encoding142.954 seconds; RSS66.688 MiB |64 MiB tiles: CLI42.382 seconds; encoding40.093 seconds; RSS743.926 MiB; owned GPU256.257 MiB |[CPU94092](../experiments/streaming-client-s13/report.md#verified-result94092)/[GPU94094](../experiments/streaming-s13-large-tiles/report.md#verified-result94094) passed |
|13 reuse/byte records |Batched: CLI156.543 seconds; encoding156.073 seconds; sampled RSS85.609 MiB; work256 MiB |Batched: CLI57.061 seconds; encoding55.299 seconds; sampled RSS205.457 MiB; owned GPU16.257 MiB; work256 MiB |[Passed94480; all four presets/backends](../experiments/streaming-disk-s13/report.md#verified-result-94480) |
|14 |Not run; projected encoding8–15 minutes, planned buffers294 MiB; RSS unknown |Not run; projected encoding2–8 minutes, device plan320 MiB reserve-inclusive |[Prepared; deferred for disk exploration](../experiments/streaming-client-s14/report.md) |
|14 reuse/byte records |Not run; longer CPU deadline remains unapproved |CLI 227.633 seconds; encoding 224.483 seconds; sampled host RSS 781.785 MiB; owned GPU memory 256.444 MiB; measured work plus growing output 1 GiB |[Passed 94484; b10 batching, canonical hash and ordinary recovery](../experiments/streaming-s14-buckets/report.md#verified-result-94484) |
|15 reuse/byte records |CLI 3246.569 seconds; encoding 3238.081 seconds (53 min 58 s); sampled host RSS 1480.527 MiB; zero GPU memory; measured work plus growing output 5 GiB; [passed 94713](../experiments/streaming-s15-cpu/report.md#verified-result-94713) |CLI 941.122 seconds; encoding 933.521 seconds (15 min 34 s); sampled host RSS 1599.695 MiB; owned GPU memory 256.819 MiB; measured work plus growing output 5 GiB |[Passed 94621; complete target-return encoding, canonical hash and ordinary recovery](../experiments/streaming-s15-integration/report.md#verified-result-94621) |
|16 |Not run; projected encoding3–8 hours;RSS unmeasured |Passed94839/audit94855:GPU blocks encoding3117.731 seconds (51 min58 s),CLI3139.662 seconds,sampled host RSS1433.102 MiB,owned GPU257.569 MiB,work20 GiB,tight output8 GiB |[Latest independently verified pair](../experiments/streaming-s16-blocks/report.md#verified-result94839-after-audit94855);same-source CPU-block arm3990.755 seconds (1 h6 min31 s),21.9% lower time for GPU blocks |
|16 CPU blocks,CUDA backend |CPU-only full s16 streaming not run |Passed94839/audit94855:encoding3990.755 seconds (1 h6 min31 s),CLI4013.472 seconds,sampled host RSS1446.766 MiB,owned GPU257.569 MiB,work20 GiB,tight output8 GiB |[Same-source reference arm](../experiments/streaming-s16-blocks/report.md#verified-result94839-after-audit94855);historical94755 old native I/O encoded4710.514 seconds,retained below |
|17 |CPU compact/coalesced94945 passed independent audit95009: encoding20 h38 min1 s,sampled RSS2.205 GiB,zero GPUs (see candidate row) |Passed94900/audit94938: GPU-block encoding21814.999 seconds (6 h3 min35 s);CLI22037.676 seconds (6 h7 min18 s);sampled host RSS1384.109 MiB;owned GPU259.138 MiB;work plus growing output128 GiB;final tight output34 GiB |[Independently verified evidence](../experiments/streaming-s17-gpu/report.md#independently-verified94900-after-audit94938);reference SHA,ordinary recovery and252.113-GiB post-run readback passed. Native-field/scalar-layout baseline;full compact/coalesced GPU94946 passed independent audit94972 (separate row). |
|17 compact/coalesced candidate |Passed94945/audit95009: encoding74281.285 seconds (20 h38 min1 s),CLI74505.792 seconds (20 h41 min46 s),sampled RSS2.205 GiB,zero GPUs,peak work/output80 GiB,final output34 GiB; independent checksum audit95009 passed |Passed94946/audit94972:encoding25207.179 seconds (7 h0 min7 s),CLI25426.272 seconds (7 h3 min46 s),sampled RSS2.320 GiB,owned GPU259.138 MiB,peak work/output80 GiB,final output34 GiB |[Independently verified evidence](../experiments/streaming-s17-candidate/report.md#independently-verified-gpu94946-after-audit94972);reference hash,ordinary recovery and252.113-GiB independent readback passed. Versus native/packed baseline37.5% less disk,15.55% longer observed encoding;not an isolated factor or final default promotion |
|18 |**Submitted97916;outcome pending.** Full streamed-input CPU16. Predicted runtime:52.43 hours;planned principal host payload:1.329 GiB. Measured full runtime/RSS:unknown |**Submitted97917;outcome pending.** Full streamed-input GPU-assisted4. Predicted runtime:30.40 hours;planned host payload:1.282 GiB;planned owned GPU:320 MiB. Measured full runtime/RSS:unknown |HPC:CPU16 versus4 host workers/one H200;32 GiB requested RAM per job. Per-job private SSD work:384 GiB;streamed packed output on shared storage:144 GiB. Shared input-manifest preparation97915 passed;both depend only on it. [Exact resources,receipts and limitations](../experiments/streaming-s18-full/report.md) |

[Four-way compact-field/read comparison](../experiments/streaming-compact-reads/report.md)
passed94940: s18 arithmetic on2^22 values,GPU blocks plus CPU controls.
Native/packed → native/coalesced complete hybrid mean1.241642→1.059212 seconds
(14.7% lower);compact/coalesced1.102778 seconds (4.1% slower than native/coalesced),
with37.5% fewer private field bytes. Principal host buffers32/40/40/48 MiB across
the four combinations;owned GPU19.069 MiB unchanged,context extra. Fixed-order
forward/inverse screening,not full encoding or a revised ETA;full s17 compact GPU
94946 is now independently verified above,CPU94945 passed independent audit95009,and full s18 remains unrun. [Exact I/O,CPU timings and limits](../experiments/streaming-compact-reads/report.md#verified-result94940).

**Candidate default:** compact temporary fields/records,reuse,coalesced reads,
small Taylor batches;GPU blocks for CUDA,CPU-only retained. [Full paired s17 validation](../experiments/streaming-s17-candidate/report.md)
has independently verified GPU94946/audit94972 evidence;CPU94945/audit95009 is independently verified
(20 h38 min1 s,2.205 GiB RSS,80 GiB work).
[Verified CPU evidence and ~3.6-day s18 projection](../experiments/streaming-s17-candidate/report.md#independently-verified-cpu94945-after-audit95009). Alternative layouts
remain configurable;candidate status is not a measured full result or API default.

[Native vector-layout comparison](../experiments/streaming-native-layout/report.md)
passed94948: compact s18-width hybrid complete mean1.062902→0.969461 seconds
(8.79% lower),CPU3.531689→3.509174 seconds (0.64% lower,inconclusive);s16 hybrid
0.47% higher. Same buffers/file/GPU work;experimental,not promoted. No full-size
ETA/capacity change;[exact results and limits](../experiments/streaming-native-layout/report.md#verified-result94948).

[Selective snapshot padding](../experiments/streaming-snapshot-padding/report.md)
passed94950: compact wide complete meanCPU3.823514→3.759914 seconds (1.66% lower),
GPU1.163816→1.145119 seconds (1.61% lower);s16 CPU2.90% slower/GPU14.01% faster.
Same buffers/I/O/GPU traffic;private/default-false,mixed screening results.
[Evidence and limits](../experiments/streaming-snapshot-padding/report.md#verified-result94950).
No resource,default or full-size estimate change. Native layout remains experimental.

[Vector read-ahead prototype](../experiments/streaming-vector-read-ahead/report.md)
adds an explicitly admitted8/16 MiB host buffer pair in bounded32/64-bit tests,
with unchanged GPU/file traffic;94952 passed race/oracle/evidence checks.
Wide compact complete CPU0.07% slower/GPU4.83% slower;no demonstrated benefit
justifying extra16 MiB. Synchronous remains default;read-ahead private.
[Exact matrix and limits](../experiments/streaming-vector-read-ahead/report.md#verified-result94952).
No full-size capacity or ETA change.

[Optional native-layout client integration](../experiments/streaming-client-layout/report.md)
adds explicit `-vector-layout scalar|native` for both backends;complete small-client
validation94954 passed independent output/commit/recovery on CPU and GPU.
Small complete encoding CPU9.343→10.239 seconds/GPU8.067→8.088 seconds;no measured
end-to-end gain. Scalar stays default;next useful gate is the outstanding full
CPU94945 profile; CPU audit95009 and GPU audit94972 both passed.

[Profile-guided native five-byte codec](../experiments/streaming-native-field-codec/report.md)
passed94975:complete s17/s18 compact transforms CPU3.32%/1.53% lower time,
GPU9.98%/9.57% lower time,with identical principal buffers/file/GPU traffic.
64MiB kernels show native decode23–30% faster but encode17–18% slower.
[Exact matrix and limits](../experiments/streaming-native-field-codec/report.md#verified-result94975);
the three-way result below closes the immediate direction-choice gate. No automatic
default or full-size ETA change.

[Three-way codec direction comparison](../experiments/streaming-field-codec-choice/report.md)
passed94979,including24 complete CPU/GPU directional oracle checks and48 payload
checksums (1008 MiB). Complete transform means in seconds:

| Field width | Backend | Go | Native both | Native decode +Go encode |
|---|---|---|---|---|
| s17/five-byte | HPC CPU-only |3.543792 s|3.465928 s|3.395630 s|
| s17/five-byte | HPC GPU-assisted |1.073860 s|1.039977 s|1.071112 s|
| s18/five-byte | HPC CPU-only |3.604096 s|3.550783 s|3.512817 s|
| s18/five-byte | HPC GPU-assisted |1.085379 s|1.019673 s|1.015810 s|

[Exact resources,directional limits and decision](../experiments/streaming-field-codec-choice/report.md#verified-result94979).
Dimension22,4 CPU cores/one H200,profiled warm HPC NFS,one forward/inverse per
choice;48 MiB principal buffers unchanged,sampled numerical RSS442.340 MiB.
Native both lowers mean CPU1.48–2.20%/GPU3.16–6.05%;mixed is not a consistent
GPU winner. Keep Go conversion default/private alternatives;no new sweep or full
allocation. CPU94945 passed independent full-file audit95009. These bounded s18-width
transforms do not constitute full s18 encoding;full-size cells and ETA unchanged.

**RAM/runtime spectrum (STREAM-079):** shared `PlanStreamingClientMemory` and
CLI `-memory-plans` are implemented, with payload-free resource planning on
both backends. [Exact s16–18 capacity catalogue and validation gate](../experiments/streaming-memory-client/report.md).
For s17 CPU, largest candidates under2/4/8/16-GiB principal caps have256/512/1024/
2048-MiB tiles and1.364/2.681/5.314/10.579 GiB planned host use. These are not
measured process RAM or runtime. Existing GPU512-MiB cap stops paired growth at64-MiB tiles;
128/64-MiB or64/128-MiB phase combinations fit448 MiB,while128/128 needs576 MiB.
No device cap enlarged.
CPU/GPU defaults and full measured rows stay unchanged; six small complete cases
passed95011 within existing resources:CPU small complete encoding5.52–6.67% lower,
GPU near-flat,extra6 MiB principal/managed host and4 MiB GPU;no full s17/18
larger-memory validation. [Exact measured matrix](../experiments/streaming-memory-client/report.md#verified-result95011).

**Wide spectrum result95013:** [verified source/cache/oracles and matrix](../experiments/streaming-memory-width/report.md#verified-result95013).
At s18 width/dimension25,complete means CPU35.844→37.408/36.349 seconds and
GPU12.579→14.127/13.428 seconds for64-MiB/f5→128-MiB/f5→128-MiB/f6. Principal
file buffers328.008→648.008 MiB,owned GPU131.069→259.069 MiB. Larger tiles were
slower;no higher-RAM default selected. Suite RSS2.552 GiB includes benchmark oracle
and is not per-case client RAM. Keep the positive small95011 result separate.
Next: [explicit vector batching](../experiments/streaming-vector-limit/report.md)
with identical large storage/fusion and I/O;95028 verified:bounded CPU2.18%/GPU5.67% lower means than baseline. Full measured
rows and s18 estimates stay unchanged.

**Vector batching result95028:** [verified source/cache/control matrix](../experiments/streaming-vector-limit/report.md#verified-result95028).
At s18 width/dimension25,baseline CPU35.741 seconds/GPU12.395 seconds versus
larger storage/fusion with64-MiB vector cap CPU34.961 seconds/GPU11.692 seconds.
Host file buffers328.008→648.008 MiB,owned GPU131.069→259.069 MiB. Relative to
uncapped larger tiles,CPU3.86%/GPU9.65% lower with identical file I/O,arithmetic
volume,transfers/device memory. Suite RSS2.094 GiB includes reference arrays,
not per-case client RSS. No full-size speedup/default/capacity change.

The [full s16 schedule comparison](../experiments/streaming-memory-s16/report.md)
is **deferred, not submitted**. Current work is the
[RAM-retention microbenchmark](../experiments/streaming-resident-memory/report.md)
and [RAM-budget-driven selection plan](streaming-optimization.md#ram-budget-driven-execution-stream-083).
Explicit `ResidentBytes` retains a serialized prefix across stages of one
in-place transform. Effective extra principal RAM is `min(ResidentBytes, stored
region bytes)`; GPU allocations, workfile capacity and full measured rows stay
unchanged. Zero/default unchanged. `-memory-plans` now enumerates quarter/half/all
additional feasible retention for each tile schedule using the complete validator;
this is capacity enumeration,not a runtime ranking or total-RSS promise.

**RAM-retention95050 verified:** [exact source/cache/I/O/race evidence](../experiments/streaming-resident-memory/report.md#verified-result95050).
HPC4 CPU workers/one H200/16 GiB requested RAM; s18-field dimension22 component,
not full global36 encoding. Means include preload/final flush/fsync:

| Extra resident RAM | Principal file buffers | CPU transform mean | GPU-assisted transform mean | Backing read+write requests |
|---|---:|---:|---:|---:|
|0 MiB|48 MiB|3.591976 s|1.098644 s|574.727 MiB|
|5 MiB|53 MiB|3.474967 s|1.039287 s|461.013 MiB|
|10 MiB|58 MiB|3.387354 s|0.994254 s|329.812 MiB|
|20 MiB|68 MiB|3.355023 s|0.932107 s|40 MiB|

CPU/GPU means6.60%/15.16% lower with full retention. GPU owned19.069 MiB unchanged,
zeroCPU;context extra. Backing requests may hit OS cache,not measured physical disk
traffic. Suite sampled numerical RSS404.914 MiB includes references/runtime,not
per-case client RSS.16 numerical oracles/inverses and focused race checks passed.
Full-size s16–20 results/projections remain unchanged. Next:
[larger s16/s18-field retention calibration](../experiments/streaming-resident-width/report.md),
**job95052 verified**. Larger dimension24 means CPU16.118→15.679 s at s16,
15.845→15.185 s at s18;GPU6.280→5.767 s /5.015→4.439 s. Full retained RAM64/80 MiB,
principal buffers88/128 MiB,ownedGPU8.785/19.069 MiB unchanged,context extra.
Backing requests2365.674→128 MiB /2957.093→160 MiB. [Exact width-specific table](../experiments/streaming-resident-width/report.md#verified-result95052).
Suite numerical RSS1446.367 MiB includes references/runtime;32 numerical checks
passed. These are components,not full database encoding. Runtime-ranking API now
compares feasible plans using supplied complete-cost estimates,explicit total RAM
and headroom,with unsupported calibration left unranked. [Offline policy validation passed](../experiments/streaming-runtime-ranking/report.md#verified-offline-result):six complete small CPU/GPU anchors selected under exact budgets;
eight held-out same-geometry component predictions had at most1.751% residual,
not a full-size/runtime-confidence claim.
Optional complete-cost model/CLI selection is implemented (STREAM-086),with exact
header/settings/environment applicability and bounded retention interpolation.
[Small CPU/GPU composition/selection validation](../experiments/streaming-runtime-model/report.md)
has **job95580 verified**. Eight CPU/GPU outputs and ordinary recovery passed;
held-out half-retention API prediction errors+1.36% CPU/−3.96% GPU.
[Complete evidence and timing table](../experiments/streaming-runtime-model/report.md#verified-result95580).
Five clocks separate fixed API overhead from FFT time. Independent prefix/full
retention candidates now cover up to16 combinations per tile schedule.
[Exact historical full-run anchor export](../experiments/streaming-runtime-anchors/report.md)
reuses s16/s17 API totals without inventing component clocks or a RAM curve.
Full-size memory-dependent curves and hard RSS enforcement remain unavailable;
no new full-size measurements or default change.

**Persistent workspace (STREAM-088):** explicit pipeline lifetime now shares one
serialized cache across the coefficient sequence and flushes once before output.
Capacity is `min(max(Prefix.ResidentBytes,Full.ResidentBytes),N*storedWidth)` and is
charged throughout principal admission. Public `ResidentPoolBytes` reports it.
GPU/file capacity unchanged. **95592 passed** both backends, independent s4/s18
prefix arithmetic, canonical hashes and race checks. HPC/four CPU workers/one H200
for GPU samples, coefficient-stage timings (setup/output oracle outside):

| s | RAM cache | CPU transform / pipeline runtime | GPU transform / pipeline runtime | Complete encoding? |
|---|---|---|---|---|
|10|Partial1 MiB|3.689 /4.160 seconds (pipeline12.8% slower)|2.878 /2.776 seconds (3.6% lower)|No; coefficient stages only|
|10|Full3 MiB requested|1.632 /1.544 seconds (5.4% lower)|0.583 /0.539 seconds (7.5% lower)|No; coefficient stages only|

[Exact resources, normalized I/O, source and results](../experiments/streaming-workspace/report.md#verified-result95592).
Principal+managed host admission: partial16.238 MiB either choice; full18.237 MiB
transform/18.238 MiB pipeline. These are plans, not RSS. Private read+write requests:
partial111.065/115.533 MiB; full37.920/3 MiB. No new full-size result or default change.
Independent transform cost curves do not apply to pipeline scope without calibration.

**Typed RAM storage (STREAM-089):** explicit pipeline `ResidentFormat: native`
uses32/64-bit arithmetic arrays while backing files/output retain existing packing.
Shared host cap uses native rather than stored width; effective capacity rounds down
to whole words, clips to N values and is charged through phase admission. At s18,
equal coverage uses8 RAM bytes versus5 serialized bytes per value (+60%); equal RAM
therefore covers37.5% fewer values. At s16 both widths are4 bytes. **95609 passed** CPU/GPU coefficient/oracle, independent s4/s18 prefix, race and
integrity checks. HPC/four CPU workers/one H200 for GPU-assisted samples:

| s | Cached coverage / representation | Cache RAM | CPU coefficient runtime | GPU-assisted coefficient runtime |
|---|---|---|---|---|
|10|Partial serialized|0.75 MiB|4.011 seconds|2.739 seconds|
|10|Partial native, equal RAM|0.75 MiB|4.226 seconds|2.927 seconds|
|10|Partial native, equal coverage|1 MiB|4.373 seconds|2.893 seconds|
|10|Full serialized|3 MiB|1.587 seconds|0.526 seconds|
|10|Partial native, equal3-MiB RAM|3 MiB|2.198 seconds|0.898 seconds|
|10|Full native, equal coverage|4 MiB|1.234 seconds|0.198 seconds|

[Exact resources, raw results, I/O and common s16/s18-width host-storage probe](../experiments/streaming-native-workspace/report.md#verified-result95609).
Coefficient timings include final flush/fsync, exclude setup/output-oracle work;
these are not complete encodings. Native full coverage reduces22.2% CPU/62.4% GPU
at33.3% more cache RAM. Partial native coverage regresses, including equal coverage.
Backing-file/device capacity unchanged; full-size projections remain unchanged.
New explicit `ResidentBorrow`/`-resident-borrow` allows synchronous fused Taylor
and vector kernels to mutate fully cached native tiles directly; partial tiles
and read-ahead retain staging. No added principal RAM, I/O, or arithmetic;
**95611 passed** [both backends, independent references/races/seals and matched-resource checks](../experiments/streaming-borrowed-tiles/report.md#verified-result95611).
HPC/four CPU workers/one H200 for GPU-assisted samples:

| s | Native cache RAM | CPU coefficient copy / borrow | GPU-assisted coefficient copy / borrow |
|---|---|---|---|
|10|Partial1 MiB|3.965 /4.001 seconds (borrow0.9% slower)|2.787 /2.981 seconds (6.9% slower)|
|10|Full4 MiB|1.227 /1.211 seconds (1.3% lower)|0.1900 /0.1890 seconds (0.6% lower)|

Same plans, cache coverage, device/file capacity and logical/private I/O within
pairs. Component-only, fixed-order screening; tiny gains are not statistical bounds.
Keep borrowing optional and native-copy default. No new s16–s20 encoding claim,
automatic format selection or revised full-size projection.
[Bounded vector packing reuse](../experiments/streaming-vector-scratch/report.md)
now retains one existing tile across batches without increasing principal RAM;
ordinary32/64-bit tests establish16→0 packing allocations with supplied scratch.
**95616 passed** CPU/GPU integration, allocation/race/reference and source/payload
checks. [Verified results and cross-job timing table](../experiments/streaming-vector-scratch/report.md#verified-result95616).
No general runtime speedup demonstrated and no new full-size result or ETA.

**Range streaming (STREAM-092):** new library `EncodeStreamingRanges` consumes
manifest-checked source chunks and provisional canonical output uploads using the
same CPU/GPU stages. No complete local code/input/output copy is retained; two
random-access private workfiles remain. `StreamingRangePlan.LocalFileBytes` reports
that workspace; `HostBytes` adds both source caches/digest metadata to existing
numerical buffers and reserve. Default cache policy is one chunk per reader,
with32 bytes digest metadata per chunk; transport buffers/headroom are additional.
[API, integrity/admission and deployment limits](streaming-transport.md),
[bounded CPU/GPU/local regression plan](../experiments/streaming-range-client/report.md).
**95770 passed** local/range CPU/GPU integration, independent output hashes,
ordinary/race checks, all corruption/write/ambiguous-commit policies and resource
ledgers. [Raw evidence and small API/resource table](../experiments/streaming-range-client/report.md#verified-result95770).
Four successful s6 range outputs plus eight expected faults; not a full-size remote
run.95618 remains a failed source-admission attempt with verified local partials.
No s16–s20 network encoding ETA or bandwidth measurement. Existing full-size rows
retain their recorded local-file scope.

**HTTP input (STREAM-094):** implemented bounded single-range GET with deadlines,
exact206/Content-Range/extent checks, identity encoding and optional strong ETag pin.
No full-object fallback or automatic retry/prefetch. Ordinary protocol/fault tests
pass; [real loopback HTTP CPU/GPU integration and64-MiB chunk-size probe](../experiments/streaming-http-input/report.md)
**passed95786**: local CPU/GPU fresh/recovery, four HTTP outputs, eight expected faults and all six transport samples. [Verified timings/resources](../experiments/streaming-http-input/report.md#verified-result95786).
Source reader cache/digest budgets stay the same; HTTP transport/
TLS/socket buffers are additional caller-owned overhead. Upload remains generic
by user choice; no storage-specific upload protocol, public endpoint validation
or revised full-size timing/capacity claim. CLI transport wiring is not present.

**Range RAM policy (STREAM-095):** `RankStreamingRangeClientMemory` and
`EncodeStreamingRangesWithBudget` reuse the shared memory family and encoder,
debiting both source caches/digests, explicit transport reserve and runtime
headroom. Caller supplies available compute/layout variants and range-specific
cost predictions; unknown costs are excluded rather than treated as free.
Native shared-cache capacity now uses arithmetic RAM width. Ordinary CPU/CUDA
planning tests passed.95799 failed its ordinary selector before encoding; preserved
failure remains documented. Corrective **95805 passed** all four actual low/high
CPU/GPU selections and independent outputs,local fresh/recovery,race and resource
checks. [Verified timings and units](../experiments/streaming-range-policy/report.md#verified-result95805).
The range-specific component model now composes explicit numerical/private-I/O,
fetch/verification,upload and commit costs. A constant-space analytical input
traffic planner counts shared sequential P/spectrum/input passes and chunk
rounding; its offline CPU/GPU replay passed eight hypothetical transport scenarios
and matches the small saved backend counters. No full-size transfer
measurement is claimed. Unknown throughput,options/chunks and
cache capacities remain uncalibrated; [offline replay and assumptions](../experiments/streaming-range-model/report.md).
[API and limitations](streaming-transport.md#ram-and-runtime-selection),
[validation plan](../experiments/streaming-range-policy/report.md).
No new full-size result, universal model, default promotion or s18 ETA.

**Client configuration (STREAM-098):** trusted bounded JSON or Go configuration
now binds RAM/headroom/transport/disk,available CPU/GPU options,range calibration
and revision into a reusable client using the same ranker/encoder. Both backend
configuration tests pass;no numerical/default change. [API/usage](streaming-transport.md#reusable-client-configuration).
[Larger wide-field CPU/GPU cache profile](../experiments/streaming-memory-spectrum/report.md)
**passed96202**:full160-MiB serialized cache reduced mean transform latency5.20%
CPU/12.86% GPU for the tested s18-field2^25 geometry. [Exact runtime,host/device
memory and I/O table](../experiments/streaming-memory-spectrum/report.md#verified-result96202).
Six component calibrations passed48 exact-point/24 held-out CPU/GPU checks
(max observed interpolation error1.23% CPU/3.22% GPU);these remain separate from
full-client estimates. [Exported models and limits](../experiments/streaming-transform-calibration/report.md#offline-result). No new
full-size encoding result or ETA.

**Conditional RAM-budget forecasts (STREAM-101):** [readable s18 table and all
s16–s18 rows](encoding-budget-forecasts.md).135 resource/model scenarios and45
explicitly projected client configurations pass offline admission/serialization
checks. Baselines,no/half/full transferred cache-response and10/20/30% headroom
remain separate assumptions;none is a newly measured target-RAM speedup.
[Decision-changing wide coupled profile](../experiments/streaming-coupled-cache/report.md)
**passed96875**;it measured s16 full coverage and s18 low-fraction native/serialized
response. The updated135-scenario/45-config grid uses measured-width coupled
responses rather than s10 ratios. Verified96878 adds direct s17 curves and
repeated s18 observations;the former s17 proxy is removed. Tiny CPU partial gains/native regressions invalidate an assumed universal
cache benefit;[current conditional table](encoding-budget-forecasts.md) now reflects
this correction. [Direct s17/boundary/order probe](../experiments/streaming-coupled-s17/report.md)
is prepared to resolve remaining ranking uncertainty.
[Measured result](../experiments/streaming-coupled-cache/report.md#verified-result96875). Existing full-size rows/ETAs and
defaults are unchanged;native-file s16 with byte output records plans20 GiB work,
so historical32-GiB different-layout models must not be used for that recipe.

**Current runtime optimization:** [concrete plan and goals](streaming-optimization.md).
**Active priority (STREAM-100):** complete cost models first,checked against saved
full runs and only decision-changing microbenchmarks;then extend automatic
selection coverage and optimize the dominant bottleneck. Prioritize host RAM
**24/32/48/64 GiB**,with16 GiB baseline,fixed four-worker CPU-only/optional one-H200
comparisons and explicit source/transport/runtime/OS reserves.
[Budget grid,coverage thresholds and acceptance gates](streaming-optimization.md#complete-client-models-and-modest-ram-budgets-stream-100).
[Complete forecast study](../experiments/streaming-complete-forecast/report.md) now
constructs exact plans and explicit RAM/transport hypotheses for this grid.
Per-budget s16–s18 speedups remain unvalidated;this modeling work changes no
measured result,full-size ETA,default or experiment authorization.

Provisional s18 targets: GPU-assisted at most 24 hours (stretch 12 hours), CPU-only
at most 4 days (stretch 48 hours); these are goals, not estimates or passed results.
Native bulk file I/O **passed bounded comparison94775**: CPU native transforms
5.1%/10.7% faster at s16/s18 widths; hybrid11.5%/23.5% faster. Compact control
CPU0.9% slower/hybrid0.4% faster. [Exact timings, unchanged buffers/I/O and limits](../experiments/streaming-native-io/report.md#verified-result94775).
These are fixed-order2^22-point component results, not full s18 encoding or a
new ETA. Earlier94774 selector failure and its partial evidence remain preserved.
[Current-batch source comparison94776 passed](../experiments/streaming-taylor-sources/report.md#verified-result94776):
read bytes41–55% lower with4/8 MiB extra host staging, but mixed complete latency.

| Bounded field/storage | CPU complete-time change | Hybrid complete-time change | Extra staging |
|---|---|---|---|
|s16 native |0.8% slower |0.5% faster |4 MiB |
|s18 native |1.8% faster |2.0% slower |8 MiB |
|s18 five-byte |3.9% faster |9.9% faster |8 MiB |

These are2^22-point, fixed-order profiled HPC diagnostics; packed stays default,
coalesced explicit/optional. GPU transfers,writes and disk footprint were unchanged.
[Row/product fusion94777 passed](../experiments/streaming-rows-product/report.md#verified-result94777):
exact two working-array reads/writes removed; product grows one row tile within
prior FFT peak. Complete times were mixed:

| Bounded field/storage | CPU separate → fused | Hybrid separate → fused |
|---|---|---|
|s16 native |1.577 →1.651 seconds (4.7% slower) |0.477 →0.467 seconds (2.1% faster) |
|s18 native |1.886 →1.757 seconds (6.8% faster) |0.551 →0.523 seconds (5.1% faster) |
|s18 five-byte |4.801 →5.143 seconds (7.1% slower) |3.576 →3.610 seconds (1.0% slower) |

HPC4 workers/one H200,2^20-point composed products,independent scalar oracle,
fixed order/profiled warm NFS. Retain the prototype privately,no client default.
[GPU fused blocks94797 passed](../experiments/streaming-gpu-blocks/report.md#verified-result94797),
including native parity/global36 metadata and zero-error small memcheck:

| Bounded field/storage | Hybrid CPU blocks → GPU blocks | Extra upload /download per transform |
|---|---|---|
|s16 native |0.793 →0.449 seconds (43.4% faster) |16 MiB /16 MiB |
|s18 native |1.262 →1.063 seconds (15.8% faster) |32 MiB /32 MiB |
|s18 five-byte |1.468 →1.276 seconds (13.1% faster) |32 MiB /32 MiB |

HPC4 workers/one H200,2^22 points,one forward/inverse mean,profiled warm NFS.
File traffic,planned host buffers and owned GPU allocations unchanged. CPU
controls varied−3.8% to+3.5%;do not claim a statistical/full-size factor.
Explicit `StreamingClientOptions.GPUBlocks` is implemented with CPU default;
[Complete CLI/recovery gate94838 passed](../experiments/streaming-client-blocks/report.md#verified-result94838):
s10 encoding0.777937→0.709588 seconds,CLI2.116710→2.035813 seconds,owned GPU4.093 MiB
both,full independent10-bit output/ordinary recovery verified. Sampled host RSS
109.613→158.352 MiB is retained as measured variation,not a full-size memory claim.
Latest [full s16 paired integration94839/audit94855](../experiments/streaming-s16-blocks/report.md#verified-result94839-after-audit94855)
passed both explicit CPU/GPU blocks in one current CLI/plugin with small
batches and reused verified input/oracle. Encoding3990.755→3117.731 seconds
(21.9% lower);sampled RSS1446.766→1433.102 MiB,owned GPU257.569 MiB/work20 GiB
both. **Independent audit94855 passed** (54.845 GiB,122.754 seconds,47.309 MiB RSS,zero GPUs).
The main s16 row now records94839 GPU blocks;94755 remains historical provenance. Latest wide-field94900 updates the s18 reference model to~26 hours,coarse24–80 hours;not bounds.

Earlier full s16 batch pair94755 **passed independent audit94768** (historical native I/O):

| Batch setting | Verified encoding time | Sampled host RSS | Owned GPU | Work plus growing output |
|---|---|---|---|---|
| Small2^20 |1 h 18 min 31 s |1377.012 MiB |257.569 MiB |20 GiB |
| Large2^24 |1 h 30 min 32 s |1351.418 MiB |257.569 MiB |20 GiB |

[Verified pair evidence](../experiments/streaming-s16-batches/report.md#verified-result-94755-audit-94768).
Large batches were15.3% slower in this fixed-order pair. Unchanged phases also
slowed; no isolated cause or general speedup is claimed. Keep the small default.
The primary row now uses newer94839 GPU blocks;the earlier small arm and [94747](../experiments/streaming-s16-gpu/report.md#verified-result-94747-audit-94753) remain historical provenance.

s13 GPU settings trade memory for runtime; both passed. The larger setting was
fastest in these samples and remains explicit. H200 context/driver memory is extra.

| s13 GPU tile | Encoding runtime | Sampled host RSS | Owned device memory | Work storage |
|---|---|---|---|---|
|4 MiB |44.786 seconds |186.469 MiB |16.257 MiB |1 GiB |
|64 MiB |40.093 seconds |743.926 MiB |256.257 MiB |1 GiB |

Small warm profiled NFS cases use independent Go arithmetic/bit oracles through
s10, plus source-bound ordinary-build recovery. They establish no laptop/SSD or
full-size runtime estimate. At s13 the measured resident native64-bit reference agrees;
it shares arithmetic and provides narrower layout/pipeline agreement. Scheduling
remains explicit; kernel/layout/buffer trade-offs are detailed in linked reports.


Latest component evidence: [s18-width coefficient diagnostic 94581 passed](../experiments/streaming-coefficient-profile/report.md#verified-result-94581).
The shared codec improvement [passed paired validation 94603](../experiments/streaming-field-codec/report.md#verified-result-94603):
15.6% CPU /25.9% hybrid time reduction on bounded packed-field transforms.
[Direct field-word transfers passed 94610](../experiments/streaming-field-words/report.md#verified-result-94610):
another 14.6% CPU /29.5% hybrid reduction in paired packed-field transforms.
[GPU Taylor target-only return passed 94618](../experiments/streaming-taylor-return/report.md#verified-result-94618):
14.1% native /8.0% packed hybrid transform improvement.
[Complete s15 integration94621 passed](../experiments/streaming-s15-integration/report.md#verified-result-94621):
encoding1000.832→933.521 seconds (6.73% faster), sampled host RSS1610.168→1599.695 MiB,
unchanged256.819 MiB owned GPU buffers and5 GiB work. The bounded RSS rise did not
recur in the full pair. One profiled fixed-order HPC NFS pair; no statistical or
laptop/SSD conclusion. The primary table above uses this verified result.
[CPU s15 passed94713](../experiments/streaming-s15-cpu/report.md#verified-result-94713):
53 min 58 s encoding, sampled host RSS 1480.527 MiB and 5 GiB work. The separate
GPU run encoded in 15 min 34 s (observed 3.47-fold time ratio; single profiled HPC
NFS jobs, not an isolated hardware speedup). Full s16 GPU
run94747 passed independent audit94753; full s18 remains unrun and its runtime
remains an estimate.

**Independently verified local-file CPU streaming passed through s15; optional CUDA streaming passed through s16. Full-size encoding and remote adapters remain unvalidated.** Shared bounded-memory client encoding
with **CPU and optional local CUDA tile execution in the initial implementation**,
local SSD intermediates, streamed verified public preprocessing and packed output
chunks. Metal remains a later backend. Secret permutation/masking are explicitly deferred.
[Concrete plan](encoding-scaling.md#low-memory-streaming-client-plan-scaling-205),
[resource model and reproduction](../experiments/streaming-client-plan/report.md).

Disk allowances and RAM are separate. A per-job “retained data” cap limits files
kept on disk (working files, copied preprocessing, input/output and benchmark
oracles/profiles); it is not a RAM request. The pending s14 cap is8 GiB disk,
with16 GiB requested host RAM unchanged and about6.15 GiB actual disk projected.
A production client omits the duplicate benchmark oracle. Small s13 measurements
use66.688 MiB CPU RSS or186.469–743.926 MiB GPU-host RSS; these do not establish
full-size memory requirements.

Target laptop profile:16 GiB RAM,4–8 workers, at most4 GiB native buffers and
8 GiB target process RSS; cache/OS memory needs separate total-memory validation.
CPU builds require neither CUDA nor MPI. A32 GiB small server may choose larger
buffers/workers. Proposed CUDA profile:512 MiB owned-device cap,64 MiB tiles,
up to256 MiB device payload and128 MiB pinned host staging included in the4 GiB
host pool; driver/context device use is additional and unmeasured. This is not a
GPU experiment admission or minimum physical VRAM claim. On unified-memory GPUs,
device buffers share the host physical budget. Full-size GPU transfer cost/speedup remains unknown.
[Immediate work packages](encoding-scaling.md#next-concrete-work-packages-scaling-206).
**Runtime optimization is a gate at every stage**, starting with existing
profiles and a pass/traffic cost map. Measure complete CPU/CUDA operations,
reduce dominant SSD/transfer costs, and compare output-ordering routes before
selecting the integrated schedule. The old ~15-day projection is a warning
baseline, not an accepted client target. Larger runs require a credible complete
runtime range and an acceptable-latency decision, not just bounded RAM.
[Optimization and scaling gate](encoding-scaling.md#optimization-decision-record-and-scaling-gate-scaling-207).


The following table preserves the **original unoptimized layout model**. It is
not the current reuse/byte-record capacity or latency reference; use the current
measurements above and [optimized disk models](#disk-reduction-without-recomputation).

| s | Original streaming layout | Historical local storage reserve | Cold download + packed upload | Original-layout runtime status |
|---|---|---|---|---|
| 16 | Not run |112 GiB including20% margin;256 GB SSD class |27.42 GiB |Unknown; old16-worker disk encoding took10.2 h and retained full output in RAM |
| 17 | Not run |528 GiB including20% margin;1 TB SSD class |176.44 GiB |Unknown; naive old-schedule reference scaling ~3.6 days, not a laptop ETA |
| 18 | Not run |2130 GiB (2.08 TiB) including20% margin;4 TB SSD class |716.72 GiB |Unknown; naive old-schedule reference scaling ~15 days, laptop may be slower; I/O optimization required |
| 19 | Exploratory, not run |Not modeled for this mode |Unknown |Unknown |
| 20 | Exploratory, not run |Not modeled for this mode |Unknown |Unknown |

This historical reserve includes two reused transform/ordering files, a full artifact cache,
packed output staging, packed input and20% spare space. Larger duplicate files
or recovery generations are extra. At s18, work files are1024 GiB; encoding
artifact572.723 GiB; packed output 144 GiB. The old disk-mode rows below describe
its owning input/output implementation and must not be interpreted as this new
bounded-memory client. All existing resident CPU/GPU defaults remain available.

For s16–18 the16 GiB host /4–8 worker /up-to8 GiB process RSS profile is an
engineering target, not a measured minimum or validated full-size bound. Optional
CUDA-owned buffers target at most512 MiB; physical VRAM needs additional context/
driver space, and consumer-GPU performance is not measured. The historical storage
projections above retain the entire public code cache and final packed output.

A future verified remote-source/remote-sink path could omit that full cache and
output staging. In the original unoptimized model, keeping two local workfiles, packed input and20% margin
would then require roughly79 GiB /316 GiB /1.24 TiB for s16/17/18. This is only
storage arithmetic: remote adapters/chunk authentication/traffic/retry/runtime
are unimplemented or unmeasured, not a selected cost-free trade-off. The original model needed1 TiB of s18 work files; the optimized optional
byte-field/record layout now projects384 GiB instead. Both need substantial local/
external storage and do not establish end-to-end remote-client feasibility. CPU
s16 and both streaming backends at s17–18 remain unrun; GPU s16 is verified above.

### Disk reduction without recomputation

**2026-12-09 measured update:** optional `-disk-mode reuse` passed genuine small
CPU/CUDA encoding/recovery in 94467 and the larger **94476** comparison.
[Evidence and resources](../experiments/streaming-disk-scale/report.md#verified-result-94476).
The following s10 values are means of two profiled warm HPC NFS trials; RSS is
sampled process-group memory, not principal buffers or an exact process peak.

| s10 mode | CPU encoding time | CPU sampled RSS | GPU encoding time | GPU sampled RSS | Owned GPU memory | Working payload | Evidence |
|---|---|---|---|---|---|---|---|
| Standard | 1.437 seconds | 52.434–53.738 MiB | 0.500 seconds | 109.277–154.918 MiB | 12.093 MiB | 16 MiB planned/retained | 94476 |
| Reuse/native records | 5.385 seconds | 54.422–55.520 MiB | 4.366 seconds | 174.711–179.715 MiB | 12.093 MiB | 8 MiB measured, including growing output | 94477 |
| Reuse/byte records | 5.473 seconds | 53.875–54.953 MiB | 4.284 seconds | 177.977–178.145 MiB | 12.093 MiB | 4 MiB measured, including growing output | 94477 |
| Reuse/byte records + fields | 6.265 seconds | 55.227–69.309 MiB | 5.305 seconds | 182.500–189.727 MiB | 12.093 MiB | 3 MiB measured, including growing output | 94478 |
| Reuse/byte records + fields, larger chunks | 2.809 seconds | 46.641–73.707 MiB | 1.827 seconds | 179.887–191.539 MiB | 12.093 MiB | 3 MiB measured, including growing output | 94479 |

Byte record results [passed 94477](../experiments/streaming-byte-records/report.md#verified-result-94477),
including all 104 payload hashes and ordinary recovery. Its native/byte runtimes
were similar; two trials do not establish a speedup.
[Joint byte fields passed 94478](../experiments/streaming-byte-fields/report.md#verified-result-94478),
including all 136 hashes, wide transforms, scalar and region checks. In that job,
native-field controls were 5.408 seconds CPU / 4.366 seconds GPU: field packing
added 15.85% CPU / 21.52% GPU time for another 25% disk reduction. The principal
host plan grew 24.237→28.237 MiB (one conversion tile), beyond which runtime,
heap and context remain additional. Standard remains default. Evidence from
separate jobs must not be treated as an isolated speedup comparison.

Larger chunks [passed 94479](../experiments/streaming-output-chunks/report.md#verified-result-94479):
all 60 hashes and eight complete encodings/recoveries passed. Output file calls
8560→1398; queues 1→8 MiB but principal host plan stays28.237 MiB because FFT
still dominates. Matched small-chunk means were6.273 seconds CPU/5.344 seconds
GPU; larger chunks yielded2.23×/2.93× encoding improvement on profiled HPC NFS.
Sampled RSS does not establish a strict peak or memory decrease.

Complete s13 disk saving [passed 94480](../experiments/streaming-disk-s13/report.md#verified-result-94480):
work 256 MiB versus standard1 GiB, batched encoding 156.073 seconds CPU /55.299
seconds GPU, sampled RSS85.609/205.457 MiB. All31 payload hashes and four complete
encodings/recoveries passed. Conservative results189.572/90.129 seconds use26.133
MiB principal host; batching uses 59.695 MiB. Same-job presets change two parameters;
historical standard timings remain separate. No default changes.

GPU s14 disk saving [passed 94483](../experiments/streaming-disk-s14-gpu/report.md#verified-result-94483):
work 1 GiB vs standard4 GiB, encoding 278.886 seconds, sampled host RSS780.992 MiB,
owned GPU 256.444 MiB. All9 owned payload hashes and original code hash verified;
full 448 MiB canonical output and ordinary recovery passed. Preprocessing was read
in place; no new reference encoding. Principal host 311.563 MiB and source storage
remain separate from measured RSS/newly allocated data. CPU s14/old standard
larger requests remain unapproved.

[Fixed-RAM bucket batching passed 94484](../experiments/streaming-s14-buckets/report.md#verified-result-94484):
4096→1024 buckets and 64→256 KiB per queue, same 256 MiB queue total, four-byte
records and 1 GiB work. Encoding fell 278.886→224.483 seconds; output ordering
93.931→39.724 seconds; output file calls 139756→40428. Coefficients stayed near
185 seconds and now dominate. Sampled host RSS 781.785 MiB, principal host buffers
311.094 MiB, owned GPU memory 256.444 MiB; device plan 320 MiB includes reserve.
Full canonical output and ordinary recovery, all nine payload hashes and 1184
pinned source-file hashes passed. These are separate single profiled HPC NFS runs,
not an isolated/statistical speedup. Defaults unchanged. The subsequent
[s15 GPU run passed 94536](../experiments/streaming-disk-s15-gpu/report.md#verified-result-94536):
17 min 20 s encoding, measured 5 GiB work, sampled host RSS 1592.770 MiB and
owned GPU memory 256.819 MiB. Its primary table row is updated above. Next measure
[bounded coefficient callback/file costs](../experiments/streaming-coefficient-profile/report.md).
Joint byte work capacity20/80 GiB is measured at s16/s17 in the current tables;
s18's384 GiB remains projected. Dense18/78/336 GiB remains an unimplemented design.
Compact CPU s17 and GPU s16/s17 streaming passed; s18 remains unrun. The older
measurements discussed in this progression do not replace those current rows.

The current storage-priority work is [this audit and bounded storage-only study](../experiments/streaming-workspace-study/report.md).
The study modeled capacity; the prototype subsequently passed small genuine
validation in 94467 and no default has changed. Transform scratch and output-tag
copies are separate peaks; fixing only the former does not reduce the overall
maximum. Proposed cumulative routes preserve the same encoding arithmetic:

| s | Original working files | In-place transforms + consuming bucket log | Add byte-aligned field/suffix packing | Add dense bit packing |
|---|---|---|---|---|
|16 |64 GiB |32 GiB |20 GiB |18 GiB |
|17 |256 GiB |128 GiB |80 GiB |78 GiB |
|18 |1024 GiB |512 GiB |384 GiB |336 GiB |
|19–20 |Exploratory |Not modeled here |Not modeled here |Not modeled here |

New numbers are peak payload projections, not measured large-size support or
resource admission. Twelve tiny transpose and twelve symbolic output-layout
cases preserve bytes/order/coverage without extra arithmetic transforms; small
native/ GPU integration passed separately in 94467, while full-size integration
and runtime remain untested. Prefix rectangular in-place
rearrangement adds up to3 TiB aggregate I/O at s18; chunk relocation/packing/hashes
add CPU/I/O costs. The original suggested packed-RAM s18 layout used 768 MiB
queues. The byte-record prototype intentionally keeps native queues (1 GiB for
4096 buckets × 32768 records × 8 bytes), plus 128 MiB index and 64 MiB bucket
values; runtime/metadata are extra. This isolates disk packing, not RAM packing.

The dense proposal with whole code cache/input/local output and 20% reserve would
be about 1.10 TiB at s18 if consumed chunks are reclaimed before output writes,
versus the current 2.08 TiB model. Filesystem reclaim/durability and runtime need
validation. Secret permutation remains deferred; canonical codeword order cannot
be omitted. Current validated paths stay available, new disk-saving modes would
be explicit. s14 scaling and its pending budget request are deferred while this
user-requested disk work takes priority; only bounded validation jobs are admitted.

### Streaming bottleneck audit and first resource API

[Retained-evidence audit](../experiments/streaming-bottleneck-audit/report.md)
completed: old s16 disk encoding averaged1.257 process CPU cores with16 native
workers; full-vector tile batches offered one job. Rows consumed37.29% and
columns/transposes44.36% of wall time; timed I/O was15.88% **nested** in phases.
267 million file calls and the small CUDA case's139x output-size transfer volume
identify batching, concurrency and data reuse as early priorities. No new speedup
or optimized s18 ETA is measured.

The planning-only [`PlanStreamingEncoding` API](../encoding/liftrs-shared/streaming_plan.go)
now checks CPU/CUDA buffer caps and exposes batch parallelism without payload
allocation/backend initialization. This does not implement streaming encoding.
[Bounded native CPU batch comparison](../experiments/streaming-batch-cpu/report.md)
**passed90560**, pinned e7d2781,16cores/16GiB requested RAM/no GPU. Full
component forward outputs and inverses match. s16 local vectors:1.218839→0.117603s
(**10.364×**); s18:5.979946→0.387610s (**15.428×**). This is eight-byte native
vector batching, not SSD/full encoding or a consumer CPU/GPU speedup. Worker
phase9.707s, controller45.345s including setup/profile review, sampled worker
RSS140.535 MiB. All full streaming-mode cells remain unrun.

An explicit bounded GPU parallel variant now shares legacy host-backed butterfly
formulas at both word widths; existing vector-stage APIs/defaults remain.
It uses one extra device tile (64→128 MiB at64 MiB payload capacity) plus metadata,
without extra host roundtrips. [Matched GPU validation](../experiments/streaming-batch-gpu/report.md)
**90673 failed during fixture generation before CUDA work**: the fixture used
an s17-limited table constructor at s18. Fixture-only explicit admission and an
always-on generation/readback regression now pass; [failure/correction evidence](../experiments/streaming-batch-gpu/report.md#fixture-failure90673-and-correction).
**90693 passed**, pinned d6f2e4c, under unchanged
1H200/16core/16GiB-host/512MiB-owned/30min limits.14 normal/14 small sanitizer
cases pass, zero errors/leaks. Sparse s18 four-vector complete forward calls:
rows4.875370→0.00318146s, columns4.832840→0.00327281s, including transfers.
Maximum primary owned GPU payload19.069 MiB; sampled normal RSS157.793 MiB;
controller70.518s. These are sparse fixed-order H200 component samples, not dense
or full-client/laptop speedups. [Verified evidence](../experiments/streaming-batch-gpu/report.md#verified-result90693).

Matching bounded CPU `WideMatrix.ApplyVectors32/64` operations now share the
same layout/global-origin contract and existing native metadata/arithmetic.
Caller scratch is explicit; narrow tiles can require two tile-equivalents of
uint64 scratch at small batch sizes, now reflected in `PlanStreamingEncoding`.
Independent CPU polynomial/Horner/inverse/admission tests pass. Next
[dense file-fed CPU/CUDA measurement](../experiments/streaming-file-tiles/report.md)
**passed90698**, pinned6311878. Dense32-row s18 complete file-fed samples:
CPU2.139–2.348s, CUDA0.444–0.470s; hashes match both repeats. Sampled worker
RSS588.160 MiB, retained owned GPU payload131.069 MiB, controller78.264s.
Source995 inputs/profile/360MiB file hashes verified. Warm **NFS** and initial
allocation effects are explicit; this is not full encoding or SSD/laptop performance.
[Verified results](../experiments/streaming-file-tiles/report.md#verified-result90698).

[Matched scalar/blocked follow-up90702](../experiments/streaming-file-tiles/report.md#verified-result90702)
**passed**, pinned875f6c4:996 source inputs/profile/648 MiB payloads verified.
HPC one H200/8 active CPU workers, same bounded allocation as90698. s18 scalar
complete file-fed samples: CPU2.027–2.092 s, CUDA0.314–0.357 s. Blocked copy costs
overlap or worsen; production returns to the simpler scalar traversal with no
extra block-scratch requirement. Sampled worker RSS636.660 MiB; retained owned
GPU payload131.069 MiB. This is warm NFS, not a local SSD/consumer-GPU result.
All full streaming-mode table cells remain **unrun**; no new s18 ETA.

[Complete-block Taylor fusion90705](../experiments/streaming-taylor-blocks/report.md#verified-result90705)
**passed**, pinned1c95aef:1003 source inputs/profile/360 MiB file SHA checks pass,
no guard events. HPC8 native workers/16 allocated cores, 16 GiB requested RAM,
zero GPUs. Four local s18 levels,64 MiB values +64 MiB serialization:
per-level0.646–0.706 s →fused0.141–0.213 s (paired3.04–5.01× component improvement).
Sampled worker RSS158.867 MiB, controller37.727 s. s16 equivalent:
0.0735–0.1015 s →0.0215–0.0229 s with16 MiB explicit host payloads.
Logical s18 read+write traffic512→128 MiB/sample. Profiled warm **NFS**,
two reversed repeats; not full FFT/client/SSD/laptop or a GPU comparison.
Grouped local stages are retained within explicit caps. Fourteen higher s18
Taylor levels, full file schedule, canonical packing and full encoding remain
unrun; no resident default or new full ETA.

[Bounded file transpose90706](../experiments/streaming-file-transpose/report.md#verified-result90706)
**passed**, pinnedf97bff2:1010 build inputs/profile/480 MiB file SHA checks pass,
no guard events. HPC4 allocated CPU cores, 16 GiB requested RAM,zero GPUs. At8-byte
width on2048×4096 slots, complete time3.905–3.973→0.164–0.166 s, with workspace
1→64 MiB; logical calls65536→8192, same64 MiB read +64 MiB write. Sampled worker
RSS151.555 MiB, controller41.684 s.4-byte equivalent0.938–1.496→0.118–0.122 s,
workspace512 KiB→32 MiB. Two profiled warm **NFS** samples are not a full-domain,
SSD/laptop or GPU comparison. Larger tiles are retained when admitted; constrained
smaller tiling stays explicit. No existing resident default changes.

Next [composed file-backed FFT](../experiments/streaming-file-fft/report.md) shares
stage ordering/storage across CPU and explicit CPU-local-Taylor/CUDA-window-vector
hybrid. Ordinary Go storage and independent CPU small Horner/inverse/window tests
pass. New CPU window arithmetic reuses native gathers. Four-tile storage inventory
plus external backend scratch is explicit; general CPU planning now covers shorter
prefix axes with more workers. [90709 passed](../experiments/streaming-file-fft/report.md#verified-result90709), pinned41aad8e:
1018 source inputs/profile/96.13 MiB retained-file SHA/forward/oracle/inverse/I/O
checks pass, no guards. HPC1H200/4 cores/16 GiB requested RAM; sampled worker
RSS200.160 MiB, largest owned device3.194 MiB, controller88.886 s. On2^20-point
s18 subdomains: CPU forward/inverse1.7755/1.1110 s, hybrid1.4862/0.8465 s.
One profiled fixed-order warm NFS diagnostic, not full s18 FFT/encoding or a speedup
baseline. Hybrid7743 calls and477.70 MiB payload each way/direction expose pending
high-window batching/source-reuse work. All full streaming-mode table cells stay unrun.

[Streamed spectrum-section product](../experiments/streaming-file-product/report.md):
shared read-only section I/O with three explicit host tiles, no added workspace
file, CPU native and existing CUDA pointwise arithmetic. Local scalar/malformed/
unaligned/tail tests pass; scheduled CPU/hybrid forward/product/inverse integration
against independent coefficient convolution **passed90832**, sourceb4a236f.
[Verified report](../experiments/streaming-file-product/report.md#verified-result90832):1028 source
inputs/profile/21 MiB+106 bytes files/independent scalar product/I/O/transfer checks
pass, no guards. HPC1H200/4 cores/16 GiB requested RAM, sampled worker RSS155.809 MiB,
owned device maximum3.194 MiB, controller99.753 s. s18 bounded2^18-point complete
CPU/hybrid0.733/0.474 s; s16 diagnostic14.632/14.382 s is tiny-transpose NFS-bound,
not a scaling baseline. Fixed-order profiled diagnostics, no whole-client ETA.

[Two-file prefix product](../experiments/streaming-prefix-product/report.md)
uses sibling regions in one workspace plus the other for scratch, with no third
file. Shared region FFT/product core and independent CPU truncation/promotion
checks pass, including odd/even splits and boundary failures. Scheduled hybrid
validation **passed90923**, source847289b.
[Verified report](../experiments/streaming-prefix-product/report.md#verified-result90923):1037 source
inputs/profile/15 MiB+128 KiB+16 bytes files/scalar H/zero-tail/counter checks pass,
no guards. HPC1H200/4 cores/16 GiB requested RAM; worker RSS152.121 MiB, max owned
device3.132 MiB, controller86.563 s. Prefix+promotion CPU/hybrid:s16 4.745/3.841 s,
s18 4.835/5.692 s. One profiled fixed-order warm NFS diagnostic; explicit backend
choice retained, no full-client ETA/default change.

Next [verified-file full coefficients](../experiments/streaming-verified-coefficients/report.md):
bounded trusted-digest/range verification and immutable read-only P/spectrum
sections feed prefix/full composition. Genuine small CPU coefficient checks match
direct scalar P*M truncation/G*H. Scheduled CPU/hybrid full small-code coefficient
validation **passed91041**, sourcecf4b33f.
[Verified report](../experiments/streaming-verified-coefficients/report.md#verified-result91041):1046 pinned
inputs/profile/124386 bytes genuine code/G/message/oracle files, all coefficient,
I/O/transfer/guard checks pass. HPC1H200/4 cores/16 GiB requested RAM; worker RSS
139.070 MiB, max aggregate owned device0.077 MiB, controller64.081 s. CPU/hybrid
coefficient times:s4,t4 0.0352/0.0699 s; s6,t4 0.8180/0.9332 s. Fixed-order profiled
warm NFS diagnostics, no large/default speedup claim. Wide whole-code pipeline unvalidated.
The internal prefix boundary uses uint32 base slots; the explicit packed source adapter is described below. The local verified reader and
coefficient composition passed genuine small CPU/hybrid checks; wide whole-code
validation remains unmeasured. The packed source integration passed91185 below; remote cache remains unfinished; the canonical packed sink
passed genuine small CPU/hybrid validation91135 below. Full streaming-mode table cells stay unrun.
No full low-memory database encoding or new s18 ETA is established.

### Canonical packed output candidates

[Verified comparison91135](../experiments/streaming-canonical-output/report.md#verified-result91135): both modes
reuse two8N-byte files and emit exactly s bits/value, with no padding overhead in
the encoded database. Primitive-coordinate/parity tagging reuses the resident
native loop; small independent canonical/packing/error checks pass. Genuine s4/s6,t4 CPU/hybrid complete packed output passed against independent scalar
codeword/bit-address oracles;128/3072 packed bytes match in both modes. Sourcecaeb4e3,
1058 inputs/profile/78066786 retained bytes independently verify. HPC1H200/4 cores/
16 GiB requested RAM;142.730 MiB sampled worker RSS,74.203 s controller.

| Synthetic s10,N2^20 sample | Radix complete output time | Bucket complete output time | Planned host payload (both) |
|---|---|---|---|
| Repeat0,radix first |0.07531 seconds |0.04907 seconds |5.006 MiB |
| Repeat1,bucket first |0.11940 seconds |0.11305 seconds |5.006 MiB |

Identical1.25 MiB packed bytes. Logical read/write traffic69.25→37.25 MiB
(minus4 bytes), partitions3→1; bucket packing takes more scatter work. Profiled
warm HPC NFS diagnostics, noisy tag times, no full-size bucket allocation or
laptop/SSD baseline. Bucket is the next explicit candidate; no large default
or full-s18 ETA is selected. Full streaming-mode rows remain unrun. Next [compare Taylor source reads](#bounded-taylor-source-read-optimization).

| s | Radix host payload peak | Bucket host payload peak | Radix logical ordering I/O | Bucket logical ordering I/O | Bucket bits |
|---|---|---|---|---|---|
|16 |256 MiB |256 MiB |344 GiB |152 GiB |8 |
|17 |256 MiB |320.063 MiB |1698 GiB |674 GiB |8 |
|18 |256 MiB |1088.063 MiB |6.641 TiB |2.641 TiB |8 |
|19 |256 MiB |1088.063 MiB |26.594 TiB |10.594 TiB |10 |
|20 |256 MiB |1088.063 MiB |106.500 TiB |42.500 TiB |12 |

**Projections only**, including packed staging writes; exclude FFT, verification,
network, runtime/heap/OS cache/native metadata.64 MiB record tiles,64 KiB queues/
packed chunks. Radix uses8-bit digits; the last column applies to bucket mode.
At s18 the one-partition bucket design trades about832 MiB extra
stage RAM for4 TiB less logical I/O; runtime/large bucket cost unknown. No mode or
full-run resource increase adopted. s19/20 need more buckets to fit the proposed
4 GiB payload cap; their8-bit bucket choices would exceed it. This is capacity
planning, not validated full-size support. Full streaming-mode rows remain unrun.

## Current distributed preprocessing step

The distributed algorithms and assembled cold workflow pass genuine small-case
checks on **four workers across two HPC nodes/two H200s**. Final publication
**82100 passed**; durable source-bound checkpoint commits and fresh-process file
reload **82101 passed**. Canonical field18 FFT/products also pass at bounded sizes;
these are not full s18 runs.

**Assembled arithmetic resume82102, actual command82181, eight-worker82194 and
all four representative s10 cold/recovery cases82199 passed. Completed checkpoint:
[first full s18 trial](../experiments/distributed-s18-full-preprocessing/report.md)
(SCALING-198; resources approved2026-12-01). Retained s17 ownership82200 passed: largest16-worker list is1.992
times the average. The approved layout is16H200s across8nodes, two workers/node.**
**Full s18 preprocessing passed job 85695**, completed December 5 at 02:08 CET:
**80 h 41 min 43 s allocation wall time**, **129.573 GiB maximum reported host RSS
per worker**, on **16 H200 GPUs / 8 HPC nodes / 64 CPU cores**. It recovered
completed discovery from 84805, rebuilt roots, and passed all 36 generator rounds,
identity verification, publication and independent payload SHA readback.
[Verified result and measurement boundaries](../experiments/distributed-s18-full-preprocessing/report.md#verified-full-s18-result85695-scaling-203).
**s18 CPU/GPU database encoding remains unrun.**
The measurements below distinguish small-case integration from fullsize projections
and the separate full s17 preprocessing/encoding results.

| Step | Status |
|---|---|
| 1. Distributed products and FFTs | **Bounded resident products passed78399**:24 normal +24 sanitized rank/product outputs; host reference also passed.<br>Resident storage78392, vectors78394 and complete FFT78396 passed.<br>**Matched comparison78432 passed** (96 normal +8 small sanitized outputs).<br>**GPU-local Taylor passed78460**, now faster in matched small products.<br>**Larger structured products passed78469** through262144 values; resident3.16× faster at largest size.<br>**Local GPU roots + distributed final merge passed78508**, through65532 roots.<br>**Bounded operand ownership routing passed78662** (all5 arms,10 rank outputs).<br>**Integrated genuine s4/s6 pilot passed78898**: repeated sharded root/Newton/identity/spectrum and canonical artifacts.<br>**Canonical s18 bounded FFT/products passed78917**, with clean small CUDA memchecks. **Four-worker canonical s18 FFT/products passed79239 on two GPUs**,with clean small sanitizers. [Hierarchical sharded root execution passed79376](../experiments/distributed-root-hierarchy/report.md), including unequal child domains and clean small CUDA checks. **Full s18 products/FFTs completed in passed85695.** |
| 2. Distributed discovery | Local monomial/grid/union ownership and direct orbit routing passed78909 for genuine s4/s6. Four-worker genuine discovery-to-hierarchy passed79541. Coordinator entropy source remains; streamed support/retained-reference cold and fresh-process resume passed79213; full coordinator support/oracle arrays removed in the explicit pilot mode. **Full s18 discovery checkpoint produced84805 and verified/reused85695; final pipeline passed85695.** |
| 3. Generator construction and verification | Sharded Newton/identity/spectrum integration passed78898 for genuine s4/s6. Four-worker complete genuine cold/restart passed79983;**Full s18 generator/identity/spectrum passed85695.** |
| 4. Coordinated checkpoints and publication | Completed-prefix commit/reload and byte-identical canonical artifacts passed78898; partitioned discovery passed78909. **Fresh-process prefix8 restart and bounded streamed publication passed78915** for genuine s4/s6, with identical canonical code/generator output. Four-worker complete cold/restart passed79983. **Optional compact prefix checkpoint cold/restart passed81190**, with exact stored lengths/hashes and identical final artifacts. **Optional GPU-backed spectrum publication passed81365**,including matched resident output and bounded wide/high-bit checks. **Assembled final commit82100 and source-bound durable prefixes/file reload82101 passed**; assembled arithmetic resume82102 passed. **Full s18 recovery from the node-interrupted discovery checkpoint, all generator commits and final publication passed85695. Full-size arithmetic-checkpoint restart was not exercised.** |
| 5. Complete scaling validation | Assembled genuine s4/s6 normal pipeline and s4 sanitizer passed78898. [Canonical s18 bounded FFT/products passed78917](../experiments/s18-field-admission/report.md). Complete four-worker cold/restart passed79983. **Larger genuine s8/curve5 cold/restart passed81286**,two nodes/two H200s;11.147s cold/8.003s restart. **Full s18 preprocessing passed85695; database encoding remains unrun.** |

[FFT evidence](../experiments/distributed-gpu-fft/report.md): controller runtime
**2 min15.343s**, normal suite **1.971s**, sanitizer suite **3.726s**. Logged host
peak RSS **372.031 MiB normal /411.016 MiB sanitized per process**; maximum owned
GPU memory **1.571 MiB/card**, excluding context/driver. Largest4096-point single
profiled sample: forward **43.916ms**, inverse **40.807ms**. No fullsize runtime
inferred. [Product evidence and storage costs](../experiments/distributed-gpu-product/report.md).

[Product evidence](../experiments/distributed-gpu-product/report.md): controller
runtime **2 min21.151s**, normal suite **2.172s**, sanitizer suite **7.084s**.
Logged host peak RSS **372.293 MiB normal /415.930 MiB sanitized per process**;
maximum owned GPU memory **1.572 MiB/card**. Largest4096-point normal product
samples **111.395–111.792ms**, profiled. This validates bounded arithmetic and
communication; fullsize feasibility/runtime remain unknown.
[Next resident-storage design and trade-offs](distributed-preprocessing-storage.md).
[Resident-storage gate](../experiments/distributed-gpu-storage/report.md): **78392
passed208 normal +208 sanitized rank/pass outputs**,544 proof endpoints/mode,
zero CUDA errors/leaks; **2min3.480s** controller, **4.924s normal /4.024s sanitized**.
Host peak RSS **376.137/413.750 MiB per process**; owned GPU **1.583 MiB/card**.
HPC gnode14/gnode15,2 nodes /2 H200 /4 CPU cores /8 GiB requested RAM. These are
small storage tests, not fullsize throughput. [Resident vector composition](../experiments/distributed-resident-vectors/report.md)
**passed78394**:24 normal +24 sanitized rows, zero CUDA errors/leaks; controller
**2min2.265s**, normal **2.026s**, sanitizer **2.772s**. Host RSS **372.121/416.020
MiB per process**, owned GPU **1.617 MiB/card**. [Complete resident FFT](../experiments/distributed-resident-fft/report.md)
**passed78396**:24 normal +24 sanitized rows,240 transpose +1788 Taylor proof
endpoints/arm, zero CUDA errors/leaks. Controller **2min21.091s**, normal **2.371s**,
sanitizer **3.691s**; host RSS **373.934/411.531 MiB per process**, owned GPU
**1.618 MiB/card**. [Resident products](../experiments/distributed-resident-product/report.md)
**passed78399**:24 normal +24 sanitized products,720 transpose +5364 Taylor
endpoints/arm, clean CUDA summaries. Controller **2min33.300s**, normal arm
**3.121s**, sanitizer **6.476s**; host RSS **374.566/414.418 MiB per process**,
owned GPU **1.618 MiB/card**. Largest4096-value resident samples **0.2347–0.2367s**
versus host **0.1080–0.1111s**, with diagnostic boundaries described in the report.
[Matched size/tile comparison](../experiments/resident-product-scaling/report.md)
**78432 passed**:96 normal outputs +8 small sanitized outputs, zero CUDA errors/
leaks; controller **3min50.175s**. Both backends use GPU arithmetic. At16384 values/
4096-word tiles,3-sample median net time **355.987–365.759 ms host-stored** versus
**616.580–619.547 ms resident** (two product shapes). Normal peak RSS
**377.359 MiB host /375.188 MiB resident per process**; maximum owned GPU
**1.575/1.791 MiB per card**, respectively. Larger tiles improve resident only
**3.6–4.1%** at this size. [GPU-local Taylor access](../experiments/resident-taylor-local/report.md)
**passed78460**:legacy products, local full-extension FFT/products normal and
sanitized, raw-write guards and all matched samples; zero CUDA errors/leaks.
Controller **3min20.380s**. N16384 median net time **222.795–224.370 ms local GPU**
versus **352.875–361.130 ms host-stored GPU**, **1.58–1.61x faster** (two shapes).
Matched local RSS **375.418 MiB/process**, owned GPU **1.791 MiB/card**, unchanged
resident payload; sanitizer peak RSS **418.320 MiB/process**.
[Larger structured products](../experiments/resident-product-larger/report.md)
**passed78469**: all22 arms/52 rank outputs, exact linear/prefix oracles and clean
small sanitizers. HPC gnode13/gnode14,2 H200s,4 CPU cores,8 GiB requested RAM;
controller **4 min13.462 s**, normal host RSS **383.594 MiB/process**, small sanitized
RSS **414.480 MiB/process**, maximum owned GPU **4.612 MiB/card**.

| Structured evaluation values | Host-stored GPU median net product time | Local-access resident GPU median net product time | Resident speedup |
|---|---|---|---|
| 16,384 | 0.349606 seconds | 0.225291 seconds | 1.55× |
| 65,536 | 1.245009 seconds | 0.591319 seconds | 2.11× |
| 262,144 | 4.911230 seconds | 1.553557 seconds | 3.16× |

Three profiled samples/backend/size; both use GPU arithmetic. Setup/oracle and
persistence are outside net product time, inside controller time. Detailed ranges
and boundaries are in the report. These are **s17-field synthetic components**,
not s18 PIR preprocessing. [Root-merge integration](../experiments/distributed-root-merge/report.md)
**passed78508** within the same resource caps.

| Evaluation values | Synthetic roots | Final distributed product net time |
|---|---|---|
| 4,096 | 4,092 | 0.087347 seconds |
| 16,384 | 16,380 | 0.227747 seconds |
| 65,536 | 65,532 | 0.602521 seconds |

Five arms/12 rank outputs passed including small root sanitizer; complete native
coefficient references and scalar witnesses. HPC gnode13/gnode14,2H200/4CPU/8GiB
requested RAM. Controller **2 min28.668 s**; normal peak RSS **390.387 MiB/process**,
small sanitized **416.391 MiB/process**. Post-call owned GPU observations: product
**2.356 MiB/card**, factor engine **3.103 MiB/card**; product stays allocated while
factors run, so these are separate workspace observations, not aggregate peak
GPU memory. One profiled sample/size; setup/oracles/persistence outside product
clock. [Bounded input routing](../experiments/distributed-root-routing/report.md)
**passed78662**, all5arms/10rank outputs with clean small sanitizer and exact
source-derived input proofs. Largest routed product **0.601303 seconds** versus
peer **0.597966 seconds**; input assembly/routing **32.968/30.703 milliseconds**,
respectively. One sample includes arrival skew; no stable speedup/penalty inferred.
Routed input removes **131,068 bytes** of peer-polynomial host storage per rank
and halves aggregate input traffic (**262,136→131,068 bytes**).
HPC gnode08/gnode10,2H200/4CPU/8GiB requested RAM; controller **2 min58.915 s**.
Normal RSS **390.715 MiB/process**, small sanitized **415.520 MiB/process**;
post-call owned product/factor **2.356/3.103 MiB/card**, separate workspace
observations rather than aggregate physical peak. Cache **21.002 MiB**.

The next implementation step is a reusable distributed executor for complete
rank-owned root reduction and repeated/truncated Newton products. Partitioned
discovery/support, explicit s18 arithmetic admission, coordinated checkpoint/
publication and assembled scaling validation also remain. Current GPU integration
uses two ranks with s17-field synthetic supports, not fulls18 preprocessing.
No fulls18 or production preprocessing speedup claim.

## Current s=17 results

| s | Preprocessing | CPU encoding | GPU encoding |
|---|---|---|---|
| **17** | **HPC: passed, job 75832**<br>Verified resumed worker: **9 h 58 min 38 s**; earlier discovery: **21 min 38 s**<br>Peak sampled process RSS: **348.393 GiB**<br>Hardware: one HPC node, 32 active CPU workers, 4 H200 GPUs | **HPC: passed, job 76645 — resident reuse mode**<br>Encoding: **1 h 45 min 11.087 s** (profiled)<br>Peak sampled process RSS: **427.845 GiB**<br>Hardware: one HPC node, 32 CPU cores, 768 GiB requested RAM, no GPU<br>Verified packed output: **34 GiB**; complete job: **2 h 22 min 49 s** | **HPC: passed, job 76706 — resident reuse mode**<br>Encoding: **7 min 14.930 s**, profiled<br>Peak sampled process RSS: **221.591 GiB**<br>Owned device allocations: **398.463 GiB aggregate**, measured at setup and return<br>Hardware: one HPC node, **4 H200 GPUs, 32 CPU cores, 640 GiB requested RAM**<br>Verified packed output: **34 GiB**, identical to CPU<br>Complete job: **22 min 11 s**<br>**Feasible: one HPC node** |

Sources: [preprocessing result](../experiments/gpu-s17-full-preprocessing/report.md#completed-full-preprocessing-scaling-088)
and [CPU/GPU encoding results](../experiments/s17-full-encoding/report.md#completed-first-attempts-scaling-093).
The detailed tables put **resident reuse first**, with CPU76645 marked passed
and GPU76706 marked passed. Other s17 modes are labeled **projection
only; no full measurement for this mode**. They have no measured runtime or peak
memory and must not inherit resident results. Packing
resident CPU output after encoding does not validate a direct packed-output mode.

The [22-case HPC batch](../experiments/encoding-table/report.md) completed the
supported encoding-mode measurements through s16. All results have been
reconciled; laptop entries remain historical evidence, not HPC measurements. CPU jobs74194–74203 and GPU jobs74204–74215 are recorded in its
submission manifest. The [three remaining CPU retries](../experiments/encoding-table/report.md#extended-cpu-retries)
use fresh fill-02 paths and extended deadlines: packed s16 job74251, disk s15
job74252, disk s16 job74253 replace74202/74201/74203 respectively. The
[s16 disk result](../experiments/encoding-table/report.md#completed-disk-s16) now
passes complete source/evidence/large-cache reconciliation in job74447.
All22 cases pass complete source/evidence/cache and cross-mode hash reconciliation
in job74467; their measured HPC cells are now published below (marked§).

The active server-preprocessing target is the
[resident GPU prototype](../experiments/gpu-s17-preprocessing/report.md), with
width-selected kernels and same-node peer shards. Source implementation supports
s17; bounded one-, two- and four-GPU validation passes, including the corrected
peer-lifetime sanitizer retry74466, followed by the passed full s17 run75832.
Larger preprocessing runs require separate admission. Four H200s
model96 GiB of product arrays each (384 GiB aggregate), excluding overhead. This
prototype does not accept three-card shards; the older three-card figure is
only an arithmetic capacity floor. CPU preprocessing is a reference path. GPU
counts in these projections describe capacity, not a performance ceiling. In
particular, preprocessing is not limited to two GPUs: compare more cards and
multiple nodes when they improve complete latency, within reviewed budgets.


## Reading the tables

All rows use m=2, t=5 and one field-element database. Every cell names its run
status (HPC measured, laptop measured, attempted/failed, projection only or not
run), runtime units and memory
measure. `~` marks an estimate rather than a measured peak. Unknown values are
written explicitly; GPU counts in unrun cells are capacity projections.
Preparation excludes discovery, cache loading/saving and database encoding unless
explicitly labeled otherwise (s17 construction includes root-checkpoint I/O).
Ordinary encoding timings exclude output packing/storage unless marked **stored**;
those stored timings include packing, writing and hashing.

Measured CPU memory is sampled process RSS, except explicitly labeled small-case
array payloads. GPU memory is **owned device allocations / host RAM**; context,
driver and staging overhead are extra. Estimates exclude runtime overhead and
filesystem cache. Different revisions, core counts and machines mean these are
reference results, not controlled speedup comparisons. Detailed methodology,
profiles, source identities, scripts and results remain in the linked reports.

## Hardware labels

- **Laptop:** Apple M5 Pro, 18 logical CPUs, 48 GiB unified RAM, macOS arm64.
  Historical native encoding runs generally used 16 workers; individual reports
  give the exact settings.
- **HPC:** Linux cluster; observed GPU nodes have 128 CPU cores, about 907 GiB
  scheduler RAM and four NVIDIA H200 GPUs, each with 140.40 GiB device RAM.
  These are node capacities, not resources allocated to every job. Encoding
  table CPU measurements generally use 32 workers; GPU cells state card counts.
  Exact allocations and software versions are in the linked experiment reports.

For the full s17 attempts, CPU76645 used 32 CPU cores and 768 GiB requested host
RAM without a GPU; GPU76646 used 32 CPU cores, 384 GiB requested host RAM and
four H200s with a 112 GiB owned-memory cap per card. That was the failed first
GPU attempt; successful retry76706 requested640 GiB host RAM with the same cores
and device caps. Requested RAM and allocation
caps are separate from measured memory in the result cells.

## HPC capacity and feasibility

Scheduler configuration read2026-11-16 lists17 GPU nodes and **68 configured GPUs**,
superseding the older67-card inventory snapshot. Observed nodes have128 CPU cores,
928610 MiB scheduler RAM (about **907 GiB**) and four H200s. Configured totals do
not certify availability/health; gnode03 remains excluded after its unresolved fault. The measured H200 NVL has 143771 MiB (**140.40 GiB**) device RAM.
Node inventory uses `module load slurm/slurm/25.05` and
`sinfo -p gpuq -N -o '%N %c %m %G'`; current partition totals are recorded in the
[configuration snapshot](../experiments/s17-preprocessing-admission/resource-snapshot.json). Inventory is not a reservation or an experiment
budget; review current availability and agree budgets before larger submissions.

GPU counts below are **capacity floors**, dividing aggregate array bytes by one
card's memory and rounding up. They assume sharded arrays/constants rather than
replication. Communication, staging, runtime and allocation headroom can require
more GPUs. An experimental resident multi-GPU client now exists in source, with bounded
validation passing76426 (server preprocessing is verified separately). Time cannot be estimated
by dividing a single-GPU timing by the card count.

- s≤16: measured paths below fit the HPC system; unrun variants are capacity
  projections, with runtime unknown. Existing job budgets still apply.
- s=17: CPU array models fit one large-memory node. Resident GPU modes project
  two to four GPUs; **four-H200 resident reuse passed76706** after the host/cache
  budget correction. CPU resident reuse also passed; other modes remain unvalidated. Host-backed
  encoding projects one GPU with about 349 GiB host arrays.
- s=18: disk-backed CPU encoding projects about 317 GiB private arrays and 1 TiB
  work files. Streamed resident GPU encoding projects eight GPUs across at least
  two four-GPU nodes. Preprocessing and communication remain separate gates.
- s=19–20: the modeled owning CPU outputs alone exceed one node's RAM; GPU
  capacities appear below. New layouts, distributed execution or further memory
  savings may change these projections. They remain exploratory, not ruled out.

## Aim for s17

The initial full-size CPU target is complete: **resident reuse encoding passes
at s17 on HPC**, using verified GPU preprocessing. See the current-results table
above for timings, memory and hardware. CPU output retains 8N backing bytes
(4N logical uint32 bytes); packing produces a separate tight 34 GiB file.

The [CPU refactor comparison](../experiments/cpu-encoding-regression/report.md)
passed at s14: encoding was 1.28% slower, with setup/loading overhead reported
separately. The [shared CPU implementation](cpu-encoding.md),
[width-aware code data](scaling-code-data.md),
[wide scalar reference](../experiments/s17-arithmetic/report.md),
[native kernels](../experiments/s17-native/report.md) and
[matrix validation](../experiments/s17-matrix/report.md) supply the independent
checks behind the full run. CPU-only client builds remain CUDA-free.

The [resident GPU integration](../experiments/gpu-code-encoding/report.md) passes
bounded correctness checks, and **full GPU encoding76706 now passes** with CPU
canonical/packed hash agreement. Encoding takes **434.930 s (7 min14.930 s)**
versus CPU6311.087 s: an observed **14.51× encoding-stage ratio**, based on single
profiled/logged runs on different HPC nodes. The142.441 GiB code loads in318.948 s
on GPU retry versus1752.498 s on CPU; filesystem/cache state differs, so these
are not controlled end-to-end speedups. GPU setup is106.844 s and complete job
22 min11 s, including correctness/output checks.

GPU sampled process RSS is221.591 GiB. Owned device allocations are398.463 GiB
aggregate at setup and return; CUDA context/driver and unobserved transient peak
are separate. Requested640 GiB host RAM/608 GiB total guard provides admission
headroom; observed cgroup peak261.071 GiB includes charged cache and differs from
process RSS. The earlier76646 guard failure is retained in the report as history,
not the current result. [Full GPU evidence and boundaries](../experiments/s17-full-encoding/report.md#completed-full-gpu-retry-scaling-102).

| s17 route | Current evidence or projected payload | Next action |
|---|---|---|
| CPU resident reuse | **Measured: 427.845 GiB peak process RSS; encoding 1 h 45 min 11.087 s** | Full run passed; no repeat needed for correctness |
| CPU file-streamed | Unrun mode; ~270 GiB host arrays, reusable code file ~142 GiB (projections) | Optional lower-RAM alternative; measure repeated reads/cache costs if needed |
| GPU resident reuse | **Measured: 7 min14.930 s encoding; 221.591 GiB sampled host RSS; 398.463 GiB owned device allocations** | Passed on4H200; CPU canonical/packed hashes match |
| GPU fast-layout streamed | Unrun mode; ~256 GiB aggregate device, ~221 GiB host arrays (projections) | Separate wider port/validation; two H200s are only a capacity floor |
| GPU host-backed | Unrun mode; few MiB device tiles, ~349 GiB host arrays (projections) | Separate wider port/validation; transfer cost unknown |

The HPC node capacity is about 907 GiB schedulable RAM and 140.4 GiB per H200.
Array models exclude runtime, cache, context and allocation headroom. Keep the
faster validated path when it fits the admitted budget; slower memory modes stay
explicit options. Same-node resident GPU execution supports 1/2/4/8 devices in
source, with bounded 1/2/4-device validation; arithmetic capacity floors do not
imply support for arbitrary card counts or distributed execution.

## Preprocessing and CPU encoding

Reuse aliases buffers after their last use. Compact bounds transform scratch.
File streams code constants; packed file also writes packed output directly.
Disk keeps transform work arrays in files but still returns an owning output.
These are distinct modes; their savings cannot simply be added together.

### Preprocessing

These are **reusable preparation** timings, not database encoding time. The s17
row separates discovery, construction (including root checkpoint I/O) and the
resumed verified worker; other rows use their historical boundaries. Host memory
excludes device allocations unless stated.

| s | Run status | Host memory | Preparation runtime | Feasibility / evidence |
|---|---|---|---|---|
| 10 | HPC measured | Whole-command peak RSS: ≤0.24 GiB | CPU: 6.65 s; GPU: 1.53 s | Measured on HPC |
| 14 | Laptop measured | Peak host process RSS: 13.73 GiB | 33 min 38 s | Measured on laptop |
| 15 | Laptop measured | Peak host process RSS: 20.55 GiB | 3 h 16 min 7 s† | Measured on laptop |
| 16 | HPC measured | Peak host process RSS: 72.575 GiB | GPU: 2 h 20 min 15.469 s | Measured on HPC |
| 17 | **HPC measured; passed75832**<br>K:3876566203; support from75819 | **Peak sampled host RSS:348.393GiB**<br>Device peak:not sampled; product arrays384GiB aggregate (model)<br>Final device owned:256.009GiB observed | **Construction/identity/spectrum:9h16min46s**, includes root checkpoints<br>Verified resumed worker:9h58min38s<br>Earlier discovery:21min38s | **Demonstrated on HPC:4H200,32 active CPU workers, one node**<br>Canonical preprocessing:235.324GiB<br>[Full evidence/boundaries](../experiments/gpu-s17-full-preprocessing/report.md#completed-full-preprocessing-scaling-088) |
| 18 | **HPC full preprocessing: PASSED85695**<br>Completed-discovery recovery from84805; rebuilt roots, 36 generator rounds, identity and final SHA readback passed<br>K:16,300,262,095<br>[Verified results](../experiments/distributed-s18-full-preprocessing/report.md#verified-full-s18-result85695-scaling-203) | **Measured maximum reported RSS:129.573 GiB/worker**<br>Requested RAM:864 GiB/node across8nodes<br>RSS guard:400 GiB/worker<br>Whole-node/page-cache peak:unmeasured | **Allocation wall time:80 h41 min43 s**<br>Includes setup, recovered-source verification, roots, generator, publication and independent readback; excludes fresh discovery and queue wait<br>Allocated GPU time:1291.12 GPU-hours | **Feasible and run:16H200s across8 HPC nodes**,64CPU cores<br>GPU principal arrays:96 GiB/card modeled; owned cap:112 GiB/card; measured device peak:unknown<br>Resident spectrum; explicit streamed discovery<br>Final reusable payloads:889.446 GiB; denser packing unvalidated |
| 19 | Not run | Peak RAM: unknown | unknown | Implementation/admission pending |
| 20 | Not run | Peak RAM: unknown | unknown | Implementation/admission pending |

### CPU encoding: resident modes

| s | **Resident CPU reuse (current baseline)** | Original CPU allocation (historical comparison) | Compact CPU |
|---|---|---|---|
| 10 | HPC measured<br>Runtime: 0.313 s–0.319 s<br>Array payload: ~13.7 MiB | HPC measured<br>Runtime: 0.308 s–0.31 s<br>Array payload: ~17.7 MiB | HPC measured§<br>Runtime: 0.317 s–0.319 s<br>Peak workflow process RSS: 30.387 MiB |
| 14 | HPC measured<br>Runtime: 58.667 s–58.853 s<br>Peak process RSS: 3.595 GiB | HPC measured<br>Runtime: 1 min 31.164 s<br>Peak process RSS: 5.594 GiB | HPC measured<br>Runtime: 1 min 4.517 s–1 min 8.413 s<br>Peak process RSS: 2.526 GiB |
| 15 | HPC measured§<br>Runtime: 4 min 34.704 s–4 min 41.715 s<br>Peak workflow process RSS: 14.460 GiB | HPC measured<br>Runtime: 10 min 55.937 s<br>Peak process RSS: 18.465 GiB | HPC measured§<br>Runtime: 4 min 39.900 s–4 min 40.038 s<br>Peak workflow process RSS: 9.901 GiB |
| 16 | HPC measured<br>Runtime: 20 min 47.173 s–21 min 21.328 s<br>Peak process RSS: 58.351 GiB | HPC measured<br>Runtime: 20 min 52.503 s<br>Peak process RSS: 74.370 GiB | HPC measured<br>Runtime: 21 min 29.759 s<br>Peak process RSS: 39.409 GiB |
| 17 | **HPC: passed, job 76645; resident reuse**<br>Encoding: **1 h 45 min 11.087 s**, profiled<br>Peak sampled process RSS: **427.845 GiB**<br>Complete job: **2 h 22 min 49 s**<br>Separate packed output: **34 GiB**, verified<br>**Feasible: one HPC node, 32 CPU cores, 768 GiB requested RAM** | **Projection only: original CPU**<br>No full s17 measurement for this mode<br>Runtime:unknown<br>Estimated arrays:~491 GiB<br>Not validated at s17 | **Projection only: compact CPU**<br>No full s17 measurement for this mode; wider port unvalidated<br>Runtime:unknown<br>Estimated arrays:~287 GiB<br>Capacity projection only |
| 18 | Not run<br>Runtime: unknown<br>Transform arrays: ≥1024 GiB<br>Capacity: exceeds one node's RAM | Not run<br>Runtime: unknown<br>Transform arrays: ≥1024 GiB<br>Capacity: exceeds one node's RAM | Not run<br>Runtime: unknown<br>Transform arrays: ≥1024 GiB<br>Capacity: exceeds one node's RAM |
| 19 | Not run<br>Runtime: unknown<br>Output alone: 1024 GiB<br>Capacity: exceeds one node's RAM | Not run<br>Runtime: unknown<br>Output alone: 1024 GiB<br>Capacity: exceeds one node's RAM | Not run<br>Runtime: unknown<br>Output alone: 1024 GiB<br>Capacity: exceeds one node's RAM |
| 20 | Not run<br>Runtime: unknown<br>Output alone: 4096 GiB<br>Capacity: exceeds one node's RAM | Not run<br>Runtime: unknown<br>Output alone: 4096 GiB<br>Capacity: exceeds one node's RAM | Not run<br>Runtime: unknown<br>Output alone: 4096 GiB<br>Capacity: exceeds one node's RAM |

### CPU encoding: file and disk modes

Packed-file runtime includes writing and hashing packed output. Other runtimes
measure encoding; load, verification and separate packing are additional.

| s | File CPU | Packed-file CPU (stored output) | Disk-backed CPU |
|---|---|---|---|
| 10 | HPC measured<br>Runtime: 0.311 s–0.332 s<br>Array payload: ~8.6 MiB | HPC measured<br>Runtime: 0.325 s–0.327 s<br>Array payload: ~9.6 MiB | HPC measured<br>Runtime: 2.86 s first; 1.136 s reused<br>Estimated private arrays: ~5.7 MiB<br>Work files: 8 MiB |
| 14 | HPC measured<br>Runtime: 59.357 s–59.377 s<br>Peak process RSS: 2.214 GiB | HPC measured§<br>Runtime: 1 min 0.382 s–1 min 1.263 s<br>Peak workflow process RSS: 2.651 GiB<br>Peak tracked file residency: 1.633 GiB (additional) | HPC measured§<br>Runtime: 11 min 24.200 s–12 min 38.350 s<br>Peak workflow process RSS: 1.213 GiB<br>Work files: 2.000 GiB<br>Peak tracked file residency: 3.511 GiB (additional) |
| 15 | HPC measured§<br>Runtime: 4 min 41.053 s–4 min 41.738 s<br>Peak workflow process RSS: 8.838 GiB<br>Peak tracked file residency: 5.256 GiB (additional) | HPC measured§<br>Runtime: 4 min 45.251 s–4 min 47.455 s<br>Peak workflow process RSS: 10.715 GiB<br>Peak tracked file residency: 6.688 GiB (additional) | HPC measured§<br>Runtime: 1 h 16 min 13.550 s–1 h 25 min 3.987 s<br>Peak workflow process RSS: 4.841 GiB<br>Work files: 8.000 GiB<br>Peak tracked file residency: 13.364 GiB (additional) |
| 16 | HPC measured<br>Runtime: 20 min 49.616 s<br>Peak process RSS: 35.484 GiB | HPC measured§<br>Runtime: 21 min 32.972 s<br>Peak workflow process RSS: 43.487 GiB<br>Peak tracked file residency: 27.427 GiB (additional) | HPC measured§<br>Runtime: 10 h 12 min 39.871 s<br>Peak workflow process RSS: 19.469 GiB<br>Work files: 32.000 GiB<br>Peak tracked file residency: 59.271 GiB (additional) |
| 17 | **Projection only: file-streamed CPU**<br>No full s17 measurement for this mode<br>Runtime: unknown<br>Estimated array payload: ~270 GiB<br>Capacity: one-node RAM projected; full run unvalidated | **Projection only: direct packed-file CPU**<br>No full s17 measurement for this mode<br>Runtime: unknown<br>Estimated array payload: ~270 GiB<br>Capacity: one-node RAM projected; full run unvalidated | **Projection only: disk-backed CPU**<br>No full s17 measurement for this mode<br>Runtime: unknown<br>Estimated private arrays: ~78.4 GiB<br>Work files: 256 GiB<br>Capacity: one-node RAM projected; full run unvalidated |
| 18 | Not run<br>Runtime: unknown<br>Transform arrays: ≥1024 GiB<br>Capacity: exceeds one node's RAM | Not run<br>Runtime: unknown<br>Transform arrays: ≥1024 GiB<br>Capacity: exceeds one node's RAM | Not run<br>Runtime: unknown<br>Estimated private arrays: ~317 GiB<br>Work files: 1024 GiB<br>Capacity: one-node RAM projected; disk capacity unverified |
| 19 | Not run<br>Runtime: unknown<br>Output alone: 1024 GiB<br>Capacity: exceeds one node's RAM | Not run<br>Runtime: unknown<br>Transform arrays: ≥4096 GiB<br>Capacity: exceeds one node's RAM | Not run<br>Runtime: unknown<br>Estimated private arrays: ~1279 GiB<br>Work files: 4096 GiB<br>Capacity: exceeds one node's RAM |
| 20 | Not run<br>Runtime: unknown<br>Output alone: 4096 GiB<br>Capacity: exceeds one node's RAM | Not run<br>Runtime: unknown<br>Transform arrays: ≥16384 GiB<br>Capacity: exceeds one node's RAM | Not run<br>Runtime: unknown<br>Estimated private arrays: ~5162 GiB<br>Work files: 16384 GiB<br>Capacity: exceeds one node's RAM |

† Historical s15 preparation has pause/clock complications; it is not a clean
latency baseline or an HPC forecast. Discovery was additional: about 1.1 s at
s10, 255 s at s14, 1131 s at s15, and 10597.545 s at s16. The s16 CPU-only
preparation attempt was stopped after about nine hours; it did not complete.
GPU-assisted preparation completed with a 48 GiB device-array model under a
64 GiB device cap; 48 GiB is not a measured device peak. s10 GPU preparation used
one GPU under a 512 MiB cap; its device peak was not isolated.

Older CPU measurements use16 cores at s10/s15 and32 at s14/s16; batch§
allocations use32 cores with per-harness worker settings documented below. Small-case payloads
omit runtime/metadata. File-backed RSS does not include all filesystem cache:
s16 file CPU reached **61.820 GiB RSS plus tracked cache** across the workflow,
versus 35.484 GiB peak RSS. Disk-backed latency can vary substantially with
filesystem/cache state; its full encoder is now measured at s10/s14/s15/s16 (the s16 retained-cache reread passes job74447). File and disk
capacity models do not establish storage throughput or runtime at larger sizes.

Sources: [preparation s10](../experiments/gpu-products/report.md),
[laptop s14](../experiments/parallel-s14/report.md),
[laptop s15](../experiments/parallel-s15/report.md),
[s16 discovery/CPU attempt](../experiments/hpc-s16/report.md),
[s16 GPU preparation](../experiments/gpu-preparation/report.md);
[CPU s10 baseline](../experiments/cuda-encoding/report.md),
[CPU s14 baseline](../experiments/cpu-encoding-profile/report.md),
[CPU s15](../experiments/hpc-cached-s15/report.md),
[CPU s16](../experiments/cached-s16-encoding/report.md),
[CPU reuse](../experiments/cpu-buffer-reuse/report.md),
[CPU compact](../experiments/cpu-output-memory/report.md),
[CPU file](../experiments/cpu-streamed-constants/report.md),
[CPU packed file](../experiments/cpu-packed-output/report.md),
[CPU disk](../experiments/cpu-disk-encoding/report.md).
The s10 reuse comparison is from the matched CPU run in the GPU host-backed report below.

## GPU encoding

Every cell labels encoding runtime, device memory, host memory and GPU count.
Stream uses the fast computation layout while streaming code constants. Packed
stream also writes packed output directly. Host-backed keeps full arithmetic
arrays in host RAM and transfers tiles; it is a slower memory alternative.

### GPU encoding: resident modes

Measured GPU memory is explicitly owned device allocation; measured host memory
is sampled process RSS. `~` denotes estimated array payload. Multi-GPU payloads
are aggregate, not per GPU. GPU counts in unrun cells are capacity projections,
not implemented support; the feasibility discussion above still applies.

| s | **Resident GPU reuse (current baseline)** | Original GPU allocation (historical comparison) | Compact GPU |
|---|---|---|---|
| 10 | HPC measured<br>Runtime: 0.103 s<br>GPU array payload: 12.6 MiB<br>Host array payload: 9.1 MiB<br>GPUs: 1 | HPC measured<br>Runtime: 0.104 s<br>GPU array payload: 16.6 MiB<br>Host array payload: 9.1 MiB<br>GPUs: 1 | HPC measured<br>Runtime: 0.108 s–0.109 s<br>GPU array payload: 10.6 MiB<br>Host array payload: 9.1 MiB<br>GPUs: 1 |
| 14 | HPC measured<br>Runtime: 5.176 s–5.179 s<br>Owned GPU allocations: 3.190 GiB<br>Estimated host arrays: ~2.38 GiB<br>GPUs: 1 | HPC measured§<br>Runtime: 5.155 s–5.257 s<br>Owned GPU allocations: 4.190 GiB<br>Peak workflow host RSS: 2.521 GiB<br>GPUs: 1 | HPC measured§<br>Runtime: 5.800 s–5.860 s<br>Owned GPU allocations: 2.192 GiB<br>Peak workflow host RSS: 2.525 GiB<br>GPUs: 1 |
| 15 | HPC measured§<br>Runtime: 16.917 s–17.756 s<br>Owned GPU allocations: 12.809 GiB<br>Peak workflow host RSS: 9.770 GiB<br>GPUs: 1 | HPC measured§<br>Runtime: 16.853 s–17.497 s<br>Owned GPU allocations: 16.808 GiB<br>Peak workflow host RSS: 9.768 GiB<br>GPUs: 1 | HPC measured§<br>Runtime: 20.487 s–20.873 s<br>Owned GPU allocations: 8.811 GiB<br>Peak workflow host RSS: 9.770 GiB<br>GPUs: 1 |
| 16 | HPC measured<br>Runtime: 56.975 s–57.418 s<br>Owned GPU allocations: 51.427 GiB<br>Peak host process RSS: 39.031 GiB<br>GPUs: 1 | HPC measured<br>Runtime: 1 min 0.216 s–1 min 25.954 s<br>Owned GPU allocations: 67.423 GiB<br>Peak host process RSS: 39.024 GiB<br>GPUs: 1 | HPC measured<br>Runtime: 1 min 33.332 s–1 min 41.526 s<br>Owned GPU allocations: 35.429 GiB<br>Peak host process RSS: 39.028 GiB<br>GPUs: 1 |
| 17 | **HPC: passed, job 76706 — resident reuse mode**<br>Encoding: **7 min 14.930 s**, profiled<br>Peak sampled process RSS: **221.591 GiB**<br>Owned device allocations: **398.463 GiB aggregate**, measured at setup and return<br>Hardware: one HPC node, **4 H200 GPUs, 32 CPU cores, 640 GiB requested RAM**<br>Verified packed output: **34 GiB**, identical to CPU<br>Complete job: **22 min 11 s**<br>**Feasible: one HPC node** | **Projection only: original GPU**<br>No full s17 measurement for this mode<br>Runtime: unknown<br>Estimated GPU arrays: ~526.44 GiB<br>Estimated host arrays: 220.88 GiB<br>GPUs: 4<br>Capacity: one node projected; implementation pending | **Projection only: compact GPU**<br>No full s17 measurement for this mode<br>Runtime: unknown<br>Estimated GPU arrays: ~270.44 GiB<br>Estimated host arrays: 220.88 GiB<br>GPUs: 2<br>Capacity: one node projected; implementation pending |
| 18 | Not run<br>Runtime: unknown<br>Estimated GPU arrays: ~1597 GiB<br>Estimated host arrays: 889 GiB<br>GPUs: 12<br>Capacity: multiple nodes required | Not run<br>Runtime: unknown<br>Estimated GPU arrays: ~2109 GiB<br>Estimated host arrays: 889 GiB<br>GPUs: 16<br>Capacity: multiple nodes required | Not run<br>Runtime: unknown<br>Estimated GPU arrays: ~1085 GiB<br>Estimated host arrays: 889 GiB<br>GPUs: 8<br>Capacity: multiple nodes required |
| 19 | Not run<br>Runtime: unknown<br>Estimated GPU arrays: ~6399 GiB<br>Estimated host arrays: 3581 GiB<br>GPUs: 46<br>Capacity: multiple nodes required | Not run<br>Runtime: unknown<br>Estimated GPU arrays: ~8447 GiB<br>Estimated host arrays: 3581 GiB<br>GPUs: 61<br>Capacity: multiple nodes required | Not run<br>Runtime: unknown<br>Estimated GPU arrays: ~4351 GiB<br>Estimated host arrays: 3581 GiB<br>GPUs: 31<br>Capacity: multiple nodes required |
| 20 | Not run<br>Runtime: unknown<br>Estimated GPU arrays: ~33834 GiB<br>Estimated host arrays: 14420 GiB<br>GPUs: 241*<br>Capacity: exceeds HPC GPU inventory or per-node host RAM | Not run<br>Runtime: unknown<br>Estimated GPU arrays: ~33834 GiB<br>Estimated host arrays: 14420 GiB<br>GPUs: 241<br>Capacity: exceeds HPC GPU inventory or per-node host RAM | Not run<br>Runtime: unknown<br>Estimated GPU arrays: ~25642 GiB<br>Estimated host arrays: 14420 GiB<br>GPUs: 183*<br>Capacity: exceeds HPC GPU inventory or per-node host RAM |

### GPU encoding: streamed and host-backed modes

| s | Stream GPU | Packed-stream GPU (stored output) | Host-backed GPU |
|---|---|---|---|
| 10 | HPC measured§<br>Runtime: 0.098 s–0.106 s<br>Owned GPU allocations: 8.035 MiB<br>Peak workflow host RSS: 20.645 MiB<br>GPUs: 1 | HPC measured§<br>Runtime: 0.107 s–0.114 s<br>Owned GPU allocations: 8.035 MiB<br>Peak workflow host RSS: 28.113 MiB<br>GPUs: 1<br>Peak tracked file residency: 10.578 MiB (additional) | HPC measured<br>Runtime: 1.606 s–1.617 s<br>GPU array payload: 0.534 MiB<br>Host array payload: 13.4 MiB<br>GPUs: 1 |
| 14 | HPC measured<br>Runtime: 5.467 s–5.527 s<br>Owned GPU allocations: 2.000 GiB<br>Estimated host arrays: ~2.38 GiB<br>GPUs: 1 | HPC measured<br>Runtime: 5.804 s–5.827 s<br>Owned GPU allocations: 2.000 GiB<br>Estimated host arrays: ~1.39 GiB<br>GPUs: 1 | HPC measured§<br>Runtime: 1 min 46.837 s–1 min 48.589 s<br>Owned GPU allocations: 0.710 MiB<br>Peak workflow host RSS: 3.521 GiB<br>GPUs: 1 |
| 15 | HPC measured§<br>Runtime: 18.537 s–18.564 s<br>Owned GPU allocations: 8.001 GiB<br>Peak workflow host RSS: 9.768 GiB<br>GPUs: 1 | HPC measured§<br>Runtime: 20.451 s–21.448 s<br>Owned GPU allocations: 8.001 GiB<br>Peak workflow host RSS: 7.646 GiB<br>GPUs: 1<br>Peak tracked file residency: 6.689 GiB (additional) | HPC measured§<br>Runtime: 8 min 45.294 s–9 min 7.208 s<br>Owned GPU allocations: 0.898 MiB<br>Peak workflow host RSS: 13.777 GiB<br>GPUs: 1 |
| 16 | HPC measured<br>Runtime: 58.851 s–1 min 3.487 s<br>Owned GPU allocations: 32.005 GiB<br>Peak host process RSS: 39.029 GiB<br>GPUs: 1 | HPC measured<br>Runtime: 1 min 5.485 s–1 min 6.227 s<br>Owned GPU allocations: 32.005 GiB<br>Peak host process RSS: 23.014 GiB<br>GPUs: 1 | HPC measured§<br>Runtime: 1 h 1 min 17.511 s<br>Owned GPU allocations: 1.273 MiB<br>Peak workflow host RSS: 55.049 GiB<br>GPUs: 1 |
| 17 | **Projection only: streamed GPU**<br>No full s17 measurement for this mode<br>Runtime: unknown<br>Estimated GPU arrays: ~256 GiB<br>Estimated host arrays: 220.88 GiB<br>GPUs: 2<br>Capacity: one node projected; implementation pending | **Projection only: direct packed-stream GPU**<br>No full s17 measurement for this mode<br>Runtime: unknown<br>Estimated GPU arrays: ~256 GiB<br>Estimated host arrays: 156.88 GiB<br>GPUs: 2<br>Capacity: one node projected; implementation pending | **Projection only: host-backed GPU**<br>No full s17 measurement for this mode<br>Runtime: unknown<br>Estimated GPU arrays: few MiB<br>Estimated host arrays: ~348.88 GiB<br>GPUs: 1<br>Capacity: one node projected; implementation pending |
| 18 | Not run<br>Runtime: unknown<br>Estimated GPU arrays: ~1024 GiB<br>Estimated host arrays: 889 GiB<br>GPUs: 8<br>Capacity: multiple nodes required | Not run<br>Runtime: unknown<br>Estimated GPU arrays: ~1024 GiB<br>Estimated host arrays: 633 GiB<br>GPUs: 8<br>Capacity: multiple nodes required | Not run<br>Runtime: unknown<br>Estimated GPU arrays: few MiB<br>Estimated host arrays: ~1401 GiB<br>GPUs: 1 (host exceeds node RAM) |
| 19 | Not run<br>Runtime: unknown<br>Estimated GPU arrays: ~4096 GiB<br>Estimated host arrays: 3581 GiB<br>GPUs: 30<br>Capacity: multiple nodes required | Not run<br>Runtime: unknown<br>Estimated GPU arrays: ~4096 GiB<br>Estimated host arrays: 2557 GiB<br>GPUs: 30<br>Capacity: multiple nodes required | Not run<br>Runtime: unknown<br>Estimated GPU arrays: few MiB<br>Estimated host arrays: ~5629 GiB<br>GPUs: 1 (host exceeds node RAM) |
| 20 | Not run<br>Runtime: unknown<br>Estimated GPU arrays: ~24576 GiB<br>Estimated host arrays: 14420 GiB<br>GPUs: 176*<br>Capacity: exceeds HPC GPU inventory or per-node host RAM | Not run<br>Runtime: unknown<br>Estimated GPU arrays: ~24576 GiB<br>Estimated host arrays: 10324 GiB<br>GPUs: 176*<br>Capacity: exceeds HPC GPU inventory or per-node host RAM | Not run<br>Runtime: unknown<br>Estimated GPU arrays: few MiB<br>Estimated host arrays: ~30804 GiB<br>GPUs: 1 device, host exceeds node<br>Capacity: exceeds HPC GPU inventory or per-node host RAM |

Host estimates in multi-GPU rows are **aggregate**, not per node; distributing
arrays or avoiding replication requires an explicit host as well as device design.
At s18 the ~889 GiB host model leaves little room on one node; distribute it or
reduce it rather than assuming the payload fits with runtime headroom.

* At s20, the estimated K makes the prefix workspace exceed the current N-sized
arena. These entries allow an expanded arena; the current modes reject that
shape. A redesign could change the counts. Host-backed s20 likewise needs a
larger arena, included in its host estimate. Unrun s≥17 modes require separate wider-mode implementation/validation; resident
CPU reuse has passed, and resident GPU reuse has been attempted as recorded above.

The packed s16 host peak is encoding-only; verification reaches 31.014 GiB RSS,
and RSS plus tracked cache reaches 60.395 GiB. Host-backed full encoding is now
validated through s16 (61 min17.511 s,55.049 GiB workflow host RSS); tiny tiles substantially increase transfers and runtime.
Neither backed encoder currently combines its storage strategy with direct packed
output. Compact plus streaming plus packed output is also not an integrated mode.

Sources: [original s10](../experiments/cuda-encoding/report.md),
[original s16](../experiments/cuda-s16-encoding/report.md),
[reuse](../experiments/cuda-buffer-reuse/report.md),
[compact](../experiments/gpu-output-memory/report.md),
[stream](../experiments/gpu-streamed-constants/report.md),
[packed stream](../experiments/gpu-packed-output/report.md),
[host-backed](../experiments/gpu-host-encoding/report.md).

## Preprocessing GPU capacity projections

Array counts below are **models excluding device/runtime headroom**. The s17
four-card run is demonstrated. **s18 distributed preprocessing passed85695 on
16 H200s across8 HPC nodes.** Three resident extension-field arrays are modeled;
cross-node execution is implemented for preprocessing. s19–20 remain projections.
Device peaks and alternative layouts require separate measurements.

| s | Aggregate device arrays | GPU capacity floor | Host/machine feasibility |
|---|---|---|---|
| 17 |384GiB modeled arrays |3 arithmetic floor;4 implemented |**HPC passed on4H200, one node**; sampled host peak348.393GiB; device metadata/headroom extra |
| 18 |1536 GiB modeled arrays,96 GiB/card at16workers |11 physical floor;14 at112 GiB cap;16 implemented |**HPC passed85695:16 H200s across8nodes**;80 h41 min43 s recovered-discovery allocation;129.573 GiB maximum RSS/worker;864 GiB requested RAM/node; denser packing not validated |
| 19 | ~6144 GiB | 44 | At least 11 four-GPU nodes; host distribution and peak unknown |
| 20 | ~24576 GiB | 176 | Exceeds configured68-GPU inventory; needs a different layout or more hardware |

## Projection assumptions and upkeep

For q=2^s, N=q², use exact K=918672421 at s16, **3876566203 at s17** and
**16300262095 at s18**. Only s19–20 still use catalogue estimates
K=68331898887 and286146801617. Rounded projections below use these counts;
measured rows retain their original evidence and methodology. Base values and
canonical outputs use four-byte slots. Internal extension values use four bytes
through s16 and eight-byte extension slots thereafter (implemented at s17). Let
D=internal bytes × N, P=4(K+1), M=4K and W=4N. Principal-array models are:

- CPU original: P+D+2M+2D+W; reuse: P+D+2M+2D.
- CPU compact: P+2D+M+bounded column scratch; file: 2D+M;
  packed file adds a writer buffer; disk private: W+M+bounded buffers, files: 2D.
- GPU original: 4D+P; reuse: 3D+P; compact: 2D+P plus bounded scratch;
  stream/packed stream: 2D. GPU preparation: 3D.
- GPU host harness: P+D+M+W; packed stream removes W; host-backed adds its
  host arena D. At s20 the expanded arena adds D to reuse, compact, stream and
  host-backed models; the original already has that space.

These are extensions of the [source-linked memory audit](../experiments/encoding-memory/report.md)
and subsequent mode reports, not new benchmark results. The prefix requirement
is 2L≤N with L=nextpow2(2K−1); s20 fails it. Packed output itself occupies Ns/8
bytes, separately from four-byte canonical output and internal workspace.

**Update this reference with every relevant scaling result or design change.**
Update the affected cells and date/checkpoint; link the exact experiment report
and results, with hardware, threads, parameters and measurement boundaries.
Preserve measured versus projected status, revise GPU/node counts and host/disk
needs together, and explain changed assumptions. Keep s19–20 visible even when
projections look unfavorable. The scaling plan records implementation steps;
this reference records current evidence and capacity.

Next work is [s18 database encoding readiness](../experiments/distributed-s18-full-preprocessing/report.md#next-s18-encoding-readiness), using the newly verified preprocessing artifacts. The preprocessing prototypes below retain their historical scope.
Full s17 preprocessing, resident CPU and four-H200 GPU encoding have passed;
wider arithmetic is validated for those completed paths. Present memory–time/I/O trade-offs before adopting them;
retain the fastest validated mode by default when it fits agreed budgets. Slower
memory-saving modes remain explicit command-line choices when memory is available.
This target does not authorize larger allocations or change the rule to hand off
jobs expected to exceed 30 seconds without monitoring.

‡ Job74253, gnode17:32 cores allocated,16 native workers. One profiled s16 disk
encoding took36759.871s; load92.555s, verification382.655s, packing60.636s and
whole controller37504.672s are separate. Checks cover all918672421 systematic
values and16 curves; canonical hash matches previous s16 encodings. Sampled
tracked file residency peaked59.271GiB, and sampled RSS-plus-tracked-cache peaked
78.736GiB; this sum is not exact physical or cgroup usage.32GiB work files and
8GiB packed output are retained. Source and sealed logs/profiles/phase evidence
reconcile; independent large retained-cache rereads pass jobs74447 and74467.
Logical reads3.878TiB/writes0.808TiB explain a substantial I/O deployment cost;
these are interface counts, not measured physical disk traffic. This slower
memory mode remains explicit; it changes no default or full s17 admission.

## s18 lower-memory preprocessing work

**Historical implementation and experiment notes:** the following sections retain
the scope and limitations at each dated checkpoint. Earlier statements that full
s18 was unrun are superseded by **passed85695** in the current overview and
preprocessing table above. They do not change the unrun s18 database-encoding cells.

The [concrete plan](encoding-scaling.md#s18-preprocessing-memory-design-and-comparison-scaling-096)
now starts with host lifetimes and a bounded streamed-spectrum prototype, then
measures a host-backed tiled transform and a split product before comparing
four-H200 hybrid versus sixteen-H200 distributed preprocessing.
[Source-derived model and validation recipe](../experiments/preprocessing-memory/report.md):
streaming the final spectrum projects final s18 host arrays **889.446 → 377.447 GiB**
with a 1 MiB tile. This is a final-stage projection, **not peak RSS or demonstrated
s18 feasibility**: discovery (~770.893 GiB) and device product arrays (1536 GiB)
are unchanged, and other intermediates/cache/headroom remain. **Bounded validation76704 passed** on HPCgnode04 (4H200, 4 CPU cores,8 GiB host
request;3 min59 s whole job). Independent scalar s8/s17 cases and CUDA memcheck
pass;561 source/43 evidence/74cache files reconcile. For a32 MiB spectrum with
1 MiB tiles, resident transform/download/hash-write takes222–242 ms; stream takes
215–218 ms (two samples each). This is a component measurement with a memory hash
sink, not disk output or full preprocessing. No full-size runtime penalty or RSS
saving is established. [Results and boundaries](../experiments/preprocessing-memory/report.md#completed-bounded-validation-scaling-099).

The [explicit export integration](../experiments/preprocessing-export/report.md)
is implemented with shared P/G verification, atomic publication and command-owned
support/recovery release; **bounded complete export validation76710 passed** on HPCgnode04
(4H200, 4CPU,8 GiB host request;5 min28 s whole job). Independent/resident canonical
and G bytes, atomic publication, restart/corruption/failure checks and four-GPU
API/CLI memcheck pass;568source/74evidence/169cache identities reconcile. With that release, final s18
export-stage arrays project **256.001 GiB** with1 MiB tile, versus377.447 GiB
when support stays referenced. Earlier-stage/device requirements are unchanged;
this is not measured RSS or full s18 feasibility. Single small complete fresh
commands take3.755–6.174 s streamed, including setup/I/O/profile; fixed sample
ordering prevents a speedup claim. The subsequent bounded transform/product
results are below. Full preprocessing limits, faster defaults and all full-size
measurement cells remain unchanged.


The [tiled-transform and split-product comparison](../experiments/preprocessing-tiles/report.md#completed-component-validation-scaling-104)
**passed bounded validation76756** on HPC gnode04 (4 H200 GPUs, 4 CPU cores,
8 GiB requested host RAM; complete job11 min44 s). All independent CPU/output
hash checks and CUDA memcheck pass;578source/45evidence/377cache identities
reconcile. For **2^22 points in the s17 field**, warm profiled measurements are:

| Component, four H200 GPUs | Resident | Lower-memory prototype | Memory–time trade-off |
|---|---|---|---|
| Forward transform, 32 MiB host array | Runtime:235.820–236.090 ms<br>Owned GPU allocations:70.276 MiB aggregate | Host-backed,8 MiB/card tile<br>Runtime:1.303–1.305 s<br>Owned GPU allocations:38.276 MiB aggregate<br>Extra host staging:32 MiB | About5.53 times the forward latency; each direction uploads3230.969 MiB and downloads327.914 MiB versus32 MiB each resident |
| Final-product geometry,16 MiB host output | Runtime:539.435–539.450 ms<br>Owned GPU allocations:102.276 MiB aggregate | Fourteen split products<br>Runtime:3.019–3.020 s<br>Owned GPU allocations:30.414 MiB aggregate<br>Extra host temporary:4 MiB minus4 bytes | About5.60 times the latency; about3.19 times coefficient transfers; host output unchanged |

Each range contains two timed samples, with profiling/logging included and
setup/first-call/persistence reported separately. **These are bounded component
results, not complete s17/s18 preprocessing measurements.** Lower memory is
measured, but full-size runtime penalties and workflow peak remain unknown.
The split final-product geometry projects device arrays **1536 → 384 GiB** at
s18, retaining the256 GiB host output and adding up to64 GiB minus4 bytes of host
temporary. Earlier discovery/root/reciprocal lifetimes still need admission.
No full s18 feasibility or default change follows. The complete design comparison is below; addressing repeated Taylor traffic and
launch overhead remains necessary for the one-node hybrid.

## s18 complete preprocessing route decision

The [complete route comparison](../experiments/s18-preprocessing-routes/report.md)
recommends distributing **host/root work as well as GPUs** for speed. The model
is reproducible and distinguishes measured inputs, principal payload projections
and unknown communication/runtime. Neither route is fully implemented or admitted.

| s18 design (projection) | Device arrays | Host arrays and headroom | Runtime / implementation status |
|---|---|---|---|
| Four H200 GPUs, one HPC node, hybrid | Largest split/root product:384 GiB aggregate,96 GiB/card | Discovery:770.893 GiB; last Newton product:697.446 GiB including split temporary, before overhead; uncollected old prefix can raise retention to825.446 GiB. Earlier support release projects576 GiB stage payload, unimplemented. Tiled spectrum also retains a512 GiB host arena; post-transform streamed-export payload256.001 GiB is not its peak. | Complete runtime:unknown. Bounded prototypes are slower. Missing tiled base-grid discovery, prefix-aware Newton splitting and final-spectrum integration; device capacity alone does not establish feasibility. |
| Sixteen H200 GPUs, four HPC nodes, distributed | Resident full product:1536 GiB aggregate,96 GiB/card | Balanced sharding projects discovery192.723 GiB/node and Newton158.362 GiB/node, before staging/runtime/cache. Requires genuinely sharded support/polynomial state, not a full coordinator copy. | Complete runtime:unknown; four-node/GPU communication unmeasured. Two-node host-memory exchange77127 passed; distributed preprocessing, parallel root work and distributed checkpoints/publication unimplemented. **Recommended design direction for speed**, not proven faster or supported. |

The last **three Newton products**, not just the final identity, exceed the
four-card resident capacity. Prefix-aware splitting needs3/7/13 contributing
block pairs, versus14 for the full identity. Host lifetime improvements benefit
both designs. Canonical files remain950.170 GiB aggregate; conservative recovery
retention brings the payload envelope to1478.170 GiB before storage headroom.
No GPU count reduces canonical data size. No full-size runtime forecast follows
from the small-component ratios; root construction dominated fulls17.
Distributed prototyping is selected. The [shared root boundary](../experiments/preprocessing-root-boundary/report.md)
**passed bounded backend/recovery validation77126** (HPCgnode13,4H200, 4CPU,
8GiB host request,4min9s). Native/GPU canonical/root/recovery/race and CUDA memcheck
pass. This establishes correctness, not a measured memory saving.
A [two-node host-memory exchange](../experiments/preprocessing-transport/report.md)
**passed job77127** on HPC gnode13/gnode14 (zero GPUs,2CPU and4GiB requested RAM
per node,5s complete job). At32MiB input/rank,16MiB is sent remotely/node per pass;
median forward time2.447ms gives6.385GiB/s remote payload/node. Full pattern and
roundtrip checks pass;3source/4evidence/binary seals reconcile. Peak process RSS
is297.734/287.867MiB by rank, including MPI. Three measured samples/size; the
shared slowest-rank time is not two independent samples. No GPU/four-node
bandwidth or fulls18 runtime follows. Intermediates
stay in RAM/direct messages; buffered persistent output and bounded writer
concurrency are a separate validation gate. No new full-size measurement or RAM
saving is established; existing CPU/GPU resident results remain unchanged.

### Current root-worker result: matched subset validation77213

The [matched bitmap/search comparison](../experiments/root-subset-validation/report.md#completed-matched-comparison-scaling-112)
**passed job77213** on HPCgnode02 (4H200, 4CPU,8GiB requested host RAM;8min11s
whole job). Complete CPU coefficients, scalar-root witnesses, output hashes,
exhaustive/admission/wide-index/race tests and both small CUDA memchecks pass.
601source/51evidence/164cache identities reconcile, with the single explicit
ignored-source snapshot documented in the report. Earlier [worker comparison77148](../experiments/parallel-root-workers/report.md)
remains historical evidence with a different CPU-oracle validation setup.

| Root component | Four workers, bitmap validation | Four workers, sorted validation | Status |
|---|---:|---:|---|
| s8 genuine support,7381 exponents |Mean runtime:0.016320s |Mean runtime:0.016540s |HPC measured; no general search benefit |
| s12 synthetic,65536 exponents |Mean runtime:0.205891s |Mean runtime:0.209219s |HPC measured; about1.6% search overhead, sample ranges overlap |
| s17 synthetic,65536 exponents |Mean runtime:1.480394s |Mean runtime:0.304781s |HPC measured; sparse root subset, not fulls17 preparation |
| s17 synthetic,262144 exponents |Mean runtime:3.427332s |Mean runtime:1.039159s |HPC measured; observed bitmap/search ratio3.30, not fullsize speedup |

Four timed samples per cell use bitmap/search/search/bitmap process order and
matched sorted CPU-oracle setup; profile/logging enabled. Partition, full worker
validation/root work and complete merge are included; setup and final output
checks/persistence are separate. For the largest sorted case, whole-root mean
is2.505141s versus1.039159s with four workers (observed ratio2.41). Four-worker
subtimes are0.062647s partition,0.667263s joined roots,0.309244s merge.

Sampled process RSS: **bitmap4.455–4.685GiB /sorted0.5075–0.5097GiB**, including
runtime/fixtures/CUDA contexts. Owned GPU allocations remain43.102MiB aggregate
for largest four-worker calls in both modes; no device-memory reduction claimed.
Per-validator N-sized bitmap backing is2GiB ats17/8GiB ats18projection; sorted
membership avoids it while retaining every range/order/Frobenius check, adding
O(KlogK) searches in the already sorted indices. The K-index partition copy remains.
Allocation payload, sampled RSS and permanent Newton state are distinct measures.

**Next:** use the explicit sorted option for these measured sparse root-worker
workloads. GPU node-to-node staging and bounded root-polynomial transfer/merge
passed below; next separately validate buffered persistent output. Ordinary full-support/cache/discovery
validation stays bitmap; dense/fullsize search cost and complete s18 performance
remain unknown. No automatic density/field switch, fullsize job or final GPU-count
selection follows. Fulls17 CPU/GPU and fulls18-unrun cells are unchanged.

The [GPU staged-transport gate](../experiments/gpu-staged-transport/report.md)
**retry 77281 passed**, following the corrected pre-compute snapshot failure
77241. [Verified results](../experiments/gpu-staged-transport/runs/staged-02/analysis.json).
HPC:2 nodes (gnode04/05),1 H200 NVL and2 CPU/4 GiB requested host RAM per node;
128 MiB owned-device cap/card,64 MiB pinned staging/rank,2 GiB RSS guard/rank,
15-minute scheduler cutoff. Actual job elapsed **34 seconds**.

| Bounded input per rank | Matched host-only exchange | Complete GPU/staging/exchange pipeline | Remote payload rate per node (MPI / complete pipeline) |
|---|---|---|---|
| 1 MiB | 0.0817 ms | 0.4518 ms | 2.717 / 1.081 GiB/s |
| 8 MiB | 0.5849 ms | 3.0172 ms | 2.497 / 1.295 GiB/s |
| 32 MiB | 2.2691 ms | 11.8274 ms | 2.568 / 1.321 GiB/s |

Three-pass medians after warm-up; slowest-rank timing maxima. Remote payload is
half the input per node; complete-pipeline rate is not network bandwidth.
Normal peak rank RSS:421.016 MiB /411.207 MiB; largest owned device allocation:
33.500 MiB/card; pinned host buffers:64 MiB/rank. This is not total job memory.
Full CPU arithmetic/result, GPU ownership, reverse exchange and both CUDA
memchecks pass. Profiling/logging are included; independent correctness checks
and builds are outside pipeline timing but inside job duration.
Actual normalized-root polynomial computation/transfer/merge now passes below.
No distributed FFT/root pipeline, GPU-direct, four-node/full-size throughput or
fulls18 capacity/runtime is established. Fulls17 CPU/GPU results and fulls18-unrun
cells remain unchanged; ordinary CPU/GPU defaults remain unchanged.

The [cross-node root/merge gate](../experiments/distributed-root/report.md)
**passed77285**, HPC gnode16/17:1 H200 and2 CPU/4 GiB requested host RAM per node.
Job elapsed2 minutes36 seconds including builds, CPU oracles, race checks,
memchecks and profile reporting. All complete CPU/scalar-root, cross-rank
sent/received array, receiving-GPU merged/reference and both CUDA memchecks pass;
621 source/20 evidence/35 cache seals verify without overrides.

| Bounded root input | Complete partition/root/exchange/GPU-merge/verify pipeline | Local root phase | Exchange/wait/peer checks | GPU merge phase |
|---|---|---|---|---|
| s=8 genuine,7,381 exponents | 12.816 ms | 6.090 ms | 0.326 ms | 5.392 ms |
| s=17 synthetic,65,536 exponents | 274.363 ms | 216.357 ms | 8.748 ms | 42.891 ms |
| s=17 synthetic,262,144 exponents | 1.179829 s | 1.010393 s | 23.986 ms | 101.660 ms |

Two-pass medians after warm-up, slowest-rank maxima; phase maxima are not
additive. CPU oracle/setup and persistence are outside pipeline timing. Exchange
includes rank-arrival skew, so these clocks do not measure isolated link bandwidth.
Peak normal rank process RSS:401.129 MiB /410.523 MiB; owned GPU payload:
15.241 MiB/card; no new pinned buffer. Sealed retained cache20.498 MiB, outside Git.
These process/card measurements are not total concurrent job memory. Both ranks
replicate bounded support/CPU oracle/final merge; no full-size memory saving follows.

The [bounded persistence gate](../experiments/preprocessing-persistence/report.md)
**passed77352**, HPCgnode02 (Xeon6710E),2 CPU/4 GiB requested host RAM,0GPU, NFS.
Job elapsed1 minute45 seconds including builds, tests and profile reporting.
All atomic publication/full readback/real small CLI restart/reference/corruption
and concurrent race checks pass;628 source/14 evidence/106 cache seals verify.
Each trial writes96MiB across four24MiB files; mirrored two-sample medians:

| Write mode | Writers | Publication | Full readback | Complete publication/readback | Application payload-write calls |
|---|---|---|---|---|---|
| Direct64KiB codec | 1 | 0.336030 s | 1.296711 s | 1.632754 s | 1,536 |
| Direct64KiB codec | 2 | 0.268352 s | 1.042680 s | 1.311052 s | 1,536 |
| Direct64KiB codec | 4 | 0.198815 s | 1.284555 s | 1.483389 s | 1,536 |
|4MiB coalescing | 1 | 0.346113 s | 0.895899 s | 1.242028 s | 24 |
|4MiB coalescing | 2 | 0.212306 s | 1.391488 s | 1.603806 s | 24 |
|4MiB coalescing | 4 | 0.184447 s | 1.459786 s | 1.644246 s | 24 |

Calls fall64-fold, but elapsed benefits are mixed; **no default change**. Readback
exceeds publication in every trial.4MiB buffers add up to16MiB for4 writers plus
copies, with the same canonical bytes/checks. Profiling/logging/generation/hash
costs are included; two small cached samples do not establish sustained bandwidth.
Persistence sampled group RSS41.137MiB; final retained payload residency96MiB;
concurrent RSS+retained-cache proxy109.609MiB (partial accounting). Persistence
max sampled cgroup charge362.695MiB; whole job cgroup high-water718.566MiB, including
compilation. These are distinct measures. Retained cache111.946MiB, outside Git.

Earlier two-rank and persistence gates pass. The four-rank gate below failed;
transfer diagnosis now blocks scalable ownership/full generator/Newton/transform
and rank-owned publication integration. Investigate coalesced verification reads without removing
checks; larger buffer benefit remains a candidate. Fulls18 runtime/capacity and
multi-node I/O remain unknown, with separate admission required for larger trials.
Fulls17 CPU/GPU results and fulls18-unrun table cells remain unchanged; CPU builds
and faster resident defaults remain unchanged.

The bounded [rank-owned GPU preprocessing tree](../experiments/ucx-cache-gpu-tree/report.md#review-of-78261)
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
support are unchanged. [Original failed gate](../experiments/root-merge-tree/report.md)
and [partial logging-failed retry](../experiments/ucx-cache-gpu-tree/report.md#review-of-78249)
remain preserved in the evidence.

Latest bounded HPC GPU-tree measurements (job78261; same allocation/build, explicit
UCX cache control; resources and exclusions above):

| Round | Mode | Median pipeline, largest partial fixture | Normal process peak RSS/rank |
|---|---|---:|---:|
| staged-a | Staged | 1.247468 s | 412.055 MiB |
| direct-a | Direct | 1.153021 s | 411.613 MiB |
| direct-b | Direct | 1.246852 s | 410.836 MiB |
| staged-b | Staged | 1.155454 s | 412.703 MiB |

These rows do not fill any full s=18 preprocessing/encoding result cell.

The first collective-FFT data-movement component,
[rank-sharded transpose](../experiments/distributed-transpose/report.md#review-of-78279),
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
At a full2^36-element grid /16 ranks /64-bit slots, this reference would retain
64 GiB/rank (1 TiB aggregate) for two host shards alone; it is not the selected
production route or a replacement for the GPU capacity models above.


## Measurement boundaries for batch entries

§ [Completed22-case HPC batch](../experiments/encoding-table/report.md#completed-all-case-review-scaling-073)
uses32 allocated CPU cores and retained preprocessing, with original native
worker settings captured in the run logs. The jobs are profiled, at different
revisions/nodes from older baselines; these rows are not controlled speedups.
One encoding sample at s16, two at smaller sizes. New memory entries are sampled
**whole-workflow** process RSS (including verification/readback), not isolated
encoding peaks. File residency is additional and can overlap RSS; it is not an
exact physical-RAM sum. All22 cases complete on the HPC system under their
recorded budgets. These batch measurements stop at s16; the separate s17
resident CPU pass and successful GPU retry are recorded in the current tables.


Historical intermediate plans and calibration tables are preserved in the
[scaling history](encoding-history.md). They do not override current result cells.

The [persistent GPU vector-stage adapter](../experiments/gpu-vector-stage/report.md)
now separates global transform coordinates from bounded local GPU storage and
reuses the existing arithmetic. **78293 independently passes48 normal and42 split-sanitized GPU cases** with
zero CUDA errors/leaks. Raw controller failed on a summary-stream check, now fixed;
component results were verified without rerunning GPU work. Normal suites took
31.210 seconds; sanitizer287.750 seconds; host peak RSS131.109 MiB normal /
167.059 MiB sanitized per process, owned GPU memory4.569 MiB/card. Full-size distributed FFT and full s18 preprocessing remain unvalidated.

The [GPU vector/transpose composition](../experiments/distributed-gpu-vectors/report.md) is implemented with
bounded local tiles and independent ownership/order tests. **78302 passed**:
24 normal /24 sanitized rank/pass results and480 transfer-proof endpoints,
2.722s normal /3.826s sanitizer,372.113 MiB normal /412.508 MiB sanitized host RSS
per process and1.571 MiB owned GPU/card on two HPC H200 nodes. The control layout
adds transfers and is not selected for full-size preprocessing or changed defaults.

The [Taylor-complete distributed FFT gate](../experiments/distributed-gpu-fft/report.md) is now implemented, with
independent CPU/scalar and CUDA checks; **78307 passed** all small forward/inverse
results and transfer checks. Host-shard products **passed78321**; bounded resident
FFT **passed78396** and resident products **passed78399**. GPU-resident large
products, s18 arithmetic and preprocessing integration remain pending.

The [integrated pilot](../experiments/distributed-preprocessing-pilot/report.md)
reuses the validated kernels instead of adding another isolated component series.
CPU/native checks and both integrated GPU arms passed78898. Discovery
and final artifact assembly still use the coordinator, and two ranks exercise
one root merge. Its prefix reload does not establish fresh-process/node recovery.

Integrated78898: HPC gnode14/gnode15,2H200/4CPU/8GiB RAM, controller **2 min9.545 s**.
Normal peak RSS **372.371 MiB/process**, smallest sanitizer **414.961 MiB/process**;
post-call executor owned GPU **0.075245 MiB/card**, excluding context and earlier
engine peaks; retained cache **14.700 MiB**. Complete measured s4/s6 cases
**2.112602/0.426373 seconds**, including reference/checkpoint/publication work and
cold/warm setup effects, not unprofiled scaling estimates. Both canonical artifact
hashes match independent native preprocessing; all prefix/route checks passed.

[Partitioned discovery integration](../experiments/distributed-discovery-pilot/report.md)
**passed78909** in the same-budget assembled gate. It retains local monomial
lists, grids and union bits, and routes closed orbits directly; only bounded
sampling traffic and a diagnostic support archive use the coordinator. This does not admit s18 parameters or fullsize workloads.

78909 verified partitioned discovery through the complete genuine pipeline: exact
entropy/sample counts, root routing, prefix checks and retained canonical hashes;
small sanitizer clean. HPC gnode15/gnode16,2H200/4CPU/8GiB RAM, controller
**2 min21.458 s**. Normal peak RSS **374.676 MiB/process**, sanitized **410.871
MiB/process**; observed post-call discovery/final-executor owned GPU **0.075245
MiB/card**, excluding context/transients/factor peaks. Retained cache **14.764 MiB**.
Case times s4/s6 **1.156618/0.502099 seconds** include diagnostics and setup; no
repeatable speedup inferred. [Fresh-process restart/publication gate](../experiments/distributed-restart-pilot/report.md)
**passed78915** for the same cases: fresh MPI processes skipped discovery/roots,
resumed prefix8 and wrote identical canonical code/generator files. Controller
**2 min2.635 seconds**; peak process RSS **373.039 MiB cold /372.965 MiB resume**;
observed post-call owned GPU **0.075245 MiB/card**, excluding context/transients
and factor peaks. HPC gnode14/gnode15,2H200/4CPU/8GiB requested RAM. Cold/resume
case times s4 **1.928594/1.403786 seconds**, s6 **0.539676/0.486390 seconds** include
diagnostics/setup/persistence; no stable speedup inferred. Cache **15.216 MiB**.
Fullsize/node-failure recovery and removal of coordinator diagnostic arrays remain.


### Canonical s18 field admission (SCALING-165)

[Bounded gate passed78917](../experiments/s18-field-admission/report.md) reuses the
maintained resident FFT/product and transport schedules at s18, with36-bit
extension values in8-byte slots and18-bit base coefficients in4-byte slots.
Host/native metadata and support codecs now admit s18, retaining all full-domain
allocation checks. Existing CPU lookup defaults remain limited through s17;
explicit GPU server tables add less than3 MiB/set on host/device, versus less
than1.5 MiB at s17. No lower-memory/slower mode is selected. GPU validation passed; fulls18 preprocessing and encoding cells remain unrun. The normal case
uses32/4096 values; sanitizer uses32 only. These are component sizes, not genuine
s18 code lengths (2^36). Existing two-node resource admission is unchanged.


78917: HPC gnode14/gnode15,2H200/4CPU/8GiB requested RAM; controller **2 min25.876
seconds**. All16 normal and8 small sanitized outputs passed; zero CUDA errors/
leaks in four sanitized processes. Normal FFT/product host peak RSS **378.676 /
376.270 MiB per process**, small sanitized **414.059 /411.086 MiB**. Maximum
reported owned GPU **3.118 MiB/card**, excluding context/driver/transients; cache
**16.478 MiB**. At4096 values, one-sample profiled forward/inverse **38.957/36.906
ms**, product shapes **95.070/93.402 ms**, with diagnostic boundaries in report.
No fulls18 memory/runtime or stable speedup follows from these bounded samples.

[Next coordinator-memory integration](../experiments/distributed-coordinator-stream/report.md)
streams canonical support and reads retained, verified native reference files
instead of constructing complete reference/support copies on rank0. Original **79202 failed before GPU work**: snapshot omitted the runtime manifest.
Packaging was fixed; **79213 passed cold and fresh-process resume** in the same
two-node envelope, including exact streamed support and canonical outputs.
No CUDA kernel/default change or repeated sanitizer. Native input generation is
separate measured setup, not a production/fullsize reference requirement.


79213 result: HPC gnode09/gnode11,2H200/4CPU/8GiB requested RAM; controller
**2 min15.180 seconds**,cache **15.355 MiB**. Cold/resume peak process RSS
**373.082/371.145 MiB**; observed post-call ownedGPU **0.075245 MiB/card**
(excluding contexts/transients/factor peaks). Complete profiled s4 cases
**1.656894/1.531600 seconds**,s6 **0.511963/0.511681 seconds**. No stable speedup
or fullsize memory/runtime inferred. [Evidence](../experiments/distributed-coordinator-stream/report.md).

[Four-worker gate](../experiments/distributed-four-worker/report.md) **passed79239**:
4 MPI workers share2H200s on2nodes,4CPU cores/8GiB host unchanged. Each worker
owns at most64MiB GPU payload,128MiB/card aggregate. This validates multi-peer correctness; four-worker full root/discovery/persistence integration and
fulls18 remain unvalidated. Existing two-worker/client defaults remain.


79239: HPC gnode08/gnode09,4MPI workers /2H200s /4CPU cores /8GiB requested RAM.
Controller **2 min27.292 seconds**,cache **16.531 MiB**,32 normal and16 small
sanitized outputs passed;8 clean CUDA error/leak summaries. Normal peak process
RSS **378.047 MiB**,sanitized **413.871 MiB**;reported ownedGPU **3.095 MiB per
worker**,two workers/card (context/driver/transients additional). No fullsize
runtime/peak memory or four-GPU speedup follows. [Evidence](../experiments/distributed-four-worker/report.md).

### Remaining work before full s18 preprocessing (SCALING-169)

| Work | Remaining boundary |
|---|---|
| Multi-level rank-owned root reduction | Hierarchical stage plan,sharded routing and subgroup GPU composition passed79376 for synthetic s18 supports16/4092; genuine discovery-to-tree integration passed79541. The product/FFT backend already passes four-worker tests. |
| Full pipeline at the intended topology | Four-worker discovery/hierarchy passed79541. Complete genuine s4/s6 four-worker cold/restart passed79983,including roots/Newton/identity/spectrum/streamed output and coordinated commits. Fullsize diagnostic-free ownership and wide full-domain execution remain; s18 evidence is component-only. |
| Restart and final artifacts at that topology | Four-worker coordinated commits,fresh-process prefix8 resume and canonical publication passed79983. Representative larger interruption/relaunch and final topology validation remain;no node-loss claim. |
| Representative scaling and full-run admission | Validate one assembled smaller case,then meaningful larger workloads with host/device peaks,communication,I/O and progress logging. Use results to choose GPU/node count,storage,deadline and headroom;obtain full-run resource agreement,then launch fulls18. |

The exact s18 dimension is already measured;the arithmetic and reciprocal/identity
algorithms exist. Current work is connecting their distributed ownership and
validating complete-scale resource behavior. Historical16H200/four-node capacity
projections are not a finalized implementation,measured runtime or an admitted
full-run budget. Fulls18 preprocessing and encoding table cells remain unrun.


### Hierarchical root integration passed (SCALING-170)

[Prototype and trade-offs](../experiments/distributed-root-hierarchy/report.md):
concurrent2-worker sibling products feed a4-worker final merge via bounded shard
redistribution. Explicit MPI group handles share existing codecs/proofs and close
before parent reuse. CPU/race/native shape checks and integrated GPU execution
**passed79376**. Normal synthetic s18 cases16/4092 roots include unequal4096/2048 child
transform domains;small16-root memcheck covers the new layout. Same4workers/
2H200/2nodes/4CPU/8GiB request,64MiBowned/worker,128MiB/card aggregate.
Controller runtime **2 min20.307 seconds**;normal arm **6.189 seconds**;peak logged
RSS **386.105 MiB/worker normal /415.605 MiB/worker sanitized**;maximum reported
owned GPU memory **3.118 MiB/worker**,excluding context/driver/transients. These are
bounded diagnostic measurements;no production default or
fullsize capacity/runtime claim changes. Fulls18 preprocessing/encoding remain unrun.


### Genuine discovery-to-hierarchy integration (SCALING-171)

[Current integration](../experiments/distributed-discovery-hierarchy/report.md)
shares phase-bound integer count exchange,partitioned discovery and orbit routing
across2/4 workers,and feeds locally discovered roots into the same subgroup tree.
Allocation79541 passed genuine s4/s6 sampling/support and every
inter-level polynomial against native references;
complete four-worker Newton/restart/publication now passes79983;fullsize behavior remains unvalidated.
No fulls18 preprocessing/encoding table cell is promoted by these component tests.


Genuine four-worker discovery/root integration **passed79541**,genuine-01,
implementationb94139c after committed-source preflight17bf5e5.
[Receipt and resources](../experiments/distributed-discovery-hierarchy/submission.json).
GPU component results passed;fulls18 and four-worker complete generator/restart remain unrun.


### Four-worker complete pipeline prepared (SCALING-172)

79541 passed on two HPC H200s/two nodes/four CPU cores/8GiB requested RAM:
controller **2 min14.604 seconds**,normal composed arm **6.421 seconds**,maximum
logged RSS **377.020 MiB/worker**;ownedGPU discovery **0.064 MiB/worker**,root
products **0.048 MiB/worker**,excluding context/driver/transients;cache **14.718 MiB**.
These are small s4/s6 correctness measurements,not fulls18 capacity/runtime.

[Next complete pilot](../experiments/distributed-pipeline-four/report.md) reuses that
hierarchy and the existing reciprocal/identity/spectrum/streamed publication,with
rank-bound committed prefixes and a fresh MPI-process prefix8 restart. Shared
control gathering/reviewers preserve the two-worker path;bounded native support
replication is diagnostic only. Same allocation/caps;small complete four-worker GPU validation passed79983.
Then validate fullsize ownership/wide-slot execution and representative scaling
before final topology,headroom and full-run budget admission. Fulls18 table cells
remain unrun;the pending small complete pilot does not establish fulls18 readiness.


Complete four-worker cold/restart validation submitted as **79983**,pipeline-01,
implementatione48a26e after committed-source/native-input preflightbbc1f91.
[Receipt and resources](../experiments/distributed-pipeline-four/submission.json).
Same2HPCnodes/2H200/4CPU/8GiB request and existing caps;GPU results passed79983.
Fulls18 remains unrun;this is a genuine s4/s6 topology/correctness allocation.


### Complete four-worker pass;wide adapters next (SCALING-173)

[79983 passed](../experiments/distributed-pipeline-four/report.md),including cold
execution and fresh-process prefix8 resume. HPC:two H200s/two nodes,four CPU cores,
8GiB requested host RAM,four workers. Controller **2 min11.447 seconds**;cold
launcher arm **7.603 seconds**,resume **4.945 seconds**. Maximum pipeline-row RSS
**376.535 MiB cold /377.840 MiB resume per worker**;reported owned GPU **0.064
MiB/worker**,context/driver/transients additional;cache **15.541 MiB**. All completed
prefixes,full identity,spectrum,communication proofs and native canonical/generator
bytes passed;806 source/56 evidence/387 cache digests reconcile. Fulls18 cells remain unrun.

[Wide adapter validation](../experiments/distributed-pipeline-wide/report.md) keeps
one generic pipeline,32-bit base coefficients and size-dependent extension spectra.
It combines genuine four-worker cold/restart with bounded canonical field18
reciprocal/product/spectrum and explicit high-bit8-byte publication. These32/4096-point
field components are not the2^36-point s18 code grid or a fulls18 artifact. Same
allocation/caps;bounded wide adapter GPU validation passed80962. Scalable diagnostic-free ownership,full wide-domain
workflow,representative scaling/restart and separate full-run admission remain.


Wide adapter combined validation submitted as **80962**,wide-01,implementationee36990,
after committed-source/native-input preflight31c360d.
[Receipt and resources](../experiments/distributed-pipeline-wide/submission.json).
Same2HPCnodes/2H200/4CPU/8GiB request and existing caps;GPU validation passed80962.
Genuine complete cold/restart is s4/s6;field18 tail is bounded32/4096 points.
Fulls18 preprocessing remains unrun.


### Wide adapters passed;owned root execution (SCALING-174)

[80962 passed](../experiments/distributed-pipeline-wide/report.md):811 source/74
evidence/473 cache seals;36 commands. Controller **2min27.889 seconds**;cold
**6.097 seconds**,resume **4.585 seconds**,wide **6.090 seconds**. HPC:two H200s /
two nodes /four CPU cores /8GiB requested RAM,four workers. Maximum measurement-row
RSS **378.285/377.750/379.883MiB per worker** for cold/resume/wide;owned GPU
**0.064MiB/worker narrow /3.125MiB/worker wide**,context/driver/transients additional;
cache **16.001MiB**. All genuine prefixes/canonical bytes and bounded field18
scalar/native/64-bit stream checks passed. Fulls18 cells remain unrun.

[Owned-root integration](../experiments/distributed-owned-roots/report.md) shares
the generic pipeline executor and existing router/product/tree without loading
complete diagnostic support/native root arrays in genuine workers. Independent
native leaf/stage/final files remain controller validation,with complete checksum
provenance. Explicit experimental owned mode retains the diagnostic default;
owned-root GPU validation passed81079 at both field widths. Same admitted resources/caps.
Then finish scalable complete discovery/working-set/full wide-domain workflow,
representative scaling/restart and separate fulls18 admission. No fullsize runtime
or capacity claim follows from the small component pass.


Owned-root combined validation submitted as **81079**,owned-01,implementation638a273,
after committed-source/native-input preflight84fe1a7.
[Receipt and resources](../experiments/distributed-owned-roots/submission.json).
Same2HPCnodes/2H200/4CPU/8GiB request and existing caps;GPU validation passed81079.
Genuine cold/restart remains s4/s6;field18 root/tail cases are bounded components.
Fulls18 preprocessing remains unrun.


### Owned roots passed;restart storage (SCALING-175)

[81079 passed](../experiments/distributed-owned-roots/report.md):818 source/92
evidence/538 cache seals and42 commands. Controller **2min30.945 seconds**;cold
**6.301 seconds**,resume **5.052 seconds**,wide tail **6.355 seconds**,owned-wide
roots **3.766 seconds**. HPC:two nodes/two H200s/four CPU cores/8GiB requested RAM,
four workers. Maximum measurement-row RSS per worker:**376.793/376.992/379.969/
379.785MiB** by arm;owned GPU **0.064MiB narrow /3.125MiB wide tail /3.149MiB
owned-wide per worker**,context/driver/transients additional;cache **16.211MiB**.
All native leaves/stages/final outputs and complete narrow cold/restart artifacts
matched. Small owned-root correctness passes;fulls18 cells remain unrun.

The [next optional compact prefix layout](../experiments/distributed-prefix-checkpoints/report.md)
omits only verified disk padding and restores an admitted resident shard through
bounded I/O. Legacy padded data/default remain. CPU checking and large-file small-read
throughput are unmeasured;do not assume a cost-free runtime optimization. GPU arrays
and packed database encoding are unchanged. GPU cold/restart validation pending.

#### Restart payload projections

For the distributed pilot,assuming N=2^(2s),0<K<N/2 and retaining every completed
root/Newton prefix once,padded bytes are4N(2s+1);compact bytes are4(2N−1).
This is restart payload only,excluding metadata,code/support/generator/spectrum,
debug snapshots,profiles and temporary storage. It is not the historical s17
runner's storage inventory or full-run admission;K=N/2 uses a smaller schedule.

| s | Padded restart payload,projected | Compact restart payload,projected | Validation/admission |
|---|---|---|---|
| 16 | 528GiB | approximately32GiB | Not run with this distributed format;storage admission required |
| 17 | 2.1875TiB | approximately128GiB | Not run with this distributed format;storage admission required |
| 18 | 9.25TiB | approximately512GiB | Not run;full workflow and storage admission remain |
| 19 | 39TiB | approximately2TiB | Exploratory,not run/admitted |
| 20 | 164TiB | approximately8TiB | Exploratory,not run/admitted |

Shared retained bytes are independent of GPU count. Physical filesystem capacity
and agreed full-run budgets must cover all artifacts,not just these payloads.
Larger runtime/I/O/restart measurements and fulls18 resource/headroom/deadline
agreement remain required.


Compact checkpoint validation **passed81190**,prefix-01,implementation3dd1845,
producing revisione9d019a.
[Receipt and resources](../experiments/distributed-prefix-checkpoints/submission.json).
Same2HPCnodes/2H200/4CPU/8GiB request and existing caps. Exact small checkpoint
bytes and full cold/restart correctness passed;fullsize throughput remains unknown.
Legacy padded defaults remain. Fulls18 preprocessing remains unrun.


### Compact checkpoint measurements81190

Two HPC nodes/two H200s/four workers/four CPU cores/8 GiB requested host RAM.
All four arms passed independent native/artifact/MPI review in **2 min 49.562 s**
controller time. Genuine s4 cold checkpoint payload was **2,044 bytes versus
9,216 padded bytes**;s6 was **32,764 versus212,992 bytes**. Fresh-process prefix8
restart retained **2,020/32,740 bytes** for s4/s6 versus **7,168/180,224 padded bytes**,
with identical canonical results. This measures restart payload only.
Peak per-worker RSS stayed below **381 MiB**;owned GPU memory below **3.15 MiB/worker**
(context/driver additional). Padded default remains;fullsize compact runtime/total
cache feasibility remain unknown. The next gate is a larger genuine complete
workload within admitted resources,then fullsize working-set/ownership admission.
[Exact timings, resources and evidence](../experiments/distributed-prefix-checkpoints/report.md#verified-compact-restart-checkpoints-job81190-scaling-176).


Larger genuine s8/curve5 validation **81286** passed,implementation7395079,
readiness50f4867. N65,536/K7,381;complete cold and fresh-process prefix8 restart,
owned roots and explicit compact checkpoints. Same2HPCnodes/2H200/4CPU/8GiB
requested host RAM,existing caps. Measured controller2min22.513s;see outcome below.
[Runner,exact preflight,resources and limits](../experiments/distributed-pipeline-scaling/report.md).
Fulls18 remains unrun/unadmitted;no resident default or memory–time policy change.


### Larger genuine distributed workload81286

| Genuine case | Preprocessing cold arm | Fresh-process prefix8 restart | Measured memory | Feasibility/status |
|---|---|---|---|---|
| s=8,curve degree5,N65,536,K7,381 | **Passed;runtime11.146650 seconds** | **Passed;runtime8.002511 seconds**,identical outputs | Peak RSS **376.051/379.316 MiB per worker** cold/restart;owned GPU **0.244 MiB per worker** (driver/context additional) | Measured on **two HPC nodes/two H200s/four workers/four CPU cores/8 GiB total requested host RAM**;fits existing admitted caps |

Controller runtime2min22.513s includes builds,native setup,profiles and review.
Cache33.965MiB;cold checkpoint524284bytes versus4456448padded bytes. Complete
discovery,owned root hierarchy,Newton/full identity,spectrum,canonical publication
and fresh restart passed exact independent references. This is a genuine smaller
code,not fulls18 or an s18 cost estimate. [Full evidence](../experiments/distributed-pipeline-scaling/report.md#verified-larger-workload81286).

Next explicit memory option:stream resident GPU spectrum tiles through the same
canonical publisher,avoiding8N/r host bytes for wide fields (s18:512GiB aggregate,
32GiB/worker at16workers),with no additional transforms or output/transfer bytes
intended. GPU workspace unchanged;fullsize latency unknown,so resident remains
default. Sixteen workers are a capacity example,not implementation support or
resource admission.


### Optional GPU spectrum source: host allocation projection

[Prepared implementation and resource plan](../experiments/distributed-spectrum-publication/report.md)
replace the actual host spectrum shard with4096-word source tiles;GPU workspace
and output/transfer bytes are unchanged in the genuine path. GPU validation is
passed **81365**;resident remains default and fullsize latency is unknown.

| s | Host spectrum allocation avoided (aggregate) | Per worker with16 workers | Status/feasibility |
|---|---|---|---|
| 16 | 16 GiB | 1 GiB | Projection for s16;bounded s8/field18 source passed81365 |
| 17 | 128 GiB | 8 GiB | Projection;existing full resident s17 results remain authoritative |
| 18 | 512 GiB | 32 GiB | Projection;full workflow feasibility/admission remain unresolved |
| 19 | 2 TiB | 128 GiB | Exploratory projection;full workflow unrun |
| 20 | 8 TiB | 512 GiB | Exploratory projection;full workflow unrun |

These are isolated allocations,not total RSS/device/storage savings or16-worker
support/admission. Other host arrays,root ownership imbalance and fullsize logs/
checkpoint/artifact paths still require review. Wide validation retains small
native oracle arrays explicitly and separately tests high-bit GPU reads.


GPU spectrum-source validation **81365** passed,source-01,implementation
f6353af/matched baseline98fce69/readinessf1dcb47. Source genuine s8 cold/restart,
matched resident-default cold,and bounded canonical field18 GPU source/high-bit
checks. Same **two HPC nodes/two H200s/four CPU cores/8 GiB requested host RAM**,
existing guards/caps. Measured168.928s controller;see measured outcome below.
[Exact scope,source/native preflight and trade-offs](../experiments/distributed-spectrum-publication/report.md).
No fulls18 run or new topology admission;resident default retained.


### Spectrum source/resident measurements81365

| Genuine s8/curve5 mode | Status and runtime | Memory evidence | HPC resources |
|---|---|---|---|
| GPU source cold | Passed;10.713813 seconds | RSS379.027 MiB/worker;actual spectrum0resident words plus4096-word source tile | Two nodes/two H200s/four workers/four CPU cores/8 GiB requested host RAM |
| GPU source fresh-prefix8 restart | Passed;7.749624 seconds | RSS379.039 MiB/worker;same bounded source allocation | Same allocation |
| GPU resident cold | Passed;10.346982 seconds | RSS379.180 MiB/worker;16,384resident actual spectrum words | Same allocation |

All canonical outputs match;each source downloads exactly16,384words/worker once.
Owned GPU0.244MiB/worker in genuine arms;context/driver additional. Source cold was
3.545%slower in this one fixed-order sample;not a fullsize runtime projection.
Bounded field18 source/high-bit checks also pass (5.793278s,RSS380.199MiB/worker,
owned GPU3.125MiB/worker). Total controller2min48.928s;cache37.413MiB.
[Exact evidence/limits](../experiments/distributed-spectrum-publication/report.md#verified-result81365).
Resident remains default;source remains explicit. Fulls18 is unrun. Next target
the full host discovery-result copy;phase-specific spectrum/discovery allocation
savings must not be summed as a simultaneous total-RSS saving.


### Optional discovery-result tiles: phase-specific allocation projection

[Prepared shared implementation/resource plan](../experiments/distributed-discovery-results/report.md)
consumes each GPU discovery result once into the existing local union bitmap.
Resident remains default;bounded validation passed **81454**,and fullsize latency remains unknown.

| s | Avoided discovery-result host allocation (aggregate) | Per worker with16 workers | Full-workflow status |
|---|---|---|---|
| 16 | 16 GiB per sample | 1 GiB | Allocation projection for new optional mode |
| 17 | 128 GiB per sample | 8 GiB | Projection;existing full resident results remain authoritative |
| 18 | 512 GiB per sample | 32 GiB | Projection;full workflow ownership/admission unresolved |
| 19 | 2 TiB per sample | 128 GiB | Exploratory,full workflow unrun |
| 20 | 8 TiB per sample | 512 GiB | Exploratory,full workflow unrun |

A≤4096-word source tile replaces that array;GPU workspace,base grid,monomial list,
bitmap,support and root arrays remain. These savings occur in a different phase
from spectrum output and must not be summed as total peak-RSS evidence. Sixteen
workers are illustrative,not a supported/admitted topology. Same two-node/two-H200
validation caps;fulls18 remains unrun.


Discovery-result tile validation **81454** passed,results-01,implementation
1d8e000/readiness77b9c8a. Genuine s8/curve5 cold/fresh-prefix8 restart and matched
resident-discovery cold,holding streamed spectrum output constant. Same **two HPC
nodes/two H200s/four CPU cores/8 GiB total requested host RAM** and prior caps;
measured2min50.037s controller;see outcome below.
[Source/native preflight,scope and trade-offs](../experiments/distributed-discovery-results/report.md).
Fulls18 remains unrun/unadmitted;no resident default or resource increase.


### Discovery-result measurements81454

| Genuine s8/curve5 mode | Status/runtime | Host memory and ownership | HPC allocation |
|---|---|---|---|
| Tiled discovery cold | Passed;11.256600 seconds | Peak RSS377.820 MiB/worker;0resident result words plus4096-word tile | Two nodes/two H200s/four workers/four CPU cores/8 GiB total requested host RAM |
| Fresh-process prefix8 restart | Passed;7.952252 seconds | Peak RSS378.926 MiB/worker;no discovery repeated | Same allocation |
| Resident discovery cold | Passed;10.994534 seconds | Peak RSS377.977 MiB/worker;16,384resident result words | Same allocation |

Both cold arms use streamed spectrum output and match all native/canonical/
restart checks. Each sample reads16,384words/worker once;two samples. Owned GPU
0.244MiB/worker,driver/context additional;controller2min50.037s;cache37.154MiB.
Tile mode was2.384%slower in one fixed-order matched sample,not a fullsize cost
estimate. [Exact evidence](../experiments/distributed-discovery-results/report.md#verified-result81454).
Resident remains default. Next audit remaining fullsize arrays/ownership and
prototype explicit Newton root-prefix input views;fulls18 remains unrun.


### Source-based fullsize audit and Newton prefix views

[Reproducible audit](../experiments/distributed-fullsize-audit/report.md) separates
array payloads,host inventories/GC uncertainty,root-domain imbalance,persistence
and current implementation limits. [Explicit prefix input prototype](../experiments/distributed-prefix-inputs/report.md)
avoids Newton's whole root clone/mask and uploads only selected coefficients,
using the same zero-reset GPU product. Dense remains default;bounded validation passed **81729**.

| s | Three-array GPU payload at16 cards | Payload-only minimum power-of-two cards at112 GiB/card | Root clone avoided per worker/step at16 workers | Full distributed feasibility |
|---|---|---|---|---|
| 16 | 3 GiB/card | 1 | 1 GiB | Projection;new distributed fullsize path unrun |
| 17 | 24 GiB/card | 4 | 4 GiB | New distributed path unrun;historical full resident results passed |
| 18 | 96 GiB/card | 16 | 16 GiB | Payload may fit;complete ownership/production/admission unresolved |
| 19 | 384 GiB/card | 64 | 64 GiB | Exploratory;current CUDA/Taylor limits stop this configuration |
| 20 | 1.5 TiB/card | 256 | 256 GiB | Hypothetical hardware,availability unverified;also beyond current64-rank bound |

Device tables/windows/context and host/native/GC memory are additional;these are
not run resources or full-feasibility claims. Prefix s18 Newton input uploads
project36 TiB→1,394.893 GiB,without reducing FFT/network work. Fullsize latency is
unknown. Current diagnostic serialization can create full temporary buffers;
P/G/identity plus spectrum debug files add1.25 TiB at s18. Current transpose proof
logging alone would emit440,401,920rows/worker. Native-reference/four-worker/pilot
limits,production persistence and local root counts remain separate gates.


Newton prefix-input validation **81729** passed,prefix-01,implementation
2f63e9d/readiness75524c2. Genuine s8/curve5 prefix cold/fresh restart,matched dense
input,and bounded field18 prefix/native/source checks. Other memory flags held
constant in matched arms. Same **two HPC nodes/two H200s/four CPU cores/8 GiB
total requested host RAM** and existing caps;estimate3–6min excluding queue.
[Exact preflight,scope and trade-offs](../experiments/distributed-prefix-inputs/report.md).
Dense default retained. Fulls18 remains unrun/unadmitted.


### Newton prefix-input measurements81729

| Genuine s8/curve5 mode | Status/runtime | Allocation/transfer evidence | HPC resources |
|---|---|---|---|
| Prefix input cold | Passed;11.328589 seconds |0root clone words;161,392Newton input upload words aggregate;RSS377.789 MiB/worker |Two nodes/two H200s/four workers/four CPU cores/8 GiB requested host RAM |
| Prefix input fresh-prefix8 restart | Passed;8.994542 seconds |0root clone words;161,367upload words;RSS379.551 MiB/worker |Same allocation |
| Dense input cold | Passed;11.652888 seconds |16,384clone words/worker/step;2,097,152upload words aggregate;RSS380.027 MiB/worker |Same allocation |

All native/canonical/restart outputs match. Prefix cold was2.783%faster in one
fixed-order sample,not a fullsize speedup estimate. Owned GPU0.244MiB/worker,
context/driver extra. Bounded field18 prefix/native checks pass6.687571s with
RSS379.930MiB/worker and ownedGPU3.125MiB/worker. Controller3min11.051s;cache37.509MiB.
[Exact evidence](../experiments/distributed-prefix-inputs/report.md#verified-result81729).
Dense remains default. Next bounded proof/native recording must preserve all
runtime verification/resource guards;fulls18 production/admission remain unresolved.


### Bounded proof/native recording — passed81738

[Implementation and paired validation plan](../experiments/distributed-proof-recording/report.md)
retain all runtime descriptor/payload/peer/field/identity checks and per-proof RSS
guards while optionally storing fixed per-kind ordered digest/count/byte summaries.
Full/default behavior remains;trace mode additionally hashes full small baselines.
Native window totals replace optional per-window starts/completions while parent
pass/target progress and errors remain. GPU validation **passed81738**, all six paired arms.

This addresses the audit's recording growth,not GPU payload,fullsize rank support
or production persistence. Summary serialization/hashing overhead and fullsize
latency remain unknown. Six paired cold/restart/field18 arms use existing two-node/
two-H200 caps;no fulls18 or larger allocation is authorized.

### Proof-recording measurements81738

| Arm | Result/runtime | Peak host RSS | Aggregate rank stdout | Proof records checked |
|---|---|---|---|---|
| cold | Passed; 9.496726 seconds | 378.316 MiB/worker | 22.693 MiB | 31,574 |
| resume | Passed; 6.765242 seconds | 378.070 MiB/worker | 12.224 MiB | 17,090 |
| summary-cold | Passed; 9.415148 seconds | 378.484 MiB/worker | 2.792 MiB | 31,574 |
| summary-resume | Passed; 6.813566 seconds | 378.051 MiB/worker | 1.927 MiB | 17,090 |
| wide | Passed; 4.874992 seconds | 379.629 MiB/worker | 25.383 MiB | 40,012 |
| summary-wide | Passed; 4.944900 seconds | 380.543 MiB/worker | 1.061 MiB | 40,012 |

Cold summary replaces 31,574 per-packet rows with 16 summaries; restart replaces
17,090 with 12; wide replaces 40,012 with 12. Ordered digests, counts, semantic byte
lengths, all native Taylor window/coefficient totals and every output comparison
match. Runtime MPI/field/full-identity/canonical checks remained enabled.
Owned GPU peaks are 0.244 MiB/worker for s8 and 3.125 MiB/worker for bounded field18;
CUDA/MPI/context memory is additional. Controller runtime **3 min 19.204 seconds**;
retained cache **40.750 MiB** (exact inventory is sealed in raw results).

One paired cold summary was faster, while restart and wide summary were slower.
These single, fixed-order samples do not establish a runtime benefit or penalty
at full size; trace includes hashing that default full mode omits. Summary remains
explicit. Stdout totals include other unsuppressed stage/plan/metric events; native
stderr also remains, so these are not total retained-storage figures. No full s18
feasibility or runtime follows from this small validation.


[Exact methods/evidence](../experiments/distributed-proof-recording/report.md#verified-result81738). Next: explicit bounded diagnostic serialization, preserving all stored bytes and default behavior.


### Bounded diagnostic serialization — passed81744 partials plus81746

[Implementation/validation plan](../experiments/distributed-diagnostic-writes/report.md):
explicit bounded writes limit extra serialization to 64 KiB instead of a full
snapshot byte buffer. s18/16-worker base snapshot projects 16 GiB saved per writer;
source arrays, retained bytes and GPU workspace remain unchanged. Extra write calls
and full-size throughput/RSS are unmeasured; bulk remains default. CPU allocation
and four-arm cold/restart/bulk/wide validation use existing two-node/two-H200 caps.
No full s18 run or feasibility claim.

Diagnostic validation **81744 failed final controller review** after all GPU commands completed. Bounded cold/restart and matched bulk control independently passed; wide inherited bulk mode and does not validate bounded writes. [Exact failure and partial evidence](../experiments/distributed-diagnostic-writes/report.md#failure81744-and-targeted-correction). No full s18 admission.


| 81744 mode on HPC (two nodes/two H200s/four workers/four cores/8 GiB requested RAM) | Status | Runtime | Peak host RSS |
|---|---|---|---|
| s8 bounded diagnostic cold | Passed independently; overall job failed controller review | 9.135297 seconds | 376.750 MiB/worker |
| s8 bounded prefix8 restart | Passed independently | 6.804956 seconds | 379.473 MiB/worker |
| s8 bulk control | Passed; same canonical output | 9.338670 seconds | 378.961 MiB/worker |
| Bounded field18 workflow, actual bulk writes | Arithmetic passed; intended bounded-write check missing | 4.929941 seconds cumulative | 379.082 MiB/worker |

The failure was an inherited experiment option, corrected with explicit arm settings
and a regression that exercises the suite configuration before GPU work. Preserve
all partial results; retry only bounded wide under unchanged caps. Large-file
throughput/peak-memory savings and full s18 feasibility remain unmeasured.

Targeted bounded-wide retry **81746 passed**: [receipt](../experiments/distributed-diagnostic-writes/submission-wide-02.json). Same two HPC nodes/two H200s/four cores/8 GiB requested RAM and existing caps; only missing wide arm rerun, estimate2–4minutes excluding queue. 81746 passed; original81744 overall status remains failed with partial passes preserved.


### Completed bounded diagnostic composition81746

| Mode on HPC | Result | Runtime | Memory | Saved diagnostic evidence |
|---|---|---|---|---|
| Bounded field18 d5/d12 workflow | Passed81746 | 5.211485 seconds cumulative | Peak RSS379.434 MiB/worker;owned GPU3.125 MiB/worker |72 files/197,888 bytes;exact native/canonical matches |

Two nodes/two H200s/four workers/four CPU cores/8 GiB requested host RAM, unchanged
caps;controller2min5.422s. [Methods/evidence](../experiments/distributed-diagnostic-writes/report.md#verified-result81746).
Combined with81744's separately labeled narrow partial passes, this completes the
planned bounded diagnostic codec validation. Bulk remains default; large-file
latency and peak-RSS savings remain unknown. Full s18 unrun/unadmitted.

### Coordinated restart support binding — passed81750

[Plan](../experiments/distributed-restart-binding/report.md): explicit one full-file
coordinator checksum plus complete per-checkpoint metadata agreement, retaining all
local shard/checksum/field/padding/ownership checks and immutable-cache assumptions.
At illustrative s18/16workers, support verification reads project3.795TiBaggregate
->121.446GiB, adding two small collective rounds. Memory is bounded; no extra stored
support copy or GPU work. Full-size latency remains unmeasured;local remains default.
Three-arm cold/coordinated-restart/local-restart comparison uses existing two-node/
two-H200 caps;this is not fullsize production support or admission.

Coordinated/local restart comparison **81750 passed**: [receipt](../experiments/distributed-restart-binding/submission.json). Three cold/restart/control arms,unchanged two-node/two-H200 allocation;all passed. Local default retained;fulls18 unrun/unadmitted.


### Coordinated restart measurements81750

| Genuine s8/curve5 mode on HPC | Result/runtime | Verification traffic,aggregate | Peak host RSS |
|---|---|---|---|
| Cold | Passed;9.149322 seconds |0 recovery hashes |379.121 MiB/worker |
| Coordinated fresh-prefix8 restart | Passed;6.792011 seconds |1 hash/29,524 bytes;two metadata agreements/worker |379.160 MiB/worker |
| Local fresh-prefix8 restart | Passed;6.661931 seconds |8 hashes/236,192 bytes |377.895 MiB/worker |

Same two nodes/two H200s/four workers/four CPU cores/8 GiB requested host RAM.
Owned GPU0.244 MiB/worker;context/MPI/driver extra. Controller2min39.483s/cache37.252MiB.
[Methods and evidence](../experiments/distributed-restart-binding/report.md#verified-result81750).
One small cached coordinated sample was1.953%slower;local remains default. Logical
hash bytes are not physical disk metrics or full-size latency estimates. Full s18
remains unrun/unadmitted. Runtime rows precede deferred GPU close;launcher timing
includes it.

### Shared MPI/GPU runtime extraction — passed81763

[Plan](../experiments/distributed-runtime/report.md): unchanged validated transport
moves from test-only files into internal MPI runtime,with one error-returning GPU
session shared by narrow/wide workflows. Thin test adapters retain independent
native/canonical/proof observers. Ordinary CPU,CUDA-only,MPI-only and combined
builds stay explicit;no public production CLI/rank expansion/fulls18 claim. Resource
payloads/layouts/defaults unchanged;bounded cold/restart/wide integration uses the
existing two-node/two-H200 budget,not repeated verification-mode timing/sanitizers.

Shared-runtime integration **81763 passed**: [receipt](../experiments/distributed-runtime/submission.json). All three cold/coordinated-restart/wide arms passed under unchanged two-node/two-H200 caps. Internal runtime only;no production/full s18 claim.


### Shared runtime measurements81763

| Mode on HPC | Result/runtime | Peak host RSS | Owned GPU memory |
|---|---|---|---|
| Genuine s8/curve5 cold | Passed;9.105248 seconds |378.125 MiB/worker |0.244 MiB/worker |
| Fresh coordinated prefix8 restart | Passed;6.962673 seconds |379.320 MiB/worker |0.244 MiB/worker |
| Bounded field18 d5/d12 workflow | Passed;4.758988 seconds cumulative |381.219 MiB/worker |3.125 MiB/worker |

Two nodes/two H200s/four MPI workers/four CPU cores/8 GiB requested host RAM;
context/MPI/driver memory additional. Controller2min40.959s;cache34.725MiB.
[Exact methods/evidence](../experiments/distributed-runtime/report.md#verified-result81763).
No fullsize or production-entry claim. Rows precede deferred GPU close;launcher
includes it. Native/proof/canonical/checkpoint/diagnostic checks all passed.

### Shared reciprocal orchestration — passed81777

[Plan](../experiments/distributed-reciprocal/report.md): one backend-independent
error-returning Newton loop for cold/resumed/narrow/wide workflows, retaining the
existing square/product kernels, explicit dense/prefix semantics, counters and
checkpoint/reload sequence. Full code identity scan also moves to runtime; all
native/canonical observers remain independent. No additional intended coefficient
arrays/transforms/I/O or default change;full-size GC/latency/RSS remain unmeasured.
Same-budget cold/restart/dense-preservation/wide validation;not production entry,
larger-rank support or full s18 admission.

Shared reciprocal integration **81777 passed**: [receipt](../experiments/distributed-reciprocal/submission.json). All cold/restart/default-dense-preservation/wide arms passed under unchanged two-node/two-H200 caps. Full s18 remains unrun/unadmitted.


### Reciprocal runtime measurements81777

| Mode on HPC | Result/runtime | Peak host RSS |
|---|---|---|
| s8 prefix cold |Passed;10.020557 seconds |377.828 MiB/worker |
| Coordinated prefix8 restart |Passed;6.759730 seconds |378.211 MiB/worker |
| s8 dense cold control |Passed;9.592736 seconds |379.574 MiB/worker |
| Bounded field18 d5/d12 |Passed;4.999263 seconds cumulative |381.273 MiB/worker |

Two nodes/two H200s/four workers/four cores/8 GiB requested RAM. Owned GPU0.244MiB/
worker narrow,3.125MiB wide;driver/context/MPI extra. Controller3min4.002s/cache37.760MiB.
[Methods/evidence](../experiments/distributed-reciprocal/report.md#verified-result81777).
All native/canonical/proof/checkpoint/counter checks pass. No fullsize speed claim;
default dense preserved. Rows precede deferred GPU close;launcher includes it.

### Root runtime and actual-count admission — passed82085

[Plan](../experiments/distributed-root-runtime/report.md): local root construction
and owned subgroup lifecycle become internal runtime with error returns and optional
diagnostic observer. Actual leaf counts/rounded stage shards must fit explicit
single-shard bounds before GPU work;device allocation/RSS guards remain. This is
not whole-process resource admission or full s18 support. Existing-budget cold/
restart/owned-wide validation;no repeated unchanged dense/wide-tail/sanitizer arms.

Root-runtime integration **82085 passed**: [receipt](../experiments/distributed-root-runtime/submission.json). All cold/restart/owned-wide root arms passed under unchanged two-node/two-H200 caps. Single-shard admission is not whole-process/full s18 feasibility.


### Root runtime measurements82085

| Mode on HPC | Result/runtime | Peak host RSS | Owned GPU |
|---|---|---|---|
| s8 cold |Passed;9.349141 seconds |377.965 MiB/worker |0.244 MiB/worker |
| Coordinated prefix8 restart |Passed;6.174301 seconds |378.742 MiB/worker |0.244 MiB/worker |
| Bounded field18 owned roots |Passed;3.380598 seconds launcher elapsed |379.930 MiB/worker |3.149 MiB/worker |

Two nodes/two H200s/four workers/four cores/8 GiB requested RAM;context/MPI/driver
additional. Controller2min31.543s/cache34.675MiB. [Methods/evidence](../experiments/distributed-root-runtime/report.md#verified-result82085).
Cold/restart rows precede deferred GPU close;owned-root launcher includes cleanup.
Actual leaf/stage/native/proof/canonical/checkpoint checks pass. Post-run analyzer's
scratch-source path corrected with exact producing Git/hash binding;no GPU rerun.
No fullsize/whole-process admission claim.

### Shared discovery session — passed82096

[Plan](../experiments/distributed-discovery-runtime/report.md): reuse internal GPU
session for discovery allocation/transports/progress/error/close in both streamed
and default resident result modes. Sampling/randomness/union/archive order and
transform/proof identities remain;bounded harness still owns orchestration.
Same-budget cold/restart/resident-preservation validation;no new resource or
fulls18 support. Production phase admission/non-oracle entry/publication remain.

Discovery-session integration **82096 passed**: [receipt](../experiments/distributed-discovery-runtime/submission.json). All streamed cold/restart/resident-preservation arms passed under unchanged two-node/two-H200 caps. Full s18 remains unrun/unadmitted.


### Discovery session measurements82096

| Mode on HPC | Result/runtime | Peak host RSS |
|---|---|---|
| Genuine s8 streamed cold |Passed;8.816028 seconds |377.402 MiB/worker |
| Coordinated prefix8 restart |Passed;6.604928 seconds |377.555 MiB/worker |
| Resident-discovery cold control |Passed;9.292102 seconds |379.422 MiB/worker |

Two nodes/two H200s/four workers/four cores/8 GiB requested RAM;owned GPU0.244MiB/
worker,context/MPI/driver extra. Controller2min37.875s/cache37.485MiB.
[Methods/evidence](../experiments/distributed-discovery-runtime/report.md#verified-result82096).
All entropy/sample/support/native/proof/canonical checks passed. Single samples
are not fullsize performance evidence;resident default retained. Rows precede
deferred GPU close;launcher includes it.

### Explicit-policy discovery runtime — passed82097

[Plan](../experiments/distributed-discovery-loop/report.md): sampling/union/root-owner/
archive loop becomes internal error-returning runtime with explicit random reader,
CUDA/result policy and logical host-list limits. Deterministic seed stays in tests;
no native reference enters runtime. No intended extra arrays/FFT/transfers/files.
Single-list limits are not total RSS/admission. Same-budget cold/restart/resident
validation;full production entry/persistence/phase admission remain,fulls18 unrun.

Explicit-policy discovery validation **82097 passed**: [receipt](../experiments/distributed-discovery-loop/submission.json). All streamed cold/restart/resident-preservation arms passed under unchanged two-node/two-H200 caps. Fulls18 unrun/unadmitted.


### Discovery runtime measurements82097

| Mode on HPC | Result/runtime | Peak host RSS |
|---|---|---|
| Genuine s8 streamed cold |Passed;10.271066 seconds |377.656 MiB/worker |
| Coordinated prefix8 restart |Passed;6.841209 seconds |380.207 MiB/worker |
| Resident-discovery cold |Passed;9.283122 seconds |379.730 MiB/worker |

Two nodes/two H200s/four workers/four cores/8 GiB requested RAM;owned GPU0.244MiB/
worker,context/MPI/driver additional. Controller2min52.256s/cache37.534MiB.
[Methods/evidence](../experiments/distributed-discovery-loop/report.md#verified-result82097).
All entropy/native/proof/canonical checks pass;single samples are not fullsize
performance evidence. Rows precede deferred GPU close;launcher includes it.

### Reference-independent runtime workflow — verified execution82099; controller failed

[Plan](../experiments/distributed-workflow/report.md): compose runtime discovery,
local/subgroup roots,reciprocal,full identity,spectrum and canonical writing without
native reference inputs. Explicit caller randomness/resource/output/checkpoint
policy;test observers retain comparison data. Same-budget pilot cold/restart plus
assembled cold validates every output/checkpoint/proof against reviewed native data.
Assembled observer persistence differs from pilot durable manifests;timings are not
a direct speedup comparison. Production restart/atomic publication/command policy,
larger topology and full resource admission remain. Full s18 unrun/unadmitted.

Assembled runtime workflow validation **82099 failed controller review; all executed arms independently verified**: [receipt](../experiments/distributed-workflow/submission.json). Reviewed pilot cold/restart and reference-independent assembled cold all passed corrected independent review under unchanged two-node/two-H200 caps. Full s18 unrun/unadmitted.


### Recovered execution evidence82099

| Mode on HPC | Independent result/runtime | Peak host RSS |
|---|---|---|
| s8 reviewed pilot cold |Passed;8.897056 seconds |380.473 MiB/worker |
| Coordinated prefix8 restart |Passed;6.239122 seconds |378.480 MiB/worker |
| Reference-independent assembled cold |Passed corrected review;8.486219 seconds |378.082 MiB/worker |

Original job/controller status remains **failed**,not relabeled. Controller expected
an in-process reference event absent by design;explicit native metadata now supplies
the independent entropy/count reference without removing any checks. All76saved
comparison files,ordered proof summaries,native roots/identity/final bytes match.
[Exact failure and evidence](../experiments/distributed-workflow/report.md#recovered-validation82099).
Two nodes/two H200s/four workers/four cores/8 GiB requested RAM;owned GPU0.244MiB/
worker,context/MPI/driver extra. Controller151.588s/cache36.123MiB. No GPU rerun needed.
Timing boundaries/persistence differ;no direct speedup/fullsize inference.

### Final publication commit — passed82100

[Plan](../experiments/distributed-publication-commit/report.md): explicit staged
payloads,streaming hashes/exact byte counts,payload sync and last-written synced
manifest bind complete code/generator/raw-support output. No payload reread/copy;
extra SHA CPU and manifest/directory sync latency unmeasured. Direct observer mode
remains. Consumers verify manifest/hash before accepting outputs;no production
restart/authentication claim. Same-budget integration;fulls18 unrun/unadmitted.

Final publication-commit validation **82100 passed** under unchanged caps;
[verified evidence](../experiments/distributed-publication-commit/runs/publication-01/analysis.json).
Controller **2 min38.073 s**; cold **8.907 s**, restart **6.374 s**, committed assembled
**8.510 s**; assembled peak host RSS **378.824 MiB/worker**. All76comparison files,
proof/native checks and three manifest-bound payloads match. Timing boundaries differ;
no direct speedup claim. Fulls18 remains unrun/unadmitted.


### Durable assembled checkpoint integration — passed82101

[Plan/implementation](../experiments/distributed-workflow-checkpoints/report.md):
source-bound coordinated compact root/Newton commits, sealed support alias without
payload copying, fresh-process root/prefix8 file reload. No new GPU/host capacity
claim; extra metadata/control/sync latency unknown. Arithmetic restart integration
and larger parameter/topology/whole-job admission remain. Same HPC allocation:
2nodes/2H200/4cores/8GiB requested host RAM,4workers;limits in the report.

| Validation | Status | Runtime / memory |
|---|---|---|
| Final publication82100 | **Passed** | Controller **2 min38.073 s**; assembled launcher **8.510 s**; peak host RSS **378.824 MiB/worker**; owned GPU **0.244 MiB/worker** (context/driver extra); retained cache **36.220 MiB** |
| Durable assembled prefix commits82101 | **Passed**, including fresh-process file reload | Controller **2 min41.494 s**; assembled launcher **9.893 s**; peak host RSS **380.570 MiB/worker**; owned GPU **0.244 MiB/worker** (driver/context extra) |
| Assembled arithmetic resume82102 | **Passed** | Controller **3 min11.398 s**; restart launcher **8.297 s**; peak host RSS **381.387 MiB/worker**, owned GPU **0.244 MiB/worker** (driver/context extra) |
| Parameterized MPI command82181 | **Passed** | Controller **2 min54.239 s**; command restart **7.896 s**, peak host RSS **376.066 MiB/worker** |
| Host phase inventories /eight-worker82194 | **Passed** | Controller **2 min51.032 s**; cold **15.555 s**, restart **11.050 s**; logged peak RSS **374.309 /374.105 MiB/worker** |
| Discovery/root recovery and s10 representative case82199 | **Passed all four arms** | Controller **6 min34.547 s**; cold **71.482 s**, discovery recovery **70.117 s**, root recovery **49.614 s**, prefix8 recovery **43.343 s**; logged peak host RSS **380.117 /381.652 /382.391 /381.242 MiB/worker**, respectively; HPC2nodes/2H200/8cores/16GiB requested RAM |
| Fullsize root ownership/resource inventory | **Passed82200: retained s17 archive scan** | Scan **2 min23.040 s**; peak host RSS **14.785 MiB**; HPCgnode13/1node/2cores/4GiB requested RAM/noGPU; largest16-worker list **482,718,852 indices (3.597 GiB raw)**; fullsize allocation/runtime unmeasured |
| Full s18 preprocessing | **PASSED85695; completed-discovery recovery** | HPC16H200/8nodes/64cores; allocation80 h41 min43 s; maximum reported RSS129.573 GiB/worker;864 GiB requested RAM/node;112 GiB owned GPU cap/card; [verified result](../experiments/distributed-s18-full-preprocessing/report.md#verified-full-s18-result85695-scaling-203) |

Durable assembled checkpoint validation **82101 passed** under unchanged caps;
[verified evidence](../experiments/distributed-workflow-checkpoints/runs/checkpoints-01/analysis.json).
Controller **2 min41.494 s**; cold **10.400 s**, pilot restart **7.532 s**, assembled
**9.893 s**; assembled peak host RSS **380.570 MiB/worker**. All17commit manifests,
68shards, source binding/alias, native/proof comparisons and fresh-process file
reload pass. Arithmetic restart integration remains next; fulls18 unrun/unadmitted.


### Next: assembled arithmetic resume

[Plan](../experiments/distributed-workflow-resume/report.md): shared cold/restarted
Newton/identity/spectrum/publication, coordinated source verification and no-copy
archive reuse. Same HPC budget2nodes/2H200/4cores/8GiB requested host RAM/4workers;
resource limits and timing boundaries in the report. No fullsize capacity change.
Restarted arithmetic82102 passed; larger topology/complete job admission
remain after this test.

Assembled arithmetic-resume validation **82102 passed**;
[verified evidence](../experiments/distributed-workflow-resume/runs/resume-01/analysis.json).
Controller **3 min11.398 s**, assembled cold **10.691 s** /restart **8.297 s**;
restart peak host RSS **381.387 MiB/worker**, owned GPU about **0.244 MiB/worker**
(context/driver extra). Remaining13steps/proof/native work/checkpoints/final bytes
match the pilot, with one support hash/no-copy archive. Fulls18 unrun/unadmitted.

Parameterized command [implementation/validation plan](../experiments/distributed-command/report.md); storage/shape admission and runtime guards do not establish fullsize host-memory feasibility.

Parameterized command validation **82181 passed**;
[verified evidence](../experiments/distributed-command/runs/command-01/analysis.json).
Controller **2 min54.239 s**, actual command cold **10.261 s** /restart **7.896 s**;
peak host RSS **375.211 /376.066 MiB per worker**, respectively. All arithmetic/
native/checkpoint/final comparisons match the pilot. Fulls18 unrun/unadmitted.


### Host phase inventory and next worker count

[Source-derived model and test budget](../experiments/distributed-host-admission/report.md).
Actual list capacities/root counts/rounded group domains determine named phase
bytes; command also requires caller `host_reserve_bytes` for unmodeled native/
runtime/GC/retained state. This is not measured fullsize peak RSS. At s18/16workers,
prefix Newton includes64GiB/worker base arrays (four arrays including product
output), dense80GiB, plus scratch/reserve. Earlier48GiB is input arrays only.
No new numerical allocation or memory–time policy change.

Eight-worker/two-H200 cold/restart is prepared, requesting8cores/16GiBhost RAM
versus current4cores/8GiB; resource agreement granted;82194passed. This tests worker
ownership/deeper root groups, not eight-GPU throughput. Fullsize host reserve,
node/GPU packing and complete s18 resources remain unvalidated/unadmitted.

Eight-worker validation **82194 passed**;
[verified evidence](../experiments/distributed-host-admission/runs/host-01/analysis.json).
Controller **2 min51.032 s**, cold **15.555 s** /restart **11.050 s**;
logged peak host RSS **374.309 /374.105 MiB per worker**. Largest named phase
**0.538 MiB**, separate from768MiB declared reserve. All native/logical outputs and
host/source/checkpoint checks pass. Fulls18 unrun/unadmitted.


### Larger representative case and earlier recovery boundary

[Plan/implementation](../experiments/distributed-discovery-restart/report.md):
actual s10,m2,t5,N1048576,K146641 on8workers/2H200, with completed discovery,
root-only and prefix8 recovery under the same8core/16GiB budgets. Reference is
retained verified native72839; no fullsize result inferred. Summary logs are an
explicit job option, preserving runtime checks/native-work/full artifact equality
but omitting independent full raw-proof replay for this larger shape. Recovery
from unfinished discovery/subtrees and fullsize reserve/node/storage/time admission
remain. No fulls18 job has been run or admitted.

Representative s10 recovery **82199 passed**: [verified evidence and timing boundaries](../experiments/distributed-discovery-restart/report.md#verified-outcome82199). This establishes completed-stage recovery at s10; fulls18 feasibility/runtime remain unmeasured.

### Full s18 trial prepared after ownership audit82200

[Verified scan](../experiments/distributed-fullsize-plan/report.md#verified-outcome82200):
all retained s17 support hashes/counts passed;16-worker maximum is1.992 times
uniform. Fulls18 distribution is a projection, not measured. The
[prepared full trial](../experiments/distributed-s18-full-preprocessing/report.md)
allows more than twice the projected maximum root list, uses16H200s across8nodes,
400GiB RSS guard/worker and192GiB native/runtime/GC allowance/worker. Host peak and
full runtime remain unknown. Eight-node packing adds unmeasured communication
cost; no slower memory mode is silently substituted to pack four workers/node.
Resident host spectrum remains selected because it fits; streamed discovery is
explicit because the conservative resident archive inventory does not fit.
2TiB logical outputs /2.25TiB total retained /8GiB scratch,94h worker/99h controller/
100h scheduler are proposed limits, not measured costs or existing approvals.
Same-allocation genuine s8/native-hash preflight precedes full arrays. Independent
final payload hash readback is included. **Resources approved2026-12-01;84718 failed before GPU discovery, 84805 interrupted by node failure; recovery85695 subsequently passed. See the December5 completion checkpoint below.**

### Full s18 resource admission2026-12-01

User approved the reviewed budget after live H200 quota increased to2000GPU-hours
with zero reported usage. The100-hour/16-card maximum is1600GPU-hours. All node,
CPU,host/device,storage and deadline ceilings in the full-trial report are
unchanged. No B200 migration. Local configuration/launcher checks and shared
filesystem headroom pass; large allocations and actual topology preflight remain
inside the job. No full-size result is claimed before its evidence is reviewed.

### Full s18 submitted84718 (SCALING-198)

[Receipt and exact resources](../experiments/distributed-s18-full-preprocessing/submission.json).
16H200s/8nodes/64cores,864GiB requested RAM/node;400GiB RSS/worker,112GiB owned
GPU/card.100-hour ceiling costs at most1600GPU-hours against2000remaining at
admission. Same-allocation16-worker s8 preflight precedes full arrays; completed
checkpoints/profiles/logs retained. **Submitted, not a measured pass.** Do not
replace unknown runtime/peak memory with budget limits. Await terminal evidence.

### Verified first full-trial failure84718 (SCALING-199)

[Evidence and correction](../experiments/distributed-s18-full-preprocessing/report.md#verified-partial-outcome84718-and-correction-scaling-199):
959source hashes reconcile; actual16-worker/eight-node s8 preflight passed in
8.218seconds with native canonical equality. Fulls18 completed monomial enumeration,
then crashed because a legacy17-degree lookup constructor returned nil. Large
GPU discovery/root/Newton/publication were not reached. Controller7min50.526s;
failed full launcher6min48.590s; peak logged enumeration RSS39.033GiB/worker.
This is not a full pipeline peak or four-node capacity measurement. All16s18 CPU
profiles are empty after fatal termination; useful s8 profiles are retained.

Server initialization now explicitly admits18-degree tables before enumeration;
CPU/client policy unchanged. Exact helper CPU/race regression and corrected command
build/policy checks pass. Enumeration logs are bounded30-second updates; raw old
logs preserved outsideGit with lossless compressed evidence. Shared Slurm working
directory and source revision are explicit. Retry uses unchanged approved budget;
no fulls18 pass/runtime/peak or denser packing claim.

### Corrected full trial retry84805 submitted

[Receipt](../experiments/distributed-s18-full-preprocessing/submission-full-02.json)
pins70a6530 numerical/build source; same approved8nodes/16H200/64cores and all
host/device/storage/time limits. CPU constructor regression precedes in-allocation
s8/native preflight, then fulls18 cold work. Old failure/caches preserved; no four-node
packing or complete-memory claim. **Results pending, no agent monitoring.**

### Live-run logging correction and safe restart (SCALING-200)

Full-02 remains an incomplete running trial. A user-authorized
[checkpoint restart](../experiments/distributed-s18-full-preprocessing/report.md#bounded-mpi-diagnostics-and-checkpoint-restart-scaling-200)
is armed as step84805.3: roughly62GiB of per-tile native completion logs were observed.
Native logging now keeps only long-call30-second progress/completion; phase/pass
counters, errors and correctness checks stay. Actual s18 source checkpoint is
saved, but the control will preserve root work underway and stop at the next
future root/Newton commit. No live logs or reusable data are deleted.

Tests pass without MPI/GPU initialization. Control uses the existing allocation,
no extra GPUs/nodes; resume uses unchanged resource ceilings and only the original
remaining allocated hours. Full memory/runtime remain unverified; earlier70–95h
estimates include old logging overhead. No denser packing inferred.

SCALING-200 [control step84805.3](../experiments/distributed-s18-full-preprocessing/checkpoint-control.json)
acknowledged and armed for the root commit; no new GPU allocation. Current trial
is still incomplete. On intentional terminal notice verify its saved checkpoint
binding, then resume with reduced diagnostics and remaining original allocated time.

### Node interruption84805 and saved discovery (SCALING-201)

[Verified partial evidence/recovery plan](../experiments/distributed-s18-full-preprocessing/report.md#node-interrupted84805-discovery-recovery-scaling-201).
Original84805 NODE_FAIL after4h34min18s on gnode10 reboot; automatic cold requeue
then failed1s due existing namespace. No planned-stop receipt/root checkpoint.
Discovery is durable (121.446GiB support archive); reuse known_prefix0 and verify
its full checksum before GPU work.14 nonempty profiles preserved, two lost with
node. Maximum logged partial RSS69.856GiB/worker is not a full peak/four-node proof.

Quieter MPI and per-kernel GPU diagnostics preserve errors/work counters/checks.
Native policy tests and CUDA library build pass. Resume full-03 uses same resources,
remaining95h scheduler/94h controller/89h worker, no automatic cold requeue;
excludegnode10 temporarily pending reboot cause. Root partial must be rebuilt.
Old65.234GiB logs retained outsideGit with excerpts/durable references. **Recovery85695 running; no full s18 pass.** See the dated progress snapshot below.

### Discovery recovery85695 submitted

[Exact source/recovery/resource receipt](../experiments/distributed-s18-full-preprocessing/submission-full-03.json).
Pinned5b4a403;known_prefix0 from84805 completed discovery, no root checkpoint.
Same16H200/8nodes/64cores,864GiB host request/node,400GiB RSS/worker,
112GiB ownedGPU/card;89/94/95h worker/controller/scheduler, no automatic requeue,
excludegnode10 temporarily. No sampling replay or memory-saving-mode substitution.
Native archive hash verification and actual-topology s8cold/recovery checks precede
large work. **Results pending; fulls18 preprocessing/encoding still unvalidated.**


### Progress snapshot: 2026-12-04, job 85695

Historical live snapshot; superseded by the completed result below.

At **11:06 CET**, job 85695 was running after **65 h 40 min**, with zero
restarts. The root checkpoint was saved; **29 of 36 generator refinement rounds
were complete**, and round 30 was underway. This is partial progress, not a
completed preprocessing result. The HPC allocation remains 16 H200 GPUs across
8 nodes, 64 CPU cores and 864 GiB requested host RAM per node.

Recent completed rounds took **99–103 minutes** each. Estimated remaining time:
**15–20 hours**, giving a provisional finish on **December 5, 02:00–07:00 CET**.
This allows about 10–12 hours for the remaining generator work plus verification,
spectrum construction, publication and readback. Full-size final I/O remains
unmeasured; the range is a planning estimate, not a bound. Limits are unchanged.

[Reproducible snapshot and method](../experiments/distributed-s18-full-preprocessing/report.md#progress-snapshot-2026-12-04-scaling-202).


### Completed full s18 preprocessing: 2026-12-05

**Passed85695**, with verified identity, 36 generator commits, final canonical
publication and independent full payload SHA readback. The December 4 forecast
of December 5 02:00–07:00 CET was met: the allocation ended at **02:08:25 CET**.
See the [verified report](../experiments/distributed-s18-full-preprocessing/report.md#verified-full-s18-result85695-scaling-203)
for timings, source pin, accounting, profiles, artifact paths and limitations.
Preprocessing required **80 h 41 min 43 s on 16 H200s / 8 HPC nodes**,
**129.573 GiB maximum reported worker RSS** and **889.446 GiB final reusable data**.
This includes recovery of previous discovery, not a fresh cold discovery run.

**s18 database encoding remains unrun in every encoding-mode table.** The current
resident wide CPU implementation projects **1718.170 GiB principal arrays**
(code572.723 GiB, workspace1084.723 GiB, input60.723 GiB), plus overhead; it exceeds
one HPC node. Preprocessing's distributed executor does not itself implement
multi-node client encoding. Next integrate suitable wide memory strategies and
validate bounded canonical output before proposing a full encoding allocation.


### Bounded Taylor source-read optimization

[Verified91181](../experiments/streaming-taylor-reads/report.md#verified-result91181):
all CPU/hybrid forward/inverse outputs, profiles,1064 source inputs,192 MiB raw
files, command/guard and paired counter checks pass on2^20-point s16/s18 subdomains.
HPC1H200/4cores/16 GiB requested host RAM,221.328 MiB sampled worker RSS,
88.806 seconds controller. Coalescing uses the same arithmetic, zeros, writes,
workfiles and GPU transfers; extra copies trade32/64 KiB staging for fewer reads
in these cases (general maximum4/8 MiB for32/64-bit slots).

| Field / direction | CPU packed → coalesced complete time | Hybrid packed → coalesced complete time |
|---|---|---|
| s16 forward |1.25418 →1.18298 seconds |0.93082 →0.96200 seconds |
| s16 inverse |0.95234 →0.95654 seconds |0.65255 →0.63762 seconds |
| s18 forward |1.61682 →1.57626 seconds |1.40055 →1.29625 seconds |
| s18 inverse |1.06425 →1.06115 seconds |0.77739 →0.77284 seconds |

Read calls91311→70956 (22.29% fewer); logical reads180.986→141.521 MiB(s16),
361.973→283.041 MiB(s18),21.81% fewer bytes. Write calls40639 and hybrid calls7743
are unchanged;477.699 MiB each-way GPU payload at s18 remains. Profiled fixed-order
warm NFS timings are mixed; optional coalescing does not become default. No large
runtime/laptop/SSD/full-s18 ETA follows from the byte reduction.

[Verified bounded tile/transpose/fusion comparison91183](../experiments/streaming-tile-schedule/report.md#verified-result91183)
passed all CPU/hybrid oracles,1068 source inputs/288 MiB files/profile/guards on
2^20-point s16/s18 subdomains. HPC1H200/4 CPU cores/16 GiB requested RAM;
215.543 MiB sampled worker RSS,92.335 seconds controller. Joint settings, profiled
fixed-order warm shared NFS diagnostics; no isolated-knob or laptop/SSD baseline.

| Field / schedule | CPU forward / inverse runtime | Hybrid forward / inverse runtime | Planned host storage payload | Aggregate owned device memory |
|---|---|---|---|---|
| s16 reference |1.27313 /0.95321 seconds |1.00401 /0.65385 seconds |128 KiB |0.847 MiB |
| s16 medium |1.07471 /0.79440 seconds |0.48495 /0.25736 seconds |1 MiB |1.285 MiB |
| s16 larger |0.83338 /0.56986 seconds |0.43362 /0.18983 seconds |4 MiB |2.785 MiB |
| s18 reference |1.62883 /1.08541 seconds |1.30049 /0.77504 seconds |256 KiB |3.194 MiB |
| s18 medium |1.29304 /0.86543 seconds |0.88340 /0.33344 seconds |2 MiB |4.069 MiB |
| s18 larger |1.36611 /0.64518 seconds |0.97176 /0.24622 seconds |8 MiB |7.069 MiB |

Tile words8192/65536/262144, transpose edge64/128/256, fused levels3/6/8; all
packed source snapshots. CPU scratch/metadata/runtime/fixtures/OS cache are extra;
GPU context/driver is extra. File calls read91311→20652→8743, write40639→16971→8272;
hybrid calls7743→571→76. Wide reads361.973→223.984→131.992 MiB, writes
81.973→63.984→51.992 MiB, GPU payload477.699→279.828→147.914 MiB each way.
All hashes match. Medium/larger are explicit measured candidates; largest is not
fastest on s18 forward. No universal default or full-s18 ETA is selected.

### Bounded packed message input

[Verified91185](../experiments/streaming-packed-input/report.md#verified-result91185):
genuine s4/s6,t4 CPU/hybrid packed-input→packed-output checks pass for both output
modes, including scalar codeword/bit-address oracle and exact physical reads.
1074 source inputs/210475 retained bytes/profile/guards independently verify.
HPC1H200/4 CPU cores/16 GiB requested RAM; worker RSS145.305 MiB, controller71.797 seconds.

| Genuine case | Packed input / physical calls | Added staging | CPU coefficient runtime | Hybrid coefficient runtime | Packed output |
|---|---|---|---|---|---|
| s4,t4,K29,N256 |15 bytes /1 |16 bytes |0.03405 seconds |0.11330 seconds |128 bytes |
| s6,t4,K589,N4096 |442 bytes /3 |193 bytes |0.89945 seconds |1.03774 seconds |3072 bytes |

Existing small packed output hashes match. Prefix file counters are logical
decoded4K reads; packed physical counts replace them, not add to them. Small
fixed-order profiled warm NFS diagnostics, no input speedup/default/laptop/SSD or
full-s18 runtime claim. Source extent/padding/identity/underlying workfile alias
checks remain. No expanded production input file or K array. At64 MiB transform
tiles extra persistent input staging≤32 MiB+1 byte(s16),17 MiB+1(s17),18 MiB+1(s18),
plus other buffers; decode/locking/metadata costs remain explicit.

### Complete local-file composition

[Verified91225](../experiments/streaming-local-client/report.md#verified-result91225)
passed complete genuine CPU/hybrid packed input→coefficients→bucket output without
fixture restoration.1081 committed inputs/200875 raw bytes/oracles/counters/
combined plans/owned-device/guards/profile independently verify. HPC1H200/4 CPU
cores/16 GiB requested RAM; worker RSS144.965 MiB, controller67.793 seconds.

| Genuine case | CPU complete runtime | Hybrid complete runtime | Planned host payload incl. metadata reserve | Packed input / output |
|---|---|---|---|---|
| s4,t4,K29,N256 |0.03857 seconds |0.08288 seconds |8.063 MiB |15 /128 bytes |
| s6,t4,K589,N4096 |0.95978 seconds |0.91791 seconds |8.067 MiB |442 /3072 bytes |

Planned host includes8 MiB reserve; runtime/heap/cache are extra. Max measured
owned GPU0.077 MiB, context/driver extra. Small profiled warm HPC NFS diagnostic,
not full-client cold setup/download/upload, laptop/SSD or full-s18 runtime.
Header/packed input/output/workfile checks and complete caller-owned pipeline
pass; public transform-only planner/resident defaults remain unchanged.

### Managed completed-output recovery

[Verified91281](../experiments/streaming-output-recovery/report.md#verified-result91281):
one genuine s6,t4 CPU/hybrid case passed source/revision/options/ready/final commit,
independent packed oracle/every SHA/profile/guards and exactly one encoding callback.
1089 source inputs/198040 raw bytes verify; both3072-byte outputs match. HPC1H200/
4 CPU cores/16 GiB requested RAM; worker RSS143.156 MiB, controller68.543 seconds.

| Genuine s6 backend | Original encoding runtime | Managed publish runtime | Verified reuse runtime |
|---|---|---|---|
| CPU |0.90758 seconds |0.93038 seconds |0.00672 seconds |
| CPU/CUDA hybrid |1.01158 seconds |1.03379 seconds |0.00566 seconds |

These internal managed clocks exclude initial backend setup/code scan. Small
profiled warm NFS diagnostics, not large/client cold setup/laptop/SSD baseline.
Reuse rehashed442-byte input/3072-byte output, no encoding or new owner creation.
Managed overhead remains1 MiB host reserve and up to384 KiB metadata/temporaries,
normal input checksum pass/output reread only recovery. Unfinished numerical work
has no checkpoint; partials retained/refused. Lock/filesystem/immutability assumptions
remain. Full streaming s16–18 cells remain unrun.

### Public local streaming client API

[API guide](streaming-client.md), [implementation/validation plan](../experiments/streaming-client-api/report.md).
`PlanStreamingClient` / `EncodeStreamingClient` expose complete principal planning,
verified local packed input, source-bound managed output and retained workfiles.
Explicit CPU or single-GPU/CPU hybrid, scheduling/output/caps, no automatic fallback
or slower-memory choice. Maintained factories reuse the tested callback adapters;
reported matrix/tag metadata and CUDA setup tables must fit host reserve; both GPU
owners share the aggregate plan. Runtime/heap/cache/context remain extra, not RSS.

[Verified public API integration91327](../experiments/streaming-client-api/report.md#verified-result91327)
passed genuine s6,t4 CPU/CUDA fresh/reuse and **separate CGO_ENABLED=0 recovery of
both outputs**.1104 source inputs/165485 raw bytes, scalar/Go coordinate/bit oracle,
all source/commit/SHA/ownership/capacity/profiles/guards verify. HPC1H200/4 CPU cores/
16 GiB requested RAM; worker RSS143.816 MiB, controller72.519 seconds. Ordinary
worker was too short for RSS sampling; its zero sample is not zero process RAM.

| Genuine s6 backend | Public initial runtime | Encoding runtime | Setup runtime | Ordinary-build recovery runtime |
|---|---|---|---|---|
| CPU |1.07695 seconds |1.04158 seconds |0.00371 seconds |0.00349 seconds |
| CUDA hybrid |2.31012 seconds |1.13958 seconds |1.14491 seconds |0.00339 seconds |

Each3072-byte output matches. Reported backend host capacities39.883/40.625 KiB,
not RSS/scratch; GPU owned0.077 MiB maximum, context extra. Public total includes
code scan/setup; recovered original encoding stats are not repeated. Small profiled
warm NFS, no full-s18/default/laptop/SSD prediction. Fresh CPU needs native tag/cgo,
fresh hybrid both tags/cgo/plugin; completed recovery initializes neither. Full-size
s16–18 streaming remains unrun; existing resident defaults unchanged.

### Command-line client and retained s8 validation

[CLI guide](streaming-client.md#command-line-wrapper), [implementation/experiment](../experiments/streaming-client-cli/report.md).
`cmd/pir-encode` uses the public API through strict bounded JSON with explicit
`memory_mode: disk-stream`, backend/schedule/caps and revision. Header-only dry run
creates no profiles/output/backend and does not verify payload SHA. Normal runs
retain CPU profiles, bounded stderr progress and JSON stdout; no automatic cleanup
or unfinished numerical restart. Command tests/ordinary/native builds pass,
CPU/CUDA CLI validation and ordinary recovery **passed91430**.

Validation reused checksum-verified genuine s8,t5,N65536,K7381 code/support from retained
preprocessing, read-only; no preprocessing rerun. Independent Go orbit/prefix/
array-FFT/canonical/bit oracle, CPU/CUDA fresh and ordinary CLI recovery.64 KiB tiles,
6 fused levels/128 transpose edge and explicit bucket mode differ from earlier s6
conditions, so timings cannot establish an isolated scaling ratio. Same existing
validation budget; full-size/numerical restart/remote transport remain unfinished.

Retained genuine s8 CLI comparison **91430 passed**, sourceddbaf387;
[verified report](../experiments/streaming-client-cli/report.md#verified-result91430).
All1112 source inputs,2631662 raw bytes and source/input/commit/oracle/profile/guard
checks reconcile. HPC4 CPU cores/16 GiB requested RAM, optional1 H200.

| Complete s8 CLI backend | Initial runtime | Encoding runtime | Setup runtime | Ordinary CLI recovery runtime | Sampled peak process-group RSS |
|---|---|---|---|---|---|
| CPU |1.43119 seconds |1.39265 seconds |0.00374 seconds |0.01540 seconds |28.805 MiB |
| CPU/CUDA |2.62281 seconds |1.42559 seconds |1.16317 seconds |0.02006 seconds |154.430 MiB |

Output64 KiB matches the independent Go reference. GPU-owned0.325 MiB, context
extra; host plan9.087 MiB plus1 MiB managed reserve, distinct from RSS. Transpose
I/O dominates this small warm-NFS case. No full-size/laptop/SSD prediction.
Next [retained s10 complete CLI case](../experiments/streaming-client-s10/report.md)
uses wider tiles and10-bit packing under the same admitted limits. Full streaming
s16–18 remain unrun; resident defaults unchanged.


Retained s10 complete CLI validation **93924 passed**, source df242d96;
[verified report](../experiments/streaming-client-s10/report.md#verified-result93924).
All1117 source inputs,43633483 raw bytes, full independent Go10-bit oracle and
source/input/commit/profile/guard checks reconcile. HPC4 CPU cores/16 GiB requested
RAM and optional1 H200; full streaming s16–18 remain unrun.

| Complete s10 backend | Initial CLI runtime | Encoding runtime | Setup runtime | Ordinary CLI recovery runtime | Sampled peak process-group RSS |
|---|---|---|---|---|---|
| CPU |1.76015 seconds |1.71567 seconds |0.00374 seconds |0.04546 seconds |36.285 MiB |
| CPU/CUDA |1.96103 seconds |0.83598 seconds |1.08528 seconds |0.04915 seconds |158.336 MiB |

Input183302 bytes/output1310720 bytes, tightly packed10-bit values. GPU-owned4.093
MiB (context extra); host plan12.237 MiB plus1 MiB managed reserve, distinct from
RSS. Small profiled warm NFS pair, not laptop/SSD or a full-size speedup estimate.
The [next I/O optimization](../experiments/streaming-contiguous-io/report.md) uses
larger explicit tiles and contiguous transpose spans; resident defaults unchanged.


Contiguous transpose I/O validation **93930 passed**, source2131537e;
[verified report](../experiments/streaming-contiguous-io/report.md#verified-result93930).
1121 frozen inputs,43633433 raw bytes and full source/Go oracle/commit/profiles/
guards verify. HPC4 CPU cores/16 GiB requested RAM and optional1 H200.

| Complete s10,4 MiB tile backend | Initial CLI runtime | Encoding runtime | Setup runtime | Sampled peak process-group RSS | Owned GPU memory |
|---|---|---|---|---|---|
| CPU |1.52326 seconds |1.47716 seconds |0.00342 seconds |53.441 MiB |0 MiB |
| CPU/CUDA |1.58827 seconds |0.56654 seconds |0.98340 seconds |167.023 MiB |12.093 MiB |

Coefficient reads15157→488/writes14510→97, identical byte traffic and packed output
versus93924. Transpose CPU0.332→0.082 seconds/GPU0.365→0.083 seconds. Principal host
plan24.237 MiB plus1 MiB reserve, device plan76 MiB reserve-inclusive; extra runtime/
context/cache distinct from these measures. Prior warm profiled NFS samples,
tiles/coalescing change together; no universal/full-size speedup claim.
Next [matched Taylor schedules](../experiments/streaming-taylor-schedules/report.md)
compares8 vs10 fused levels at the same capacities. Full s16–18 streaming unrun;
no resident/default schedule change.


Matched8/10-level Taylor schedule comparison **94084 passed**, source0edf59a9;
[verified report](../experiments/streaming-taylor-schedules/report.md#verified-result94084).
1126 frozen inputs,79818841 raw bytes and all Go oracle/commit/profiles/guards verify.
CPU encoding1.51470→1.42525 seconds, GPU0.56293→0.46519 seconds; setup-inclusive CLI
CPU1.46659/GPU1.50649 seconds for10 fused levels. Sampled process-group RSS55.027/
168.402 MiB, actual GPU-owned12.093 MiB (context extra). Same24.237 MiB+1 MiB host
plan/76 MiB reserve-inclusive device plan. Coefficient calls488/97→32/31 reads/writes,
read bytes170568140→87742924/write bytes105893888→88080384, identical packed output.
One profiled warm HPC NFS sample per schedule/backend; no universal speedup claim.
Next [retained s13 CPU streaming](../experiments/streaming-client-s13/report.md),
then GPU, under existing per-job storage limits. Full s16–18 streaming unrun;
no resident/default schedule change.


Retained s13 CPU streaming **94092 passed**, source6d2f9d59;
[verified report](../experiments/streaming-client-s13/report.md#verified-result94092).
1130 frozen inputs/1.516 GiB raw data, source/input/commit/profiles/guards and
104 MiB tightly packed output agree with resident native64-bit reference. Shared
arithmetic, not independent full Go proof. HPC4cores16 GiB requested RAM, no GPU.
CLI143.550 seconds/encoding142.954 seconds (2 min22.954 seconds), sampled streaming
RSS66.688 MiB, plan26.125 MiB+1 MiB reserve, retained work1 GiB. Reference114.223
seconds/1.497 GiB sampled RSS is a separate process outside CLI timing. Controller
318.858 seconds. Ordinary recovery0.96046 seconds with no backend initialization.
[GPU follow-up](../experiments/streaming-client-s13-gpu/report.md) reuses this
verified input/oracle/profile, no reference rerun; preflight device plan80 MiB
includes64 MiB reserve, within512 MiB cap. Full s16–18 streaming unrun; defaults unchanged.


Retained s13 GPU streaming **94093 passed**, source5636011b;
[verified report](../experiments/streaming-client-s13-gpu/report.md#verified-result94093).
1134 frozen source inputs/1.516 GiB raw data, source/input/commit/profile/guard and
pinned CPU-oracle checks pass;104 MiB tight output matches94092. No reference rerun,
larger oracle shares native arithmetic. HPC1 H200/4cores16 GiB requested RAM:
CLI47.096 seconds, encoding44.786 seconds, setup0.99727 seconds, sampled streaming
RSS186.469 MiB, actual owned GPU16.257 MiB (context extra). Ordinary recovery0.94225
seconds. Host plan26.125 MiB+1 MiB reserve, device plan80 MiB reserve-inclusive.
Taylor28.389 seconds dominates; same20.914 GiB coefficient reads/8.156 GiB writes.
[Explicit larger-tile trial](../experiments/streaming-s13-large-tiles/report.md)
spends more bounded memory to reduce Taylor/file work within existing admission;
no default change. Full s16–18 streaming/remote adapters/numerical restart unvalidated.


Explicit larger-tile s13 validation **94094 passed**, sourceba0e895b;
[verified report](../experiments/streaming-s13-large-tiles/report.md#verified-result94094).
1138 frozen inputs/1.516 GiB raw data, source/pinned CPU oracle/output/commit/profile/
guards pass. Encoding44.786→40.093 seconds, CLI47.096→42.382 seconds; sampled host
RSS186.469→743.926 MiB and owned GPU16.257→256.257 MiB, context extra. About10.5%
faster encoding for much more memory; explicit settings retained, no automatic
default. Plan282.983 MiB+1 MiB host/device320 MiB reserve-inclusive, work1 GiB.
Taylor28.389→18.446 seconds, vector phases5.796→10.866 seconds; coefficient calls
504823/465291→99174/91375 reads/writes. Separate profiled warm HPC NFS samples,
no isolated/full-size speedup claim. [Prepared s14 admission](../experiments/streaming-client-s14/report.md)
awaits storage/deadline agreement; no s14 job submitted. Full s16–18 streaming unrun.


s14 CPU/GPU streaming scripts are frozen and tested at **bca26aa0**,1145 source
inputs and both retained laptop code/oracle seals verified. [Reviewable budget](../experiments/streaming-client-s14/report.md#proposed-admitted-resources-cpu-first-gpu-after-evidence-review)
requests8 GiB new retention,20-minute CLI/ 30-minute controller/40-minute Slurm
per job;4cores16 GiB/12 GiB RSS/4 GiB scratch and optional1H200/512 MiB unchanged.
**No s14 job submitted; resource agreement pending.** Full s16–18 streaming unrun.


### Complete disk-saving s15 GPU profile verified (STREAM-039)

[94536 passed](../experiments/streaming-disk-s15-gpu/report.md#verified-result-94536):
encoding 17 min 20 s, coefficients 14 min 26 s, output 174.264 seconds; sampled
host RSS 1592.770 MiB, owned GPU memory 256.819 MiB, work plus growing output 5 GiB.
All 1189 pinned source hashes, nine owned payload hashes, original source/oracle
seals, source-bound canonical output and ordinary recovery passed. Native oracle
shares arithmetic; single profiled warm HPC NFS sample, no CPU/laptop/SSD/physical
peak or full s16–18 claim. The top table carries this measured checkpoint.

Next [bounded coefficient profile](../experiments/streaming-coefficient-profile/report.md)
uses 2^22-point s15/s18 field subdomains, CPU and explicit hybrid, with optional
five-byte s18 storage. Separate CPU fused-block/vector/window callback time from
surrounding file/rearrangement phases before optimizing. Host file buffers
16/32/40 MiB; one GPU, existing 2 GiB cache and 10-minute worker subset. Not full
36-dimensional s18 geometry or a replacement for end-to-end scaling evidence.


Bounded coefficient diagnostic submitted as **94581**, pinned source `a0c0e213`.
[Receipt/results/log destinations](../experiments/streaming-coefficient-profile/report.md).
Existing one-H200/4-core/16-GiB-host/2-GiB-cache/30-minute scheduler subset unchanged.
Completion notifier registered outside Git; no monitoring/results inspected.


### Coefficient diagnosis verified; shared five-byte conversion (STREAM-040)

[94581 passed](../experiments/streaming-coefficient-profile/report.md#verified-result-94581):
all 1194 pinned source hashes, 24 payload hashes, 12 complete bounded transforms,
CPU/hybrid oracles and inverse checks, callback/transfer identities and guards
passed. Sampled RSS 375.805 MiB, owned GPU 8.410/19.069 MiB. Means pool one forward
and inverse on 2^22 values, not repeated latency trials or complete global domains.

| Case | CPU transform | Hybrid transform | Hybrid CPU fused blocks | Serialized I/O per direction |
|---|---|---|---|---|
| s15 native |2.846 seconds |0.948 seconds |0.406 seconds |402636800 bytes |
| s18 native |4.117 seconds |1.853 seconds |0.214 seconds |1744732160 bytes |
| s18 five-byte fields |5.562 seconds |3.509 seconds |0.231 seconds |1090457600 bytes |

Packed fields save 37.5% serialized file volume but add 35% CPU /89% hybrid time
in these samples; field encode/decode is visible in the profile. CPU fused blocks
are only about 11.6% of this s18 native hybrid sample, so defer GPU fused-block
implementation until higher-impact shared costs are addressed. This does not
establish full s18 bottleneck shares or runtime.

[Next paired codec experiment](../experiments/streaming-field-codec/report.md)
replaces the five per-byte iterations with little-endian four-byte operations
plus the fifth byte. Preserve field range/padding checks, full-tile validation
before backing writes, serialized representation, memory/I/O/callback work and
native defaults. Shared CPU/optional GPU view; no new API/mode/ABI/dependency.
Other widths stay unchanged. Speedup unmeasured; candidate must pass scalar
format/corruption and ordinary-build checks plus matched old/current CPU/hybrid
transforms. One allocation, existing 2 GiB cache and 30-minute scheduler subset;
raw retention at most 1280 MiB plus binaries, no full database or budget increase.
Full s15 remains the measured GPU encoding checkpoint; CPU s15/full s16–18 unrun.


Paired shared-field codec validation submitted as **94603**, source `549e5727`.
[Receipt/results/log destinations](../experiments/streaming-field-codec/report.md).
Existing small validation resources unchanged. Notifier launched outside sandbox
with registration/tools preflight; no agent monitoring or results inspected.
Candidate performance/correctness validation pending; full s18 remains unrun.


### Five-byte conversion validated; direct field-word candidate (STREAM-041)

[94603 passed](../experiments/streaming-field-codec/report.md#verified-result-94603):
all 1199 candidate/1194 baseline source hashes, 48 raw payload hashes, 24 bounded
transforms, scalar/corruption/view/ordinary CPU checks and exact output/I/O/
callback/transfer/owned-device identities passed. Controller 198.953 seconds;
sampled RSS 375.832/378.344 MiB. Means pool one forward+inverse, fixed-order
profiled warm HPC NFS; shared native oracle, not statistical/full-size/SSD/laptop
or physical peak evidence.

| s18-width five-byte case | Baseline | Candidate | Observed time reduction |
|---|---|---|---|
| CPU transform |5.355 seconds |4.518 seconds |15.6% |
| Hybrid transform |3.271 seconds |2.424 seconds |25.9% |

Native controls varied at most about 2.4%; format, memory plan, serialized bytes,
file/callback work and GPU allocations/transfers are unchanged. Retain the checked
codec implementation. Next [typed private field transfers](../experiments/streaming-field-words/report.md)
avoid the allocated packed buffer/native-byte intermediary in fileWordStore using
existing staging. Both CPU/optional GPU paths remain shared, ordinary builds
CUDA-free, other readers/widths/native defaults untouched. Preserve full padding
validation before read-destination mutation, bounds/offset checks, invalid-write
backing preservation and counters. No unsafe/native-endian casts or new bulk
buffers/layout/API. Conservative host plans stay because generic transpose/byte
views still need scratch. New candidate correctness/performance pending paired
validation against verified549e5727, within the same small resource envelope.
Full s15 remains the measured GPU encoding checkpoint; CPU s15/full s16–18 unrun.


Direct field-word paired validation submitted as **94610**, source `5f9edf46`.
[Receipt/results/log destinations](../experiments/streaming-field-words/report.md).
Existing small validation resources unchanged. Host notifier registered outside
sandbox with tools/receipt preflight; no agent monitoring or results inspected.
Candidate validation pending; full streaming s16–18 remain unrun.


### Typed field transfers verified; GPU Taylor return candidate (STREAM-042)

[94610 passed](../experiments/streaming-field-words/report.md#verified-result-94610):
1206 candidate/1199 baseline source hashes,48 payload hashes,24 bounded transforms,
typed field/counter/padding/backing preservation and ordinary CPU checks, profiles
and exact output/I/O/callback/transfer/owned-device identities passed. Controller
182.778 seconds; sampled RSS401.699/399.918 MiB, unchanged conservative host plans.

| s18-width packed transform | Baseline | Candidate | Observed time reduction |
|---|---|---|---|
| CPU |4.429 seconds |3.781 seconds |14.6% |
| Hybrid |2.333 seconds |1.644 seconds |29.5% |

Native controls varied at most~2.2%; means pool one forward/inverse in fixed order,
profiled warm HPC NFS. Retain checked direct field-word transfer. No compounding
cross-job percentages, statistical/full-size/laptop/SSD/physical-peak claim.

Next [GPU Taylor target-only return](../experiments/streaming-taylor-return/report.md)
downloads only changed Count targets, retaining read-only source windows already
on host. No upload/kernel/buffer/file/layout/ABI change. Ordinary vector downloads
keep exact-loaded-extent checks. Counter adapters/callers distinguish H2D/D2H and
record Taylor return savings; missing fields preserve historical zero-savings model.
Compare separate old/new source-built plugins and identical CPU/hybrid workloads,
plus focused target/suffix validation at both widths and full-domain metadata with
coordinates above2^32, inside the existing small validation budget. New performance
and device correctness pending. After this bounded gate, prepare full s15 GPU
integration comparison from retained inputs under reviewed full-s15 limits, with
explicit disk/deadline headroom; do not continue a long sequence of micro-tuning.
Full CPU s15/full streaming s16–18 remain unvalidated; full s18 runtime unknown.


GPU Taylor target-return paired validation submitted as **94618**, source `c3d1f6ad`.
[Receipt/results/log destinations](../experiments/streaming-taylor-return/report.md).
Existing small test resources unchanged; distinct old/new plugins and target/
suffix/transfer checks. Host notifier registered outside sandbox; no monitoring
or results inspected. Candidate device/performance validation remains pending.


### GPU Taylor return verified; full s15 integration gate (STREAM-043)

[94618 passed](../experiments/streaming-taylor-return/report.md#verified-result-94618):
1211/1206 source hashes, both compiled plugin seals,48 payload hashes,24 bounded
transforms, target/suffix/error/high-coordinate and ordinary CPU checks, exact
output/file/upload/callback/device identity and D2H delta passed. Controller199.931s.

| s18-width hybrid transform | Baseline | Target-only return | Observed time reduction |
|---|---|---|---|
| Native fields |1.834 seconds |1.576 seconds |14.1% |
| Five-byte fields |1.663 seconds |1.531 seconds |8.0% |

Upload1878458368 bytes unchanged; D2H1878458368→218054656 bytes (88.4% lower,
44.2% lower combined API payload). Owned GPU buffers/file work unchanged. Sampled
RSS376.637→460.305 MiB, cause not isolated; do not infer physical peak or no host
cost. Means pool one forward/inverse, fixed-order profiled warm HPC NFS, shared
native oracle, not statistical/full-size/laptop/SSD results. Retain checked return
path and move from components to complete encoding.

[Full s15 GPU integration pair](../experiments/streaming-s15-integration/report.md)
uses sealed94536 input/oracle/profile and original code borrowed, no preprocessing,
reference encoding or input generation. Same current CLI/parameters with separate
source-built old/new CUDA plugins, two complete encodings and ordinary recovery.
Project9.129 GiB peak new payload plus binaries under12 GiB cap,35–45 minutes total
(not a bound) under60/75/90-minute CLI/controller/scheduler limits. Hardware/memory
limits stay reviewed one H200/4cores/16GiB requested RAM/12GiB RSS/2GiB library/
512MiB owned GPU/4GiB scratch. Sealed plugins/current-source dry plan before work;
capacity-only older-header reference and offline routing/budget checks passed.
Full integration performance/correctness pending. Update primary table after
terminal evidence; no component-percentage multiplication or full s18 ETA yet.


Full s15 GPU integration pair submitted as **94621**, source `e0781f2f`.
[Receipt/results/log destinations](../experiments/streaming-s15-integration/report.md).
Reviewed full-s15 one-H200/4-core/16-GiB-host/12-GiB-cache/90-minute scheduler
limits unchanged; two complete encodings plus ordinary recovery. Host notifier
registered outside sandbox. No monitoring/results inspected; existing measured
At submission the s15 row retained94536; verified94621 now supersedes it (STREAM-044 below).


### Complete s15 GPU integration verified; CPU scaling measurement next (STREAM-044)

[94621 passed](../experiments/streaming-s15-integration/report.md#verified-result-94621).
The primary streaming table now records the target-return result: encoding
**15 min 34 s**, sampled host RSS **1599.695 MiB**, owned GPU buffers **256.819 MiB**,
work plus growing output **5 GiB**. Both complete outputs and ordinary recovery
matched. The full fixed-order pair improved encoding time by **6.73%**; it did
not reproduce the bounded test's RSS increase. Earlier pending submission notes
are superseded by this verified result.

[CPU-only s15 run94713 passed](../experiments/streaming-s15-cpu/report.md#verified-result-94713)
after explicit resource approval on December 11; its measured result is in the
primary table above. Full streaming s16–18 remain unrun. See the
[concrete next steps and capacity boundaries](encoding-scaling.md#complete-s15-gpu-integration-verified-cpu-scaling-measurement-next-stream-044)
for CPU s15 followed by GPU s16. No revised measured full s18 runtime is established.


### Complete CPU s15 verified; GPU s16 prepared (STREAM-046)

[94713 passed](../experiments/streaming-s15-cpu/report.md#verified-result-94713):
1221 source hashes, nine payloads, retained source/input/oracle/profile seals,
complete output/source binding and ordinary recovery checked. No guard fired.
Encoding **53 min 58 s**, sampled host RSS **1480.527 MiB**, zero GPUs,
observed work plus growing output **5 GiB**. Primary table and README updated.
Profiles/caches retained. HPC four cores/16 GiB requested RAM, single profiled warm
NFS measurement; no laptop/SSD or physical-memory peak claim.

[GPU s16 run94747 submitted](../experiments/streaming-s16-gpu/report.md) after
explicit approval on December 11, 2026; numerical results pending.
It reuses the shared implementation and existing HPC preprocessing/reference,
adds generic bounded seed-input generation and independently sealed oracle
provenance. Proposed one H200/four cores/16 GiB RAM/12 GiB RSS guard,48 GiB new
retained files/4 GiB scratch,4/5/6-hour CLI/controller/scheduler cutoffs. The host/
device caps stay unchanged; the user approved the increased disk/deadlines.
Header plan:1097.688 MiB host including managed reserve,320 MiB device including
reserve,20 GiB work; total new payload peak projected29.711 GiB. CPU/GPU libraries
and full s16 numerical work still require validation in the admitted allocation.


### s16 worker completed; independent checksum audit pending (STREAM-048)

[Saved94747 worker evidence](../experiments/streaming-s16-gpu/report.md#worker-result-94747-and-pending-independent-audit)
reports complete encoding **1 h 19 min 12 s**, sampled host RSS **1379.590 MiB**,
owned GPU **257.569 MiB**, work plus growing output **20 GiB**, tight output **8 GiB**.
All commands exited zero without resource-guard failures; receipt/revision and
saved output/recovery metadata agree. Main table updated with this precise status.
The over40-GiB independent source/plugin/payload readback is a handed-off CPU-only
audit, rather than a long interactive command. Its completion will establish the
independently verified result. Larger time projections remain estimates pending
reconciliation; no s17 allocation is admitted by this worker result.


CPU-only saved-file audit **94753 submitted**; [receipt/resource details](../experiments/streaming-s16-gpu/report.md).
No GPU allocation, numerical rerun or large new cache. Independent verification
remains pending until its completion notice; no monitoring.


### s16 independently verified; Taylor batch comparison next (STREAM-049)

[Audit94753 passed](../experiments/streaming-s16-gpu/report.md#verified-result-94747-audit-94753).
All1226 numerical source hashes, plugin/source/payload checks, full tight output,
source binding and ordinary recovery are verified. Audit reread45.133 GiB in
125.733 seconds with zero GPUs; the handler checked receipt/source/analysis and
small-evidence seals without repeating the large I/O. The main table and README
now record the fully verified s16 result, not audit-pending status.

**Historical STREAM-049 model, superseded:** the following table preserves the
s16-era forecast. For current s17 measurements and s18 projections, use the
[maintained streaming table](#low-memory-streaming-client-target).

| s | CPU streaming encoding | GPU-assisted streaming encoding | Working disk, native / optional packed fields | Tight output |
|---|---|---|---|---|
|16 |Not run; projected3–8 hours |Measured1 h 19 min 12 s |Measured20 GiB / modeled20 GiB |8 GiB |
|17 |Not run; projected1–3 days |Not run; model reference~11 hours, coarse range9–26 hours |Projected128 /80 GiB |34 GiB |
|18 |Not run; projected4–12 days |Not run; model reference~48 hours, coarse range1.5–5 days |Projected512 /384 GiB |144 GiB |

HPC4 CPU workers/one H200 for GPU, profiled warm filesystem. Model reference uses
measured s16 GPU time times4^(s−16), depth factor s/16 and an uncertain2x wider-slot
allowance at s17+. CPU remains anchored to measured s15. Setup/network costs are
additional; ranges are not bounds, full support, laptop/SSD or consumer-GPU ETAs.
Work excludes retained preprocessing/input/benchmark oracle. Optional packed-field
complete latency remains unknown. Host16-GiB/device512-MiB-cap profiles above are
target budgets, not validated full-size memory minima through s18.

Next [bounded Taylor batch comparison](../experiments/streaming-taylor-batches/report.md)
uses more of the existing tile on the shared CPU/GPU path; multi-rank and
coalesced-staging limits remain. Planned allocation/I/O/transfer work is unchanged,
performance pending. Compare s16/s17 native/packed fields inside the existing
small budget; no full s17 allocation admitted. Earlier pending audit/submission
notes describe historical state and are superseded by this verified result.


Bounded Taylor batch comparison **94754 submitted**, source `477a245b`;
[receipt and exact resource/fixture plan](../experiments/streaming-taylor-batches/report.md).
Existing one-H200/four-core/16-GiB-host/512-MiB-device/2-GiB-cache small-validation
budget unchanged. No device/performance result yet, no monitoring or full s17
allocation. The verified s16 table remains tied to source `ab3968b5`.


### Taylor batch gate verified; explicit full s16 comparison (STREAM-050)

[94754 passed correctness](../experiments/streaming-taylor-batches/report.md#verified-result-94754):
1235/1229 source seals, injected shared fixture and plugin,48 payloads/912 MiB,
all24 CPU/GPU transforms, allocation/serialized/transfer/callback-word invariants.
Window calls115→32 (72.2% fewer), file calls lower, bytes unchanged. Controller
187.432 seconds; sampled baseline/candidate RSS527.797/500.664 MiB. No guard fired.

| Case | CPU complete-transform mean | GPU-hybrid complete-transform mean |
|---|---|---|
| s16 native |3.013→4.497 seconds (49.3% slower) |0.972→0.897 seconds (7.7% faster) |
| s17 native |3.568→3.598 seconds (0.8% slower) |1.373→2.137 seconds (55.6% slower) |
| s17 packed |3.402→3.364 seconds (1.1% faster) |1.251→1.303 seconds (4.1% slower) |

Retain all timings: largest regressions coincide with unchanged transpose spikes,
not an isolated cause. Means pool one forward/inverse, fixed-order profiled warm
HPC NFS; no reliable general speedup. Taylor improves about10% for s16 GPU, is flat
for s17 native GPU and slower for s17 packed GPU. Do not select packed/large batches
for all backends or extrapolate these percentages into full s18 runtime.

Restore the validated min(tile,2^20) default. Public/API/CLI per-transform
`TaylorWords` explicitly tunes larger snapshots up to the admitted tile/2^24/
coalesced staging; zero omitted from JSON preserves existing recipes. Same shared
CPU/GPU implementation, unchanged planned allocation/data format. Public plan/
invalid-bound and ordinary CLI/shared scheduler tests passed.

Next [full s16 integration pair](../experiments/streaming-s16-batches/report.md)
compares explicit2^20 versus2^24 using the same current binary/plugin and sealed,
independently verified94747 input/oracle/profile. Original code borrowed; no input,
preprocessing or reference generation. Existing one-H200/four-core/16-GiB-host/
12-GiB-RSS/512-MiB-device/48-GiB-cache/4-GiB-scratch/4-hour-CLI/5-hour-controller/
6-hour-scheduler limits unchanged. Peak new payload37.711 GiB includes first8-GiB
output during second20-GiB work, shared8-GiB oracle and1.711-GiB input; extra1 GiB
allowance still fits48 GiB. Expect2.5–3.5 hours for the pair, not a bound. Save both
arms/profile/commit/recovery evidence and all phase/IO/memory clocks. This completes
the recorded integration gate; no new component sweep or full s17 admission.
The verified primary s16 row remains94747 until new complete evidence is reconciled.


Full s16 batch comparison **94755 submitted**, pinned source `0546df60`;
[receipt and exact resource/data-reuse plan](../experiments/streaming-s16-batches/report.md).
Both complete encodings explicitly select2^20/2^24 TaylorWords; validated default
retained. Existing one-H200/four-core/16-GiB-host/48-GiB-cache/6-hour-scheduler
envelope unchanged; expected pair2.5–3.5 hours, projected37.711 GiB new payload.
1239 source inputs and sealed reference/profile checked before submission. Host
notifier registered outside Git; no monitoring/results/other-job inspection.


### Full s16 batch pair completed; keep small default (STREAM-051)

[94755 worker passed both cases](../experiments/streaming-s16-batches/report.md#worker-result-94755-independent-audit-pending),
all commands zero/no guards, receipt/plan/output/recovery/data-byte metadata consistent.
Small2^20 encoded4710.514 seconds (1 h 18 min 31 s); large2^24 encoded5431.752 seconds
(1 h 30 min 32 s),15.3% slower. Sampled host RSS1377.012/1351.418 MiB, owned GPU
257.569 MiB each, work20 GiB each, tight output8 GiB each. Read/write calls fell
but bytes were identical. Unchanged rows/columns/transpose/output also slowed;
do not assign all regression to batching or discard those phases. Small default
retained; large TaylorWords remains explicit experimental tuning.

Independent producing-source/plugin/file/output/recovery audit must read54.845 GiB,
so hand off zero-GPU CPU validation within existing four-core/16-GiB-host/
4-GiB-address-space/8-minute-worker/10-minute-scheduler limits. Reuse shared audit
with receipt-derived job/case context and path regression; no numerical rerun or
large new cache. Do not mark the pair independently verified until completion.
After audit, advance full s17 readiness using small batches: code/oracle provenance,
loader payload bounds, backend metadata reserve, tile/fusion geometry and concrete
native128/packed80-GiB storage/time/deadline admission. Full s17 budget remains
unapproved, packed full runtime unknown. No further batch-size-only sweep.


CPU-only independent pair audit **94768 submitted**, pinned source `7d8e69bf`;
[receipt and results destinations](../experiments/streaming-s16-batches/report.md).
Zero GPUs/four cores/16 GiB requested RAM/4 GiB address-space cap/8-minute-worker/
10-minute-scheduler limits, unchanged CPU budget. No numerical rerun or large copy.
Notifier registered outside Git; no monitoring/results or other-job inspection.


### Full pair verified; concrete s17 readiness/admission (STREAM-052)

[Audit94768 passed](../experiments/streaming-s16-batches/report.md#verified-result-94755-audit-94768):
1239 producing source hashes, plugin/reference/payload/full-output/source-binding/
ordinary-recovery checks for both cases verified. It reread54.845 GiB in111.156
seconds, zero GPUs. Handler verified audit source/receipt/analysis/small-evidence
seals without repeating large I/O. Primary s16 row now records verified small-arm
encoding **1 h 18 min 31 s**, RSS **1377.012 MiB**, owned GPU **257.569 MiB**,
work **20 GiB**. Large arm remains15.3% slower in this fixed-order pair. Keep the
small default; no more batch-size-only experiments from these results.

[Full s17 GPU streaming presets and resource report](../experiments/streaming-s17-gpu/report.md)
are prepared, not submitted. Same shared CPU/GPU encoder; native baseline or
explicit optional five-byte temporary fields. Both consume retained verified HPC
code/oracle, generate only packed seed71 input in bounded buffers, and keep small
Taylor batches. Native work128 GiB /new payload169.672 GiB /proposed cap256 GiB;
packed work80 GiB /new payload121.672 GiB /proposed cap192 GiB. Packed complete
runtime remains unknown, with smaller private-file traffic but CPU conversion;
no automatic packing decision. Tight output34 GiB in both modes.

Header-only readiness caught two launch issues without an allocation: the old
8*N loader cap excluded P and was too small for142.441-GiB s17 code, and4096
transpose edge exceeded the64-MiB wide-slot tile budget. Shared harness now uses
exact P+spectrum payload, and the seed fixture derives canonical header payload;
2048 edge/prefix-full fusion7/6 fit wide slots. Explicit source seals come from
pinned stage/phase manifests rather than nonexistent flat cache entries. Source
hashing emits bounded byte progress. Positive/negative header plans and focused
ordinary Go/Python provenance/fixture/resource tests passed.

Both plans:1146.688 MiB principal host plus managed reserve,320 MiB device plan
including reserve, actual full memory unmeasured. Proposed one H200/four cores/
16 GiB requested RAM/12 GiB RSS guard/8 GiB Go soft cap/2 GiB library buffers/
32 MiB metadata reserve/512 MiB owned device cap with64 MiB reserve/4 GiB scratch,
36-hour CLI/40-hour controller/48-hour scheduler. Native encoding model~11 hours,
coarse9–26 hours, setup/recovery extra; no bound or laptop/consumer-GPU ETA.
Slurm test-only accepted the48-hour shape; no job/reservation created. **Increased
storage/deadlines require explicit admission before submission.** Current-source
builds, full source SHA, metadata setup and numerical s17 validation remain pending.


### Full CPU candidate independently verified (STREAM-078)

[Audit95009](../experiments/streaming-s17-candidate/report.md#independently-verified-cpu94945-after-audit95009)
passed252.113 GiB readback in232.305 seconds,42.816 MiB Python RSS,zero GPUs;
seven audit-source seals and analysis/24 small evidence seals independently checked.
Primary streaming rows above now show passed CPU94945/audit95009, rather than a
pending worker result. Encoding20 h38 min1 s,2.205 GiB sampled process RSS,80 GiB
work including34 GiB output;~3.6-day s18 CPU projection remains an estimate.

[Offline CPU/GPU native profile analysis](../experiments/streaming-native-profile/report.md)
used the original sealed profiles and matching unstripped binaries. General and
fixed-coefficient multiplication account for28.893%/19.710% of aggregate CPU-only
samples. This resolves the next arithmetic target without a new profiling job;
it is not a measured optimization, wall-time share or new memory/runtime result.
More-RAM tile/fusion settings remain explicit; larger allocations were not admitted.


### Shared memory-spectrum small client verified (STREAM-080)

[95011 exact CPU/GPU matrix](../experiments/streaming-memory-client/report.md#verified-result95011):
genuine s10 baseline1-MiB tiles/f8,2-MiB tiles/f8,and2-MiB tiles/f9 all passed
independent complete output,returned-plan equality and ordinary recovery. CPU
encoding9.815/9.273/9.161 seconds,peak RSS36.469/41.832/41.617 MiB;GPU encoding
7.812/7.768/7.777 seconds,peak RSS166.500/165.699/167.645 MiB,owned GPU4.093/8.093/
8.093 MiB. Four workers,one H200 for GPU,warm HPC NFS. Planned host15.238→21.238 MiB,
work/output3 MiB including tight output1.25 MiB. CPU gain is a small-case signal;
GPU is near-flat. Larger tiles/fusion remain explicit,no universal default change.

[Wide-field comparison95013 verified](../experiments/streaming-memory-width/report.md#verified-result95013) used
four workers,64/128-MiB tiles over a256-MiB native subdomain,s18 field arithmetic,
CPU/GPU complete transforms. Existing bounded resources;one shared synthetic cache
avoids storage growth. No new full-database result or changed s18 ETA/capacity.

Bounded direct s17 CPU/GPU cache probe **96878 verified**:
[44 samples and evidence](../experiments/streaming-coupled-s17/report.md#verified-result96878).
Controller10 min57.010 s;numerical9 min14.569 s;sampled numerical RSS458.754 MiB;
owned GPU14.138 MiB,context extra. Synthetic component,not full encoding.
Direct s17 curves replace the field18 proxy. Repeated s18 measurements weaken
small-cache GPU gains. [Current RAM-budget tables](encoding-budget-forecasts.md)
use all retained normalized observations. Forecast-05 passed135 planning scenarios,
45 per-family and30 combined CPU/GPU-availability configuration replays;40-GiB
planning with384-GiB private disk also passed. All are projection opt-ins;no
full-size timing/default claim. CPU-only planning still builds without CUDA.


[Optional scalar arithmetic prototype](../experiments/streaming-arithmetic/report.md)
adds no RAM/disk payload. Both build modes passed independent local wide arithmetic
checks and paired CPU/GPU component validation96880 below. This is not a new
full-size encoding measurement or default change.

Arithmetic comparison **96880 verified**,16 paired CPU/GPU coefficient cases;
[results and limits](../experiments/streaming-arithmetic/report.md#verified-result96880).
CPU coefficient gains0.3–7.3%;pointwise53–61%,rows3–14%,columns21–26%,Taylor4–6%.
GPU totals mixed;transpose variation explains most uncached changes. No extra
cache/buffers/I/O;controller7 min1.690 s,maximum numerical RSS379.500 MiB,
owned GPU14.138 MiB(context extra). This synthetic component is not a full-size
encoding or client-memory measurement. Default scalar mode remains0.
Next:[optional wider fixed-product tables](../experiments/streaming-product-tables/report.md),
including setup/metadata cost on both backends. Full-geometry matrix-only metadata
1.1–1.2→9.3–10.4 MiB projects no change to the64-MiB backend reserve;other buffers
remain extra. Local independent table proofs passed;allocated timings pending.

Wider-table CPU/GPU comparison **96882 verified**:
[16 samples and evidence](../experiments/streaming-product-tables/report.md#verified-result96882).
CPU complete change−7.0% to+3.3%,GPU−8.2% to+14.2%;mixed totals do not establish
an improved default. Extra owned host metadata4.706 MiB at test geometry,setup
~20–25 ms extra;logical I/O/device/workfile extents unchanged. Full-geometry
matrix inventory is separate(see report). Controller6 min58.088 s;maximum numerical
RSS376.465 MiB/ownedGPU14.138 MiB(context extra),not isolated client memory.
Four-bit/scalar0 defaults and full-size forecasts unchanged. Next optional CPU
[carryless-product prototype](../experiments/streaming-field-clmul/report.md):
87376 exhaustive small-field and32768 sampled wide-field proofs plus fallback/
table checks passed locally;CPU/GPU coefficient/setup validation pending. Runtime
CPU dispatch keeps portable fallback;no new workfiles/device buffers/representation.

Optional CPU carryless-product comparison **96884 verified**:
[16 samples,dispatch and proofs](../experiments/streaming-field-clmul/report.md#verified-result96884).
Hardware active;CPU coefficient time8.2–16.7% lower,rows44–49%,columns30–39%,
pointwise54–57% lower. GPU arithmetic effectively unchanged;total GPU differences
largely transpose variation. Extra owned metadata80 bytes,no cache/I/O/device
increase. Controller6 min57.562 s;numerical RSS≤379.574 MiB/ownedGPU14.138 MiB,
context extra,not an isolated client-memory measurement. Leading CPU candidate;
portable defaults/full-size forecasts unchanged pending
[bounded actual-vector geometry](../experiments/streaming-vector-geometry/report.md),
not another full encoding.

Bounded actual-vector CPU/GPU check **96887 verified**:
[32 cases/128 calls and evidence](../experiments/streaming-vector-geometry/report.md#verified-result96887).
CPU row aggregates41.1–41.7% lower,column aggregates32.2–35.1% lower;GPU aggregates
within0.5%. Independent Go Horner/full inverse/CPU/GPU/paired hashes and hardware
dispatch passed at true s17/s18 lengths/high origins. Controller4 min57.343 s;
numerical fixture RSS≤774.602 MiB,not isolated client memory;64 MiB references
retained. This is not a full FFT/database. Leading CPU candidate now has an
[explicit per-client runtime option](../experiments/streaming-runtime-arithmetic/report.md);
ordinary native build,portable/clmul owners coexist,availability/model keys explicit.
Runtime integration validation passed; API defaults remain unchanged.

Per-client runtime arithmetic integration **96891 verified**:
[results and resource evidence](../experiments/streaming-runtime-arithmetic/report.md#verified-result96891).
CPU row/column callback aggregates fell 46–49% at actual s17/s18 vector lengths;
GPU timing was essentially unchanged. Independent Go/Horner, full inverse and
CPU/GPU hashes, mixed owners and tiny canonical CPU/GPU output passed. Controller
4 min 37.428 s; fixture RSS at most 667.36 MiB, owned GPU 198.138 MiB (context
extra). These are component measurements, not full encoding times. The maintained
[RAM forecast table](encoding-budget-forecasts.md) now compares explicit CPU
portable/clmul choices with separate assumptions for native phase share and cache
interaction. No new full-size validation or automatic default promotion.


Completed decision-changing measurement: [coupled arithmetic/cache interaction96893](../experiments/streaming-coupled-arithmetic/report.md#verified-result96893)
on CPU/GPU passed under unchanged bounded admission. Existing full s17 results
remain measured anchors; full s18 encoding remains unrun. No additional full
end-to-end benchmark was needed at each RAM allowance.


**Coupled arithmetic/cache96893 verified:** all CPU/GPU correctness, paired
hashes, logical-I/O/resource and ordinary-build dispatch checks passed.
[Component results](../experiments/streaming-coupled-arithmetic/report.md#verified-result96893):
CPU coefficient component14–17% faster with/without cache; GPU arithmetic
unchanged (one total difference arose from transpose/storage variation).
Controller6 min37.730 s; numerical RSS at most403.980 MiB, owned GPU14.138 MiB,
context extra. These are small synthetic components, not new full-size rows.
The [conditional forecast reference](encoding-budget-forecasts.md) retains its
phase-share sensitivities and now links the completed interaction audit.
Next: [metadata-only Taylor transfer audit](../experiments/streaming-taylor-transfer/report.md)
at real s17/s18 schedules, plus CPU/GPU snapshot correctness. No full-size encoding
or material memory/time trade-off is being adopted.

Taylor transfer audit **96906 passed** under unchanged bounded admission;
[verified counts/resources](../experiments/streaming-taylor-transfer/report.md#verified-result96906).
Potential input-payload reduction40.31%/40.42% at s17/s18 is not a measured runtime
gain. Previous full-size measurements and forecast values remain unchanged.


**Taylor transfer audit96906 verified:** [exact counts and evidence](../experiments/streaming-taylor-transfer/report.md#verified-result96906).
CPU/GPU metadata and numerical correctness passed. Retaining the source union
could reduce Taylor input payload40.31%(s17)/40.42%(s18); these are aggregate
traffic counts, not disk capacity or measured runtime gains. CPU avoids potential
source-slot expansion; it has no H2D. Existing private coalesced reads already
remove duplicate disk reads, so no additional disk/output saving is inferred.
No full-size encoding was run. Controller1 min26.262 s, metadata2.547 s;
metadata RSS152.516 MiB, GPU owned at most134.138 MiB,context extra.

Next is the [explicit union-window prototype](../experiments/streaming-taylor-union/report.md)
on both CPU/GPU, separating prefix/full schedules and timing assembly, validation,
copies,transfers and shared arithmetic. It reuses bounded buffers with at most
1 KiB transient map/kernel metadata, but indexed lookup/setup cost is unmeasured.
No automatic API default or forecast runtime change. Packed paths remain available.

Union-window CPU/GPU comparison **96918 passed** under unchanged admission;
[window measurements and limits](../experiments/streaming-taylor-union/report.md#verified-result96918).
Explicit client integration is implemented below; coupled I/O/cache and full-size
latency remain unmeasured.



**Taylor union window comparison96918 passed:**
[48 cases / 384 calls, source/reference/resource evidence](../experiments/streaming-taylor-union/report.md#verified-result96918).
True s16/s17/s18 prefix-window aggregates improve 29.5–41.1% CPU and 54.0–57.7%
GPU; full-window aggregates improve too, but absolute clocks are small and one
s16/full GPU case regresses 16.5%. These exclude private I/O/decode/full-transform
work and do not become complete encoding speedups. Controller 90.096 seconds;
numerical fixture RSS 234.250 MiB, owned GPU at most 11.069 MiB (context extra).
All target/oracle/source/error checks pass. No full-size encoding was run.

The client now supports explicit per-transform `TaylorSnapshot` and CLI
`-taylor-snapshot packed|union`, retaining packed defaults. Union requires coalesced
reads and an explicit native backend callback; exact model keys remain separate.
Existing staging reservations, disk/output and device caps stay unchanged.
At most 1 KiB transient map/kernel metadata is covered by backend reserves.
[API/CLI usage](streaming-client.md#explicit-taylor-snapshot-selection).
Next: [complete coupled coefficient I/O/cache comparison](../experiments/streaming-union-client/report.md)
on CPU/GPU, plus tiny independent canonical outputs. Do not change full-size
forecasts or automatic selection prices before applicable measurements.

Configurable-client union/packed CPU/GPU I/O comparison **96922 passed**;
[verified correctness, phases and resources](../experiments/streaming-union-client/report.md#verified-result96922).
[Conditional Taylor-only prices](encoding-budget-forecasts.md) now preserve geometry
transfer sensitivities and packed alternatives. No full-size result/default promotion.


### Phase-aware union forecasts (STREAM-114)

[96922 verified evidence](../experiments/streaming-union-client/report.md#verified-result96922)
passes 16 CPU/GPU coefficient cases, tiny independent mixed Prefix/Full canonical
outputs, wide private-field/cache paths and exact configuration/resource checks.
Controller 5 min 58.702 s; numerical RSS at most 483.754 MiB, owned GPU 14.138 MiB,
context extra. Taylor improves consistently; unrelated transpose variation is not
priced as a union effect. The [maintained RAM table](encoding-budget-forecasts.md)
now compares supported explicit union and packed options, using field/backend-
matched Taylor response, stated transfer fraction and zero/full sensitivities.
Current s18 complete-cost scenarios are 69.94–73.50 hours CPU / 24.61–27.86 hours
compact GPU across 16–64 GiB RAM. These remain conditional hypotheses; native-file
union, portable CPU-union and s16 union complete prices are unknown. No extra
principal buffers, disk capacity, device cap or new full-size validation is claimed.


Next bounded component: [existing codec policies under union/clmul](../experiments/streaming-union-codec/report.md).
Compare Go, native-both and native-decode/Go-encode with actual byte I/O/cache
on CPU/GPU. This reuses verified kernels rather than repeating their sweep or
launching full databases. No new public mode, forecast gain or resource capacity
is claimed before results.

Existing codec comparison **96926 passed** within unchanged admission;
[verified evidence and policy decision](../experiments/streaming-union-codec/report.md#verified-result96926).
Current full-size measurements and conditional forecast08 remain unchanged.



**Existing-codec study96926 verified:** [24 cases, source/call/resource evidence](../experiments/streaming-union-codec/report.md#verified-result96926).
Go/native-both/native-decode policies pass independent CPU/GPU coefficients, byte
I/O/cache and actual callback proofs. Native conversion reduces Taylor roughly
5–8% CPU / 18–20% GPU, but complete means vary with transpose and neither native
policy wins universally. Go remains default; no new full-size forecast gain.
Controller 8 min 22.389 s; numerical RSS at most 457.715 MiB, owned GPU 14.138 MiB,
context extra. No extra principal buffer, device allocation, logical I/O or disk
layout. Profiles/references retained.

The client now has explicit `FieldCodec` / `-field-codec` choices, shared across
CPU/GPU; [usage](streaming-client.md#explicit-private-field-codec-selection).
They affect wide five-byte private FFT-word conversion, preserve generic narrow
conversion and canonical output, and have distinct model/source-binding keys.
[Focused integration gate](../experiments/streaming-codec-client/report.md) checks
wide execution and independent canonical output/recovery without repeating the
performance benchmark. Existing Go defaults, fitting alternatives and forecast08
prices remain unchanged pending applicable calibration.

Focused explicit codec client integration **96928 passed**: all six CPU/GPU
policy groups,24 canonical outputs/recoveries,36 wide coefficient/cache checks,
and subsequent ordinary Go replay of all24 actual commits. Controller92.062 s;
numerical sampled RSS156.410 MiB, owned GPU6.144 MiB(context extra), four CPU
cores/one H200/16 GiB requested RAM on HPC. [Evidence](../experiments/streaming-codec-client/report.md#verified-result96928).
Go remains default; current complete-cost forecasts are unchanged.


Next: [explicit codec forecast cohorts](../experiments/streaming-codec-forecast/report.md)
passed across16–64 GiB RAM budgets,using existing CPU/GPU evidence and zero new
GPUs. The main table now reflects those conditional prices; no full encoding run
was added.

The offline codec comparison **97028 passed** all432 scenarios,135 Go controls,
27 zero-gain controls and96 combined config replays; controller84.993 seconds,
peak compilation RSS385.688 MiB:
[receipt and scope](../experiments/streaming-codec-forecast/report.md#submission97028).
Four CPU cores,16 GiB requested RAM,zero GPUs on HPC; the main s18 projection row and RAM table now include conditional codec prices;
API defaults and measured full encoding records remain unchanged.

Shared configuration-selection gate **97030 passed**:
[scope/evidence](../experiments/streaming-config-selection/report.md#verified-result97030).
Both actual CPU/GPU outputs and30 retained selections pass; the main table uses
that selection envelope,with raw97028 prices retained separately. No full-size run added.


[Bounded actual-width row/column phase costs97032](../experiments/streaming-vector-phase/report.md#verified-result97032)
now separate private I/O/layout and callbacks. Next compare the existing native
layout at these lengths;no full-size encoding is submitted by either probe.

Actual-vector phase comparison **97032 passed** all32 cases/128 phases:
[phase costs and evidence](../experiments/streaming-vector-phase/report.md#verified-result97032).
CPU warm-phase callback share93–94%,selected CPU phase44–47% lower;GPU host layout
62–66% of aggregate selected phase. No full-size result;the current table retains
the50% full-workload native-share scenario pending qualified repricing.

Actual-width native-layout comparison **97034 passed**:
[64-MiB benefit,8-MiB regressions and full evidence](../experiments/streaming-vector-layout/report.md#verified-result97034).
Matched64-MiB layout savings now enter the separate verified97080 forecast scenario;
scalar defaults and legacy controls remain. [Current RAM table](encoding-budget-forecasts.md).


Next [phase-informed cost/selection replay](../experiments/streaming-phase-forecast/report.md)
uses zero GPUs and existing measurements. It preserves legacy controls,prevents
cache/arithmetic double counting,and prices only matching64-MiB layout. Main
complete-cost table values remain the stated legacy scenario pending verification.


Worker response **97087 passed**: [CPU/GPU phase results](../experiments/streaming-coefficient-workers/report.md#verified-result97087).
CPU coefficient work benefits from four native workers; shared host transpose is
less responsive. Existing four-worker full-cost projections stay unchanged.
Next: [blocked local transpose, with no added buffers or I/O](../experiments/streaming-square-transpose/report.md),
validated against the earlier loop on both backends before claiming a complete gain.


Shared transpose **97090 passed correctness**: [paired CPU/GPU results](../experiments/streaming-square-transpose/report.md#verified-result97090).
Local loops improve with zero allocations, but complete coefficient timings are
mixed, including CPU regressions. **No complete-cost forecast gain is credited.**
Next: [shared host storage/conversion clocks](../experiments/streaming-transpose-storage/report.md),
with production clocks disabled and larger-tile RAM costs explicit.


Shared storage diagnostic **97094 passed**: [phase/allocation evidence](../experiments/streaming-transpose-storage/report.md#verified-result97094).
Compact row transfers allocate roughly320 MiB more temporary data per measured
forward/inverse pair than native files. This is cumulative allocation, **not RAM
required by the client**. Next: [phase-owned conversion buffer reuse](../experiments/streaming-transpose-buffer/report.md),
with the existing maximum-transfer footprint and paired CPU/GPU validation.
Complete s18 runtime projections remain unchanged pending applicable evidence.


Conversion-buffer validation **97098 passed**: [allocation/runtime/RSS results](../experiments/streaming-transpose-buffer/report.md#verified-result97098).
Cumulative Go allocation falls81–82% on both backends; complete runtime is mixed
and sampled peak RSS rises455→477 MiB. No full-size speedup or RAM saving is claimed.
Next: [same-code shared/local workspace comparison](../experiments/streaming-workspace-filesystem/report.md)
before further loop tuning. Current complete-cost projections remain unchanged.


Workspace comparison **97101 passed**: [same-code CPU/GPU shared/local results](../experiments/streaming-workspace-filesystem/report.md#verified-result97101).
Warm local XFS reduces bounded coefficient time42–52% CPU and69–82% GPU,mainly in
transpose I/O. **These ratios are not full s18 speedups.** Current complete-cost
tables retain their shared-NFS workspace basis;local cache curves are not calibrated.
Next: [actual-stride local tile I/O](../experiments/streaming-local-stride/report.md)
with warm and private-file eviction advice within existing resource limits.


Actual-stride local probe **97103 passed**: [phase timings and cache caveats](../experiments/streaming-local-stride/report.md#verified-result97103).
At s18 spacing,40-MiB reads average34 ms warm versus419 ms after accepted private-file
cache advice. Next: [experimental1/4/16 in-flight row reads](../experiments/streaming-local-reads/report.md).
No production concurrency/default change;NFS-based budget forecasts stay separate.


Local-workspace transpose-only sensitivities(no extra cache;all other historical
costs held fixed) are s17 CPU14.13/16.35 hours and GPU5.74/7.96 hours,warm/advised-rate;
s18 CPU59.77/68.54 hours and GPU24.40/33.17 hours. These are **not full-run results,
bounds or best-RAM predictions**. Prefix shuffle and locality transfer remain
assumptions;[separate table,ledger and limits](encoding-budget-forecasts.md#local-transpose-only-sensitivity-without-extra-cache).
No full s18 encoding has been run.


Concurrent-read probe **97113 passed**: [actual-stride1/4/16 timings](../experiments/streaming-local-reads/report.md#verified-result97113).
At s18,four readers reduce warm40-MiB reads32→9 ms;16 reduce advised reads425→71 ms.
[Explicit production transpose readers](../experiments/streaming-transpose-readers/report.md)
now admit extra host storage and retain serial defaults;paired CPU/GPU validation
is pending. No new full-encoding forecast gain is priced from these I/O ratios.


**97172 reader integration passed**,including CPU/GPU full bounded coefficients,
native cache and race checks. The local config generator now compares admitted
serial/4/16 policies. Qualified32-GiB local s18 estimates are CPU59.57/GPU24.20 hours
with warm rates or CPU65.77/GPU30.40 hours with advised-read rates;no extra application
cache and hypothetical transport. These are **not full-run results or universal
RAM-optimal predictions**. [Current local table,resources and model limits](encoding-budget-forecasts.md#local-generator-with-validated-reader-choices).
Main NFS prices and measured s17 outputs remain unchanged;full s18 encoding is unrun.


The[combined streamed application entry](streaming-client.md#single-selection-and-encoding-entry-point)
now selects/reports under caller RAM,disk,CPU and GPU-device limits,creates a fresh
workspace and delegates to the existing encoder/upload contract. It changes no
measured runtime,model price or storage requirement. Focused orchestration tests
reuse existing numerical evidence;no new scaling measurement was needed.
