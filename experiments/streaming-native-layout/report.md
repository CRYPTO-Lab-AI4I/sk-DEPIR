# Native vector rearrangement in streaming transforms

STREAM-068, December13,2026. **Experimental,not promoted.**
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
