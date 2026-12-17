# STREAM-113 handoff —96918 verified, configurable union client96922 submitted

2026-12-17 22:40:53 UTC; Codex.

Verified96918 only:1515 frozen sources,plugin,profile,six expected references
11.165MiB,all8 controller commands exit0/no guard,48 cases/384 CPU/GPU calls.
Portable complete target hashes,scalar Go targets,source preservation and malformed
length/block/level/field rejection pass. [Results](../experiments/streaming-taylor-union/report.md#verified-result96918).
Prefix aggregates29.5–41.1% lower CPU/54.0–57.7% GPU; full aggregates also improve,
though one s16/full GPU case regresses16.5%. Small absolute profiled window clocks
exclude private I/O/decode and cannot price whole encoding. Controller90.096s,
numerical RSS234.250MiB,ownedGPU≤11.069MiB,context extra. Existing profiles kept.

Client now explicitly supports per-transform StreamingTileOptions.TaylorSnapshot
empty/packed versus union,plus CLI -taylor-snapshot. Union requires coalesced
reads;packed remains default. Shared file adapter/reader/scheduler/arithmetic,
explicit CPU/GPU callbacks,live-prefix/one-use state and early missing-callback
checks preserve semantics. Runtime/transform model keys keep representations
separate. Old packed calibrations are not reused for union. No domain/persistent
device array,extra transform/disk/output change;retain existing coalesced staging
allocation/admission,with1KiB transient map/kernel args in backend reserves.
Unknown complete runtime remains explicit,no default or forecast promotion.
README checked/updated,primary scaling/forecast/client/backend docs current.
[Usage](../docs/streaming-client.md#explicit-taylor-snapshot-selection).

Validation:tiny canonical CPU output for mixed Prefix/Full choices passes against
independent Go oracle. Wide fields17/18 forced-unfused coefficient cases exercise
5-byte private decoding and partial native/serialized cache,avoiding an all-fused
fixture blind spot. Source/padding and packed references remain independent.
Native/Go CUDA binding tests0.120s,CUDA-free shared/CLI0.045/0.014s;exact model keys,
CLI flags,same resource ledger,missing-callback nonmutation,one-use snapshots,
two controller regressions,shell/source/tools/shared paths/free space/scheduler
preflight pass. A local s17 plan test output buffer was resized before admission;
no allocation spent on that fixture failure. GPU validation runs at job start.

Submitted96922: [receipt](../experiments/streaming-union-client/submission.json),
[report/scripts/resources](../experiments/streaming-union-client/report.md#submitted96922).
Frozen7a5f1bc135e04d38a3af666eefdf7b20f3e2c471;1522 inputs checked. Matched clmul
owner policy in both ordinary builds,packed/union five-transform coefficient
operator,byte fields/private I/O,zero and30%/16% pipeline cache,both CPU/GPU,
16 cases,final flush/fsync included. Source/oracle/setup/readback outside clocks;
profiles include fixture/reference work. All prior caches/references retained.
OneH200/four cores/16GiB requested/12GiB RSS/512MiB ownedGPU(context extra),
2GiB retained/4GiB scratch,450s numerical per mode/1200s controller/1800s Slurm,
no requeue. Results experiments/streaming-union-client/runs/client-01/;
log experiments/streaming-union-client/slurm-96922.log.

Expected4–9 minutes after allocation,not a bound. Completion notifier locally
registered/excluded from Git;registration valid,delivery/wakeup not tested.
No other jobs polled. Yield without monitoring. When notified verify all saved
evidence;price only supported union configurations,distinguishing Taylor gains
from transpose/storage variation. Full-size forecasts/defaults remain unchanged.
