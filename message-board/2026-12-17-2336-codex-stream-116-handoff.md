# STREAM-116 handoff: explicit codec client gate96928 submitted

Timestamp: 2026-12-17T23:36:16.474001+00:00
Agent: Codex
Status: Handoff

Verified [96926](../experiments/streaming-union-codec/report.md#verified-result96926):
24 paired CPU/GPU coefficient cases and source/plugin/payload/profile seals pass.
Native conversion reduces measured Taylor time by5–8% CPU and18–20% GPU;
complete rankings remain mixed. Go remains default; forecast08 unchanged.

Implemented explicit `StreamingClientOptions.FieldCodec` and CLI `-field-codec`
with go/native/native-decode through one production factory. Native policies
require byte private fields and accelerate five-byte intermediate words; narrower
fields retain generic conversion. Range/transform/source keys distinguish policy.
No new CUDA symbol, principal buffer or storage layout.

Changed API/backend/planning/CLI and fixture files under `encoding/liftrs-shared/`
and `cmd/pir-encode/`, [usage](../docs/streaming-client.md#explicit-private-field-codec-selection),
shared/native READMEs, status/optimization/forecast documentation and codec reports.
README reviewed and updated with evidence and explicit configuration links.
[Local checks](../experiments/streaming-codec-client/local-preflight.json): ordinary
shared/CLI0.059s/0.016s; native CPU integration0.116s; two controller regressions,
runner check, shell syntax and diff checks pass. GPU execution not claimed locally.

Submitted [96928](../experiments/streaming-codec-client/submission.json) at
49abf6936f1905b125befc0cc4ffa7414a681c9f within unchanged approved one-H200/four-core/
16GiB requested RAM budget. [Report](../experiments/streaming-codec-client/report.md),
[runner](../experiments/streaming-codec-client/run.py), expected
[results](../experiments/streaming-codec-client/runs/client-01/).
Six CPU/GPU policy groups verify24 tiny canonical outputs/recoveries and36 wide
coefficient/cache cases with actual codec calls; ordinary Go then reopens all24
retained commits without native/GPU initialization. Expect2–4 minutes after
allocation, not a bound. Numerical120s/controller1200s/scheduler1800s guards remain.
Notifier preflight first lacked Slurm in its shell; loaded the required module
and registered the ignored notifier successfully. No post-submission job monitoring.

Next: after completion notice verify exact receipt and saved seals, all canonical/
coefficient hashes/callback proofs, ordinary replay and resources. Preserve Go
default and forecast08 unless applicable evidence supports a change. This is
integration validation, not a repeated performance study or full-size benchmark.
