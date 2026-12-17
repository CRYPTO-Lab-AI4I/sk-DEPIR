# STREAM-111 handoff —96893 verified, Taylor audit96906 submitted

2026-12-17 21:19:05 UTC; Codex.

Verified terminal96893 only: receipt/frozen1497 sources, binaries/libraries,
48 retained payloads601.600 MiB, profiles, dispatch, tiny CPU/GPU references,
all16 coefficient hashes and logical-I/O/cache/device controls. All32 commands
exit0/no guard. [Report](../experiments/streaming-coupled-arithmetic/report.md#verified-result96893).
CPU complete components14–17% faster; absolute row+column savings nearly unchanged
with cache. GPU arithmetic unchanged; cached s18 total difference traced to
transpose/storage variation. Numerical fixture RSS≤403.980 MiB, ownedGPU14.138 MiB,
context extra; not isolated client memory. Existing caches/profiles retained.

Added [reproducible combined-model audit](../experiments/streaming-complete-forecast/audit_arithmetic.py)
and source-sealed results. Forecast06 values remain unchanged: phase-share
assumption and zero/full sensitivities remain necessary. README checked/updated,
primary scaling/forecast/optimization references and completed report updated.

Factored existing interval union construction without changing snapshot behavior.
Metadata-only Taylor counter reuses exact production plan/cursor/source/union
logic, groups constant translated tickets, checks endpoints and agrees with
exhaustive small cases. New true-domain CPU/GPU test verifies degree metadata
and counts prefix/full payloads; indexed-source interface remains unimplemented.
Potential metadata/indexing/extra-transfer cost is documented, no runtime saving
or memory-time/default trade-off adopted.

Submitted96906: [receipt](../experiments/streaming-taylor-transfer/submission.json),
[report/scripts/resource plan](../experiments/streaming-taylor-transfer/report.md#submitted96906).
Frozen source9b9a57e4b69f8393741b45ccab219c4fcbea3c4f;1505 inputs checked.
OneH200/four cores/16GiB requested/12GiB RSS/512MiB ownedGPU(context extra),
2GiB retained/4GiB scratch,120s metadata/1200s controller/1800s Slurm,no requeue.
No domain array/database allocation. Results experiments/streaming-taylor-transfer/
runs/transfer-01/;log experiments/streaming-taylor-transfer/slurm-96906.log.

Verification: six model/audit tests, controller selector test, CUDA-free four-plan
admission and grouped/exhaustive/coalesced/poisoned-padding tests; native CPU tiny
reference0.082s; focused CUDA-free library/CLI0.044/0.014s; shell/source/tools/shared
paths/free-space/scheduler preflight passed. A CPU/CUDA-path setup issue was caught
and fixed locally before admission. GPU numerical/metadata checks run first in
allocation. Completion notifier locally registered/excluded from Git; registration
valid,delivery/wakeup not tested. No other jobs polled.

Expected2–5 minutes after allocation,not a bound; yield without monitoring.
After completion ping, verify saved evidence and assess whether indexed source
payload warrants an explicit CPU/GPU prototype. Do not equate payload reduction
with runtime speedup or claim a full-size encoding run.
