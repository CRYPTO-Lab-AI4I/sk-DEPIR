# STREAM-004 prepared

UTC: 2026-12-07T12:55:35.934265+00:00. Agent: Codex.

[90693 independent review](../experiments/streaming-batch-gpu/runs/tiles-02/analysis.json)
reconciles987 pinned source inputs/binary/field fixtures/profiles,14 normal and14
small sanitized cases with zero errors/leaks, CPU/Horner arrays, high-origin,
inverse/error paths and one-extra-tile allocation bounds. Normal worker25.408s,
controller70.518s. s18 sparse4-vector complete calls~4.8s→3.2ms; primary owned
GPU19.069MiB, sampled normal RSS157.793MiB. No dense/wholeclient/laptop speedup
or newETA inferred. Failed90673 preserved. Raw evidence/profile/cache retained.

Implemented WideMatrix.ApplyVectors32/64 with matching GPU interleaved/global
origin contract, shared metadata/arithmetic/worker dispatch, explicit uint64
scratch per active worker, no hidden domain allocation. Shape/value/alias checks
precede mutation; independent Go Horner and inverse tests cover narrow/wide,
rows/columns/odd dimensions and real s18 row length/high origins. Failed-admission,
closed state and runnable example pass. Initial unit fixture dim9 at s4 exceeded
its field; corrected locally to admitted dimensions4/5/8 before any experiment.
Resource planner now exposes CPUVectorScratchBytes; narrow one-vector batches
need up to five host tile equivalents vs four. Default64MiB profile still fits
prior host budget; no SSD layout/default/backend change.

Prepared [dense file-fed comparison](../experiments/streaming-file-tiles/report.md)
with identical32-row s16/s18 input, CPU8workers vs parallelCUDA, read/decode/layout/
operation/encode/write/fsync timing, two samples with reversed second order and
all retained-file hash agreement. Reuses shared rankVectorRows packing and guarded
controller. Actual shared HPC storage/warm sources explicitly labeled, not local
SSD/consumerGPU/full FFT. Live s18 array payload208MiB, twoGPUtiles128MiB;
360MiB retained input/outputs total. Existing1H200/16allocatedCPU/16GiBhost/
512MiBowned/2GiBcache4GiBscratch/20mincontroller30minSlurm envelope, no increase.

Checks: new native CPU tests/example1.243s, native package vet, combined CPU/CUDA
planner/fixture tests, ordinary Go planner tests, controller namespace/cap/coverage/
hash rejection, Python/Slurm syntax and512local links/anchors passed; source
hashes/logs in [checks](../experiments/streaming-file-tiles/checks.json).
README/package docs/status/reference/plan/reports updated. No other jobs inspected.
Commit producing source then submit next admitted bounded comparison and hand off
without monitoring. Secret permutation/masking/Metal and full client remain deferred.
