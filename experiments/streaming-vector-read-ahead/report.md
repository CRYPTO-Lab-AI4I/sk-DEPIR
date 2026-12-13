# Bounded vector read-ahead

STREAM-070, December13,2026. **Experimental,not promoted.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [regressions](test_controller.py),
[analyzer](analyze.py), [pipeline](../../encoding/liftrs-shared/streaming_vector_reads.go),
[ownership/error/overlap tests](../../encoding/liftrs-shared/streaming_vector_reads_test.go),
[host admission](../../encoding/liftrs-shared/streaming_fft.go),
[shared fixture](../../encoding/liftrs-shared/streaming_native_layout_profile_test.go).
Source/command/results pinned in receipt on submission. No measured gain yet.

## Dependency and ownership contract

Overlap reading one future vector batch with computing/writing the current batch.
Each vector is independent;only disjoint row ranges in the current transform phase
can overlap. Column vectors operate after the existing transpose/phase barrier.
Taylor sources,transposes,phase order and canonical output are unchanged. Only the
main goroutine invokes CPU/CUDA arithmetic and writes results. No asynchronous
GPU API,extra GPU transfer or database recomputation.

Main owns current word tile and writer byte staging. One background reader owns
next word tile and separate raw byte staging;never share mutable fileWordStore
scratch or counters. An unbuffered request transfers the next tile;the result
transfers it back after complete read/decode. Swap only after compute/write and
read completion. Reader statistics are private and merge only after join. At
most one read is pending,no unbounded queue or source cache.

On backend/write/read/short-read errors,close work requests and stop notifications,
then join before return/file close/buffer reuse. A blocking regular-file ReadAt
cannot be forcibly cancelled;return waits for it,with outer job deadline/termination
as the final guard. Failed prefetch can occur before current write finishes;valid
current work may persist,as in the synchronous path. No atomic rollback or
unfinished-transform restart is added. Successful calls preserve exact I/O counts.

The internal `fileFFTOptions.VectorReadAhead` defaults false. No public candidate
flag or default is promoted. Library/API defaults and full94945/94946 pinned
snapshots are unchanged. Scalar layout and full snapshot clearing are held fixed
so gains from separate prototypes are not multiplied into this result.

## Explicit memory/runtime trade-off

Reserve **two additional native tiles**:one word tile plus independent raw reader
staging. At1M-word benchmark tiles,this is8 MiB for s16 and16 MiB for s18;principal
file buffers20→28 MiB and48→64 MiB respectively. Existing fixture64-MiB cap still
fits exactly. At64-MiB full-client tiles,the projection is+128 MiB host. Actual
full-client integration/planning/RSS remains unmeasured;do not assume free RAM.
Host admission rejects a plan below the enlarged bound before allocating.

No new retained file bytes,file calls/transferred bytes,GPU buffers or GPU traffic.
One reader goroutine plus channel coordination adds overhead;I/O/decode may overlap
native compute/writes,or slow complete encoding. Go/native heaps,thread stacks and
filesystem page cache remain separate from principal file buffers;measure sampled
RSS,not a physical-memory minimum. The existing~26-hour full-s18 model is unchanged.

## Matched complete measurement and guards

Synchronous then read-ahead,each with s16/native and s18/five-byte workfiles,
dimension22,coalesced reads,1M-native-word tiles/batches,edge512,fused8/5. Each runs
CPU-only and GPU-block hybrid forward/inverse with resident scalar oracle/inverse
checks:16 transforms. Record complete and row/column phase times,callbacks and
all input/output hashes. Exact file counts/bytes,GPU work/allocations/transfers
must match;host payload must increase by exactly two native tiles. Persist each
case and profiles before later phases. No full-size encoding or public preprocessing.

Existing bounded envelope unchanged:one H200/one node/4 CPU cores/16 GiB requested
RAM,12 GiB process RSS guard,8 GiB Go soft cap,512 MiB owned GPU cap (context extra),
2 GiB new retained cache,4 GiB scratch,600s numerical+15s profile flush,1200s controller,
1800s scheduler,no requeue. Go1.27.3/GCC14.2/CUDA12.9.1,sm90,profiled warm HPC NFS.
Previous matched suites127–136s;focused ordinary race check has240s step allowance
including build and60s test timeout. Remaining20/30min controller/scheduler headroom
covers this additional instrumentation. Principal buffers64 MiB maximum,new retained
payload bound1.25 GiB fits2 GiB. Race compiler/runtime scratch and RSS remain inside
existing4/12-GiB guards;no virtual-address-space limit is imposed on Go race runtime.

Ordinary32/64-bit tests passed0.013s:partial tails,single-batch fallback,exact
synchronous output/progress/I/O,actual callback/read overlap,initial/prefetch/short
reads,backend/write failure,and joining a blocked reader before return. Separate
plan test proves exact extra buffers and rejection one byte below admitted cap.
Two new controller regressions,two existing padding controller regressions,and
shared coefficient verifier regression passed. Focused `-race` test runs inside
allocation before numerical work,without CUDA/native build tags;unchanged CUDA
kernels need no repeated broad sanitizer suite. Complete CPU/GPU oracles retained.

```sh
python3 -B -m unittest discover -s experiments/streaming-vector-read-ahead -p test_controller.py
python3 -B experiments/streaming-vector-read-ahead/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-vector-read-ahead/slurm-%j.log experiments/streaming-vector-read-ahead/run.sbatch ahead-01 --revision <commit>
python3 -B experiments/streaming-vector-read-ahead/analyze.py
```

Results `runs/ahead-01/`;cache `.cache/liftrs/streaming-vector-read-ahead/ahead-01/`.
Fresh source snapshot/tools/paths/namespaces/free-space and selector checks precede
expensive phases;timestamped actual block/vector progress and resources flush
about30–60s during long work. No agent monitoring while jobs run.

## Decision gate

Require unchanged exact output/work and passing focused race/error checks first.
Compare complete CPU/GPU times separately with the admitted extra host buffers.
Mixed/no benefit stays private/default-false;do not promote because overlap exists.
Fixed-order single forward/inverse per shape is screening,not statistical/full-s18/
laptop/SSD/network/consumer-GPU timing. Do not silently exchange extra RAM or larger
storage for latency. Full-size integration or any larger budget needs its own
review;current full compact candidate measurements remain separate pending jobs.


## Submitted94952

[Receipt](submission.json),source2e993f39,1316 build inputs preflighted.
Results `runs/ahead-01/`,log `slurm-94952.log`,retained cache as above.
Focused ordinary tests,offline regressions,budget/syntax/source/path/fresh
namespace/free-space and exact scheduler test-only passed. Race/native/numerical
checks delegated to allocation. No monitoring or result claim;full94945/94946
were not inspected and remain pinned to their own source.
