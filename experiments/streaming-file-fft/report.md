# Shared file-backed additive FFT integration

STREAM-008. **90709 passed independent source/file/profile/oracle review.** [Receipt](submission-fft-01.json) pins source41aad8e. This is
a transform component, not database encoding or public client support.

## Implementation and correctness boundary

[Shared schedule/storage](../../encoding/liftrs-shared/streaming_fft.go),
[dry-run checks](../../encoding/liftrs-shared/streaming_fft_test.go),
[independent CPU Horner/inverse tests](../../encoding/liftrs-shared/streaming_fft_cpp_test.go),
[CPU/CUDA worker](../../encoding/liftrs-shared/streaming_fft_cuda_test.go),
[bounded CPU windows](../../encoding/liftrs-cpp/taylor.go),
[native correctness/admission tests](../../encoding/liftrs-cpp/taylor_test.go),
[controller](run.py), [runner](run.sbatch), [controller regression](test_controller.py).

The executor owns bounded value/serialization tiles and two private work files.
It calls the existing additive stage order and separable schedule, shared with
resident/distributed transforms: forward Taylor, columns, rows; inverse reverses
them. Two out-of-place file transposes expose contiguous complete column vectors.
The canonical row-ordered result always returns to the first work file. Files
must be separate regular stores; input extent/alias checks and complete sparse
metadata admission precede mutation. Failures leave private intermediates partial,
with no publication or restart guarantee. Immutable code artifacts must never be
passed as mutable work files. Callbacks own field/code provenance and exact
metadata; storage shape checks are not authentication.

Local low Taylor levels are explicitly grouped while complete blocks fit.
Higher levels use the existing bounded target/source-window ticket schedule and
source trimming. New CPU window bindings share one target-update helper with
native full-array gather passes; no arithmetic recurrence is copied. CUDA uses
its existing validated Taylor windows and parallel vector kernels unchanged.
CPU adapters are CUDA-free. Ordinary storage builds need neither native backend.

The explicit `cuda-hybrid` composition uses CPU fused local Taylor groups plus
CUDA high windows/vectors. It does not silently fall back when CUDA is missing;
construction/kernel errors fail the case. Both compositions have identical code
parameters, file representation, I/O schedule and fused group boundaries.
No existing resident encoder/default changes. Callback/native scratch, device
payloads, tables, runtime and OS cache remain separate from storage tiles.

The general streaming planner now inventories CPU worker scratch over every
prefix/full row/column axis. With a non-power-of-two tile, shorter prefix vectors
can expose more workers than the longest vector; a focused cap regression covers
that previously underestimated case. Default64 MiB plans are unchanged.

## Admitted resources and cases

One HPC H200,4 allocated CPU cores/4 native CPU workers,16 GiB requested RAM,
12 GiB process RSS guard/8 GiB Go soft cap,512 MiB owned-device cap,
2 GiB new retained cache/4 GiB scratch,10-minute test/20-minute controller/
30-minute scheduler. This is a subset of the existing16-core/one-H200 bounded
approval, not a resource increase. Context/driver device memory is additional to
owned payloads. Go1.27.3/GCC14.2.0/CUDA12.9.1,sm90 plugin. CPU ordinary builds
remain independent of CUDA/MPI.

| Field | Transform | Width | Tile words | Fused levels | Planned live storage payload |
|---|---|---|---|---|---|
| s4 |256 points, complete field domain |4 bytes |256 |2 |4 KiB |
| s6 |4096 points, complete field domain |4 bytes |256 |2 |4 KiB |
| s16 |2^20 points, bounded subdomain |4 bytes |8192 |3 |128 KiB |
| s18 |2^20 points, bounded subdomain |8 bytes |8192 |3 |256 KiB |

Large cases use64×64 file-transpose tiles so they fit the deliberately small
integration budget. This is **not** a performance comparison of tile sizes;
90706 selected larger tiles for the eventual admitted fast path. Small tiles
force higher Taylor windows and repeated file batches, exercising composition
without full-scale data. Both modes use the same explicit shapes. Four-tile
storage ledger conservatively includes still-live raw/value tiles plus two
transpose tiles; vector interleaving is smaller than that peak. CPU vector
scratch is32 KiB in the large cases, in addition to the ledger. Runtime heap
retention, field tables, native metadata, CUDA context and OS cache are extra;
complete process guard applies. All ownership must be reconciled before a public
client admission claim.

Fixtures generate dense deterministic masked words; no cryptographic randomness
is claimed. Test-only resident native oracle arrays are at most three2^20-word
uint64 arrays plus narrow/wide fixture/serialization copies, outside driver RAM
accounting but inside measured/guarded process RSS. The production storage core
never creates a full-domain input/output/index array. Every forward file equals
the independent resident CPU result; each inverse equals the original input.
Small CPU schedule tests independently evaluate scalar Go Horner at every point,
including odd dimensions, forced windows and multiple local fusion settings.
New native window tests cover invalid shapes/values before mutation and a genuine
aligned block above2^32. No GPU arithmetic changed, so existing sanitizer evidence
is retained rather than repeating an unchanged kernel suite here.

## Methodology, costs and retained evidence

Run CPU then explicit hybrid, one forward/inverse pair per case. These are
correctness/profile diagnostics, **not repeated latency baselines or speedup
claims**. Time the entire driver, private scratch sizing/metadata checks/storage
allocation, all file I/O, native/GPU callbacks/transfers and final first-file fsync.
Also record Taylor/rows/columns/transpose clocks (nested in total), logical
read/write calls/bytes, synchronous GPU tile calls, H2D/D2H payload bytes and owned-device memory. Payload counters exclude setup/metadata transfers (accounted in controller/setup, not transform clocks). Exact file counters must match
between backends in each direction. Backend setup, resident oracle, input
creation, forward archival copy, hash/inverse readback and profile summary are
outside transform clocks but inside controller time. Source is warm; record
filesystem type. No local SSD/laptop or full s18 runtime extrapolation follows.

Useful timestamped phase/level/batch counters and bounded native progress remain
active. `LIFTRS_GPU_TAYLOR_PROGRESS=bounded` prevents per-window native log floods;
host logs identify completed/total work and phase boundaries, not mere heartbeat
progress. Save each completed case before proceeding. Small genuine cases run
first in the same allocation; existing stage measurements and conservative
buffer/call bounds supply deadline headroom, with no extra calibration job.
Forced termination can interrupt profile finalization; keep partial cases/logs.

Retain source manifest, `results.json`, `cases.json`, `cpu.pprof`, `profile.log`,
`filesystem.log`, build/test/progress/Slurm logs under `runs/fft-01/`. Raw files
remain under `.cache/liftrs/streaming-file-fft/fft-01/data/`: input, resident oracle,
CPU/hybrid working and transpose files, plus forward archives. Approximately
96.13 MiB total (all exact sizes checked), within2 GiB. Work files after inverse
match input; transpose scratch is hashed for reproducibility, not a canonical
result. Do not remove expensive unrelated caches or publish these test artifacts.

## Reproduction

```sh
python3 experiments/streaming-file-fft/test_controller.py
python3 experiments/streaming-file-fft/run.py --check
CGO_ENABLED=1 go test -tags liftrs_cpp ./encoding/liftrs-shared ./encoding/liftrs-cpp \
  -run '^(TestStreamingFileFFT|TestStreamingPlan|TestBoundedCPUTaylor|TestWideMatrix)' -count=1 -timeout=20s
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-file-fft/slurm-%j.log \
  experiments/streaming-file-fft/run.sbatch fft-01 --revision COMMITTED_REVISION
```

Fresh namespace and pinned source are required. The controller builds the CUDA
plugin and combined test executable inside the allocation, checks tools/inputs,
checks all sample/oracle/inverse/I/O/owned-memory invariants, rereads every retained
file SHA/size, and retains CPU profiling. Submission is not success; hand off
without monitoring after registering the existing completion notifier.

Next after verified integration: stream pointwise/prefix products and verified
spectrum/P sections through this same bounded storage schedule; integrate final
canonical ordering/tight packed sink. Measure complete traffic/setup/encoding
before admitting full s16–18 work. Permutation/masking stay deferred. No full
low-memory database encoding or new s18 ETA is established by this transform test.

## Submission90709

[Immutable receipt](submission-fft-01.json), source41aad8e, fresh `runs/fft-01/`,
[Slurm log](slurm-90709.log). Same one-H200/512 MiB-owned,4-core/16 GiB-host/
30-minute subset of existing approval. Exact pinned-source preflight passed1018
build inputs. Ordinary/optional-tag CPU Horner/window/inverse/planner checks,
native regressions, combined vet/controller/syntax checks passed before submission.
Source/receipt committed separately; no agent monitoring. Submission is not success.

## Verified result90709

[Receipt](submission-fft-01.json), [review script](analyze.py),
[analysis](runs/fft-01/analysis.json), [raw results](runs/fft-01/results.json),
[samples](runs/fft-01/cases.json), [profile](runs/fft-01/cpu.pprof),
[profile summary](runs/fft-01/profile.log), [filesystem](runs/fft-01/filesystem.log),
[Slurm log](slurm-90709.log). Review with `python3 experiments/streaming-file-fft/analyze.py`.

Source41aad8e,1018 build inputs and96.13 MiB retained files independently verify.
All CPU/hybrid forward/oracle/inverse hashes, exact shared I/O counts, transfer
coverage and resource/command checks pass, no guard events. Controller88.886 s,
worker17.760 s, sampled worker RSS200.160 MiB. Largest owned device payload3.194 MiB.
HPC one H200/4 CPU cores/16 GiB requested RAM; warm shared **NFS**. Profile enabled.

| Field /points | CPU forward /inverse | Explicit hybrid forward /inverse |
|---|---|---|
| s4 /256 |0.0676 /0.0582 s |0.1294 /0.0620 s |
| s6 /4096 |0.9806 /1.0355 s |0.9799 /1.0174 s |
| s16 /2^20 |1.3147 /0.9794 s |1.0662 /0.7199 s |
| s18 /2^20 |1.7755 /1.1110 s |1.4862 /0.8465 s |

These are one profiled diagnostic/backend/direction, with small forced integration
tiles, fixed backend order and first allocation/file-write effects. They are not
repeat latency baselines or full-encoding speedups. Resident oracle/setup/hash
readback is outside transform clocks, inside controller. No laptop/SSD ETA follows.

The s18 sample reads361.973 MiB and writes81.973 MiB per direction. Hybrid performs
7743 synchronous GPU calls and477.70 MiB payload **each way** per direction,
excluding setup. Its Taylor interval0.644–0.728 s exceeds CPU0.581–0.596 s in this
small-window case; GPU vector acceleration can still improve total. File transpose
forward versus inverse costs differ due to file first-write/cache effects. Do not
interpret aggregate improvement as proof every GPU stage wins. No implicit backend
switch is selected. High-window batching/source reuse and larger admitted tiles
remain necessary before full-size work or a credible runtime projection.

**Decision:** correctness gate for shared CPU/hybrid file FFT passed. Continue
[streamed spectrum-section multiplication](../streaming-file-product/report.md),
then prefix products/verified code sections/canonical packing; retain the explicit
high-window traffic optimization task. This test is not a full client/encoder.
