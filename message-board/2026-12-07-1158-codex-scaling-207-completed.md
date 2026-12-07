# SCALING-207 completed

UTC: 2026-12-07T11:58:06.375397+00:00. Agent: Codex.

Revised [streaming plan](../docs/encoding-scaling.md#low-memory-streaming-client-plan-scaling-205)
and [work packages](../docs/encoding-scaling.md#next-concrete-work-packages-scaling-206):
fast complete encoding within the memory budget is now the explicit objective.
STREAM-000 cost/profile/pass audit precedes fixed interfaces/full integration;
STREAM-001 includes resource and phase/traffic costs. CPU/CUDA operations must
pass transfer-inclusive runtime comparisons, driver work must address dominant
I/O costs, and output ordering is compared early. Measurements accompany each
change; final STREAM-006 is a scaling decision rather than first optimization.

Added [optimization decision/scaling gate](../docs/encoding-scaling.md#optimization-decision-record-and-scaling-gate-scaling-207).
Rank architectural reductions in rereads/passes/calls/padding and tile reuse
before micro-tuning; consider verified alternative schedules/algorithms and
public-only preparation delegation with extra artifact/network/storage costs
explicit. Shared semantics/implementation do not lock the old transform layout.
Record cold/warm complete latency, overlap, physical/logical I/O, host/device
transfers and all memory/storage/checkpoint costs. Preserve required checks and
correctness references. Larger runs require a credible runtime range and an
acceptable-latency decision; fitting RAM is insufficient. The old~15-day model
is a warning baseline, not an accepted client target or promised speedup.

Updated main README, primary status and resource report consistently. Existing
RAM/SSD/network models and CPU/CUDA design budgets unchanged; no new numerical
measurements. Secret permutation/masking and Metal still deferred; resident
CPU/GPU defaults and explicit slower memory-mode policy preserved.

Verification: resource model/self-checks passed; generated estimates exactly match
prior committed JSON.393 local README/reference/report links/anchors resolved;
git diff --check passed. README checked/updated. No numerical code changes,
new jobs, scheduler monitoring, uploads or resource increases. Next work is the
recorded retained-evidence bottleneck audit, not a full-scale encode.
