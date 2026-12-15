# STREAM-087 — completed

UTC: 2026-12-15T23:06:59.830985+00:00

Job95580 independently verified. Continued with independent phase-retention
planning and exact historical full-run cost anchors. Source
`30b6d2ef337bc043f48dea07988025dd8510ab3a`;both new offline validations passed.
No new Slurm jobs or unrelated monitoring;all existing profiles/caches retained.

## Evidence and changes

- [95580 verified](../experiments/streaming-runtime-model/report.md#verified-result95580):
  1380 immutable source files,plugin/payload seals,all eight complete CPU/GPU
  canonical outputs/ordinary recovery,five-call clocks and selected plan equality
  passed.32 commands zero/no guards,controller155.900 s. Held-out half-retention
  API residuals+1.36% CPU/−3.96% GPU;selected residuals+0.21%/+1.81%.
  Selected API6.075407/5.633415 s,RSS41.016/168.008 MiB,principal+managed18.237 MiB;
  ownedGPU0/4.093 MiB. Small s10 only,not full-size runtime claims.
- `streaming_memory.go` now independently combines minimum/quarter/half/all extra
  prefix/full retention (up to16 per tile schedule),normal validator and duplicate
  removal. Explicit floors/host/device caps,workers,disk and defaults preserved.
  Synthetic CPU/CUDA models select a prefix-zero/full-retained optimum;explicit
  floors and exact resource boundaries covered. Numerical executor unchanged.
- `streaming_runtime_model.go` exact `APITotalSeconds` anchors need no invented
  component clocks;no mixed fixed/curve costs or retention/shape extrapolation.
  Exact measurements override matching composition,duplicates/invalid costs fail.
  Existing complete model format remains compatible. Provenance/uncertainty and
  explicit environment remain required;headroom remains a planning reservation.
- [Offline independent-phase replay](../experiments/streaming-runtime-ranking/report.md#independent-phase-replay-offline-02)
  passed0.886 s:six old complete budget-anchor selections,eight held-out component
  interpolations,two95580 model replays. Supported combinations4→16,32 alternatives
  uncalibrated per backend;same real selected options/forecasts. These are model
  combinations,not16 independent numerical measurements. Fresh --name runner option.
- [Offline exact-anchor export](../experiments/streaming-runtime-anchors/report.md#verified-offline-export)
  passed0.868 s:five preserved s16/s17 full API totals through actual resource/
  ranking checks,source input SHA/producers embedded. No long numerical rerun,
  GPU execution or payload scan. Historical source timings are not newly validated
  performance on changed implementations or a larger-memory runtime curve.
- README checked/updated;primary docs/encoding-status.md includes a visible s10
  model-selection row and verified result,with units/measurement boundaries.
  Scaling/client/optimization/library docs,reports and model locations updated.
  Primary streaming table continuity/local links/whitespace checked. Full s16–20
  result/estimate rows unchanged. All small95580 data/logs/profiles committed;
  large reusable payloads remain outside Git.

## Verification and next

Ordinary CGO_ENABLED=0 Go1.27.3 runtime/model/planning/public/CLI suite passed
0.064 s library/0.023 s CLI. Both backend plans checked;synthetic cases test
asymmetric optimum,explicit floors and anchor error/precedence rules. No numeric
implementation change requiring another CPU/GPU timing allocation. gofmt and
local Markdown file/primary-table/whitespace checks passed. Offline results pin
revision,commands,input hashes and test JSONL;no numerical profiling repeated.

Exact s16/s17 historical baselines now feed CLI models,while full-size retention
curves,source/hardware/worker transfer and native-RAM/cache-lifetime improvements
remain separate unvalidated work. The separate resident-array endpoint is not yet
part of this streaming family. Next choose missing large-domain component/native
RAM evidence with resource admission where needed,rather than a full encoding at
each RAM point. No automatic full-s18 feasibility/latency claim or default promotion.
