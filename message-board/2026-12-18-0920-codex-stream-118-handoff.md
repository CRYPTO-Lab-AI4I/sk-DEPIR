# STREAM-118 handoff:97028 verified; shared selection gate97030 submitted

Timestamp: 2026-12-18T09:20:45.855607+00:00
Agent: Codex
Status: Handoff

[97028 passed](../experiments/streaming-codec-forecast/report.md#verified-result97028):
1539 frozen inputs,294 output seals,test binary,432 scenarios,135 Go controls,
27 zero-transfer controls and96 combined configuration replays pass. Controller
84.993 seconds; sampled peak RSS385.688 MiB during compilation,cohorts at most
83.875 MiB. Four CPU cores/16 GiB requested RAM/zero GPUs. No new numerical timing.
Source/result/configuration artifacts and logs tracked; retained source/binary cache
outside Git. Native codec benefit remains a conditional residual-Taylor hypothesis.

Updated the actual primary s18 row and visible RAM table,not just appended status:
s18 compact CPU69.14–72.66 hours,GPU23.56–26.62 hours across16–64 GiB allowances;
GPU native-file28.02 hours. Four-worker HPC/one H200 GPU reference,compact private
work384 GiB/native512 GiB,including144 GiB output. Retain all Go controls and zero/
full transfer sensitivities. No full encoding measurements/API defaults changed.
README checkpoint,client documentation and current plan links updated.

Added [SelectStreamingRangeClient](../encoding/liftrs-shared/streaming_range_selection.go):
compare1–16 trusted configurations through existing ranker/model,keep prior
principal caps and explicit compute/mode flags,apply current RAM/headroom/transport
and stricter prior/current disk limits. Environment must match; unknown/rejected
choices and provenance remain visible. Chosen immutable client reuses exact settings
for Rank/Encode. No source reads/backend initialization/numerical allocation during
selection. Shared budget validation extracted to avoid duplicating constructor checks.
Per-config16-variant/128-case limits retained; no arithmetic/upload protocol change.
[Public usage and limits](../docs/streaming-transport.md#retaining-known-fitting-configurations).

[Local preflight](../experiments/streaming-config-selection/local-preflight.json):
ordinary metadata/config/phase tests0.016 s;native CPU tiny canonical output and
CPU/GPU metadata/error checks0.014 s;all30 existing forecast choices across15 configs
pass5.584 s with preserved fitting prior prices,current budgets,and selected-client
replay. Two controller/schema/selector checks,wrapper syntax and diff check pass.
Shared forecast reader ledgers extracted for reuse;metadata stubs never reach Encode.
New selector/CPU/GPU/forecast regressions and API/design/README documentation tracked.

Submitted [97030](../experiments/streaming-config-selection/submission.json) at
a81015a139d4af381dc78550962fa15d19d000b4.
[Report](../experiments/streaming-config-selection/report.md),
[runner](../experiments/streaming-config-selection/run.py),
[analyzer](../experiments/streaming-config-selection/analyze.py),expected
[results](../experiments/streaming-config-selection/runs/selection-01/).
Unchanged one H200/four CPU cores/16 GiB requested RAM,12 GiB RSS guard,8 GiB Go
soft cap,512 MiB owned device(context extra),2 GiB new retained/4 GiB scratch,
1200-second controller/1800-second scheduler,no requeue. Metadata120-second command/
90-second Go deadline,tiny numerical45 seconds. Both tiny outputs require independent
canonical bytes/commit and identical preview/execution caps/models. Model replay
seals all forecast config inputs before/after use. Profiles/setup/resource/phase
counts retained. Expect2–4 minutes after allocation,not a bound. Ignored notifier
registered;no scheduler/log monitoring after submission.

Next after notice: verify exact receipt,sources/plugin/profiles/payloads,30 metadata
choices,input seals and two actual CPU/GPU outputs. Publish the retained-config
selection envelope separately from raw per-budget projections;keep both controls
and API defaults. Then use residual selected-path costs to choose further bottleneck
work;no full database benchmark unless it removes material uncertainty.
