# RAM-budget runtime ranking

STREAM-085, December14,2026. **Offline policy validation passed.**
[Runner](run.py), [ranking API](../../encoding/liftrs-shared/streaming_runtime.go),
[ordinary tests](../../encoding/liftrs-shared/streaming_runtime_test.go),
[historical complete anchors95011](../streaming-memory-client/report.md#verified-result95011),
[verified larger component curves95052](../streaming-resident-width/report.md#verified-result95052).
Result records pin execution source revision,commands and input hashes. No Slurm
allocation,new numerical encoding or GPU execution is needed for this policy check.

## Implementation and test boundaries

`RankStreamingClientMemory` derives a principal-buffer cap from a user RAM
allowance minus explicit headroom,also preserving a smaller existing explicit
cap. It enumerates the shared feasible tile/fusion/retention family and calls a
supplied complete-runtime estimator. Sort available predictions by seconds with
stable ties;unavailable calibration is counted and omitted. No model or invalid
budget is an error. Empty calibrated set remains empty;missing predictions never
become zero cost or evidence that the baseline is fastest. Invalid/nonfinite/
nonpositive costs or missing provenance and other model errors reject ranking.
No automatic execution or CLI model-loading policy is enabled. Both ordinary CPU
and optional CUDA plans are available without CUDA initialization.

This mechanism is independent of the model. A supplied model must include source
verification,setup/load,encoding,output and persistence within a documented timing
boundary,hardware/storage/workers and uncertainty. Only configuration candidates
from the shared bounded family are compared;not every possible algorithm. Principal
RAM admission is not a hard process-RSS limit. Headroom is caller supplied,not a
measured guarantee. Existing faster fitting paths and explicit overrides remain.

Tests first use synthetic costs to make a middle RAM point fastest;the ranking
must follow cost rather than largest fit on CPU/CUDA plans. They cover exact RAM
boundaries,explicit caps,stable ties,missing calibration,malformed estimates and
model-error propagation. Actual historical95011 complete s10 measurements then
supply exact configuration costs:baseline,larger tile,larger tile+fusion for both
backends. These are replayed API-total latency predictions,not new timings. Model
keys match all options except admission cap,which does not change arithmetic;
unsupported retention/layout/worker/shape combinations stay unranked. Budgets:
minimum baseline cap,one byte below larger-plan minimum,exact larger minimum;
16-MiB synthetic headroom added for this policy test only. Expected selected
configuration baseline/baseline/fused,independently checked against feasible anchors.
This does not prescribe16 MiB runtime headroom for a real deployment.

## Component interpolation check

From95052's already verified s16/s18 dimension24 curves,hold out quarter/half
retention and linearly interpolate their complete-transform seconds from zero/full
retention separately for each width and CPU/GPU backend. Record signed relative
prediction error,not a pass threshold that disguises an inaccurate model. Eight
held-out points;one forward/inverse mean each,profiled warm HPC NFS. Matching
geometry only;this does not validate global32/36 scaling,worker scaling,statistical
uncertainty or whole-client setup/output. Those component curves are deliberately
not installed as a complete-client estimator.

## Reproduction and resource boundaries

```sh
python3 -B experiments/streaming-runtime-ranking/run.py
```

Run from a fresh `runs/offline-01` namespace. Ordinary Go1.27.3/no-CUDA tests use
two Go workers,existing `/tmp/sk-depir-go-cache`,15-second test/25-second controller
command cutoff. Prior targeted invocation took3.5 s including cached build and
0.010 s tests. Expected under30 s;no long-job monitoring or repeated numerical
profiling needed. This is planning/analysis,not a numerical latency benchmark.
Result at `runs/offline-01/results.json`,test JSONL/stderr alongside;all small
inputs/results tracked and hashes retained. Source/header fixtures are existing
saved files;no large preprocessing payload scan or cache deletion.

Next: calibrate complete cost composition across supported geometries/workers,
then wire a reviewed model into CLI selection. Current complete anchors are small
s10 only;component data for s16/s18 does not establish a full-size cost model.
No full-size runtime/default/feasibility estimate changes from this policy test.


## Verified offline result

[Results/input hashes](runs/offline-01/results.json),
[ordinary test JSONL](runs/offline-01/ordinary-tests.jsonl),
[stderr](runs/offline-01/ordinary-tests.stderr.log). Source
`611727bf61c9b3729766f9b630d43d066f069e8a`;elapsed3.569 s,ordinary command zero.
Four test groups passed including six real-anchor selections and eight held-out
component predictions. No numerical encoding,GPU execution or Slurm job launched.

| Historical complete anchors replayed | Principal cap15.238 MiB | One byte below21.238 MiB | Principal cap21.238 MiB |
|---|---|---|---|
|CPU|baseline,9.855075 s|baseline,9.855075 s|larger tile+fusion,9.195706 s|
|GPU-assisted|baseline,8.512515 s|baseline,8.512515 s|larger tile+fusion,8.451162 s|

These are saved profiled95011 complete API-total times,not newly measured runtime.
The offline policy test adds16 MiB artificial headroom to each principal cap;it
does not model actual small-client RSS. At the larger cap,3 configurations have
anchor costs and9 remain uncalibrated;the selected result is best only among
known candidates. Unsupported retention schedules were not silently treated as
fast or assigned component-only costs. Synthetic middle-point and tie tests also
passed,so the policy does not simply choose maximum RAM.

Within each95052 exact-geometry curve,zero/full-retention interpolation predicted
held-out quarter/half means with maximum absolute error **1.751%** (s16 GPU quarter).
CPU maximum0.669%;s18 GPU maximum0.530%. These are screening residuals on single
forward/inverse means,not a confidence bound or validation at larger dimensions.
This supports a simple local interpolation ingredient;it does not supply setup,
output,worker/shape scaling or complete full-client costs. No full-size automatic
model,CLI selection,default or s18 ETA change is justified by this offline result.


## Independent phase replay (offline-02)

[Results/input hashes](runs/offline-02/results.json),
[test JSONL](runs/offline-02/ordinary-tests.jsonl). Source
`30b6d2ef337bc043f48dea07988025dd8510ab3a`,elapsed0.886 s,command zero.
Six historical95011 complete-anchor budget selections,eight same-geometry component
interpolation checks,two95580 real-model replays and synthetic asymmetric optima
passed. On each backend,independent retention combinations expand model-supported
candidates4→16,with32 tile/fusion alternatives outside calibration. Both original
selected configurations and API forecasts remain identical. These16 are model
interpolations/compositions,not16 separately measured complete encodings.
No new numerical or GPU run. Synthetic CPU/CUDA tests select a prefix-zero/full-
retained optimum and preserve explicit floors,so ranking can exploit asymmetric
cost curves without tying the phase fractions together. `--name` now selects a
fresh offline namespace;default prior namespace is preserved and never overwritten.
