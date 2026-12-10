# Complete s15 GPU streaming with disk reuse

STREAM-037. **Passed; saved evidence independently verified for job 94536.**
[Configuration](run.py), [Slurm wrapper](run.sbatch), [header preflight](preflight.py),
[saved preflight](preflight.json), [budget/layout regression](test_runner.py),
[verified existing source seals](source-check.json),
[shared runner](../streaming-client-cli/run.py),
[seeded input fixture](../../encoding/liftrs-shared/streaming_seeded_fixture_test.go).
Pinned producing source `b22471b7a3bd4687c0f6446b369ba813273b1a62`.
[Submission receipt](submission.json), [results destination](runs/disk-01/),
[Slurm log destination](slurm-94536.log). Completion notifier registered outside
Git; no agent monitoring. Destinations may not exist before the worker starts.
The terminal saved evidence was reviewed on 2026-12-10; results follow below.

## Why this step

[Full s14 GPU batching passed 94484](../streaming-s14-buckets/report.md#verified-result-94484):
224.483 seconds encoding, including 184.759 seconds constructing coefficients and
39.724 seconds ordering output. Work plus growing output was 1 GiB. Continue with
one representative larger complete encoding rather than more small bucket sweeps.
The profile/phase/traffic results will guide coefficient-runtime optimization.
This is a scaling measurement, not full s18 encoding or a laptop benchmark.

Use the existing public CLI, optional CUDA executor and shared storage/arithmetic
implementation. CPU encoding remains available without CUDA; its last complete
streaming measurement is s13. This experiment runs only GPU; no new CPU cutoff is
implicitly approved. Standard disk layout and native record defaults stay unchanged.
The slower disk-saving mode is explicitly selected because client disk is constrained.

## Retained inputs and correctness

Original verified **laptop** s15/t5, K=216914047, N=1073741824:

| Read-only original | Size | SHA-256 |
|---|---|---|
| `.cache/liftrs/parallel-s15/s15-m2-t5/online.bin` |5162623513 bytes (4.808 GiB) |`59f223d593a3706de5d6692bff9b8378b34a07936a7bf33d4fca2382e20335a3` |
| `.cache/liftrs/parallel-s15/s15-m2-t5/word-packed.bin` |2013265920 bytes (1.875 GiB) |`bddc120cd9fc2d8c29743a2f9b83a17cb104f256d7e2fbc7e809533658373a2e` |

Both full file hashes were reread against the producing
[results](../parallel-s15/initial/results.json), source
`3497bbd3de87176a2ae0aa6dc2e0d6f50bf089cd`; see [source check](source-check.json).
Existing preprocessing is borrowed in place, verified again by the worker and
retained unchanged. The benchmark copies its existing output oracle; it does not
construct another reference word or repeat preprocessing. The retained native
reference shares some arithmetic: agreement is narrower than a fully independent
Go s15 computation. Historical validation included systematic positions and curve
checks; see [original report](../parallel-s15/report.md).

Generate only packed seeded input, (K*15+7)/8 = 406713839 bytes (387.873 MiB), with
Go 1.27.3 `rand.New(rand.NewSource(71))`, `Intn(1<<15)`, using the existing 64 KiB
buffered fixture. This is benchmark randomness, not protocol randomness. The test
fixture's existing degree bound is extended from 14 to 15; its independent bit
packing test adds degree 15, with padding/flush/seed/hash checks at three lengths.
That focused Go regression runs first in the admitted allocation, before fixture
preparation or encoding. No production Go/C++/CUDA kernel changes are needed.

Run header planning with the ordinary build, fresh profiled GPU encoding, complete
canonical size/hash comparison, source/commit binding, then completed-output
recovery with the ordinary CGO-disabled build. Recovery must initialize no backend
and perform no encoding. Preserve profiles, source seals, results and bounded
phase/work/resource logs. Keep source and completed evidence if a later phase fails.
There is no partial numerical restart; the deadline is a cutoff, not a completion
promise. No secret permutation or remote source/sink adapter is tested here.

## Explicit memory, time and storage choices

| Item | Passed s14 94484 | Proposed s15 |
|---|---|---|
| Native extension-field slots |4 bytes |4 bytes |
| Record suffix width / byte slot |32 bits / 4 bytes |33 bits / 5 bytes |
| Bucket prefix bits / buckets |10 / 1024 |12 / 4096 |
| Native queue bytes per bucket |256 KiB |256 KiB |
| Total queue RAM |256 MiB |1 GiB |
| Output chunks |8192 |32768 |
| GPU tile / transpose edge |64 MiB / 4096 |Unchanged |
| Prefix/full fused levels |11 / 10 |10 / 9 |
| Principal host-buffer plan |311.094 MiB |1083.688 MiB |
| Managed host reserve |1 MiB |1 MiB |
| Owned-device plan including reserve |320 MiB |320 MiB |
| Measured owned GPU memory |256.444 MiB |Unmeasured; expected similar, not a peak guarantee |
| Work plus growing output |1 GiB measured |5 GiB projected; standard layout would use 16 GiB |
| Final canonical output |448 MiB |1920 MiB |

At s15 the current supported maximum bucket prefix is 12 bits. Five-byte records
are required; 13-bit buckets could save 1 GiB of work, but are unsupported and are
not introduced in this experiment. Native field storage already has four-byte
width, so byte-field conversion would save nothing. More buckets also need more
queue RAM to keep the larger chunks that reduced output calls. Compared with
64 KiB queues at the same s15 bucket count, 256 KiB queues add 768 MiB RAM and
reduce full chunk count 131072→32768. Runtime benefit at s15 is unmeasured; this
is an explicit batching choice, not a cost-free memory optimization. It uses
available admitted RAM rather than recomputing arithmetic.

Larger transform vectors require reducing fused levels within the same tile;
copying the old fusion values failed the header-only capacity check. The new
10/9 schedule passes without a larger GPU tile or GPU cap. It may add file passes
and calls; measure all traffic, setup and complete wall time. A wider GPU tile
would need a separately reviewed memory/runtime trade-off and admission.

Rough encoding projection: **15–40 minutes**, not measured and not a conservative
completion bound. Scaling s14 coefficients by 4 values and 30/28 transform depth
gives about 792 seconds; output has at least four times as many chunks and wider
records, while lower fusion can add passes. This motivates a one-hour encoding
cutoff and additional controller/scheduler headroom. Sampled host RSS and actual
serialized traffic remain unknown. No full-size s16–18 estimate is established.

## Approved experiment resources

AGENTS.md requires resource review: “Capacity estimates are not implementation
support or authorization to increase experiment budgets.” The existing 2 GiB
new-data / 10-minute worker envelope cannot hold 5 GiB of work or the projected
runtime. The user approved this exact request on 2026-12-09; submission uses the limits below.

| Per-job limit | Existing validation | Proposed one s15 GPU job |
|---|---|---|
| Nodes / GPUs / CPU cores |1 / 1 H200 / 4 |Unchanged |
| Requested host RAM / RSS guard / Go soft cap |16 GiB / 12 GiB / 8 GiB |Unchanged |
| Explicit library host-buffer cap |512 MiB |2 GiB |
| Aggregate owned-GPU cap / reserve |512 MiB / 64 MiB |Unchanged |
| New retained cache, including work |2 GiB |12 GiB |
| Node-local scratch |4 GiB |Unchanged |
| CLI worker / controller / scheduler cutoff |10 / 20 / 30 minutes |60 / 75 / 90 minutes |

Projected peak newly owned payload is about **7.254 GiB**: 5 GiB work/growing
output + 1.875 GiB benchmark oracle + 0.379 GiB packed input, plus modest binaries,
profiles and metadata. The 12 GiB cap includes headroom; retained old caches are
not deleted to fit. Final output overlaps the consuming workspace, so it is not
added twice to that peak. The planner's conservative local-file allowance also
counts the borrowed 4.808 GiB preprocessing and a full output allowance; those
remain real client storage/deployment costs even though borrowing makes no new
copy here. A production client omits the duplicate benchmark oracle. Streaming
input/output does not eliminate the transform's intermediate working disk.

Expected charged GPU time is roughly 0.25–0.75 GPU-hours including setup and
verification; the scheduler cutoff bounds allocation to **1.5 GPU-hours**, excluding
queue time. This is one GPU, not multi-node preprocessing. Host allocation is a
benchmark guard, not a claim that the client needs 16 GiB RSS.

The existing header-only preflight helper now takes fusion levels and host limits
from the selected configuration and derives the work bound from the native field
and byte-record widths. This avoids copying an s14-specific planner for s15.
Both original s14 presets were rechecked with identical numerical plans; prior
saved preflight evidence is preserved. No production encoder code changed.

## Reproduction and current verification

```sh
python3 -B -m unittest discover -s experiments/streaming-disk-s15-gpu -p test_runner.py
python3 -B experiments/streaming-disk-s15-gpu/preflight.py
python3 -B experiments/streaming-disk-s15-gpu/run.py --check
bash -n experiments/streaming-disk-s15-gpu/run.sbatch
# Pin the producing source commit:
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-disk-s15-gpu/slurm-%j.log \
 experiments/streaming-disk-s15-gpu/run.sbatch disk-01 --revision <commit>
```

Python budget/layout regression, strict ordinary header plan, runner budget check,
shell syntax and original code/oracle seals passed. Header preflight creates no
output, numerical arrays or GPU context; it is not numerical validation. The header preflight alone does not establish numerical correctness; the completed
job and extended Go packing regression are verified below.


## Verified result 94536

[Analyzer](analyze.py), [shared evidence checker](../streaming-client-cli/analyze.py),
[analysis](runs/disk-01/analysis.json), [results](runs/disk-01/results.json),
[profile](runs/disk-01/profile.log), [worker progress](runs/disk-01/disk-cuda-fresh.log),
[receipt](submission.json). Producing source `b22471b7a3bd4687c0f6446b369ba813273b1a62`.
Command: `python3 -B experiments/streaming-disk-s15-gpu/analyze.py`.
Shared analyzer accepts either the existing named receipt or single `submission.json`;
pinned source reconstruction is mandatory in both cases. It verified all 1189
source-file hashes, nine owned payloads, original code/oracle seals, saved CLI/case
agreement, profiles, source binding and output commit/recovery. All commands exited
zero with no guard. The focused degree15 seeded-packing regression passed.

| HPC measurement | Result |
|---|---|
| Encoding |1040.193 seconds (17 min 20 s) |
| Coefficient construction |865.929 seconds (14 min 26 s) |
| Taylor phase within coefficient time |571.722 seconds (9 min 32 s) |
| Output ordering and packing |174.264 seconds |
| Fresh CLI |1049.295 seconds |
| Backend setup, within fresh CLI |0.884 seconds |
| Completed-output recovery CLI |14.083 seconds; no backend or encoding |
| Controller, including builds/fixture/profile/recovery |1173.016 seconds |
| Sampled process-group RSS |1592.770 MiB |
| Principal host-buffer plan |1083.688 MiB, plus 1 MiB managed reserve |
| Owned GPU buffers |256.819 MiB; context/driver extra |
| Peak work plus growing output extent |5 GiB |
| Final canonical output |1920 MiB |
| Serialized coefficient/output I/O |545.294 GiB; logical payload, not physical disk I/O |
| Coefficient read/write calls |5083411 |

Full packed output SHA-256:
`bddc120cd9fc2d8c29743a2f9b83a17cb104f256d7e2fbc7e809533658373a2e`.
All retained files stay outside Git with size/hash seals; logs/profiles/results
are committed. Original preprocessing and historical laptop output remain intact.
No preprocessing/reference encoding repeated. The native oracle shares arithmetic;
this is not fully independent Go s15 correctness. Single profiled warm HPC NFS run,
not unprofiled/statistical/laptop/SSD latency or exact physical peak memory.

The 15–40 minute GPU planning range now has one measured 17.3-minute sample.
This does not validate CPU s15 or a full s16–18 estimate. Coefficients account for
83.2% of encoding. Taylor time includes CPU fused blocks, CUDA windows and file
work; unresolved native CPU samples cannot separate those costs. Next
[bounded coefficient diagnostic](../streaming-coefficient-profile/report.md)
measures callback time/calls, file phases, copies/rearrangement surroundings and
s18 native-versus-five-byte storage using existing numerical kernels. No further
full database is launched before that measurement and targeted optimization.
