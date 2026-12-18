# Retaining calibrated configurations as RAM grows

STREAM-118, December18,2026 UTC. **Verified97030; CPU/GPU selected execution and forecast replays passed.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller checks](test_controller.py), [local metadata preflight](local-preflight.json),
[shared selector](../../encoding/liftrs-shared/streaming_range_selection.go),
[metadata/error regressions](../../encoding/liftrs-shared/streaming_range_selection_test.go),
[CPU integration](../../encoding/liftrs-shared/streaming_range_selection_cpp_test.go),
[CPU/GPU gate](../../encoding/liftrs-shared/streaming_range_selection_gpu_test.go),
[retained forecast replay](../../encoding/liftrs-shared/streaming_range_selection_forecast_test.go).

## Problem and implementation

[97028](../streaming-codec-forecast/report.md#verified-result97028) passes all
codec cohorts,controls and public configuration replays. The synthetic cache
response is noisy, and bounded cache search changes its quarter/half/full points
as available RAM grows. A32-GiB configuration can consequently be predicted faster
than a48-GiB one even when it still fits. Do not silently smooth measurements or
force additional cache; retain and compare the earlier known fitting plan.

`SelectStreamingRangeClient` compares1–16 trusted configurations through the
existing planner/ranker/model. Each keeps its prior principal cap and explicit
backend/worker/device/layout settings, while the current RAM/headroom/transport
budget and stricter old/current disk cap apply. The selected immutable client
uses those same settings for Rank/Encode. No interpolation, hardware probing,
backend initialization,source reads or principal arrays during selection. Invalid
models remain errors; unknown prices/rejections stay visible. The same environment
must match all inputs; callers supply only currently available compute choices.
Per-config16-variant/128-case limits remain. API defaults and arithmetic are unchanged.

This targets the fastest calibrated fitting choice among supplied bounded
families,not every possible cache size/hardware schedule. More RAM can help when
a calibrated faster configuration is supplied; it need not all be allocated.
If reserves shrink usable RAM or source reader shapes change,the former plan can
become infeasible/uncalibrated. Retain its exact keys rather than inventing a price.
[Public usage and limitations](../../docs/streaming-transport.md#retaining-known-fitting-configurations).

## Validation and timing boundaries

Ordinary-Go tests check CPU/GPU metadata, source-I/O exclusion, a faster384-byte
cache omitted by the larger budget's family, current RAM/headroom/disk, immutable
model/options, unknown costs,invalid configs and mismatched environments. These
synthetic capacities/headroom are arithmetic fixtures,not deployment budgets.

Replay the15 existing Go/native/native-decode ×16/24/32/48/64-GiB configs under
30 s16–18/CPU-only/GPU-available target budgets. Reuse shared metadata reader
ledgers,never pass them to Encode. Enforce admission, unchanged selected-client
replay, no slower prediction than the known same-budget choice, and preservation
of faster fitting prior points. Original97028 predictions remain saved separately.
Selection/model overhead is separate from projected encoding latency.

Run two tiny actual streamed encodings,one CPU and one CUDA. Both select the
smaller calibrated cache and must produce the independent scalar-Go canonical
bytes and one successful provisional commit. Verify Plan and prediction match
preview exactly. Save complete API/selection/encoding clocks,owned host/device
metadata and process RSS. Tiny times are validation costs,not full-size gains;
no new field arithmetic or kernel is introduced. Existing model-source and output
seals are checked before metadata replay. Profiling covers fixture/oracle/selection
and tiny encoding,not an isolated encoder benchmark. No full-size benchmark.

## Resources, logging and reproduction

Unchanged HPC admission: one H200,four CPU cores,16 GiB requested RAM,12 GiB RSS
guard,8 GiB Go soft cap,512 MiB owned device cap(context extra),2 GiB new retained/
4 GiB scratch,1200-second controller/1800-second scheduler,no requeue. Metadata
command deadline120 seconds with90-second Go test; tiny gate45 seconds.
Expect2–4 minutes after allocation,mostly the existing native/CUDA build,not a bound.
The16–64-GiB plans allocate no corresponding caches. Tiny actual cache is384 bytes
plus the established staging/backend reserves. Selection adds bounded model/ranking
metadata covered by runtime headroom; exact overhead at full model limits is not
measured. No new transform/I/O/recomputation/disk layout or hidden runtime penalty.

Reuse validated frozen-source/controller guards,preflight and incremental results.
Save timestamped phase/count updates and30-second resource observations; observations
without completed work are not progress. All30 metadata cases and both backend
results flush as completed. Keep prior profiles/preprocessing; register the ignored
notifier and yield without monitoring after submission.

```sh
python3 -B -m unittest discover -s experiments/streaming-config-selection -p test_controller.py
python3 -B experiments/streaming-config-selection/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-config-selection/slurm-%j.log experiments/streaming-config-selection/run.sbatch selection-01 --revision <full-commit>
python3 -B experiments/streaming-config-selection/analyze.py
```

Expected results `runs/selection-01/`; frozen sources,binary/plugin and tiny work
under `.cache/liftrs/streaming-config-selection/selection-01/` plus retained scratch
paths in commands. Retained metadata/work projects below1 MiB plus binaries,
frozen source,build cache and profiles. Old20-MiB forecast metadata is read,not
recomputed or deleted. Revision,exact commands and environment are saved in receipts.

Local checks: ordinary shared selection/config/phase regressions passed0.019 s;
native CPU integration plus CPU/GPU metadata/error checks passed0.015 s. All30
real retained forecast selections passed5.584 s,without device initialization.
GPU execution and full immutable job evidence remain pending. README and primary
RAM/scaling references now include the97030 selection envelope,with raw97028
prices retained separately. No full-size latency/RSS claim.

## Submission97030

[Receipt](submission.json), [preflight](submission-preflight.json), expected
[results](runs/selection-01/) and [Slurm log](slurm-97030.log).
Frozen sourcea81015a139d4af381dc78550962fa15d19d000b4 includes1548 executable inputs.
Required source/input/tool paths,fresh namespaces,free space and scheduler admission
pass. Resources remain one H200/four CPU cores/16 GiB requested RAM with the guards
above. Local metadata and CPU execution pass; actual GPU execution and full saved
source/profile/output evidence remain unverified. Ignored notifier registered;
no post-submission scheduler/log monitoring. No full-size benchmark or default change.

## Verified result97030

[Analysis](runs/selection-01/analysis.json), [controller](runs/selection-01/results.json),
[tiny actual outputs](runs/selection-01/cases.json),
[30 retained selections](runs/selection-01/forecast-selection.json).
All1548 source inputs,plugin/test/profile seals,four retained workfiles and98
forecast input hashes pass. All nine controller commands exit0 with no guard.
CPU/GPU selected the independently calibrated384-byte cache, matched independent
canonical SHA256,committed once,and retained exact preview/execution plans/prices.
All30 metadata choices preserve admission and do not lose faster fitting prior
configurations. These are selection checks,not measured full encoding gains.

Controller94.672 seconds on HPC,four CPU cores/one H200/16 GiB requested RAM.
Sampled numerical RSS149.762 MiB;maximum compilation RSS663.008 MiB. Owned GPU
75,752 bytes(73.977 KiB),context extra;CPU zero. Tiny CPU API0.088344 seconds,
GPU API1.187964 seconds include setup;encoding0.061044/0.066017 seconds. Do not use
those fixture clocks to rank large CPU/GPU encoders. Forecast replay command12.020
seconds includes ordinary compilation;its test-only metadata time remains separate.
No API default,numerical algorithm,storage layout or full-size measurement changed.

The retained-config envelope keeps s17 CPU's faster32-GiB recipe at48 GiB and
s18 CPU's16-GiB recipe at24/32 GiB. Published original per-budget projections
remain in97028; the main RAM reference now shows this verified selection envelope
and links both. s18 complete costs remain conditional69.14–72.59 hours CPU and
23.56–26.62 hours GPU with the documented transfer/transport assumptions.

Next target the remaining CPU row/column phase-cost uncertainty at true vector
lengths: the current model uses50% native share,while the original s17 phase clocks
spend43517 seconds in rows+columns. Measure actual private byte I/O,layout,native
callbacks and flush separately in bounded8/64-MiB batches,not full database runs.
