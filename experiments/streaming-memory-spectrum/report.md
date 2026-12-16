# Larger wide-field RAM spectrum

STREAM-098,December16,2026. **96202 verified: all sixteen CPU/GPU transform samples and resource checks passed.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller regression](test_controller.py),
[profile entry](../../encoding/liftrs-shared/streaming_memory_spectrum_profile_test.go),
[shared curve](../../encoding/liftrs-shared/streaming_resident_profile_test.go),
[unchanged numerical fixture](../../encoding/liftrs-shared/streaming_fft_cuda_test.go).
Worker/submission records pin literal source,toolchain,commands and input seals.
Prior [dimension24 CPU/GPU curve95052](../streaming-resident-width/report.md#verified-result95052)
and [native cache95609](../streaming-native-workspace/report.md#verified-result95609)
remain reference measurements,not silently imported as complete range-client costs.

## Purpose and methodology

Extend numerical RAM/runtime coverage beyond tiny s6 complete-client fixtures.
Measure the same s18-field/64-bit arithmetic on2^25 values with0/40/80/160 MiB
serialized cache. Fixed four CPU workers,one-million-value8-MiB storage/vector
tiles,five fused levels,coalesced reads,in-place five-byte fields,edge512.
CPU-only and GPU-assisted forward/inverse transforms share fixture,oracle,
private layout and complete measurement boundaries. Odd dimension25 exercises
rectangular transpose geometry used by some prefix transforms. Domain36/s18
complete encoding is not run. No selection/default or numerical algorithm changes.

Each cache point runs CPU/GPU forward/inverse and independent native oracle plus
inverse checks. Count logical/private backing reads/writes,preload,dirty flush,
callbacks,transfers,device ownership and complete latency. Preserve four completed
curve rows/profiles before later phases. Timers include cache load/final flush/
fsync;fixture/oracle/setup are separate. Fixed order profiled warm HPC NFS,one
forward/inverse sample per point,not a statistical or consumer-storage benchmark.

Extra cache0→160 MiB trades RAM for fewer private backing operations;latency
benefit at this geometry remains unmeasured. Logical arithmetic and GPU transfer
counts must remain invariant. No reduction in private file extent is implied.
Native full-cache s10 gains and serialized dimension24 modest gains are not a
reason to assert benefit here before measurement. Numerical profiles remain
component calibration,not an interchangeable full range-encode prediction.

## Resources and preflight

Unchanged HPC admission:one node/one H200/four CPU cores/16 GiB requested RAM,
12 GiB process RSS guard/8 GiB Go soft cap/512 MiB owned GPU cap(context extra),
2 GiB new retained cache/4 GiB scratch,1200-second controller/1800-second scheduler,
no requeue. Principal field cache at most160 MiB plus about48 MiB tile buffers
and small odd-geometry flags;native oracle/serialization fixtures add roughly
1.5 GiB live arrays plus allocator/metadata/backend overhead. This is planning,
not measured peak RSS. Expected eight retained fixture files total1344 MiB,
leaving about704 MiB for binaries/source artifacts under2-GiB retained cap.
Preprocessing and existing caches/profiles remain untouched.

Prior95052 two-width dimension24 numerical435.726 s/controller515.558 s. One width
at twice the points projects roughly450–650 s numerical/550–800 s overall with
higher dimensions/oracle overhead;not a bound. Numerical cutoff900 s uses more
of the unchanged1200-s controller budget;shared default600 s stays unchanged for
older runners. Native/profile progress and guarded deadlines remain active.
No larger scheduler allocation,host/device cap or full-size encoding is requested.

Before submission:ordinary configuration/model/source-traffic checks on both
backend plans;controller must exclude historical JSON-dependent tests and opt-in
profiles. Check new static shape can admit160 MiB cache within256 MiB phase cap,
paths/tools,frozen build inputs,fresh output/cache namespace,at least6 GiB free
storage,shell syntax and scheduler request. Preserve independent oracle,input,
profiles and log with timestamped phase/tile/native progress. No agent monitoring.

```sh
python3 -B -m unittest discover -s experiments/streaming-memory-spectrum -p test_controller.py
python3 -B experiments/streaming-memory-spectrum/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-memory-spectrum/slurm-%j.log experiments/streaming-memory-spectrum/run.sbatch spectrum-01 --revision <full-commit>
python3 -B experiments/streaming-memory-spectrum/analyze.py
```

Expected results `runs/spectrum-01/`;cache
`.cache/liftrs/streaming-memory-spectrum/spectrum-01/`. Verify source/plugin/fixture
seals,all sixteen sample checks,exact I/O/device controls and capacity ledger on
completion. Then import appropriately scoped numerical points into caller models;
do not extrapolate into full s18 latency without explicit assumptions. Generic
upload and source/warm-state calibration remain caller responsibilities.


## Submitted96202

[Receipt](submission.json) pins literal source
`7d285e937886093ffb26f73971d41d135b4a76f1`;1442 frozen build inputs checked.
CUDA-free focused library/CLI0.092/0.014 s,CPU/GPU configuration/model/traffic and
all four phase-cap admission cases passed. Self-contained selector/controller,
shell syntax,tools,source paths,fresh namespaces/free space and exact scheduler
preflight passed. No source/calibration data from another job is required.

Results `runs/spectrum-01/`;log `slurm-96202.log`;retained cache
`.cache/liftrs/streaming-memory-spectrum/spectrum-01/`. Existing resource caps above;
no full encoding or new runtime result claimed. Notifier registered outside Git,
no post-submission monitoring. After terminal notice verify source/library/payload/
profile seals,all CPU/GPU forward/inverse/oracle checks and exact private-I/O/
transfer/device invariants;then use the measured curves only within stated scope.


## Verified result96202

[Analysis](runs/spectrum-01/analysis.json), [raw results](runs/spectrum-01/results.json),
[curve](runs/spectrum-01/cases.json), [profile](runs/spectrum-01/profile.log),
[Slurm log](slurm-96202.log), [receipt](submission.json).
All1442 frozen inputs,CUDA library and eight retained files totaling1344 MiB
passed seals. Sixteen CPU/GPU forward/inverse samples matched independent oracle
and inverse checks;logical I/O,callbacks,transfer payloads and owned-device controls
were invariant across cache sizes. All commands exited0,no guard events.
Controller573.010 s (9 min33 s);numerical479.063 s. Largest sampled command RSS
2.489 GiB includes independent references/serialization/backend/context,not an
isolated encoding client's RAM or a per-cache measurement. One H200/four CPU workers.

| Serialized cache | Phase principal host buffers incl cache | CPU mean complete transform | GPU-assisted mean complete transform | Mean private backing read + write payload |
|---|---|---|---|---|
|0 MiB |48.008 MiB |35.719238 s |12.097260 s |7480.104 MiB |
|40 MiB |88.008 MiB |35.213981 s |11.553467 s |5973.603 MiB |
|80 MiB |128.008 MiB |34.817872 s |11.213972 s |4203.050 MiB |
|160 MiB |208.008 MiB |33.860814 s |10.541739 s |320.000 MiB |

Forward/inverse means,fixed order,profiled warm HPC NFS. Complete transform
includes cache preload,dirty flush and fsync;setup/oracle outside. Logical payload
requests,not physical disk traffic. Full cache adds160 MiB RAM and reduces private
backing payload95.72%,but complete latency only5.20% CPU/12.86% GPU. Arithmetic,
packing and transfers remain. Owned GPU19.069 MiB (context extra),zero CPU;
private files/output and logical transform traffic unchanged. No slower mode
promoted and no new full-size encoding or ETA claim.

Keep these as exact-geometry independent serialized per-transform curves. They
cannot be applied to persistent/native workspace caches or complete client cost
without calibration for those behaviors and all remaining setup/output/transport
stages. [Reusable import and interpolation checks](../streaming-transform-calibration/report.md).
Existing95052 dimension24 curves and native95609 coefficient results remain
separate evidence;do not multiply one component reduction into a full s18 speedup.
