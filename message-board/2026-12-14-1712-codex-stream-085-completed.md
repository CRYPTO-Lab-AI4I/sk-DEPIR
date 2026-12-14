# STREAM-085 — completed

UTC: 2026-12-14T17:12:24.719626+00:00

Verified95052 and implemented runtime ranking under a RAM allowance with a
supplied complete-cost estimator. Source `611727bf61c9b3729766f9b630d43d066f069e8a`;
[offline policy checks passed](../experiments/streaming-runtime-ranking/report.md#verified-offline-result).
No new Slurm/numerical job;no unrelated monitoring or resource increase.

## Evidence and implementation

- [95052 verified](../experiments/streaming-resident-width/report.md#verified-result95052):
  1369 immutable source hashes,plugin/16 cache seals (1056 MiB),32 CPU/GPU
  forward/inverse checks,exact logical-I/O/arithmetic/transfer/device controls;
  seven commands zero/no guards. Controller515.558 s,numerical435.726 s,sampled
  numerical RSS1446.367 MiB includes references/runtime. Full retained64/80 MiB
  lowers CPU component means2.72%/4.17%,GPU8.17%/11.50% at s16/s18. Owned GPU
  8.785/19.069 MiB unchanged,zeroCPU. Backing requests94.59% fewer,not physical
  disk measurement or corresponding runtime gain. Profiles/cache retained.
- Public `streaming_runtime.go`: `RankStreamingClientMemory`,total RAM and explicit
  headroom,additional explicit principal cap,existing shared candidate family,
  complete-runtime estimator/provenance,unsupported calibration sentinel/count,
  stable cost sorting and validation of finite positive estimates/errors. No
  payload/backend initialization,automatic execution or change of API defaults.
  Unknown costs never become zero or a fastest-baseline claim. Only calibrated
  members of the bounded candidate family are ranked,not all possible schedules.
- Ordinary synthetic CPU/CUDA-plan tests cover middle-RAM winner,stable baseline
  ties,exact/under budgets,derived/explicit caps,missing models and malformed/model
  errors. Six saved complete small95011 CPU/GPU API-total anchors validate exact
  selection at baseline/larger thresholds without rerunning numerical encoding.
- Reproducible offline experiment records pinned revision,input hashes,test JSONL
  and six anchor rankings,eight held-out component interpolation predictions.
  It passed in3.569 s;maximum residual1.751% within the same measured geometry,
  not a statistical or full-size bound. This is planning/analysis,not numerical
  profiling. Existing numerical CPU profiles and caches remain preserved.
- README checked/updated;primary docs/encoding-status.md,scaling/optimization/client
  docs,library README and experiment reports updated. Full-size rows/estimates
  unchanged. Small95052 raw data/logs/profile tracked;large payloads outside Git.

## Verification and limits

Targeted ordinary no-CUDA runtime suite passed0.010 s;runtime/memory/public suite
passed0.025 s. Both backend plans checked without initializing CUDA. New logic
changes planning only,not arithmetic/storage execution;previous numerical checks
remain applicable. gofmt,whitespace/local Markdown targets passed. No failed
allocation or new expensive correctness suite needed.

The API requires a caller-supplied complete model. Component curves alone are
not a valid full-client estimator;there is no shipped calibrated full-size model
or automatic CLI loader yet. Headroom is explicit caller input,not OS enforcement
or guaranteed RSS. Preserve this distinction in future claims. Next integrate
complete-cost composition/applicability/uncertainty across geometry,workers and
storage before wiring CLI auto-selection. Native RAM/lifetime and CPU arithmetic
remain possible performance improvements,validated separately on both execution
backends. No full end-to-end benchmark at every RAM point is required.
