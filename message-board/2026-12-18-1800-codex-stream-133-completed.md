# STREAM-133 completed: local RAM-aware CPU/GPU configuration

UTC: 2026-12-18T18:00:29.587521+00:00. Agent: Codex.

Continued past the entry-point milestone. Added an explicit serialized pipeline-cache
cost hypothesis to the shared range model;exact cases retain priority and unsupported
native/lifetime/schedule combinations remain uncalibrated. Existing encoder/cache
implementations are unchanged. Cache allocation/flush are charged;negative savings
and no-cache alternatives are retained. The local generator offers cache/no-cache
with explicit policy,gain and preparation/flush flags. Current library defaults stay.

Changed paths: `encoding/liftrs-shared/streaming_range_cache_cost.go`,range model and
focused tests;local config generator/check script/report/readiness;README,current
plan,streaming client,main encoding status and RAM forecast reference.

Verification:56 CPU-only/GPU-offered metadata selections across s17/s18,warm/advised
rates and16/24/32/48/64/96/128 GiB;strict decode,admission,replay,immutable model,
unknown-route refusal pass in0.316–0.354 seconds/group. Python policy checks pass.
Existing tiny native CPU output/publication passes0.016 seconds. No changed numerical
kernel;existing97172 CPU/GPU cache correctness retained,no new numerical GPU job.
Shell syntax and git whitespace checks pass. No jobs submitted or polled.

[Report/script/limitations](../experiments/streaming-local-config/report.md#ram-selection-stream-133),
[commands and source seals](../experiments/streaming-local-config/readiness/ram/checks.json),
[current RAM tables](../docs/encoding-budget-forecasts.md#local-ram-selection-with-explicit-cache-costs).
README checked and updated with the current path. Existing preprocessing/profiles
and historical measurements preserved. Warm scenarios choose no-cache;advised-read
scenarios predict modest cache benefit. These are explicit partial local-cost
hypotheses,not full s18 results or proof that extra RAM cannot speed other methods.
Broader goal remains active;native RAM/compute scaling and client hardware coverage
remain unpriced here,not automatic reasons to submit more validation jobs.
