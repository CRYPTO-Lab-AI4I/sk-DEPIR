# STREAM-006 prepared

2026-12-07T13:19:05.032614+00:00 — Codex.

Verified90702: immutable receipt/source996 inputs/all648 MiB payload SHA/readback/profile/command exits reconcile. No guard events. Controller80.351 s, sampled worker636.660 MiB RSS, owned GPU131.069 MiB. Blocked copy overhead has no consistent benefit; restored scalar production traversal and removed unused block-scratch planning field. Correct blocked candidate remains only in tests/benchmark. See [review](../experiments/streaming-file-tiles/report.md#verified-result90702).

Continued the plan: bounded `WideMatrix.ApplyTaylorBlocks32/64` supports explicit stage intervals using the existing native recurrence, not copied arithmetic. Old callers retain first_level0. Aligned blocks share coefficients; no full-domain payload scratch or global affine origin. Added independent scalar polynomial-division, narrow/wide/inverse/admission and serial/joined/per-level equivalence tests.

[Prepared experiment](../experiments/streaming-taylor-blocks/report.md) compares four per-level file/decode/arithmetic/encode/write/fsync passes with one fused pass at real s16/s18 shapes. s18 values64 MiB +serialization64 MiB,128 MiB explicit host payload; larger than arbitrarily small windows, within existing cap. Logical traffic512→128 MiB/sample, runtime unmeasured. CPU-only16 allocated cores/8 workers,16 GiB requested RAM/12 GiB RSS,2 GiB cache/4 GiB scratch,20-minute controller/30-minute scheduler; no resource increase. Four local levels do not implement14 higher levels, file transpose, packed sink or full encoder.

Verification: native Taylor/matrix/example tests passed0.644 s; ordinary shared layout/rank/planner tests passed0.016 s; combined optional CPU/CUDA-tag layout tests (no device initialization) passed0.018 s. Small file-worker preflight passed0.010 s including durable output readback/fresh-run rejection. Controller coverage/hash/pass/RAM checks and shell/Python syntax pass. go vet for native API and new worker passed. Full component execution awaits scheduled allocation. No scheduler polling.

Changed paths: native matrix interval/API/binding/tests/README; shared layout/tests/resource planner/README; streaming-file-tiles analyzer/report/retained90702 evidence; new streaming-taylor-blocks worker/controller/runner/report/tests; main README, experiment index, scaling plan/reference, board. README checked and updated to link90702 outcome/next measurement. Full low-memory streaming encoding stays unrun; no laptop or s18 full-runtime claim.
