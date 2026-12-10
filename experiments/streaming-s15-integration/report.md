# Complete s15 GPU integration: full-return versus target-return plugin

STREAM-043. **Submitted as 94621; full integration measurement pending.**
[Configuration](run.py), [Slurm wrapper](run.sbatch), [offline regression](test_controller.py),
[capacity preflight](preflight.py), [saved plan](preflight.json), [analyzer](analyze.py),
[shared CLI runner](../streaming-client-cli/run.py),
[original full s15 result](../streaming-disk-s15-gpu/report.md#verified-result-94536).
Pinned source `e0781f2f8b6503344ca8d5e2b43b1f54d18c835e`.
[Receipt](submission.json), [results destination](runs/paired-01/),
[Slurm log destination](slurm-94621.log). Destinations may not exist before worker
startup. Host notifier registered outside Git with tools/receipt preflight; no
monitoring or result claim. This is the recorded full-integration gate,
not another component sweep and not full s18 encoding.

## Why this follows the bounded validation

[94618 passed](../streaming-taylor-return/report.md#verified-result-94618): separate
old/new source-built plugins, 32/64-bit target/suffix/invalid-count checks, high
global coordinates, full numerical output and precise transfer identities. Wide
native hybrid transforms improved 14.1%, packed transforms 8.0%; return payload
fell 88.4%, with upload, file I/O, arithmetic and owned buffers unchanged. Those
subdomain results do not establish full encoding speedup. Sampled RSS increased
376.637→460.305 MiB, cause not isolated despite identical owned-buffer ledgers;
measure complete per-case host/device memory here too. Existing budget has headroom.

## Inputs and comparison boundaries

Use the sealed [94536 results](../streaming-disk-s15-gpu/runs/disk-01/results.json),
fixture/input/oracle/profile checksums recorded in configuration. Borrow the
original `.cache/liftrs/parallel-s15/s15-m2-t5/online.bin` (5162623513 bytes,
SHA256 `59f223d593a3706de5d6692bff9b8378b34a07936a7bf33d4fca2382e20335a3`) read-only.
Copy the existing 406713839-byte packed seed71 input and 2013265920-byte packed
historical oracle once; skip the older direct-oracle copy path. Reuse its fixture
profile with explicit historical input-preparation provenance. No new input
randomness, preprocessing, code discovery or reference database encoding.
Original laptop preprocessing/output provenance remains distinct from HPC results.

Build the baseline CUDA library from
`5f9edf46040885915c51eaace53d6f314084e2c0` and the target-return library from current
source. Use the same current Go/C++ CLI for both: the controlled variable is GPU
plugin return behavior, not an old-versus-new complete encoder source comparison.
Record both source maps and plugin path/size/hash/source revision. The shared
runner accepts a cache-local `.so` filename per schedule, checks the recipe uses
that filename, and seals selected plugins before numerical work. Default library
selection stays unchanged for all existing experiments; path escape is rejected.
No product API or implementation fork is introduced.

Both schedules have identical s15/t5/N1073741824/K216914047, 64 MiB tiles, prefix/
full fusion10/9, transpose edge4096, explicit disk reuse, native four-byte fields,
five-byte output records, b12/256-KiB queues (1 GiB total), 4 MiB tags. Only plugin
paths differ. Each gets strict current-source header planning, one full profiled
encoding, full canonical output size/SHA comparison, source/commit binding and
completed-output recovery with ordinary CGO-disabled CLI. Recovery must initialize
no backend and repeat no encoding. Preserve both completed outputs/profiles,
phase/work/resource logs and completed baseline evidence before candidate work.
The immutable native historical reference shares arithmetic: this is not a fully
independent Go s15 reference, nor cryptographic masking/permutation validation.

## Reviewed full-s15 resource envelope and headroom

Reuse the recorded full-s15 allocation limits; **no budget increase**:

| Resource | Limit / projection |
|---|---|
| HPC allocation |1 H200, 4 CPU cores, 1 node |
| Requested host RAM / RSS guard / Go soft cap |16 GiB /12 GiB /8 GiB |
| Explicit library host-buffer cap |2 GiB; principal plan1083.688 MiB +1 MiB reserve |
| Owned GPU cap / plan including reserve |512 MiB /320 MiB; historical measured256.819 MiB, context extra |
| New retained cache, including runtime workspace |12 GiB |
| Node-local scratch |4 GiB |
| CLI / controller / scheduler cutoff |60 /75 /90 minutes |
| Estimated total job time |35–45 minutes from the measured17.3-minute full encoding, not a bound |
| Allocation charge cutoff |At most1.5 GPU-hours, excluding queue wait |

Each encoding's work plus growing output is at most5 GiB. During candidate work,
retain the baseline final output1.875 GiB, shared benchmark oracle1.875 GiB and
input0.379 GiB. Projected peak newly owned payload **9.129 GiB**, plus modest
binaries/profiles/metadata; even a512 MiB allowance remains below12 GiB. The
candidate final output overlaps consuming workspace and is not added twice.
After both encodings, retain both1.875 GiB outputs, oracle/input and zero-length
work files. Original4.808 GiB preprocessing remains real accessible storage but
is not copied or counted as newly allocated data. A real client omits the extra
benchmark oracle and retained baseline output. No useful cache is deleted to fit.

Both encodings have their own one-hour worker deadline; measured34.7 minutes
combined plus builds/verification/recovery leaves substantial controller/scheduler
headroom. The75-minute controller cutoff still applies across the complete job.
A cutoff is not a completion guarantee; numerical restart is not implemented.
Keep timestamped phase/native progress every30–60 seconds, resource guards and
CPU profiles. Save partial evidence if any later phase fails.

Capacity preflight uses the retained94536 ordinary CLI and the exact unchanged
s15 shape/options for both plugin path variants: no work files or GPU context.
It is an older planner reference, not current-source numerical/backend validation.
The worker repeats dry planning with the current source before each full run.
Offline tests check budget, reused inputs, identical schedules, plugin routing
and cache-path rejection. Source/library/input paths and free cache space are
checked before expensive phases in the allocation.

## Measurement and next decision

Compare full CLI, setup/source verification, coefficient/Taylor/output phases,
serialized file traffic/calls, host RSS and owned GPU memory, complete controller
and recovery costs. Keep GPU transfer byte reductions from the bounded study
separate: the public full encoder does not expose a measured GPU bus counter.
Fixed order old→target, one profiled warm HPC NFS run each, not a statistical,
unprofiled/laptop/SSD baseline or a physical peak-memory measurement. No automatic
compounding of component percentages or full s18 ETA. After evidence reconciliation,
update the primary reference and projections, then decide the next larger integration.
CPU s15/full streaming s16–18 remain unrun by this job.

```sh
python3 -B -m unittest discover -s experiments/streaming-s15-integration -p test_controller.py
python3 -B experiments/streaming-s15-integration/preflight.py
python3 -B experiments/streaming-s15-integration/run.py --check
bash -n experiments/streaming-s15-integration/run.sbatch
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-s15-integration/slurm-%j.log \
 experiments/streaming-s15-integration/run.sbatch paired-01 --revision <commit>
```

Offline budget/source/schedule/path regressions, retained header-capacity plan,
Python/shell syntax, report links and diff check passed. Full current-source
CLI/plugin builds, numerical encoding and recovery remain unrun before allocation.
Reuse the now-verified bounded kernels; no redundant GPU calibration/sanitizer job.
