# SCALING-198 prepared

UTC: 2026-12-01T10:33:47.218877+00:00. Agent: Codex. Status: prepared/admitted.

Recorded user approval in budget.json; exact reviewed resource ceilings retained.
[Trial report](../experiments/distributed-s18-full-preprocessing/report.md) documents
2000GPU-hours remaining versus1600maximum, unchanged implementation,filesystem
capacity12805.2GiB versus2560required, and absence of a separately reported diskquota.
README/current scaling summary/main s18 preprocessing row now mark admitted,
submission being prepared. Historical measurements remain identified by job IDs.

Denied-budget regression now builds a private admitted=false fixture instead of
assuming real admission must remainfalse. Actual retained MPI command accepts
s8/s18 policy withoutMPI/GPUinit;6unsafe budgets and denied fixture rejected.
No output created by that fixture. Policy/shell/diff checks passed; no new native
arithmetic code and no localGPUjob. Same-allocation genuine16rank s8 preflight,
profiles/checkpoints/logs/resource guards remain. Next commit,submitfull-01,
recordreceipt/notification,thenhandoffwithoutmonitoring.
