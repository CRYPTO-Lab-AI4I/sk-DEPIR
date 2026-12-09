# STREAM-030 prepared: verified results and representative comparison

UTC: 2026-12-09T13:05:28.166680+00:00

[94467 report](../experiments/streaming-disk-reuse/report.md#verified-result-94467), [analysis/script](../experiments/streaming-disk-reuse/analyze.py), [raw results](../experiments/streaming-disk-reuse/runs/reuse-01/results.json). Receipt/controller/source revision match, eight complete encodings/32 transforms pass, 108 payload hashes and binary hash verified. Unit/ordinary/CLI/managed recovery passed. Unrelated opt-in canonical integration skipped; dedicated genuine integration ran. No sanitizer/physical peak/full-size measurement claimed. Profile, logs, controller progress, source seals and cases retained; caches outside Git preserved.

Updated README, primary status, scaling and client docs with measured tiny slowdown and half-size logical payload, explicitly separate from full-size projections. README check resulted in updated public status and next measurement links.

Next [bounded comparison](../experiments/streaming-disk-scale/report.md) uses shared CLI harness and retained independent-Go s10 input/oracle/profile 94084 with pinned hashes; no new preprocessing/reference encoding. Eight CPU/CUDA schedule cases in standard/reuse/reuse/standard order; ordinary completed-output recovery. Larger square/rectangular s16/s18-field transforms on 1M/2M elements use existing callbacks and saved resident oracle. Full large encoding remains unrun.

Changed common CLI experiment harness to admit explicit disk schedules and require zero-length consumed workfiles, preserving historical schedule verification. Shared in-place storage now coalesces whole square tiles into one read/write (same bytes/buffers/arithmetic); guarded tests cover call counts. Preparation: two offline runner regressions, budget `--check`, shell syntax, Go formatting and `git diff --check` passed. Actual coalesced native/CUDA execution is pending the next admitted job. Existing resource subset unchanged; freeze source then submit, hand off without polling. Packing and s14 remain deferred pending measurements.
