# Taylor snapshot padding initialization

STREAM-069/070, December13,2026. **94950 passed and verified;experimental,not promoted.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [regressions](test_controller.py),
[analyzer](analyze.py), [shared fixture](../../encoding/liftrs-shared/streaming_native_layout_profile_test.go),
[padding helper](../../encoding/liftrs-shared/streaming_taylor.go),
[poisoned-buffer tests](../../encoding/liftrs-shared/streaming_taylor_test.go),
[shared scheduler](../../encoding/liftrs-shared/distributed_taylor.go),
[file adapter](../../encoding/liftrs-shared/streaming_fft.go).
Source/commands/results pinned in receipt on submission. No measured gain yet.

## Invariant and concrete change

Verified s17 CPU profile94900 assigns6.8% flat samples to memory clearing;this
includes other allocations and is not the fraction this change can eliminate.
Every Taylor ticket originally clears its entire packed snapshot,then reads
active targets and source intervals over much of that memory. Clear only inactive
source prefixes/suffixes and wholly inactive slots in the experimental file path.
Live targets/sources must be overwritten before arithmetic;read failure aborts
before Apply. Source addresses and trims still come from the shared taylorSource.
No database recomputation,skipped padding check or retained source cache.

The scheduler permits an optional storage preparation method. Adapters without
it retain exact full clearing,including host-reference and resident/MPI paths.
Only the file adapter implements it;false/default also performs full clearing.
The candidate padding helper falls back to full clearing for multiple owners.
This avoids assuming resident-local snapshots or remote gaps were initialized.
The internal file backend flag is selected only by the benchmark;no public CLI
mode/default is promoted before measurement. Existing compact/coalesced flags
and full94945/94946 source snapshots remain unchanged.

## Matched measurement and resource ledger

Full clear then selective padding,each with s16/native and s18/five-byte workfiles,
dimension22,coalesced reads,1M-native-word tiles/batches,edge512,fused8/5. Each case
runs CPU-only and GPU-block hybrid forward/inverse with resident scalar oracle
and inverse hashes (16 transforms). Scalar vector layout is held fixed;do not
combine the preliminary8.8% native-layout gain with this experiment. Shared
fixture/verifier/guard/analyzer preserve exact host buffers,file bytes/calls,
GPU callbacks/words/transfers/owned bytes,and all input/output hashes.

Principal buffers20/48 MiB unchanged;no new arrays,thread pools,stored data,file
I/O,GPU payload or allocations. Padding selection adds per-slot range work in
exchange for fewer redundant host memory writes;complete timing may be slower.
No claim that all profile clearing or all snapshot writes disappear. Record
complete CPU/GPU transform and Taylor phase latency,not a synthetic clear-only
speedup. Profiles/raw files/case results retained;partial passes survive failure.

Existing bounded envelope unchanged:one H200/one node/4 CPU cores/16 GiB requested
RAM,12 GiB process RSS guard,8 GiB Go soft cap,512 MiB owned GPU cap (context extra),
2 GiB new retained cache,4 GiB scratch,600s numerical+15s profile flush,1200s
controller,1800s scheduler,no requeue. Go1.27.3/GCC14.2/CUDA12.9.1,sm90,warm HPC NFS.
The same16-transform native-layout94948 suite took135.934s;this removes the native
binding-test step and keeps20/30min headroom. Conservative data/binary bound1.25
GiB fits2 GiB;maximum file buffers48 MiB fit existing64-MiB fixture cap.

Ordinary32/64-bit poisoned snapshot tests cover quotient/remainder,all admitted
tickets across levels0–4,partial and empty source slots,boundary clipping,
packed/coalesced reads and distributed full-clear fallback. Live targets must
remain poisoned until reads,proving no blanket clear is hidden in the candidate.
After reading,the complete snapshot must equal full-clear reference exactly.
Existing rank Taylor/storage failure tests and coalesced checks remain required;
ordinary focused tests passed0.048s. Two new controller regressions and two native
layout controller regressions passed,including unchanged exact I/O/transfer checks.
Native/CUDA correctness and complete timing run inside the admitted allocation;
unchanged kernels require no repeated broad sanitizer suite.

```sh
python3 -B -m unittest discover -s experiments/streaming-snapshot-padding -p test_controller.py
python3 -B experiments/streaming-snapshot-padding/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-snapshot-padding/slurm-%j.log experiments/streaming-snapshot-padding/run.sbatch padding-01 --revision <commit>
python3 -B experiments/streaming-snapshot-padding/analyze.py
```

Results `runs/padding-01/`;cache `.cache/liftrs/streaming-snapshot-padding/padding-01/`.
Fresh namespace/source snapshot/tool/path/free space/selector/host-resource checks
precede numerical work;timestamped actual phase/tile counters and resources flush
about30–60s during long work. Fixed-order single forward/inverse samples are
screening,not statistical/full-s18/laptop/SSD/network/consumer-GPU timing or
physical-memory minima. No monitoring while allocations run.

## Next: bounded overlap design before implementation

A potential file-vector read-ahead path would use exactly two host word tiles and
separate per-reader byte staging;never share mutable fileWordStore scratch between
threads. At64-MiB tiles,the conservative extra host reservation is128 MiB (one word
and one raw staging tile),zero added GPU buffers/traffic/file bytes. The current
~1147-MiB principal plan plus128 MiB appears below2 GiB,but actual constructor
accounting/RSS/setup and throughput must be checked before adoption. This is a
projection,not implemented or approved extra allocation beyond existing caps.

Ownership:the reader owns next tile and staging until read completion;compute
owns current tile through write completion. Only disjoint vector ranges may
prefetch;join/cancel before phase changes,errors,buffer reuse or file close.
Taylor dependencies need a separate source-immutability proof,so do not apply
vector read-ahead indiscriminately there. First measure synchronous bottlenecks
and padding result;do not add asynchronous complexity or duplicate computations
without measured benefit on both CPU/GPU. No overlap implementation/default here.


## Submitted94950

[Receipt](submission.json),sourcefec9f5c8,1310 build inputs preflighted.
Results `runs/padding-01/`,log `slurm-94950.log`,retained cache as above.
Focused ordinary Go tests,offline regressions,budget/syntax/source/path/fresh
namespace/free-space and exact scheduler test-only passed. Numerical/native
checks delegated to admitted allocation;no monitoring or result claim.


## Verified result94950

[Receipt](submission.json), [results](runs/padding-01/results.json),
[analysis](runs/padding-01/analysis.json), [samples](runs/padding-01/cases.json),
[profile](runs/padding-01/cpu.pprof), [profile summary](runs/padding-01/profile.log),
[quick checks](runs/padding-01/quick-checks.log), [Slurm log](slurm-94950.log).
Sourcefec9f5c8,1310 source hashes,plugin seal,32 payload hashes528 MiB,16 directional
scalar-oracle/inverse checks,poisoned32/64-bit padding/boundaries and distributed
fallback,exact unchanged host/file/GPU/callback accounting passed. Seven commands
exited zero,no guards. Independent payload/source analysis under3 seconds.
Controller127.393 seconds,numerical sampled process RSS527.730 MiB;not a per-mode
physical-memory comparison. Principal buffers20/48 MiB and GPU allocations remain
unchanged;different suite RSS versus94948 is not a padding allocation claim.

Complete-transform means of one forward plus one inverse,profiled warm HPC NFS,
4 CPU workers/one H200,dimension22,coalesced reads,GPU blocks,scalar vector layout:

| Field/workfiles | Backend | Full clear | Padding only | Change |
|---|---|---:|---:|---:|
| s16/native |CPU-only |2.858829 seconds |2.941593 seconds |2.90% higher |
| s16/native |GPU-assisted |0.524736 seconds |0.451235 seconds |14.01% lower |
| s18/five-byte |CPU-only |3.823514 seconds |3.759914 seconds |1.66% lower |
| s18/five-byte |GPU-assisted |1.163816 seconds |1.145119 seconds |1.61% lower |

Wide Taylor phase mean CPU1.356063→1.261611 seconds,hybrid0.778023→0.716070.
The smaller complete gains and variation in unchanged phases prohibit combining
this factor with native layout or forecasting full-size benefit. s16 hybrid
forward0.6605→0.5155,inverse0.3889→0.3870;CPU both directions slower. Read/write
calls/bytes,GPU traffic and callback work identical. Fixed-order samples do not
establish statistical significance or a uniform backend gain.

**Decision:** retain private/default-false. Wide complete gain is modest and s16
CPU regresses;do not spend another full encoding allocation or change defaults.
Continue bounded vector read-ahead with the explicit two-buffer/separate-staging
ledger above,CPU/GPU complete tests and focused concurrency/error checks. No full
s18 ETA change,no other jobs inspected,full94945/94946 sources remain pinned.
