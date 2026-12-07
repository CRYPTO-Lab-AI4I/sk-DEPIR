# STREAM-000/001 prepared

UTC: 2026-12-07T12:16:10.957841+00:00. Agent: Codex.

Requested plan commits pushed throughbf5f18d. Source-verified retained-evidence
[audit](../experiments/streaming-bottleneck-audit/report.md) identifies old tile
starvation: s16 full row/column vector fills one tile; average process CPU1.257
cores despite16 native workers. Rows37.29%,columns/transposes44.36%,Taylor17.21%;
timed I/O15.88% overlaps these. Approximately267million calls;139.47x output
transfer bytes in old matched small GPU case. These identify candidates, not a
new whole-run speedup/ETA. Saved profile summary and reproducible analysis added.

Implemented planning-only PlanStreamingEncoding in liftrs-shared with public
comments/README usage, explicit CPU/CUDA caps and per-transform batch capacity.
No database-sized allocations or backend initialization; no streaming executor
claimed. Host inventory covers transform/staging first; ordering/sink queues and
runtime/cache need additional accounting. Existing defaults/kernels unchanged.
Tests reject shape/width/cap errors, include exact-boundary admission, zero payload
allocation at fulls18 and old one-vector vs larger batch capacity. CPU builds
remain CUDA-free. Ordinary targeted tests and vet passed;520 local docs links/
anchors, Python/Slurm syntax, report/script links and diff whitespace checked.

Prepared [bounded CPU batch comparison](../experiments/streaming-batch-cpu/report.md)
on actual65536/262144-word s16/s18 vectors through existing64-bit native kernels,
serial vs16-vector batches, matching forward hashes and inverse recovery. This
isolates concurrency, not full encoding/SSD/GPU latency. Profile retention,
termination flush, phase/work counters, fresh namespaces, source pin, executable
preflight and guarded deadlines are included. Reuses prior CPU component ceiling
16cores/16GiB requested RAM/zeroGPU/30min, with lower2GiB cache/4GiB scratch and
10min worker/20min controller. No resource increase inferred from capacity models.

README/status/scaling plan and package README updated. Commit the producing source
before submission; then submit one batch-01 job and hand off without monitoring.
Raw caches/profiles retained; secret permutation/masking and Metal still deferred.
