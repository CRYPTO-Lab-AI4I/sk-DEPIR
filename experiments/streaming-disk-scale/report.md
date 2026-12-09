# Representative disk-reuse CPU/CUDA comparison

STREAM-030. **94476 passed and saved evidence verified.** The original correctness gate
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
Coalesced Go/native/CUDA execution subsequently passed 94476, recorded below.

## Verified result 94476

[Raw results](runs/scale-01/results.json), [complete CLI cases](runs/scale-01/cases.json),
[transform cases](runs/scale-01/fft-cases.json), [analysis](runs/scale-01/analysis.json),
[analysis script](analyze.py), [controller progress](runs/scale-01/progress.jsonl),
[transform profile](runs/scale-01/transforms.pprof), [profile summary](runs/scale-01/transform-profile.log).
Per-case CLI recipes, profiles, fresh/recovery JSON and native progress logs are
retained in the results directory. Original sources remain in the receipt cache.

Receipt/source revision match; all commands exited zero with no guard fired.
All 124 retained payload hashes were independently rechecked. Eight complete
encodings and ordinary recoveries match the original independent Go oracle;
32 transform samples match their array oracle. Scalar CPU/guarded transpose and
whole-square call-count regressions passed. No CUDA sanitizer was requested.

| s10 setting | Mean encoding time (2 trials) | Mean CLI time | Sampled process-group RSS (two trials) | Owned GPU | Working payload |
|---|---|---|---|---|---|
| Standard CPU | 1.437 seconds | 1.509 seconds | 53.738 / 52.434 MiB | 0 MiB | 16 MiB planned and retained |
| Reuse CPU | 5.301 seconds | 5.342 seconds | 55.719 / 56.430 MiB | 0 MiB | 8 MiB measured, including growing output |
| Standard GPU | 0.500 seconds | 1.844 seconds | 109.277 / 154.918 MiB | 12.093 MiB | 16 MiB planned and retained |
| Reuse GPU | 4.708 seconds | 6.199 seconds | 178.891 / 178.359 MiB | 12.093 MiB | 8 MiB measured, including growing output |

Same 24.237 MiB principal host encoding ledger in all settings; sampled RSS is
not a strict process peak and includes runtime/context beyond this ledger. Logical
aggregate read/write traffic is 214882760 bytes standard vs 239983048 bytes reuse
(11.68% more). Mean profiled encoding penalties: 3.69× CPU and 9.41× GPU. Output
ordering accounts for 3.846–4.356 seconds of reuse versus 0.068–0.087 seconds of
standard; coefficient stages remained comparable. Tiny chunk metadata/reclamation
and NFS file calls are implicated, not an extra arithmetic transform. This does
not isolate individual syscall costs or establish a laptop/SSD/full-size penalty.

The larger square and rectangular transform comparisons passed at 1M/2M values,
with reuse times generally comparable or lower in these profiled order-dependent
trials; no controlled speedup claim. Square logical I/O/call counts are unchanged;
rectangles add the predicted extra payload and 8192 file calls per transform in
this configuration. Complete per-shape timings/traffic are in `fft-cases.json`.
The bottleneck for the complete s10 reuse run is therefore currently ordering.

Controller elapsed 189.005 seconds; larger-transform phase 44.219 seconds with
301.922 MiB sampled group RSS. Retained block observations are endpoints only,
not physical peak/reclaim or snapshot guarantees. Source fixtures/reference
profile were reused, not recomputed. Defaults remain standard. Next isolate byte
suffix records at equal records per chunk, so packing is not conflated with a
chunk-count or arithmetic change; native-width field storage remains separate.
