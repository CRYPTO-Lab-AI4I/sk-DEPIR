# Range-client component cost model

STREAM-097, December16,2026. **Both offline replays passed; analytical source demand matches saved CPU/GPU fixture counts.**
[Runner](run.py), [model](../../encoding/liftrs-shared/streaming_range_model.go),
[ordinary arithmetic/validation tests](../../encoding/liftrs-shared/streaming_range_model_test.go),
[CPU/GPU evidence replay](../../encoding/liftrs-shared/streaming_range_model_replay_test.go),
[verified execution evidence95805](../streaming-range-policy/report.md#verified-result95805).
The runner records exact revision,command,evidence digest and generated forecasts.

## Model and boundaries

Version1 `range-encode` model binds environment,code header,all numerical options
except host admission cap,and verification chunk sizes. Nontransport seconds
include backend setup,arithmetic,private workfile I/O and packing. Add separate
serial costs for code fetch/verification,message fetch/verification,provisional
sink Writes and Commit. Each service costs payload bytes/effective bytes per
second + synchronous call count * per-call seconds. Fetch rates include chunk
verification; do not charge its hash twice. Upload Write calls are not necessarily
remote requests. There is no overlap or storage-specific commit protocol.

Zero throughput for nonempty traffic means uncalibrated. Invalid/duplicate cases,
nonfinite rates/costs,incorrect output extent and forged host/work ledgers are
rejected. Only explicitly supplied cases are predicted; no worker,backend,domain,
chunk,cache-capacity or source-warm-state extrapolation. Pipeline native storage
can be modeled with its own cases without pretending independent transform curves
apply. Measured residuals and microbenchmark projections require provenance and
uncertainty. Local checksum/fsync API totals cannot stand in for remote fetch/commit.
The shared ranker already executes a selected fitting plan; no new encoder/default.

## Offline replay, not an encoding benchmark

Replay four successful95805 CPU/GPU low/high plans. Local residual = recorded
API total minus per-call fetch/hash,sink Write and Commit seconds. It still
contains setup and private I/O; it is not kernel time. Verified tiny s6 single
profiled observations do not calibrate s16–s18 or consumer hardware.

Assume100 MiB/s verified input service,20 MiB/s upload and50-ms commit,then compare
0 versus5-ms per synchronous source-call overhead. These are hypothetical scenario
parameters,not measured network rates. The initial replay uses source lifetime counters as conservative per-call demands,
including constructor calls. The updated replay uses the analytical cold-cache
source schedule below; both give535 calls for this fixture,adding2.675 seconds at5 ms.
Upload uses one aggregate service unit with zero per-call latency because actual
sink call counts were not retained; no remote request-count claim is made.
Trusted chunk sizes37/17 bytes are tiny integration fixtures,not recommended
production boundaries. Artifact size is not assumed to describe full-size
repeated fetches. Full-size network amplification remains unmeasured; the current deterministic
source schedule now has the explicit cold-cache forecast below.

For both backends and two RAM budgets,the model/ranker should keep serialized
low-memory and native high-memory choices; unknown schedules stay excluded.
No CPU/GPU encoding is run here. Existing95805 validates both actual backends;
new code changes cost arithmetic only,so ordinary CPU-only tests validate both
backend plans without an additional GPU job or full end-to-end benchmark.

## Reproduction and limits

```sh
python3 -B experiments/streaming-range-model/run.py replay-01
```

CUDA-free Go1.27.3 on HPC development CPU with2 Go workers; test timeout15 seconds,
command cutoff25 seconds,no Slurm allocation/GPU/network. Warm Go cache expected
well below30 seconds. Genuine s6 fixture is generated locally and checked against
saved headers; original95805 cache/profiles remain intact. New replay profiler
captures model/tests,not encoding latency; binary retained under
`.cache/liftrs/streaming-range-model/replay-01/`. Generated analysis/results/logs/
profile go under `runs/replay-01/` with literal revision and evidence SHA. Source
and evidence are committed separately. Planning arithmetic has no claim of
complete encoding-runtime or resource improvement; no broader benchmark required.

Next is extending measured numerical/traffic coverage across the RAM spectrum
using existing component profiles and verified endpoints,then exposing the shared
range policy through client configuration. Source manifests,transport buffers,
private scratch,durability,hardware availability and unknown regions remain
explicit. Upload stays generic; full-size remote ETA and s18 feasibility are not
established by hypothetical scenarios. No full end-to-end benchmark is proposed.


## Analytical input traffic

[Planner](../../encoding/liftrs-shared/streaming_range_traffic.go),
[ordinary read-pattern checks](../../encoding/liftrs-shared/streaming_range_traffic_test.go).
`PlanStreamingRangeInputTraffic` uses constant space/time and no source I/O:
P preparation reads its first K coefficients sequentially; the spectrum product
reads its section sequentially; packed-message preparation reads its bytes
sequentially after a possible tail-padding check. Both numerical backends share
these source passes. Internal FFT/workfile passes are separate and do not imply
repeated preprocessing downloads. Whole-chunk rounding,section boundary reuse,
partial tails and the single cached chunk are counted arithmetically.

Forecast starts cold,excludes constructor/header access and may overcount an
already warm first chunk. Retries,failed reads,concurrent reader use or a changed
schedule require a different forecast. Source manifests fix chunk boundaries;
no automatic rechunking. Byte-at-a-time,unaligned,ordinary and whole-object chunks
are checked against actual verified ReaderAt calls on both backend plans; header-
only s16–s20 arithmetic runs without allocating domain arrays. Large planning
examples use explicit4-GiB host caps/64-MiB tiles/4096 output buckets solely to
admit existing output metadata; no such allocation or capacity run is performed.

Updated offline replay uses this forecast for each of the four95805 plans and
checks agreement with saved source lifetime counters. Equality is fixture-specific:
its header shares the first P chunk,and cold planning replaces that earlier fetch.
Do not treat this coincidence as a general equality of per-call/lifetime counters.
Numerical residuals still come only from the verified tiny samples; this expands
traffic planning,not calibrated full-size numerical runtime or consumer throughput.
Initial `replay-01` remains unchanged and pinned to46e2f165; use a fresh name for
updated source. No additional encoding or GPU job is needed for this arithmetic.


## Offline result

Initial [replay-01](runs/replay-01/results.json),source46e2f165,uses explicit
constructor-inclusive counter demands. Updated [replay-02](runs/replay-02/results.json),
sourcec90b4a1b6931cea6e9531b2472894fd9ee3d3868,uses analytical cold-cache demands;
[source/plan forecasts](runs/replay-02/forecasts.json),
[tests](runs/replay-02/tests.log), [artifact seals](runs/replay-02/artifact-seals.json),
[profile](runs/replay-02/model.pprof). Both preserve eight CPU/GPU low/high forecasts
and choose the same two known modes. Updated six top-level tests pass0.055 s;
this is test-suite latency,not encoding. Complete focused library/CLI0.084/0.013 s.
Original95805 evidence reverified before each replay. No new Slurm/GPU job.

| Hypothetical s6 service | CPU low serialized | CPU high native | GPU low serialized | GPU high native |
|---|---|---|---|---|
|100 MiB/s verified input,20 MiB/s upload,50-ms commit,no per-fetch delay |1.222 s forecast |0.322 s forecast |1.791 s forecast |0.357 s forecast |
|Same,plus5 ms per input call |3.897 s forecast |2.997 s forecast |4.466 s forecast |3.032 s forecast |

These are calculations,not measured network or encoding times. Input demands535
calls/19,228 bytes match the four saved fixture lifetime counters under the
explained cold/header coincidence. The5-ms scenario adds2.675 seconds exactly.
Upload3072 bytes. Preserve local residuals separately and do not claim new speedups.
Replay retains the saved variants' explicit host caps,so candidate/unknown counts
can differ from95786-anchor execution enumeration; selected known modes remain
unchanged. No configuration lacking calibration is called optimal or free.

The library now accepts a total RAM/headroom/transport/disk budget,explicit compute
variants,and a range-specific cost model,and executes its best admitted calibrated
choice. Actual small CPU/GPU integration95805 passed. Practical full-size consumer
prediction still needs numerical/transport calibration for the deployment; this
is not automatic hardware discovery or a universally calibrated client. Continue
by importing existing numerical profiles/endpoint evidence into appropriately
labeled models and exposing configuration through caller integration. Storage-
specific upload remains intentionally deferred. No full-size benchmark is proposed.
