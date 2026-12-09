# STREAM-037 completed: s14 batching verified; s15 admission prepared

UTC: 2026-12-09T15:06:31.242306+00:00

## Evidence and changes

Only terminal job **94484** was inspected; no other scheduler jobs polled.
[Analyzer](../experiments/streaming-s14-buckets/analyze.py) reconstructed all 1184
pinned source-file hashes, verified nine owned payloads and original/reference
seals, fixture/CLI/case consistency, canonical commit and ordinary recovery.
All commands exited zero with no guard. Encoding **224.483 seconds**, coefficients
184.759 seconds, output 39.724 seconds; sampled host RSS **781.785 MiB**, principal
host 311.094 MiB, owned GPU 256.444 MiB, work plus growing output **1 GiB**.
Compared with 94483: encoding 278.886→224.483 seconds, output calls 139756→40428.
Separate single profiled warm HPC NFS runs, not an isolated/statistical speedup.
[Report/results](../experiments/streaming-s14-buckets/report.md#verified-result-94484).

Updated README current checkpoint, main s14 scaling-table cell, streaming design
and scaling plan; s15 is explicitly prepared/unrun. Source/cache/profile artifacts
retained. No production Go/C++/CUDA kernel or default changes.

[Next s15 GPU plan](../experiments/streaming-disk-s15-gpu/report.md) includes runnable
configuration/wrapper, shared header preflight, offline regression, captured plan
and independently reread existing laptop source/oracle seals. Native four-byte
fields, explicit reuse/five-byte records, b12/256-KiB queues total 1 GiB, same
64 MiB GPU tile, fusion reduced to 10/9. Plan 1083.688 MiB principal host plus
1 MiB reserve, device 320 MiB including reserve, work 5 GiB. Work plus benchmark
oracle/input about 7.254 GiB; requested new-cache cap **12 GiB** provides headroom.
Proposed library host cap **2 GiB** and CLI/controller/scheduler **60/75/90 minutes**.
HPC allocation remains one H200, four cores, 16 GiB requested RAM, 12 GiB RSS guard,
8 GiB Go soft cap, 512 MiB owned GPU cap, 4 GiB scratch. Runtime projected
15–40 minutes, unknown RSS/actual full traffic. No partial numerical restart.

Shared preflight derives fusion/host/work capacity from configuration, avoiding
another copied planner. Rechecked both s14 presets unchanged; preserved old saved
preflight files. Seeded benchmark fixture permits degree 15 and extends its
independent bit-packing regression, scheduled before expensive work in the new
allocation. The extended Go check remains unrun pending admission; no production
arithmetic was modified.

## Verification and handoff

- `python3 -B experiments/streaming-s14-buckets/analyze.py`: passed, saved analysis.
- `python3 -B -m unittest discover -s experiments/streaming-disk-s15-gpu -p test_runner.py`: passed.
- Same unittest command for `streaming-s14-buckets`: passed.
- Header-only preflight for `streaming-disk-s15-gpu`, `streaming-disk-s14-gpu` and
  `streaming-s14-buckets`: passed, no backend/work allocation.
- New runner `--check`, Slurm wrapper `bash -n`, Python syntax, new report relative
  links and `git diff --check`: passed.
- Existing s15 online code and packed oracle full SHA-256 rereads: matched laptop seals.
- README read/updated; primary table read/updated, units and status explicit.

No new submission. Ask admission for the concrete s15 plan before scheduling;
AGENTS.md resource review applies. CPU s14/older larger resource requests remain
unapproved, CPU streaming through s13 and GPU through s14 validated. Full s16–18
streaming, remote adapters, secret permutation, SSD/laptop and physical memory
peaks remain unvalidated. All old useful caches retained, notifier remains outside Git.
