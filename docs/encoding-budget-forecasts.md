# Conditional encoding forecasts by RAM allowance

Generate configurations with the[maintained self-contained tool](../tools/encoding_config/README.md).
Its calibrated snapshots preserve the assumptions and historical provenance below;
source organization does not change numeric forecasts or validation status.

Updated December 18, 2026, STREAM-122. **Phase-informed scenario97080 passed**
[all controls and configuration replays](../experiments/streaming-phase-forecast/report.md#verified-result97080).
[Selected costs and explicit options](../experiments/streaming-phase-forecast/runs/phases-01/publication.json),
[all30 retained selections](../experiments/streaming-phase-forecast/runs/phases-01/forecast-selection.json),
[raw621 scenarios](../experiments/streaming-phase-forecast/runs/phases-01/),
[active plan](streaming-optimization.md#complete-client-models-and-modest-ram-budgets-stream-100).
These are complete-cost hypotheses with exact principal-resource admission,
**not measured encoding times at these RAM budgets**. Full s18 encoding remains
unrun. Keep [complete measurements](encoding-status.md) separate;API defaults
remain unchanged. Explicit projection configurations are available to applications.

The[full s18 integration run](../experiments/streaming-s18-full/report.md) now
has submitted CPU97916 and GPU97917 (after shared preparation97915),using
CPU16 and one-H200/4-host,no-extra-cache,advised-read configurations with
2 GiB planned client payload. Its separate forecast is52.43/30.40 hours CPU/GPU,
not the warm-local table below. Shared input preparation97915 passed in31 minutes28 seconds;NFS adapter admission
and output readback are separately accounted. Full encoding times remain unknown;
CPU97916/GPU97917 outcomes have not been inspected.

## Portable profile-backed projections

STREAM-138 adds short CPU/optional GPU component profiles and within-range worker
interpolation to the local generator. [Verified97901 reference,method and assumptions](../experiments/streaming-hardware-calibration/report.md#verified-result97901),
[deferred laptop task](tasks/laptop-calibration.md). No new complete encoding time
is measured here;the tables below keep their original HPC environments/assumptions.

Use matching `--hardware-profile` and `--reference-profile` to create a separate
scenario. Explicit kernel,memory and file ratios affect separate phase budgets;
network throughput stays caller-supplied. Profile-backed RAM4..1024 GiB/CPU1..16
admission permits modest clients and intermediate worker counts;it does not prove
that all those plans fit or run at predicted speed. Unknown/missing calibration
is rejected. Slower memory modes remain explicit and faster offered fitting
alternatives stay in the selector. Residual service weights,Taylor kernel share
and default half transfer are hypotheses,not measured whole-client scaling or
runtime bounds. GPU kernel prices include transfer/host service;CPU and optional
GPU results remain distinct. Full s18 encoding and laptop validation are pending.

The first profile-backed HPC replay **97901 passed** (same source/target hardware,
not a laptop prediction). Warm-local,s18,32 GiB total allowance,100 MiB/s assumed
input/output selects the following;times are **modeled complete costs**,not measured
full encoding. Read/write/cache shares and half transfer remain hypotheses.

| Offered hardware | Selected backend/workers | Predicted runtime | Planned principal host payload | Planned owned-device payload | Private work/output disk |
|---|---|---|---|---|---|
|CPU only |CPU /16 |46.24 hours |1.329 GiB |0 MiB |384 GiB |
|CPU and one H200 |GPU-assisted /4 |24.20 hours |1.282 GiB |320 MiB |384 GiB |

Both choose four transpose readers and no extra cache for the warm scenario.
Headroom and transport reserve are additional;planned payload is not measured RSS.
The calibration itself peaked at358.461 MiB RSS and102.138 MiB owned GPU because
its batches differ from production. The CPU prediction differs from49.44 hours
below because it uses the newly measured kernel/worker curves and explicit residual
weights;that is not a measured runtime improvement. The original STREAM-137 and
NFS scenarios remain separately labeled. Missing options remain uncalibrated:
2805 CPU-only/3090 mixed variants at32 GiB,so fastest means among priced choices.
[All14 saved selections and environment](../experiments/streaming-hardware-calibration/runs/calibration-01/publication.json).

## Worker-aware local projections

STREAM-137,December21,2026. **Conditional predictions,not full encoding runs.**
[97677 passed](../experiments/streaming-worker-scaling/report.md#verified-result97677)
coefficient and actual-width CPU/GPU checks. The local generator now offers4/8/16
CPU workers within an explicit caller cap. GPU retains4 host workers because its
callbacks stayed flat. No further numerical benchmark was needed.

This separate scenario retains the local transpose/read-cache assumptions and
hypothetical100-MiB/s input/output. Other phase budgets remain inherited full-run
anchors. Worker ratios affect only existing clmul native callback floors and
remaining union/codec Taylor phase,with explicit **half transfer**. They do not
scale whole-client latency,transpose,layout,setup,output or transport. Reference
hardware is HPC Xeon6710E;GPU assistance is one H200 under512 MiB owned-device
admission plus context. Worker measurements use a fixed16-core allocation and
GOMAXPROCS4. Commodity CPU/GPU transfer and full-size memory/time remain unknown.

At **32 GiB total RAM**,including20% headroom and256 MiB transport reserve:

| Field / local-read assumption | CPU4 workers | CPU8 workers | CPU16 workers | GPU-assisted,4 host workers |
|---|---|---|---|---|
|s17 / warm |14.08 hours |12.37 hours |11.69 hours |5.69 hours |
|s17 / advised-read |15.39 hours |13.68 hours |13.00 hours |7.00 hours |
|s18 / warm |59.57 hours |52.30 hours |49.44 hours |24.20 hours |
|s18 / advised-read |65.51 hours |58.23 hours |55.38 hours |30.14 hours |

When **16 CPU workers are admitted**,the RAM choices below follow the existing
Go planner. GPU prices/cache remain the separate four-worker local table below.
Warm CPU scenarios select no additional cache and predict11.69 hours at s17/
49.44 hours at s18 across these RAM allowances;that is the limited model's outcome,
not proof that more RAM cannot improve other schedules or full resident encoding.

| Total RAM | s17 CPU16,advised-read | s18 CPU16,advised-read | s17 selected serialized cache | s18 selected serialized cache |
|---|---|---|---|---|
|16 GiB |13.14 hours |55.52 hours |11.40 GiB |11.22 GiB |
|24 GiB |13.07 hours |55.45 hours |17.80 GiB |17.62 GiB |
|32 GiB |13.00 hours |55.38 hours |24.20 GiB |24.02 GiB |
|48 GiB |12.86 hours |55.24 hours |37.00 GiB |36.82 GiB |
|64 GiB |12.76 hours |55.10 hours |49.80 GiB |49.62 GiB |
|96 GiB |12.58 hours |54.82 hours |75.40 GiB |75.22 GiB |
|128 GiB |12.55 hours |54.54 hours |80.00 GiB |100.82 GiB |

Four→sixteen workers require four times the admitted native CPU capacity and an
extra24 MiB vector scratch at s17/48 MiB at s18;the same total RAM can therefore
retain slightly less cache. Thread/runtime/OS headroom remains necessary.
Private work/output still requires80/384 GiB. CPU16's roughly17% projected wall-time
reduction in the warm s18 scenario is not a reduction in allocated core-hours.
Four-worker controls remain,with no automatic worker/default promotion.

Use `--cpu-workers 16 --worker-policy auto` to offer all known counts through16,
`fixed` to pin the specified count,and `--worker-gain-transfer` to expose response
assumptions (default0.5;zero preserves four-worker prices). Generator default cap
is4. `RunStreamingEncoding.Compute.MaxCPUWorkers` enforces the actual execution
allowance;direct selector users must offer only admitted compute. Unknown worker
counts are unpriced,not zero. Different assumption scenarios never compete.

[Composition,commands and limitations](../experiments/streaming-local-config/report.md#worker-aware-selection-stream-137),
[saved admitted choices/previews](../experiments/streaming-local-config/readiness/workers/)
cover56 RAM selections,24 compute-cap previews and8 exact four-worker price controls.
Existing numerical97677 validates both backends;metadata replay creates no GPU
context,source payload or workfile. Full s18 encoding remains unrun. The original
four-worker NFS and local tables below retain their own assumptions and provenance.

## Reference environment and accounting

**These complete forecasts retain shared-NFS private workspace timings.** Local
XFS component evidence97101 is faster but warm/bounded. Actual-stride probe97103
shows a large warm/advised read gap;[local phase-only sensitivities](#local-transpose-only-sensitivity-without-extra-cache)
are separate. Do not transfer whole ratios or NFS cache curves to a local client.

The reference is **HPC Xeon6710E,four CPU workers**,with **one H200** for GPU
assistance (512 MiB owned-device cap,context extra). Other CPUs/GPUs/worker counts
remain uncalibrated for these complete models. The [verified worker-scaling suite](../experiments/streaming-worker-scaling/report.md)
compares4/8/16 native workers using bounded coefficients and true-width vectors;
job97677 passed with16 allocated cores. Its CPU phase responses now support
conditional worker-price integration;the original four-worker tables below stay
separate from any higher-worker scenario. RAM is the total planning allowance:20% headroom(minimum2 GiB),
256 MiB transport reserve and4 MiB verified source chunks included. Principal
buffers do not establish total RSS/OS file-cache requirements on commodity clients.
Transport assumes effective100 MiB/s input/output,5 ms/fetch and50 ms/commit,
without overlap;at s18 this adds about2.35 hours. Existing warm input service may
also remain inside the measured baseline;this is not measured network latency.

## Current component-informed scenario

The separate97080 scenario reserves modeled CPU callback computation outside the
cache response. Its93% reference native-work share is informed by aggregate warm
row/column phases97032,**not a measured whole-workload/cache/prefix fraction**.
Arithmetic savings apply only to that native portion. This avoids counting cache
and arithmetic savings against the same work;it remains a composition hypothesis.

Compact s17/s18 uses explicit clmul arithmetic,union Taylor sources and native
private-field conversion. Native layout receives only matched64-MiB layout-clock
savings97034,with half transfer;callback/I/O/fsync variation earns no layout gain.
CPU callback work remains excluded from layout credit. Small batches retain scalar
layout because most8-MiB samples regressed. Taylor and codec receive independent
half-transferred phase-only gains. The chosen CPU/GPU native-layout cohorts both
use decode+encode at s17/s18;this does not promote a library default. Clmul on the
GPU path describes its host policy,not faster device arithmetic.

| Total host RAM | s17 CPU compact | s17 GPU compact | s18 CPU compact | s18 GPU compact |
|---|---|---|---|---|
| 16 GiB | 14.17 hours | 5.39 hours | 62.49 hours | 25.71 hours |
| 24 GiB | 13.67 hours | 4.83 hours | 62.49 hours | 25.11 hours |
| 32 GiB | 13.56 hours | 4.66 hours | 62.49 hours | 24.51 hours |
| 48 GiB | 13.56 hours | 3.95 hours | 62.47 hours | 23.49 hours |
| 64 GiB | 13.11 hours | 3.53 hours | 61.03 hours | 22.77 hours |

Native-file GPU reference remains **28.02 hours at s18** across these allowances;
its scalar/packed policy receives no union/codec/layout gain. CPU-only excludes
CUDA;GPU-available compares admitted CPU/GPU alternatives. At s16,prior forecasts
remain3.56 hours CPU/0.77 hours GPU at16 GiB and3.48/0.71 hours at24–64 GiB.
CPU s16 is a weak projection from an older CPU s15 anchor,not a full CPU s16 run.
No s16 union/layout gain is invented.

The shared selector retains known faster fitting configurations:CPU s17 retains
its32-GiB cap at48 GiB;CPU s18 retains its16-GiB cap at24/32 GiB. Additional RAM
is not forced into cache when noisy measured cache curves predict a slower result.
This is selection among explicit configurations,not smoothed measurements.

## Memory and disk trade-offs

Compact private work plus growing output requires **80 GiB at s17/384 GiB at s18**;
native-file requires128/512 GiB. Tight output34/144 GiB is already included in
these combined peaks. More RAM does not automatically remove file extents. A
streamed final output does not replace internal random-access work files. Allow
filesystem margin and remote output storage;full-size RSS remains unmeasured.

Maximum offered serialized cache at16/24/32/48/64 GiB total RAM is11.42/17.82/
24.22/37.02/49.82 GiB at s17 and11.27/17.67/24.07/36.87/49.67 GiB at s18.
The selector can choose less. Native arithmetic-word and serialized byte caches
have different coverage per GiB;private-file representation is a separate choice.
Layout adds no principal host/device/disk payload;union metadata is at most1 KiB
within existing reserves. Native codecs retain existing conversion staging.

## Independent sensitivities and limitations

Each value below varies one gain while keeping the selected configuration and
all other assumptions fixed. Values span16–64 GiB target allowances;they are
**neither confidence intervals nor conservative bounds**,and are not re-ranked
under the changed assumption. See the selected raw sensitivities above.

| Separate s18 sensitivity | CPU-only | GPU-assisted |
|---|---|---|
| Zero arithmetic gain,unchanged native-work floor |83.28–84.75 hours |22.77–25.71 hours |
| Zero union gain |63.02–64.49 hours |25.43–28.37 hours |
| Full union transfer |59.04–60.50 hours |20.11–23.05 hours |
| Zero codec gain |61.83–63.34 hours |23.82–26.96 hours |
| Full codec transfer |60.22–61.65 hours |21.73–24.46 hours |
| Zero layout gain |61.70–63.17 hours |23.56–26.62 hours |
| Full layout transfer |60.35–61.81 hours |21.99–24.81 hours |

Cache curves preserve every normalized observation,including regressions:
[96875/96878](../experiments/streaming-coupled-s17/report.md#verified-result96878).
[96891](../experiments/streaming-runtime-arithmetic/report.md#verified-result96891)
prices field-matched CPU callbacks;[96893](../experiments/streaming-coupled-arithmetic/report.md#verified-result96893)
supports additive savings only at bounded geometry. [97032](../experiments/streaming-vector-phase/report.md#verified-result97032)
and[97034](../experiments/streaming-vector-layout/report.md#verified-result97034)
measure true-width vector phases,not whole-database behavior.
[96922](../experiments/streaming-union-client/report.md#verified-result96922) and
[96926](../experiments/streaming-union-codec/report.md#verified-result96926) supply
Taylor-only union/codec ratios;complete timings were mixed,so transpose noise
receives no gain. [96928](../experiments/streaming-codec-client/report.md#verified-result96928)
checks all codec CPU/GPU outputs. Combined prefix/full geometry,cache/storage
interaction,cold I/O and transfer of all these component gains remain uncertain.
No consumer prediction,other worker-count speedup,CPU native-file result or full
s18 runtime is established. Metadata control success proves cost/configuration
composition,not a universal fastest implementation or TRL5 acceptance.

## Legacy reference retained separately

The prior97028/97030 scenario assumes50% native share and applies cache response
to the complete coefficient cost before arithmetic savings. It is retained for
historical reproduction;its different composition must not be ranked against the
new scenario as though they were distinct implementation choices.

| Total host RAM allowance | s17 CPU compact | s17 GPU compact | s18 CPU compact | s18 GPU compact | s18 GPU native-file reference |
|---|---|---|---|---|---|
|16 GiB |15.86 hours |5.60 hours |72.59 hours |26.62 hours |28.02 hours |
|24 GiB |14.67 hours |5.01 hours |72.59 hours |25.99 hours |28.02 hours |
|32 GiB |14.44 hours |4.83 hours |72.59 hours |25.37 hours |28.02 hours |
|48 GiB |14.44 hours |4.09 hours |72.53 hours |24.31 hours |28.02 hours |
|64 GiB |13.36 hours |3.65 hours |69.14 hours |23.56 hours |28.02 hours |

[Legacy codec grids](../experiments/streaming-codec-forecast/runs/cohorts-01/),
[legacy retained selections97030](../experiments/streaming-config-selection/runs/selection-01/forecast-selection.json).
Historical forecast02–08 and Go/native-scalar/decode-only controls remain intact.
The97080 study reproduces54 legacy rows,27 zero-layout rows and135 matched
layout/scalar resource-dominance rows. Dominance is conditional on the model;
scalar is still available when the layout transfer does not hold.

## Configuration and reproduction

The[local configuration generator](../experiments/streaming-local-config/report.md)
now packages the separate transpose-only local scenario for the existing range
client and CPU/GPU selector,with caller RAM,disk and transport inputs. This is a
usable explicit projection configuration,not a replacement for measured calibration
or the NFS cache table. Serial/4/16 readers and serialized pipeline caches now
compete against no-cache under the explicit [local cache hypothesis](#local-ram-selection-with-explicit-cache-costs).
97172 passes both backends,native cache and the race check. Reader concurrency
prices only partial tile-read gain;cache pricing is separate and charges allocation
and final flush. No arithmetic or cached-write gain is assumed.
No new benchmark is required for generating or selecting these metadata configs.


The shared planner accepts total RAM/headroom,device/private-disk/transport limits
and explicit CPU/GPU options. See[client selection](streaming-client.md) and
[generic transport API](streaming-transport.md);`pir-encode` remains a local-file CLI.
Check`StreamingCPUArithmeticAvailable("clmul")` before offering that policy.
Only include GPU variants when the client has a supported GPU. Unknown costs are
uncalibrated,not zero. A fully resident32-core CPU measurement is not a memory-only
comparison against these four-worker forecasts.

The[forecast generator](../experiments/streaming-complete-forecast/run.py) retains
`--native-phase-share`,`--cache-composition`,`--vector-layout`,
`--layout-gain-transfer`,`--taylor-gain-transfer`,`--codec-gain-transfer`,
`--field-codec`,`--cpu-arithmetic`,`--taylor-snapshot` and
`--allow-projection-configs`. Default generator arguments reproduce legacy prices;
changed assumptions carry distinct model environment identities. API defaults
remain portable/Go/scalar/packed unless explicitly selected. Faster fitting known
alternatives stay available;unknown runtime cost is not free improvement.

Reproduce the verified study with its frozen revision and[runner](../experiments/streaming-phase-forecast/run.py).
Verify saved evidence with`python3 -B experiments/streaming-phase-forecast/analyze.py`,
then render this table using`python3 -B experiments/streaming-phase-forecast/publish.py`.
Next inspect native worker response of the selected coefficient operation on both
backends;[bounded plan](../experiments/streaming-coefficient-workers/report.md).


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


## Local RAM selection with explicit cache costs

STREAM-133,December18,2026. **Conditional predictions,not new full encodings.**
The generator now offers existing serialized pipeline caching as well as no-cache
for each reader policy. Exact RAM admission includes numerical/source/transport
buffers and20% headroom;principal cache size below is not total RSS. CPU remains
four HPC Xeon6710E workers;GPU adds one H200 with the prior512-MiB owned-device
budget and context extra. Input/output service remains hypothetical100 MiB/s.
Private work/output is still80 GiB at s17/384 GiB at s18;RAM does not remove file
extents. Other phase costs remain the historical anchors,so these are still only
partial local-storage models,not complete local-device calibration.

These tables use **advised-eviction read rates**,half transfer of matched reader
and cached-read savings,and warm serialized file service as a proxy for cache
copy/conversion and allocation. Final flush uses warm write+fsync rate. These are
explicit editable assumptions,not measured cache-kernel rates,cold-device bounds
or confidence intervals. Only transpose/read-shuffle savings are credited;
no arithmetic,cached-write or source-read gain is invented.

### s=17: advised-read scenario

| Total RAM | CPU-only predicted runtime | GPU-assisted predicted runtime | Selected serialized cache |
|---|---|---|---|
| 16 GiB | 15.53 hours | 7.14 hours | 11.42 GiB |
| 24 GiB | 15.46 hours | 7.07 hours | 17.82 GiB |
| 32 GiB | 15.39 hours | 7.00 hours | 24.22 GiB |
| 48 GiB | 15.25 hours | 6.86 hours | 37.02 GiB |
| 64 GiB | 15.15 hours | 6.76 hours | 49.82 GiB |
| 96 GiB | 14.98 hours | 6.58 hours | 75.42 GiB |
| 128 GiB | 14.94 hours | 6.55 hours | 80.00 GiB |

### s=18: advised-read scenario

| Total RAM | CPU-only predicted runtime | GPU-assisted predicted runtime | Selected serialized cache |
|---|---|---|---|
| 16 GiB | 65.65 hours | 30.27 hours | 11.27 GiB |
| 24 GiB | 65.58 hours | 30.20 hours | 17.67 GiB |
| 32 GiB | 65.51 hours | 30.14 hours | 24.07 GiB |
| 48 GiB | 65.37 hours | 30.00 hours | 36.87 GiB |
| 64 GiB | 65.23 hours | 29.86 hours | 49.67 GiB |
| 96 GiB | 64.95 hours | 29.58 hours | 75.27 GiB |
| 128 GiB | 64.67 hours | 29.30 hours | 100.87 GiB |

For **warm local reads**,this hypothesis chooses **no extra application cache**
at every listed RAM point: s17 predicts14.08 hours CPU/5.69 hours GPU;
s18 predicts59.57 hours CPU/24.20 hours GPU. Cached-copy/conversion overhead plus
preparation/flush can outweigh read savings. Larger RAM does not force that slower
mode. The advised scenario selects16 readers;warm selects4.

The modest difference here is only the modeled transpose-read saving. It does not
establish that extra RAM cannot substantially help other algorithms,fully resident
computation or CPU parallelism. Those alternatives need their own costs;the faster
32-worker resident endpoint is not a four-worker memory-only comparison. Native
word caches and other lifetimes remain unpriced by this model rather than borrowing
serialized rates. The [current-codec comparison97538](../experiments/streaming-native-cache-policy/report.md#verified-result97538)
confirms no partial-native win at equal RAM/coverage;full-native wins required60%
more cache RAM. Its warm-NFS small-domain times do not supply a local/full-size curve.
Native final flush now honors the selected codec and avoids per-call diagnostic
allocation;[bounded host result](../experiments/streaming-workspace-codec/report.md).
That result uses a different HPC CPU and prices only warm host flush service;
it supplies no new complete native-cache curve or change to the tables above. Existing exact runtime cases still take priority.

Use `--cache-policy off` to reproduce no-cache choices,or set
`--cache-gain-transfer`, `--cache-prepare-mib-per-second` and
`--cache-flush-mib-per-second` to declare another assumption. Assumption scenarios
never compete as implementation alternatives. Library defaults do not change.
[Method and runnable check](../experiments/streaming-local-config/report.md#ram-selection-stream-133),
[saved CPU/GPU selections](../experiments/streaming-local-config/readiness/ram/)
cover56 metadata selections,plus focused cost and existing tiny CPU output checks.
No numerical GPU job was needed because no encoder/cache kernel changed;existing
CPU/GPU cache correctness97172 is retained. Full s18 encoding remains unrun.

## Local transpose-only sensitivity without extra cache

The[reproducible phase replacement](../experiments/streaming-local-reads/sensitivity.py)
uses verified97103 read/layout/write rates at actual row spacing. It replaces only
historical transpose time;all nontranspose compute/setup/private I/O/output and
hypothetical transport costs remain fixed. No NFS cache curve or whole97101 ratio
is applied. Rectangular prefix shuffle uses an **unmeasured large-row proxy**.
These are not RAM-optimized local configurations,confidence intervals,bounds or
measured full encodings. Existing16–64-GiB NFS selections remain the main table.

| Field | CPU warm | CPU advised-read rate | GPU warm | GPU advised-read rate |
|---|---|---|---|---|
|s17 |14.13 hours |16.35 hours |5.74 hours |7.96 hours |
|s18 |59.77 hours |68.54 hours |24.40 hours |33.17 hours |

HPC reference compute stays4 CPU workers/one H200 for GPU;extra application cache
is disabled,not secretly priced with NFS response. Disk layouts stay compact
80/384 GiB at s17/s18,including34/144 GiB output. The gap motivates bounded read
concurrency before another full-cost model is offered as selector calibration.
[Exact ledger and limitations](../experiments/streaming-local-reads/report.md#existing-transpose-only-storage-sensitivity),
[raw scenario output](../experiments/streaming-local-reads/storage-sensitivity.json).


Concurrent-read probe **97113 passed**: [actual-stride1/4/16 timings](../experiments/streaming-local-reads/report.md#verified-result97113).
At s18,four readers reduce warm40-MiB reads32→9 ms;16 reduce advised reads425→71 ms.
[Explicit production transpose readers](../experiments/streaming-transpose-readers/report.md)
now admit extra host storage and retain serial defaults;paired CPU/GPU validation
is pending. No new full-encoding forecast gain is priced from these I/O ratios.


## Local generator with validated reader choices

[97172 passed](../experiments/streaming-transpose-readers/report.md#verified-result97172).
The[local generator](../experiments/streaming-local-config/report.md#reader-integration-completed-stream-131)
now admits serial/4/16 choices per backend. At32 GiB total RAM,no extra application
cache,with the same hypothetical transport and half-transfer of matched tile-read
gains,the offered policy comparison predicts:

| Field / local scenario | Predicted reader count | CPU complete cost | GPU-assisted complete cost |
|---|---|---|---|
|s17 / warm |4 |14.08 hours |5.69 hours |
|s17 / advised-read rate |16 |15.66 hours |7.27 hours |
|s18 / warm |4 |59.57 hours |24.20 hours |
|s18 / advised-read rate |16 |65.77 hours |30.40 hours |

These are **conditional phase-only replacements**,not measured local encodings or
best possible RAM policies. Nontranspose costs retain historical NFS anchors and
prefix row shuffle remains a serial large-row proxy. Extra reader reserve232/544 KiB
is included in the complete host plan. Disk stays80/384 GiB at s17/s18,including
34/144 GiB output. Local application-cache/consumer hardware curves remain unknown.
The main NFS table and earlier serial-only sensitivity remain separately labeled.
Explicit `--transpose-readers` and `--reader-gain-transfer` retain serial and uncertainty;
no library default change or new numerical benchmark was needed for this delivery.


The[combined streamed application entry](streaming-client.md#single-selection-and-encoding-entry-point)
now selects/reports under caller RAM,disk,CPU and GPU-device limits,creates a fresh
workspace and delegates to the existing encoder/upload contract. It changes no
measured runtime,model price or storage requirement. Focused orchestration tests
reuse existing numerical evidence;no new scaling measurement was needed.
