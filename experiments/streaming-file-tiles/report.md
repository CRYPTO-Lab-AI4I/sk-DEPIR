# Dense file-fed CPU/CUDA tile comparison

STREAM-004. **90698 and90702 passed independent review.90702 does not show a consistent blocked-copy gain; production retains the simpler scalar traversal.**
[Controller](run.py), [Slurm entry](run.sbatch), [controller self-check](test_controller.py),
[bounded test workload](../../encoding/liftrs-shared/streaming_vectors_test.go),
[new CPU operation](../../encoding/liftrs-cpp/vector.go),
[GPU operation validation90693](../streaming-batch-gpu/report.md#verified-result90693).
Producing source is pinned at submission; results will be `runs/dense-01/`.

## Why this follows90693

90693 checked correctness and latency of four mostly-zero long vectors on one
H200. Its old/new GPU ratios are not representative of a dense database, and
it excludes file decoding/layout/writeback. The matching bounded native CPU
operation now uses the same matrix metadata/global origins/interleaved tile
contract as CUDA. Reuse shared `rankVectorRows` for both backends rather than
duplicating packing/scheduling. This next comparison fills those specific
measurement gaps before constructing the SSD encoder; no full encoding follows.

## Scope and method

Two shapes: s16 (four-byte slots,65536 coefficients/vector) and s18 (eight-byte
slots,262144 coefficients/vector), each32 dense vectors at the last32 global
rows. Native CPU uses8 workers; CUDA uses the explicit parallel bounded stage.
Metadata belongs to the full canonical2^(2s) domain but only the local tile is
allocated. All coefficients are initialized by a deterministic xorshift sequence,
seed0x9e3779b97f4a7c15+s; this is benchmark data, not cryptographic randomness.

At s18 the tile is64 MiB. Live payload inventory: raw read/encoded byte buffer64
MiB, row-major values64 MiB, interleaved shared-operation tile64 MiB, and CPU
worker scratch16 MiB, plus field tables/plans/runtime. The CPU scratch uses
uint64 even for narrow file words and is supplied explicitly by the caller.
GPU retains two64 MiB tiles plus tables/plans; no new whole domain or unbounded
transfer queue. Total device ownership must remain below512 MiB. Live host array
payload for the s18 comparison is about208 MiB before metadata/runtime. At s16
it is28 MiB. No full-size database, information-set map or spectrum is allocated.

Source input is generated once and saved locally. Each timed sample includes:
file open/read, little-endian decode, row-to-interleaved packing, CPU/CUDA
operation (including GPU upload/synchronization/download), inverse layout,
little-endian packing, output write and fsync. Input generation, field/table/plan
setup, source verification and post-sample hash readback are outside the sample;
complete controller time includes them. First CUDA sample includes its lazy
bounded device-tile allocation; second is reused. Two samples/backend reverse
order on the second pass (CPU/CUDA, CUDA/CPU). Report each sample rather than
claiming a robust median or controlled cold-cache baseline.

Every output byte hash must match CPU/CUDA/repeat, and the controller independently
rehashes all retained files. No field arithmetic is newly implemented. New CPU
operations have independent Go polynomial/Horner and inverse/error tests, with
small dense scalar tests already validating native arithmetic. The GPU stage
passed14 normal and14 small sanitized checks in90693; this experiment does not
repeat that sanitizer suite or claim new full-domain FFT validation.

**Filesystem is the actual shared HPC cache path**, recorded with `df -T`.
Warm input/kernel/metadata behavior and OS cache may dominate; this is not a
local-NVMe bandwidth benchmark, physical-disk traffic measurement, or consumer
GPU result. Timed fsync does not establish remote service upload latency.
The component stops after one row-vector stage: Taylor conversion, full transposes,
remaining encoding operations, canonical output sorting, bit packing and network
transport are not implemented or timed here. Do not extrapolate the full s18 ETA
from this single-stage speedup.

## Resource admission and execution

Reuse the prior16-core/16-GiB-host/one-H200/512-MiB-owned-device/30min validation
ceiling.12 GiB process RSS guard,8 GiB Go soft limit,2 GiB new cache and4 GiB
scratch;20min controller,10min worker plus termination allowance. Actual native
CPU operation uses8 workers. Work files total360 MiB: one input and four output
files per shape, retained with hashes. Builds/binaries/profiles are additional
within the2 GiB cache cap. No resource increase or fullclient admission inferred.

Shared guarded controller handles source pin/snapshot, executable/allocation/path
preflight, host headroom, storage/RSS/deadline guards and retained CPU profiling.
Job-side native/Go phase records report completed vectors; resource observations
are explicitly not progress. Controller validates exact shape/sample coverage
and rejects hash, scratch-ledger or device-cap mismatches; pure regression
checks those failure paths without a GPU. Preserve all prior caches/profiles.

```sh
python3 -B experiments/streaming-file-tiles/run.py --check
python3 -B experiments/streaming-file-tiles/test_controller.py
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-file-tiles/slurm-%j.log \
 experiments/streaming-file-tiles/run.sbatch dense-01 --revision COMMITTED_SOURCE
```

Saved phase results/profile/logs go to `runs/dense-01/`; fixture/output files and
compiled binary/library remain in `.cache/liftrs/streaming-file-tiles/dense-01/`.
Retain normal evidence even if later profile/hash review fails. After submission,
hand off without scheduler polling or live-log analysis; verify saved evidence
only on the completion notice.


## Submission90698

[Immutable receipt](submission-dense-01.json), pinned **6311878**, fresh
`runs/dense-01/`, log `slurm-90698.log`. Same bounded one-H200/16core16GiB-host/
512MiB-owned/30min envelope,8 nativeCPU workers. Source/guard/profile/checksum
and explicit shared-filesystem logging retained. Submission is not success;
await completion notice and verify saved evidence before updating performance.

## Verified result90698

[Immutable receipt](submission-dense-01.json), [source/file/profile review](analyze.py),
[analysis](runs/dense-01/analysis.json), [raw results](runs/dense-01/results.json),
[phase samples](runs/dense-01/dense-tiles.json), [CPU profile](runs/dense-01/cpu.pprof),
[profile summary](runs/dense-01/profile.log), [filesystem](runs/dense-01/filesystem.log).
Source6311878,995 pinned source inputs,360 MiB of retained input/output payloads,
all file hashes and nonempty CPU profile reconcile. Controller78.264s includes
build/setup/review; worker8.857s. Maximum sampled worker RSS588.160 MiB; maximum
retained owned GPU payload131.069 MiB, context/driver separate. GPU objects remain
alive during CPU samples; their reported device ownership is process state, not
a CPU-only encoder requirement. Shared cache filesystem is **NFS**, not local SSD.

| Dense32-row sample | CPU complete tile time | CUDA complete tile time | CUDA layout+operation interval |
|---|---|---|---|
| s16,8 MiB tile |0.421–0.464 s |0.075–0.118 s |0.051–0.094 s |
| s18,64 MiB tile |2.139–2.348 s |0.444–0.470 s |0.295–0.321 s |

All CPU/CUDA/repeat hashes match. Timings include file read/decode, local layout,
operation (including GPU transfers/synchronization), re-encode, file write/fsync;
setup and post-sample hash readback are separate. Two reversed-order samples are
diagnostic, not a robust cold/warm latency baseline. Initial CPU samples include
first-touch effects; first CUDA samples include lazy tile allocation. No full
FFT/Taylor/encoding/sorting/packing/upload cost or laptop ETA follows.

The retained CPU profile places1.03 CPU-seconds directly in the uint64 shared
`rankVectorRows` helper across the suite; its cumulative4.55 CPU-seconds include
native callbacks and must not be interpreted as layout time alone. CUDA samples
still spend~0.30s in the combined layout+operation interval. This supports a
matched layout experiment, not an assertion that all of that interval is copies.
Next separate native backend call time from packing/allocation/notice overhead
and compare the exact old scalar traversal to a blocked copy with identical data,
kernels, budgets and writes.

## Matched layout follow-up

At source875f6c4 the shared packing used a32x32 transpose block with33-word stride in a fixed
local scratch array, reading/writing contiguous runs rather than revisiting many
power-of-two-strided vectors coefficient by coefficient. It adds at most8.25 KiB
per eight-byte copy call (4.125 KiB for four-byte words); the planner exposed
`LayoutScratchBytes` at that revision (removed when production reverted). No additional full tile/thread pool/SSD bytes or GPU
roundtrips. That revision retained the scalar traversal in the experimental test for a matched baseline. After90702, scalar traversal is production again and the blocked candidate lives only in tests; there is no public layout mode.

The revised worker enables `PIR_STREAM_TILE_COMPARE_LAYOUT=1` and compares
scalar/blocked ×CPU/CUDA ×two reversed-order repeats. All eight output hashes
must match for each field. It records backend callback time and combined layout
allocation/copy/notice overhead separately. File decode/write/fsync boundaries
remain unchanged. Source6311878/90698 is the original baseline above; use a new
pinned source and fresh `layout-01` namespace for the follow-up.

Retained data rises from360→648 MiB (one input and eight outputs per field),
still below the existing2 GiB cache cap with binaries/profiles. Host/device limits,
worker counts and time ceilings are unchanged. Independent coordinate/tail tests,
rank-matrix round trips and scalar-vs-blocked fixture agreement pass; GPU/device
kernels are unchanged. The result below does not establish a consistent improvement; retain the simpler scalar traversal. This is a data-locality
optimization, not a lower-memory mode or new full-client admission.


## Verified result90702

[Immutable receipt](submission-layout-01.json), source **875f6c4**;
[review script](analyze.py), [analysis](runs/layout-01/analysis.json),
[raw results](runs/layout-01/results.json), [samples](runs/layout-01/dense-tiles.json),
[profile](runs/layout-01/cpu.pprof), [profile summary](runs/layout-01/profile.log),
[Slurm log](slurm-90702.log). Review with:

```sh
python3 experiments/streaming-file-tiles/analyze.py layout-01
```

All996 pinned source inputs,648 MiB retained input/output payloads, sample coverage,
forward hashes and profiles verify. Every command exited0 without a guard event.
Controller80.351 s includes builds/setup/checks; worker14.257 s. Maximum sampled
worker RSS636.660 MiB; maximum retained owned GPU payload131.069 MiB. Hardware
and limits are unchanged: HPC, one H200,8 active CPU workers/16 allocated cores,
16 GiB requested host RAM,512 MiB owned device cap. Context/driver memory is separate.

| s18,32 dense rows,64 MiB | Scalar traversal | Blocked candidate |
|---|---|---|
| CPU complete tile time |2.027–2.092 s |1.903–2.019 s |
| CPU backend call |1.706–1.779 s |1.711–1.781 s |
| CPU layout/allocation/notice overhead |0.076–0.085 s |0.066–0.110 s |
| CUDA complete tile time |0.314–0.357 s |0.314–0.343 s |
| CUDA backend call, including transfers/synchronization |0.058–0.067 s |0.059–0.067 s |
| CUDA layout/allocation/notice overhead |0.069–0.097 s |0.096–0.101 s |

Two reversed-order repeats are insufficient for a stable complete-time speedup.
Copy overhead overlaps or worsens, while read/decode and write/fsync vary;
initial CPU touch and first CUDA allocation remain inside their samples. At s16,
CPU backend calls are0.346–0.352 s and steady CUDA calls0.0081–0.0087 s, with
first CUDA scalar allocation taking0.0365 s. All output hashes agree with90698.

**Decision:** restore the simpler scalar traversal in production, remove its
unused block-scratch ledger, and retain the correct blocked candidate only in
benchmark/test code. No default slower or lower-memory mode is introduced.
Stop micro-tuning this copy and continue [complete-block Taylor pass fusion](../streaming-taylor-blocks/report.md)
and file-transpose/pass reduction. These are warm shared **NFS** component
measurements, not SSD/laptop results, a full FFT/encoder or an updated s18 ETA.
