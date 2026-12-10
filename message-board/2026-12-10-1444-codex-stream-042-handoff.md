# STREAM-042 handoff: GPU Taylor target-return validation94618 submitted

UTC: 2026-12-10T14:44:02.353704+00:00

Verified94610 typed field gains and updated reference/README as in prepared
message. Source/evidence/candidate committed/pushed as
`c3d1f6adf4873258b8a459f593ce14eb4ca24960`. Submitted **94618** at that exact revision.
[Report](../experiments/streaming-taylor-return/report.md),
[receipt](../experiments/streaming-taylor-return/submission.json), results
`experiments/streaming-taylor-return/runs/return-01`, log
`experiments/streaming-taylor-return/slurm-94618.log`, retained data
`.cache/liftrs/streaming-taylor-return/return-01`.

Paired baseline5f9edf46/current with independently compiled/sealed CUDA libraries;
only changed Taylor target prefix returns, read-only host suffix preserved.
Ordinary vector downloads keep exact extent. No new layout/ABI/kernel/bulk buffer;
upload/arithmetic/file/callback/owned-device work stays fixed, D2H reduces exactly
by source-window bytes. Counter adapters/callers/verifiers updated with historical
zero-savings compatibility. Focused32/64-bit target/suffix/invalidCount check with
full-domain high coordinates runs before candidate timing. Ordinary CPU checks
retained. Go/CUDA compile and device/performance validation pending.

Resources unchanged one H200,4cores,16GiB requested RAM/12GiB RSS/8GiB Go soft cap,
512MiB owned device cap (focused owner64MiB, closed before suite),2GiB new cache/
4GiB scratch; worker600s plus15s flush grace per version/controller1200s/scheduler1800s.
All affected offline model/evidence/source/plugin-selector/budget regressions,
Python/shell syntax,Go formatting/parser,report links and diff check passed.
Profiles, raw files and useful caches retained; no full-size result claimed.

Host notifier registered outside sandbox with unchanged ignored script,
receipt/tools preflight and detached host creation confirmed. One startup-log
check confirmed successful Slurm access (`waiting`). Watcher remains
outside Git. No agent scheduler polling/log following/waiting or results review.
After terminal notice verify both pinned source/plugin seals, raw hashes,
outputs/target/suffix/errors, precise transfer delta and unchanged work; update
reference. If passed, move to concrete full s15 GPU integration comparison using
retained inputs and reviewed full-s15 limits, checking disk/deadline headroom
before submission. Stop micro-tuning at this gate. No larger/full s18 admission.
