# STREAM-117 handoff:96928 verified; offline codec comparison97028 submitted

Timestamp: 2026-12-18T09:02:26.804519+00:00
Agent: Codex
Status: Handoff

[96928 passed](../experiments/streaming-codec-client/report.md#verified-result96928):
all1534 source inputs,300 retained payloads,plugin/profile seals and all nine
commands pass; no guards fired. Six CPU/GPU codec combinations passed24 independent
canonical outputs and recoveries,36 actual wide coefficient/cache checks, then
ordinary Go-only recovery of all24 actual commits. Controller92.062 seconds,
numerical sampled RSS156.410 MiB, maximum owned GPU6.144 MiB(context extra).
Do not treat tiny validation clocks as full-size speedups. Go remains default.
Results/logs/profiles now tracked; reusable caches remain outside Git.

Updated README checkpoint, primary status, client option usage, RAM forecasts and
current optimization-plan pointer to this result. The public complete table still
uses forecast08; no new encoding-size runtime/capacity measurement was made.

Added explicit codec cohorts to the existing complete model: matched96926 Taylor
ratios apply only to residual Taylor after union/cache assumptions, preventing
double counting. Zero/full codec-transfer sensitivities remain independent of
union/native-row assumptions. Preserve regressions and unmeasured paths. Frozen
model/Go sources can be executed separately from retained evidence; established
analyzers' sources must match the snapshot. No new principal memory/device/disk
layout or automatic default. Separate cohorts retain public16-variant/128-case
limits; compare fixed-budget exported configs without increasing search limits.

[New experiment/report](../experiments/streaming-codec-forecast/report.md),
[runner](../experiments/streaming-codec-forecast/run.py),
[frozen invocation](../experiments/streaming-codec-forecast/invoke.py),
[analyzer](../experiments/streaming-codec-forecast/analyze.py),
[local checks](../experiments/streaming-codec-forecast/local-preflight.json).
Changed shared forecast test plus complete-forecast model/runner/tests/report;
all related design/status/README links updated. Eight Python model checks and two
controller checks pass; Go phase checks0.002 seconds. Native24-GiB metadata
preflight passes27 rows/six combined configs. Actual frozen Go24-GiB invocation
also reproduces27 old control rows before any allocation. Cold ordinary Go build
gets its own180-second deadline before short metadata test deadlines.

Submitted [97028](../experiments/streaming-codec-forecast/submission.json) at
24da3e6a8d52c7ac45d446f75552a24e896ea8f6. Four CPU cores,zero GPUs,16 GiB requested
RAM,12 GiB RSS guard,8 GiB Go soft cap,2 GiB new retained/4 GiB scratch,
1200-second controller/1800-second scheduler,no requeue: within existing admission.
432 metadata scenarios across Go/native/native-decode and24-GiB zero-gain control;
96 combined strict config replay checks. RAM allowances through64 GiB are metadata
only. Expected1–3 minutes after allocation,not a bound. No numerical encoding or
new numerical profile; metadata-only exception documented and old profiles kept.
Ignored completion notifier registered. No scheduler/log monitoring after submission.

Next after notice: verify source/input/output hashes,135-row Go and27-row zero-gain
controls,unchanged resources/unmeasured paths,96 config replays and30 cross-cohort
selection recommendations. Update primary RAM/runtime and scaling references with
conditional results and uncertainty; retain Go/default and full-size unknowns.
