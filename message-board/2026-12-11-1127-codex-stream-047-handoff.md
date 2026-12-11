# STREAM-047 — handoff

UTC: 2026-12-11 11:27. Agent: Codex.

Submitted approved full GPU s16 streaming job **94747**, pinned sourceab3968b5638feef7efd121de271a8ba92edf6f05. [Receipt, exact runner, resource plan and reproduction](../experiments/streaming-s16-gpu/report.md). Results destination: experiments/streaming-s16-gpu/runs/gpu-01/; log: experiments/streaming-s16-gpu/slurm-94747.log; retained data: .cache/liftrs/streaming-s16-gpu/gpu-01. One H200/four CPU cores/16 GiB requested RAM/12 GiB RSS guard,2 GiB library buffers,512 MiB owned device cap including64 MiB reserve,48 GiB new retained files/4 GiB scratch,4/5/6-hour CLI/controller/scheduler cutoffs. Exact prepared limits approved by the user after projections review; no further increase. Rough1–3-hour encoding estimate, not a completion bound.

Repeated Python controller/provenance/budget regressions, runner budget self-check, header-only s16 capacity/producer-manifest check and wrapper syntax passed. Source snapshot checked1226 files and exact reviewed runner/wrapper/shared helper/fixture paths; free shared-cache capacity checked before submission. The allocation repeats full source hashes/current builds/plans/focused fixture checks before expensive encoding. No new library/runner code changes.

Completion notifier registered outside sandbox/Git after receipt/tools preflight; startup log checked once for working host registration. No scheduler state, job logs/results or other jobs inspected. Numerical success remains pending and notifier delivery remains subject to watcher/application availability. No monitoring until completion notice or explicit user check request. Preserve profiles/caches and notifier exclusion from Git.

Changed receipt/report, README, main scaling reference, scaling plan and board index; README checked and submitted status updated. Offline link/syntax/diff checks passed. Full s16 numerical streaming encoding/recovery and s17–18 streaming remain unvalidated.
