# SCALING-206 completed

UTC: 2026-12-07T11:53:06.781749+00:00. Agent: Codex.

Revised the [streaming-client plan](../docs/encoding-scaling.md#low-memory-streaming-client-plan-scaling-205)
so CPU and optional local CUDA tiles are both initial execution paths over shared
SSD storage, logical schedule, canonical packing and upload. Updated main README,
primary scaling reference, resource model/report and generated estimates together.
Metal is later work; unified GPU memory must fit total host RAM. Existing resident
CPU/GPU defaults and deferred secret permutation/masking remain unchanged.

Added [concrete work packages](../docs/encoding-scaling.md#next-concrete-work-packages-scaling-206):
STREAM-001 allocation-free resource/operation contract; STREAM-002 bounded CPU/CUDA
execution; STREAM-003 shared SSD driver; STREAM-004 canonical packing/sink;
STREAM-005 transport/recovery; STREAM-006 matched constrained measurements.
Specified source reuse, dependencies and correctness/resource gates. Immediate
next implementation is STREAM-001, then CPU/CUDA operation equivalence before
full driver integration. No runtime implementation was claimed or changed.

Proposed CUDA profile:512 MiB owned cap,64 MiB payload tiles, up to four device
buffers (256 MiB),128 MiB pinned host staging included within4 GiB native host
pool and8 GiB process RSS target. Context/driver device memory is additional;
minimum VRAM/transfer costs/speedup unmeasured. These design targets grant no
resource admission. Existing host-backed CUDA still retains full host arrays and
uses narrow arithmetic; it needs adaptation, not a constructor flag change.

Verification: model/self-checks passed; all per-s SSD/network/CPU-warning-baseline
rows identical to previous model; only backend design metadata added.392 local
README/reference/report links/anchors resolved; git diff --check passed. README
checked/updated. No numerical code changes, GPU execution, new jobs, scheduler
polling, downloads or external publication. Raw caches/profiles retained.
