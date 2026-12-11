# Complete s16 GPU streaming integration

STREAM-046/047. **94747 passed; independent full-file audit94753 passed.**
[Configuration](run.py), [Slurm wrapper](run.sbatch),
[capacity preflight](preflight.py), [saved plan](preflight.json),
[controller/provenance regression](test_controller.py), [analyzer](analyze.py),
[shared client runner](../streaming-client-cli/run.py),
[seeded fixture and tests](../../encoding/liftrs-shared/streaming_seeded_fixture_test.go).
Pinned source `ab3968b5638feef7efd121de271a8ba92edf6f05`; [receipt](submission.json).
Results destination `runs/gpu-01/`, new data `.cache/liftrs/streaming-s16-gpu/gpu-01`,
log `slurm-94747.log`. User approved the exact prepared limits on December 11, 2026.
Source snapshot preflight checked1226 inputs and exact runner/wrapper/shared-helper
match. Offline capacity/budget/provenance checks and shell syntax passed again.
Notifier registered outside Git in the host environment; no scheduler/job-log
monitoring or numerical result claim. Destinations may not exist before worker startup.

## Purpose and retained sources

Follow the verified complete s15 measurements: [CPU94713](../streaming-s15-cpu/report.md#verified-result-94713)
encoded in53 min 58 s and [GPU94621](../streaming-s15-integration/report.md#verified-result-94621)
in15 min 34 s. Exercise a complete larger database with the existing shared
CPU/optional-CUDA implementation, rather than another component-only sweep.
No encoding algorithm, default, serialized format or protocol behavior changes.

Two independently recorded HPC producers supply different artifacts:

| Retained source | Extent / provenance |
|---|---|
| Verified preprocessing, borrowed read-only |20854558905 bytes (19.422 GiB), `.cache/liftrs/gpu-preparation/s16-m2-t5/online.bin`; [producer72875](../gpu-preparation/runs/actual-01/results.json), revision `d9a80f092f8e9e6ca1b83a0552db37fef4c3d042` |
| Historical packed output, copied once as benchmark oracle |8589934592 bytes (8 GiB), `.cache/liftrs/cached-s16-encoding/encoding-01/encoding/word-packed.bin`; [producer73131](../cached-s16-encoding/runs/encoding-01/results.json), revision `ae27de56679ae031154cc3f290a04c753ecaed19` |

Code SHA256 `f33dc66cb3b616697866a298ad04dd3d4853fb98bf840f3c81976955bc895874`;
oracle SHA256 `1c68bfe60f3914b06e31995afc67d5bb3d0a6776c4750af836f8c9794ee18bb9`.
The code is a symlink from the later encoding cache and is not sealed in that
later producer's payload inventory: validate each artifact against its own producer,
rather than treating a passing unrelated manifest as its checksum evidence.
The runner pins the oracle producer-result hash, checks passing status and sealed
file hash, copies with bounded8 MiB buffers and SHA/progress counts, then fails
before encoding on any mismatch. The analyzer rereads both retained source files,
owned copies/output and producer manifest. This is benchmark plumbing, not a
remote-client adapter. Extra benchmark oracle storage is not required by production.

Generate only the packed input (1837344842 bytes,1.711 GiB) with the historical
Go `rand.NewSource(71)`/`Intn(1<<16)` sequence, streamed through64 KiB buffers;
no expanded message, preprocessing or reference encoding. Historical reference
source [uses that sequence](../../encoding/liftrs-shared/s15_firstuse_probe_test.go)
for [the s16 case](../../encoding/liftrs-shared/s16_firstuse_probe_test.go).
The generic fixture allows study degrees2–20/counts through2^40; those helper
bounds do not establish full encoding support or admit workloads. Small tests
check degree16/20 bit packing against the independent bit oracle, invalid bounds
before writes and historical/default versus explicit HPC provenance. Retained
native reference shares arithmetic; full agreement is a pipeline/layout check.

## Exact workload and approved resources

s16, dimension2, curve degree5, K918672421, N4294967296. Existing API/CLI with
64 MiB GPU tiles, transpose edge4096, prefix/full fused levels9/8 (one lower than
s15 to retain bounded tile size), four CPU workers for host/fused work, explicit
reuse disk mode, byte-aligned five-byte output records, native four-byte fields,
b12 buckets,256 KiB queues (1 GiB total),4 MiB tags. Both backend paths retain
one implementation of the file schedule; CUDA only replaces bounded operations.
The public output is tightly packed16-bit elements,8 GiB total.

| Resource | Proposed request or guard |
|---|---|
| Hardware |HPC one node,4 CPU cores, one H200 |
| Requested host RAM / sampled process-group RSS guard |16 GiB /12 GiB |
| Go soft limit / library host-buffer limit |8 GiB /2 GiB |
| Backend host reserve within library limit |8 MiB |
| Planned principal host + managed reserve |1097.688 MiB; sampled/physical peaks unmeasured |
| Owned GPU cap / allocation reserve |512 MiB /64 MiB; context/driver extra |
| Header plan device payload + reserve |320 MiB; actual owned buffers must be measured |
| New retained files / node-local scratch |48 GiB /4 GiB |
| Input preparation deadline |15 minutes plus15-second profile flush grace |
| CLI / complete controller / scheduler cutoff |4 /5 /6 hours |
| Rough encoding estimate |1–3 hours; not a bound |
| Maximum allocation charge |6 GPU-hours, excluding queue wait |

Runtime extrapolates s15, not a measured s16 guarantee; setup/checksum reads,
field geometry and HPC filesystem performance can vary. Controller/scheduler
headroom includes compilation, source/oracle checks, input preparation, encoding,
ordinary recovery, profile processing and final checksums. No redundant GPU
calibration/sanitizer job: retained bounded high-coordinate and complete s15
validation already cover those kernels. Larger case correctness remains pending.

Projected new payload peak:20 GiB work plus growing output +8 GiB benchmark
oracle +1.711 GiB input =**29.711 GiB**, plus binaries/profiles/metadata.48 GiB cap
leaves more than17 GiB headroom. Final8 GiB output overlaps consumed workspace and
is not added twice. Original19.422 GiB borrowed preprocessing remains real source
storage; no useful cache is deleted. A production client omits the duplicate oracle.
RAM and device caps stay unchanged from s15; storage and deadlines increase.
This explicit slower disk-saving mode is justified by client memory constraints;
there is no measured resident-versus-streaming time trade-off at s16 yet and no
library default change. Do not equate this disk budget with a laptop RAM requirement.

The older94621 ordinary CLI passed a header-only capacity check on the exact s16
shape (20 GiB work,320 MiB device plan, host plan below2 GiB), with retained-file
extents and producer checksum manifests checked. No full large-payload reread,
work allocation or GPU context was performed during this local preflight. The
admitted worker must repeat full source hashes, current-source builds/planning,
focused fixture checks and free-space checks before expensive encoding.
Save/flush timestamped native transform/pass/work counters and controller resource
observations about every30–60 seconds; retain profiles and partial results on
failure. Resource observations alone are not progress; log/profile overhead is
included in profiled timings. Numerical mid-transform restart is not implemented.

```sh
python3 -B -m unittest discover -s experiments/streaming-s16-gpu -p test_controller.py
python3 -B experiments/streaming-s16-gpu/preflight.py
python3 -B experiments/streaming-s16-gpu/run.py --check
bash -n experiments/streaming-s16-gpu/run.sbatch
# Only after approval and a pinned source commit:
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-s16-gpu/slurm-%j.log \
 experiments/streaming-s16-gpu/run.sbatch gpu-01 --revision <commit>
python3 -B experiments/streaming-s16-gpu/analyze.py
```

Offline budget/provenance/no-overwrite/bad-manifest/bad-file checks and capacity
preflight passed. Focused ordinary Go seed-packing/bounds/retained-fixture tests
passed, including HPC and historical provenance. Current full GPU s16 builds,
complete numerical encoding/recovery and physical peak memory remain unmeasured.
User approved the reviewed resource expansion; job94747 completed with worker
status passed. The independent full-file audit below remains pending. Full
streaming s17–18, laptop/SSD performance and remote adapters remain unvalidated.


## Worker result 94747 and pending independent audit

[Raw results](runs/gpu-01/results.json), [cases](runs/gpu-01/cases.json),
[phase progress](runs/gpu-01/progress.jsonl), [profile summary](runs/gpu-01/profile.log),
[Slurm log](slurm-94747.log). Worker status passed; all commands exited zero and
no guard fired. Receipt/revision and saved metadata/output/recovery consistency
checks passed after the completion notice. The worker checked the full output
against the retained oracle. Independent producing-source/plugin/file readback
remains pending; do not describe this as a completed independent audit yet.

| Worker measurement | Result |
|---|---|
| Encoding |4751.869 seconds (1 h 19 min 12 s) |
| Fresh CLI including setup/checks/profile flush |4782.523 seconds |
| Coefficient phase / output phase |3994.684 /757.185 seconds |
| Taylor work within coefficients |2552.831 seconds (53.7% of encoding) |
| Sampled peak process-group RSS |1379.590 MiB |
| Owned GPU buffers |257.569 MiB; context/driver extra |
| Observed work plus growing output |20 GiB |
| Final tight output |8 GiB;16 bits per element |
| Ordinary-build recovery CLI |60.947 seconds |
| Complete controller wall time |5111.575 seconds (1 h 25 min 12 s) |

Worker-reported output SHA256 matches
`1c68bfe60f3914b06e31995afc67d5bb3d0a6776c4750af836f8c9794ee18bb9`.
Encoding time is5.09 times the s15 GPU result, compared with4.27 in the simple
N-log-N estimate; the fused schedule also changes. No isolated scaling law or
statistical/consumer-GPU inference from single profiled warm HPC NFS jobs.
Preprocessing/oracle/profile/input/output remain retained; original code borrowed.

The complete saved-file audit must reread over40 GiB, so it is expected to exceed
30 seconds. Per the handoff rule, use the [CPU-only verifier](verify.py) and
[Slurm wrapper](verify.sbatch), invoking the [same independent analyzer](analyze.py).
No reference encoding or numerical benchmark is repeated. Four CPU cores,
16 GiB requested RAM, zero GPUs,4 GiB address-space cap,480-second worker cutoff
plus15-second termination grace and600-second scheduler cutoff; within reviewed
CPU resources. It creates only small logs/verification metadata, no data copy or
new large cache. Temporary producing-source snapshot is small and removed by the
existing analyzer. All expensive numerical profiles remain retained; no additional
CPU profile is needed for this checksum-only audit.

The shared analyzer retains every extent/SHA/source/output/recovery check and now
reports checksum byte progress and sampled RSS at bounded30-second intervals.
[Small-file regression](../streaming-client-cli/test_analyze.py) rejects wrong
lengths and same-length corruption and checks empty-file/progress behavior. The
audit runner pins its own source/wrapper/analyzer/config files, saves verification
status separately from immutable benchmark evidence, and seals the resulting
analysis. This avoids self-referential evidence hashes when verification status
changes. Results will be `verification/results.json` and `runs/gpu-01/analysis.json`.
No other jobs have been inspected.

```sh
python3 -B -m unittest discover -s experiments/streaming-client-cli -p test_analyze.py
python3 -B experiments/streaming-s16-gpu/verify.py --check
bash -n experiments/streaming-s16-gpu/verify.sbatch
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-s16-gpu/slurm-verification-%j.log \
 experiments/streaming-s16-gpu/verify.sbatch --revision <audit-commit>
```

After independent audit completion, reconcile the main table and larger runtime
projections. Then decide the representative s17-width integration/optimization
step before admitting full s17 storage (128 GiB native or80 GiB packed-field work).
The dominant Taylor phase remains the first runtime optimization target; smaller
field packing must keep its memory/time costs explicit. No s17 job admitted here.


Independent checksum audit **94753 submitted**, pinned audit source
`b6472ab3ca18f3aa99f0727b45d63c26ecf95cab`.
[Audit receipt](verification-submission.json), results destination
`verification/results.json`, log `slurm-verification-94753.log`.
Zero GPUs/four cores/16 GiB requested RAM/4 GiB address-space cap,8-minute worker
plus15-second termination grace/10-minute scheduler cutoff. Prepared source/
wrapper/analyzer/config checks, small-file regression, budget/syntax/doc checks
passed. The receipt pins five audit-source files. The numerical worker94747
is not relaunched. The notifier is registered outside Git in the host environment;
no audit scheduler/log/results or other-job inspection after submission. Wait for
the audit completion notice before claiming full independent validation.


## Verified result 94747; audit 94753

[Independent analysis](runs/gpu-01/analysis.json), [audit result](verification/results.json),
[audit receipt](verification-submission.json), [audit log](slurm-verification-94753.log).
The earlier worker measurements are now independently verified:1226 producing
source hashes, compiled plugin seal, retained preprocessing/oracle provenance,
all11 saved payload/source file extents and full SHA256 digests, complete canonical
output, source/commit binding and ordinary-build recovery passed. Readback covered
48461713048 bytes (45.133 GiB). Audit wall time125.733 seconds, peak Python RSS
44.660 MiB, zero GPUs. Handler verified the audit receipt/source/analysis and small
saved-evidence seals without repeating the large reread.

Encoding **1 h 19 min 12 s**, sampled host RSS **1379.590 MiB**, owned GPU buffers
**257.569 MiB**, work plus growing output **20 GiB**, tight encoded output **8 GiB**.
Complete numerical controller wall **1 h 25 min 12 s**; separate post-run audit is
not added to encoding latency. The primary table and README now show passed.
One profiled warm HPC NFS run with shared native reference arithmetic; no laptop/
SSD/consumer-GPU, statistical or physical-peak claim.

Using the measured s16 time, a simple4x-domain/deeper-transform model with a rough
2x allowance for wider slots at s17+ gives GPU reference values about11 hours for
s17 and48 hours for s18. Coarse ranges remain9–26 hours and1.5–5 days; these are
estimates, not bounds or new support. CPU projections remain based on s15; CPU s16
streaming is unrun. Optional packed fields project80/384 GiB work rather than
native128/512 GiB at s17/18, with complete runtime costs unmeasured.

Next [larger bounded Taylor batches](../streaming-taylor-batches/report.md) target
the measured53.7% Taylor share and compare s17 native/packed fields before a full
s17 resource proposal. This does not claim that a component gain is a complete
encoding gain, nor admit a larger full run.


## Reused audit context (STREAM-051)

The CPU-only audit runner now accepts an experiment directory/source list, keeping
its original defaults. Target benchmark ID/case name derive from that experiment's
receipt; case paths are checked before use. The full s16 batch pair reuses this
same audit rather than duplicating source/file/output verification. Existing limits,
progress, source seals and separate verification records remain unchanged.
[Context/path regression](test_verify.py), [pair wrapper](../streaming-s16-batches/verify.py).
Historical94753 remains tied to its recorded source; no old evidence was rewritten.
