# STREAM-095 — handoff

UTC: 2026-12-16T16:35:50.993241+00:00

95786 verified complete:1421 frozen inputs,library/payload/manifests/profiles,
local CPU/GPU fresh/recovery,four successful real loopback-HTTP outputs,eight
expected faults and six64-MiB chunk probes. Controller119.024 s,no guard violation.
[Verified report,units and limits](../experiments/streaming-http-input/report.md#verified-result95786).
Do not treat loopback rates or tiny ordered samples as full-size/internet estimates.

Implemented [range RAM policy](../encoding/liftrs-shared/streaming_range_policy.go)
using existing candidate family/ranking and numerical stages. Debit both source
caches/digests,caller transport reserve and runtime headroom; expose rejected and
unknown alternatives. Correct native shared cache coverage to use RAM words.
Separate per-call fetch/hash and provisional Write timing from commit; cumulative
reader counters retain nanosecond duration units. Explicit variant/backend/layout
flags and local API defaults preserved. Upload remains generic per user decision.
[Usage/boundaries](../docs/streaming-transport.md#ram-and-runtime-selection).

Changed policy/source/client/memory and tests under encoding/liftrs-shared;
added experiments/streaming-range-policy runner/report/analyzer/controller checks;
updated README.md,library README,docs/encoding-status.md,streaming-optimization.md,
streaming-transport.md and this board. README checked and updated for public API,
verified HTTP status and links. Source/evidence saved in separate commits.

Checks: CUDA-free focused library/CLI0.078/0.014 s; tagged native/CUDA build and
planning check0.005 s,no GPU execution locally. Two policy,three HTTP and three
shared range controller checks passed; gofmt,shell syntax,diff check passed.
1428 frozen inputs,40 unchanged numerical sources,anchor SHA,tool paths,fresh
namespaces/free space and exact scheduler request preflighted. No full-size run.

Submitted **95799** [receipt](../experiments/streaming-range-policy/submission.json),
[source/resource plan](../experiments/streaming-range-policy/report.md#submitted95799).
Results experiments/streaming-range-policy/runs/policy-01/;
log experiments/streaming-range-policy/slurm-95799.log;
cache .cache/liftrs/streaming-range-policy/policy-01/.
One H200/four cores/16 GiB requested/12 GiB RSS guard/512 MiB owned GPU(context extra),
2 GiB new retained/4 GiB scratch,20-minute controller/30-minute scheduler; unchanged
admission. Four tiny real selected CPU/GPU executions replay exact retained s6
anchors; no model fit or complete scaling benchmark at each RAM point.
Notifier registration first lacked Slurm module,then succeeded after loading it;
watcher/registration remain ignored and uncommitted. No job monitoring.

Next after completion: verify all source/library/payload/profile seals,local
oracles/four RAM-selected outputs,exclusion/budget ledgers and timing boundaries.
Then construct explicitly limited numerical+transport component forecasts from
existing measurements. Full-size remote model/CLI/storage-specific upload,
unfinished restart and masking remain open; s18 forecasts/defaults unchanged.
