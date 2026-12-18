# Conditional encoding forecasts by RAM allowance

Phase-informed forecast replay **97080 is submitted**: [scope, controls and resource limits](../experiments/streaming-phase-forecast/report.md#submission97080).
It evaluates CPU-only and GPU-assisted scenarios using zero allocated GPUs;
current projection tables remain the verified legacy scenario until its checks pass.


December 18, 2026, STREAM-119. [Active plan](streaming-optimization.md#complete-client-models-and-modest-ram-budgets-stream-100),
[verified codec forecasts97028](../experiments/streaming-codec-forecast/report.md#verified-result97028),
[all s16–s18 phase comparisons](../experiments/streaming-codec-forecast/runs/cohorts-01/comparison.json),
[original cohort choices](../experiments/streaming-codec-forecast/runs/cohorts-01/codec-selection.json),
[current retained-configuration selections97030](../experiments/streaming-config-selection/runs/selection-01/forecast-selection.json).
These are complete-cost hypotheses with exact resource admission, **not measured
encoding times at these RAM budgets**. Full s18 encoding remains unrun. Library
defaults are unchanged; exported configurations are explicit projection opt-ins.
Measured complete runs remain in [the primary scaling reference](encoding-status.md).

The reference hardware is **HPC Xeon 6710E, four CPU workers**, with one **H200**
for GPU-assisted choices (512 MiB owned device cap, driver/context extra). No
consumer CPU/GPU prediction or other worker count is established. RAM is the total
planning allowance: 20% headroom (minimum 2 GiB), a 256 MiB transport reserve and
4 MiB verified source chunks are included. Actual RSS/file-cache behavior is not
proved by the principal-buffer ledger. Transport assumes effective 100 MiB/s input
and output, 5 ms per fetch and 50 ms commit, without overlap. At s18 it adds about
2.35 hours; these complete times differ from encoding-only measurements.

## Current scenarios

Compact s17/s18 uses explicit clmul CPU arithmetic and union Taylor snapshots in
the conditional nominal model, plus explicit native private-field conversion.
CPU s17/s18 and GPU s18 select decode+encode; GPU s17 selects decode-only.
The latter difference is small and not proof of a universal winner. GPU clmul refers to the same host policy used by
the evidence, **not a new device arithmetic speedup**. Native-file reference
retains its original packed policy. All entries below are projected hours.
The table uses97030's verified shared selection among known fitting configs,
retaining their earlier caps; raw97028 per-budget projections remain linked.
This changes which calibrated configuration is chosen,not the measured cache curve.

| Total host RAM allowance | s17 CPU compact | s17 GPU compact | s18 CPU compact | s18 GPU compact | s18 GPU native-file reference |
|---|---|---|---|---|---|
|16 GiB |15.86 hours |5.60 hours |72.59 hours |26.62 hours |28.02 hours |
|24 GiB |14.67 hours |5.01 hours |72.59 hours |25.99 hours |28.02 hours |
|32 GiB |14.44 hours |4.83 hours |72.59 hours |25.37 hours |28.02 hours |
|48 GiB |14.44 hours |4.09 hours |72.53 hours |24.31 hours |28.02 hours |
|64 GiB |13.36 hours |3.65 hours |69.14 hours |23.56 hours |28.02 hours |

Compact peak private work/output disk is **80 GiB at s17** and **384 GiB at s18**;
native-file is 128 GiB / 512 GiB. Tight encoded output (34 GiB / 144 GiB) is already
included in those combined peaks. More RAM does not automatically remove file
extents. Allow separate filesystem margin and remote output storage. Union reuses
the same staging admission/device cap/disk layout; no additional RAM saving is
priced. Its map/kernel metadata is at most 1 KiB within backend/runtime reserves.

Small reversals as RAM grows reflect noisy cache curves and a bounded search,
not a claim that extra RAM must slow encoding. Preserve a previously fitting
configuration instead of chasing tiny differences. The maximum offered serialized
cache at s18 is 11.27 / 17.67 / 24.07 / 36.87 / 49.67 GiB across the five allowances;
the CPU model sometimes chooses less. At s17 it is 11.42 / 17.82 / 24.22 / 37.02 /
49.82 GiB. Cache representation and private-file representation are separate.

## Evidence and uncertainty

Verified [96875/96878 cache curves](../experiments/streaming-coupled-s17/report.md#verified-result96878)
cover fields 16/17/18. Field18 retains all three observations, normalized against
each run/repeat baseline; [samples and ranges](../experiments/streaming-complete-forecast/runs/forecast-08/response-evidence.json)
are preserved. The earlier small GPU partial-cache gain did not repeat, so the
model does not select fastest samples or call their spread a confidence bound.

[96891](../experiments/streaming-runtime-arithmetic/report.md#verified-result96891)
measures CPU row/column callback gains at true s17/s18 vector lengths. They apply
to an **assumed 50% native share of complete row/column phase time**. The complete
phase also includes I/O/packing. [97032](../experiments/streaming-vector-phase/report.md#verified-result97032)
now measures93–94% callback share in warm actual-width reference batches;its
transfer to whole workloads/cache coverages remains conditional. The table still
uses50% until a separate component-informed scenario is composed. Existing
transpose, pointwise, setup, output and transport receive no arithmetic gain.
[96893](../experiments/streaming-coupled-arithmetic/report.md#verified-result96893)
supports additive row/column savings at representative cache fractions; it does
not determine full-size compute share.

[96922](../experiments/streaming-union-client/report.md#verified-result96922)
passes CPU/GPU coefficient, byte-I/O/cache, independent output and resource checks.
Taylor improves 15–17% CPU and 36–39% GPU, but two complete CPU components regress
slightly because transpose timing varies. Only the Taylor-phase response is used.
The model assumes **50% of that relative gain transfers to full-size geometry**;
this is an explicit scenario, not fitted calibration. Sparse degrees, ticket sizes,
source reuse, storage and cache interaction differ. No other phase receives a
union gain. Private I/O calls/bytes and output storage remain unchanged.

With CPU arithmetic fixed at the nominal assumption, **zero union gain** leaves
s18 CPU at 72.01–75.57 hours and GPU compact at 27.56–30.82 hours; **full Taylor-gain
transfer** gives 67.87–71.43 hours CPU / 21.65–24.91 hours GPU. The table uses the
middle scenario. Zero CPU arithmetic gain remains a separate sensitivity in the
grid. These are not confidence intervals or conservative runtime bounds. The
best fitting packed alternative and zero/full transfer values accompany every row.
No portable CPU-union, native-file union or s16 union complete cost is invented.

At low s18 RAM, compact-union and native-file nominal times are close; uncertain
phase transfer can reverse their ordering. Preserve both when disk permits.
A storage cap can exclude native-file explicitly. At larger modest-server RAM,
compact benefits more from partial caching, still with unmeasured complete-geometry
response. No full-size benchmark is required at every point to use these qualified
hypotheses; neither do they establish a universal fastest configuration.

## Configuration and reproduction

The tool accepts explicit 16–128 GiB RAM allowances and a private-disk cap. Current
coverage is HPC-specific; callers must check `StreamingCPUArithmeticAvailable("clmul")`
before offering clmul variants on another architecture, and provide only available
GPU variants. Ordinary planning initializes neither native code nor CUDA. CPU-only
selection excludes CUDA, GPU-available compares admitted CPU/GPU alternatives.
Unknown hardware, worker counts, schedules and layouts remain uncalibrated.

`--native-phase-share` and `--taylor-gain-transfer` expose the two assumptions.
`--taylor-snapshot packed` excludes union and reproduces the earlier arithmetic-only
policy; `--cpu-arithmetic portable` also excludes union prices measured under clmul.
`--allow-projection-configs` explicitly exports exact option/cost cases for the
public client. Per-transform `TaylorSnapshot` / CLI `-taylor-snapshot` retain both
implementation modes; [usage and limits](streaming-client.md#explicit-taylor-snapshot-selection).
API defaults remain packed. Generic input/output adapters are unchanged.

At s16, prior conditional full-cache forecasts remain about 3.48 hours CPU /
0.71 hours GPU at 24 GiB total RAM, with a 16 GiB native cache and 20 GiB work/output
disk. CPU s16 is a weak projection from an older CPU s15 anchor, not a measured
full CPU s16 streaming run. No union response is applied at that field.

Historical forecasts02–08 remain retained with source hashes and assumptions.
The current codec projections are the verified97028 cohorts. Their Go control
reproduces all135 forecast08 rows within1e-8 seconds; the27-row zero-codec control
also matches. This verifies model composition/configuration, not target runtimes.

## Codec evidence and retained controls

[96926](../experiments/streaming-union-codec/report.md#verified-result96926)
measures Go/native/native-decode on both backends. Native conversion improves
Taylor5–8% CPU /18–20% GPU; complete-policy rankings are mixed. The new forecasts
apply **50% of the matched Taylor-only codec gain to the phase remaining after
cache/union adjustments**, avoiding double counting. No other phase gains.
Separate `--codec-gain-transfer` zero/full scenarios retain the uncertainty;
these are not confidence bounds. Full-size codec benefit remains unmeasured.
[96928](../experiments/streaming-codec-client/report.md#verified-result96928)
passes all policies' CPU/GPU output, wide conversion, binding and ordinary recovery.
API defaults remain Go; codecs are explicit flags/configuration options.

With other assumptions fixed, zero codec gain retains s18 CPU69.94–73.50 hours /
GPU24.61–27.86 hours; full codec transfer gives CPU68.33–71.81 hours /
GPU22.51–25.37 hours. The main table uses half transfer. These are separate from
the union and row/column sensitivities above. Private disk and principal host/
device budgets are unchanged; no new memory saving is claimed.

The known Go-codec control is preserved for every RAM allowance:

| Total host RAM | s17 CPU compact, Go codec | s17 GPU compact, Go codec | s18 CPU compact, Go codec | s18 GPU compact, Go codec |
|---|---|---|---|---|
|16 GiB |16.00 hours |5.84 hours |73.43 hours |27.86 hours |
|24 GiB |14.80 hours |5.22 hours |73.46 hours |27.20 hours |
|32 GiB |14.56 hours |5.03 hours |73.50 hours |26.53 hours |
|48 GiB |14.61 hours |4.24 hours |73.37 hours |25.41 hours |
|64 GiB |13.48 hours |3.77 hours |69.94 hours |24.61 hours |

[97030 passed](../experiments/streaming-config-selection/report.md#verified-result97030)
the shared selector on all30 CPU-only/GPU-available target budgets and tiny actual
CPU/GPU streamed outputs. It retains the faster32-GiB s17 CPU configuration at
48 GiB and the16-GiB s18 CPU configuration at24/32 GiB. These are real admitted
configuration choices,not smoothed measurements. Raw per-budget97028 values and
all Go controls remain saved; API defaults and full encoding measurements stay unchanged.

Shared configuration-selection gate **97030 passed**:
[exact source/input/output/resource evidence](../experiments/streaming-config-selection/report.md#verified-result97030).
The current table uses its retained-configuration envelope. Next measure true-width
row/column file/layout/callback costs to check the unmeasured50% native-share assumption.


[Actual-width vector-phase evidence97032](../experiments/streaming-vector-phase/report.md#verified-result97032)
now verifies both backends. Next compare existing native layout at these shapes,
then compose a component-informed CPU scenario while retaining50% reference share,
cache/storage-transfer uncertainty and raw controls. No new full encoding is planned.

Actual-vector phase comparison **97032 passed**:
[CPU callback shares93–94%,GPU host-layout shares62–66%,and exact limitations](../experiments/streaming-vector-phase/report.md#verified-result97032).
These support the next conditional CPU scenario and actual-width layout comparison.
Current table values retain50% full-workload native share;no full-size runtime was measured.

Actual-width native-layout comparison **97034 passed**:
[64-MiB benefit,8-MiB regressions and full evidence](../experiments/streaming-vector-layout/report.md#verified-result97034).
Only matched64-MiB layout savings support the next conditional scenario;scalar
defaults and the current legacy complete-cost table remain unchanged until
[phase-informed forecast controls](../experiments/streaming-phase-forecast/report.md) pass.


The next [phase-informed scenario study](../experiments/streaming-phase-forecast/report.md)
retains this legacy table as a control. It reserves modeled CPU callback work
outside cache response and composes only64-MiB layout-only gains after arithmetic.
The93% component-informed share,half layout transfer and whole-workload/cache/
prefix uncertainty will be reported separately once metadata controls pass.
No new full encoding or automatic default change is implied.
