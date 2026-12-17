# Conditional encoding forecasts by RAM allowance

December17,2026,STREAM-103. [Active plan](streaming-optimization.md#complete-client-models-and-modest-ram-budgets-stream-100),
[methodology/evidence](../experiments/streaming-complete-forecast/report.md#direct-field-and-combined-selection-update-stream-103),
[all s16–s18 CPU/GPU rows](../experiments/streaming-complete-forecast/runs/forecast-05/summary.md),
[combined choices](../experiments/streaming-complete-forecast/runs/forecast-05/selection.json).
These are complete-cost hypotheses with exact resource admission,not newly measured
encoding times. Full s18 encoding remains unrun. Defaults remain unchanged.

Verified96875/96878 synthetic coupled measurements now cover fields16/17/18.
The s17 field proxy is removed. Field18 combines all three observations where
available,normalizing each against its own run/repeat baseline;individual ratios
and ranges are [retained](../experiments/streaming-complete-forecast/runs/forecast-05/response-evidence.json).
The earlier12% GPU gain at3% serialized coverage did not repeat:the two new
observations show near-zero gain. Do not select fastest samples or call their
spread a confidence bound. Geometry,sparse generator,tile schedule,storage and
complete-stage scaling remain projections. Historical forecasts02–04 are retained.

Four CPU workers;GPU reference one HPC H200 with512-MiB owned cap/context extra.
Headroom20%(minimum2 GiB),256 MiB transport reserve,4-MiB verified source chunks.
Assume100 MiB/s verified input/output service,5-ms fetch overhead and50-ms commit,
without overlap. Physical memory/file-cache behavior and consumer network/hardware
are not established by these planning allowances. Transfer adds about2.35 hours
at s18;do not compare these complete times directly with encoding-only87.4/26–30-hour
references. Source manifest production/reader construction remain separate.

| Total host RAM allowance | s17 CPU compact | s17 GPU compact | s18 CPU compact | s18 GPU compact | s18 GPU native-file reference |
|---|---|---|---|---|---|
|16 GiB |19.36 hours |6.59 hours |87.76 hours |30.82 hours |28.02 hours |
|24 GiB |18.16 hours |5.96 hours |87.78 hours |30.15 hours |28.02 hours |
|32 GiB |17.92 hours |5.77 hours |87.83 hours |29.49 hours |28.02 hours |
|48 GiB |17.97 hours |4.98 hours |87.70 hours |28.36 hours |28.02 hours |
|64 GiB |16.83 hours |4.51 hours |84.27 hours |27.56 hours |28.02 hours |

**All times are projections.** Small reversals as RAM increases reflect noisy
response curves and a bounded candidate search,not a claim that extra RAM must
slow encoding. A client can retain a previously fitting configuration. Do not
spend RAM to pursue tiny model differences. s17 compact work80 GiB versus128 GiB
native-file;s18 compact384 GiB versus512 GiB native-file. Tight output34/144 GiB
respectively is already included in those combined peaks. More RAM does not
automatically remove file extents. Allow separate filesystem margin and remote
output storage. No-response s18 scenario89.74 hours CPU/32.01 hours GPU compact;
cache acceleration on native-file remains unknown. Half-response and10/30%
headroom scenarios remain assumptions,not conservative runtime bounds.

At s18,the serialized cache offered by the maximum fitting candidate is
11.27/17.67/24.07/36.87/49.67 GiB across the five RAM allowances;the CPU model
sometimes chooses a smaller offered cache. At s17,the maximum is
11.42/17.82/24.22/37.02/49.82 GiB. Most s17 equal-RAM comparisons favor serialized
cache;the CPU's smallest pair is close and slightly favors native. Cache format
and private-file format are independent settings.

**CPU:** modest partial-cache gains at s18 remain uncertain and small until the
64-GiB scenario;arithmetic/output must also improve for a substantially shorter
runtime. s17 curves support more useful partial-cache gains but are still smaller
synthetic component measurements,not full-size RAM benchmarks.
**GPU:** at s18 the native-file reference remains nominally faster through48 GiB
if512 GiB private disk is available. The projected compact path wins narrowly at
64 GiB while using384 GiB disk;the ordering remains uncertain. Preserve both.
A storage cap can rule out native-file and must be explicit.

At s16,the planner fits a full16-GiB native cache at24 GiB total allowance.
Conditional full-cache time is~3.48 hours CPU/~0.71 hours GPU,versus~3.93/~1.01
hours no-response. Earlier s10-based1.16/0.32-hour scenarios were too optimistic.
CPU s16 baseline is a weak projection from older CPU s15;no full CPU s16 streaming
run is claimed.

The offline tool accepts explicit16–128-GiB allowances and a private-disk cap.
45 per-family and30 combined CPU-only/GPU-available projected configurations
passed strict public-client JSON load/rerank in forecast-05;an additional40-GiB/
384-GiB-disk replay passed. These connect the hypotheses to automatic selection
among explicit available choices. They are opt-in planning examples,not measured
large-RAM calibration or automatic deployment defaults. Unknown worker counts,
hardware,schedules and CPU native-file costs stay excluded. Existing independently
verified full results remain in [the primary scaling reference](encoding-status.md).


[Arithmetic96880](../experiments/streaming-arithmetic/report.md#verified-result96880)
passed on CPU/GPU and reduced CPU multiplication-phase cost. Mixed complete
component timings do not justify multiplying the forecast table by a single
speedup. Optional scalar/wider-table builds are not included in the current
RAM model/defaults. Wider tables' principal host metadata is accounted separately
in [their study](../experiments/streaming-product-tables/report.md).

[Wider tables96882](../experiments/streaming-product-tables/report.md#verified-result96882)
also passed both backends,but mixed component totals and extra metadata/setup do
not justify changing these projections. The optional [carryless CPU path](../experiments/streaming-field-clmul/report.md)
passed96884 and reduced CPU coefficient time8–17% in the bounded component.
Actual full-size vector geometry remains the decision-changing gap;do not apply
a uniform component ratio to client totals. Existing forecasts/selection models
still use their original measured anchors and do not silently assume that gain.

[Actual vector geometry96887](../experiments/streaming-vector-geometry/report.md#verified-result96887)
passed with substantial CPU gains and unchanged GPU arithmetic. Runtime policy
integration now gives portable/clmul distinct option/cost keys;ordinary model
cases do not silently acquire a speedup. Pending integration checks,these tables
retain original anchors. Next refit CPU row/column/pointwise phase costs while
keeping private I/O,Taylor/output and transport boundaries explicit.
