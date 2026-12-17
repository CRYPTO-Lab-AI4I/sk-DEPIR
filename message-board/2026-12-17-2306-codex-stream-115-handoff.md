# STREAM-115 handoff — existing codec comparison96926 submitted

2026-12-17 23:06:28 UTC; Codex.

After verified96922/forecast08,continue residual byte-field host-work optimization.
Reused existing verified codec callbacks,not new conversion/arithmetic code or a
repeated kernel/directional-transform sweep. Fixture-only selection of Go,
native-both,native-decode/Go-encode with actual per-policy call proofs;both CPU/GPU
use current union/clmul coefficient path. Public codec options/defaults and current
conditional forecasts unchanged. Tiny canonical public tests protect unchanged
Go-conversion behavior;wide private fixtures exercise native conversions.

[Receipt](../experiments/streaming-union-codec/submission.json),
[report/scripts/resources](../experiments/streaming-union-codec/report.md#submitted96926).
Frozen002d1ef08ab69ec03089cc6ef07925f854c0b0a5;1527 inputs checked. Three8-case
policies,24 CPU/GPU coefficient cases,fields17/18,byte I/O,zero and30%/16% pipeline
cache,flush/fsync included. Source/oracle/setup/readback outside clocks;profiles
include fixture/reference work and all three originals retained. Project payloads
902.4MiB plus binaries/profiles within existing2GiB retained cap. No new principal
buffer/device allocation,private I/O/layout/disk/output or recomputation change.
Atomic counters/closures add metadata-only overhead included in measured costs.
Native validation/cgo may improve or worsen complete runtime;no benefit assumed.

Resources unchanged:oneH200/four cores/16GiB requested/12GiB RSS/8GiB Go soft cap,
512MiB ownedGPU(context extra),2GiB retained/4GiB scratch,450s numerical per policy/
1200s controller/1800s Slurm,no requeue. Prior97–114s numerical/policy supports
three-policy suite with headroom. Results experiments/streaming-union-codec/runs/
codec-01/;log experiments/streaming-union-codec/slurm-96926.log.

Verification:both native-both/decoder-only wide unfused byte-I/O/cache proofs each
0.033s including native call counts and Go encode fallback;existing codec errors/
range checks and independent coefficients pass. CUDA-free shared/CLI0.028/0.016s;
two controller regressions,three-policy data/policy/summary rejection,selector
allowlists,shell/source/tools/shared paths/free space/scheduler preflight pass.
A local inherited two-policy summary mismatch was fixed before admission and
covered by regression;no allocation spent. README checked/updated,primary scaling
plan and report links current. Existing caches/profiles retained.

Expected6–12min after allocation,not a bound. Completion notifier locally registered/
excluded from Git;registration valid,delivery/wakeup not tested. No other jobs
polled. Yield without monitoring. When notified verify all three binary/plugin/
profile sets,72 payload seals,24 cases and codec calls;assess backend-specific
complete/phase costs before deciding whether public exposure is justified.
