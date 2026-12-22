# Portable client hardware calibration

STREAM-138, December21,2026. **97901 verified;CPU/GPU calibration and selection replay passed.**
[Runner](run.py),[scheduler wrapper](run.sbatch),[receipt verifier](analyze.py),
[collector](../../cmd/pir-calibrate/main.go),[shared probes](../../encoding/liftrs-shared/streaming_hardware.go),
[model adapter](../streaming-local-config/hardware_profile.py),
[focused model checks](../streaming-local-config/test_hardware.py),
[frozen-input regression](test_controller.py).
[Laptop task](../../docs/tasks/laptop-calibration.md) remains open for the user.

## Decision and boundaries

Use short component measurements to normalize the existing HPC model to a client,
then interpolate within measured worker endpoints. This is feasible without
benchmarking every RAM allowance or running a full database on each laptop.
It produces a qualified estimate over the offered implementations,not a guarantee
of fastest execution on every platform. Keep original HPC configs and timings.

`pir-calibrate` measures real s17/s18 row/column vector callbacks,Taylor blocks,
pointwise products,memory copies and sequential/strided file service. Default
shape is16 vectors per batch,three repetitions,16 MiB private I/O files and
256 MiB principal host cap. Coefficients exercise both extension components.
CPU worker points1/4/admitted maximum are explicit;GPU is never opened without
an explicit trusted CUDA plugin. GPU clocks include synchronous transfers.
The ordinary client/build remains CUDA-free;these probes require native C++.

Full hashes match across workers/backends,transform inverses recover every value,
and scalar Go multiplication checks product endpoints. Copy,full-file and each
strided read are checked outside their timers. Setup,hashes and validation are
excluded from per-operation prices but included in total profile elapsed time.
Each kernel result carries a digest;failed probes retain incomplete profiles,
which cannot be used for selection. CPU profiles are retained during HPC validation.

Worker interpolation is linear in inverse worker count,within measured endpoints
only;nonmonotonic response is preserved. Field width is matched exactly. Different
batch/I/O sizes,missing GPU data,different output seals or incomplete measurements
are rejected. Linux cache advice is advisory,not a cold-device guarantee;other
platforms retain warm service and explicitly record missing advised coverage.
The explicit short deadline is checked between synchronous callbacks. An external
controller enforces the HPC process deadline/RSS/storage limits.

## Model composition

`streaming-local-config/build.py --hardware-profile ... --reference-profile ...`
creates a separate scenario. A matching clmul HPC reference is required because
the source phase anchors use clmul. Target arithmetic may be portable or clmul.
The reference should capture local workspace plus the residual NFS boundary;
the target normally has one local workspace. Use the same probe signature/shape.

- CPU row/column costs use the existing reserved native callback floors. GPU
 callback shares come from matched native-layout97034 file-phase measurements.
- Half the remaining union/codec Taylor phase is assigned to block service.
 This **50% split is assumed**,not measured coverage of every Taylor request.
- Remaining nontranspose service is assigned25% CPU product,25% memory copy and
 50% sequential file read. These **residual weights are assumptions**. Setup,
 conversion and output are represented only approximately by those services.
- Transpose read/layout/write are scaled separately. Synchronized small-file
 writes proxy file-write service;they are not full-workspace or per-tile fsync
 measurements. Serialized-cache read/allocation/final-flush proxies adjust too;
 no extra arithmetic benefit is invented. Transport rates/call latencies remain
 explicit caller inputs and are not inferred from disk bandwidth.

Default hardware transfer is0.5,applied to gains **and slowdowns**. Use explicit
0/1 sensitivities when uncertainty could change a resource/architecture choice;
this is not a conservative bound. Source/target hashes,component seconds,ratios,
worker choice and uncertainty are saved in the config manifest. An identical
profile at four workers exactly preserves original prices and cache rates.
The Go planner/selector still accounts for worker scratch,cache,headroom,private
storage and transport. Raw probe host/device payload budgets are not total RSS.
With profiles,RAM4..1024 GiB and CPU1..16 are offered;unsupported plans fail normal
admission. This does not price every resident architecture or prove feasibility
on a4-GiB laptop. Without profiles,the prior16..128-GiB/4,8,16-worker route stays.

## Reproduction and bounded validation

```sh
python3 -B experiments/streaming-hardware-calibration/run.py --check
python3 -B experiments/streaming-local-config/test_hardware.py
# Existing admission:16 CPUs,one H200,16GiB requested RAM,12GiB RSS,
# 8GiB Go soft cap,512MiB aggregate owned device (context extra),
# 2GiB retained data,4GiB scratch,1200s controller,600s numerical,30min Slurm.
# Pinned committed source,exact command and result paths go in submission.json.
```

The single admitted job builds the optional GPU plugin and collector,records
43 points (32 kernel,one copy,ten I/O),then performs a paired config/selection
metadata replay. No full encoding or new cache curve. Progress is timestamped
per sample;native bounded progress plus controller resource observations cover
long work. No agent monitoring. New cheap I/O fixtures are removed after checking;
preprocessing is never read/deleted. Binaries/plugin/source snapshot and profiles
are retained outside Git under `.cache/liftrs/streaming-hardware-calibration/`.
Raw profiles,command/RSS logs and analysis belong under `runs/calibration-01/`.
Expected allocation execution is a few minutes including build,not a measured ETA;
30min is a cutoff. No laptop or new full-s18 result is claimed.

## Local readiness evidence

[Recorded commands,source-addition seals and checks](readiness/validation.json),
[CPU CLI smoke](readiness/cpu-smoke.json),[progress](readiness/cpu-smoke-progress.jsonl),
[HPC development-host CPU](readiness/cpu-hardware.log). The source is sealed
additions over the recorded base commit;the smoke labels its revision as a
worktree check and is **not the reference profile**. Its smaller2-vector/
1-repeat/1-MiB shape cannot normalize production16-vector profiles.
The functional CLI smoke is unprofiled because it tests behavior,not optimization
latency;the admitted reference retains CPU profiling. Ordinary component checks,
native scalar/roundtrip smoke,eight Python model/generator/launcher checks,and
paired CPU/GPU config metadata replay pass. The single admitted HPC job now supplies GPU collector evidence below. Historical JSON model inputs are
copied from a[reviewed15-file list](model-inputs.json) at the pinned commit and
sealed separately from the build-source snapshot;no large payload is copied.


## Submitted paired check: 97901

[Receipt](submission.json),[committed-source/model preflight](submission-preflight.json).
Pinned implementation: `9ae20953ab6a96f32b64fc329d636db55600234c`.
Command: `sbatch --parsable --output=experiments/streaming-hardware-calibration/slurm-%j.log experiments/streaming-hardware-calibration/run.sbatch calibration-01 --revision 9ae20953ab6a96f32b64fc329d636db55600234c`.
The reviewed limits above are unchanged;no exclusive node or extra GPU requested.
Results:`experiments/streaming-hardware-calibration/runs/calibration-01/`;
log:`experiments/streaming-hardware-calibration/slurm-97901.log`.
Completion notifier registered outside Git;no agent polling. Allocation queue time
is unknown. Submission is not a pass;publish the reference only after verifying
its receipt,source/model seals,kernel proofs and metadata selections with
`python3 -B experiments/streaming-hardware-calibration/analyze.py`.
Next:verify/publish reference on completion,then the deferred user-owned laptop
task. A full s18 encoding is a later integration decision,not an automatic
benchmark for each RAM/worker point.


## Verified result97901

[Verified analysis](runs/calibration-01/analysis.json),[readable publication](runs/calibration-01/publication.json),
[raw reference profile](runs/calibration-01/profile.json),[complete command/resource record](runs/calibration-01/results.json),
[progress](runs/calibration-01/progress.jsonl),[kernel/sample log](runs/calibration-01/calibration.log),
[CPU profile](runs/calibration-01/cpu.pprof),[Slurm log](slurm-97901.log).
Reproduce verification/publication without a scheduler query:

```sh
python3 -B experiments/streaming-hardware-calibration/analyze.py
python3 -B experiments/streaming-hardware-calibration/publish.py
```

Source `9ae20953ab6a96f32b64fc329d636db55600234c`;1639 build-source files and15
small historical model inputs verified from the pinned Git object tree. All43
points completed:32 kernel points,one memory copy andten filesystem points.
Each kernel has three samples. All cross-worker/backend hashes,inverse identities,
scalar product checks and I/O readbacks passed;no guard fired or coverage skipped.
Four model checks passed,and ordinary CUDA-free Go checks exercised14 RAM/backend
selections plus six compute-cap previews. The latter replay was1.365 seconds;
its process phase including cold build was10.618 seconds. This checks integration
of the new profile with the existing selector,not actual full client encoding.

| Accounting boundary | Measured result |
|---|---|
| Complete controller workflow,including build/setup/probes/checks/profile extraction |170.986 seconds (2 minutes51 seconds) |
| Calibration API elapsed,including setup/hashes/oracles/file cleanup |81.853 seconds |
| Calibration process,including CPU-profile finalization |83.022 seconds |
| Numerical calibration peak sampled process-group RSS |358.461 MiB |
| Maximum sampled RSS across all phases,including compiler |629.945 MiB |
| Maximum reported owned GPU memory |102.138 MiB;CUDA context/driver memory excluded |
| Allocation |HPC:16 CPU cores,16 GiB requested RAM,one H200 NVL;512 MiB owned-device cap |

[CPU](runs/calibration-01/cpu-hardware.log):Intel Xeon6710E,Go GOMAXPROCS4,native
workers1/4/16. [GPU](runs/calibration-01/gpu-hardware.log):H200 NVL,driver580.126.20;
[filesystems](runs/calibration-01/filesystem.log):node-local XFS workspace and
shared NFS residual service. GCC14.2/CUDA12.9 build flags/commands are retained.
The profile's256-MiB host payload cap excludes Go/runtime,prior garbage and context;
it must not be interpreted as an RSS cap. The actual12-GiB RSS guard had headroom.
Component prices exclude setup/oracle/hash work;total elapsed includes it.

Median **nanoseconds per value** are below (lower is faster). Row/column/Taylor
values average timed forward and inverse service;product is one-way. GPU clocks
include synchronous host/device transfers. Batches are16 MiB at s17 and32 MiB at
s18,not the production64-MiB client tile;the explicit transfer hypothesis remains.

| s | Backend | Host workers | Rows:ns/value | Columns:ns/value | Taylor:ns/value | Product:ns/value |
|---|---|---|---|---|---|---|
|17 |CPU |1 |715.730 |646.293 |9.287 |21.504 |
|17 |CPU |4 |182.404 |164.981 |2.793 |6.238 |
|17 |CPU |16 |48.871 |45.143 |1.646 |2.199 |
|17 |GPU-assisted |4 |4.311 |3.955 |1.676 |2.797 |
|18 |CPU |1 |889.050 |721.111 |9.555 |28.924 |
|18 |CPU |4 |225.804 |183.690 |2.559 |8.029 |
|18 |CPU |16 |63.962 |50.238 |1.298 |2.564 |
|18 |GPU-assisted |4 |4.631 |4.341 |1.629 |2.770 |

Memory copy measured7831.59 MiB/s. Local sequential reads measured10601.66 MiB/s
warm and3614.90 MiB/s after advice;strided reads5602.40/39.02 MiB/s. NFS sequential
reads measured6672.33/150.38 MiB/s;strided5251.41/12.09 MiB/s. Sync writes were
2334.47 MiB/s local,826.01 MiB/s NFS. These16-MiB,short-state observations are
**not sustained whole-workspace throughput or cold-device bounds**. Large warm/
advised variation reinforces retaining explicit storage-state scenarios.

### Profile-backed selection replay

[Generated configs/manifest](runs/calibration-01/configs/manifest.json),
[14 saved selections](runs/calibration-01/selection.json),
[six compute-cap previews](runs/calibration-01/selection.json.compute.json).
Using this profile as both source and target preserves four-worker control
prices;the native worker curves can adjust CPU alternatives. At32 GiB allowed RAM,
the separate **warm-local,s18,hypothetical100-MiB/s input/output** scenario selects:

| Offered hardware | Selected path | Predicted complete runtime | Planned host payload | Planned owned-device payload | Private work/output disk |
|---|---|---|---|---|---|
|CPU-only |CPU,16 host workers |46.24 hours |1.329 GiB |0 MiB |384 GiB |
|CPU or one GPU |GPU-assisted,4 host workers |24.20 hours |1.282 GiB |320 MiB |384 GiB |

Both select four transpose readers and no extra cache in this warm scenario;
32 GiB is the caller allowance,not measured client RSS. Headroom/transport reserve
remain admitted separately. Other feasible but unpriced variants remain counted
as uncalibrated (2805 CPU-only/3090 mixed at32 GiB);no universal optimum is claimed.
The102-MiB calibration observation is not the320-MiB planned production GPU payload.
The new46.24-hour CPU16 projection and prior49.44-hour STREAM-137 projection are
**different explicit response models**,not a measured speedup. GPU remains24.20
hours here. These prices do not supersede measured full s17 results or establish
full s18 feasibility. Original NFS/worker-aware scenario tables retain provenance.

Reference profile SHA256:
`844a5d6a4034f649a50136886fbc16c39a5cb2c135b4d5eb1d9eb07d96f62b2d`.
It is now available through Git for the laptop workflow. Binaries/plugin/source
snapshot remain at the receipt's ignored cache path;cheap scratch I/O fixtures
were deliberately removed by the probe. No expensive preprocessing was consumed
or discarded. Laptop validation remains open;no additional HPC benchmark is
needed to complete this calibration/publication step. A full s18 encoding remains
a later integration decision tied to an actual deployment or material uncertainty.


## Maintained profile consumer

The profile parser/component model and config generator are maintained in
[`tools/encoding_config`](../../tools/encoding_config/README.md).
Its bundled `data/hpc/reference.json` is byte-identical to verified97901;the source
path/revision/SHA256 are recorded in the bundle manifest. Historical helper paths
remain compatibility imports. Source organization is not a new hardware measurement
or a change to the phase weights/interpolation/uncertainty above.
