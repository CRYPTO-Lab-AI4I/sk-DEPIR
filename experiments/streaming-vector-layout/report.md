# Existing native layout at actual vector lengths

STREAM-120, December18,2026 UTC. **Verified97034; CPU/GPU correctness,matched phase and resource checks passed.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller checks](test_controller.py),
[shared file-phase/CPU checks](../../encoding/liftrs-shared/streaming_vector_phase_test.go),
[geometry/oracles](../../encoding/liftrs-shared/streaming_vector_geometry_test.go),
[shared validation/phase aggregation](../streaming-vector-phase/run.py).
Exact source,commands,hardware,plugin,payloads and profiles are saved with results.

## Why revisit this existing option

[97032 passed](../streaming-vector-phase/report.md#verified-result97032) all32
cases/128 CPU/GPU phases. CPU portable callbacks account for93–94% of aggregate
warm file/vector phase time;selected clmul/native-codec phases improve44–47%.
GPU selected callbacks account for17–19%,with host layout62–66% of aggregate time.
Individual layout fractions range21–70%;small batches must be reported separately.
No device arithmetic gain or universal per-batch fraction is inferred.

[94948](../streaming-native-layout/report.md#verified-result94948) and
[94954](../streaming-client-layout/report.md) validated an existing optional native
layout,but shorter-vector timings were mixed. Actual s17/s18 vectors are131072/
262144 elements,versus2048 in the earlier wide transform screen. This changes
layout shape and callback balance. A matched phase comparison closes that specific
geometry gap before inventing another layout/GPU kernel or full-size benchmark.

## Implementation and controls

One ordinary0/4/0 build holds clmul arithmetic and native private codec fixed.
Compare `VectorLayout: "scalar"` with the existing explicit `"native"` factory
option on CPU and GPU. No new public mode,kernel or production implementation.
Scalar stays default. The shared wrapper now calls the owner's existing layout
callback;nil retains the scalar loops. It borrows the same disjoint row/scratch
tiles. Two actual native layout calls must occur per native batch,zero for scalar;
codec decode/encode and vector calls remain one each. No additional principal
array,file bytes,GPU traffic,representation or recomputation.

Reuse all97032 boundaries:32 cases/128 phases,s17/s18,8/64-MiB batches,first/end
origins,rows/columns and forward/inverse. Full CPU/GPU/layout-policy hashes,Go Horner
spots,inverse identity and Go-decoded persisted output must match. Shared geometry,
clock/traffic/oracle verification and aggregation avoid parallel implementations.
Historical97032 records lack the new optional layout counter and remain valid;
only this study requires layout-call proofs. Both suites' controller tests pass.

Save read/decode,layout+kernel,callback,layout-only,encode/write separately;fsync,
fixture setup and persisted readback remain separate. Phase sums exclude fsync
per tile,as the full Rows/Columns phases do. CPU callback includes native/cgo;
GPU callback includes transfer/device waits. CPU/GPU complete phase changes cannot
be inferred from layout alone. Setup,worker creation/synchronization and memory
stack costs remain in measurements/resource observations. Fixed order,profiled
warm HPC private files,uncached private-region path;not cold SSD/network,arbitrary
cache interaction,consumer speedup or a statistical bound. All raw cases retained.

## Decision and forecasts

Price or adopt only a repeatable material complete-phase benefit on that backend
and admitted geometry;retain scalar when it is faster or evidence is mixed.
No complete s18 or blanket GPU gain follows from this component. Current RAM
reference retains its50% full-workload CPU native-share scenario. After this
layout result,compose a component-informed native-share scenario near93%,keeping
the50% control and cache/storage-transfer uncertainty explicit. This avoids separate
full forecast sweeps at each intermediate optimization. Do not rank conflicting
scenario assumptions as if they were different implementation choices.

## Resources and reproduction

Unchanged HPC admission: four CPU cores,one H200,16 GiB requested RAM,12 GiB process
RSS guard,8 GiB Go soft cap,512 MiB owned device cap(context extra),2 GiB new
retained/4 GiB scratch,600-second numerical work inside1200-second controller/
1800-second scheduler,no requeue. Expected3–6 minutes after allocation,not a bound.
97032 used144.503 seconds numerical and241.774 seconds controller;this study reuses
its batches/storage with the faster selected arithmetic in both arms. No new budget.

Largest reference/input/output arrays192 MiB plus168 MiB file/vector staging;
backend/runtime additional. Expected1504 MiB payloads plus binary/plugin/profiles
and metadata,leaving over400 MiB under2 GiB. Layout adds no principal tile or GPU
payload;prior measured maximum owned GPU198.138 MiB,context extra. Thread/runtime
metadata is not claimed free or an isolated client-memory saving. CPU preflight
uses small actual-width data and is not a deployment memory recommendation.

Results expected `runs/layout-01/`;cache
`.cache/liftrs/streaming-vector-layout/layout-01/`. Fresh names protect old caches;
large forward states retain seeds/full hashes,small input/forward references are
saved. Counted policy/shape/backend/direction events and32-case progress flush;
30-second controller resource observations do not imply completed work. Preserve
profiles and completed cases. Register ignored notifier,submit then yield without
scheduler/log monitoring until completion notice.

```sh
python3 -B -m unittest discover -s experiments/streaming-vector-layout -p test_controller.py
python3 -B experiments/streaming-vector-layout/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-vector-layout/slurm-%j.log experiments/streaming-vector-layout/run.sbatch layout-01 --revision <full-commit>
python3 -B experiments/streaming-vector-layout/analyze.py
```

## Local verification

CPU actual-width file/vector check now includes native layout,clmul/native-codec
and scalar controls:forward/direct callback equality,inverse,Go persisted readback,
actual layout/codec call proofs pass2.036 seconds. GPU device execution pending;
CUDA bindings compile without initializing a device. Two new controller regressions,
two legacy phase controller regressions and reanalysis of all97032 saved evidence
pass. Resource/selector/shell checks pass. No full-size measurement/default change.

## Submission97034

[Receipt](submission.json), [preflight](submission-preflight.json), expected
[results](runs/layout-01/) and [Slurm log](slurm-97034.log).
Source8c72930b7aa32da82a9d9679c4208d6f4df011a2 freezes1557 inputs.
Required source/input/tool paths,fresh namespace,free-space and scheduler admission
pass. CPU native-layout phase and actual layout/codec-call proofs pass;complete
GPU/paired phase/source/profile evidence remains pending. Resources unchanged
above. Ignored local notifier registered;no post-submission scheduler/log monitoring.
No native layout default or full-size forecast gain is assigned before verification.

## Verified result97034

[Analysis](runs/layout-01/analysis.json), [raw cases](runs/layout-01/cases.json),
[controller](runs/layout-01/results.json), [hardware](runs/layout-01/cpu-hardware.log).
All1557 source inputs,72 payloads,plugin/profile seals and32 cases/128 phases pass
Go Horner/inverse/persisted readback,full CPU/GPU/layout hashes,actual layout/codec
calls and matched traffic/staging/device controls. All nine commands exit0,no guards.

Controller215.746 seconds,numerical116.002 seconds. Sampled numerical RSS961.059 MiB,
owned GPU198.138 MiB,context extra. Exactly1504 MiB payloads retained. HPC four
Xeon6710E workers,one H200,16 GiB requested RAM. No principal buffers,private/GPU
traffic or output representation changed;worker/runtime costs remain included.

| Field / phase | CPU aggregate phase reduction | GPU aggregate phase reduction |
|---|---|---|
|s17 rows |6.75% |43.57% |
|s17 columns |7.24% |46.75% |
|s18 rows |4.99% |34.33% |
|s18 columns |3.38% |42.22% |

Aggregates combine both batch sizes/origins/directions and are not full-encoding
gains. Batch size matters:all64-MiB comparisons improve(CPU2.81–14.94%,GPU25.85–
58.04%),whereas8-MiB phases regress in11/16 CPU and15/16 GPU cases(up to42.93%/
38.32%). Retain scalar for small batches;do not promote a global native default.
The current model recipes use64-MiB vector batches,so only that matched evidence
supports a native-layout forecast option. Scalar and all raw small-batch evidence
remain available. No additional full-size comparison is justified at this stage.

Next [phase-informed forecast composition](../streaming-phase-forecast/report.md)
combines the97032 reference CPU share with layout-only64-MiB savings. Keep legacy
50% controls and full-workload/cache/prefix uncertainty. Cache response must not
remove native callback work that still runs;new residual accounting applies it
outside modeled CPU callbacks. No callback/I/O/flush variation is priced as layout
gain. Separate incompatible assumptions in model environment identities,retain
scalar controls and explicit flags,then replay admitted CPU/GPU budget selection.
