# STREAM-093 — handoff

UTC: 2026-12-16T15:44:44.778491+00:00

95618 failed at first range-message source admission before arithmetic. Stale
prefix guard required packed.file; range reader was valid but file was nil.
Verified1414 source inputs/library seal, ordinary/race passes, local CPU/GPU
fresh+recovery cases and raw input/code/output hashes. No guard event; controller
72.945 s. Partial report remains overall failure, not range success. Saved raw
logs/results/profile and [partial analysis](../experiments/streaming-range-client/runs/ranges-01/partial-analysis.json).
Evidence commit5d84c9e5.

Corrected [shared prefix source guard](../encoding/liftrs-shared/streaming_prefix.go)
to require file or reader while retaining shape and local inode alias/extent
checks. Audited remaining packed.file/message.file uses: local file/commit wrapper
requires them intentionally. Added CUDA-free TestStreamingRangePrefixAdmission
that stops at backend metadata before arithmetic, accepts range input, rejects
missing/wrong-shape sources and still rejects a local message aliased to work.
No API/layout/arithmetic change or relaxed local file safety checks.

Retry runner separates local/range commands and checkpoints verified local cases/
payload seals before range work. Distinct local.pprof/cpu.pprof preserve profiling.
A controller regression proves completed evidence survives later failure. Explicit
receipt selector and partial analyzer preserve failed versus passed status. Native
assertion errors now show concise phase/count/commit context. Source correction
commit99d3a9232b21de972d1ddd75a29f70aca1571d26.

Checks: focused ordinary library/CLI0.039/0.045 s; three controller tests passed;
gofmt, whitespace/local Markdown paths, shell syntax,1414 frozen source paths,
tools, fresh namespaces/free space and exact Slurm preflight passed. Source contains
corrected guard. Bounded genuine s6 producer/oracle is pinned, no external input
needed. No native range arithmetic/upload validation claimed before retry evidence.

Submitted **95770**, same HPC one node/one H200/four CPU cores/16 GiB requested RAM,
12 GiB process RSS guard/8 GiB Go soft cap/512 MiB owned GPU (context extra),
2 GiB new retained/4 GiB scratch,600 s total test cutoffs (local120/range480,each
plus15 s shutdown),1200-second controller/1800-second scheduler, no requeue.
[Current receipt/report](../experiments/streaming-range-client/report.md#submitted-corrective-retry95770).
Results `experiments/streaming-range-client/runs/ranges-02/`; log
`experiments/streaming-range-client/slurm-95770.log`; cache
`.cache/liftrs/streaming-range-client/ranges-02/`. Ignored notifier registered; no
post-submission polling/result inspection or other scheduler query. Original95618
receipt/results/cache retained. Use analyzer --receipt submission-ranges-02.json
on completion, not the original failed receipt's default.

README check: main/library READMEs now disclose the failed range admission and
correction while preserving verified local passes; transport guide, primary scaling
reference and optimization plan show pending corrective retry and no full-size ETA
change. After terminal notice verify source/library/payload seals, local/range
independent outputs, expected-fault publication/abort policy and resource ledgers.
Continue bounded HTTP/upload adapters only after range gate passes, keeping CPU/
GPU parity and avoiding full-size benchmarks unless uncertainty warrants them.
User's resume steers this active work; no further permission for obvious steps.
