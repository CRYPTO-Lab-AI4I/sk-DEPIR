# STREAM-003 fixture correction prepared

UTC: 2026-12-07T12:43:39.426966+00:00. Agent: Codex.

[90673 review](../experiments/streaming-batch-gpu/runs/tiles-01/analysis.json)
verifies pinned source and failure before CUDA compilation/runtime:14.467s
controller, fixture build pass, nil dereference in s18 table generation. Retain
partial fields/empty profile/logs; no numerical GPU pass/measurement claimed.
Corrected fixture-only explicit bounded18 constructor plus nil guard; ordinary
CPU lookup admission17 unchanged. Added always-on complete writer/readback
regression (metadata, table lengths, every nonzero log/power identity, duplicated
powers,EOF) and includes it in allocation preflight. Previously opt-in test had
skipped actual generation; this was an avoidable validation gap.

Ordinary CPU targeted regression/planner tests passed; actual opt-in writer and
always-on regression passed with complete3.750MiB fixture retained outsideGit,
[checks](../experiments/streaming-batch-gpu/fixture-check.json).
Controller namespace/cap/coverage rejection self-check passed. Kernels/resources
unchanged. README checked/updated, primary status/plan/report updated;
409local documentation links/anchors/Python syntax and diff whitespace passed.
No other jobs polled, no profiles/caches deleted. Commit producing correction,
then resubmit tiles-02 within same1H200/512MiB-owned/16CPU16GiB-host/30min envelope.
Handoff without monitoring after receipt/notification registration.
