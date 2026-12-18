# Codec choices in complete RAM/runtime forecasts

STREAM-117, December 17, 2026 UTC. **Verified97028; all cohort/control/configuration checks passed.**
[Runner](run.py), [frozen-source invocation](invoke.py), [Slurm wrapper](run.sbatch),
[analyzer](analyze.py), [controller checks](test_controller.py),
[shared model](../streaming-complete-forecast/model.py),
[public planner/configuration replay](../../encoding/liftrs-shared/streaming_complete_forecast_test.go),
[local preflight](local-preflight.json).

## Purpose and evidence

[96928](../streaming-codec-client/report.md#verified-result96928) verifies the
explicit Go/native/native-decode policies on CPU and GPU, independent canonical
output, actual wide conversion and ordinary Go-only recovery. It does not
establish full-size timings. [96926](../streaming-union-codec/report.md#verified-result96926)
measures matched field17/18 union/clmul coefficient operators with actual private
byte I/O, cache and final flush. Native codecs reduce Taylor time but complete
rankings vary with unrelated transpose clocks. Price only matched Taylor ratios,
not those complete ratios; retain Go defaults and faster fitting alternatives.

The existing [forecast08](../streaming-complete-forecast/runs/forecast-08/summary.md)
remains the published reference until this job passes and its projections are
reviewed. No numerical encoding or new full database benchmark is proposed.

## Model and scope

For each field/backend/codec, sum both zero/partial-cache Taylor clocks and divide
native by Go. Require the exact field, backend, codec and cache observations;
missing coverage is unknown. A regression remains a penalty. Apply the ratio
only to the residual eligible Taylor phase after the existing cache-response and
union-transfer assumptions. This prevents charging both union and codec gains
against the original packed phase. Do not assign gain to rows, columns, transpose,
pointwise work, output, setup, network or GPU arithmetic. Codecs run on the host
for both backends. s16, native-file layouts, portable-only CPU and mixed snapshot
schedules have no matching codec evidence and retain their prior prices.

Keep three separate cohorts: Go, native decode+encode, native decode+Go encode.
Each spans s16–18, CPU compact/GPU compact/GPU native, RAM16/24/32/48/64 GiB and
10/20/30% headroom:135 scenarios per cohort. Codec transfer defaults to the explicit
hypothesis50%, with zero/full transfer sensitivities saved for each selected plan.
Union transfer50% and row/column native-work share50% remain separate assumptions.
These sensitivities are not confidence intervals or conservative runtime bounds.

Require the135-row Go cohort to reproduce forecast08 within1e-8 seconds. A fourth
native cohort at24 GiB with zero codec transfer must reproduce all27 corresponding
Go rows. Private storage and host ledgers must remain identical; unmeasured paths
must gain nothing. Public strict config load/rank round trips occur for every
exported family and CPU-only/CPU+GPU selection. Preserve16 variants/128 cost cases
per config; do not enlarge limits to enumerate codecs. Compare the three already
ranked fixed-budget cohorts and save30 explicitly projected recommendations with
all alternatives in `codec-selection.json`. Each points to its own self-contained
config; this is not an API default or a global hardware optimum.

Four CPU workers and one H200 describe the historical performance evidence.
The forecast computation itself uses **zero GPUs**. Existing transport assumptions
remain100 MiB/s verified fetch/upload,5 ms/fetch,50 ms commit, no overlap; RAM
headroom is20%(minimum2 GiB) for primary recommendations, transport reserve256 MiB.
No measured consumer GPU/network/minimum physical RAM claim is made.

## Reproduction, resources and persistence

```sh
python3 -B -m unittest discover -s experiments/streaming-complete-forecast -p test_model.py
python3 -B -m unittest discover -s experiments/streaming-codec-forecast -p test_controller.py
python3 -B experiments/streaming-codec-forecast/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0
sbatch --parsable --output=experiments/streaming-codec-forecast/slurm-%j.log experiments/streaming-codec-forecast/run.sbatch cohorts-01 --revision <full-commit>
python3 -B experiments/streaming-codec-forecast/analyze.py
```

Reuse the admitted CPU controller, reduced to four CPU cores and zero GPUs:
16 GiB requested RAM,12 GiB process RSS guard,8 GiB Go soft cap,2 GiB new retained
cache/4 GiB scratch,180 seconds per cohort within1200-second controller/
1800-second scheduler limits; no requeue. Expected1–3 minutes after allocation,
not a runtime bound. No resource increase. Planning allowances up to64 GiB are
metadata only and do not allocate those caches. Output/config metadata projects
below32 MiB plus frozen sources/Go build cache, within existing storage admission.

Freeze all build/model/invocation sources at a literal revision. Go and Python
model execution use that snapshot, while retained input evidence and the s18
canonical53-byte header remain on shared storage. Established evidence analyzers
use the shared Git/data tree; verify their executable source hashes against the
snapshot before/after each cohort. Prebuild the ordinary Go test binary with a180-second build deadline before
short metadata tests, avoiding an accidental25-second cold-compiler deadline.
Save all source/input/output hashes, complete
commands, sampled RSS, phase logs and completed-cohort count. The reused controller
flushes timestamped events and resource observations every30 seconds during long
commands; observations alone do not claim completed model work. Completed cohorts
survive later failures. No encoding CPU profile is collected because this is
metadata/model arithmetic, not an encoding optimization measurement; previous
numerical profiles/data remain retained.

Expected results: `runs/cohorts-01/`; frozen sources and reusable Go cache under
`.cache/liftrs/streaming-codec-forecast/cohorts-01/` and controller scratch paths
recorded in commands. Large prior source/code caches are read, never deleted.
Submit then yield; verify only after completion notice, without job monitoring.

## Local verification

Eight model arithmetic/matched-evidence checks passed, including wrong-field/
backend/codec/cache rejection. Go phase checks passed in0.003 seconds, including
residual-phase double-count prevention, exhausted phases, regression penalties
and mixed-snapshot exclusion. A24-GiB metadata-only preflight passed27 scenarios
and six combined exported-config strict replays. Controller checks and wrapper
syntax pass. Full Go/zero-transfer controls and three-cohort comparisons await
job evidence. These checks do not claim numerical or full-size speedups.

## Submission97028

[Receipt](submission.json), [source/scheduler preflight](submission-preflight.json),
expected [results](runs/cohorts-01/), [Slurm log](slurm-97028.log).
Frozen source24da3e6a8d52c7ac45d446f75552a24e896ea8f6 includes1539 executable inputs.
Before submission the actual frozen Python/Go invocation against separate shared
input evidence reproduced all27 forecast08 Go controls at24 GiB within1e-8 seconds.
Eight model checks, two controller checks, phase arithmetic, CLI/wrapper checks
and local27-row native-policy replay also passed. Submitted within existing
admission with zero GPUs; requested RAM16 GiB, four CPU cores. Retained metadata
is distinct from allocating16–64 GiB client caches. Notifier registered locally
outside Git; no post-submission scheduler/log monitoring. Full cohort/configuration
controls and any updated recommendation remain unverified until completion.

## Verified result97028

[Analysis](runs/cohorts-01/analysis.json), [controller](runs/cohorts-01/results.json),
[phase comparisons](runs/cohorts-01/comparison.json),
[30 explicit cohort recommendations](runs/cohorts-01/codec-selection.json),
[Go controls](runs/cohorts-01/runs/go/summary.md),
[native codec cohort](runs/cohorts-01/runs/native/summary.md),
[decode-only cohort](runs/cohorts-01/runs/native-decode/summary.md).
All1539 frozen source inputs,294 output seals and retained test-binary hash pass.
All432 scenarios,135 Go controls,27 zero-transfer controls and96 combined public
config replays pass; no resource guard fired. Controller84.993 seconds, sampled
peak RSS385.688 MiB during compilation; cohort commands at most83.875 MiB.
HPC allocation: four CPU cores,16 GiB requested RAM,zero GPUs. No client arrays,
encoding/GPU execution or new numerical performance measurement.

Under the existing50% native-row,50% union-transfer and50% codec-transfer
assumptions, the projected codec winner is native decode+encode for CPU s17/s18
and GPU s18; GPU s17 narrowly favors decode-only. Go controls remain available.
At s18, CPU compact projects69.14–72.66 hours, GPU compact23.56–26.62 hours,
GPU native-file28.02 hours across16–64 GiB RAM. Host/device/disk ledgers are
unchanged. These are conditional scenarios, not measured speedups or bounds.

The small nonmonotone CPU RAM curve exposes bounded-family coverage: a larger
budget changes its quarter/half/full cache samples and can omit a faster earlier
point. Next retain and compare known fitting configurations under the current
budget, preserving their prior principal caps and exact calibrated model keys.
This changes selection, not arithmetic or the measured cache-response evidence.
Keep Go defaults and the actual complete-run records unchanged.
