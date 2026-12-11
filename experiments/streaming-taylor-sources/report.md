# Current-batch Taylor source reads

STREAM-055/056. Job94776 passed and verified. No new numerical
algorithm, public option, file representation or default. [Runner](run.py),
[Slurm wrapper](run.sbatch), [regressions](test_controller.py), [analyzer](analyze.py),
[shared fixture](../../encoding/liftrs-shared/streaming_taylor_source_profile_test.go),
[reused CPU/CUDA executor](../../encoding/liftrs-shared/streaming_fft_cuda_test.go),
[shared exact-shape verifier](../streaming-coefficient-profile/run.py),
[existing coalesced source adapter](../../encoding/liftrs-shared/streaming_taylor.go),
[optimization plan](../../docs/streaming-optimization.md).
Revision pinned by the submission receipt when submitted. No result or speedup
claimed before completion. Candidate source incorporates verified native I/O.

## Why this measurement

The [native I/O pair94775](../streaming-native-io/report.md#verified-result94775)
passes CPU/hybrid forward/inverse oracles. Native complete transforms improved
in that fixed-order pair; the compact control was nearly unchanged. Full s18
runtime remains unknown, and native Taylor/file movement remains material.
The existing coalesced option already reads the union of overlapping source
windows, preserving original packed arithmetic snapshots. Its earlier small-tile
measurement reduced reads but had mixed complete times. It must not be silently
promoted. That old8K-word case does not measure the current1M-word batch/native
bulk I/O; compare the option at that concrete schedule before designing another
source representation or kernel. No batch-size sweep or full encoding rerun.

## Matched workload, trade-off and acceptance

One current CPU/CUDA-tagged binary, one sealed unchanged CUDA plugin. Run packed
then coalesced modes, each containing s16/native, s18/native and s18/five-byte
cases. Each case uses dimension22 (2^22 values), CPU then explicit CPU-fused/
CUDA-window-vector hybrid, forward and inverse with complete bytes/native oracle
and inverse recovery. Deterministic fixture unchanged from94775. Tiles1M native
words, Taylor batch min(tile,1M), transpose edge512, fused levels8 at s16 and5 at
s18. Native/five-byte fields use identical36-bit arithmetic and input. Only
`TaylorReads` changes; arithmetic, GPU kernels/layout, fusion and batching match.

| Resource / work | Packed reads | Coalesced reads |
|---|---|---|
| s16 file executor buffers |16 MiB |20 MiB, including4 MiB staging |
| s18 native executor buffers |32 MiB |40 MiB, including8 MiB staging |
| s18 five-byte executor buffers |40 MiB |48 MiB, including8 MiB staging |
| Disk payload, writes, GPU transfers and arithmetic |Current schedule |Identical |
| Reads |Per-term source windows |Union reads plus host scatter copies |
| Complete latency |Measure in same allocation |Unknown; can be slower despite fewer bytes |

The64-MiB fixture cap includes these buffers; resident oracle/input, heap, native
metadata/scratch and CUDA context are separate inside the admitted process limit.
No fixed-code preparation or database preprocessing runs. Coalescing remains an
explicit optional public setting, not a new default. Extra staging and scatter
costs are reported even if file bytes decline. No lower-memory claim.

Verify all six case shapes,24 directional samples, source-bound input/forward/
inverse hashes, exact planned staging, identical writes/callback calls+words+targets/
GPU owned bytes/upload/download and nonincreasing read bytes/calls. Zero savings is a valid negative result.
Persist each completed case immediately and retain profile/log/raw files. The
verifier's new read_mode parameter defaults to packed, preserves historical
missing-zero scratch fields and explicitly checks nonzero coalesced staging;
malformed buffers, increased read bytes, wrong hashes/transfers/writes/callbacks
are covered by offline regressions. Quick selectors are checked against the
stateful benchmark before builds; the94774 duplicate-launch regression is prevented by the shared guard.

Complete-time improvement is required before considering full integration. Mixed
results keep the option experimental; do not subtract unchanged-phase spikes or
infer s18 runtime from saved file bytes. Compare forward/inverse and CPU/hybrid
separately. Fixed packed→coalesced order, one sample each direction, profiled warm
HPC NFS: diagnostic, not statistical/full-size/commodity SSD/laptop/consumer-GPU
latency. Ordinary CPU builds remain CUDA independent.

## Resource admission, preflight and reproduction

Existing admitted bounded validation envelope, unchanged: one H200,4 CPU cores,
16 GiB requested RAM /12 GiB process RSS guard /8 GiB Go soft cap,512 MiB owned
GPU cap (driver/context extra),2 GiB new retained cache /4 GiB scratch,
600-second numerical test with15-second profile flush /1200-second controller /
1800-second scheduler. No new node, larger allocation or full s17/s18 admission.
Go1.27.3/GCC14.2/CUDA12.9.1,sm90, shared HPC NFS. Retained raw-file upper estimate
1280 MiB plus256 MiB binary/metadata allowance fits2 GiB. Earlier matched native
suite took188.606 seconds with two builds; this uses one build and the same24
transforms. The20/30-minute controller/scheduler have substantial headroom.

Use validated progress/resource/path/tool checks and compiler/library commands.
No GPU quick check depends on unset paths; benchmark paths are only set for the
numerical phase. Bounded timestamped native/Go phase/pass progress and resource
observations remain enabled. No redundant kernel/sanitizer suite for unchanged
arithmetic; focused coalesced/native error checks repeat tagged and CGO-disabled.

```sh
python3 -B -m unittest discover -s experiments/streaming-taylor-sources -p test_controller.py
python3 -B experiments/streaming-taylor-sources/run.py --check
bash -n experiments/streaming-taylor-sources/run.sbatch
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-taylor-sources/slurm-%j.log \
 experiments/streaming-taylor-sources/run.sbatch sources-01 --revision <commit>
# Only after its terminal notice:
python3 -B experiments/streaming-taylor-sources/analyze.py
```

[Local checks](checks.txt) cover exact resource/staging/selection and malformed
comparison evidence; prior verifier/native-I/O regressions passed. Go formatting/
syntax inspected; tagged compilation/numerical execution first occur in the
allocation, no local GPU benchmark. Future receipt`submission.json`, results
`runs/sources-01/results.json` and`cases.json`, profile`runs/sources-01/cpu.pprof`,
Slurm log`slurm-<job>.log`; these destinations are not results before completion.
Large payloads `.cache/liftrs/streaming-taylor-sources/sources-01/data/` outside
Git; regenerate through the pinned command. Preserve old caches/profiles. Notifier
stays ignored outside Git; hand off without job polling.


## Submission94776

[Receipt](submission.json), [results destination](runs/sources-01/),
[Slurm log destination](slurm-94776.log). Source
`ee2df15632bce3fe445d878d264f23e1fa1f062a`;1260 build inputs checked.
Fixture selection, fresh paths, tools and storage headroom passed preflight.
The existing one-H200/four-core/16-GiB-host/512-MiB-device/2-GiB-retained/
4-GiB-scratch/30-minute envelope remains unchanged. Host completion notifier
registered outside Git. No scheduler state/log/results inspection or result claim.
After completion, use analyze.py and update the main scaling reference; optional
coalesced reads are not promoted merely because reads fall.


## Verified result94776

[Receipt](submission.json), [results](runs/sources-01/results.json),
[analysis](runs/sources-01/analysis.json), [samples](runs/sources-01/cases.json),
[profile](runs/sources-01/cpu.pprof), [profile summary](runs/sources-01/profile.log),
[Slurm log](slurm-94776.log). Sourceee2df156,1260 source hashes,library seal,
48 payload hashes912 MiB,all24 directional CPU/hybrid scalar-oracle/inverse,
file/callback/transfer/staging checks,ordinary tests and guards passed.
Controller154.066 seconds,sampled numerical group RSS380.691 MiB.

Means of one forward plus one inverse transform,4 CPU workers/one H200,
2^22 points, packed→coalesced fixed order on profiled warm HPC NFS:

| Field /storage | CPU complete time | Hybrid complete time | Extra host staging |
|---|---|---|---|
| s16 native |2.795 →2.817 seconds (0.8% slower) |0.789 →0.785 seconds (0.5% faster) |4 MiB |
| s18 native |3.617 →3.550 seconds (1.8% faster) |1.245 →1.270 seconds (2.0% slower) |8 MiB |
| s18 five-byte |3.819 →3.672 seconds (3.9% faster) |1.494 →1.345 seconds (9.9% faster) |8 MiB |

Per transform, read volume379.988→223.836 MiB at s16 (41.1% lower); s18 native
1359.953→615.609 MiB and five-byte849.971→384.756 MiB (54.7% lower). Read calls
17391→16763 at s16,19127→17067 at s18. Writes,callback work/GPU traffic/owned
allocation and disk payload match exactly. Executor principal buffers grow
16→20 MiB,32→40 MiB,40→48 MiB for the three cases; process RSS is a suite-wide
peak, not an isolated staging measurement or physical-memory minimum.

**Decision:** leave coalescing optional, packed remains default. Native hybrid
forward at s16 and both s18 directions slowed; this is not a generally faster
mode. Compact hybrid improved in both directions but this fixed-order pair does
not establish a full-size speedup or justify a global default. Preserve all
regressions and unchanged-phase variation. No new s18 ETA.

Read-volume reduction without consistent complete gain does not justify another
source-layout sweep now. Continue the recorded compatible-pass audit: final
forward rows → spectrum multiplication → first inverse rows can share one tile
visit. [Composed product prototype and exact resource/validation plan](../streaming-rows-product/report.md).
This leaves arithmetic/source representation/GPU payloads intact, while avoiding
two reads and two writes of each work array. It is not yet a client integration.


The guarded workload now takes an internal`LABEL` (default`sources`) so the
[row/product experiment](../streaming-rows-product/report.md) can reuse the same
build/profile/resource/environment/retention machinery with truthful phase names.
This leaves94776 workload and measured methodology unchanged. Selection/budget
regressions for both callers pass.


The same guarded workload now sets the CUDA library/progress environment before
quick checks and accepts an optional bounded pre-numerical validation hook for
[GPU block parity/memcheck](../streaming-gpu-blocks/report.md). Default hook is
None; original source-read timing/workload is unchanged. State/selection/resource
checks still apply,with outputs only enabled for the numerical benchmark.
