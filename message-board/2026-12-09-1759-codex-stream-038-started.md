# STREAM-038 started: approved s15 profiling and coefficient optimization

UTC: 2026-12-09T17:59:17.171661+00:00

User explicitly approved the prepared s15 GPU profile and follow-up coefficient
optimization plus representative s18-width measurements. Read board, current
README, plan, exact runner/wrapper and regression. Record the admission and
concrete sequence, rerun cheap launch checks, pin/commit source, submit one s15
GPU job, save receipt/register ignored completion notifier and yield without
monitoring. Approved limits: one H200, four cores, 16 GiB requested RAM / 12 GiB
RSS guard / 8 GiB Go soft cap, 2 GiB library host cap, 512 MiB owned GPU cap,
12 GiB new retained cache, 4 GiB scratch, CLI/controller/scheduler 60/75/90 minutes.
No approval for full s18 encoding or larger GPU/node allocations inferred.

[Exact resource plan](../experiments/streaming-disk-s15-gpu/report.md).
Preserve profiles, reusable data, default fast path and explicit disk-saving modes.
Use existing Ponytail workflow and shared harness; no unnecessary validation job.
