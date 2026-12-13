# Full s17 candidate validation on CPU and GPU

STREAM-067, December13,2026. **Current candidate default:** disk reuse,byte temporary
fields and output records,coalesced Taylor reads,small default Taylor batches.
GPU-assisted candidate selects GPU blocks;CPU-only uses the same representation
and schedule without CUDA. Candidate status does not change library option defaults.

[Shared preset/runner](run.py), [CPU wrapper](cpu.sbatch), [GPU wrapper](gpu.sbatch),
[header-only preflight](preflight.py), [saved plans](preflight.json),
[controller regression](test_controller.py), [analyzer](analyze.py),
[shared client harness](../streaming-client-cli/run.py),
[verified native baseline](../streaming-s17-gpu/report.md#independently-verified94900-after-audit94938),
[bounded four-way evidence](../streaming-compact-reads/report.md#verified-result94940).
Exact source/commands/results pinned in separate CPU/GPU receipts on submission.

## Matched full-size methodology

s17/m2/t5,N17179869184,K3876566203,seed71,shared verified75832 public code and
76706 packed canonical oracle. No preprocessing or resident reference encoding.
Each backend borrows142.441 GiB immutable code,checks its full digest,copies the
34-GiB oracle once,generates7.672-GiB packed input with bounded buffers,builds its
own pinned CLI,encodes,verifies complete output/commit/binding,and performs ordinary
CGO-disabled completed-output recovery. CPU build has liftrs_cpp only;no CUDA
build/plugin/allocation. GPU build uses liftrs_cpp,liftrs_cuda and one H200.
Both preserve profiles,timestamped actual phase/tile/byte progress and resource
observations. Raw results/logs persist each phase;failures retain partial evidence.
The existing streaming client supports completed-output recovery,not restart of
unfinished transforms. A longer scheduler limit does not add unfinished restart.

Native baseline94900 encoded6 h3 min35 s. Bounded94940 suggests compact/coalesced
can trade a modest mean GPU penalty for field-file savings;that ratio is not a
full-size runtime estimate. Full CPU-only s17 streaming has never run. Coarse
planning CPU~30–60 hours from full s15 depth/size/wide-slot extrapolation,not bounds;
GPU~6–18 hours retains conservative prior uncertainty. Source verification,fixture,
setup,output/recovery and profiling are recorded separately from encoding.
Hardware is HPC shared NFS,4 CPU workers,16 GiB requested RAM per job;no consumer
GPU/laptop/SSD/network forecast. Independent small arithmetic references retained;
full historical oracle shares arithmetic and provides narrower layout evidence.

| Per-job resource | CPU-only | GPU-assisted |
|---|---:|---:|
| Nodes/CPU cores/requested RAM |1 /4 /16 GiB |1 /4 /16 GiB |
| RSS guard/Go soft cap/library host cap |12 /8 /2 GiB |12 /8 /2 GiB |
| GPU count/owned allocation cap |0 /0 |1 H200 /512 MiB incl64 MiB reserve,context extra |
| New retained cache/scratch cap |192 /4 GiB |192 /4 GiB |
| CLI/controller/scheduler deadline |84 /88 /96 hours |36 /40 /48 hours |

User explicitly requested launch of both full candidate validations and parallel
optimization on December13. These budgets implement that instruction with generous
CPU deadline headroom;no extra GPU,cores,RAM or larger per-job storage than native
94900. Concurrent maxima are8 cores/32 GiB requested RAM/one H200/384 GiB new retained
cache plus8 GiB scratch,across up to two allocations. Deadline is a cutoff,not an
expected allocation runtime. Scheduler test-only must admit each exact wrapper
before submission;no agent polling after launch. No full s18 admission.

Header-only retained ordinary CLI plans both candidates with1146.688 MiB principal
host+managed reserve,80 GiB work and0/320 MiB reserve-inclusive device plans. These
are capacity plans,not measured RSS/VRAM minima. New retained payload projects about
121.672 GiB including copied oracle/input and peak work with growing output;
192 GiB guard leaves headroom. Final34-GiB tight output is included in80-GiB peak,
not added twice. Whole client storage additionally includes borrowed142.441-GiB
public code;private field packing does not shrink that public artifact.

## Configuration and reproduction

Public CLI alternatives remain explicit: `-field-packing native|byte`,
`-record-packing native|byte`, `-disk-mode standard|reuse`,
`-taylor-reads packed|coalesced`, `-backend cpu|cuda`, `-gpu-blocks=true|false`.
JSON recipe options remain supported. Omitting flags preserves recipe identity;
explicit `-gpu-blocks=false` overrides true. Native/library defaults are not
silently changed. Backend-specific plugin/device budgets must remain compatible.

```sh
python3 -B -m unittest discover -s experiments/streaming-s17-candidate -p test_controller.py
python3 -B experiments/streaming-s17-candidate/preflight.py
python3 -B experiments/streaming-s17-candidate/run.py --backend cpu --check
python3 -B experiments/streaming-s17-candidate/run.py --backend cuda --check
sbatch --parsable --output=experiments/streaming-s17-candidate/slurm-cpu-%j.log experiments/streaming-s17-candidate/cpu.sbatch cpu-01 --revision <commit>
sbatch --parsable --output=experiments/streaming-s17-candidate/slurm-gpu-%j.log experiments/streaming-s17-candidate/gpu.sbatch cuda-01 --revision <commit>
python3 -B experiments/streaming-s17-candidate/analyze.py cpu
python3 -B experiments/streaming-s17-candidate/analyze.py cuda
```

Results `runs/cpu-01/` and `runs/cuda-01/`;cache
`.cache/liftrs/streaming-s17-candidate/cpu-01/` and `cuda-01/`. Retain profiles,
output hashes and memory/I/O/timing evidence. Analyze full large-file readback in
a handed-off CPU audit if it exceeds30 seconds. No monitoring while jobs run.
One controller regression,header preflight,CLI configuration tests (including
explicit false,omitted recipe preservation and invalid reads),budget/syntax checks
passed. Initial local Go-cache write was blocked by sandbox;rerun used the existing
writable `/tmp/sk-depir-go-cache` and passed in under2 seconds. Numerical/native
compilation is performed in the admitted allocations before expensive encoding.

## Parallel optimization work

While full jobs run,investigate cache-friendly vector packing/unpacking (the
profiled rankVectorRows loops),then eliminate unnecessary snapshot clearing and
consider bounded I/O/transfer overlap only with an explicit lifetime/buffer ledger.
No code change may alter running jobs' pinned snapshots. Keep independent CPU/GPU
correctness and matched complete-runtime/resource measurements for every candidate;
backend-specific benefits cannot be extrapolated to CPU-only. No speedup claimed
before measurement,no asynchronous queues or enlarged memory silently introduced.


## Submitted paired jobs94945 and94946

CPU-only **94945**, [receipt](submission-cpu-01.json), results `runs/cpu-01/`,
log `slurm-cpu-94945.log`;GPU-assisted **94946**, [receipt](submission-cuda-01.json),
results `runs/cuda-01/`,log `slurm-gpu-94946.log`. Source589bfa19,1299 build inputs.
Both exact scheduler test-only checks passed,header plans and free384-GiB storage
headroom verified. Candidate presets/configuration tests passed. No monitoring.
Subsequent optimization commits cannot change the pinned allocation source.
