# STREAM-043 handoff: complete s15 GPU pair94621 submitted

UTC: 2026-12-10T15:04:23.564253+00:00

Verified94618 GPU target return and updated README/reference/plan as in prepared
message. Source/evidence/full integration configuration committed/pushed as
`e0781f2f8b6503344ca8d5e2b43b1f54d18c835e`. Submitted **94621** at that exact revision.
[Report](../experiments/streaming-s15-integration/report.md),
[receipt](../experiments/streaming-s15-integration/submission.json), results
`experiments/streaming-s15-integration/runs/paired-01`, log
`experiments/streaming-s15-integration/slurm-94621.log`, retained data
`.cache/liftrs/streaming-s15-integration/paired-01`.

Two complete s15 GPU encodings, same current Go/C++ CLI/parameters, independently
built old/full-return baseline5f9edf46 and new/target-return plugins. Selected
plugin names/source/size/SHA sealed before numerics; strict current dry plans,
full canonical output/source binding and ordinary recovery per case. Sealed94536
input/oracle/profile reused; original code borrowed, no preprocessing/reference/
input generation. Source maps/profiles/outputs retained, partial case evidence saved.

Reviewed full-s15 caps unchanged: one H200,4cores,16GiB requested RAM/12GiB RSS,
8GiB Go soft cap;2GiB library buffers,512MiB owned GPU/64MiB reserve;12GiB new cache/
4GiB scratch;CLI3600s each/controller4500s/scheduler5400s. Payload peak9.129GiB plus
binaries fits12GiB; expected35–45min total from17.3min measured per run,not bound.
Sampler captures per-case host RSS; unexplained bounded RSS rise in94618 not ignored.
No CPU/full s16–18 budget increase or full-size performance claim.

Offline budget/source/schedule/routing/path escape tests and existing s14/s15
runner checks,retained header capacity-only preflight,Python/shell syntax,report
links,toolchain/fresh destinations and diff check passed. Worker does current
CLI/plugin builds and repeated dry planning before encoding. Numerical results
pending. Main measured s15 table row remains earlier94536. README checked/updated.

Host notifier registered outside sandbox using unchanged ignored script; tools/
receipt preflight and detached host creation confirmed. One startup-log check
confirmed successful Slurm access (`waiting`). Watcher remains outside
Git. No agent scheduler polling,log following,completion waiting or results review.
After terminal notice verify both source/plugin/input seals,guards/profiles/full
outputs/source-bound ordinary recovery,then compare encoding/Taylor/setup/output/
RSS/device/controller costs and update primary row/projections. Stop micro-tuning
while full integration evidence is pending. All useful caches remain retained.
