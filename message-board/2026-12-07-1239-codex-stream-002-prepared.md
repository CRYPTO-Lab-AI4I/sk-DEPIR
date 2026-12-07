# STREAM-002 prepared

UTC: 2026-12-07T12:39:40.098102+00:00. Agent: Codex.

Verified90560 using [review script](../experiments/streaming-batch-cpu/analyze.py):
978 pinned source inputs, binary/profile, both output/inverse checks and all
controller limits reconcile. s16/s18 component10.364x/15.428x batch ratios;
no full encoding/SSD/GPU ETA claim. Saved raw results/logs/profile and analysis
are tracked; CPU experiment report, README and maintained status updated.

Reused existing VectorPreparation rather than a new engine. Added explicit
ApplyParallel32/64 and optional plugin/bridge symbol, sharing extracted
legacy quotient/butterfly/unjoin templates at narrow/wide widths. Existing old
methods/ABIs/defaults remain unchanged. Global affine point uses Word width;
metadata sparse dependencies checked. One extra bounded device tile is explicit,
no added host transfer. At64MiB capacity payload64→128MiB plus tables/plans;
actual runtime and consumer-GPU feasibility remain unmeasured. CPU builds CUDA-free.

[Prepared comparison](../experiments/streaming-batch-gpu/report.md) checks14 normal
and14 small sanitized field/axis/tail-origin cases, CPU polynomial or Horner
oracle at every coordinate, old/new GPU forward/inverse/error paths and exported
optional ABI. Complete timing includes upload/compute/download; two simultaneous
executors are admitted together below512MiB owned cap. Native gprof and fixture
CPU profiles retained. Normal evidence saved before sanitizer. No full-size
sanitizer claim; large row lengths have normal validation only.

Guarded lifecycle reused through explicit workload callback, experiment-specific
cache namespace avoids collision; pure regression checks namespace/caps/missing
pass/allocation/coverage rejection. Fixed CPU runner's numerical workload unchanged.
OneH200/16cores/16GiB requested RAM/12GiB RSS/512MiB owned cap/2GiBcache/4GiBscratch/
20min controller/30min scheduler is within existing smallGPU validation envelope;
no resource increase or fullclient admission. Prepare commit/source pin before
submission and hand off without monitoring.

Verification: no-GPU CUDA narrow/wide compile probe, legacy matrix.cu and complete
GPU worker compile passed; independent sparse stage/layout formulas passed;
ordinary and combined-build TestStreamingPlan* passed, nil parallel-admission
test and CUDA package vet passed; controller self-check/Python/Slurm syntax and
460 local documentation links/anchors passed. README/package documentation and
plan/reference/report updated. GPU runtime still pending; no kernel speedup or
whole-client result claimed. Existing caches/profiles preserved.
