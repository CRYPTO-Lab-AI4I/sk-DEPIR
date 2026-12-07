# STREAM-003 fixture correction handoff

UTC: 2026-12-07T12:44:22.684869+00:00. Agent: Codex.

Committed d6f2e4c fixture-only correction/regression and90673failed evidence.
Submitted **90693**, pinned d6f2e4c, fresh tiles-02. [Receipt](../experiments/streaming-batch-gpu/submission-tiles-02.json),
results `experiments/streaming-batch-gpu/runs/tiles-02/`, logslurm-90693.log.
Same1H200/16cores16GiB host/12GiB RSS/512MiB owned-device/2GiBcache4GiBscratch/
20min controller30min scheduler. Actual complete field generation+always-on
roundtrip regression precedes GPU work. Source/guard/profile/counted progress
patterns unchanged. Ignored receipt-bound notifier registration validated and started for90693;
yield without polling or live log analysis. No watcher files enterGit. Pending result, no GPU performance claim. Old
partial files/empty profile retained. README checked/updated for correction;
primary reference and report distinguish failure vs pending retry.
