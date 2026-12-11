# Complete s15 CPU streaming measurement

STREAM-044/045. **94713 passed; complete CPU-only encoding and ordinary recovery verified.**
[Configuration](run.py), [Slurm wrapper](run.sbatch),
[offline regression](test_controller.py), [capacity preflight](preflight.py),
[saved capacity plan](preflight.json), [analyzer](analyze.py),
[shared runner](../streaming-client-cli/run.py),
[shared verifier](../streaming-client-cli/analyze.py).
Pinned source `7ef6b21047b15221c2009f11389f1e417e1f0234`;
[receipt](submission.json), results destination `runs/cpu-01/`,
new data `.cache/liftrs/streaming-s15-cpu/cpu-01`, scheduler output
`slurm-94713.log`. Saved results, profiles and logs are now retained.
User approved the exact prepared limits on December 11, 2026. Source snapshot
preflight verified1221 files; reviewed runner/wrapper match the pinned commit.
Completion notifier registered outside Git with host tools/receipt preflight;
the terminal notice triggered saved-evidence verification without polling other jobs.

## Purpose and methodology

Measure the missing complete CPU-only s15 case after the
[full GPU integration pair 94621 passed](../streaming-s15-integration/report.md#verified-result-94621).
Reuse the shared modular client, CPU C++ backend, sealed
[94536 input/oracle/profile](../streaming-disk-s15-gpu/runs/disk-01/results.json)
and original code read-only. The runner checks producing-result/profile/file
hashes before copying the input and historical oracle. No preprocessing,
reference encoding, input generation, CUDA build or GPU allocation. No new
arithmetic implementation or change to library defaults.

Parameters: s15, dimension 2, curve degree 5, K 216914047, N 1073741824, seed 71.
Explicit `DiskMode=reuse`, byte-aligned output records, native four-byte fields,
64 MiB tiles, prefix/full fused levels 10/9, transpose edge 4096, b12 buckets,
256 KiB queues (1 GiB total),4 MiB tags. These match the GPU integration options;
use4 CPU workers instead of GPU tile execution. The retained native reference
shares arithmetic, so this tests the complete layout/pipeline rather than
independent arithmetic. Compare complete encoding/CLI/setup, phase costs, file
I/O, sampled host RSS, work/output disk peaks and ordinary-build recovery.
Profile the fresh/recovery client and save native timestamped work counters plus
30-second controller resource observations; historical fixture profiling is
labelled reused rather than rerun. Resource observations alone are not progress.

## Approved allocation and headroom

| Resource | Requested or enforced limit |
|---|---|
| Hardware |HPC one node, 4 CPU cores, zero GPUs |
| Requested host RAM / sampled process-group RSS guard |16 GiB /12 GiB |
| Go soft memory limit / library host-buffer limit |8 GiB /2 GiB |
| CPU backend reserve within library limit |8 MiB |
| New retained files / node-local scratch |12 GiB /4 GiB |
| Fresh CLI cutoff / complete controller cutoff |3 hours /4 hours |
| Scheduler cutoff |5 hours |
| Rough encoding estimate |45–90 minutes; not a bound |

The time estimate extrapolates the measured s13 CPU case and full s15 GPU work;
full CPU s15 was unmeasured at planning; the verified result is below.
Three hours per encoding and four hours controller
allow substantial setup/verification headroom; limits do not guarantee completion.
The user approved these longer CPU deadlines on December 11, 2026.
No GPU quota charge;
the `gpuq` wrapper has no GPU resource request, following existing CPU-only jobs.

At most 5 GiB work plus growing output, 1.875 GiB benchmark oracle and 0.379 GiB
packed input: projected **7.254 GiB** new payload peak, plus binaries/profiles/
metadata, below 12 GiB even with 512 MiB allowance. Consuming output overlaps work;
its final 1.875 GiB is not added twice. The borrowed 4.808 GiB preprocessing remains
real existing storage; a production client omits the duplicate benchmark oracle.
No useful cache is removed. Disk-saving mode is explicit; this is not a measured
comparison with the faster resident path or a laptop resource guarantee.

The capacity-only preflight used the retained 94621 ordinary CLI on a CPU recipe,
verified zero device bytes, 5 GiB work and host plan below 2 GiB without allocating
work. Offline tests check source/reference routing, CPU-only schedule, wrapper,
headroom and all deadlines. The allocation repeats builds/current dry planning,
source/input checks and free-space checks before expensive encoding. Partial
profiles/logs/results are retained on failure. Schedule disk-heavy work sequentially.

```sh
python3 -B -m unittest discover -s experiments/streaming-s15-cpu -p test_controller.py
python3 -B experiments/streaming-s15-cpu/preflight.py
python3 -B experiments/streaming-s15-cpu/run.py --check
bash -n experiments/streaming-s15-cpu/run.sbatch
# Only after resource admission and a pinned source commit:
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-s15-cpu/slurm-%j.log \
 experiments/streaming-s15-cpu/run.sbatch cpu-01 --revision <commit>
python3 -B experiments/streaming-s15-cpu/analyze.py
```

Offline budget/routing regression, retained-header capacity check, runner budget
self-check and shell syntax passed. The allocation subsequently passed complete CPU encoding/recovery and builds,
as verified below. This job does not validate remote adapters, laptop/SSD
performance, physical peak memory or full streaming s16–18.


## Verified result 94713

[Analysis](runs/cpu-01/analysis.json), [raw results](runs/cpu-01/results.json),
[cases](runs/cpu-01/cases.json), [phase progress](runs/cpu-01/progress.jsonl),
[CPU profile summary](runs/cpu-01/profile.log), [Slurm log](slurm-94713.log).
Source `7ef6b21047b15221c2009f11389f1e417e1f0234`, HPC four CPU cores,
16 GiB requested RAM, zero GPUs; Go1.27.3/GCC14.2.0/native CPU kernels.

| Measurement | Measured result |
|---|---|
| Encoding |3238.081 seconds (53 min 58 s) |
| Fresh CLI including setup/checks/profile flush |3246.569 seconds (54 min 7 s) |
| Coefficient phase |3050.948 seconds |
| Taylor / row / column work within coefficients |670.111 /1203.463 /959.202 seconds |
| Output phase |187.133 seconds |
| Sampled peak process-group RSS |1480.527 MiB |
| Planned principal host buffers |1083.688 MiB; runtime/reserves separate |
| Owned CPU backend metadata / GPU buffers |0.777 MiB /0 bytes |
| Observed work plus growing output |5 GiB |
| Ordinary-build recovery CLI |16.735 seconds |
| Complete controller wall time |3360.576 seconds (56 min 1 s) |

All commands exited zero; no resource guard fired. Verified1221 producing source
hashes, nine owned payloads, original code and retained input/oracle/profile seals,
full output SHA/extent and source/commit binding. Output is2013265920 bytes
(1.875 GiB), SHA256
`bddc120cd9fc2d8c29743a2f9b83a17cb104f256d7e2fbc7e809533658373a2e`,
matching both GPU plugin cases94621. Coefficient I/O404718298612 bytes read /
153007226880 bytes written,2951992 reads /2131419 writes, identical to that GPU run.
Retain input/output under `.cache/liftrs/streaming-s15-cpu/cpu-01`; preprocessing
remains borrowed. Files are disk storage, not RAM.

The target-return GPU case encoded in933.521 seconds: an observed3.47-fold lower
encoding time than CPU here, with identical work/layout. These are separate single
profiled warm HPC NFS jobs, not an isolated/statistical hardware speedup or a laptop/
SSD/consumer-GPU baseline. Most CPU encoding time is row/column transforms; GPU
acceleration is useful for this workload. Native pprof/cgocall sample totals are
CPU time across workers, not wall time and not evidence that Go wrapper overhead
dominates. Retain the modular CPU path without CUDA.

The main scaling table and README now record this measured CPU case. Next prepare
[full s16 GPU streaming](../streaming-s16-gpu/report.md) with the verified existing
HPC code and separately produced oracle. No full s16–18 streaming run is established.
