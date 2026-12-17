# STREAM-112 handoff —96906 verified, union-source CPU/GPU job96918 submitted

2026-12-17 22:28:12 UTC; Codex.

Verified96906 only:1505 frozen sources,source-plan/input seals,plugin,profile,
all8 commands exit0/no guard,CPU/GPU metadata and tiny numerical correctness.
Exact selected-schedule payload potential40.31%/40.42% at s17/s18,not encoding
speedup/disk capacity. [Report](../experiments/streaming-taylor-transfer/report.md#verified-result96906).
Controller86.262s,metadata2.547s,metadata RSS152.516MiB,ownedGPU≤134.138MiB,
context extra. No numerical domain payload existed to retain. Prior caches kept.

Implemented explicit native ApplyTaylorUnion32/64 and optional GPU TaylorUnion32/64.
Shared host geometry derives source maps from immutable degree metadata. CPU/GPU
reuse their existing Taylor recurrence; Go packed/union readers share physical
reads/interval validation. No duplicate arithmetic, new persistent device arrays,
full-domain allocation, private-disk/output change or production default change.
At most1KiB transient host map/1KiB kernel argument metadata (static assertions),
existing bounded buffers. Fewer copies/validation/uploads compete with indexing/
map costs; runtime unknown. Old GPU plugins retain packed operation and reject
explicit union if unsupported. CPU builds remain CUDA-free. Public APIs/examples,
README,scaling/forecast/client/backend docs updated and result locations visible.

Local validation: native CPU targets match portable reference and independent
scalar Go polynomial/field oracle,fields4/16/17/18 and partial/high coordinates;
malformed length/block/field rejection and read-only sources checked. New Go level
range prevents C ABI truncation;allocated negative regression included. Native
CPU0.143s;CUDA-free library/CLI0.044/0.014s;coalesced/poisoned-padding/grouped counts
and compact-source reconstruction/read-error/overflow cases pass. New optional CUDA
kernel/library and Go bindings compile. Controller selector test/shell syntax,
source/tools/shared paths/free space/scheduler preflight pass. GPU runtime checks
are explicitly pending. Profiling/references retained;no full-size timing claim.

Submitted96918: [receipt](../experiments/streaming-taylor-union/submission.json),
[report/scripts/resources](../experiments/streaming-taylor-union/report.md#submitted96918).
Frozen650f0fb4399225d59ad2df6c1f55d7d944cdabfa;1515 inputs checked. True prefix/full
s16/s17/s18 metadata,48 bounded cases/384 CPU/GPU calls,two opposite orders;
assembly+validation+transfer+update clocks exclude oracle/hash/private-file I/O.
Six small expected targets retained,source values regenerate deterministically.
OneH200/four cores/16GiB requested/12GiB RSS/512MiB ownedGPU(context extra),
2GiB retained/4GiB scratch,450s numerical/1200s controller/1800s Slurm,no requeue.
Results experiments/streaming-taylor-union/runs/union-01/;
log experiments/streaming-taylor-union/slurm-96918.log.

Expected2–6 minutes after allocation,not a bound. Completion notifier locally
registered/excluded from Git;registration valid,delivery/wakeup not tested.
No other jobs polled. Yield without monitoring. When notified verify all saved
evidence;compare prefix/full on both backends and integrate only beneficial
explicit variants. Existing full-size forecasts remain unchanged until supported.
