# Phase-informed streaming forecasts

STREAM-121, December18,2026 UTC. **Verified97080; all scenario controls passed.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller checks](test_controller.py), [local preflight](local-preflight.json),
[shared model](../streaming-complete-forecast/model.py),
[Go cost/configuration replay](../../encoding/liftrs-shared/streaming_complete_forecast_test.go),
[frozen invocation](../streaming-codec-forecast/invoke.py).
No numerical encoding or GPU allocation; model execution uses frozen source,
while sealed historical input evidence remains on shared storage.

## Evidence and separate scenarios

[97032](../streaming-vector-phase/report.md#verified-result97032) measures93–94%
CPU callback shares in aggregate warm actual-width reference phases. The rounded
93% value is below both field aggregate shares,not a confidence bound or established
whole-workload/cache/prefix fraction. [97034](../streaming-vector-layout/report.md#verified-result97034)
validates existing native layout:all64-MiB phases improve,most8-MiB cases regress.
Retain scalar for small batches;no global API default or full-encoder speedup.

Preserve legacy50% native share with whole-operator cache response as a control.
The new explicit HPC scenario uses93% reference share and `residual-native` cache
composition. A cache cannot eliminate callback operations that still execute:
reserve modeled CPU callback time,apply the existing measured response to the
remaining coefficient cost,then subtract arithmetic savings from callbacks only.
This prevents counting cache and arithmetic savings against the same computation.
It is a composition hypothesis,not an RSS or runtime bound;cache effects on native
locality,other fixed kernels,and storage state remain uncertain. Legacy behavior
and raw curves(regressions included)remain configurable and reproducible.

Add a separate `--vector-layout native` cohort only for s17/s18 compact clmul/
native-codec64-MiB vector batches. Require exact tile/vector-capacity settings;
unknown smaller/larger batches remain uncalibrated. For each field/backend/row or
column,use only the64-MiB scalar-minus-native **layout clock difference**,divided
by the selected scalar phase. Credit no callback,read/write,fsync,transpose,output
or transport variation. Apply half of that relative gain to the remaining modeled
row/column cost after arithmetic/cache composition;cap positive savings outside
remaining CPU callback time. Preserve regressions and zero/full transfer scenarios.
Combined prefix geometry and cache/storage transfer remain assumptions.

Taylor union and codec prices remain separate,with their existing half-transfer
and zero/full sensitivities. Zero-union sensitivity now varies that transfer alone
while retaining other selected policies;the packed alternative stays separately
recorded. Arithmetic zero-gain sensitivity retains the same native-work floor;
native-share endpoints are separately labeled. This clarifies supplemental
forecast fields,not numerical methodology.
Changed share/cache/transfer scenarios get distinct model environment identities;
do not rank optimistic assumptions against legacy prices as implementation choices.
Default generator arguments preserve legacy identity/costs and API defaults.

## Cohorts, selection and controls

Seven cohorts:legacy Go and native controls at24 GiB;component-informed Go scalar,
native scalar,decode-only scalar and native-layout at16/24/32/48/64 GiB;zero-layout
control at24 GiB. Each spans s16–18,CPU compact/GPU compact/GPU native and10/20/30%
headroom:621 metadata scenarios. Four CPU workers and one H200 describe prior
performance evidence,not new allocations.

Require54 legacy rows to reproduce97028 within1e-8 seconds;27 zero-layout rows
must reproduce same-scenario native scalar. Require modeled native-layout cost
no higher than matched native scalar across135 rows,with identical principal
host/device/disk ledgers. Only after that proof omit the dominated scalar cohort
from the15-config selection portfolio;retain its files/flags as a control and
alternative under uncertainty. Other scalar GPU and s16 prices must be unchanged.
Model dominance is conditional,not proof that every full encoding is faster.

Use the existing public planners,strict configuration load/rank round trips and
retained selector under30 CPU-only/GPU-available target budgets. Preserve16 variants/
128 cases per config and1–16 configurations per retained comparison. Do not enlarge
limits to enumerate modes. Unknown CPU native-file/s16 layout/consumer costs stay
unknown. Predicted improvements do not establish full-size performance or TRL5.

## Resources, logging and reproduction

CPU-only HPC allocation within existing admission:four CPU cores,16 GiB requested
RAM,12 GiB process RSS guard,8 GiB Go soft cap,2 GiB new retained/4 GiB scratch,
1200-second controller/1800-second scheduler,no requeue,zero GPUs. Existing large
phase/code caches are read and retained,not copied into the new allocation.
Metadata projects below64 MiB plus binary/source/Go cache;16–64-GiB planning
allowances allocate no corresponding caches/domain arrays. Expected2–5 minutes
after allocation,not a bound. Cold ordinary Go prebuild gets180 seconds;each
cohort180 seconds,metadata selection120 seconds,all within controller cutoff.

Freeze Go/model/invocation source at a literal revision. Existing analyzers verify
phase/source/plugin/payload/profile evidence;seal immutable raw input records and
all forecast models/results. Live evidence-analyzer source must match the snapshot
before/after cohort work. Save completed cohorts before later phases,exact commands,
resource observations and timestamped completed/total cohort/case progress. Resource
heartbeats alone are not progress. No encoding CPU profile is collected because
this job only compiles and evaluates metadata;all numerical profiles remain retained.

```sh
python3 -B -m unittest discover -s experiments/streaming-complete-forecast -p test_model.py
python3 -B -m unittest discover -s experiments/streaming-phase-forecast -p test_controller.py
python3 -B experiments/streaming-phase-forecast/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0
sbatch --parsable --output=experiments/streaming-phase-forecast/slurm-%j.log experiments/streaming-phase-forecast/run.sbatch phases-01 --revision <full-commit>
python3 -B experiments/streaming-phase-forecast/analyze.py
```

Expected results `runs/phases-01/`;source/binary cache
`.cache/liftrs/streaming-phase-forecast/phases-01/`,scratch paths in commands.
Keep Go/scalar controls and historical prices accessible. Submit then yield with
ignored completion notifier registered;no scheduler/log monitoring until notice.
Only after all controls pass update the main RAM/scaling tables with the separate
new scenario and its uncertainty;do not silently overwrite legacy evidence.

## Local verification

Nine Python model checks pass,including exact64-MiB field/backend/origin selection
and exclusion of smaller batches. Go cache/native/layout composition tests pass,
including callback floors,double-count prevention,unknown small-batch exclusion
and scenario identity separation.108 metadata preflight rows across four24-GiB
scenarios pass:27 legacy controls,27 zero-layout controls and27 dominance rows,
plus strict family/combined configuration replay. No numerical encoding or GPU
initialization. Full621-row controls and30 retained selections await job evidence.

## Submission97080

[Receipt](submission.json), [frozen-source preflight](submission-preflight.json).
Frozen source `ddb1617da2d67f29aa978f2e730257e9fb6dc44c`.
Results: `runs/phases-01/`; log: `slurm-97080.log`. Four CPU cores,16 GiB
requested RAM,zero GPUs;guards and deadlines above remain active. Actual frozen
invocation passed27 metadata rows before submission;no numerical encoding.
Ignored completion notifier registered;no job monitoring or result claim.

## Verified result97080

[Receipt](submission.json),[results](runs/phases-01/results.json),
[analysis](runs/phases-01/analysis.json),[all30 retained selections](runs/phases-01/forecast-selection.json),
[selected options and sensitivities](runs/phases-01/publication.json),
[table](runs/phases-01/table.md),[table renderer](publish.py),[Slurm log](slurm-97080.log).
Source `ddb1617da2d67f29aa978f2e730257e9fb6dc44c`. All621 scenarios,54 legacy,
27 zero-layout and135 matched scalar/layout controls pass;all30 retained budget
choices and strict resource/configuration replays pass. Source1561 inputs and441
payload seals verified;12 commands exit0,no resource guard triggered.

Controller131.469 seconds,maximum sampled command RSS339.66 MiB(cold build),
zero GPUs. HPC4 CPU cores/16 GiB requested RAM. Metadata/results take about30 MiB;
no target16–64-GiB caches or numerical domain arrays were allocated. Cold build21.07
seconds;model/selection timings do not measure numerical encoding. Profiles are
not applicable to this metadata-only job;all earlier numerical profiles retained.

The current component-informed table is now published in both the[RAM reference](../../docs/encoding-budget-forecasts.md)
and[main scaling reference](../../docs/encoding-status.md). Legacy50%/whole-response
prices remain separately labeled. At16–64 GiB total client RAM,s18 projects
61.03–62.49 hours CPU-only and22.77–25.71 hours GPU-assisted. Native-file GPU stays
28.02 hours,with512 GiB work/output versus384 GiB compact. Scalar small-batch and
all implementation flags/defaults remain unchanged. CPU s18 retains the16-GiB
configuration at24/32 GiB;no extra RAM is forced into a slower modeled cache.

These are conditional complete costs,not measured full s18 encoding or confidence
bounds. Native callback share,prefix/cache response and phase-transfer hypotheses
remain explicit. Next:[native worker comparison](../streaming-coefficient-workers/report.md)
on both backends,to identify compute sensitivity without another full database run.
