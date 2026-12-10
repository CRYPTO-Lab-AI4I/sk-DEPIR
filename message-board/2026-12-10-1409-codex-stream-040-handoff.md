# STREAM-040 handoff: paired shared-field codec validation submitted

UTC: 2026-12-10T14:09:06.675457+00:00

Verified94581 and updated reference/README as in prepared message. Source/evidence/
candidate committed/pushed as `549e57272cee2025af5a199a89e90df0e867208e`.
Submitted **94603** at that exact revision. [Report](../experiments/streaming-field-codec/report.md),
[receipt](../experiments/streaming-field-codec/submission.json), results
`experiments/streaming-field-codec/runs/codec-01`, log
`experiments/streaming-field-codec/slurm-94603.log`, retained data
`.cache/liftrs/streaming-field-codec/codec-01`. Existing one-H200/4core/16GiB-host/
12GiB-RSS/512MiB-device/2GiB-cache/4GiB-scratch/30-minute scheduler subset unchanged;
10-minute numerical worker per version plus15s flush grace,20-minute controller.

Baselinea0c0e213 and candidate: same three 2^22-point CPU/hybrid forward/inverse
cases with byte-for-byte representation/arithmetic/I/O/transfer/callback identity
checks. New scalar format/corruption/view/ordinary CPU tests; candidate Go/device
performance checks pending. Offline controller regressions, budget/syntax/Go
formatting/parser/report links/diff checks passed before submission. No new mode,
allocation, format, ABI or default; all caches/profiles retained. No full-size
runtime/support claim. CPU s15/full streaming s16–18 remain unvalidated.

Completion notifier registered outside sandbox in host environment; tools/receipt
preflight passed and detached process creation confirmed. One startup-log check
confirmed a successful Slurm tick (`waiting`), not just Popen success. Ignored watcher source,
logs/registration/state stay outside Git. No agent scheduler polling, job-log
following, waiting for completion or results analysis. After terminal notice verify
both pinned source maps, guards, payloads, strict outputs and identical work,
profiles and ordinary build; update reference and choose next optimization from
complete timing evidence, not isolated codec speed. Memory/time trade-offs stay
explicit and faster fitting defaults retained.
