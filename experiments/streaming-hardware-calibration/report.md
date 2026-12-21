# Portable client hardware calibration

STREAM-138, December21,2026. **Implemented;paired HPC job97901 submitted;results not yet inspected.**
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
paired CPU/GPU config metadata replay pass. GPU timings/actual collector numerical
validation await the single admitted HPC job. Historical JSON model inputs are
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
