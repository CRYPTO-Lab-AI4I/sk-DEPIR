# Coalesced Taylor source reads

STREAM-013. **Verified91181: all correctness, counter and guard checks passed.** No
read-mode default changes. [Runner](run.sbatch), [controller](run.py),
[controller regression](test_controller.py),
[shared file FFT](../../encoding/liftrs-shared/streaming_fft.go),
[source reader](../../encoding/liftrs-shared/streaming_taylor.go),
[snapshot tests](../../encoding/liftrs-shared/streaming_taylor_test.go),
[Horner/inverse tests](../../encoding/liftrs-shared/streaming_fft_cpp_test.go),
[existing integration worker/new paired entry](../../encoding/liftrs-shared/streaming_fft_cuda_test.go).
Source revision and fresh results are pinned in the submission receipt below.

## Purpose and trade-off

The existing high Taylor passes gather one source window per sparse polynomial
term. Windows can overlap. Explicit internal `TaylorReads: "coalesced"` merges
only overlapping/adjacent **active** source intervals, reads/decodes each union
once and copies words into the original packed snapshot slots. The existing
`taylorSource` supplies bounds, including inactive prefixes/suffixes. No gaps
are read, padding stays zero, target writes, degree order, arithmetic and CPU/GPU
callbacks are unchanged. This is a single-client file optimization; distributed
owners and their borrowed-array/reference reader are unchanged.

Extra staging is `min(tileWords, 2^20) * slotWidth`: at most4 MiB with32-bit slots
or8 MiB with64-bit slots, plus at most21 small interval descriptors. There is one
extra copy per active source slot. Fewer reads/bytes/decodes are expected;
**GPU calls and H2D/D2H payloads are unchanged**. No extra transform, transfer,
work file, retained code data or encoded byte. Setup/metadata are unchanged.
Runtime savings and copy overhead are unknown until measured. Empty/`packed`
read mode retains the existing default. Explicit host admission counts staging
conservatively in addition to four storage tiles, even though Taylor staging is
not logically live during later transpose phases. Go heap retention, native
callback scratch/metadata, oracle arrays, CUDA context and OS cache remain extra.

## Method and resource admission

Reuse the validated file-FFT worker on2^20-point s16/s18 subdomains, CPU and
explicit CPU-fused/CUDA-window-vector hybrid, both forward and inverse. Packed
then coalesced, s16 then s18; fixed order, one sample per backend/direction/mode,
CPU profiling enabled. This is a diagnostic on warm HPC shared NFS, not a local
SSD/laptop baseline or a speedup confidence interval. Representative work is
already measured in90709; no extra calibration allocation is needed.

8192-word tiles,64-word transpose edges,3 fused local Taylor levels. Four storage
tiles32-bit128 KiB→160 KiB with staging,64-bit256 KiB→320 KiB. CPU scratch is
additional. Existing resident oracle plus small independent Horner tests; compare
all output hashes and exact read/write counts/bytes. Coalesced reads must decline;
write calls/bytes, GPU calls/transfers/owned memory must match exactly. Preserve
completed case JSON before subsequent cases. Cache contains input/oracle and
CPU/hybrid work/scratch/forward files per field and mode (192 MiB raw files), plus
binary/plugin; no useful prior cache is removed. Retain profiles/source manifest,
filesystem/progress/command logs and independent file size/SHA readback.

Existing approval subset: one HPC H200,512 MiB aggregate owned-device cap
(context/driver extra),4 CPU cores,16 GiB requested host RAM,12 GiB process RSS
and8 GiB Go soft cap,2 GiB new retained cache,4 GiB scratch,10-minute worker,
20-minute controller and30-minute Slurm limit. Go1.27.3/GCC14.2.0/CUDA12.9.1,
sm90 plugin. No resource increase. Bounded timestamped native/phase work counters
and controller resource observations retained; observations are not forward
progress. Per-sample total includes allocation, I/O/decode/copy, callback work,
transposes and final result fsync. Input/oracle creation, source snapshot/build,
metadata setup, output hash/readback and profile summary lie outside sample
clocks, inside controller. Phase clocks nest inside totals.

```sh
python3 experiments/streaming-taylor-reads/test_controller.py
python3 experiments/streaming-taylor-reads/run.py --check
CGO_ENABLED=0 go test ./encoding/liftrs-shared \
 -run '^TestStreaming(Coalesced|FileFFT)' -count=1 -timeout=20s
CGO_ENABLED=1 go test -tags liftrs_cpp ./encoding/liftrs-shared \
 -run '^TestStreaming(Coalesced|FileFFTCPU|Canonical|OutputCapacity)' -count=1 -timeout=20s
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-taylor-reads/slurm-%j.log \
 experiments/streaming-taylor-reads/run.sbatch reads-01 --revision COMMITTED_REVISION
```

After completion verify receipt/source/oracles/profiles/files/guards and paired
counter invariants, update primary results reference, then retain/select the
measured source-read candidate only with its memory/copy costs explicit. Further
GPU batching/compact source transfers and full-pipeline runtime remain separate
work. No full-size s16–18 streaming run, client mode default or full s18 ETA is
established by these subdomains; packed input, remote adapters and restart remain
unfinished, secret permutation/masking deferred.


## Submission91181

[Immutable receipt](submission-reads-01.json) pins27bbe30,1064 source inputs passed
preflight. Fresh results `runs/reads-01/`, [Slurm log](slurm-91181.log), retained
raw files `.cache/liftrs/streaming-taylor-reads/reads-01/data/` outside Git.
Existing one-H200/512 MiB-owned/4core16 GiB-host/30-minute validation subset.
Ordinary and CPP/CUDA-tag streaming tests, CPU Horner/inverse modes/widths, old/new
controller regressions, combined vet, resource and syntax checks passed before
submission. Device execution/timings await completion. Source and receipt are
separate commits. Register ignored notifier and yield; no polling. Submission
is not success or a mode-selection decision.


## Verified result91181

[Receipt](submission-reads-01.json), [review script](analyze.py),
[analysis](runs/reads-01/analysis.json), [results](runs/reads-01/results.json),
[samples](runs/reads-01/cases.json), [profile](runs/reads-01/cpu.pprof),
[profile summary](runs/reads-01/profile.log), [filesystem](runs/reads-01/filesystem.log),
[Slurm log](slurm-91181.log). Recheck with `python3 experiments/streaming-taylor-reads/analyze.py`.

Source27bbe30,1064 committed source inputs,192 MiB retained raw files, all outputs,
exact paired read/write/GPU invariants, profile, commands and guards independently
verify. HPC1H200/4 CPU cores/16 GiB requested RAM; worker peak RSS221.328 MiB,
controller88.806 s. These are profiled fixed-order warm NFS diagnostics.

| Field / direction | CPU packed → coalesced complete time | Hybrid packed → coalesced complete time |
|---|---|---|
| s16 forward |1.25418 →1.18298 seconds |0.93082 →0.96200 seconds |
| s16 inverse |0.95234 →0.95654 seconds |0.65255 →0.63762 seconds |
| s18 forward |1.61682 →1.57626 seconds |1.40055 →1.29625 seconds |
| s18 inverse |1.06425 →1.06115 seconds |0.77739 →0.77284 seconds |

Per transform, read calls91311→70956 (**22.29% fewer**), read bytes fall21.81%:
s16 180.986→141.521 MiB; s18 361.973→283.041 MiB. Write calls remain40639;
all write bytes,7743 hybrid GPU calls, output hashes and transfer bytes are identical.
Hybrid still transfers238.850 MiB each way at s16,477.699 MiB each way at s18.
Planned storage payload128→160 KiB at s16 and256→320 KiB at s18, plus other memory
listed above. General maximum extra staging4/8 MiB is not allocated by these tiles.

Taylor phase time declined slightly in every pair, but total latency was mixed:
s16 hybrid forward slowed3.35%, CPU inverse slowed0.44%, other totals improved
0.29–7.45%. One profiled fixed-order pair with changing transpose/writeback time
cannot establish a reliable overall speedup. Coalescing remains optional, packed
reads remain default; reduced bytes are measured, large runtime benefit is unknown.

Next [compare existing bounded tile/transpose/fusion settings](../streaming-tile-schedule/report.md)
before adding a GPU ABI/representation. Larger tiles can amortize calls; more
local fused levels can remove intermediate file passes and GPU transfers, trading
more bounded RAM/device storage and CPU-local work. Measure whole CPU/hybrid times
and exact traffic, not just kernel time. Full low-memory encoding remains unrun.
