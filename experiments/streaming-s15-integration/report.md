# Complete s15 GPU integration: full-return versus target-return plugin

STREAM-043/044. **94621 passed; complete paired s15 integration verified.**
[Configuration](run.py), [Slurm wrapper](run.sbatch), [offline regression](test_controller.py),
[capacity preflight](preflight.py), [saved plan](preflight.json), [analyzer](analyze.py),
[shared CLI runner](../streaming-client-cli/run.py),
[original full s15 result](../streaming-disk-s15-gpu/report.md#verified-result-94536).
Pinned source `e0781f2f8b6503344ca8d5e2b43b1f54d18c835e`.
[Receipt](submission.json), [results destination](runs/paired-01/),
[Slurm log destination](slurm-94621.log). Saved evidence and profiles are retained. The terminal notice triggered offline
verification; no other scheduler jobs were inspected. This is the recorded full-integration gate,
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
Python/shell syntax, report links and diff check passed. The submitted allocation subsequently passed current-source builds, both complete
encodings and ordinary recovery; see the verified result below.
Reuse the now-verified bounded kernels; no redundant GPU calibration/sanitizer job.


## Verified result 94621

Source `e0781f2f8b6503344ca8d5e2b43b1f54d18c835e`, HPC gnode01, four CPU
cores, one H200; requested host RAM 16 GiB, process-group RSS guard 12 GiB.
[Analysis](runs/paired-01/analysis.json), [raw results](runs/paired-01/results.json),
[cases](runs/paired-01/cases.json), [progress](runs/paired-01/progress.jsonl),
[Slurm log](slurm-94621.log). Reproduce verification with
`python3 -B experiments/streaming-s15-integration/analyze.py`.

| Measurement | Full-return plugin | Target-return plugin |
|---|---|---|
| Encoding |1000.832 seconds (16 min 41 s) |933.521 seconds (15 min 34 s) |
| Fresh CLI, including setup/checks |1008.749 seconds |941.122 seconds |
| Coefficient phase |829.229 seconds |761.836 seconds |
| Taylor work within coefficients |558.752 seconds |501.298 seconds |
| Output phase |171.603 seconds |171.684 seconds |
| Sampled process-group peak RSS |1610.168 MiB |1599.695 MiB |
| Owned GPU buffers |256.819 MiB |256.819 MiB |
| Observed work plus growing output |5 GiB |5 GiB |
| Ordinary-build recovery CLI |15.089 seconds |14.983 seconds |

Observed complete encoding improvement **6.73%**. The previously observed bounded
RSS rise did not recur here; sampled RSS is not a physical peak measurement.
Both output files are 2013265920 bytes (1.875 GiB), with SHA256
`bddc120cd9fc2d8c29743a2f9b83a17cb104f256d7e2fbc7e809533658373a2e`.
Coefficient I/O remains 404718298612 bytes read and 153007226880 bytes written,
2951992 reads and2131419 writes per case. Full output equality, source/commit
binding, ordinary-build recovery, both plugin/source seals,1216 current source
file hashes,16 owned payload seals and retained input/oracle/profile/code seals
passed. All commands exited zero; no resource guard fired. Complete controller
wall time 2091.356 seconds (34 min 51 s), including builds, copied-input verification,
two encodings, recovery, profile processing and final checksums.

One fixed-order profiled warm HPC NFS pair; no statistical speedup, unprofiled
baseline, laptop/SSD or consumer-GPU result. The historical native reference
shares arithmetic. The bounded transfer reductions are not measured full-run
bus counters and must not be multiplied into complete speedup. Input/code data,
profiles and both outputs remain at `.cache/liftrs/streaming-s15-integration/paired-01`;
original preprocessing is borrowed read-only. Slower disk saving remains explicit.

Next fill the CPU-only s15 gap using the same options and retained fixture:
[prepared CPU run and resource plan](../streaming-s15-cpu/report.md). Then proceed
to full s16 GPU streaming with a separately prepared/admitted storage budget;
its20 GiB workspace exceeds the current12 GiB new-retained-data cap. Full streaming
s16–18 and revised full s18 runtime remain unmeasured.
