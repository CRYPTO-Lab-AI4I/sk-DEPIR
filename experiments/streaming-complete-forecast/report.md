# Complete streaming cost forecasts across host RAM

STREAM-101,December17,2026. **Direct field17 and repeated field18 evidence verified96878. Current refit and combined CPU/GPU selection are described below.**
[Runner](run.py), [projection assumptions](model.py), [arithmetic checks](test_model.py),
[shared planner/configuration replay](../../encoding/liftrs-shared/streaming_complete_forecast_test.go),
[active plan](../../docs/streaming-optimization.md#complete-client-models-and-modest-ram-budgets-stream-100).
This study executes planning and model arithmetic only,no numerical encoding,
GPU allocation,network transfer or scheduler inspection. Literal revision,commands,
input JSON seals and header-only artifact source are recorded with results.

## Evidence and comparisons

Four-worker complete anchors:CPU94713(s15),CPU94945(s17),GPU94839(s16 native/packed),
GPU94946(s17 compact/coalesced),GPU94900(s17 native/packed). All retain independent
verification/audit reports;use measured encoding coefficient/output clocks,not
nested callback sums. CPU s16 has no matching complete measurement;its reference
is projected from CPU s15. GPU compact s16 backcasts compact s17,including explicit
wide/narrow coefficient factor. GPU native s16/s17 and compact CPU/GPU s17 are
measured zero-cache-path anchors. s18 is entirely projected from s17.

Historical forecast-02 coupled coefficient responses came from verified95592 and95609 s10 profiles,
not independent FFT clocks. Serialized curve uses zero/one-third/full coverage
from95592. Native curve joins95592 zero-cache to95609 native coverage points;
this cross-job join is explicitly a hypothesis. Setup/output are outside these
coefficient clocks. Fraction of elements cached,not absolute cache bytes,transfers
to the target native/serialized extent. Recorded partial regressions stay in the
curve;no forced monotonic speedup. Dimensions,field width,GPU block scheduling,
implementation and storage state differ from target anchors. These ratios are
not measured large-RAM speedups or confidence bounds.

Reference coefficient/output scaling is4^(target_s-source_s)*target_s/source_s;
coefficient cost additionally changes by2 across the s16/s17 slot-width boundary.
This is a crude N-log-N/width hypothesis,not a fitted field-arithmetic law.
Backend setup/input admission are held at their measured reference. Reusable
preprocessing and full local-code checksum/publication are excluded;fresh range
fetch/verification,upload and commit are modeled separately. The coefficient
reference retains unseparated warm source-read service,so additive transport can
slightly overcount that old local service;it is not a disjoint measured clock
partition. Fields/packing,locality and OS cache remain uncertainty sources.

## Exact resource plans versus predicted latency

Plan s16–s18 ×CPU compact/GPU compact/GPU native ×16/24/32/48/64 GiB. Headroom
scenarios10/20/30% with2-GiB minimum;transport buffer reserve256 MiB. Both source
readers use4-MiB verified chunks;shared rangeShape accounts for cache/digest RAM.
The Go test constructs metadata-only reader ledgers,no hashes/domain buffers.
These stubs never reach an encoder. s18 reads only its canonical header and file
extent from the verified85695 artifact;whole-file integrity is not rescanned.

Use the existing complete resource planner and bounded candidate family/ranker,
not a duplicate allocation formula. Hold measured tile/fusion/vector/output
settings fixed for cost coverage;changed schedules remain unknown. Compact
families compare no explicit cache,persistent serialized and persistent native
cache. Native-file GPU family retains its zero-cache reference because no matching
coupled memory response is calibrated. CPU native-file costs remain unknown and
are not filled from GPU timings. RAM and VRAM are separate;fixed four workers,
one H200 for GPU,512-MiB owned cap/context extra. Host budgets are planning
allowances,not proof that old warm HPC storage performance fits little physical
RAM or a laptop. Private work/output extents come from the selected exact plan.

Complete scenario =setup + coefficient reference*projected response + output
reference +cold planned verified-source traffic and output service. Assumed100
MiB/s input/output service,5-ms synchronous fetch overhead,50-ms commit,no overlap.
These network parameters are hypothetical and configurable in code,not bandwidth
measurements. Retain no-response and half-response scenarios as sensitivity to
cache extrapolation. They are alternative assumptions,not statistical intervals
or conservative bounds for a colder/slower client. Complete timing excludes
source construction/manifest generation and queue/profile shutdown.

Historical GPU s16→s17 and CPU s15→s17 reference predictions are checked against
saved complete encodings,with schedule/revision/field differences labeled. Do not
count an exact anchor matching itself as independent validation. No target RAM
speedup is validated merely because projection math or admission succeeds.

## Selection policy and reproduction

```sh
python3 -B -m unittest discover -s experiments/streaming-complete-forecast -p test_model.py
python3 -B experiments/streaming-complete-forecast/run.py forecast-01 --allow-projection-configs
```

`--allow-projection-configs` explicitly exports hypothesis-based client JSON for
primary20% headroom scenarios;it never runs them. Ordinary API/CLI defaults remain
unchanged. Exported models name their environment `projected-HPC-four-workers-warmNFS`
and state all assumptions/provenance/uncertainty. The shared public client loads
and reranks each exported model to verify identical admission and estimated winner.
Do not treat these as measured calibration or automatically deploy a nominal
winner when uncertain alternatives overlap;retain the known fitting path.

HPC development CPU,two Go workers,CUDA-free Go1.27.3. Evidence checks have20-s
cutoffs;Go suite20-s test/25-s command cutoffs. Metadata-only study expected under
30 seconds with warm compiler cache;no expensive discovery/encoding is started.
Original95592/95609 source/library/payload/profile seals reverified. Input/output
JSONs,models,summary and check logs retained under runs/forecast-01/. All existing
profiles/preprocessing remain intact;arithmetic replay needs no new numerical CPU
profile (documented exception). No resource budget or runtime/default changes.

Next:identify material changes in admission/winner across24–64 GiB. If only a
cross-field/coupled-response assumption determines the winner,prepare a bounded
paired CPU/GPU component measurement for that assumption. Do not launch full
encoding at every RAM point. Keep unranked schedules,uncalibrated CPU native-file
costs,source cache state and consumer hardware limitations visible.


## Static s18 schedule discovery

Initial forecast-01 failed metadata admission before any numerical work:the s17
prefix/full fused levels7/6 require blocks larger than64-MiB tiles at s18.
[Original preflight](runs/forecast-01/results.json), [log](runs/forecast-01/tests.log).
Preserve the partial export as incomplete evidence. The revised forecaster asks
the shared validator to reduce fused levels while retaining64-MiB tiles;s18 needs
6/5. This target tuning is explicitly projected,not an unchanged measured recipe.
CPU/GPU metadata regressions prove fit and stable adjustment,and reject unrelated
bad options. No production encoder/default or physical allocation changes.
Use fresh forecast-02 for the complete grid;initial Python scalar syntax and
omitted-zero-field summary accesses were also corrected in bounded local checks.


## Complete grid result

[Summary table](runs/forecast-02/summary.md), [full resource/stage records](runs/forecast-02/grid.json),
[evidence/command/scaling checks](runs/forecast-02/results.json), [model inputs](runs/forecast-02/input.json),
[test log](runs/forecast-02/tests.log). Source1b4ff851.135 scenarios cover the
primary grid and10/20/30% headroom;45 explicitly projected JSON configurations
loaded and reranked identically through the public client. This validates model
serialization/admission,not target-RAM speedups. No numerical encoding was run.
Coupled source/profile/library/payload seals95592/95609 reverified. All target
resource/traffic ledgers come from existing Go planners. CPU-only uses no CUDA.

With20% headroom(min2 GiB),256 MiB transport reserve and fixed measured tile/output
settings,the16/24/32/48/64-GiB allowances leave about11/18/24/37/50 GiB for application
pipeline cache. s16 full native16-GiB coverage fits24 GiB;s17/s18 remain partial
through64 GiB. CPU native-file costs and changed tile/vector schedules remain
unknown. Current byte-record plans give20 GiB work at s16 for both field formats,
80/128 GiB compact/native at s17,and384/512 GiB at s18. Older32-GiB s16 disk models
used different record layouts;do not transfer them to these recipes.

### Conditional s18 complete-time scenarios

All figures below are **hypotheses including assumed transport**,not measured
s18 runtime or new validated ETAs. Four workers,one H200 for GPU. The no-response
scenario is89.74 hours CPU/32.01 hours GPU compact at every allowance;native-file
GPU baseline28.02 hours,with512 GiB private work. Compact work384 GiB. Hypothetical
transport contributes about2.35 hours,so do not compare these complete times to
older encoding-only87.4/26–30-hour figures without correcting boundaries.

| Total RAM | Planned application cache | CPU compact nominal | GPU compact nominal | GPU native-file reference scenario |
|---|---|---|---|---|
|16 GiB |11.27 GiB |87.76 hours |30.75 hours |28.02 hours |
|24 GiB |17.67 GiB |86.64 hours |30.03 hours |28.02 hours |
|32 GiB |24.07 GiB |85.51 hours |29.31 hours |28.02 hours |
|48 GiB |36.87 GiB |83.27 hours |27.88 hours |28.02 hours |
|64 GiB |49.67 GiB |81.02 hours |26.44 hours |28.02 hours |

Half-response scenarios lie halfway between nominal/no-response;headroom variants
change admitted cache. These are assumption sensitivities,not confidence intervals.
No automatic native-cache recommendation follows:s18 native versus serialized
partial response and compact GPU versus native-file ordering depend on the s10
transfer hypothesis. s16 full-coverage scenarios are especially optimistic:
~1.16-hour CPU/~0.32-hour compact GPU complete model at24 GiB+,compared with
~3.93/~1.01-hour no-response scenarios. They need field-width/coupling evidence.
The real GPU native s16 encoding was0.866 hours before hypothetical transport.

### Independent consistency limits and next decision

Historical NlogN/width scaling GPU native s16→s17 predicts23,324.85 seconds versus
21,815.00 measured(+6.92%);CPU s15→s17 predicts114,041.07 versus74,281.29(+53.53%).
These are cross-schedule/revision/field checks,not controlled RAM validation.
The CPU discrepancy rules out treating the scaling law as accurate generally;
CPU s16 is a weak historical projection. s18 instead uses same-width s17 anchors
but changes fused settings for admission,and still lacks independent size validation.
No anchor matching itself is counted as a held-out test. Existing small complete
client95580 residuals and transform95052/96202 residuals retain their own scopes.

A [bounded wide coupled profile](../streaming-coupled-cache/report.md) is now the
next decision-changing measurement:real s16/s18 fields,low cache fractions matching
24–64-GiB s18 and full s16 coverage,on both backends. It can falsify the normalized
s10 response without launching a full encoding. Its synthetic sparse-generator
scope and remaining geometry/storage uncertainty stay explicit. Retain the known
fitting path unless stronger evidence supports changing it. Ordinary defaults and
measured full-size scaling rows remain unchanged.


## Measured-width response update (STREAM-102)

[96875 verified](../streaming-coupled-cache/report.md#verified-result96875) changes
the response assumptions. The runner now defaults to those measured s16/s18
synthetic coupled fractions;`--curve-source s10` explicitly reproduces the older
hypothesis with current code. Literal old outputs/source remain preserved.
Nonmonotonic response and native slowdowns are retained,not smoothed away.
Field17 temporarily uses field18's identical8-byte native/5-byte stored layout
as an explicit field proxy;every row/config records source field and provenance.
Geometry,generator distribution,tile schedule,storage and complete-stage scaling
remain projections. No full-size speedup or deployment calibration is created by
using measured-width component ratios.

Generate a fresh forecast-03 with the same135 scenarios/45 opt-in configs. Do not
silently update forecast-02 or treat its optimistic s16 full-cache predictions as
current recommendations. Tiny CPU partial gains need conservative interpretation;
field17 mid-coverage/prefix-boundary behavior is still a decision-changing gap.


### Updated forecast-03 result

[Current summary](runs/forecast-03/summary.md), [grid](runs/forecast-03/grid.json),
[input curves/provenance](runs/forecast-03/input.json), [results](runs/forecast-03/results.json),
[tests](runs/forecast-03/tests.log). Source21283f85.135 scenarios and45 opt-in configs
again pass admission/load/rerank. Source96875 evidence reverified first. Each row
records response source field;field17 explicitly proxies18. Default study source
is wide;--curve-source s10 retains the old hypothesis as a reproducible option.

Current s18 complete CPU nominal89.72/89.68/89.65/88.10/84.15 hours for16/24/32/48/
64 GiB;GPU compact28.82/28.77/28.73/27.82/25.62 hours. Native-file reference28.02
hours and512-GiB work;compact384 GiB work. All include the same hypothetical
transport and remain projections,not new validated ETAs. Serialized RAM cache now
wins nominally. CPU24–32-GiB effects are tiny,not a reason to spend RAM or promote
a mode. s16 full native cache now predicts3.48-hour CPU/0.71-hour GPU rather than
old1.16/0.32,exposing the optimism of unqualified s10 response transfer.

The new measurements resolve one assumption but leave field17/geometry/order
uncertainty. Its modest-server budgets cover14–62% serialized or9–39% native
workspace;source18 curve only samples up to16% before its full endpoint. A
half-workspace prefix-view boundary may matter. The [next bounded probe](../streaming-coupled-s17/report.md)
measures field17/boundary fractions directly and repeats selected field18 modes in
opposite orders. Do not take new single-sample curves as universal speedup or a
new full benchmark requirement. No source/kernel/default change is inferred.

## Direct-field and combined-selection update (STREAM-103)

[96878 evidence](../streaming-coupled-s17/report.md#verified-result96878) supplies
field17 curves directly and two opposite-order field18 repeats. Import all96875
and96878 observations,normalize each by its run/repeat's uncached baseline,and
average ratios per field/backend/format/coverage. Keep the individual ratios and
observed ranges in response-evidence.json. This is neither a statistical bound
nor a monotonic fit. In particular,the earlier small field18 GPU gain did not
repeat. All geometry/storage/generator extrapolation limitations remain.

The payload-free runner now accepts --ram-gib for total16–128-GiB planning
allowances and --disk-gib for a private-workspace cap in combined selection.
No job allocation changes. Defaults retain16/24/32/48/64 GiB. Unknown hardware,
worker counts,schedules and native-file CPU costs remain excluded rather than
filled with another backend's timing. --curve-source wide/s10 reproduces older
response policies;default verified uses the direct/repeated evidence.

With --allow-projection-configs,the runner also exports two public-client
configurations per s/RAM point:CPU-only and GPU-available. The latter compares
CPU compact,GPU compact and GPU native-file through the existing common ranker,
explicit available variants,exact resource ledger and runtime-case keys. A disk
cap can exclude native-file;it never silently changes field layout. Source/sink
adapters stay generic. Strict JSON load/rerank checks each exported selection;
CPU-only asserts no CUDA choice and disk limits are checked. Ordinary builds
need neither CUDA nor native code for this planning replay. These are explicit
projection opt-ins,not library defaults or a claim of universal fastest hardware.

```sh
python3 -B -m unittest discover -s experiments/streaming-complete-forecast -p test_model.py
python3 -B experiments/streaming-complete-forecast/run.py forecast-05 --allow-projection-configs
python3 -B experiments/streaming-complete-forecast/run.py selection-40 --ram-gib 40 --disk-gib 384 --allow-projection-configs
```

[selection-40](runs/selection-40/results.json) passed27 rows,9 per-family configs
and6 combined configs. This is an off-grid RAM/disk admission check,not a timing
measurement. All sources,working-tree source hashes,commands and limitations are
recorded. forecast-04 is retained as a development replay before source-hash
instrumentation;it used the STREAM-103 working tree based on9934754d,so its base
revision alone does not identify the modified model. The final frozen-source
forecast-05 supersedes it. No useful cache/profile was removed.


[forecast-05](runs/forecast-05/results.json),frozen source dde05dc3,passed135
scenarios,45 per-family configurations and30 combined configuration replays.
[Summary](runs/forecast-05/summary.md),[combined choices](runs/forecast-05/selection.json),
[normalized samples/ranges](runs/forecast-05/response-evidence.json).
No numerical computation,CUDA initialization or network service was run.
The forecast table is maintained in [the visible RAM reference](../../docs/encoding-budget-forecasts.md).
Small nonmonotonic RAM results reflect noisy curves/bounded candidate enumeration;
retaining an earlier fitting configuration remains allowed. No cache monotonicity
or physicalRAM guarantee is inferred. Broader useful coverage remains a model
extension task,not an excuse to fill unknown modes with another backend's costs.


## Runtime arithmetic update (STREAM-109)

[96891 verified callbacks](../streaming-runtime-arithmetic/report.md#verified-result96891)
add explicit CPU portable/clmul variants at s17/s18. No s16 or GPU gain is inferred.
The existing shared ranker, resource ledger and exact arithmetic option keys
select and export both fitting alternatives. These projections target the HPC
Xeon 6710E with PCLMUL; callers must check availability on other hardware. Library
defaults are unchanged and ordinary planning still requires no CUDA/native code.

`model.arithmetic_phase_evidence` sums field-matched callback times before taking
candidate/baseline ratios for rows and columns. Scale the corresponding complete
CPU17 phase clocks with the existing NlogN rule. Those clocks include I/O/packing,
so only an assumed native fraction can inherit the callback gain. Default
`--native-phase-share .5`; accept 0..1. No Taylor, pointwise, transpose, setup,
output or transport gain. Subtract the resulting absolute phase savings after
applying the portable cache response, capped by the remaining eligible phase
seconds. Cache/arithmetic independence is an explicit unvalidated hypothesis.
All rows retain zero/full arithmetic-share sensitivities, portable uncached
baseline, and unchanged sources. `--cpu-arithmetic portable` excludes fast
variants. Unknown modes remain excluded. This is not a calibrated uncertainty
interval or full FFT/database validation.

```sh
python3 -B -m unittest discover -s experiments/streaming-complete-forecast -p test_model.py
python3 -B experiments/streaming-complete-forecast/run.py forecast-06 --allow-projection-configs
```

[forecast-06 results](runs/forecast-06/results.json), [summary](runs/forecast-06/summary.md),
[grid including sensitivities](runs/forecast-06/grid.json),
[combined choices](runs/forecast-06/selection.json). 135 scenarios, 45 per-family
and 30 combined public configuration load/rerank checks passed. Source hashes
and working-tree changes identify this development replay precisely. Both
calculation and exported local-cost cases use one coefficient-cost helper;
regressions check unit conversion, field matching, phase exclusion and clamping.
Current CPU complete projections improve to 13.94–16.46 hours at s17 and
72.01–75.57 hours at s18 under the half-native-share assumption. GPU values are
unchanged. No numerical encoding, CUDA initialization or network service ran.
The [visible RAM reference](../../docs/encoding-budget-forecasts.md) is updated.

Next: a bounded paired coupled-operator/cache measurement to test the assumed
independence and aggregate phase response, on both backends. Full-size runs per
RAM point would not be justified by this model update.


### Coupled interaction verified (STREAM-111)

[96893 evidence](../streaming-coupled-arithmetic/report.md#verified-result96893)
passes both backends. CPU complete coefficient components improve14–17% with
and without representative cache. Absolute row+column savings differ only−0.9%
(s17) and+3.7% (s18) across those fractions. This supports subtracting arithmetic
phase savings after the portable cache response. It still does not determine the
full-size native phase share. Retain forecast06/half-share plus zero/full
sensitivities, rather than multiply complete CPU time by a bounded total ratio.
GPU's one large total improvement is transpose variation, not arithmetic benefit.

[Reproducible audit script](audit_arithmetic.py),
[checks/source seal](runs/arithmetic-audit-01/results.json),
[verification log](runs/arithmetic-audit-01/verification.log):

```sh
python3 -B experiments/streaming-complete-forecast/audit_arithmetic.py arithmetic-audit-01
python3 -B -m unittest discover -s experiments/streaming-complete-forecast -p test_model.py
```

Six model/audit tests pass, including absolute savings rather than a whole-stage
ratio. No new forecast grid/configuration duplication is needed because prices
are unchanged. The next measured optimization question is Taylor transfer layout,
with [metadata audit and CPU/GPU correctness](../streaming-taylor-transfer/report.md).


## Union phase selection (STREAM-114)

[96922](../streaming-union-client/report.md#verified-result96922) verifies explicit
client union snapshots on both backends with real byte I/O/cache/fsync. Taylor
improves consistently, while unrelated transpose variation makes two CPU totals
slightly slower. Import only Taylor response, pooling both cached/uncached samples
per matched field/backend before taking the ratio. Preserve individual phase and
complete-total observations in the input evidence. Native-file, s16 and portable
CPU-union complete prices remain unknown, not filled from another layout/policy.

Scale the corresponding measured complete s17 Taylor clock with the established
NlogN rule. Multiply its observed relative component gain by an explicit geometry
transfer fraction, default `--taylor-gain-transfer .5`; accept 0..1. This is a
scenario assumption, not fitted calibration or confidence. Real prefix/full
geometry differs from the synthetic component (including sparse source degrees,
per-ticket calls and source reuse), so do not simply transfer all of the small
component gain. Keep zero/full-transfer sensitivity and the best fitting packed
alternative in every row. Do not credit other phases or change resource ledgers.
Subtract arithmetic and Taylor savings from their disjoint eligible phases after
portable cache response, capped by remaining phase/total time. Cache/phase-gain
independence and future hardware/storage/network remain uncertain.

Add explicit union variants only for compact s17/s18 CPU/GPU, with the same clmul
host policy used by the paired evidence. No extra GPU arithmetic or canonical-tag
speedup is inferred. CPU/GPU native builders keep packed behavior by default.
Opt-in exported configurations retain portable, clmul-packed, union and supported
storage alternatives, exact per-mode cost keys and all resource headroom. Check
hardware availability before offering clmul on another architecture. At most 16
combined variants remain within the existing public config contract; no bound
or reader limit is widened. Ordinary model generation initializes no native/CUDA
backend. Mixed Prefix/Full union choices are usable but have no complete prices
in this model, and therefore are not offered as calibrated choices.

```sh
python3 -B -m unittest discover -s experiments/streaming-complete-forecast -p test_model.py
python3 -B experiments/streaming-complete-forecast/run.py forecast-08 --allow-projection-configs
python3 -B experiments/streaming-complete-forecast/run.py packed-control-01 --taylor-snapshot packed --ram-gib 24 --allow-projection-configs
```

[forecast-07 development replay](runs/forecast-07/results.json) passed 135 scenarios,
45 per-family and 30 combined strict public-client load/rerank checks. Its source
hashes identify the development tree; retain it as evidence, not the current
frozen-source reference. The maintained forecast08 will freeze the final helper/
source-verification changes. Seven Python tests check unit conversion, matched
field/backend evidence, exclusion of transpose/total gains and missing coverage.
Go tests check disjoint phase accounting, clipping and unmeasured mixed modes.
No numerical full-size work or new Slurm resource admission is needed.


### Frozen forecast08 and packed control

[forecast08 results](runs/forecast-08/results.json), [summary](runs/forecast-08/summary.md),
[full grid/sensitivities/alternatives](runs/forecast-08/grid.json),
[combined choices](runs/forecast-08/selection.json). Frozen source 8be346dd,
135 scenarios / 45 per-family configs / 30 combined public config replays passed.
At most16 combined variants and46 exact cost cases stay inside the unchanged
16/128 contract limits. No native/CUDA initialization or numerical encoding ran.

[Packed control](runs/packed-control-01/results.json) passed27 rows/9 per-family/
6 combined configs at24 GiB. [Control checker](check_controls.py) verifies all27
costs reproduce forecast06 within1e-8 seconds and checks public variant/case limits;
[source-sealed comparison](runs/packed-control-01/comparison.json).

```sh
python3 -B experiments/streaming-complete-forecast/check_controls.py
```

The [primary scaling table](../../docs/encoding-status.md#low-memory-streaming-client-target)
and [RAM reference](../../docs/encoding-budget-forecasts.md) now link current
qualified prices rather than only appending a later status message. Default
half-share/half-transfer s18 CPU69.94–73.50 hours / compact GPU24.61–27.86 hours at
16–64 GiB remain hypotheses, not full-size ETAs or confidence bounds. The known
fitting packed alternatives and native-file reference remain available.


## Explicit codec cohort extension (STREAM-117)

[Codec forecast study](../streaming-codec-forecast/report.md) extends the same
model with explicit `--field-codec go|native|native-decode` and
`--codec-gain-transfer` options. Only matched96926 residual union Taylor response
is priced, after union/cache assumptions, with96928 client integration evidence.
Separate cohorts retain the existing public configuration caps and Go controls;
ordinary default invocation remains Go. Source execution can use a frozen tree
separately from retained evidence. [97028 passed](../streaming-codec-forecast/report.md#verified-result97028) all
controls/source/configuration checks; the current RAM table includes conditional
codec prices. This is not a measured full-size speedup.


## Phase-informed composition (STREAM-121)

[New offline scenario study](../streaming-phase-forecast/report.md) adds explicit
`--cache-composition legacy|residual-native`, `--vector-layout scalar|native` and
`--layout-gain-transfer` options. Component-informed93% native share remains an
opt-in scenario,with legacy50% controls. Residual mode reserves modeled CPU
callbacks before applying cache response;layout credit comes only from97034's
matched64-MiB layout clocks after arithmetic,with callback floors and sensitivities.
No API default or numerical implementation changes. Different assumptions get
separate model environments. Full scenario/selection controls remain pending.
