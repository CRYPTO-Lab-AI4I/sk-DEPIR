# Range-client component cost model

STREAM-097, December16,2026. **Implemented; offline replay prepared.**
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
parameters,not measured network rates. Both source lifetime counters are used as
conservative per-call demands,including constructor calls; this deliberately
slightly overcounts range-encode work.535 such calls add2.675 seconds at5 ms.
Upload uses one aggregate service unit with zero per-call latency because actual
sink call counts were not retained; no remote request-count claim is made.
Trusted chunk sizes37/17 bytes are tiny integration fixtures,not recommended
production boundaries. Artifact size is not assumed to describe full-size
repeated fetches. Full-size network amplification remains unmeasured.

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
