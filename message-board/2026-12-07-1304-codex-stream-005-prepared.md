# STREAM-005 prepared

UTC: 2026-12-07T13:04:13.570894+00:00. Agent: Codex.

[90698 review](../experiments/streaming-file-tiles/runs/dense-01/analysis.json)
verifies995 pinned source inputs, profile and360MiB retained file hashes; all
CPU/CUDA/repeat outputs identical. Complete dense32-row s18 tileCPU2.139–2.348s,
CUDA0.444–0.470s including read/decode/layout/operation/encode/write/fsync.
WorkerRSS588.160MiB; retained GPU131.069MiB; controller78.264s. GPU objects stay
alive duringCPU samples, so retaineddevice field is not a CPU requirement.
Warm NFS/first-touch/lazy allocation scope, no fullFFT/client/SSD/laptop ETA.

Optimized shared rankVectorRows packing via32x32 skewed local transpose block.
Contiguous source/destination runs replace repeated long-strided revisits; no
math, coordinate/order, full buffer/thread pool or file/GPU traffic changes.
Extra4.125/8.25KiB is exposed as LayoutScratchBytes in resource plan. Independent
coordinate/tail/width/rank-matrix inverse tests and experimental scalar agreement
pass. Original scalar traversal retained only in test fixture for matched timing.

Next [layout comparison](../experiments/streaming-file-tiles/report.md#matched-layout-follow-up)
uses scalar/blocked xCPU/CUDA x2 reversed repeats with exact output hashes,
backend-call time vs layout/allocation/notice overhead and complete I/O boundaries.
648MiB retained data within existing2GiB cache; same1H200512MiB-owned/16CPU16GiBhost/
30min ceiling. No runtime improvement claimed until measured; retain/revise
faster traversal if new one loses. No full-size admission.

Checks: ordinary and combined CPU/CUDA blocked/rank/planner/scalar-agreement
tests, combined vet, controller coverage/hash/namespace/cap rejection and
528local documentation links/anchors/Python syntax/diff whitespace pass. README,
package docs, maintained results/plan/report updated; raw90698 outputs/profile
tracked. Existing kernels/default backend choice/cache/profile retention preserved.
Commit producing source and submit one fresh layout-01 comparison; no monitoring.
