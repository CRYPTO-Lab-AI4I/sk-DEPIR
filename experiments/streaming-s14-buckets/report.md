# S14 GPU bucket batching at fixed queue RAM and disk width

STREAM-036. **Passed and independently rechecked saved evidence for job 94484.**
[Runner](run.py), [Slurm wrapper](run.sbatch),
[reused header check](preflight.py), [saved preflight](preflight.json),
[offline regression](test_runner.py), [preceding run](../streaming-disk-s14-gpu/report.md#verified-result-94483).
Pinned source `7e5a6432057aca277fd3ce246c8d302dd36095e0`.
[Receipt](submission.json), [results destination](runs/b10-01/),
[Slurm log destination](slurm-94484.log). Local completion notifier delivered the terminal notice; no other jobs were polled.

Full s14 GPU disk-saving encoding passed 94483 in 278.886 seconds with 93.931 seconds
in output. This follow-up changes only existing explicit grouping/chunk parameters:

| Parameter/model | Passed 94483 | Passed 94484 |
|---|---|---|
| Bucket position bits |12 |10 |
| Buckets |4096 |1024 |
| Native-tag queue per bucket |64 KiB |256 KiB |
| Total queue buffers |256 MiB |256 MiB |
| Records per chunk |8192 |32768 |
| Full log chunks/releases |32768 |8192 |
| Record suffix bits |30 |32 |
| Serialized record slot |4 bytes |4 bytes |
| Work + growing output |1 GiB measured |1 GiB measured |
| Principal host encoding plan |311.563 MiB |311.094 MiB |
| Managed reserve |1 MiB |1 MiB |
| Owned GPU plan with reserve |320 MiB |320 MiB |

Fewer buckets make chunks larger at fixed total RAM. One bucket's base-value
array grows 256 KiB→1 MiB, but index/link totals shrink and the complete planner
still fits512 MiB. No claim that sampled RSS is unchanged; measure heap/context.
Records retain identical4-byte width and full-tag hashes/coverage. Disk byte volume
and actual moved chunks can vary with arrival order; record them. Algorithm,
arithmetic/native fields,64 MiB tiles, prefix/full fusion11/10,4 MiB tags and final
448 MiB canonical output stay fixed. No library/kernel/default code changes.

Reuse input/oracle/profile from[94483 saved evidence](../streaming-disk-s14-gpu/runs/disk-01/results.json)
with pinned result/profile hashes. Its fixture profile covers retained-code/output
verification and seed71 input generation, not a reference encoding; the new job
records that provenance. No input regeneration, preprocessing or reference encoding. The older direct
oracle-copy preset is disabled here; the pinned completed-result adapter supplies
the oracle once, avoiding a redundant copy.
Borrow original verified1.19 GiB preprocessing read-only; newly owned copied input,
oracle, private work/output/binaries stay within 2 GiB new-cache guard. Original
source is still part of accessible client storage, not a new disk saving claim.

Same HPC allocation:1 H200, 4 cores, 16 GiB requested RAM / 12 GiB process RSS guard /
8 GiB Go soft cap;512 MiB aggregate owned-device cap;2 GiB new cache /4 GiB scratch;
10-minute CLI /20-minute controller /30-minute scheduler. Exact saved header-only
preflight fits existing caps, creates no work/backend/ GPU context and does not
certify numerical/source correctness. Source hashes are checked again in worker.

One fresh profiled GPU encoding, strict header plan, complete old canonical hash,
source/input/commit binding and ordinary-build recovery. Retain all profiles,
completed phase results and timestamped bounded progress/resource logs. Previous
native/borrowed fixture tests already passed; no unnecessary kernel suite rerun.
Compare full CLI/setup/encoding/phase time, sampled process RSS, host/device
ledgers, work extent and serialized I/O/calls. Historical94483 is a separate single
run; no isolated/statistical/unprofiled/laptop/SSD speedup or physical peak claim.

CPU s14/older standard-layout jobs remain unsubmitted; their longer deadline/
storage approval is not inferred here. Full s16–18 streaming unrun, dense bits
still conditional. After completion update the primary reference before deciding
on a larger database/resource request or further runtime work.

```sh
python3 -B -m unittest discover -s experiments/streaming-s14-buckets -p test_runner.py
python3 -B experiments/streaming-s14-buckets/preflight.py
python3 -B experiments/streaming-s14-buckets/run.py --check
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-s14-buckets/slurm-%j.log \
 experiments/streaming-s14-buckets/run.sbatch b10-01 --revision <commit>
```

Exact-budget/queue/slot/count regression, header plan and runner-budget check passed.
Shell syntax and `git diff --check` passed; measured results follow. No new
resource approval or automatic agent monitoring.

## Verified result 94484

[Analyzer](analyze.py), [saved analysis](runs/b10-01/analysis.json),
[complete results](runs/b10-01/results.json), [profile](runs/b10-01/profile.log),
[progress](runs/b10-01/progress.jsonl), [receipt](submission.json).
Pinned producing source `7e5a6432057aca277fd3ce246c8d302dd36095e0`.
Command: `python3 -B experiments/streaming-s14-buckets/analyze.py`.
The analyzer reconstructed all 1184 pinned source-file hashes, rechecked all nine
owned payloads and original/borrowed/reference source hashes, verified fixture,
CLI and saved case agreement, and checked source-bound output commit and recovery.
All commands exited zero with no resource guard triggered. Ordinary recovery
initialized no backend and repeated no encoding. Existing caches remain intact.

| HPC measurement | Previous 94483, b12 | New 94484, b10 |
|---|---|---|
| Encoding runtime |278.886 seconds |224.483 seconds |
| Coefficient construction |184.954 seconds |184.759 seconds |
| Output ordering and packing |93.931 seconds |39.724 seconds |
| CLI wall time |282.249 seconds |227.633 seconds |
| Sampled process-group RSS |780.992 MiB |781.785 MiB |
| Principal host buffers |311.563 MiB |311.094 MiB |
| Owned GPU memory |256.444 MiB |256.444 MiB |
| Work plus growing output extent |1 GiB |1 GiB |
| Output read/write calls |139756 |40428 |
| Total serialized coefficient/output I/O |108991286072 bytes |108989319992 bytes |

Same canonical 448 MiB output SHA-256:
`f56ca77b8b50416105b711f5d0399bee9fcd2f4fbd975587478ed2f22e9ed08c`.
Controller including builds, retained-input staging, verification, profiling and
recovery took 304.403 seconds; this is separate from fresh encoding/CLI latency.
The observed encoding reduction is 19.5%, output reduction 57.7%, largely with
fewer calls rather than fewer serialized bytes. These are separate single profiled
warm HPC NFS runs; no statistical or isolated speedup, laptop/SSD performance or
physical memory peak is established. Driver/context GPU memory is additional.
Native reference arithmetic is partially shared, not a fully independent Go
reference at s14. CPU s14 and full streaming s16–18 remain unrun.

Coefficient construction now accounts for 82.3% of encoding. Its overlapping
instrumented Taylor phase is 106.774 seconds; the profile also exposes native
work, Go row ranking, copies and syscall costs. Do not add these nested timings
or treat aggregate CPU samples as wall time. Stop this bucket sweep: b10 is the
smallest prefix retaining four-byte s14 records. The next complete scale is the
[prepared s15 GPU trial](../streaming-disk-s15-gpu/report.md), subject to new disk,
host-buffer and deadline admission. Standard defaults remain unchanged; further
runtime work should target coefficient construction and measured traffic.
