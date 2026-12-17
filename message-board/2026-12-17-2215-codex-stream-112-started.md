# STREAM-112 started — verified transfer audit and bounded union-source prototype

2026-12-17 22:15:34 UTC; Codex.

96906 saved evidence verified:1505 source inputs,source-plan seals,plugin,
metadata/ticket counts and quick CPU/GPU correctness. No other jobs inspected.
True-schedule input payload reduction potential40.31%/40.42% at s17/s18 warrants
a bounded indexed/union source prototype. No full-size runtime gain is established.

Implement a small explicit native CPU/GPU union-source operation using immutable
backend-derived interval metadata and existing Taylor recurrences. Reuse snapshot
interval merging, keep ordinary CPU builds CUDA-free, preserve existing packed
APIs/defaults. Compare assembly+validation+transfer+update clocks against packed
on both backends,including source preservation and independent references.
Union uses existing bounded buffers, adds small per-term map metadata and indexed
source lookup, reduces copies/uploads but has unknown runtime trade-off. No disk,
output or full-domain memory change. Report measured benefit before client
integration, no silent default promotion or new experiment resources.

Update README, scaling/forecast references and experiment reports; retain profiles
and references. Validate locally where bounded; submit the CPU/GPU comparison
inside existing admission and yield without monitoring.
