# Complete s15 CPU streaming measurement

STREAM-044/045. **Approved and submitted as 94713; numerical results pending.**
[Configuration](run.py), [Slurm wrapper](run.sbatch),
[offline regression](test_controller.py), [capacity preflight](preflight.py),
[saved capacity plan](preflight.json), [analyzer](analyze.py),
[shared runner](../streaming-client-cli/run.py),
[shared verifier](../streaming-client-cli/analyze.py).
Pinned source `7ef6b21047b15221c2009f11389f1e417e1f0234`;
[receipt](submission.json), results destination `runs/cpu-01/`,
new data `.cache/liftrs/streaming-s15-cpu/cpu-01`, scheduler output
`slurm-94713.log`. Result destinations may not exist before worker startup.
User approved the exact prepared limits on December 11, 2026. Source snapshot
preflight verified1221 files; reviewed runner/wrapper match the pinned commit.
Completion notifier registered outside Git with host tools/receipt preflight;
no scheduler/job-log inspection or numerical result claim.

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
full CPU s15 is unmeasured. Three hours per encoding and four hours controller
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
self-check and shell syntax passed. Complete CPU encoding/recovery and current
CPU builds remain unrun. This job does not validate remote adapters, laptop/SSD
performance, physical peak memory or full streaming s16–18.
