# Bounded tile and fused-Taylor schedules

STREAM-014. **Verified91183: source, raw files, all outputs/counters and guards pass.**
No new CPU/GPU arithmetic or default changes.
[Runner](run.sbatch), [controller](run.py), [controller regression](test_controller.py),
[shared file FFT](../../encoding/liftrs-shared/streaming_fft.go),
[existing parameterized integration worker](../../encoding/liftrs-shared/streaming_fft_cuda_test.go),
[CPU callback/Horner tests](../../encoding/liftrs-shared/streaming_fft_cpp_test.go).
Source revision and fresh results are pinned in the submission receipt below.

## Why this follows the source-read measurement

[91181](../streaming-taylor-reads/report.md#verified-result91181) reduced logical
reads/calls about22%, with mixed complete latency and identical GPU traffic.
Keep coalescing optional, packed reads default. Before adding a compact GPU
representation/new ABI, measure existing larger tiles/fused stages: these can
amortize synchronous calls and avoid intermediate Taylor reads/writes/transfers
without changing any kernel. This is a joint schedule comparison; it cannot
attribute gains to any single knob. No new mode or hidden backend fallback.

Use the existing same2^20-point s16/s18 subdomains, CPU and explicit hybrid,
forward and inverse. Same deterministic input/resident CPU oracle and previous
small independent Horner checks. Each configuration must match all output bytes;
read/write calls and bytes and hybrid GPU calls/transfers must decline as planned.
Save each complete case before later cases, plus CPU profile and all retained
input/oracle/CPU-and-hybrid work/scratch/forward files. No third runtime workfile.
Packed reads in every row isolate this decision from the optional coalescer.

| Configuration | Tile words | Transpose edge | Fused levels | s16 storage payload / device parallel-vector tiles | s18 storage payload / device parallel-vector tiles |
|---|---|---|---|---|---|
| Reference |8192 |64 |3 |128 KiB /64 KiB |256 KiB /128 KiB |
| Medium |65536 |128 |6 |1 MiB /512 KiB |2 MiB /1 MiB |
| Larger |262144 |256 |8 |4 MiB /2 MiB |8 MiB /4 MiB |

Host storage payload conservatively counts four tiles. Native CPU vector scratch,
metadata, field tables, oracle arrays, heap retention, OS cache and GPU context
are additional. Device columns count the two capacity-sized tiles; shared field
metadata/tables are additional and exact aggregate owned bytes are measured.
Larger memory can reduce file passes/calls and transfer bytes, while moving local
Taylor work to the CPU in this explicit hybrid. More fused CPU work may reduce
the benefit of the GPU; CPU and complete hybrid time are both measured. No added
transform or output byte, and disk capacity is unchanged. Setup may grow with
bounded tile allocation. Runtime/setup costs await this comparison. Selecting a
larger tile must fit admitted budgets with headroom; small caps remain supported.
Future much larger domains may favor other settings; these rows are not full-s18
or laptop/consumer-GPU recommendations.

## Admission and measurement

Reuse HPC one H200/512 MiB aggregate owned-device cap (context/driver extra),
4 CPU cores,16 GiB requested host RAM,12 GiB process RSS/8 GiB Go soft cap,
2 GiB new retained cache/4 GiB scratch,10-minute worker/20-minute controller/
30-minute Slurm limit. Raw retention288 MiB, plus binary/plugin. Existing approval
subset unchanged. Warm shared NFS, Go1.27.3/GCC14.2.0/CUDA12.9.1 sm90. No sanitizer
suite or extra calibration: unchanged arithmetic/kernels, previously measured
work shapes, allocation-free shape/cap checks and focused regressions suffice.

Fixed order reference→medium→larger, s16 then s18, CPU then hybrid, forward then
inverse; one profiled sample per shape/backend/direction. Output total includes
buffer allocation, file decoding/encoding, backend work/transfers/transposes and
result fsync. Setup, input/oracle creation, source snapshot/build, readback/hash
and profile summary are outside sample clocks, inside controller. This is a
bounded diagnostic, not a clean latency baseline or confidence interval. Report
all observations, not only the fastest; warm-cache/order/writeback effects can
change timings. Timestamped native and phase progress with completed work and
controller resource samples are saved; resource samples are not forward progress.
All raw files get independent size/SHA readback; compare exact counters, not just
kernel clocks. Partial JSON/profile/logs survive a later failure.

```sh
python3 experiments/streaming-tile-schedule/test_controller.py
python3 experiments/streaming-tile-schedule/run.py --check
CGO_ENABLED=0 go test ./encoding/liftrs-shared -run '^TestStreaming' -count=1 -timeout=20s
CGO_ENABLED=1 go test -tags liftrs_cpp,liftrs_cuda ./encoding/liftrs-shared \
 -run '^TestStreaming' -count=1 -timeout=20s
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-tile-schedule/slurm-%j.log \
 experiments/streaming-tile-schedule/run.sbatch schedule-01 --revision COMMITTED_REVISION
```

Next verify source/receipt/raw files/oracles/profile/guards and work counters,
update primary reference, then retain a measured bounded schedule with explicit
memory/setup/runtime scope. If high-window transfers still dominate, optimize
compact snapshots/batching using that evidence rather than the tiny-tile schedule.
Compose packed message inputs and the complete client runner/adapters/restart
next as recorded in the scaling plan. Full low-memory s16–18 encoding and a credible
full-s18 runtime remain unmeasured; secret permutation/masking/TRL goals unchanged.


## Submission91183

[Immutable receipt](submission-schedule-01.json) pins56bab2e;1068 committed inputs
passed source preflight. Fresh results `runs/schedule-01/`, [Slurm log](slurm-91183.log),
raw files `.cache/liftrs/streaming-tile-schedule/schedule-01/data/` outside Git.
Existing one-H200/512 MiB-owned/4core16 GiB-host/30-minute validation subset.
Ordinary/combined-tag streaming tests, allocation-free all-shape admission,
controller regressions, combined vet/resource/syntax checks passed before
submission. Device results/timings pending. Source and receipt are separate
commits; register ignored notifier and yield without polling. Submission is not
success or a default-selection decision.


## Verified result91183

[Receipt](submission-schedule-01.json), [review script](analyze.py),
[analysis](runs/schedule-01/analysis.json), [results](runs/schedule-01/results.json),
[samples](runs/schedule-01/cases.json), [profile](runs/schedule-01/cpu.pprof),
[profile summary](runs/schedule-01/profile.log), [filesystem](runs/schedule-01/filesystem.log),
[Slurm log](slurm-91183.log). Recheck with `python3 experiments/streaming-tile-schedule/analyze.py`.

Source56bab2e,1068 source inputs,288 MiB retained raw files, CPU/hybrid forward/
inverse full oracle bytes, strict file/GPU traffic changes, profiles and all
commands/guards independently verify. HPC1H200/4 CPU cores/16 GiB requested RAM;
worker RSS215.543 MiB, controller92.335 seconds. No larger allocation was needed.

| Field / schedule | CPU forward / inverse | Hybrid forward / inverse | Planned host storage payload | Aggregate owned GPU memory |
|---|---|---|---|---|
| s16 reference |1.27313 /0.95321 seconds |1.00401 /0.65385 seconds |128 KiB |0.847 MiB |
| s16 medium |1.07471 /0.79440 seconds |0.48495 /0.25736 seconds |1 MiB |1.285 MiB |
| s16 larger |0.83338 /0.56986 seconds |0.43362 /0.18983 seconds |4 MiB |2.785 MiB |
| s18 reference |1.62883 /1.08541 seconds |1.30049 /0.77504 seconds |256 KiB |3.194 MiB |
| s18 medium |1.29304 /0.86543 seconds |0.88340 /0.33344 seconds |2 MiB |4.069 MiB |
| s18 larger |1.36611 /0.64518 seconds |0.97176 /0.24622 seconds |8 MiB |7.069 MiB |

Per transform, file read calls91311→20652→8743; writes40639→16971→8272; hybrid
calls7743→571→76. At s18 logical reads361.973→223.984→131.992 MiB, writes
81.973→63.984→51.992 MiB; GPU payload477.699→279.828→147.914 MiB **each way**.
s16 byte traffic is half. Owned GPU figures include field tables/plans/two tiles,
not context/driver memory. Host payload excludes native scratch/metadata/runtime/
fixtures/cache; sampled worker RSS includes the fixture process as described.

Larger settings greatly reduce calls and traffic and improve complete time
relative to reference. The largest is **not universally fastest**: s18 medium
beats larger forward for CPU/hybrid. Forward transpose/writeback is noisy
(about0.47–0.56 seconds on wide cases), and wide larger forward Taylor also varies.
One fixed-order profiled joint-knob suite cannot select a universal production
schedule, isolate each optimization or establish laptop/full-s18 runtime.
Keep tile/fusion/backend choices explicit, retain all three cases; medium/larger
are measured candidates for subsequent complete-client work. No public defaults
or CPU/GPU availability policy changed. Remaining high-window transfers can be
optimized after complete pipeline composition rather than delaying usable I/O.

Next [bounded packed message input](../streaming-packed-input/report.md): avoid an
expanded raw input file, decode only admitted chunks into the existing prefix
boundary, preserve source/alias/extent/padding checks, and compare genuine CPU/
hybrid coefficients and canonical packed output with the same independent oracles.
Then compose the complete local client resource/runner/recovery interfaces before
remote transport and full-size admission.
