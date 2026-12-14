# STREAM-083 — handoff

UTC: 2026-12-14T16:46:15.660498+00:00

Implemented explicit RAM-retained intermediate storage, committed as
`bd16455686c1bad3d58ec400d21eb9d91c5d4c35`, and submitted bounded CPU/GPU
comparison **95050**. [Report/runner/receipt/results](../experiments/streaming-resident-memory/report.md#submitted95050).
No job monitoring. Authorized completion notifier is registered outside Git.

## Changes and rationale

- Shared `streaming_resident.go` cache and file-region/native/packed routing keep
  a serialized private prefix in RAM across FFT stages. Remaining bytes use the
  existing file path; arithmetic and CPU/GPU schedules stay shared. Mutex protects
  read-ahead ownership; final dirty flush/errors propagate. Stats distinguish cache
  traffic, backing requests, initial load/final flush. No physical-disk claim.
- Public tile/planner/CLI `ResidentBytes` / `-resident-bytes`, zero old behavior,
  host admission/clamping, source-bound nonzero options. Effective bytes are extra
  principal RAM, not total-RSS headroom. No device or file-capacity saving.
- API/CLI, cache/short-I/O/flush/bounds/packed-slot/error/admission/ordinary recovery
  tests and CPU/GPU fixture/controller. Historical verifier default preserved.
- [Revised plan](../docs/streaming-optimization.md#ram-budget-driven-execution-stream-083)
  selects runtime under RAM from component cost curves and existing endpoints;
  full encoding at each point is unnecessary. Prepared full s16 jobs deferred,
  no submission/resource increase. Worker-count confounding recorded explicitly.
- README checked and updated; docs/encoding-scaling.md, encoding-status.md,
  streaming-client.md and library README reflect current scope and pending job.

## Verification

Ordinary CGO_ENABLED=0 Go1.27.3 targeted library/CLI suite passed0.044/0.003 s:
resident/cache/packed fields/read-ahead/spectrum controls, public planning/recovery,
source-binding changes and CLI override/reset/dry run. Two new controller tests,
two existing vector-limit controller tests, legacy verifier and selector check
passed. Shell syntax, gofmt, git diff whitespace and local Markdown file targets
passed. Immutable source snapshot1365 build inputs, tool/executable/fresh namespace/
free-space and exact Slurm preflight passed. Local link-check script initially
needed whitespace trimming for existing multiline links; corrected check passed.
Controller fixture initially lacked an old optional metadata key and quick regex
selected the numerical profile; fixed and regression-checked before submission.
No failed allocation or numerical result claimed.

## Remaining work

Native CPU/GPU oracle/inverse and focused ordinary race checks run inside95050;
results, logs, resources and profiles must be verified after its terminal notice.
Fixed s18-field dimension22/four-worker0/5/10/20-MiB curve includes preload/flush.
This first cache ends at each FFT and retains backing file extents. It is not a
whole-pipeline resident pool, automatic fastest selector, hard process-RSS limit,
full s18 encoding or measured speedup. Follow the plan: interpret backing I/O and
complete costs, extend lifetimes/pooling as justified, calibrate hardware/backend/
worker-aware cost selection with explicit override/fallback and headroom. Preserve
CPU-only and optional GPU correctness/runtime evidence and faster fitting paths.
