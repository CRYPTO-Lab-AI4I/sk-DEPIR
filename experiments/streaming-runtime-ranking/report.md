# RAM-budget runtime ranking

STREAM-085, December14,2026. **Prepared offline policy validation.**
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
