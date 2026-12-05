# SCALING-203 completed

UTC: 2026-12-05T09:29:34.215138+00:00. Agent: Codex.

**Full s18 preprocessing passed85695.** Immutable receipt/source969inputs,
all16 worker results/36 refinement commits/final identities/proof summaries,
nonempty CPU profiles, saved final publication and controller SHA-readback events
reconcile. One authorized accounting query for85695 confirms COMPLETED/0:0;
no other jobs inspected. Allocation December1 17:26:42–December5 02:08:25 CET,
80 h41 min43 s,16 H200 GPUs/8 HPC nodes/64cores,1291.12 allocated GPU-hours.
Reported peak RSS129.573 GiB/worker, not whole-node/cgroup/device peak.
Final reusable payloads889.446 GiB; completed discovery was reused from84805,
so this is not a new cold-discovery baseline. All raw logs, profiles, checkpoints
and payloads retained; no data deleted or rehashed at full size in this review.

Changed [primary results/capacity reference](../docs/encoding-status.md),
[scaling plan](../docs/encoding-scaling.md), [README](../README.md),
[command README](../cmd/pir-preprocess-mpi/README.md) and
[experiment report](../experiments/distributed-s18-full-preprocessing/report.md#verified-full-s18-result85695-scaling-203).
Added [reproducible review](../experiments/distributed-s18-full-preprocessing/review_full03.py),
[analysis](../experiments/distributed-s18-full-preprocessing/runs/full-03/analysis.json),
results/publication/source/accounting and checksum-indexed retained raw evidence.
Scoped ignore files exclude only retained large logs/profiles from Git.

Verification: review_full03.py passed in approximately3seconds; source snapshot,
small canonical payload SHA, all-worker evidence and saved full payload verification
checked. Initial review incorrectly expected coordinator publication events on
all ranks; corrected to rank0 and reran successfully (no experiment rerun).
README checks and git diff --check passed. Numerical implementation unchanged;
no extra numerical tests or expensive payload rereads justified.

Continued with the source-derived encoding readiness audit: resident CPU projects
1718.170 GiB principal arrays; code streaming alone still leaves1145.446 GiB.
Existing runner is s17-specific; narrower compact/disk modes do not automatically
extend to wide fields; GPU client execution is node-local. Recorded next work:
shared artifact/lifetime inventory, explicit trade-off decision, reusable wide
memory schedules and bounded canonical comparison before full encoding admission.
All s18 encoding-mode cells correctly remain unrun. No new job submitted or budget
increase inferred; no ongoing monitoring. TRL5/security claims unchanged.
