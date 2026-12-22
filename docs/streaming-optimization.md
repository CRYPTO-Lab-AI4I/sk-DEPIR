# Streaming encoding optimization plan

Phase-informed forecast replay **97080 passed**:[controls and evidence](../experiments/streaming-phase-forecast/report.md#verified-result97080).
Four-worker NFS reference predictions at16–64 GiB RAM are **61.03–62.49 hours CPU**
and **22.77–25.71 hours GPU-assisted**;these are not full encoding measurements.
The[RAM table](encoding-budget-forecasts.md) retains the legacy scenario separately.
[Worker-aware local CPU/GPU projections](encoding-budget-forecasts.md#worker-aware-local-projections)
now cover4/8/16 CPU choices separately;these are hypotheses,not full measurements.


## Maintained workflow boundaries (STREAM-142)

The[implementation map](implementation.md) now identifies maintained APIs,kernels,
transport,commands and models. MPI transport is in `encoding/liftrs-mpi`;client
configuration/profile code and sealed data are in `tools/encoding_config`.
Runtime imports/normal model generation need no experiment tree. Historical paths
are thin compatibility shims;measurements and source pins remain intact. Exact
numeric controls and ordinary/native/MPI build/selection checks validate extraction,
with no numerical/default change or new GPU/multi-node benchmark. Independent
references and useful configurable paths remain available. Full s18 jobs keep
sourcebc20bf9d and are not monitored or altered by this refactor.

## Full s18 integration (STREAM-140)

User decision:launch full streamed-input GPU encoding and a parallel CPU-only
run. Input preparation97915 passed (31 minutes28 seconds);97916 (CPU)/97917
(GPU) outcomes await their notices. Their preparation dependency is satisfied. [Exact runner,resources and validation](../experiments/streaming-s18-full/report.md).
One delegated preparation publishes trusted4-MiB chunk manifests and the shared
seed71 packed database. CPU16 and one-H200/4-host jobs depend only on preparation,
then can run concurrently. Both stream NFS inputs/output and use local SSD work;
no provider/network performance claim. Exact profile-backed configurations and
2-GiB planned payload cap are checked before full work. Generous100-hour cutoffs,
profiles,counted progress and independent output readback remain enabled.

This targets the material full-size integration uncertainty left after97901,
not another RAM grid. No unfinished-transform resume exists;partial local work is
retained but cannot automatically restart. Runtime/host/SSD contention and failure
limits remain explicit. Small readiness checks suffice;full GPU checks occur in
its admitted allocation. Compare output hashes after both jobs complete. No
permutation/masking or provider-specific adapter is added. Laptop task stays open
for the user later and does not block this HPC validation.

## Portable hardware calibration (STREAM-138)

User decision,December21,2026:implement short portable calibration and reasonable
interpolation now;record a laptop validation task for the user later. No exhaustive
hardware/RAM matrix or new full database benchmark is required.

1. **Implemented:** reuse CPU/optional GPU callbacks in `pir-calibrate`,plus copy
 and workspace I/O probes. Profile shape,source revision,sample medians,proof
 digests,resource caps and skipped coverage are saved. Native C++ is required for
 probes;ordinary client builds remain CUDA-free. Record setup/validation separately
 from component clocks and retain HPC CPU profiles.
2. **Implemented:** normalize the existing HPC phase model using matching profiles;
 interpolate worker service in inverse worker count only within measured endpoints.
 Preserve source controls,explicit residual/Taylor transfer assumptions,unknown
 coverage and caller transport rates. Reuse exact RAM/device/disk/worker admission
 and shared selection. Offer profile-backed RAM4..1024 GiB/CPU1..16;this range is
 planner input coverage,not demonstrated full-run feasibility or every resident path.
3. **Passed97901:** the bounded paired HPC collector/reference and metadata selection
 replay passed inside the existing16CPU/oneH200/16GiB-host/512MiB-device envelope.
 All43 points,CPU/GPU proofs and14 selections/six compute-cap previews verified.
 The [published reference/resources](../experiments/streaming-hardware-calibration/report.md#verified-result97901)
 close this gate:81.853 seconds calibration,170.986 seconds workflow,358.461 MiB
 numerical RSS/102.138 MiB owned GPU peak. This is not full s18 encoding. No more
 HPC job is required for this step.
4. **Open,later,user:**[run the laptop task](tasks/laptop-calibration.md),CPU first,
 optional compatible NVIDIA GPU. Record hardware/power/storage and one useful
 intermediate/held-out component only if it could change the choice. Small client
 correctness check when verified inputs are available;no full s18 prerequisite.
5. Use resulting selections and uncertainty to decide whether another optimization
 or full s18 integration run resolves a material gap. Provider-specific upload,
 secret permutation/masking and unsupported GPU APIs remain outside this step.

[Collector,normalization assumptions and exact validation status](../experiments/streaming-hardware-calibration/report.md).
Cross-hardware performance stays projected until target evidence is recorded.

## Active delivery plan (STREAM-130)

User decision, December18,2026: **bundle implementation and validation; stop the
chain of isolated tuning/forecast jobs**. The immediate deliverable is a coherent
local-storage streaming configuration and selection flow using existing evidence.
The historical work below remains provenance,not a queue of new prerequisites.

1. **Finish one configuration flow.** Reuse the current range-client API,resource
   planner and selector. Generate explicit CPU-only/optional GPU local-storage
   projection configurations from existing anchors and phase evidence,with caller
   RAM,private-disk and transport limits. Keep storage-state assumptions separate;
   never rank a warmer assumption as a faster implementation. Preserve explicit
   flags and uncertainty. Do not invent local cache curves or arbitrary-hardware
   speedups;extra RAM may remain unused when its benefit is unknown.
2. **Existing integration gate closed.** Job97172 passed CPU/GPU coefficient,
   native-cache and race checks. Serial/4/16 choices are now bundled into the same
   local config generator with exact admission and partial tile-read cost transfer.
   No new tuning/forecast job is required. Resolve future actual correctness
   failures,but do not add runs automatically for small/noisy timing differences.
3. **Deliver and report coverage.** Publish usage,selected options/resources,
   projections and unknowns in the main references. Use focused local metadata/
   configuration checks and existing CPU/GPU output evidence. A new measurement
   needs a named decision that existing evidence cannot resolve and a result that
   could materially change implementation,resource choice or feasibility. Bundle
   related numerical changes into one paired validation when needed. Full encoding
   is justified only by substantial integration uncertainty,not every RAM point.

Broader laptop/consumer-GPU calibration is later work,not a prerequisite for this
HPC-based deliverable. Secret permutation/masking and provider-specific upload
remain deferred. No claim of universal fastest selection or completed s18 encoding.

**Current delivery:** [local configuration generator](../experiments/streaming-local-config/report.md)
exports trusted projection configs for the existing shared selector. CPU and optional
GPU are comparable within one explicit local-storage scenario. Current export offers
serial/4/16 readers and existing serialized pipeline caches,with no-cache retained.
STREAM-133 adds an explicit read-only cache-cost hypothesis: preparation and final
flush are charged; arithmetic and cached-write gains remain unknown. Both CPU/GPU
configurations pass focused planning checks at16–128 GiB. Warm local scenarios
retain no-cache because this model predicts a regression;advised-read scenarios
select bounded cache with modest benefit. [Tables and uncertainty](encoding-budget-forecasts.md#local-ram-selection-with-explicit-cache-costs).
No new scheduler job was needed.

**Remaining toward the broader goal:** improve computation and I/O scheduling beyond
this read-cache model,and cover additional worker counts/native RAM representations
before pricing them. Do not equate four-worker streaming forecasts with the32-worker
resident endpoint or require a benchmark at every RAM point. Existing numeric cache
and transport implementations are reused;only changed numerical behavior needs new
paired correctness validation. Measure a missing component only when its result
could change the selected implementation or feasibility. Consumer calibration and
full s18 execution remain unmeasured,not automatic prerequisites for further code
improvement. There is no pending job or resource approval for STREAM-133.

**STREAM-134 implementation:** native RAM final serialization now honors the
selected codec,and successful native conversion avoids the per-call diagnostic
allocation. [Focused evidence](../experiments/streaming-workspace-codec/report.md)
includes a tiny wide-field CPU coefficient oracle and GPU host-policy propagation.
No full CPU/GPU database run or new numerical GPU job was needed. Native RAM remains
optional and unpriced in the local generator;its equal-budget coverage trade-off
still matters. Whole-encoding speedup is unmeasured.

**Resolved decision,STREAM-135:** one [current-codec native-RAM comparison](../experiments/streaming-native-cache-policy/report.md)
uses existing CPU/GPU coefficient machinery and admitted resources. It compares
equal RAM,equal coverage and full endpoints under the modern policy. Older native
results cannot price that combination. This replaces speculative native-mode
promotion;97538 passed all24 cases. Keep serialized partial RAM;native full coverage
won at60% greater cache RAM. Local/full-size prices are not inferred from that
small-domain ratio. Next assess useful worker-count coverage beyond four with
bounded coefficient and true-width callback operations,not full database runs.

**Verified STREAM-136,job97677:** [one4/8/16-worker suite](../experiments/streaming-worker-scaling/report.md)
combines all coefficient phases with actual s17/s18 row/column vector callbacks.
Production already supports explicit worker counts;this adds no numerical kernel.
The comparison used16 allocated cores while GPU/host/storage/time limits stayed
within the admitted envelope. Local parser/reference/proof checks pass. User admitted
the16-core request and job97677 was submitted. 97677 passed all coefficient and actual-width proofs. Use measured CPU phase
responses with admitted scratch/core counts;retain four GPU host workers because
its callbacks stayed flat. Do not copy complete warm-NFS sample ratios or launch
full benchmarks for each RAM point. Worker-aware export is now implemented without new numerical jobs. The caller
can offerCPU4/8/16 within its admitted cap;GPU retains4. Row/column callback floors
and residual Taylor receive explicit partial worker response,while other costs stay.
Exact memory/compute admission,smaller alternatives and library defaults remain.
[Usage,evidence and conditional costs](../experiments/streaming-local-config/report.md#worker-aware-selection-stream-137).

## Complete-client models and modest RAM budgets (STREAM-100)

The goal is the fastest supported mathematical encoding for a client's available
RAM and compute, with verified streamed inputs and generic streamed output. Start
with the HPC reference environment; broader hardware calibration follows once
complete predictions and choices are useful there. Prioritize clients with more
than 16 GiB but far less than a fully resident database. A 32- or 64-GiB client is a
first-class target, not an unspecified interval between the low-memory endpoint
and a multi-hundred-GiB server. This ordering supersedes earlier next-step language
that would put another isolated optimization ahead of complete cost coverage.

### RAM and compute grid

Use total client RAM allowances, not just numerical cache sizes. Preserve 8/12/16-GiB
baselines where the planner admits them; the immediate detailed grid is
**16, 24, 32, 48 and 64 GiB**, with 24–64 GiB the priority. Add 20/40-GiB points or the
nearest fitting boundary when a tile/cache/output choice changes there. Add
80/96/128 GiB as a secondary bridge; 256/512 GiB and fully resident cases provide
context rather than displacing the modest-client work. An enumerated allowance
is not demonstrated feasibility or an experiment allocation.

| Total host RAM allowance | Investigation and expected deliverable |
|---|---|
|8/12/16 GiB | Keep admitted low-memory alternatives; separate measured s17 process RSS from unmeasured s18 total memory. Establish each model's baseline/headroom. |
|24 GiB | Find whether remaining RAM after reserves crosses a full s16 native-workspace threshold; compare the faster fitting mode with the 16-GiB baseline. |
|32 GiB | Model extra private caching versus larger tiles/batches/output buffers; do not assume that assigning all extra RAM to one cache is fastest. |
|48 GiB | Compare independent prefix/full allocation and persistent serialized/native workspaces; test only missing components that could change the winner. |
|64 GiB | Evaluate larger partial s17/s18 workspace coverage and s16 full coverage; report where arithmetic, packing, transfers or output limit further gains. |
|80/96/128 GiB | Secondary threshold analysis, especially serialized s17 coverage.128 GiB total cannot automatically hold a 128-GiB native cache plus other costs. |
|256/512 GiB and resident endpoints | Context and threshold checks; label unvalidated modes and retain worker-count/layout differences.512 GiB total does not automatically admit a 512-GiB cache. |

Fix **four CPU workers** for the primary CPU-only and GPU-assisted comparisons;
GPU reference is one HPC H200 with owned allocations and context reported
separately. Host RAM and VRAM are independent limits. Compare8/16/32 workers only
as a separate compute axis with calibrated or explicitly projected costs. The
32-core resident s17 result must not masquerade as a memory-only speedup over a
four-worker streaming result. Consumer GPUs remain projection targets until
measured; no CUDA requirement is introduced for CPU-only clients.

For each candidate, derive usable cache from the existing complete resource plan:
`total RAM - runtime/GC/OS reserve - source caches/digests - transport/upload buffers
- simultaneous numerical/output buffers and backend metadata`. Use phase lifetimes
and the maximum simultaneous footprint; do not sum nonoverlapping allocations or
charge a shared pool twice. Distinguish application-controlled cache from OS file
cache; old low-RSS HPC runs do not demonstrate the same performance with little
physical memory on a laptop. Make headroom assumptions explicit scenario inputs,
with sensitivity checks, rather than silently converting total RAM into cache.

For orientation, the shared full-array coverage thresholds alone are:

| Code size | Serialized byte-field workspace | Native arithmetic-word workspace |
|---|---|---|
|s16 |16 GiB |16 GiB |
|s17 |80 GiB |128 GiB |
|s18 |320 GiB |512 GiB |

These are one-workspace payloads, not complete-client RSS, admission thresholds or
traditional resident-encoder memory. They explain why24–64 GiB may enable full
s16 coverage yet only partial s17/s18 coverage. At s18, native RAM uses8 bytes/value
versus5 serialized bytes; equal-RAM and equal-coverage comparisons answer different
questions. Crossing a full-workspace threshold can matter more than a smooth
cache-percentage extrapolation. Even if all 64 GiB were cache, it would cover at
most 12.5% of the s18 native workspace or 20% of its serialized workspace; real
coverage is smaller after reserves and other live buffers. Pipeline/native lifetime measurements must stay
separate from independent per-transform serialized curves.

### Ordered work and acceptance gates

1. **Build complete CPU/GPU forecasts from existing evidence.** Assemble s16–s18
   candidates across the primary RAM grid, holding compute fixed. Compare field/
   record packing, private disk reuse, tile/vector/fusion limits, independent caches,
   persistent serialized/native workspaces and output buffering where implemented.
   Use coupled-coefficient profiles for pipeline lifetimes and independent FFT
   curves only for matching lifetimes/geometries. Include backend/setup, source
   checks, all numerical stages, private read/write/flush, output ordering/packing,
   upload and commit. Count nested clocks once. Separate reusable preparation from
   per-database encoding and expose download/upload/verification assumptions.
   The model output must name measured components, interpolations, projections and
   unknowns. Keep unimplemented designs separate from selectable modes.

2. **Check forecasts against existing complete runs.** Reuse independent s16/s17
   CPU/GPU endpoints and small complete-client cases. Compare timing boundaries,
   workers, field width, geometry, storage/cache state and implementation revision
   before comparing totals. Use held-out configurations where compatible; an exact
   anchor matching itself is not independent prediction validation. Report phase
   residuals and sensitivity to storage throughput, transport latency and headroom.
   No full encoding is required at every RAM point. Run a targeted microbenchmark
   only when its missing cost or uncertainty could change a candidate's admission,
   recommended mode, or achievable-latency conclusion. Before any such job, write
   which decision it resolves and reuse current resource admission; larger budgets
   still require agreement. Validate shared changes on both backends as applicable.

3. **Extend useful automatic selection coverage.** Feed supported forecasts into
   the existing RAM ranker and reusable client configuration. No new encoder or
   selector architecture is needed. Derive plans from caller RAM/headroom/compute/
   device/disk/transport constraints and retain explicit mode flags. Report the
   chosen path, resource ledger, predicted complete latency, provenance/uncertainty
   and unranked alternatives. Unknown cost is not zero, and optimistic scenarios
   are not calibration. Where plausible cost intervals overlap, report that the
   ordering is uncertain and retain the known fitting alternative; request another
   measurement only if resolving it affects the practical decision. Use offline
   selection/replay tests instead of repeating numerical encoding at every point.

4. **Optimize the bottleneck of the recommended paths.** Rank the remaining
   complete-time contributors for CPU-only and GPU-assisted clients separately,
   especially at24/32/48/64 GiB. Decide among arithmetic/packing, larger useful
   batches, private layout/cache lifetime, CPU parallelism, transfers and output I/O
   using their complete-time opportunity and resource cost. Reuse component
   measurements and prototypes before adding complete runs. Introduce a new full
   encoding benchmark only when it removes substantial uncertainty that kernels
   or existing endpoints cannot address. A slower memory-saving mode stays
   explicit and optional whenever the faster validated mode fits.

Broad local hardware auto-calibration is subsequent work. First produce useful
HPC recommendations with known assumptions; do not claim a universal optimum or
consumer runtime from these reference curves. Storage-specific upload and secret
permutation/masking remain deferred under the existing scope.

### Required results and maintenance

Publish a readable CPU/GPU comparison for **s16, s17, s18 ×16/24/32/48/64 GiB**;
include other admitted baseline/threshold rows where informative. Each row gives
workers/GPU, mode, total RAM allowance, principal buffers/cache, headroom, owned VRAM
and context assumption, peak private disk, tight output extent, source-transfer
volume, setup/encoding/transport/complete time and evidence/uncertainty. State units
and label planned versus measured memory. Include the native-versus-packed disk
choice and its latency cost; streamed output does not remove random-access scratch
or allow subtracting final output twice from an already combined peak.

Use the [primary scaling reference](encoding-status.md) for maintained recommendations
and link the exact models/evidence. Retain s19–s20 as exploratory rows. Keep
s18 preprocessing completion separate from encoding status. Current ~87-hour CPU
and ~26–30-hour GPU low-memory encoding figures remain rough HPC projections;
16–64-GiB per-budget runtimes are not yet established. Earlier conversational
full-cache/resident scenarios are illustrative assumptions, not measured large-RAM
calibration or suitable job deadlines. No numerical claim/default/resource cap is
changed by adopting this plan.

### Implementation evidence (STREAM-101)

[Complete forecast study](../experiments/streaming-complete-forecast/report.md)
is prepared:exact shared resource/traffic plans plus explicit coupled-coefficient
coverage hypotheses,stage scaling and transport scenarios. It holds four workers
fixed,includes24–64 GiB with headroom sensitivity,and keeps independent-transform
and pipeline lifetimes separate. No target-RAM speedup or new full-size result
is claimed by exporting a model;projected configurations require explicit opt-in.

## Baseline and measurable goals

Latest independently verified compact/coalesced s17 baseline: CPU94945/audit95009
**20 h38 min1 s,2.205 GiB sampled RSS,zero GPUs**; GPU94946/audit94972
**7 h0 min7 s,2.320 GiB RSS,259.138 MiB owned GPU**. Both used4 CPU workers and
80 GiB work including34 GiB output. Resident CPU76645 used427.845 GiB RSS and
32 cores for1 h45 min11 s; different cores/schedule prevent isolating a RAM factor.
The following s16 results retain their historical component provenance.


Historical comparison: [full s16 pair94839/audit94855](../experiments/streaming-s16-blocks/report.md#verified-result94839-after-audit94855):
explicit GPU blocks encoded in **3117.731 seconds (51 min58 s)**, four CPU workers,
one H200,1433.102 MiB sampled process RSS,257.569 MiB owned GPU allocation,
20 GiB work and8 GiB tightly packed output. Same-source CPU blocks took3990.755
seconds (1 h6 min31 s),**21.9% lower encoding time** when selecting GPU blocks in that pair.
Historical94755 small batches took4710.514 seconds before bulk native I/O;
retain that provenance but do not attribute every cross-run change to one factor.
Keep small batches and explicit mode selection. Earlier CPU streaming measurement
[s15:3238.081 seconds (53 min58 s)](../experiments/streaming-s15-cpu/report.md#verified-result-94713).
Resident s17 is a different architecture,not streaming validation.

The current GPU-block s16 profile attributes36.9% of encoding wall time to Taylor,
24.0% to canonical output,13.2% to coefficient transposes,11.7% to columns,11.1%
to rows and1.6% to pointwise work. Remaining time is outside those named phases.
Coefficient I/O remains **1.981 TiB read +0.623 TiB written**. These are serialized
logical counters,not physical disk traffic/hardware bandwidth. Never sum nested
callback/CPU profile times into wall-time shares.

| Engineering objective | First goal | Stretch goal | Evidence required |
|---|---|---|---|
| s18 GPU-assisted encoding, four CPU workers +one commodity GPU | At most24 hours | At most12 hours | Complete verified run; H200 is the available HPC reference, consumer speed unknown |
| s18 CPU-only encoding, four workers | At most4 days | At most48 hours | Complete verified run, no CUDA dependency |
| Client RAM | Preserve admitted low-memory paths and model16/24/32/48/64-GiB clients,prioritizing24–64 GiB | Extend useful calibrated selection across larger allowances | Measure process/cgroup memory and file cache;allowances/planned cache are not measured peaks |
| GPU memory | Stay within512 MiB owned allocations plus separately reported driver/context | Preserve a practical small-VRAM backend | Measure allocations, context and transfer staging, not just kernel arrays |
| Working disk | Do not exceed native512 GiB or explicit packed384 GiB at s18 | Remove a material file/pass without recomputation | Complete lifetime inventory; do not count final144-GiB output twice |

These are provisional engineering targets,**not achieved full-s18 results,runtime
bounds or larger-run authorization**. The updated s18 GPU reference is **~26 hours (coarse24–80 hours)** from measured
wide-field s17 job94900: `21814.999 * 4 * (18/17) / 3600 = 25.665 hours`.
No second wide-slot factor is applied. CPU worker94945 now projects ~87.4 hours
(3.6 days), replacing the earlier4–12-day s15-based forecast; independent CPU
readback95009 passed. These are
profiled warm HPC-storage projections, not consumer-GPU/SSD/network forecasts.
[Worker evidence and independent audit status](../experiments/streaming-s17-gpu/report.md#worker-result94900-and-independent-audit).

Full s17 encoding measured6 h3 min35 s,1.352 GiB sampled RSS,259.138 MiB owned GPU,
128 GiB peak work/output. Independent audit94938 passed. Taylor accounts53.2%,
output13.5% and transpose12.7% of encoding. Halving Taylor alone would reduce
complete time by26.6% (~1.36x); under fixed shares the26-hour model becomes~19 hours.
The12-hour stretch goal also needs improvements outside Taylor. CPU flat samples
show syscalls28.7%,cgo27.2%,rankVectorRows12.1%,copies7.9%,clears6.8%; cgo includes
native/GPU waits. Next after audit: inspect redundant wide Taylor source reads and
vector preparation using this profile before choosing bounded overlap work.
No extra full s17 comparison or full s18 launch is admitted by this result.

## Concrete work packages and decision gates

The table below retains earlier implementation packages. The [active ordering](#complete-client-models-and-modest-ram-budgets-stream-100)
puts complete-model coverage and checks before additional isolated optimization.
Implement one change at a time in shared scheduling/storage or the appropriate
backend, keeping independent references. Reuse existing profiles before adding
new measurements. Bounded experiments use the already admitted small envelope;
native s17 GPU-block job94900 passed independent audit94938;extra full-mode comparisons
and full s18 budgets require separate admission.

| Order | Concrete implementation / investigation | Measurable gate and next decision |
|---|---|---|
| 0 —current priority,STREAM-079 | Build on existing memory/schedule options: shared budget planner, resource catalogue, complete small CPU/GPU integration, then fixed-core representative RAM points. | Same encoder and canonical output; explicit options/headroom; distinguish planner capacity from measured time. See spectrum plan below. |
| 1 — bounded pass94775; integrated in verified94839 | Remove per-word native file serialization on little-endian hosts. Reads retain staging and use a bulk copy after success; writes borrow the source bytes synchronously. Keep big-endian scalar conversion and compact-field validation. | Ordinary32/64-bit and short/error-I/O tests; matched full bounded forward/inverse CPU/GPU transforms at s16/s18 widths, including five-byte control. Identical hashes, calls, bytes, transfers and allocations. Measure complete transform and profile changes; claim no speedup until results. |
| 2 —bounded94940 verified;full GPU94946/audit94972 and CPU94945/audit95009 verified | From the retained profile and exact transform geometry, inventory each Taylor level: target/source words, overlapping reads, file calls/bytes, upload/return payload and CPU-fused/GPU-window time. First assess existing coalesced reads; do not rerun an indiscriminate sweep. Prototype a bounded source-window reuse/union strategy only if redundant traffic remains material. | Preserve quotient/remainder ordering, inactive prefixes/suffixes and all boundary checks. Require independently matching forward/inverse output, exact saved-byte accounting and lower complete time. Reuse the same tile when possible; separately admit additional cache/staging. Reject or keep optional if complete timing is mixed/slower. |
| 3 —94777 verified,mixed; prototype private | Audit adjacent transform/product passes and file lifetimes. Identify boundaries where a tile can feed the next operation without a write/read pair; assess a public prepared transform of fixed code data only when its client saving exceeds added download/setup/storage. | Write the dependency and byte-saving calculation before changing the schedule. Preserve inverse order, canonical placement, sibling regions, checksums and failure handling. No repeated database computation or hidden cache growth. Validate a composed product, not just isolated kernels. |
| 4 —94797,94838 and full s16/audit verified | Accelerate remaining CPU work, guided by the new profile: fixed-code Taylor arithmetic, vector layout and canonical output/tag/packing loops. Compare native CPU versus a GPU fused-block path only if that component remains material. | Keep one shared algorithm/representation and explicit backend selection. Include native setup, packing, transfers, output ordering and publication in complete timings. A new GPU kernel needs a bounded independent CPU comparison and focused sanitizer check; unchanged kernels do not need repeated broad sanitizer suites. |
| 5 —read-ahead94952 verified,no wide complete benefit | One-future-batch vector read-ahead passed race/error/correctness checks but wide CPU was flat/GPU4.83% slower with16 MiB extra principal buffers. Preserve synchronous default;revisit only if full-size profiles justify more work. | Introduce asynchronous buffers only with an explicit RAM/VRAM inventory, measured overlap and safe lifetime/error propagation. No concurrent mutation of Taylor sources or unbounded queues. Require complete-time improvement after synchronization and final flush. |
| 6 —94839/audit94855 verified; native s17 run94900/audit94938 verified | Integrate the successful changes, verify full s16 output/recovery, then advance admitted s17 and s18. | Use the same immutable input/code/reference with source/plugin seals. Save every phase/profile before later phases. Update the primary scaling table and projections after each relevant result. Do not spend a multi-day allocation merely because capacity fits. |

Orders2–5 are conditional: reprioritize from measured complete costs, rather than
finishing every speculative branch. A useful component goal is at least 10% lower
complete representative-transform latency or a substantial exact byte reduction;
that is a triage target, not a significance test. One fixed-order pair is only a
screen. If noisy/mixed or unchanged phases move, do not claim a general gain or
promote a tuning default; repeat only the affected matched case when necessary.
Before a full-size promotion seek an end-to-end gain, retaining all regressions.

## Resource and trade-off ledger

| Change | RAM / GPU memory | Computation / transfers / disk | Runtime decision |
|---|---|---|---|
| Native I/O candidate | No additional planned buffers; read staging retained | Removes per-element native serialization and a write-side staging copy on little-endian hosts; identical file/GPU traffic and storage | Native bounded CPU/hybrid improved; compact control mixed near-flat. Full encoding benefit unmeasured |
| Source-window reuse/coalescing | Prefer existing tile; any extra staging must be planned | Fewer redundant reads, possible host gathering/copy work; kernel layout may need a separate design | Existing coalesced option had mixed complete times; never assume byte savings imply speed |
| Joining compatible passes | Aim for existing tile and fewer live files | Removes an intermediate write/read only where dependencies permit; no recomputation | Benefit unknown; prove saved passes and measure composed execution |
| Public fixed-code transformed data | Additional downloaded or retained public data unless it replaces another section | Less repeated client setup/transformation, extra server preparation/transfer/checksum work | Compare first use and repeated use; no new artifact is implemented by this plan |
| Native/GPU fused CPU-heavy work | Metadata/device scratch may grow; quantify per backend | May reduce CPU work but add GPU transfers/launches | Use complete hybrid latency, including setup; no assumed GPU win |
| Two-way overlap | Example: one extra 64-MiB host tile and one 64-MiB device tile, plus pinned/driver overhead; exact design unimplemented | Same useful bytes, possible queue/copy overhead; no larger work files intended | Only if measured overlap pays for extra buffers; explicit selection when budgets differ |
| Optional five-byte fields | Same native arithmetic plus conversion workspace | s18 work512→384 GiB; lower serialized bytes, extra codec work | Full-size cost unknown; keep explicit and never silently choose a slower mode when the faster path fits |

The host library cap is2 GiB and process guard12 GiB inside a16-GiB request for
current small runs. Neither is a validated s18 physical-memory minimum. Metadata,
CUDA context, allocator retention and page cache need separate reporting. Do not
reduce safety headroom to fit a candidate. The native I/O change has no new
allocation or arithmetic/storage trade-off, so it requires no new tuning option.

## Storage, estimates and validation boundaries

At s18 the packed plaintext is34.157 GiB, required public encoding artifact572.723
GiB and tight output 144 GiB. Work including output is512 GiB native or384 GiB
explicit packed. A client retaining the whole artifact/input needs about 1.31 TiB
native or 1.16 TiB packed with 20% headroom; a duplicate benchmark oracle is extra.
The range API now avoids complete local artifact/input/output copies while
retaining intermediate transform work. Generic transport passed small CPU/GPU
integration95770; HTTP input is implemented with its own validation pending.
Evaluate network latency/transfer volume separately before claiming full-size
remote-client feasibility. Upload remains generic until storage is chosen.

Update the runtime model using full measurements at each width boundary, not
bounded kernel throughput alone. Include setup/loading/checksum/recovery and
publication separately from numerical encoding. Current projections exclude
network transfer. Keep all caches and profiles; preserve strict output digests,
ordinary-build recovery and field padding checks. Full s18 streaming runtime,
physical memory, commodity SSD and laptop/consumer-GPU timings remain unmeasured.

First candidate and exact bounded validation/resource plan:
[streaming-native-io](../experiments/streaming-native-io/report.md). No full s17
or s18 allocation is authorized by this document. Jobs over30 seconds are handed
off with progress logs/results and completion notification, without agent polling.


## Progress: verified native I/O and next source-read gate

[94775 verified](../experiments/streaming-native-io/report.md#verified-result94775):
native complete CPU transforms improved5.1% at s16 and10.7% at s18; hybrid11.5%
and23.5%. Compact control CPU0.9% slower/hybrid0.4% faster; retain these figures,
not an assumed universal win. Same file/callback/GPU work and planned buffers.
Full s18 model remains unchanged; do not multiply bounded gains into it.

Step2 starts with [existing coalesced reads at current1M-word batches](../experiments/streaming-taylor-sources/report.md):
extra4/8 MiB staging at s16/s18, with lower redundant read bytes but scatter-copy
cost. No new ABI/kernel/default or recomputation; same GPU transfers and disk.
Measure exact source traffic and complete CPU/hybrid native/compact transforms
before developing a new source layout. Mixed results keep this setting optional.


## Source-read decision and compatible-pass implementation

[94776 passed](../experiments/streaming-taylor-sources/report.md#verified-result94776):
source coalescing saved41–55% read bytes, but native hybrid s18 was2% slower;
compact hybrid improved9.9%. Keep the option explicit and stop another source
layout sweep for now. No full-size or statistically established gain.

Step3 identifies a safe boundary: forward-final rows → spectrum multiplication
→ inverse-first rows. The [internal composed prototype](../experiments/streaming-rows-product/report.md)
uses one row-aligned tile visit, saving2*N*stored bytes each of reads and writes.
At s18 this projects2 TiB native or1.25 TiB compact traffic removed per product;
not a runtime prediction or a disk-capacity saving. The product phase adds the
existing row-packing tile,matching the overall admitted FFT peak rather than
raising it. Heap retention,RSS and complete performance still need measurement.
No new transforms/transfer/representation/default. Ordinary32/64-bit,wide values,
rectangular/in-place/compact/order/error checks passed. Validate complete scalar
convolution and exact arithmetic/GPU/I/O work before any client integration.


## Composed-product decision and GPU-block implementation

[94777 passed](../experiments/streaming-rows-product/report.md#verified-result94777)
correctness/exact I/O savings. Native s18 CPU6.8%/hybrid5.1% faster,but other
modes regressed. Retain privately,without client promotion or another repeat
just to obtain a better-looking sample. No improved s18 ETA.

Step4 now targets measured CPU fused Taylor callbacks (~23–24% of bounded native
hybrid products). [GPU complete-block prototype](../experiments/streaming-gpu-blocks/report.md)
reuses the existing resident kernel/recurrence/metadata in one checked bounded
shard. No extra tile,host/file storage or transforms. Added transfer payload is
one upload and download per callback: bounded dimension22 adds16 MiB each way
at s16,32 MiB at s18; full s18 would add512 GiB each way per transform. Complete
benefit unknown; include validation,setup,copies/sync and kernel time. CPU blocks
stay default/reference; the test adapter explicitly selects GPU blocks.

Before timing,compare native CPU output/inverse,partial levels,irregular blocks,
validation/closed-state behavior and actual s18 metadata. Small memcheck uses
exact-length allocations so virtual-shard tail errors are visible. This is
within existing admission,not a new full-size or calibration run.


## GPU-block decision and complete-client gate

[94797 passed](../experiments/streaming-gpu-blocks/report.md#verified-result94797)
native/global36 metadata/parity/zero-error memcheck. Bounded complete hybrid
transforms improved43.4%/15.8%/13.1% for s16/native,s18/native,s18/five-byte.
Extra transfers measured exactly;no extra buffers/file traffic/storage. These
are fixed-order component results,not a full-client factor or new s18 ETA.

Implement explicit public `GPUBlocks` with false omitted/default,CPU rejection,
unchanged conservative plan and shared fixture/client adapter. [Complete s10
CLI/recovery gate](../experiments/streaming-client-blocks/report.md) precedes
full s16 performance integration. Keep CPU default during validation;no broad
new kernel sweep or repeated sanitizer for unchanged arithmetic. Full s17/s18
admission remains separate. Update full forecasts only from integration results.


## Complete client passed; measure full s16

[94838 passed](../experiments/streaming-client-blocks/report.md#verified-result94838)
full independent s10 output and ordinary recovery with explicit mode preserved.
Encoding0.778→0.710seconds,not a large ETA. Sampled RSS109.6→158.4MiB while
planned/owned device buffers match;preserve this and measure full memory.

[Full s16 integration pair](../experiments/streaming-s16-blocks/report.md) uses
CPU/GPU blocks in one current binary/plugin,small batches/native fields/packed
reads,reuse/byte records,verified reused seed71 input/oracle. Existing admitted
resources unchanged;2–3hour pair estimate,5/6hour controller/scheduler headroom.
Extra56GiB upload/download each over five transforms;no file/storage increase.
Do not incorporate mixed coalescing/row fusion. Await complete output/profiles/
resource evidence and independent handed-off CPU audit before new s18 forecasts
or default decisions. Full s17 resources remain pending separately.


## Full s16 worker result; await independent evidence

[94839 worker passed](../experiments/streaming-s16-blocks/report.md#worker-result94839-independent-audit-pending):
CPU-block3990.755 seconds versus GPU-block3117.731 seconds,21.9% lower encoding
time;file traffic/work/owned GPU match. Source/plugin/options/commit/recovery
metadata consistent. Full54.845-GiB payload audit is handed off with existing
zero-GPU budgets;primary verified94755/default/forecasts remain until it passes.
No statistically isolated kernel claim or full s18 projection update yet.


## Independent audit complete; s17 ready for resource decision

Audit94855 passed full94839 source/output/ordinary recovery evidence in122.754
seconds,54.845 GiB,47.309 MiB process RSS,zero GPUs. Current primary s16 result
is the explicit GPU-block arm51 min58 s. Main tables/README/projections updated.

[Native s17 GPU-block preset](../experiments/streaming-s17-gpu/report.md#gpu-block-readiness-after-verified94839)
passes retained current header plans:1146.688 MiB principal host with reserve,
320 MiB device with reserve,128 GiB work,169.672 GiB new payload. Proposed
256-GiB storage cap and36/40/48-hour deadlines exceed current admission and
remain pending. Optional compact80-GiB work costs extra conversion/full runtime
unknown;do not choose automatically. Shared explicit GPUBlocks adds448 GiB each
way over five wide transforms,without extra file/storage/buffer work. No new
s17-specific algorithm. No job submitted;await resource decision.


## Native s17 approved and submitted94900

[Exact admission/receipt](../experiments/streaming-s17-gpu/report.md#approved-native-gpu-block-run94900)
records the user's approval and actual launch. GPU blocks,reuse and byte records
are enabled;coalesced reads,large snapshots,five-byte fields and private row fusion
are not. Optional means explicitly selectable/tested to the evidence level shown,
not enabled in every experiment or an invitation to benchmark all combinations.
[Mode index](streaming-client.md#optional-modes-and-experiment-selection) links
actual invocations,validation scope and measured/unknown trade-offs. Preserve
fast fitting defaults;no budget increase/full s18 admission inferred.


## STREAM-063 full wide-field result and next gate

Job94900 passed worker output/reference/recovery checks; see the linked result above.
Independent CPU-only audit rereads252.113 GiB with4 cores/16 GiB RAM requested,
4 GiB address-space cap,30-minute worker/40-minute scheduler,zero GPUs. Existing
s17 admission ceilings cover this smaller follow-up. Preserve profiles and artifacts.
After that gate, prioritize Taylor source reads/vector preparation; do not repeat
full encoding merely to validate unchanged arithmetic. Any new overlap design
must state buffer lifetime, RAM/VRAM, file traffic and complete latency costs.


## Four-way compact/read comparison (STREAM-064)

User approved [the concrete bounded comparison](../experiments/streaming-compact-reads/report.md).
Measure native/five-byte private fields × packed/coalesced reads with explicit
GPU blocks matching94900, plus CPU controls: s18 arithmetic,dimension22,1M-word
tiles/batches,fused5. Complete forward/inverse timing, hashes, phase profiles,
I/O, transfers and buffers are gates. Existing one-H200/4core/16GiB-host/
512MiB-owned-GPU/2GiB-retained/4GiB-scratch/20min-controller/30min-scheduler
admission unchanged. Host principal buffers32/40/40/48MiB across the four modes;
no additional GPU payload,compact conversion/coalesced scatter overhead measured.
Do not conflate projected disk savings with RAM savings or promote defaults
from fewer bytes alone. Full compact s17 timing remains a later gate;no full
s18 launch or source-recomputation trade-off is authorized here.


### Four-way result94940 verified (STREAM-065)

[Exact measured matrix and saved evidence](../experiments/streaming-compact-reads/report.md#verified-result94940).
Native/packed → native/coalesced hybrid mean1.241642→1.059212 seconds (14.69% lower),
compact/packed → compact/coalesced1.348135→1.102778 (18.20% lower). Compact/coalesced
is4.11% slower than native/coalesced on the mean,with37.5% less field-file payload/
traffic and8 MiB more conversion buffer. Host plans32/40/40/48 MiB;owned GPU19.069
MiB unchanged;CPU coalesced native/compact essentially equal. All1293 source hashes,32 payloads720 MiB,16 directional oracle/inverse checks passed;controller
138.170 seconds,sampled numerical group RSS407.758 MiB. No default/model change:
fixed-order directional screening is not full encoding or statistical evidence.
The next end-to-end candidate is explicit compact+coalesced s17 with GPU blocks,
retained seed71 oracle and generous runtime guards,subject to separate full-mode
admission. Native baseline remains available. Do not infer free RAM savings or a
full-size4.1% penalty from these tile timings;no full job submitted.


### Full s17 audit gate passed (STREAM-066)

[Independent audit94938](../experiments/streaming-s17-gpu/report.md#independently-verified94900-after-audit94938)
passed252.113 GiB readback in610.799 seconds,45.602 MiB Python RSS,zero GPUs.
Native full s17 streaming94900 is now independently verified;current measured
runtime/memory and~26-hour unmeasured s18 projection remain unchanged. The bounded
four-way result94940 is also verified;next full compact+coalesced s17 gate still
needs separate explicit full-mode admission. No new job submitted or other jobs
polled. Source/profile evidence is retained for further Taylor/vector work.


## Candidate default and paired validation (STREAM-067)

User selected compact/reuse/byte records/coalesced/small batches as the current
low-memory candidate default,with GPU blocks for CUDA. Keep all alternatives
configurable through explicit flags and do not silently change existing API
options. [Paired full s17 scripts/resources](../experiments/streaming-s17-candidate/report.md)
implement CPU-only and GPU-assisted end-to-end gates with the same seed/code/oracle.
Future client optimizations consistently need CPU-only and GPU-assisted correctness,
complete-time and resource evidence;label backend-specific applicability/skips.
While these jobs run,continue vector rearrangement/cache locality,unnecessary
clearing/copy audit,and then bounded overlap with explicit buffer/error lifetimes.
No new full s18 run or unmeasured optimization default is inferred.


## Native vector-layout prototype (STREAM-068)

[Concrete code,resource ledger and paired CPU/GPU experiment](../experiments/streaming-native-layout/report.md).
Existing Go blocked copying90702 was inconclusive;reuse C++64x64 transpose through
checked32/64-bit synchronous bindings. Internal callback defaults nil/scalar;only
the test fixture selects native layout. Same host tiles/file traffic/GPU work,
4 native workers;thread overhead is measured,not assumed free. Complete forward/
inverse tests cover CPU-only and GPU-block hybrid at32/64-bit storage widths,
including compact/coalesced candidate controls. Keep asynchronous overlap and
selective clearing deferred until their padding/dependency/buffer ledgers are
specified. Full94945/94946 snapshots remain pinned and are not monitored.


### Native layout94948 verified (STREAM-069)

[Saved evidence and exact matrix](../experiments/streaming-native-layout/report.md#verified-result94948):
wide compact hybrid mean1.062902→0.969461 seconds (8.79% lower),CPU3.531689→3.509174
(0.64% lower,inconclusive);s16 hybrid0.47% slower,CPU1.04% lower. All oracle/inverse,
source/payload/host/file/GPU checks passed. No promotion/full-size ETA change.
Keep native layout as an explicit experimental route and move to snapshot-clearing
audit with poisoned padding and both CPU/GPU complete tests. Full94945/94946 remain
untouched. No inferred CPU speedup or global-layout switch.


## Snapshot padding prototype and overlap ledger (STREAM-069)

[Concrete selective-padding invariant/tests/resources](../experiments/streaming-snapshot-padding/report.md).
File-only candidate initializes inactive padding,then overwrites all active words
before arithmetic. Distributed/resident/reference adapters retain full clearing;
false/default retains full clear. Poisoned32/64-bit boundary/tail/quotient/remainder
snapshots match reference under packed/coalesced reads. No extra memory,file/GPU
traffic or recomputation;per-slot range work may offset saved clear writes.
Compare complete CPU-only/GPU-block hybrid times before promotion,holding scalar
vector layout fixed. Candidate is private and not enabled in full94945/94946.
Following overlap design requires two host word tiles plus separate reader staging,
projected+128MiB host for64MiB tiles,zero new GPU bytes;actual budget/RSS and error/
phase ownership must be validated before implementation. Preserve synchronous path.


### Padding94950 verified (STREAM-070)

[Exact matrix and evidence](../experiments/streaming-snapshot-padding/report.md#verified-result94950).
Wide compact complete means CPU3.823514→3.759914 seconds (1.66% lower),GPU1.163816→
1.145119 (1.61% lower);s16 CPU2.90% slower/GPU14.01% faster. All source/payload/
oracle/padding/host/file/GPU checks passed;1310 build inputs,32 payloads528 MiB,
controller127.393 seconds,numerical RSS527.730 MiB. Keep private/default-false:
modest wide gain/mixed CPU results do not justify promotion or a full run. Next
bounded vector read-ahead uses the previously documented explicit extra host
buffers,joined ownership and focused race/error tests,with both CPU/GPU timings.
No multiplying independent gains or updating full-s18 model from these samples.


## Bounded vector read-ahead prototype (STREAM-070)

[Concrete ownership/memory/error ledger and paired tests](../experiments/streaming-vector-read-ahead/report.md).
Internal option reserves two extra native tiles:8/16MiB in bounded32/64-bit cases,
projected128MiB host for64MiB full tiles;zero new GPU/file traffic. One reader owns
future word/raw tiles and private counters;main alone computes/writes,joining
reader before errors,phase changes or reuse. Only independent vector rows overlap;
Taylor/transpose dependencies are unchanged. Synchronous remains default,scalar
layout/full snapshot clearing held fixed. Ordinary tail/parity/error/actual-overlap/
join/host-cap tests passed;focused race and complete CPU/GPU timing delegated to
bounded allocation. No free-memory/speedup claim or s18 ETA change before evidence.


### Read-ahead94952 verified;do not promote (STREAM-071)

[Exact matrix and evidence](../experiments/streaming-vector-read-ahead/report.md#verified-result94952).
All race/ownership/oracle/source/payload/resource checks passed;1316 build inputs,
32 payloads528 MiB,controller150.974 seconds,numerical RSS374.582 MiB. Wide compact
complete CPU3.794872→3.797679 seconds (flat),GPU1.257428→1.318155 (4.83% slower),
with16 MiB extra principal buffers. s16 CPU2.05%/GPU3.52% lower but unchanged-phase
variation prevents causal/full-size claims. Keep synchronous default,read-ahead
private;no further full run or ETA change justified by this screen. Native layout
is the strongest remaining wide hybrid screen (8.79% lower);next gate is explicit
API/CLI integration plus complete CPU/GPU client/ordinary recovery validation.
Full94945/94946 configurations remain pinned and uninspected.


## Explicit native-layout client gate (STREAM-071)

[Concrete paired CPU/GPU client/recovery validation](../experiments/streaming-client-layout/report.md).
`VectorLayout` / `-vector-layout scalar|native` is shared across CPU/CUDA prefix/full
paths;old empty JSON omitted,scalar default unchanged. Reuse production adapter
in fixtures and row/product shortcut to avoid duplicated selection logic. Same
principal buffers/file/GPU traffic,native worker costs measured. Four small genuine
s10 compact/coalesced cases verify independent output,commit/options binding and
ordinary recovery on both backends. Do not rerun full encodings or claim s18 gains
from screens;native full s17 remains a separate future admission/integration gate.


## Current decision after complete client94954 (STREAM-072)

[All-four-case independent output/commit/ordinary recovery evidence](../experiments/streaming-client-layout/report.md#verified-result94954)
passed. Small encoding CPU scalar9.342770/native10.238653 seconds,GPU8.067416/
8.088221 seconds;same principal buffers/disk/GPU bytes. GPU vector phase improves
but output/other phases offset it;CPU unchanged-phase variation precludes an
isolated slowdown factor. Integration correctness does not promote a default.

Original routes are screened on both backends. Keep scalar layout/full snapshot
clearing/synchronous execution. Native layout remains an experimental public
flag;other prototypes private. Current candidate remains compact/coalesced/reuse/
small batches,with GPU blocks for CUDA. Next gate is already submitted CPU94945/
GPU94946 complete evidence and profiles. Await completion notices,no monitoring,
no further small sweep or unadmitted full run merely because capacity fits.
After each notice,verify/report the completed backend separately and update the
primary reference before selecting another optimization from measured full costs.
Full native-layout s17 and all s18 encoding remain unrun;~26h native-GPU model
unchanged until relevant full evidence supports a revision.


## GPU candidate94946 worker result and codec priority (STREAM-073)

[Exact result/trade-off/audit plan](../experiments/streaming-s17-candidate/report.md#gpu-worker-result94946-and-independent-audit-plan).
GPU full candidate7 h0 min7 s,80 GiB work,2.320 GiB sampled RSS,259.138 MiB owned
GPU. Worker reference/output/ordinary recovery passed;independent audit pending.
CPU94945 uninspected. Native/packed baseline6 h3 min35 s/128 GiB:observed candidate
15.55% longer encoding for37.5% less disk,not isolated conversion timing or default
promotion. Keep both flags/routes,await separate CPU evidence. No tiny-screen
penalty extrapolation;full candidate cost now measured on GPU.

New flat CPU profile readFieldWords18.42%/writeFieldWords4.08%,vector rearrangement
10.87%,cgo22.46%,syscalls13.36%. Inclusive reader24.95% includes I/O/callees. Next
bounded target is checked native five-byte decode/encode in the same word/raw
buffers,with exact padding/range/error semantics and both CPU/GPU complete tests.
No extra principal memory/file/GPU traffic or automatic mode selection. Native s18
model~26h retained;compact/coalesced model~30h from measured wide baseline,coarse
24–80h not bounds. No full s18 or codec full-size admission.


### Profile-guided native field codec prototype (STREAM-073)

[Exact buffer/validation/time ledger and paired CPU/GPU experiment](../experiments/streaming-native-field-codec/report.md).
Portable single-thread C++ five-byte conversion uses existing raw/word buffers,
no added principal array/thread/GPU/file traffic. All padding/range validation
precedes destination mutation;short reads abort before conversion. Go scalar
control retained;prototype only direct fileWordStore FFT conversion,not all
prefix/output paths or a public default. Complete s17/s18-width CPU/GPU forward/
inverse transforms and real64-MiB codec tiles are measured separately. No SIMD/
parallel/compiler speedup assumed. Await full GPU audit94972 and CPU completion
notice without monitoring;no default or full-size runtime change from kernels.


## GPU audit gate passed (STREAM-074)

[GPU94946 independently verified by94972](../experiments/streaming-s17-candidate/report.md#independently-verified-gpu94946-after-audit94972):
252.113 GiB readback499.936 seconds,44.863 MiB Python RSS,zero GPUs. Seven source
seals match immutable reviewedc33bb4fd despite the recorded symbolicHEAD command;
analysis/24 small evidence seals verified. Future audits resolve once/record full
immutable IDs;four focused source/argv/resolution regressions passed. No runtime/
capacity/model/default change from audit. CPU94945 and native-codec94975 remain
separate pending completion notices,not polled or duplicated. Candidate still
requires its own CPU evidence and explicit assessment of15.55% GPU time cost for
37.5% less working disk. Next optimization measurement is already submitted codec.


## Native codec94975 verified;choose directions separately (STREAM-075)

[Complete/kernel matrix and source evidence](../experiments/streaming-native-field-codec/report.md#verified-result94975):
1330 source hashes,32 payloads672 MiB,16 complete CPU/GPU forward/inverse cases,
24 kernel samples,boundary/padding/range/alias/error checks passed. Complete means
CPU3.32%/1.53% lower,GPU9.98%/9.57% lower at s17/s18 widths,identical memory/I/O/GPU
work.64MiB native decode23–30% lower time,encode17–18% higher (extra whole-input
validation pass). Next bounded three-way Go/native-both/native-decode+Go-encode
comparison must measure complete CPU/GPU effects before choosing a codec. Reuse
kernel evidence,no repeated calibration or unadmitted full run. Go default retained,
full~30h compact model unchanged;CPU94945 not inspected.


### Three-way codec direction gate (STREAM-075)

[Concrete matched choice/resources](../experiments/streaming-field-codec-choice/report.md):
Go/native-both/native-decode+Go-encode,s17/s18 compact/coalesced CPU/GPU forward/
inverse,24 complete transforms. Existing kernel evidence reused;only nil encoder
selection changes. Same48MiB principal buffers/file/GPU work,2GiB retained cap
admits projected1008MiB6-case payload+256MiB allowance. Shared three-choice summary
retains historical two-choice schema. No public/default/full-size promotion;select
from complete direction/backend evidence before a shared client integration gate.


## Codec direction gate closed (STREAM-076)

[94979 verified result and decision](../experiments/streaming-field-codec-choice/report.md#verified-result94979):
1334 source hashes,48 payloads1008 MiB,24 CPU/GPU directional transforms and
unchanged resource/file/callback accounting passed. Native both lowers complete
CPU means2.20%/1.48% and GPU3.16%/6.05% at s17/s18 widths. Mixed native-decode/Go-
encode lowers CPU4.18%/2.53%,GPU0.26%/6.41%;s17 GPU forward is4.32% slower while
inverse improves. Thus the faster decode kernel does not select a universally
faster complete path. No new principal buffers,file/GPU traffic or format change.

Retain Go conversion in the public client and all three private experiment choices.
Do not add another tiny sweep or launch a full encoding from these fixed-order
means. Conditional public integration is deferred:next assess CPU94945's own
completion evidence/profile alongside independently verified GPU94946 before
choosing a component with sufficient complete cost/benefit. No monitoring or other
job inspection. If native conversion is selected later,keep an explicit shared
option for both backends,include five-byte execution (small s10 alone cannot test
it),source binding,error propagation,ordinary recovery and full output checks.
Native both remains promising,not a measured full-client improvement;no default,
full-size capacity or s18 ETA change. ~30h compact GPU and4–12-day CPU models stay
projections. This closes the immediate three-direction screen without accumulating
another public tuning option on bounded evidence alone.


## Full CPU candidate result and optimization priority (STREAM-077)

[94945 worker evidence, profile and audit plan](../experiments/streaming-s17-candidate/report.md#cpu-worker-result94945-and-independent-audit-plan):
74281.285 seconds (20 h 38 min 1 s) encoding, 2.205 GiB sampled RSS, zero GPU,
80 GiB work including 34 GiB output. Full output matches the historical oracle
and GPU94946; ordinary recovery passed. Ten commands exited zero without guards;
1299 producing source hashes/configuration/worker metadata checked. Independent
252.113-GiB checksum audit is the immediate gate, not another numerical run.
Four HPC CPU workers and 16 GiB requested RAM; physical/page-cache peak unknown.

| Backend, same compact/coalesced source/input | Measured encoding | Next priority from its own profile |
|---|---|---|
| CPU-only94945 |20 h 38 min 1 s|Rows32.58% +columns26.01%; resolve native samples before choosing arithmetic/parallelism changes |
| GPU-assisted94946/audit94972 |7 h 0 min 7 s|Taylor54.9%; preserve the independent bounded codec evidence without assuming full gains |

CPU Taylor is28.79% and output4.14%. Read/write conversion has only2.11%/0.45%
flat aggregate CPU samples; the GPU conversion bottleneck must not determine CPU
priority. Go profile native samples remain unresolved (`[pir-encode]`67.39% and
cgocall22.91%); these are not identified kernels or additive wall-time shares.
After audit, inspect the retained binary/symbols/profile offline first. If that
cannot identify the native row/column cost, prepare a focused native-aware profile
rather than modifying arithmetic or adding speculative conversion settings.
Retain shared implementations, explicit backend selection and paired validation.
No public codec integration or further tiny sweep is selected by this result.

Updated compact CPU s18 model: `74281.285195673 * 4 * (18/17) / 3600 = 87.390 hours`
(about3.6 days), without another wide-slot factor. This is a projection, not a bound;
full s18 memory/runtime and consumer SSD/GPU costs remain unmeasured. GPU models
~26h native/~30h compact, work512/384 GiB including144 GiB output remain unchanged.
CPU native-field compact-versus-native trade-off remains unmeasured. Existing API
defaults and the provisional compact/coalesced candidate are unchanged. No full
s18 encoding allocation is authorized; the audit is a smaller follow-up within
existing full CPU resources. Older pending-job statements above are historical.

Independent CPU readback **95009 submitted** under the existing audit limits;
[receipt and results location](../experiments/streaming-s17-candidate/verification-submission-cpu.json).
No agent monitoring or further numerical job submitted.


## CPU audit passed; arithmetic target identified (STREAM-078)

[95009 verified CPU status](../experiments/streaming-s17-candidate/report.md#independently-verified-cpu94945-after-audit95009):
252.113 GiB independently reread in232.305 seconds,42.816 MiB Python RSS,zero GPUs.
No numerical rerun. Both candidate backends now have independent full s17 readback;
existing defaults, compact-versus-native GPU trade-off and s18 estimates unchanged.

[Reproducible offline native-symbol analysis](../experiments/streaming-native-profile/report.md)
resolved67.232% of aggregate CPU samples from the original profile/binary, leaving
0.158% in symbol gaps unassigned. General multiplication28.893%, fixed-product
multiplication19.710%; these are flat CPU samples, not wall-time shares. Same
method on the GPU profile mostly resolves output tagging, not these CPU arithmetic
kernels. No new native profiling job is needed to choose the next target.

Next bounded work: compare algebraically identical zero/one/extension-constant
shortcuts and alternative base multiplication/fixed-product tables with independent
references, before selecting arithmetic changes. An eight-bit fixed table would
increase per-coefficient storage1152→10240 bytes for s17/s18, reducing lookups9→5;
setup/cache/aggregate metadata/runtime remain unmeasured, so no option is adopted.
Retain portable CPU arithmetic, explicit acceleration selection and GPU behavior
checks with complete transforms on both backends. Do not equate thread-wrapper
samples with scheduling overhead or assume faster kernels produce that same full
encoding gain. This is the next concrete arithmetic experiment, not a submitted job.

Keep the potential 4–8 GiB-buffer tile/fusion comparison separate from arithmetic
and worker count. Raising HostBufferLimit alone does not resize tiles; resource
plans and complete cost measurements must precede larger allocations. The user's
memory question was not resource admission. No new allocation, public codec mode,
full s18 run or speedup estimate is introduced in this step.


## RAM/runtime spectrum: immediate implementation plan (STREAM-079)

Goal: recover useful performance between2-GiB-buffer streaming and large resident
encoding without a new encoder for each RAM budget. Keep CPU arithmetic and GPU
backend choices independent of public code parameters. This replaces arithmetic
as the first implementation step; the identified multiplication work follows or
proceeds independently once the schedule comparison is established.

1. **Shared planning, implemented:** `PlanStreamingClientMemory` reuses the full
   resource validator to enumerate baseline, larger tiles, and larger tiles with
   more local Taylor fusion. Keep workers, transpose edge, output, TaylorWords and
   storage fixed. No runtime ranking or automatic selection; offer feasible one-phase increases
   when paired growth first fails. Expose CLI
   `-memory-plans` and retain all explicit options/defaults. Small metadata only,
   no payload/backend initialization. Check host and device constraints separately.
2. **Resource ledger, implemented:** s16–18 at2/4/8/16 GiB principal-buffer caps,
   four CPU workers. Report planned bytes plus unknown process/page-cache headroom;
   a16-GiB buffer cap is not a16-GiB total-RAM promise. GPU512-MiB cap stops paired
   growth at64-MiB tiles; single-phase128/64 or64/128 MiB alternatives fit448 MiB.
   Within each phase host/device geometry is coupled. Larger GPU
   caps or independent host/device batching are separate admitted implementation
   choices. [Exact catalogue](../experiments/streaming-memory-client/report.md#capacity-preflight).
3. **First execution gate, verified95011:** six complete genuine s10 encodings: baseline,
   larger tiles only, larger tiles+fusion, each CPU-only/GPU-assisted. Compare normal
   API/CLI execution against the actual returned plans and independent output,
   source binding and ordinary recovery. Existing small experiment resources; no
   full-size or larger memory admission needed. This checks integration, not the
   full wide-field performance curve. Keep original profiles/reference data.
4. **Representative fixed-core comparison:** after that gate, choose a wide
   workload large enough that64/128/256-MiB tiles do not all saturate its domain.
   First exploit the existing2-GiB buffer allowance; then consider4/8/16-GiB
   budgets with explicit RSS/runtime/cache/VRAM headroom and resource admission.
   Keep four CPU workers fixed; separately compare tile growth and added fusion,
   including setup, complete encoding/phase time, logical/physical I/O where
   measurable, RAM/device peaks and work disk. Stop enlarging when gains vanish.
5. **Choose and integrate measured schedules (extended by STREAM-083 below):** retain flags and the low-memory
   route. Never assume largest feasible is fastest or select a slower memory-saving
   route when the faster path fits. Any automatic policy must be justified by
   measured complete cost, not fit alone. RAM-backed intermediate storage is now the next mechanism (STREAM-083 below);
   no separate encoder is needed for each RAM point.
6. **Arithmetic then CPU scaling:** independently test the multiplication targets
   already identified in94945, preserving this shared schedule and generic CPU
   fallback. Vary worker count in a separate experiment so gains are not attributed
   to RAM. Both backends need correctness/complete-cost validation where applicable.

Bigger tiles may remove intermediate Taylor file passes and reduce call overhead,
but increase principal buffers and can hurt cache/parallelism; runtime is unknown.
Disk extents are unchanged in the first implementation. Final output can be sent
to an internal writer, but remote upload is not integrated and cannot remove the
large intermediate workspace peak. Preserve optionality and explicit trade-off
ledgers. No new full-s18 feasibility/latency claim or expanded resource budget.

Paired complete small-client validation **95011 submitted**;
[receipt/resources/results](../experiments/streaming-memory-client/report.md#submitted95011).
No agent monitoring or larger allocation. Use saved results to choose the next
representative wide-domain RAM point, not another speculative schedule sweep.


## Small complete spectrum verified;wide-field comparison next (STREAM-080)

[95011 verified](../experiments/streaming-memory-client/report.md#verified-result95011):
all1343 sources,plugin/payload seals,six returned-plan/complete-output/source/ordinary
recovery checks passed;26 commands zero/no guards. CPU1→2-MiB tile encoding
9.815→9.273 seconds (5.52% lower),extra fusion9.161 seconds (6.67% lower).
GPU7.812→7.768/7.777 seconds is near-flat. Principal host+managed15.238→21.238 MiB,
owned GPU4.093→8.093 MiB;work/output3 MiB unchanged. Coefficient reads17.40% lower
with fusion. Preserve all explicit settings;no default or full s18 ETA change.

Continue step4 with [prepared wide comparison](../experiments/streaming-memory-width/report.md):
s18 five-byte fields,dimension25,256-MiB native array,64/128-MiB tiles,one extra
fusion stage,four CPU workers,both backends. Neither tile fits the domain. File
buffers328.008→648.008 MiB including odd-domain row flags;reference/verification
arrays are additional benchmark RAM. Same16-GiB request/12-GiB RSS guard/512-MiB
owned GPU/2-GiB retention/20min controller/30min scheduler. Keep a single identical
synthetic cache across settings (1344 MiB plus256-MiB binary allowance),all case
checks/profiles retained;no new preprocessing or larger resource budget.

Shared fixture defaults stay fresh/exclusive;explicit in-place synthetic directory
reuse is tested before numerical work. Shared verifier's dimension22 default is
preserved,with explicit odd-domain row flags checked. Do not infer a full large-RAM
curve or consumer speed from this partial transform. After independent evidence,
select the next representative/full comparison and seek admission only where
resource limits actually increase. No new arithmetic changes in this gate.

Wide-field comparison **95013 submitted**;
[receipt and results location](../experiments/streaming-memory-width/report.md#submitted95013).
No resource increase,full-database run or agent monitoring.


## Wide RAM point measured;separate batch roles next (STREAM-081)

[95013 verified](../experiments/streaming-memory-width/report.md#verified-result95013):
1348 source hashes,8 cache hashes1344 MiB,12 complete CPU/GPU transforms passed;
seven commands zero/no guards. Mean CPU35.844→37.408/36.349 seconds,GPU12.579→
14.127/13.428 seconds (baseline64-MiB/f5,128-MiB/f5,128-MiB/f6). Extra320 MiB
principal file buffers and128 MiB owned GPU did not give a complete benefit.
Do not promote larger tiles or extrapolate the earlier small-client gain.

Vector arithmetic words/transfers and backend callback time stayed nearly fixed;
host time around callbacks grew. The next modular step in the same spectrum is
independent `VectorWords` for packing/kernel batches,not another encoder or larger
RAM request. Keep128-MiB file/fusion tiles but cap vector batches at64 MiB;file
I/O and phase ordering stay fixed. Public API/CLI/planner propagate it,including
the spectrum-product shortcut. Zero/default unchanged,nonzero source-bound.
Ordinary32/64-bit sync/read-ahead/output/I/O/progress/admission/error tests and
public ordinary recovery/CLI reset tests passed. The conservative resource ledger
is unchanged;smaller packing can use less scratch but adds calls and has unknown
complete runtime. No automatic selection or claimed memory saving.

[Concrete paired gate](../experiments/streaming-vector-limit/report.md):same s18
width/dimension25,four workers,64-MiB/f5 baseline,128-MiB/f6 control,and same large
setting with64-MiB vector cap. Final pair must have equal file I/O,arithmetic words,
GPU transfers/owned memory and non-vector work;vector calls double. Same existing
1H200/16-GiB request/12-GiB RSS/512-MiB owned GPU/2-GiB retained limits and20/30min
controller/scheduler. Reuse identical synthetic cache;no new preprocessing or full
database. After independent evidence choose the next representative/full memory
point;do not keep enlarging every batch together. Native arithmetic remains the
following independent priority;full s18 and4–16-GiB buffer latencies are unknown.

Independent vector-batch comparison **95028 submitted**;
[receipt and results location](../experiments/streaming-vector-limit/report.md#submitted95028).
No resource increase,full-database run or agent monitoring.


## Vector limit verified;full encoding proposal ready (STREAM-082)

[95028 verified](../experiments/streaming-vector-limit/report.md#verified-result95028):
1352 source hashes,8 cache hashes1344 MiB,12 complete CPU/GPU oracles and final-pair
controls passed. Baseline CPU35.741/GPU12.395 seconds;larger storage/fusion with
64-MiB vector batches34.961/11.692 seconds (**2.18%/5.67% lower**). Against uncapped
larger tiles3.86%/9.65% lower with exact same file I/O,arithmetic volume,transfers/
owned device. Principal file buffers648.008 MiB unchanged for that controlled pair.
Do not treat this as full encoding gain or multiply it into s18 estimates.

**Historical proposal, now deferred by the user:**
[prepared full s16 proposal](../experiments/streaming-memory-s16/report.md),two
encodings per backend with fixed4 workers. GPU first,then CPU to keep disk-heavy
runs sequential. Baseline prefix/full64/64 MiB,fusion9/8 versus64/128 MiB,fusion9/9;
vector batches fixed64 MiB,byte fields/records,reuse/coalesced,all other settings
fixed. Same geometry on both backends respects the complete client'sGPU cap.
This lower-cost s16 gate is not full wide s17/18 proof. Select any later full wide
run from its actual complete evidence and separate resource admission.

Actual retained-header dry plans:1121.688 MiB host both cases,device0CPU or320→
448 MiB GPU,work20 GiB including8-GiB output. Output phase dominates whole-client
principal peak,so larger full-transform tiles do not increase that current ledger.
No RAM/VRAM cap increase. Benchmark new payload37.711 GiB plus1-GiB allowance
requires proposed48-GiB retained cap/job. Two sequential jobs'caps total96 GiB;
no more than one active node/4cores/16GiB requested RAM/one GPU. Propose GPU6h
per-encoding/16h controller/20h scheduler,CPU12h/30h/36h. Expected pairs GPU2–4h,
CPU6–12h are estimates,not bounds. Admission pending,no jobs submitted.

Shared benchmark recipe construction now comes from one client_options mapper,
used by execution and preflight;prefix/full tile and vector caps are explicit.
Historical six recipes/verifier still pass;drift is rejected. Header-only preflight
builds ordinary current CLI and checks4 actual plans without code payload scans,
GPU loading or session creation. Two new controller regressions and existing
memory/layout regressions passed. This proposal is deferred; if revisited after admission:pin immutable sources,
exact scheduler/path/storage preflight,submit GPU pair,hand off without polling;
after completion evidence submit CPU pair within that same agreed proposal.


## RAM-budget-driven execution (STREAM-083)

**Goal:** take a client RAM limit and choose the lowest predicted complete encoding
time among supported CPU-only or GPU-assisted configurations that fit, retaining
explicit overrides. Larger allocations are a resource, not a scheduling objective.
Use component cost curves and the measured low-memory/resident endpoints; full
encoding at every RAM point is unnecessary at this stage. The prepared full s16
schedule comparison is deferred, with no jobs submitted.

1. **Retain intermediate state, implemented first mechanism:** a serialized prefix
   of an in-place FFT's private working region stays in RAM across Taylor,
   transpose and vector stages. Uncached bytes use the existing file executor.
   `Prefix.ResidentBytes` / `Full.ResidentBytes` and CLI `-resident-bytes` select
   extra retained bytes independently of file tiles, vector batches, fusion and
   backend. Zero preserves old behavior. No duplicated arithmetic or schedule.
   The current scope is one transform: load before it, flush before returning,
   including errors. File extents and checkpoint capabilities do not change.
2. **Measure the RAM/I/O curve, next bounded gate:** fixed four workers and fixed
   arithmetic/tiles, zero/quarter/half/all of a representative working region in
   RAM, on both backends. Record complete time including preload/flush, callback
   and phase time, backing-file requests, cache-served bytes, host/device plans,
   allocation and retained storage. [Exact runner and resource ledger](../experiments/streaming-resident-memory/report.md).
   Compare identical decoded output against an independent resident oracle and
   inverse; check boundary/short-I/O/flush failures and read-ahead ownership.
3. **Fit a reproducible cost model:** calibrate file traffic and serialized
   conversion, Taylor/vector work, transpose, loading/flushing, setup and output.
   Key calibration by field/geometry, CPU workers, backend, hardware and storage;
   include measured variance and unknown terms. HPC warm NFS is not laptop SSD.
   Existing s17 resident CPU used32 cores versus4 for streaming; its speedup cannot
   be attributed entirely to memory. Measure workers independently. Check widths
   representative of s16–18 rather than rerunning each complete database.
4. **Select by runtime under a RAM budget:** extend shared planning to compare
   retention size, file/vector tiles, fusion and existing layout choices using
   those costs, including a zero-retention candidate. Reserve runtime/allocator,
   queues, GPU context and page-cache headroom; distinguish a total client budget
   from principal library buffers and enforce both host/device admission. Return
   the chosen configuration, predicted time, calibration provenance/uncertainty
   and resource ledger; retain explicit flags and allow inspect-only planning.
   Without suitable calibration, report that limitation and preserve a validated
   explicit configuration. Never claim the largest fitting plan is fastest.
5. **Extend lifetimes and storage ownership:** keep eligible intermediates across
   forward/product/inverse boundaries and reuse a bounded pool, avoiding duplicate
   live allocations and repeated flush/reload. Share access/scheduling interfaces
   with file and full-resident storage; do not make a new encoder per memory tier.
   Consider native RAM fields to avoid serialized conversion when memory permits.
   Track eliminated backing-file extents separately: today's prefix cache does
   not reclaim disk space. CPU arithmetic optimization remains an independent
   route when computation dominates; GPU remains optional.
6. **Validate selection, not every possible point:** component correctness/cost
   curves on both backends plus existing complete endpoints guide development.
   Complete runs are reserved for meaningful integration/selection milestones or
   changes that component checks cannot establish, with resource admission first.
   Preserve faster fitting alternatives and user-visible memory/time trade-offs.

Current implementation is step1, verified first step2 component curve, and retention candidate enumeration, **not an
automatic fastest selector or a hard RSS guarantee**. The principal buffer planner
charges effective retained bytes (clamped to the stored region); process/GC peaks
and file cache remain additional. The first prototype adds a RAM copy, synchronization
and one initial load/final flush; partial retention can be slower. Runtime savings
and full-encoding effects are unknown until measured. Backing-file requests may
hit the OS cache and are not physical disk traffic. No arithmetic, canonical
packing, secret permutation/masking or preprocessing behavior changes.


Bounded CPU/GPU RAM-retention comparison **95050 submitted**;
[immutable source, receipt, resources and result locations](../experiments/streaming-resident-memory/report.md#submitted95050).
No resource increase, full encoding or agent monitoring. Dependent calibration
waits for the completion notice and independently verified saved evidence.


## First retention curve verified; extend calibration (STREAM-084)

[95050 passed independent evidence review](../experiments/streaming-resident-memory/report.md#verified-result95050):
16 CPU/GPU forward/inverse checks,1365 source and8 payload hashes,focused race
checks and all I/O/callback/transfer controls passed.20-MiB extra RAM lowered
complete component means6.6% CPU/15.2% GPU-assisted including preload/flush;
backing requests574.7→40 MiB. Warm HPC NFS and fixed order limit inference.
CPU vector phases remain near1 s each; serialized retention does not remove
arithmetic,packing or conversion. Full-size estimates/defaults stay unchanged.

Shared memory planning now enumerates quarter/half/all additional admitted
retention for each tile schedule,searching complete resource validation separately
per phase and checking combined options. Baseline/explicit floors remain intact;
no automatic ranking. This supplies candidate configurations for the cost model.
Next [bounded calibration](../experiments/streaming-resident-width/report.md):
dimension24 at s16/s18 field widths,four workers,0/quarter/half/all retention,
CPU-only/GPU-assisted with fixed geometry,unchanged one-H200/16-GiB request/12-GiB
RSS/2-GiB retained envelope. Profiles,backing traffic,complete costs and independent
oracles included;no full encoding at each point or unnecessary repeated race suite.
After evidence,interpret width/size sensitivity before integrating calibrated
ranking or extending cache/native-RAM lifetimes. Keep worker counts separate and
do not assume the largest feasible candidate is fastest.


Larger two-width comparison **95052 submitted**;
[receipt/source/resources/results](../experiments/streaming-resident-width/report.md#submitted95052).
No resource increase or agent monitoring. Complete cost curves/ranking remain
pending saved-evidence review after its completion notice.


## Width curves verified; separate runtime policy from calibration (STREAM-085)

[95052 independently verified](../experiments/streaming-resident-width/report.md#verified-result95052):
1369 source/plugin/16 cache seals,32 CPU/GPU numerical/inverse and exact work/I/O
controls passed. Full64/80-MiB retention at s16/s18 lowers component CPU2.72%/4.17%,
GPU8.17%/11.50%,including load/flush. Backing requests94.59% lower;CPU vector
phases remain dominant and unchanged near8.6–9 s. Do not treat serialized RAM
retention as convergence with the much faster native resident endpoint. Native
RAM layout/lifetimes and arithmetic remain candidates for larger CPU gains.

`RankStreamingClientMemory` now implements the resource/ranking mechanism from
step4:explicit total RAM minus explicit headroom,normal feasible family,complete
runtime-estimator callback,provenance,unsupported-plan count,stable cost ordering.
It allocates no payload and chooses no execution route automatically. Invalid
costs/errors fail;unknown configurations do not get zero cost. Caller-supplied
models can use component composition without a full run at each RAM point.
No validated general full-size model or CLI auto selector is shipped yet.

[Offline policy validation](../experiments/streaming-runtime-ranking/report.md)
uses existing complete small95011 CPU/GPU costs for exact anchor selection under
three budgets,plus quarter/half held-out interpolation in the95052 component
curves. No new encoding/GPU allocation is needed for pure ranking. Full-size
resource/timing rows unchanged. Next develop complete-cost composition and
model applicability/uncertainty across geometry,workers and storage,using existing
endpoints and focused missing component measurements;wire CLI selection only
where calibration supports it. Keep native-RAM/lifetime/arithmetic improvements
separate from the ranking mechanism and validate both execution backends when
changing numerical/storage behavior.


Offline validation passed: six95011 complete CPU/GPU anchor selections obeyed
exact RAM boundaries;unknown candidate counts were retained. Eight held-out
quarter/half component predictions from95052 zero/full interpolation had maximum
absolute residual1.751% (CPU0.669%). This is exact-geometry screening,not a
full-size or statistical bound. [Reproducible result](../experiments/streaming-runtime-ranking/report.md#verified-offline-result).
No new encoding job was needed. Next remains complete-cost composition/calibration,
not repeated full encodings at every memory point.


## Complete-cost models and CLI integration (STREAM-086)

Implemented version1/api-total models with fixed complete-client overhead plus
2 prefix forwards,1 prefix inverse,1 full forward/inverse pair. Shared executor
now records these complete transform clocks including deferred preload/flush.
Models bind exact header/settings/workers/backend/environment,interpolate only
within retained-byte curves,and require provenance/uncertainty. No geometry or
worker extrapolation. Optional CLI RAM/headroom/model/environment controls select
and execute the best calibrated feasible family member,with no-model behavior
unchanged. Ordinary dry selection needs no CUDA and fails on zero coverage.

[Bounded genuine CPU/GPU validation](../experiments/streaming-runtime-model/report.md)
calibrates zero/full retention at s10,holds half retention out,and checks two actual
model-selected encodings plus ordinary recovery. This small integration check
validates composition and selection;it is not full encoding at every memory point
or a full-size cost model. Use recorded residuals/fixed-cost variability before
choosing broader component calibration or automatic deployment. Existing s16–18
estimates/defaults remain unchanged. Recovery compares nested metadata values;
regressions cover both successful readback and altered-field rejection.


Small complete model/CPU/GPU selection validation **95580 submitted**;
[receipt/source/resource/result locations](../experiments/streaming-runtime-model/report.md#submitted95580).
No expanded allocation or full-size run. Verify persisted evidence and model
residuals after completion before claiming validation or wider applicability.


## Complete model verified; independent phase allocation and old anchors (STREAM-087)

[95580 independently verified](../experiments/streaming-runtime-model/report.md#verified-result95580):
1380 source/plugin/payload seals,eight complete CPU/GPU outputs/recovery and selected
plan equality passed. Held-out half-retention API errors+1.36% CPU/−3.96% GPU;
selected predictions+0.21%/+1.81%. Controller155.900 s,no guards. Small calibrated
setup only;fixed-overhead variability and single-sample uncertainty remain explicit.

Shared planning now combines prefix/full retained capacities independently over
minimum/quarter/half/all extra capacity,admitting/deduplicating each pair. A phase
may benefit from less retained RAM while another benefits from more;synthetic
CPU/CUDA tests exercise that optimum and explicit floors. Existing95580 model
replay expands4→16 calibrated combinations per backend with the same winner.
Planning changes require no numerical rerun because the shared executor is unchanged.

Version1 models may also consume exact `APITotalSeconds` anchors from complete
historical measurements without component clocks. Those anchors bind retention
settings too and cannot extrapolate;matching measured totals override composition.
[Offline exporter/tests](../experiments/streaming-runtime-anchors/report.md) reuse five
full s16/s17 cases,retaining producer/hash/hardware provenance. This supplies
baseline coverage without inventing clocks or repeating long encodings. It does
not place the separate resident-array architecture into the streaming family.
Next missing calibration is larger-memory behavior across full-size geometry and
native-RAM/cache lifetimes;use component measurements where possible,and keep
CPU arithmetic and worker scaling separate. Full s18 and general automatic
RAM-to-fastest claims remain unsupported until that evidence exists.


## Execution priority: persistent workspace and native RAM (STREAM-088)

User clarified that planner/model work must not displace the execution changes.
Implemented optional `ResidentScope: pipeline`:one admitted serialized private
workspace spans preparation,the five transforms,both products and promotion,
flushing once at the coefficient/output boundary. Views retain the same allocation;
write-before-read avoids initial loading. Shared CPU/GPU arithmetic and old
transform-scope reference remain intact. Charge the maximum requested retained
capacity through host admission and keep unknown time/GC/conversion costs visible.

[Focused component validation](../experiments/streaming-workspace/report.md)
compares uncached,partial/full transform and partial/full persistent storage on
retained genuine inputs,with independent s4/s18 prefix arithmetic and existing
canonical oracles. Time coefficients only;setup/output verification separate.
No full-size end-to-end proposal. After saved evidence,continue native RAM values
and bounded buffer reuse to remove conversion and repeated allocations,then
streaming source/sink composition and constraint-driven selection using reasonable
component confidence. Do not invent independent-transform predictions for the
new shared lifetime or continue selector-only milestones. Ask the user only for
non-obvious design/resource decisions;preserve automatic job handoffs/notices.


Coefficient-workspace CPU/GPU component gate **95592 passed**;
[source/receipt/resources/results](../experiments/streaming-workspace/report.md#submitted95592).
Full caching reduced coefficient time5.4% CPU/7.5% GPU; partial CPU regressed12.8%.
Keep transform scope available and defaults unchanged. No resource
increase,full-client latency benchmark or full-size job. Continue execution work
after the gate:typed native RAM fields under the same byte budget and at matched
coverage,then reuse bounded staging and complete streamed source/sink composition.
Do not request another go-ahead for obvious work;ask only about a non-obvious
tradeoff/resource decision. Preserve long-job handoff/no-polling rules.


### Typed RAM execution and subsequent work (STREAM-089)

Implemented explicit native pipeline storage: typed values replace serialized RAM
slots, reusing the existing arithmetic and checked backing codecs. Cached field
packing is removed; final flush serializes bounded tiles once. Plans charge actual
32/64-bit arrays. Preserve serialized RAM and per-transform retention because native
values cover fewer elements at equal RAM (s18:8 versus5 bytes/value). No default
promotion without timing evidence.

1. [Bounded CPU/GPU comparison](../experiments/streaming-native-workspace/report.md):
   retained genuine s10 coefficients, six choices per backend, comparing equal RAM
   and equal coverage at partial/full retention. Include preparation, all five FFTs,
   products, promotion and final flush/fsync. Verify independent canonical hashes,
   s4/s18 prefix arithmetic, race/error paths. Supplement with s16/s18-width host
   read/modify/write primitives; these isolate common storage, not full encoding.
2. Use that result to remove remaining staging copies where a native cached tile
   can be borrowed safely by existing kernels; otherwise reuse bounded buffers.
   Document ownership, padding, synchronous/asynchronous lifetimes and fallback.
   Compare representative CPU/GPU kernels and coefficient work, not every full
   memory point. Preserve fitting faster paths when coverage loss dominates.
3. Compose streamed source/sink adapters with explicit integrity and final commit
   semantics. Keep random-access private work separate from streamed preprocessing,
   input and canonical output; report scratch requirements and bounded buffering.
4. Extend constraint-driven selection using the measured component costs and
   historical endpoints. Keep hardware, CPU workers, device limits and unknown
   regions explicit. A full benchmark is warranted only for substantial unresolved
   uncertainty, not each RAM setting or another selector-only milestone.

Current validation uses the unchanged admitted one-H200/four-core/16-GiB request
with12-GiB RSS guard,512-MiB owned-device cap,2-GiB retained cache,4-GiB scratch and
30-minute scheduler cutoff. No full-size encoding or new runtime projection.

Native equal-budget/coverage component job **95609 passed**; [frozen revision,
receipt and locations](../experiments/streaming-native-workspace/report.md#submitted95609).
Completion notice resumes evidence review and the next execution improvement; no
agent monitoring or new full-client benchmark.


### Native storage result and borrowed tiles (STREAM-090)

95609 passed both backends and all reference/race/seal checks. Whole-domain native
RAM reduced coefficient time22.2% CPU/62.4% GPU at33.3% extra cache RAM; partial
native coverage regressed even at equal coverage. Keep format/lifetime choices
explicit and preserve serialized alternatives; do not derive a full-size curve
from these small samples. [Results and host primitive limits](../experiments/streaming-native-workspace/report.md#verified-result95609).

Implemented the next execution improvement: explicit `ResidentBorrow` synchronously
borrows whole native cached tiles for fused Taylor/vector kernels. Partial-cache,
read-ahead and other operations retain existing staging. Lock across callback
completion, validate backend output and propagate partial-work errors. Same cache
capacity, principal RAM, files, device allocations and logical I/O. No extra
parallelism or asynchronous lifetime; no claimed resource saving from buffers
that remain admitted. [Eight CPU/GPU coefficient samples](../experiments/streaming-borrowed-tiles/report.md)
will compare same-capacity native copy/borrow, partial/full, plus focused independent
s4/s18 arithmetic and race/error checks. No full-size job or default promotion.
After evidence, continue bounded scratch reuse and streamed adapter composition
rather than another selector-only milestone or a benchmark at every memory point.

Borrowed-tile CPU/GPU component job **95611 passed** under the unchanged budget;
[frozen source, receipt and locations](../experiments/streaming-borrowed-tiles/report.md#submitted95611).
No agent polling; terminal notice resumes evidence review and execution work.


### Reuse vector packing scratch (STREAM-091)

95611 passed references, races and matching I/O/resources. Whole native coverage
borrowing reduced coefficient time only1.3% CPU/0.6% GPU; partial regressed0.9%/
6.9%. Keep it optional. [Measured table/limits](../experiments/streaming-borrowed-tiles/report.md#verified-result95611).

The next small shared execution change retains one already admitted interleaving
tile across file vector batches. Preserve the allocating wrapper for other callers
and comparison. No arithmetic/layout, compute batch, peak RAM, device allocation,
cache coverage or I/O change. Active prefixes overwrite stale scratch before use;
read-ahead keeps private reader buffers and joins. Ordinary32/64-bit assertions
establish16→0 packing allocations with caller scratch, with exact layout/tail/error
checks. [Existing CPU/GPU coefficient fixture](../experiments/streaming-vector-scratch/report.md)
provides integration evidence, not a new full-client or full-size benchmark. Prior
95611 timing comparisons must be labeled cross-job screening rather than isolated
causal speedup; no new full-size forecast from this modest change.

Next substantive boundary is streamed source/sink composition. Use immutable
version-bound preprocessing ranges with trusted chunk digests, bounded packed
input, and provisional canonical-output chunks followed by an explicit verified
commit. Separate random-access private work from transport and account for it;
streaming input/output does not eliminate transform scratch. Reuse local integrity,
packing and commit helpers rather than duplicating an encoder. Preserve local
file adapters and CPU/GPU parity; do not make a network service or credentials a
requirement for correctness tests. Use in-memory/fault-injected I/O fixtures first.

Scratch-reuse integration **95616 passed**; [frozen source, resources, receipt
and result locations](../experiments/streaming-vector-scratch/report.md#submitted95616).
No agent polling; terminal notice resumes evidence review and transport integration.


### Verified transport boundary (STREAM-092)

95616 passed CPU/GPU hashes, references/races/allocation and capacity/I/O controls.
Cross-job timings are mixed; do not infer general speedup. Normalize only the
per-run CUDA plugin path in cross-job plan comparison, retaining independent
library seals and other settings; regression added. [Saved evidence](../experiments/streaming-vector-scratch/report.md#verified-result95616).

Implemented the next substantive boundary: trusted byte-chunk manifests, a
single-chunk verified ReaderAt, checked code sections, shared packed input decoding
and shared numerical/output stages. New range-client API retains random-access
work only and streams provisional canonical bytes to a caller upload implementation.
Commit binds source manifests, checked parameters/options/revision and output
length/hash; abort pre-commit failures, preserve ambiguous commit attempts for
reconciliation. Plan charges source buffers/digest metadata; no hidden full input
or output spool. Keep local inode/fsync/commit/recovery wrapper and defaults.

[Bounded integration](../experiments/streaming-range-client/report.md) uses genuine
s6 independent Go oracle, both backends, serialized/native choices, corrupt code/
input, failed write and ambiguous commit, plus the old local fresh/recovery API.
Ordinary range/cap/packed decoder checks precede native execution. This is necessary
correctness integration, not end-to-end performance benchmarking at RAM points.
After evidence, add bounded HTTP range/object upload adapters and fault-injected
transport measurements, then feed transport costs/extra buffers into constraint
selection. Do not equate transport support with finished feasible full-size remote
encoding; no s18 ETA change without substantial new evidence.

Range-client CPU/GPU integration **95618 failed before range arithmetic**; [frozen source, resources,
receipt and locations](../experiments/streaming-range-client/report.md#submitted95618).
No agent polling; terminal notice resumes evidence review and transport work.


### Range-source admission correction (STREAM-093)

95618 passed ordinary/race and local CPU/GPU fresh/recovery checks; the first
range case was rejected before arithmetic because prefix admission still required
a packed message file. Correct the shared transport guard, retain local alias/
extent checks and add a CUDA-free admission regression before retry. Audit found
remaining message-file checks belong only to the separate local wrapper. This was
an avoidable implementation omission, not resource pressure or a numerical failure.
[Partial evidence/correction](../experiments/streaming-range-client/report.md#partial-result95618-and-correction).

Retry the same small CPU/GPU/fault cases in a fresh namespace under unchanged
budgets. Split local/range commands and durably checkpoint local hashes/cases/
profile first, so later failures cannot obscure successful evidence. Keep overall
failure separate from those passes. HTTP/upload adapters remain after this gate;
do not broaden benchmarks or resources to diagnose this source admission issue.

Corrective integration **95770 passed**; [frozen source, resources, current
receipt and locations](../experiments/streaming-range-client/report.md#submitted-corrective-retry95770).
No agent polling; after notice analyze the explicit retry receipt and continue
transport integration only after both backend/fault checks pass.


### Bounded HTTP input (STREAM-094)

95770 passed all local/range output, source/fault, race and capacity checks.
[Verified small scope](../experiments/streaming-range-client/report.md#verified-result95770).
Implemented HTTP ReaderAt input: no constructor requests, positive request deadline,
parent cancellation, bounded single GET, exact206/Content-Range/object extent,
identity encoding, optional strong ETag/If-Match, bounded redirects without HTTPS
downgrade. Use the existing digest-checked chunk layer; no full-object fallback,
prefetch/retry worker or cloud dependency. Caller transport buffers remain extra.

[Next bounded gate](../experiments/streaming-http-input/report.md): real loopback
HTTP on both encoding backends with the same independent s6 output/fault cases,
plus a64-MiB synthetic transfer at64-KiB/1-MiB/4-MiB chunks and0/1-ms server delay.
Record source memory, exact requests/bytes, hashing and profiles; distinguish
loopback/common-host costs from real network bandwidth and encoding runtime.
Preserve local successful results before later phases. No full-size run/ETA change.

User explicitly chose **keep upload generic until storage is selected**. Do not
invent a cloud wire protocol or require credentials. After HTTP validation,
continue RAM/compute/transport-aware selection using component confidence and
historical endpoints. Charge both source caches/digests and caller transport/output
buffers; distinguish fixed streamed input/output cost from memory-dependent
numerical work. Do not reuse a local full-code checksum/fsync setup model as if
it described lazy network verification/remote commit. Keep unsupported calibration
regions explicit, source/field/cache choices configurable and faster fitting paths.

HTTP input validation/probes **95786 passed**; [frozen source, resources,
receipt and locations](../experiments/streaming-http-input/report.md#submitted95786).
No agent polling; terminal notice resumes evidence review and constraint-driven
client selection. Preserve the user's generic-upload decision.


### Executable range RAM policy (STREAM-095)

95786 passed immutable source/library/payload seals, local/HTTP CPU/GPU oracles,
eight fault cases and six controlled transfer probes. Larger chunks reduce request
latency; digest metadata can dominate small chunks on large objects. Neither
loopback rates nor tiny s6 timings change full-size forecasts.
[Verified results](../experiments/streaming-http-input/report.md#verified-result95786).

Implement shared ranking directly above `EncodeStreamingRanges`, keeping explicit
variants for available compute and storage choices. Subtract transport and both
reader caches before enumeration, retain rejected/uncalibrated alternatives and
fix shared native cache enumeration to count arithmetic RAM width. Add per-call
fetch/chunk-hash, provisional Write and commit counters so local setup assumptions
are not reused for lazy remote inputs.

[Next necessary integration](../experiments/streaming-range-policy/report.md)
executes low/high RAM choices on both CPU/GPU with an independent tiny oracle,
replaying retained95786 cost anchors. No new complete scaling benchmark is needed
at these points; this validates new selection-to-execution behavior. Then build
range component forecasts from existing numerical microbenchmarks plus explicit
transport latency/bandwidth, chunk amplification and upload/commit costs, returning
unknown outside supported shapes. Keep units, provenance and uncertainty visible;
validate models against historical endpoints without treating local filesystem
and network timing boundaries as interchangeable. Generic upload remains the
user's decision until storage is chosen. Do not silently select slower modes,
change existing defaults or claim globally optimal encoding.


Policy integration **95799 submitted** under unchanged one-H200/four-core/16-GiB
host admission; [receipt/source/resources](../experiments/streaming-range-policy/report.md#submitted95799).
1428 frozen inputs,40 unchanged numerical sources and retained anchor SHA checked.
Completion notifier registered outside Git; no monitoring. Await notice before
reviewing evidence or continuing dependent component-model work.


### Frozen validation selector correction (STREAM-096)

95799 failed before CPU/GPU encoding: broad ordinary selectors included three
historical runtime replays requiring result JSON not copied into build snapshots.
Source/library/anchor seals and new self-contained planning/HTTP tests passed;
no resource guard or numerical failure. [Preserved evidence and correction](../experiments/streaming-range-policy/report.md#failure95799-and-correction).
Use an explicit self-contained allowlist and regression for omitted historical
inputs. Corrected selection passed22 tests with the original binary against a
fresh reconstructed snapshot lacking those JSON files. No numerical/default,
anchor or admitted resource change. Retry the same bounded integration in a fresh
namespace; component forecasting remains dependent on its actual execution gate.


Corrective **95805 submitted**: [new receipt and exact source](../experiments/streaming-range-policy/report.md#corrective-retry95805-submitted).
Fresh policy-02 namespace,same admitted resources; old failure/receipt preserved.
Completion notifier registered outside Git,no monitoring. Await notice before
reviewing dependent numerical execution evidence.


### Verified range execution and component forecasting (STREAM-097)

95805 passed both actual CPU/GPU low/high selections and independent oracles,
local fresh/recovery,race and source/library/payload/profile/resource checks.
[Exact small-scope results](../experiments/streaming-range-policy/report.md#verified-result95805).
No guard violation; controller99.986 s. Earlier95799 selector failure remains
preserved. Full-size results and defaults are unchanged.

Implement a range-specific model with exact header/options/chunks and explicit
environment: numerical/setup/private-I/O/packing residue + serial fetch/verification,
upload Write and commit components. Unknown required throughput or unsupported
capacities stay uncalibrated. Do not import local full-checksum/fsync totals as
remote estimates or interpolate pipeline caches from independent FFT curves.

[Offline replay](../experiments/streaming-range-model/report.md) exercises the
shared ranker on saved CPU/GPU residues with hypothetical throughput/call latency
and constructor-inclusive demands explicitly labeled. Cost arithmetic only;
no additional encoding/GPU run or benchmark at each memory point. Next extend
numerical/traffic coverage from existing kernels/verified endpoints with stated
uncertainty,then expose shared range policy through client configuration. Full-size
network amplification,real transport calibration and generic-upload durability
remain explicit gaps; user storage choice is still deferred.


The next traffic-coverage step is implemented analytically: sequential P/spectrum
and packed-input passes,tail-padding check and verified-chunk/cache rounding.
The planner is constant-space and performs no input I/O; small read-pattern
checks and saved CPU/GPU counters validate its schedule. Header-only s16–s20
arithmetic does not claim full-size measurements. This separates public-source
transfer demand from repeated private FFT traffic without a new encoding run.
Numerical/real-transport calibration and configuration integration remain next.


Both offline model replays passed; [results,explicit hypothetical service table
and limits](../experiments/streaming-range-model/report.md#offline-result).
Six arithmetic/read-pattern/replay tests0.055 s,zero new GPU/Slurm allocation.
The same low/high choices survive both scenarios. Unsupported capacities still
need measured or honestly projected numerical cases; no global-optimum/default/
full-size ETA claim. The current library can execute a RAM-admitted calibrated
range configuration; broad consumer calibration and caller configuration remain.

### Bound client configuration and larger kernel evidence (STREAM-098)

Trusted bounded JSON/application configuration now binds explicit RAM/headroom/
transport/disk,available CPU/GPU variants,range model/environment and implementation
revision. Rank and execution use one immutable snapshot through existing shared
code. Sources/work/upload remain caller-owned;upload stays generic and CLI local
mode/defaults remain unchanged. No model-less fastest choice or automatic GPU probe.
[Usage](streaming-transport.md#reusable-client-configuration).

Next numerical coverage is a [larger wide-field RAM curve](../experiments/streaming-memory-spectrum/report.md):
one2^25-point s18-field transform,CPU/GPU forward/inverse at0/40/80/160 MiB cache.
Same arithmetic/tile schedule,independent oracle,preload/final-flush and I/O/device
controls. This is a component profile rather than encoding at every RAM point.
Fits existing one-H200/4-core/16-GiB-host/2-GiB-retained/20-minute-controller budget;
expected1344 MiB fixture storage,phase cache160 MiB,rough numerical450–650 s.
900-s numerical cutoff uses current controller headroom;old suites keep600 s.
Do not promote a mode or import kernels as complete API costs without the other
setup/output/transport components and explicit geometry/calibration uncertainty.


Larger component profile **96202 submitted**; [frozen source/receipt/resources](../experiments/streaming-memory-spectrum/report.md#submitted96202).
1442 inputs and static memory shape checked;ordinary CPU/GPU config/model/traffic,
controller and exact scheduler preflight passed. Completion notifier registered
outside Git;no monitoring. Await completion before importing new numerical points.


### Verified wider curve and reusable calibration (STREAM-099)

96202 passed all16 CPU/GPU sample/oracle/inverse/I/O/device checks;1442 frozen
inputs,library and1344 MiB retained fixtures verified. Runtime573.010 s overall,
479.063 s numerical. [Maintained result table](../experiments/streaming-memory-spectrum/report.md#verified-result96202).
Full160-MiB cache adds160 MiB principal RAM,eliminates95.72% of backing payload,
yet complete transform improves only5.20% CPU/12.86% GPU;arithmetic/packing and
transfers remain. No automatic mode/default or full s18 estimate changes.

Import95052/96202 as six exact-shape component calibrations with bounded cache
interpolation and explicit `file-transform` boundary. Offline exact-point/held-out
checks cover both backends;no new encoding run. Keep independent per-transform
serialized curves distinct from native/pipeline cache measurements and full API
models. Extend complete forecasts only with all remaining components and explicit
projection assumptions,using historical full CPU/GPU endpoints for consistency.


Component import passed: [six models,48 exact values,24 held-out predictions](../experiments/streaming-transform-calibration/report.md#offline-result).
Maximum observed interpolation error1.23% CPU/3.22% GPU,not a confidence bound.
No new GPU allocation or encoding run. Next expand complete forecasts from
coupled-coefficient profiles and independent complete endpoints,with all remaining
setup/output/transport and any geometry/lifetime projection explicit. Unsupported
combinations remain unknown;do not apply independent FFT gains to pipeline caches.


### Complete scenarios and decision-changing profile (STREAM-101)

[135-row forecast study](../experiments/streaming-complete-forecast/report.md#complete-grid-result)
and [visible budget table](encoding-budget-forecasts.md) now cover the requested
s16–s18 ×16/24/32/48/64-GiB grid with headroom sensitivity.45 projected configs
replay through the existing client;no model-less selection or default promotion.
Separate baseline stage clocks from hypothetical transfer and coupled-cache
response. Historical GPU cross-size sanity residual6.92% versus CPU53.53% exposes
how limited an unqualified NlogN law would be. s18 fixed64-MiB tiles need fused
levels6/5 rather than s17 levels7/6;this schedule adjustment is projected and
checked by metadata admission,not a new measured s18 run.

Nominal compact GPU complete time at48–64 GiB approaches/crosses the native-file
baseline,but this relies on transferred s10 low-fraction cache behavior. s16 at
24 GiB also crosses a full native coverage threshold. These are material decisions,
so the next [bounded coupled profile](../experiments/streaming-coupled-cache/report.md)
measures real s16/s18 field arithmetic at the relevant cache fractions,on both
backends. Uses a synthetic five-FFT coefficient operator with independent checks,
not full preprocessing/encoding. Existing resource caps remain unchanged.


Targeted coupled measurement **96875 submitted** within unchanged admitted limits;
[receipt/source/preflight/resources](../experiments/streaming-coupled-cache/report.md#submitted96875).
Tiny CPU proofs passed,both backend tiny preflights precede the32 timed cases.
1455 source inputs and tools/fresh namespaces/free space/scheduler request checked.
Notifier registered outside Git;no monitoring. Dependent forecast updates await
terminal evidence. No critical non-obvious design decision required user input.


### Measured-width cache response (STREAM-102)

96875 passed32 timed CPU/GPU cases,tiny direct-Go/GPU preflights and all source/
library/payload/profile/I/O/device checks;397.798 s controller. [Exact table](../experiments/streaming-coupled-cache/report.md#verified-result96875).
At s18,3–10% serialized cache barely changes CPU time,while native can regress;
GPU serialized partial cache is more useful. Full native gains are12.41% CPU/
41.53% GPU at s16 and37.00%/81.50% at s18,not the old s10 ratios. Refit forecasts
and keep source-field/geometry assumptions explicit;no full-size ETA/default
changes. Field17 still needs direct evidence,especially serialized24–64-GiB
coverage near a half-workspace boundary. Do not interpolate that as a measured
field17 gain or spend RAM for negligible uncertain CPU differences.


Forecast-03 refit passed135 scenarios/45 config reranks. [Current budget table](encoding-budget-forecasts.md)
now shows negligible projected CPU benefit at24–32 GiB and serialized RAM cache
preferred over the old native-cache hypothesis at s18. Geometry/storage remain
uncertain;do not promote a cache for tiny apparent gains. Field17 still proxies18,
with14–62% serialized coverage crossing a half-workspace boundary. A [targeted
field17/order probe](../experiments/streaming-coupled-s17/report.md) now covers that
range and repeats field18 low-cache choices in reversed order. Same resource caps,
no full encoding or new isolated optimization before this model check.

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


### STREAM-103 selection coverage and next bottlenecks

Complete reference forecasts now cover the requested16/24/32/48/64-GiB points on
both backends with direct field response evidence,retained uncertainty and
combined availability/disk-constrained public-client configurations. The generator
also accepts off-grid16–128-GiB allowances;40 GiB passed without numerical work.
This completes the initial HPC model-to-selector connection. It does not solve
consumer calibration or prove a global optimum. Changing hardware/workers/storage
requires an explicit model;unknown schedules stay unranked.

No new full encoding is justified by these small differences. For CPU,prioritize
native arithmetic/vector execution over another cache-only sweep:the full s17
profile attributes67.4% of samples to native executable code and22.9% to cgo
(native work may be charged there). The existing [symbolized analysis](../experiments/streaming-native-profile/report.md)
already resolves general field multiplication28.893% and fixed-coefficient
multiplication19.710% of all CPU samples. Reuse that evidence and counted callback
clocks;sample shares are not independent wall-time decomposition. Next compare
zero/one and extension-constant arithmetic shortcuts before larger lookup tables
or architecture-specific multiplication. Keep the current portable path while
benefit is unmeasured;validate CPU-only and GPU-assisted behavior separately. GPU priorities remain transfer/vector/Taylor arithmetic
according to separate clocks;do not infer CPU benefit from CUDA speedups. Keep
known fitting alternatives,profiles and configurations. Additional RAM/cache
alone is not evidence that the remaining CPU arithmetic cost disappears.


STREAM-104 begins the [optional arithmetic shortcut comparison](../experiments/streaming-arithmetic/report.md):
zero/one base products and commutative fixed-delta ordering,no new buffers/tables.
Both modes retain the same canonical representation and public APIs. Independent
wide oracle and CPU/GPU setup/component timing and mode-specific Go proofs passed
96880 below. Default remains portable mode0;wider-table validation is separate.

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
[16 samples,resources and limits](../experiments/streaming-product-tables/report.md#verified-result96882).
CPU complete change−7.0% to+3.3%,GPU−8.2% to+14.2%;transpose variation dominates
several changes. Extra owned host metadata4.706 MiB in the test geometry,setup
~20–25 ms extra;no device/workfile/cache/I/O growth. Retain four-bit table and
scalar-mode0 defaults. Controller6 min58.088 s;max numerical RSS376.465 MiB,
ownedGPU14.138 MiB(context extra),not isolated client memory. No full-size result
or changed full-size forecast. Next:[optional CPU carryless products](../experiments/streaming-field-clmul/report.md),
with portable fallback,identical canonical representation,local exhaustive/wide/
fallback proofs passed,and both backend component/setup validation pending.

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


### Coupled arithmetic/cache check (STREAM-110)

[Bounded experiment and resource plan](../experiments/streaming-coupled-arithmetic/report.md).
The validated CPU arithmetic option is now included in conditional complete-cost
selection, with explicit phase-share/cache assumptions. Next test the existing
five-transform coefficient operator with both policies and representative cache
fractions on CPU/GPU. Reuse small fixtures, not a full database benchmark. Use
per-phase clocks to revise the combined model only where evidence supports it;
keep actual full-vector geometry and small coupled geometry distinct. Then
optimize the dominant Taylor/private-I/O cost on the recommended GPU path.
Keep both backends, explicit options and the known faster fitting alternatives.


### Coupled evidence and Taylor transfer decision (STREAM-111)

[96893 passed](../experiments/streaming-coupled-arithmetic/report.md#verified-result96893).
CPU complete components improve14–17%; row/column absolute savings are similar
with/without cache, supporting the current combined forecast at measured fractions.
Keep half-native-share plus zero/full sensitivities; full-size compute share stays
unknown. Do not credit GPU arithmetic with the observed transpose variation.

Before implementing another Taylor layout, quantify source-slot duplication at
true s17/s18 schedules using the existing cursor/source/union logic. The
[bounded audit](../experiments/streaming-taylor-transfer/report.md) groups equivalent
tickets instead of allocating domain data. Compare grouped counts with exhaustive
small cursors and preserve both CPU/GPU snapshot/degree correctness. A compact
indexed interface could avoid expanding repeated sources, but extra map handling,
transfer calls and kernel indexing have unknown runtime cost. Counts alone do
not justify implementation/default promotion or changing complete forecasts.
If the saving is substantial, prototype that interface as an explicit option and
measure both backends before integrating it; otherwise target another Taylor cost.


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


### Taylor-only complete model and selection (STREAM-114)

[96922 passed](../experiments/streaming-union-client/report.md#verified-result96922).
Use matched Taylor clocks, not complete ratios contaminated by transpose variation.
The [offline complete model](../experiments/streaming-complete-forecast/report.md#union-phase-selection-stream-114)
now offers explicit compact union choices under the measured clmul host policy,
retaining packed alternatives and exact keys. Default half-transfer of the small
Taylor gain, plus zero/full sensitivities, makes geometry assumptions visible.
No gains are assigned to transpose, output, setup, network or GPU arithmetic.
The existing row/column native-share assumption remains separate. Current
[RAM table](encoding-budget-forecasts.md) targets 16/24/32/48/64 GiB total on HPC;
resource admission and opt-in config load/rerank are exact, runtime is projected.

Next target residual byte-field conversion/host work identified in the retained
full-size CPU/GPU profiles. Existing native codec kernels already passed error/
representation and directional transform checks; repeat neither a kernel sweep
nor a full database benchmark. A matched coupled operator under the newly selected
union/clmul schedule can determine whether conversion is worth exposing to clients.
Measure both backends and keep source/layout/private-I/O/setup boundaries explicit.
No principal-buffer/disk trade-off or default change is authorized by a projection.


### Residual conversion under union/clmul (STREAM-115)

[Coupled three-policy study](../experiments/streaming-union-codec/report.md):
reuse verified Go/native-both/native-decode codecs, actual byte I/O/cache and the
current union/clmul coefficient path. This closes a combined-path gap, not another
kernel/directional-transform sweep. Call counters prove native conversion and
Go-writer fallback; compare both CPU/GPU and preserve phase boundaries. Expected
benefit may be modest. No new buffers, public option, default or forecast price;
existing caps and fitting alternatives remain unchanged. Tiny wide unfused/private
cache references and codec error checks precede timed work. A three-arm summary
regression caught a shared two-arm summarizer assumption locally before admission;
no allocation spent on that controller issue.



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


### Explicit codec forecast cohorts (STREAM-117)

The next [offline comparison](../experiments/streaming-codec-forecast/report.md)
uses96926 Taylor-only ratios after the union/cache adjustments, with independent
zero/full codec-transfer sensitivities. Native decode+encode and decode-only are
separate explicit cohorts; Go controls remain. Compare16/24/32/48/64 GiB budgets
without enlarging public search limits. Reuse measured CPU/GPU operators and
verified canonical integration96928; no new numerical performance run. Publish
conditional choices only after Go135-row and zero-transfer27-row controls pass.
Host/device/principal-buffer/storage costs remain unchanged. Current forecast08
prices and API defaults remain the reference while this comparison is pending.

The offline codec comparison **97028 passed**, including432 scenarios,135 Go
and27 zero-gain controls,96 combined configuration replays:
[receipt and scope](../experiments/streaming-codec-forecast/report.md#submission97028).
Four CPU cores,16 GiB requested RAM,zero GPUs on HPC; conditional prices now appear in the primary RAM/scaling tables; API defaults
and complete-run measurements remain unchanged.


### Retaining known fitting configurations (STREAM-118)

Bounded quarter/half/full cache search can miss a known faster smaller-RAM point
when the available RAM grows. Compare trusted calibrated configurations through
one shared selector under current RAM/headroom/transport/disk constraints. Preserve
each configuration's earlier principal cap, all explicit backend/worker/mode flags,
model provenance and unknown/rejected alternatives. Do not force additional RAM
into cache, interpolate unknown costs or enlarge per-config search/model limits.
A selected client must use the same capped options for encoding. Validate CPU/GPU
metadata, actual tiny streamed output, and replay the existing forecast configs;
reuse existing phase data rather than launching full databases.

Shared configuration-selection gate **97030 passed**:
[evidence](../experiments/streaming-config-selection/report.md#verified-result97030).
The main RAM/scaling tables now use its actual retained choices; raw97028 per-budget
prices remain linked. No new full-size encoding was run.


### True-width row/column phase costs (STREAM-119)

[Prepared bounded phase probe](../experiments/streaming-vector-phase/report.md)
compares the existing portable+Go and clmul+native policies around actual private
byte reads,vector layout/callbacks and writes at s17/s18 vector lengths. Include
CPU/GPU,8/64-MiB batches and first/end affine origins; measure setup,callback,
layout,read/decode,encode/write and fsync separately. Preserve direct Go Horner,
full paired/inverse hashes,actual native codec calls and persisted Go readback.
No new kernel or full database run. Old CPU rows+columns are58.6% of measured
encoding,while current prices assume50% native work. This probe can change that
CPU assumption by material hours or identify the next bottleneck. Warm HPC private
file timings do not establish consumer/cold-I/O or arbitrary-cache behavior.
Keep current projections until evidence is verified; resource budgets are unchanged.

Actual-vector phase comparison **97032 passed**:
[exact CPU/GPU phase shares and evidence](../experiments/streaming-vector-phase/report.md#verified-result97032).
CPU phases improve44–47%;GPU host layout accounts62–66% of aggregate selected
vector-phase time. These are components,not full encoder gains.50% full-workload
native share remains a scenario until a component-informed forecast is composed.


### Native layout at actual vector lengths (STREAM-120)

[Existing native layout probe](../experiments/streaming-vector-layout/report.md)
holds clmul/native codec fixed and compares scalar/native host rearrangement using
the same source buffers,callbacks,private I/O and GPU payload at actual s17/s18
vector lengths. Prior94948/94954 evidence covered shorter vectors. Reuse shared
phase/oracle/validation helpers;prove two actual native layout calls per batch,
paired output/inverse/Go Horner/readback and unchanged traffic/owned GPU. No new
kernel or production default. Record each backend separately,including small-batch
regressions;gain must survive surrounding phase work. Then compose measured-share
CPU and any supported layout scenario with the50% native-share reference retained.

Actual-width native-layout comparison **97034 passed**:
[64-MiB benefit,8-MiB regressions and full evidence](../experiments/streaming-vector-layout/report.md#verified-result97034).
Only matched64-MiB layout savings enter the now-verified conditional scenario97080.
Scalar defaults and legacy controls remain;see[forecast evidence](../experiments/streaming-phase-forecast/report.md#verified-result97080).


### Phase-informed cost composition (STREAM-121)

[Offline forecast plan](../experiments/streaming-phase-forecast/report.md) combines
97032's reference CPU callback share with97034's64-MiB layout-only gain. Preserve
legacy50%/whole-response controls and explicitly select93%/residual-native as a
separate scenario. Caching cannot eliminate callback computation:apply response
outside modeled CPU native work,then arithmetic savings,then layout savings on
remaining Rows/Columns only. Cap layout credit outside remaining CPU callbacks;
retain zero/full transfer sensitivities and give no output/transpose/network gain.
Prefix geometry/cache/storage transfer stays conditional.8-MiB layout is unpriced.

Keep scalar/native-layout codec cohorts separate to preserve public search bounds.
Require modeled resource/cost dominance before excluding native scalar from the
15-config portfolio;keep its control files and flags. Incompatible scenario
assumptions get different model environment identities. Reuse shared metadata
planner and retained-config selector;verify legacy/zero-gain controls and source/
config replays with zero GPUs. Do not run full encodings at each RAM point.


### Compute response of recommended coefficients (STREAM-122)

**97080 passed**621 scenarios and30 retained selections;the main RAM and scaling
reference tables now show the separate component-informed scenario,with legacy
prices retained. Exact configuration controls do not establish predicted runtimes.

Next[bounded worker comparison](../experiments/streaming-coefficient-workers/report.md):
keep the four-core allocation/Go scheduler and compare1/4/2 native workers on the
same selected union/clmul/native-codec coefficient operation,CPU-only and GPU-assisted,
fields17/18,zero and partial cache. Report phase/setup/I/O/scratch/resources,not just
kernel speedup. Reuse independent oracle,profiles,hash proofs and launch guards.
This resolves whether the next effort should target existing parallel computation
or work insensitive to native workers. No full-size run,resource increase,default
change or8/16-worker price is inferred. Keep actual-width geometry limits visible.

Worker comparison **97087 passed**:[phase/resource evidence](../experiments/streaming-coefficient-workers/report.md#verified-result97087). The existing complete-cost forecast stays four-worker;bounded worker response is not a full-geometry calibration.


Worker response **97087 passed**: [CPU/GPU phase results](../experiments/streaming-coefficient-workers/report.md#verified-result97087).
CPU coefficient work benefits from four native workers; shared host transpose is
less responsive. Existing four-worker full-cost projections stay unchanged.
Next: [blocked local transpose, with no added buffers or I/O](../experiments/streaming-square-transpose/report.md),
validated against the earlier loop on both backends before claiming a complete gain.


### Shared local transpose (STREAM-123)

Use97087's worker responsiveness and source inspection to target the shared host
transpose. Change only local square-tile traversal and whole-slot swaps;retain
allocation,private I/O,2:1 shuffle,field representation and all arithmetic. No
memory–time trade-off or new production flag is introduced. Independent opaque-byte
and file/inverse/error tests plus a short local kernel screen pass. Next compare
the exact earlier loop and blocked helper in matched CPU/GPU coefficient operators,
with zero/partial cache,profiles/source seals/logs and unchanged resources. Include
256/2048-edge local kernels to expose geometry dependence. No complete database
run is needed. Update selected cost forecasts only after applicable evidence;
component shares alone are insufficient to claim full s18 speedup.

Paired shared-transpose job **97090 passed correctness**: [mixed complete timings](../experiments/streaming-square-transpose/report.md#verified-result97090). No complete-cost forecast gain is priced.


Shared transpose **97090 passed correctness**: [paired CPU/GPU results](../experiments/streaming-square-transpose/report.md#verified-result97090).
Local loops improve with zero allocations, but complete coefficient timings are
mixed, including CPU regressions. **No complete-cost forecast gain is credited.**
Next: [shared host storage/conversion clocks](../experiments/streaming-transpose-storage/report.md),
with production clocks disabled and larger-tile RAM costs explicit.


### Transpose storage and conversion diagnostic (STREAM-124)

97090's faster local kernel did not yield consistent complete coefficient savings.
Separate read/conversion/allocation,local layout and write/conversion/allocation
clocks in the shared host stage,keeping production observation disabled. Compare
noncontiguous4096-square/2048-by-4096 shapes, native/five-byte storage,zero/16%
serialized cache,and edge256 versus1024/2048. Larger existing tiles use16/64 MiB
paired buffers versus1 MiB;no client mode is selected yet. Verify every persisted
coordinate,logical bytes/calls,inverse and clock-on/off behavior. Use zero GPUs
within current CPU resources;both numerical backend integrations already pass97090.
This is a storage-stage diagnostic,not another GPU optimization benchmark or a
full encoding run. Use the result to choose I/O coalescing versus conversion/buffer
work;retain mixed outcomes and do not price a whole-workload gain prematurely.

Shared host diagnostic **97094 passed**: [phase/allocation evidence](../experiments/streaming-transpose-storage/report.md#verified-result97094). No full-encoding forecast gain is credited.


Shared storage diagnostic **97094 passed**: [phase/allocation evidence](../experiments/streaming-transpose-storage/report.md#verified-result97094).
Compact row transfers allocate roughly320 MiB more temporary data per measured
forward/inverse pair than native files. This is cumulative allocation, **not RAM
required by the client**. Next: [phase-owned conversion buffer reuse](../experiments/streaming-transpose-buffer/report.md),
with the existing maximum-transfer footprint and paired CPU/GPU validation.
Complete s18 runtime projections remain unchanged pending applicable evidence.


### Phase-owned compact conversion storage (STREAM-125)

97094 confirms per-row compact conversion allocation, while whole-phase write/I/O
variation can mask local-loop gains. Reuse staging within the existing largest
transfer footprint, separately for tiles and row shuffle. Keep all field validation
and logical I/O unchanged, retain native workspace/storage paths, and expose no new
slower mode. Validate helper/error/whole-square/rectangular cases, then compare the
same CPU/GPU coefficient operation with an exact factory-policy control. Record
cumulative Go allocation and complete phase/runtime/resource effects separately.
No larger tile, budget increase, full database run or forecast gain is assumed.

Paired conversion-buffer job **97098 passed**: [allocation and mixed timing evidence](../experiments/streaming-transpose-buffer/report.md#verified-result97098). No new complete forecast gain is priced.


Conversion-buffer validation **97098 passed**: [allocation/runtime/RSS results](../experiments/streaming-transpose-buffer/report.md#verified-result97098).
Cumulative Go allocation falls81–82% on both backends; complete runtime is mixed
and sampled peak RSS rises455→477 MiB. No full-size speedup or RAM saving is claimed.
Next: [same-code shared/local workspace comparison](../experiments/streaming-workspace-filesystem/report.md)
before further loop tuning. Current complete-cost projections remain unchanged.


### Private workspace filesystem response (STREAM-126)

97098 removes repeated allocation but leaves mixed complete timing. Compare the
same current implementation on shared NFS and node-local private files,with fixed
workers/options,CPU/GPU,field17/18 and zero/partial cache. Check the actual node's
mounts and free scratch first;skip numerical work if no distinct local filesystem
exists. Keep logs/profiles shared;copy/hash local payloads into admitted durable
storage after measurement and report persistence separately. The client already
accepts its workspace directory;no production API or algorithm change is needed.
This addresses storage-model uncertainty relevant to commodity clients,not another
full database benchmark. Warm local files do not establish cold SSD/consumer or
physical low-RAM costs. Existing admission covers4 cores/oneH200/16GiB host;
combined retained payload about602MiB and transient local copy about301MiB.

Shared/local workspace comparison **97101 passed**: [same-code phase evidence](../experiments/streaming-workspace-filesystem/report.md#verified-result97101). No new full-cost forecast credit or consumer-storage claim.


Workspace comparison **97101 passed**: [same-code CPU/GPU shared/local results](../experiments/streaming-workspace-filesystem/report.md#verified-result97101).
Warm local XFS reduces bounded coefficient time42–52% CPU and69–82% GPU,mainly in
transpose I/O. **These ratios are not full s18 speedups.** Current complete-cost
tables retain their shared-NFS workspace basis;local cache curves are not calibrated.
Next: [actual-stride local tile I/O](../experiments/streaming-local-stride/report.md)
with warm and private-file eviction advice within existing resource limits.


### Actual-stride local I/O (STREAM-127)

97101 shows storage location dominates much of the bounded GPU coefficient cost.
Before selecting a local-storage cost scenario,measure2048-square compact tile
pairs with actual s17/s18 row spacing,read/layout/write/fsync separately,under warm
and own-file DONTNEED advice. Use one2.5-GiB maximum sparse row band and capture only
its active rows plus recipes,within existing4-GiB scratch/2-GiB retained admission.
This deliberately preserves stride rather than two full-domain row bands;keep
that locality and cache limitation visible. Zero GPUs:shared host diagnostic only,
with CPU/GPU current integration already verified97101. No production code change.
Use applicable transfer/phase estimates to build a separate local scenario later;
do not carry NFS cache response over or multiply whole encoding by a warm ratio.

Local true-stride diagnostic **97103 passed**: [warm/advised-rate evidence](../experiments/streaming-local-stride/report.md#verified-result97103). NFS-based complete forecasts remain unchanged;no cold-device or full-encoding claim.


Actual-stride local probe **97103 passed**: [phase timings and cache caveats](../experiments/streaming-local-stride/report.md#verified-result97103).
At s18 spacing,40-MiB reads average34 ms warm versus419 ms after accepted private-file
cache advice. Next: [experimental1/4/16 in-flight row reads](../experiments/streaming-local-reads/report.md).
No production concurrency/default change;NFS-based budget forecasts stay separate.


### In-flight strided row reads (STREAM-128)

97103 confirms a material warm/advised read-rate gap at actual s17/s18 spacing.
Compare1/4/16 I/O readers with disjoint row destinations,per-reader staging and a
join before layout/write. Keep four allocated cores,zero GPUs;I/O concurrency is
not CPU worker count. Runtime includes queue/thread setup. Record added staging/
queue/runtime memory,all coordinate/inverse/error-join checks,unchanged bytes/calls
and durable payloads. This is an experimental helper,not a public client route or
default change. Promote only after useful timing evidence and paired CPU/GPU
integration/admission work. A separate transpose-only no-cache storage sensitivity
is published now without NFS cache response or multiplying whole bounded ratios.

Concurrent local-read diagnostic **97113 passed**: [actual-stride evidence](../experiments/streaming-local-reads/report.md#verified-result97113). Production integration now proceeds separately;main NFS forecasts remain unchanged.


Concurrent-read probe **97113 passed**: [actual-stride1/4/16 timings](../experiments/streaming-local-reads/report.md#verified-result97113).
At s18,four readers reduce warm40-MiB reads32→9 ms;16 reduce advised reads425→71 ms.
[Explicit production transpose readers](../experiments/streaming-transpose-readers/report.md)
now admit extra host storage and retain serial defaults;paired CPU/GPU validation
is pending. No new full-encoding forecast gain is priced from these I/O ratios.


### Shared configurable transpose reader pool (STREAM-129)

97113 supports explicit bounded read concurrency,but not a universal count. Add
per-transform2..16 readers,serial0/1 defaults,CLI flag and host admission. Keep
serial/concurrent conversion shared;aggregate counters on the main caller,join
errors and preserve paired-tile overwrite ordering. Report dedicated reserve in
complete plans and bind the option in runtime-model identity. Current source-only
unit/CLI/native-cache tests pass;next compare0/4/16 in actual CPU/GPU coefficient
execution on local files,retain payloads/profiles,and run focused race checks in
the allocation. Do not select defaults or price whole gains before that evidence.

Shared production-reader validation **97172 submitted**: [receipt, resources and result paths](../experiments/streaming-transpose-readers/report.md#submission97172). Serial defaults and full-cost forecasts remain unchanged pending applicable evidence.


### Bundled reader selection delivered (STREAM-131)

97172 passes all24 CPU/GPU coefficient cases,native cached-view and race checks.
The existing local generator now offers serial/4/16 readers,retains exact serial
prices,and allows explicit reader/gain-transfer overrides. The public selector
admits/ranks these variants under current RAM/disk/transport limits. Only tile reads
receive half of field/state-matched97113 gain by default;serial rectangular shuffle,
write/layout remain unchanged. Models separate incompatible assumptions. One focused
local metadata replay covers strict config/selection binding;no new job submitted.

This completes the immediate STREAM-130 bundled delivery:usable local projection
configs and reader selection with disclosed uncertainty. Local cache/other CPU/GPU
hardware costs remain unpriced rather than prerequisites for another benchmark
chain. Existing NFS tables and measured s17 outputs remain distinct;full s18 is
still unrun. Further work should address a concrete deployment/correctness gap or
material uncertainty,not repeat isolated tuning by default.


### Composed application entry delivered (STREAM-132)

Add `RunStreamingEncoding` as one shared Go entry for verified range adapters,
trusted configs,RAM/disk/CPU/GPU limits,workspace and generic upload. It reuses
selection and the same numerical encoder. Preview/report exposes the exact choice;
compute constraints remain in the immutable selected client through execution.
Fresh private files are owned/closed/retained;upload commit/abort semantics stay
unchanged. No heuristic hardware scaling or invented local cache curve is added.

Focused ordinary checks cover backend/device/worker filtering,preview side effects,
callback/workspace failure and one abort. One tiny native CPU output/reference case
also checks ambiguous Commit error ownership and execution of the reported plan.
Both backend choices are exercised in metadata;GPU kernels/storage retain97172
validation. No GPU numerical rerun,new benchmark or scheduler allocation for this
composition. [Usage/evidence](../experiments/streaming-client-entry/report.md).

The immediate client composition is complete. Further performance work should
address the known unpriced local-RAM cache benefit or a concrete deployment need;
unknown hardware/model coverage is documented,not another mandatory validation
chain. Full s18 and consumer-hardware performance remain unmeasured.
