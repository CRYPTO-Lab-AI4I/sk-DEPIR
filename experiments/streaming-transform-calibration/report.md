# Verified transform calibration import

STREAM-099,December16,2026. **Prepared offline import; no encoding job.**
[Runner](run.py), [component API](../../encoding/liftrs-shared/streaming_transform_model.go),
[unit tests](../../encoding/liftrs-shared/streaming_transform_model_test.go),
[offline replay](../../encoding/liftrs-shared/streaming_transform_replay_test.go).
Source curves:[95052](../streaming-resident-width/report.md#verified-result95052)
and [96202](../streaming-memory-spectrum/report.md#verified-result96202).

## Boundary and use

Export six `StreamingTransformCalibration` JSON objects:CPU/GPU for s16/dimension24,
s18/dimension24 and s18/dimension25. Each binds canonical field,dimension,workers,
backend,representation,in-place layout,tile/vector/fusion/read schedule and explicit
environment. Points contain measured complete forward/inverse seconds including
cache preload,dirty flush and fsync. Setup/oracle excluded. Environment/provenance
pin source revision,HPC hardware/four workers and warm NFS;no hardware probing.
Serialized per-transform cache only;no persistent/native-word workspace or read-ahead.

Estimator validates geometry/curve order/extent/durations and snapshots points.
Requests interpolate between measured RAM capacities only for identical shape;
unknown field/domain/workers/layout/capacity stay uncalibrated. It does not choose
allocation or establish RAM feasibility;client admission still owns those checks.
`file-transform` boundary cannot be passed directly as `range-encode` or `api-total`.
A complete forecast must add all applicable prefix/full transforms,preparation,
products,setup,output,source verification,upload and commit exactly once. Pipeline
cache lifetime requires its own measurements rather than independent FFT curves.

## Methodology and reproduction

```sh
python3 -B experiments/streaming-transform-calibration/run.py import-01
```

Reverify source/plugin/payload/profile/oracle seals of both original jobs. Export
all four measured points per geometry/backend and literal source/evidence digests.
CUDA-free Go test replays48 exact measured direction/capacity values;hold out
quarter/half values and predict them from endpoints,reporting24 residuals. Errors
are observed fixed-order single-sample residuals,not confidence bounds. Model-only
code checks both backends without repeating native/GPU execution or a full encoding.

HPC development CPU,two Go workers,Go1.27.3,no GPU/Slurm allocation/network.
Evidence checks usually about10 seconds;warm model tests a few seconds. Per-check
20-second/test-command25-second limits and15-second test timeout prevent unbounded
local work. Original expensive caches/profiles remain retained;no new numerical
profile is meaningful for interpolation arithmetic,so reuse linked original
profiles and record this exception. Generated models,source seals,tests and
residuals go under `runs/import-01/`,with exact implementation revision/commands.
No encoding performance improvement is measured by this import.

These component curves increase reproducible evidence coverage;they are not a
universal fastest-client model or s18 runtime estimate. Broader numerical projections
must state geometry/cache/lifetime assumptions and uncertainty and retain historical
complete CPU/GPU endpoints. No new full end-to-end benchmark or slower-default
promotion is proposed. Generic upload remains caller-owned.
