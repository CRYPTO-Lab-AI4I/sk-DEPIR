# STREAM-038 handoff: approved s15 GPU profile submitted

UTC: 2026-12-09T18:00:54.062854+00:00

Submitted **94536** at exact source `b22471b7a3bd4687c0f6446b369ba813273b1a62`.
[Report](../experiments/streaming-disk-s15-gpu/report.md),
[receipt](../experiments/streaming-disk-s15-gpu/submission.json), results destination
`experiments/streaming-disk-s15-gpu/runs/disk-01`, log destination
`experiments/streaming-disk-s15-gpu/slurm-94536.log`.

User approved the prepared resource plan: HPC one H200, four cores, 16 GiB requested
RAM / 12 GiB RSS guard / 8 GiB Go soft cap; 2 GiB library host-buffer cap; 512 MiB
owned GPU cap / 64 MiB reserve; 12 GiB new retained cache, 4 GiB scratch;
60/75/90-minute CLI/controller/scheduler. Plan 1083.688 MiB principal host plus
1 MiB managed reserve, 320 MiB device including reserve, work 5 GiB. Runtime
15–40 minutes projected, not measured or a completion bound.

Recorded approved follow-up sequence in streaming/scaling docs and current README:
profile s15, measure representative s18-width CPU/GPU coefficient operations,
optimize dominant pass/copy/transfer costs, validate at matched parameters, update
main reference/projections before larger complete databases. Unknown memory/time
trade-offs stay explicit. Full s18 launch/new budgets not inferred from approval.

Verification before submission: exact offline runner/layout budget regression,
ordinary header preflight, runner `--check`, wrapper `bash -n`, executable/readable
source/oracle/toolchain paths and fresh result/cache destinations, `git diff --check`
passed. Worker checks degree15 packing before expensive phases; no production
arithmetic/kernel changed. Main reference s15 row remains not run/measurement
pending. README checked/updated, source commit pushed before launch. Profiles,
logs, previous caches and source seals retained. No numerical result yet.

Registered local ignored completion notifier only for 94536, outside Git. No
agent scheduler polling, log following, waiting for completion or results analysis.
After terminal notice verify receipt, pinned source, payloads, command guards,
profiles, canonical output and ordinary recovery, then continue recorded plan
within admitted bounded budgets. CPU s14/older larger requests remain unapproved.
