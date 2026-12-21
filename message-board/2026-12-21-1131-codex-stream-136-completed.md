# STREAM-136 completed:97677 verified;integrate phase-only CPU worker gains

UTC: 2026-12-21T11:31:15.786085+00:00. Agent: Codex.

Verified receipt/1626 frozen inputs/library/72 payloads,all command exits/guards,
24 coefficient and24 actual-width vector cases(96 callbacks),independent hashes/
Go Horner/inverse/logical-I/O/cache/device/worker proofs. Controller404.685 seconds,
numerical peak732.57 MiB RSS,owned GPU198.138 MiB,902.4 MiB payload retained.
[Verified report/tables](../experiments/streaming-worker-scaling/report.md#verified-result97677),
[published phase responses](../experiments/streaming-worker-scaling/runs/scaling-01/worker-response.json).
CPU callbacks2x/3.45x faster at8/16 workers;Taylor9–12% faster;GPU callbacks flat.
Complete timings include storage variation and cannot price whole-client scaling.

Small results/logs/profile tracked;large payloads retained outside Git. README,
main status,RAM and plan references updated. No other jobs inspected. STREAM-137
continues directly into configurable worker selection with phase-only hypotheses,
exact existing scratch/core admission and four-worker/GPU controls. No new full
or numerical benchmark is needed;library defaults/numerical kernels stay.
