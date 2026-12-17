# Conditional encoding forecasts by RAM allowance

December17,2026,STREAM-102. [Active plan](streaming-optimization.md#complete-client-models-and-modest-ram-budgets-stream-100),
[methodology and exact evidence](../experiments/streaming-complete-forecast/report.md#complete-grid-result),
[all s16–s18 CPU/GPU rows](../experiments/streaming-complete-forecast/runs/forecast-02/summary.md).
**Response update:**96875 passed and the measured-width curves are being imported.
The table below retains the earlier s10-transfer scenario until the new grid is
recorded;its optimistic native-cache choice is not a recommendation.
[Measured coefficients](../experiments/streaming-coupled-cache/report.md#verified-result96875).

These are complete-cost hypotheses with exact resource admission,not newly measured
encoding times. Full s18 encoding remains unrun. Automatic defaults stay unchanged.

Four CPU workers;GPU reference one HPC H200 with512-MiB owned cap/context extra.
Headroom20%(minimum2 GiB),256 MiB transport reserve,4-MiB verified source chunks.
Assume100 MiB/s verified input/output service,5-ms fetch overhead and50-ms commit,
without overlap. Physical memory/file-cache behavior and consumer network/hardware
are not established by these planning allowances. Read source/transport/uncertainty
ledgers in the full model before using an exported configuration.

| s18 total host RAM | Planned private pipeline cache | CPU compact nominal complete time | GPU compact nominal complete time | GPU native-file reference complete time |
|---|---|---|---|---|
|16 GiB |11.27 GiB |87.76 hours |30.75 hours |28.02 hours |
|24 GiB |17.67 GiB |86.64 hours |30.03 hours |28.02 hours |
|32 GiB |24.07 GiB |85.51 hours |29.31 hours |28.02 hours |
|48 GiB |36.87 GiB |83.27 hours |27.88 hours |28.02 hours |
|64 GiB |49.67 GiB |81.02 hours |26.44 hours |28.02 hours |

Compact private work384 GiB versus512 GiB native-file;144-GiB final output is
already included in those combined peaks. More RAM does not automatically remove
these file extents. Allow separate filesystem margin and remote output storage.
No cache-benefit assumption gives89.74 hours CPU/32.01 hours GPU compact,with the
same hypothetical transport;native-file cache benefit is unknown and left unset.
Half-response and10/30% headroom scenarios are retained in the raw grid. These
scenarios are not bounds. An additional storage cap may rule out the faster disk
layout;such a choice must be explicit.

The nominal cache response transfers coupled s10 behavior to target coverage and
field width;this is the main uncertain assumption. A normalized native cache is
currently the s18 nominal winner,but the underlying s10 partial-cache evidence
includes regressions. Independent FFT retention curves cannot settle pipeline
behavior. The GPU compact/native-file difference near48–64 GiB is small enough
that an incorrect response curve could reverse the winner. Keep the known fitting
path until evidence resolves that decision. [Targeted component measurement96875 submitted](../experiments/streaming-coupled-cache/report.md#submitted96875).

At s16,the exact planner crosses full16-GiB native coverage between16 and24 GiB
total RAM. That yields a much larger optimistic modeled gain;it is not a measured
speedup. At s17,the grid crosses native/serialized partial response choices around
48 GiB but cannot fully cache the128-GiB native or80-GiB serialized workspace.
The CPU s16 reference is itself a weak projection from older CPU s15;historical
cross-size checks show substantial schedule/field sensitivity. Do not interpret
any row as a universal RAM-only speedup or a validated job deadline.

45 client JSON configurations are exportable only through the study's explicit
`--allow-projection-configs` option. They carry a projected environment and
uncertainty,load through the existing public configuration API,and were replayed
without encoding. Uncalibrated schedules and CPU native-file latency remain
unknown. Existing independently verified local full results remain in
[the primary scaling reference](encoding-status.md).
