# SCALING-205 completed

UTC: 2026-12-07T11:47:00.810855+00:00. Agent: Codex.

Recorded the [concrete CPU/SSD streaming-client plan](../docs/encoding-scaling.md#low-memory-streaming-client-plan-scaling-205),
[primary status/resource table](../docs/encoding-status.md#low-memory-streaming-client-target),
[reproducible model/report](../experiments/streaming-client-plan/report.md),
[model source](../experiments/streaming-client-plan/model.py) and
[generated estimates](../experiments/streaming-client-plan/estimates.json).
README checked/updated with visible next-step and resource links. CPU streaming
now takes priority over previous GPU-first client work; existing resident/GPU
paths remain. Secret permutation and masking explicitly deferred by user.

Plan: bounded input/artifact/sink contracts, shared wide file transforms, tiled
I/O rather than old tiny calls, canonical output ordering and packing without
full RAM input/output, resumable transport and explicit checkpoint limitations,
combined bounded correctness checks followed by memory-constrained scaling.
Target16 GiB laptop/4–8 workers,4 GiB native buffers and8 GiB process RSS;
total/cache/OS pressure must be validated. No GPU requirement. s16/s17/s18 local
reserves112/528/2130 GiB include20% margin; SSD capacity classes256 GB/1 TB/4 TB.
At s18 two reused work files1 TiB, artifact572.723 GiB, packed output144 GiB;
cold network716.723 GiB. Storage classes are not product benchmarks.

Model makes trade-offs explicit: tagged ordering adds6.64 TiB modeled s18 traffic;
s16 workspace rises32→64 GiB. Naive wider old I/O is~150 TiB at s18 plus ordering;
reference-equivalent timing projection~15 days, not a laptop ETA or bound.
I/O optimization is a practical-feasibility gate before costly full runs.
Two mutable files cannot guarantee in-place arithmetic restart; optional saved
s18 checkpoint adds512 GiB and copy I/O, excluded from default storage budget.

Verification: model ran/self-checks passed (sizes, measured s18 artifact extent,
packing outputs, tagged position/value round trips).386 README/reference/report
links/anchors resolved; git diff --check passed. No numerical/backend changes,
new jobs, scheduler checks, downloads/uploads or artifact publication. Current
measurements remain unchanged; all new client numbers are labeled projections
or proposed targets. Runtime, physical I/O and whole-client memory remain unknown.
