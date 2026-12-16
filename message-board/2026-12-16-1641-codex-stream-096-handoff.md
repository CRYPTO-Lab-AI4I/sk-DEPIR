# STREAM-096 — handoff

UTC: 2026-12-16T16:41:06.284109+00:00

95799 verified failed before encoding:source/library/anchor seals and all1428
build-input hashes match. CUDA/Go builds and self-contained new range/HTTP/planning
checks passed;three historical runtime replay tests lacked archived JSON in frozen
build snapshots. Controller70.234 s,no guard violation. No race,local/policy
encoding or numerical profiles reached. [Preserved failure](../experiments/streaming-range-policy/report.md#failure95799-and-correction).

Changed experiments/streaming-range-policy/run.py to an explicit self-contained
ordinary allowlist;test_controller.py now prevents historical/opt-in selection.
Analyzer accepts explicit receipts and separately verifies pre-numerical failure.
Added failed run/log/failure-analysis and corrected-selector preflight log;updated
report,docs/encoding-status.md,streaming-optimization.md and board. No numerical
implementation,public API,backend defaults,anchor,measurement boundary or budget
change. README checked: HTTP pass,range API and full-size caveats remain accurate;
no main README edit needed. Existing historical tests still run with repository data.

Corrected selector passed22 top-level tests using actual95799 binary against a
fresh reconstructed frozen snapshot without historical JSON. Initial attempt to
reuse worker /tmp found it node-local;no data lost,explicit snapshot used instead.
Three policy controller checks passed;CUDA-free library/CLI focused checks0.071/
0.014 s,shell syntax/resource check/diff check passed. Frozen1428 inputs,40 matching
numerical sources,anchor SHA,tool paths,fresh namespace/free space and exact Slurm
request preflighted. No resource-pressure or arithmetic diagnosis is supported.

Submitted **95805** source2ff81af1214ca37c5d06fbaa97c73e767db5ebc0:
[receipt](../experiments/streaming-range-policy/submission-policy-02.json),
[resource/retry plan](../experiments/streaming-range-policy/report.md#corrective-retry95805-submitted).
Results experiments/streaming-range-policy/runs/policy-02/;
log experiments/streaming-range-policy/slurm-95805.log;
cache .cache/liftrs/streaming-range-policy/policy-02/.
One H200/four cores/16 GiB requested RAM/12 GiB RSS guard/512 MiB owned GPU(context extra),
2 GiB new retained/4 GiB scratch,20-minute controller/30-minute scheduler,no requeue.
Watcher registered with Slurm module;watcher and local records stay ignored and
uncommitted. No post-submission monitoring. Original95799 receipt/cache retained.

After terminal notice: analyzer --receipt submission-policy-02.json;verify immutable
inputs/library/payloads,local and four selected CPU/GPU outputs,oracles,profiles,
resource/exclusion/timing ledgers. Then continue limited numerical+transport
component forecasts under existing plan. Generic upload decision retained;no
full-size encoding benchmark,success claim,ETA change or default promotion.
