# Native vector rearrangement in streaming transforms

STREAM-068/069, December13,2026. **Job94948 passed and verified;experimental,not promoted.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [regressions](test_controller.py),
[analyzer](analyze.py), [fixture](../../encoding/liftrs-shared/streaming_native_layout_profile_test.go),
[shared transform fixture](../../encoding/liftrs-shared/streaming_fft_cuda_test.go),
[shared row orchestration](../../encoding/liftrs-shared/distributed_vectors.go),
[checked native binding](../../encoding/liftrs-cpp/transpose.go),
[existing transpose kernel](../../encoding/liftrs-cpp/matrix.hpp),
[binding tests](../../encoding/liftrs-cpp/transpose_test.go).
Source/command/results pinned in receipt on submission;no speedup claimed yet.

## Why this change

Verified s17 profile94900 shows rankVectorRows at12.1% of flat CPU samples,plus
copy/clear costs. That is profiling evidence,not a wall-time speedup ceiling.
The old Go blocked-copy prototype90702 was inconclusive and remains experimental;
do not rerun it as a new proposal. Reuse the already implemented64x64 blocked
C++ transpose used by resident/disk matrix transforms through a bounded checked
32/64-bit binding,with four workers. No new arithmetic,CUDA kernel or format.

One internal optional layout callback borrows the same disjoint row tile before
and after vector execution. Nil retains exact scalar production behavior. Shared
rankVectorRows orchestration preserves target coordinates,callback/progress order,
partial tails and error propagation. Packing error occurs before backend/output
writes;native execution failures may leave destination partially written (no
rollback),as other native mutable operations do. The callback is selected only
by this test fixture,not by running full jobs or a new production default.
The consuming spectrum-product shortcut is not changed by this experiment.

Native `Transpose32`/`Transpose64` validate exact positive extents,overflow,worker
range1..64 and all buffer overlap before C++. C ABI rechecks extents,width,alignment
and overlap. Go buffers are pointer-free and synchronously borrowed,KeepAlive
preserves lifetime;no pointer retained. Four C++ workers may add thread creation,
stack and scheduling overhead;do not describe them as free even with no extra
principal array. CPU-only builds remain CUDA independent.

## Matched measurement and resource ledger

Scalar then native layout,each with s16/native and s18/five-byte workfiles,dimension22
(2^22 values),coalesced reads,1M-native-word tiles and batches,edge512,fused8/5.
Each case runs CPU-only and GPU-block hybrid forward/inverse with existing resident
scalar oracle/inverse checks:16 complete transforms. Keep read/write calls/bytes,
GPU callbacks/words/transfers/owned bytes,host file buffers and all hashes identical.
Record complete transform and phase/callback times,not packing-only speedup.
Profiles,raw files and per-case results survive later failure.

Principal buffers20 MiB (s16) and48 MiB (s18/five-byte) unchanged;only use existing
source/destination tiles. No added GPU memory,transfer,file pass or retained payload.
Native thread stacks/runtime overhead included in measured process RSS,not an
unmeasured principal-buffer claim. Exact zero-extra-buffer/traffic checks required.
No database recomputation,preprocessing,full encoding or asynchronous overlap.

Existing bounded budget unchanged:one H200/one node/4 CPU cores/16 GiB requested
RAM,12 GiB process RSS guard,8 GiB Go soft cap,512 MiB owned device cap (context
extra),2 GiB new retained cache,4 GiB scratch,600s numerical+15s profile flush,
1200s controller,1800s scheduler,no requeue. Go1.27.3/GCC14.2/CUDA12.9.1,sm90,warm
HPC shared NFS. Earlier16-transform four-way suite94940 took138s. This adds a
focused CPU-only native binding test (180s step allowance),with20/30min headroom.
Conservative data/binary bound1.25 GiB fits2 GiB. Maximum file buffers48 MiB fit
existing64-MiB fixture cap. No additional resource admission needed beyond user's
instruction to continue optimizations within the existing bounded envelope.

Preflight:source snapshot/tool/path/fresh namespaces/free storage,shared stateful
selector guard,C++ syntax check,ordinary rank vector/layout/admission tests,two
new offline controller tests and two existing four-way controller tests passed.
Native binding unit tests are allocation-side before numerical work,including
32/64-bit odd/tail/one-row/one-column dimensions,inverse,worker counts,overlap,
overflow,bad extents and no mutation on rejected Go calls. Unchanged CUDA kernels
need no repeated broad memcheck;CPU and GPU complete oracles remain required.
Job logs flush actual stage/tile counters and resources every30–60s in long work;
no agent monitoring. Source snapshots prevent changes to94945/94946.

```sh
python3 -B -m unittest discover -s experiments/streaming-native-layout -p test_controller.py
python3 -B experiments/streaming-native-layout/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-native-layout/slurm-%j.log experiments/streaming-native-layout/run.sbatch layout-01 --revision <commit>
python3 -B experiments/streaming-native-layout/analyze.py
```

Results `runs/layout-01/`;cache `.cache/liftrs/streaming-native-layout/layout-01/`.
Exact revision,resources and submission receipt linked on launch. Profiling included;
fixed order,one forward/inverse per shape/backend is screening,not statistical,
full-s18,laptop/SSD/network/consumer-GPU runtime evidence. Keep candidate private
if complete timing is mixed/slower. Promote only after CPU/GPU resource/correctness
checks and meaningful complete gain. Do not silently enlarge RAM or GPU budgets.

## Following routes

Next audit snapshot clearing:identify exactly overwritten target/source spans
versus padding and remote-owner gaps. Any optimization must preserve zero padding,
source immutability and distributed ownership;do not remove blanket clears by
assuming all readers fill every slot. Then consider I/O/transfer overlap with a
bounded two-buffer lifetime/error ledger. Both require CPU/GPU complete checks;
none is enabled or claimed faster by this native-layout prototype.


## Submitted94948

[Receipt](submission.json),sourcececbfb96,1306 build inputs verified.
Results `runs/layout-01/`,log `slurm-94948.log`,cache as above.
Selectors,source/tool/path/fresh namespaces/free-space and exact scheduler test-only
passed. Native binding tests/complete paired backend oracles run inside allocation.
No agent polling or result claim;full94945/94946 remain independently pinned.


## Verified result94948

[Receipt](submission.json), [results](runs/layout-01/results.json),
[analysis](runs/layout-01/analysis.json), [samples](runs/layout-01/cases.json),
[CPU profile](runs/layout-01/cpu.pprof), [profile summary](runs/layout-01/profile.log),
[native binding checks](runs/layout-01/native-layout-checks.log), [Slurm log](slurm-94948.log).
Sourcececbfb96,1306 source hashes,plugin seal,32 payload hashes528 MiB,
all16 directional oracle/inverse checks,ordinary/rank-layout tests,native32/64-bit
boundary/alias/error tests and exact host/file/GPU/callback equivalence passed.
All eight commands exited zero,no guards. Independent source/plugin/payload
analysis finished under3 seconds;controller135.934 seconds,numerical sampled
process-group RSS378.230 MiB. No additional principal host buffers or GPU traffic.

Complete-transform means of one forward plus one inverse,profiled warm HPC NFS,
4 CPU workers/one H200,dimension22,coalesced reads,GPU blocks:

| Field/workfiles | Backend | Scalar layout | Native layout | Change |
|---|---|---:|---:|---:|
| s16/native |CPU-only |2.733585 seconds |2.705208 seconds |1.04% lower |
| s16/native |GPU-assisted |0.387193 seconds |0.388999 seconds |0.47% higher |
| s18/five-byte |CPU-only |3.531689 seconds |3.509174 seconds |0.64% lower |
| s18/five-byte |GPU-assisted |1.062902 seconds |0.969461 seconds |8.79% lower |

Wide hybrid forward1.0962→0.9992 seconds,inverse1.0296→0.9397;combined row/column
phase mean0.182727→0.116397 seconds. s16 row/column mean0.084745→0.086305,not a
benefit. Field/file buffers20/48 MiB and GPU owned bytes unchanged;CPU tiny changes
are inconclusive. Native worker creation/thread stacks remain inside observed
RSS and complete timings. Fixed-order single pairs do not establish significance,
full encoding speedup or a consumer-GPU/SSD ETA. No CPU benefit is inferred from
the GPU result. Current~26-hour native s18 forecast unchanged.

**Decision:** retain the checked native path as an experimental wide-GPU candidate;
no automatic32-bit/CPU/global default promotion. Full94945/94946 candidate jobs
remain pinned and were not inspected. Next authorized route: selective Taylor
snapshot padding initialization,with poisoned-buffer/boundary tests and complete
CPU/GPU parity/timing in the same bounded envelope;distributed ownership and
inactive zeros must remain exact. I/O overlap still requires a separate explicit
buffer/dependency ledger. No full-size native-layout run launched.


## Optional client integration gate

STREAM-071. [Complete client CPU/GPU validation](../streaming-client-layout/report.md)
now exercises explicit `VectorLayout: "native"` / `-vector-layout native`;scalar
remains default. The shared production adapter replaces duplicated fixture dispatch
and is used by prefix/full vector paths (including row/product shortcut if selected).
No new principal tile or arithmetic;complete small-client output/recovery is pending.
This adds an explicit experimental route,not a measured full-size/default promotion.


Complete client gate94954 now [passed independent CPU/GPU output and ordinary recovery](../streaming-client-layout/report.md#verified-result94954).
Small complete encoding showed no gain (CPU9.343→10.239 seconds,GPU8.067→8.088);
scalar remains default. Native layout stays explicit experimental;wide screen94948
is not superseded by different small geometry and is not full-size evidence.


Later actual-width phase evidence97032 motivates a separate
[s17/s18 vector-length comparison](../streaming-vector-layout/report.md),holding
clmul/native codec fixed. This does not revise the historical shorter-vector
results or promote the native-layout option before new complete-phase evidence.
