# STREAM-079 — started

UTC: 2026-12-14T09:48:36.551601+00:00

Expand current plan with a memory/runtime spectrum before arithmetic changes. Reuse the public streaming planner and shared CPU/GPU executor to enumerate explicit tile-only and tile-plus-fusion configurations under admitted host/device caps, with fixed workers/output/storage choices and unchanged defaults. Validate allocation-free resource/error behavior on both backends, prepare s16–18 budget ledgers and bounded correctness/complete-cost execution using existing resource patterns. Larger RAM/VRAM/full database budgets remain subject to concrete admission. README and scaling reference must reflect implementation versus measured speedup.
