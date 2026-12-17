# Configurable union snapshots with coupled client I/O

STREAM-113, December 17, 2026. **Completed: passed96922.** See [verified results](#verified-result96922).
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller regression](test_controller.py),
[shared coupled operator/oracle](../../encoding/liftrs-shared/streaming_coupled_profile_test.go),
[client CPU correctness](../../encoding/liftrs-shared/streaming_taylor_snapshot_cpp_test.go),
[client GPU correctness](../../encoding/liftrs-shared/streaming_taylor_snapshot_gpu_test.go),
[admission/model/state checks](../../encoding/liftrs-shared/streaming_taylor_snapshot_test.go).
Source revision, tool paths, exact commands, resource observations and payload
seals are retained with the submission and worker results.

## Decision and implementation

[96918](../streaming-taylor-union/report.md#verified-result96918) passes 48 true
prefix/full geometry cases and 384 CPU/GPU calls. Window assembly/update sums
improve on both backends, but absolute timings are small, one GPU case regresses,
and private I/O/decode is excluded. Integrate the mode explicitly and check the
complete coefficient operation with real byte-field private I/O and pipeline
caching. No full-size database benchmark per RAM point is justified here.

`StreamingTileOptions.TaylorSnapshot` selects empty/`packed` (existing default)
or `union` independently for Prefix and Full. Union requires coalesced reads.
`pir-encode -taylor-reads coalesced -taylor-snapshot union` overrides both; JSON
can choose mixed modes. CPU/GPU callbacks share the existing scheduler/source
geometry and arithmetic. The local adapter passes only the live compact prefix;
no inactive padding reaches native code. A prepared snapshot authorizes one
update, errors clear live state and cannot replay old payload. Missing callbacks
are rejected before file mutation. MPI/distributed storage adapters are unchanged.

Union/packed options have distinct exact range/transform model keys. Existing
packed calibrations do not price union; no model/default promotion or full-size
forecast change. CUDA remains optional; the optional union plugin symbol must be
present when requested. Existing packed API/default and faster fitting paths stay
available. [API/CLI usage](../../docs/streaming-client.md#explicit-taylor-snapshot-selection).

## Memory/time trade-off

Union avoids duplicate/padded source expansion and GPU upload, adding bounded
map construction/validation and indexed lookup. At most 1 KiB transient host map
and 1 KiB kernel argument metadata remain covered by backend reserves. No new
persistent device or full-domain array, transform, recomputation or private-disk/
output layout change. Initially retain existing coalesced staging allocation,
RAM admission and Taylor batch limits in both modes. This isolates representation
from RAM tuning; no host-memory reduction is claimed. Private read calls/bytes
should be identical because coalesced reads already merge sources. Complete
runtime benefit/regression remains unknown until this measurement.

## Workload and validation

Reuse the established synthetic five-FFT coefficient operator at fields 17/18,
full 2^22/prefix 2^21 elements, dense deterministic P/message and sparse degree-one
G. Zero cache and serialized 30% (s17)/16% (s18), both CPU and GPU. Eight cases per
mode, 16 total. Both ordinary builds use shortcuts=0, product-bits=4, clmul=0 and
identical explicit per-owner clmul arithmetic; only TaylorSnapshot changes.
Portable CPU resident FFT plus independent Go multiplication remains the full
oracle. Tiny independent direct Go convolution checks the oracle on both backends.

Compare every coefficient and paired file hash; logical I/O, cache loads/flushes,
transform counts and owned device memory must match. Retain Taylor, row, column,
transpose and pointwise phase clocks separately. Final flush/fsync is inside;
setup, fixture/oracle construction and final readback/hash are outside. Profiles
cover the whole fixture, including excluded oracle work. Fixed order, profiled
warm HPC NFS and sparse generator/small geometry limit extrapolation; no consumer,
true-domain complete-runtime or statistical-bound claim.

Before numerical work, check tiny complete canonical outputs for packed/union
Prefix/Full combinations on CPU and GPU; byte fields/records and disk reuse run.
CPU native window tests retain independent scalar Go polynomial/field targets,
source preservation and malformed-input cases. CUDA-free checks cover plan/CLI
flags, same resource ledger, exact model keys, missing-callback nonmutation,
one-use snapshots and coalesced/poisoned-padding behavior. A local s17 plan test
initially used output settings sized for tiny cases; corrected before admission.
No allocation was spent on that fixture error.

## Resources, logging and reproduction

Unchanged HPC admission: one node, one H200, four CPU cores, 16 GiB requested RAM,
12 GiB process RSS guard, 8 GiB Go soft cap, 512 MiB owned device cap (context extra),
2 GiB new retained / 4 GiB scratch, 450 seconds numerical per mode, 1200-second
controller / 1800-second scheduler, no requeue. Same bounded private buffers,
pipeline cache and independent references as verified 96893. Extra closure/map
state is metadata-sized and covered by runtime reserves. Project retained files
under 1 GiB plus binaries/profiles, preserving previous caches.

96893 used 397.730 seconds controller and 113.678/103.530 seconds numerical modes.
Expect roughly 4–9 minutes after allocation here, not a bound; 450/1200/1800-second
deadlines retain headroom. Reuse shared guarded launch/source/plugin/payload
seals, fresh namespaces, tool/shared-path/free-space/scheduler preflight. Completed
case results and profiles persist incrementally. Native/phase progress is counted
and timestamped; 30-second resource observations do not imply forward progress.
Instrumentation remains inside profiled component clocks. No monitoring after
submission; wait for completion notice before analyzing saved results.

```sh
python3 -B -m unittest discover -s experiments/streaming-union-client -p test_controller.py
python3 -B experiments/streaming-union-client/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-union-client/slurm-%j.log experiments/streaming-union-client/run.sbatch client-01 --revision <full-commit>
python3 -B experiments/streaming-union-client/analyze.py
```

Expected results runs/client-01/; retained references and binaries at
.cache/liftrs/streaming-union-client/client-01/. Freeze literal source before
submission. Verify each policy's source/library/binary/profile/reference evidence,
then revise only supported configuration costs, keeping all other phases and
uncertainty explicit. No slower mode becomes an automatic default when faster
known fitting alternatives remain available.


The tiny wide-field coefficient regression explicitly disables local fusion,
forcing union windows through actual 5-byte private decoding and partial
serialized/native cache views at fields17/18. The usual dimension8 fixture is
all-fused and would miss that path; numerical timed schedules stay unchanged.
Both CPU/GPU quick checks include this regression. Local plan fixture sizing
was corrected before any allocation; no experiment budget was spent on it.


## Submitted96922

[Receipt](submission.json), [submission preflight](submission-preflight.json),
[local checks/source hashes](local-preflight.json). Frozen source
7a5f1bc135e04d38a3af666eefdf7b20f3e2c471;1522 build inputs.
Results runs/client-01/;log slurm-96922.log;cache as specified above. Source
snapshot/shared paths/tools/fresh namespaces/free space/scheduler preflight passed.
CUDA-free shared/CLI 0.045/0.014 seconds; native CPU/Go-CUDA binding checks including
forced-unfused wide byte-I/O/partial-cache union and tiny canonical mixed choices
passed 0.120 seconds. Model-key/missing-backend/state/padding tests and two
controller regressions pass. Device correctness and paired clocks run in allocation.

Completion notifier registered locally/excluded from Git; registration valid,
delivery/wakeup not tested. No agent monitoring or result claim yet. On completion,
verify both binaries/plugins/profiles, all payloads and 16 coefficient cases;
separate Taylor from storage/transpose variation. Retain the prior fitting paths
and report any backend-specific difference before pricing union configurations.


## Verified result96922

[Analyzer](analyze.py), [analysis](runs/client-01/analysis.json),
[raw cases](runs/client-01/cases.json), [controller](runs/client-01/results.json),
[Slurm log](slurm-96922.log). Frozen source
7a5f1bc135e04d38a3af666eefdf7b20f3e2c471: 1522 build inputs, both binaries/plugins,
profiles and 48 payloads (601.600 MiB) verified. All 22 controller commands exited
zero; no guard fired. All 16 coefficient/oracle/paired-hash/cache/device/logical-I/O
checks passed. Tiny independent canonical CPU/GPU output for mixed Prefix/Full
choices, forced-unfused wide byte-I/O/cache cases, source/padding/input errors,
exact model keys and ordinary builds passed before numerical work.

| Field / cache | CPU packed → union total | CPU total change | CPU Taylor change | GPU packed → union total | GPU total change | GPU Taylor change |
|---|---|---|---|---|---|---|
|s17 / 0% |14.582 → 13.385 s |−8.2% |−14.7% |11.091 → 9.956 s |−10.2% |−38.5% |
|s17 / 30% |11.870 → 11.882 s |+0.1% |−16.4% |8.031 → 6.866 s |−14.5% |−38.6% |
|s18 / 0% |13.922 → 14.091 s |+1.2% |−17.2% |10.638 → 9.498 s |−10.7% |−36.4% |
|s18 / 16% |12.948 → 11.974 s |−7.5% |−15.7% |9.343 → 9.184 s |−1.7% |−36.2% |

Taylor improves consistently, including byte-field private I/O, on both backends.
Complete totals include unrelated transpose variation: CPU s18/no-cache transpose
6.836→7.622 s exceeds the 0.694-second Taylor saving, and CPU s17/cached transpose
4.830→5.402 s offsets most of the 0.660-second saving. GPU s18/cached transpose
6.744→7.264 s similarly masks Taylor benefit. Do not select fastest totals, claim
universal full-client acceleration, or assign transpose gains to union arithmetic.
Keep both modes explicit; fitting packed paths and library defaults remain intact.

Controller 358.702 seconds (5 min 58.702 s); numerical fixtures 102.297/97.072
seconds include reference/profile work excluded from listed component clocks.
Sampled numerical RSS 480.055/483.754 MiB; maximum command RSS 634.211 MiB during
build. These are fixture/process values, not isolated client memory. Owned GPU
14.138 MiB in both modes, context extra. Cache, logical I/O, private storage and
staging allocation are unchanged. HPC Xeon 6710E, four workers, one H200; hardware
records retained. Profiles/references/caches remain reusable.

The [complete forecast update](../streaming-complete-forecast/report.md#union-phase-selection-stream-114)
uses only matched Taylor-phase response, leaving row/column arithmetic, transpose,
pointwise, setup, output and transport separate. Explicit geometry transfer and
zero/full sensitivities remain necessary; this smaller synthetic sparse-generator
geometry does not determine full-size speedup. No additional full-size benchmark
per RAM point is proposed.
