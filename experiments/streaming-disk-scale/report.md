# Representative disk-reuse CPU/CUDA comparison

STREAM-030. **Submitted 94476; no measurements inspected.** The original correctness gate
[94467](../streaming-disk-reuse/report.md#verified-result-94467) passed, but its
tiny NFS trials were slower. This step measures a larger workload before packing.
[Runner](run.py), [Slurm wrapper](run.sbatch), [offline regressions](test_runner.py),
[shared CLI runner](../streaming-client-cli/run.py),
[transform harness](../../encoding/liftrs-shared/streaming_disk_cuda_test.go).
Pinned source `3546d828d00c6a5fbac569763320d3d4f56f22d4`.
[Receipt](submission.json), [results destination](runs/scale-01/),
[Slurm log destination](slurm-94476.log). Destinations may not exist before the
worker starts. Local completion notifier registered outside Git; no agent polling.

## Workload and what changes

Reuse retained genuine s10/t5 code (K=146641, N=1048576), packed plaintext
183302 bytes and packed output 1310720 bytes. The trusted independent Go oracle,
input and fixture profile are copied/hash-checked from
[94084 evidence](../streaming-taylor-schedules/runs/fusion-01/results.json);
its results/profile hashes and original code hash are pinned in the runner.
No code discovery, new preprocessing or reference encoding is performed. New
encodings operate on these immutable inputs; no original cache/profile is deleted.

Compare standard-a, reuse-a, reuse-b, standard-b schedules, CPU then GPU for each,
with the same 4 MiB tile, 1024 transpose edge and 10 fused Taylor levels. Each
case has a strict recipe, header-only plan, profiled fresh CLI encoding and
CGO-disabled completed-output recovery. Capture CLI/setup/verification/encoding
separately, retain profiles and require identical output hashes/source bindings.
Two samples per mode/backend reduce single-order ambiguity; this remains a
profiled warm HPC NFS diagnostic, not an unprofiled laptop/SSD baseline.

One narrowly scoped storage improvement avoids per-row file calls when an
entire square fits the admitted tile: read/write that square contiguously.
It preserves byte traffic, two-tile RAM bounds and the same arithmetic. Extended
guarded 4/8-byte square/rectangle tests assert whole-square call counts as well
as coordinate/inverse/sibling checks. This source differs from 94467; do not
silently reinterpret that older result as testing the coalesced version.

The shared test harness additionally compares forward/inverse CPU/CUDA transforms
at field s16/s18 on dimension20/21 domains (1048576/2097152 elements), square/2:1,
with standard/reuse storage, 65536-word tiles, edge256 and six fused levels. These
are **not full s16/s18 encodings**. Compare hashes against the existing resident
oracle, supplemented by small scalar CPU regressions. Save each completed case
before the next one and retain a separate transform profile. FFT snapshots are
fixtures/oracles, not an unsupported numerical checkpoint/restart implementation.

## Existing admission and failure prevention

HPC: one H200, 4 CPU cores, 16 GiB requested RAM, 12 GiB process RSS guard,
8 GiB Go soft cap, 512 MiB aggregate owned-device cap, 2 GiB new retained cache,
4 GiB scratch, 20-minute controller and 30-minute scheduler. No increase.
CLI/backend/metadata admission and native progress logs remain active. Host page
cache, driver/context and allocation headroom are distinct from principal payloads.

About 504 MiB of transform files plus under 100 MiB of complete-client data and
normal compiler/binary artifacts fit the 2 GiB new-cache guard. Source snapshot,
preflight and guarded builds use the established controller. 94467 builds used
21.9/28.5 seconds and tiny validation 14.2 seconds; historical complete s10 jobs
fit the same budget. Larger transforms are bounded by a 10-minute worker cutoff;
partial completed-case evidence/profiles survive later failure. The total
controller deadline still applies across builds/client/transforms, not per phase.

No node/GPU polling follows submission. After completion, verify the receipt,
sources, command exit codes/guards, profiles, cases and all payload hashes before
updating the primary scaling reference. Only then decide whether packing is worth
its CPU and I/O costs; no slower mode becomes default.

Logical workfile peaks include growing packed output for reuse mode. Standard
mode retains its two record files after encoding. Final `st_blocks*512` observations
on transform files describe retained endpoints, **not peak physical allocation**
or snapshot/delayed-reclaim guarantees. No full-size runtime/RAM/filesystem claim.
The original s14 request remains deferred; no resource agreement inferred here.

```sh
python3 -B -m unittest discover -s experiments/streaming-disk-scale -p test_runner.py
python3 -B experiments/streaming-disk-scale/run.py --check
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-disk-scale/slurm-%j.log \
 experiments/streaming-disk-scale/run.sbatch scale-01 --revision <commit>
```

Both offline regressions passed: previous standard schedule results still verify,
and a reuse schedule with a full-size workspace ledger is rejected. Runner budget,
shell syntax, Go formatting and `git diff --check` passed during preparation.
Actual coalesced Go/native/CUDA execution is pending the bounded job.
