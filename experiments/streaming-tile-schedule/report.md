# Bounded tile and fused-Taylor schedules

STREAM-014. Prepared comparison; no new CPU/GPU arithmetic or default changes.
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
