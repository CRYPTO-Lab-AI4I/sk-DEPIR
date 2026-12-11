# Complete s16 GPU streaming integration

STREAM-046/047. **Approved and submitted as 94747; numerical results pending.**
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
User approved the reviewed resource expansion; job94747 is submitted. The
capacity estimate itself was not admission. Full
streaming s17–18, laptop/SSD performance and remote adapters remain unvalidated.
