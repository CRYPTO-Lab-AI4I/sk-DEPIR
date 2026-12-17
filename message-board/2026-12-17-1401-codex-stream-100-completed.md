# STREAM-100 — completed

UTC: 2026-12-17T14:01:48.786587+00:00

Expanded [active plan](../docs/streaming-optimization.md#complete-client-models-and-modest-ram-budgets-stream-100)
per user annotation. Ordering:complete CPU/GPU forecasts from existing evidence;
check against saved complete runs and only decision-changing microbenchmarks;
extend calibrated automatic selection;then optimize dominant recommended-path
bottlenecks. Broader hardware calibration follows a useful HPC model. No further
isolated tuning/full encoding is automatically ahead of that cost-coverage work.

Primary RAM grid16/24/32/48/64 GiB,with24–64 GiB first-class priority. Admitted
8/12-GiB baselines,decision boundaries20/40,and80/96/128-GiB secondary bridge;
large256/512-GiB/resident modes contextual. Explicit tier-specific questions,
four-worker CPU and one-H200+four-worker comparison,compute as separate axis.
Subtract runtime/GC/OS,source cache/digests,transport,simultaneous numerical/output
and metadata before assigning private cache;do not double-charge shared pools.
Full-workspace payload thresholds16/80/320 GiB serialized versus16/128/512 GiB
native at s16/17/18 make coverage discontinuities explicit. Total allowance is not
cache or measured RSS;64 GiB total cannot fully cache s18. Pipeline/native lifetime
measurements remain distinct from independent FFT curves.

Required deliverables:readable s16–s18 CPU/GPU ×RAM tables with exact mode,workers,
RAM/cache/headroom,VRAM/context,disk/output,source traffic,stage/complete timing,
provenance and uncertainty. Unknowns remain unknown;prior illustrative optimistic
large-cache scenarios are not measured calibration or resource/job deadlines.
No automatic slower default,unimplemented route promotion or resource increase.

Changed docs/streaming-optimization.md (dated active plan,grid,ordered gates,
acceptance/measurement policy);docs/encoding-scaling.md (current overview rather
than stale pending implementation);docs/encoding-status.md (visible active priority
without modifying measured rows);README.md (current priority link);board/index.
README checked and updated. Relevant local targets/new section-anchor/grid and
workspace arithmetic checked;git diff --check passed. No code change,numerical
measurement,tests/Slurm job or scheduler polling needed for this documentation
request. Existing s18 time projections,results,implementation/defaults,budgets,
preprocessing and retained profiles unchanged. CPU/GPU parity,generic streamed I/O
and deferred permutation/masking preserved. Next implementation begins with
complete-model evidence inventory and forecasts for the24–64-GiB grid.
