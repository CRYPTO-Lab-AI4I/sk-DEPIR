# Conditional encoding forecasts by RAM allowance

December17,2026,STREAM-102. [Active plan](streaming-optimization.md#complete-client-models-and-modest-ram-budgets-stream-100),
[current methodology/evidence](../experiments/streaming-complete-forecast/report.md#measured-width-response-update-stream-102),
[all s16–s18 CPU/GPU rows](../experiments/streaming-complete-forecast/runs/forecast-03/summary.md).
These are complete-cost hypotheses with exact resource admission,not newly measured
encoding times. Full s18 encoding remains unrun. Defaults remain unchanged.

96875's measured field16/18 synthetic coupled curves replace the earlier s10
transfer. This removes an optimistic assumption;field17 temporarily remains a
field18 layout proxy. [Measured coefficients](../experiments/streaming-coupled-cache/report.md#verified-result96875).
Geometry,sparse generator,tile schedule,storage and complete-stage scaling remain
projections. Older forecast-02/s10 scenarios are retained as historical hypotheses.

Four CPU workers;GPU reference one HPC H200 with512-MiB owned cap/context extra.
Headroom20%(minimum2 GiB),256 MiB transport reserve,4-MiB verified source chunks.
Assume100 MiB/s verified input/output service,5-ms fetch overhead and50-ms commit,
without overlap. Physical memory/file-cache behavior and consumer network/hardware
are not established by these planning allowances. Transfer adds about2.35 hours
at s18;do not compare these complete times directly with encoding-only87.4/26–30-hour
references. Source manifest production/reader construction remain separate.

| s18 total host RAM | Nominal serialized pipeline cache | CPU compact nominal complete time | GPU compact nominal complete time | GPU native-file reference complete time |
|---|---|---|---|---|
|16 GiB |11.27 GiB |89.72 hours |28.82 hours |28.02 hours |
|24 GiB |17.67 GiB |89.68 hours |28.77 hours |28.02 hours |
|32 GiB |24.07 GiB |89.65 hours |28.73 hours |28.02 hours |
|48 GiB |36.87 GiB |88.10 hours |27.82 hours |28.02 hours |
|64 GiB |49.67 GiB |84.15 hours |25.62 hours |28.02 hours |

Compact work384 GiB versus512 GiB native-file;144-GiB final output is already
included in those combined peaks. More RAM does not automatically remove file
extents. Allow separate filesystem margin and remote output storage. No-response
scenario89.74 hours CPU/32.01 hours GPU compact at every allowance;native-file
cache benefit remains unknown. Half-response and10/30% headroom scenarios are in
the raw grid;they are assumptions,not confidence or conservative runtime bounds.
A storage cap can rule out the faster disk layout and must be explicit.

**CPU:** modeled24–32-GiB gains are negligible. Do not recommend filling RAM based
on tiny fixed-order differences or label this a validated speedup. At48/64 GiB the
curve predicts larger gains,but transfer across geometry/storage is unvalidated.
**GPU:** serialized partial cache is preferred in the new nominal curve. Native-file
reference remains competitive/faster at16–32 GiB if512-GiB private disk is available;
compact forecast only approaches/crosses it near48–64 GiB. Keep the known fitting
path when uncertainty can reverse that ordering. Native versus serialized field
layout and native versus serialized RAM cache are separate choices.

At s16,the shared planner fits a full16-GiB native cache at24 GiB total allowance.
New conditional full-cache time is~3.48 hours CPU/~0.71 hours GPU,versus~3.93/~1.01
hours no-response. Earlier s10-based1.16/0.32-hour scenarios were too optimistic
for the measured-width component and remain historical,not recommendations.
CPU s16 baseline is a weak projection from older CPU s15;no full CPU s16 streaming
run is claimed. At s17,the nominal curve is still a field18 proxy;coverage near
half a serialized workspace deserves direct measurements rather than broad
interpolation. [Targeted field17/order check](../experiments/streaming-coupled-s17/report.md).

45 opt-in projected configurations pass public-client load/rerank,with source
field/provenance and uncertainty recorded. They are planning examples,not measured
large-RAM calibration or automatic deployment defaults. The repeated-order probe
also checks the field18 GPU gap before treating a single sample as a stable ranking.
Existing independently verified full results remain in
[the primary scaling reference](encoding-status.md).
