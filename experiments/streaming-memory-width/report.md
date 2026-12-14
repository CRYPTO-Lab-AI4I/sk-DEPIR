# Wide-field memory-schedule comparison

STREAM-080, December14,2026. **95013 passed and independently verified;larger tiles did not improve runtime.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [regressions](test_controller.py),
[analyzer](analyze.py), [shared transform fixture](../../encoding/liftrs-shared/streaming_fft_cuda_test.go),
[case selection](../../encoding/liftrs-shared/streaming_memory_width_profile_test.go),
[shared verifier](../streaming-coefficient-profile/run.py),
[verified small-client gate95011](../streaming-memory-client/report.md#verified-result95011).
Source/commands/results pinned in receipt on submission.

## Why this next measurement

The shared public planner's complete s10 CPU/GPU integration95011 passed.
Larger tiles lowered CPU encoding5.52%,tile+fusion6.67%,GPU times nearly flat.
That small domain does not establish a wide-field RAM/time curve. The next recorded
step compares existing64-MiB tiles with128 MiB at fixed four workers, separately
adding one fused stage. Both sizes are smaller than the selected domain.
No arithmetic/serialization/backend/default changes or additional public flags.

One source/build/plugin, synthetic s18/36-bit extension fields stored in five
bytes, dimension25 (2^25 values,256 MiB native logical array), coalesced reads,
in-place work, scalar layout, full clearing, synchronous I/O and edge2048.
Schedules:64 MiB/fusion5,128 MiB/fusion5,128 MiB/fusion6. CPU-only and GPU-block
hybrid forward/inverse per schedule:12 complete transforms with independent
resident native scalar/storage oracle and inverse checks. Oracle generation and
verification are outside complete-transform latency and reported separately.
This is a representative subdomain, not full s18 global36 geometry, full encoding,
laptop/SSD/network timing or a forecast of the same proportional full-size gain.

Shared fixture calls use the production CPU adapter; CUDA retains checked
vector/window/block composition. GPU fixture has one active matrix owner per
measurement; the complete client retains both prefix/full owners, so its public
planner's joint/single-phase device constraints still apply. Do not equate this
fixture's owned bytes with a full-client plan or bypass the512-MiB client cap.

## Memory, I/O and storage ledger

| Schedule | Principal file buffers, including row flags | Owned GPU | Runtime / I/O |
|---|---:|---|---|
|64 MiB tile/f5|328.008 MiB|Measured by job, capped512 MiB|Baseline complete measurement pending|
|128 MiB tile/f5|648.008 MiB|Measured by job, capped512 MiB|Larger vector batches; complete benefit unknown|
|128 MiB tile/f6|648.008 MiB|Measured by job, capped512 MiB|More local stages; file passes/transfer differences counted, benefit unknown|

CPU owns no GPU allocation. Oracle/input/decoded verification arrays are benchmark
memory beyond these principal buffers; conservative live numerical footprint is
several GiB, within unchanged12-GiB process guard/16-GiB RAM request and8-GiB Go
soft cap. No physical-RAM minimum is asserted. Device/context cost is separate.
No added transforms or recomputation inside encoding, but the independent resident
oracle is regenerated outside timed execution for each case as in the shared fixture.

Reuse one fresh job-owned directory of identical deterministic synthetic input,
oracle,CPU/GPU forward and inverse workfiles across schedules. Saved per-case
oracle comparisons,output hashes,counters and elapsed phases precede reuse. Each
case rewrites its deterministic input/oracle before measurement,so later cases
cannot consume the earlier case's numerical result. Final raw files are identical
across choices and their saved hashes must agree;retain them once,all profiles and
all case JSON. Never delete or overwrite project preprocessing/reference caches.
Default fixture behavior remains fresh/exclusive; reuse is explicit and requires
in-place work. A focused allocation-side directory/collision/non-directory test
runs before the large phase, and the numerical suite exercises scratch reset.

Four256-MiB native files (input/oracle/CPU+GPU forward) plus two160-MiB packed
inverse workfiles total **1344 MiB**. Conservative256-MiB binary/metadata allowance
gives1600 MiB under the2-GiB new-retained cap. Three separate copies would exceed
that cap; documented reuse avoids a storage budget increase. No snapshots of
failed/intermediate mutable work are promised; completed case checks/profiles are
retained even if a later phase fails. Final checksum readback verifies the one
shared cache on successful completion.

Odd dimension25 needs8192 bytes of existing rectangular-transpose row flags.
The shared Python verifier now accepts an explicit dimension (default22 unchanged)
and accounts for those flags only for an explicitly in-place odd domain. No
production arithmetic/storage implementation changed. Legacy coefficient cases
pass unchanged; corrupt/missing row flags are rejected by a focused regression.

## Resources, preflight and commands

Existing admitted bounded envelope:one H200/one node/4 CPU cores,16 GiB requested
RAM,12 GiB process RSS guard,8 GiB Go soft cap,2 GiB file-buffer admission,
512 MiB owned device cap (driver/context extra),2 GiB new retained cache,4 GiB
scratch,600-second numerical+15-second profile flush,1200-second controller,
1800-second scheduler,no requeue. Go1.27.3/GCC14.2/CUDA12.9.1,sm90,profiled warm
HPC NFS. No larger RAM/VRAM/storage/full database allocation is requested.

Prior94979 numerical phase73.402 seconds for6 dimension22 cases. Three dimension25
cases have4x the combined points and25/22 depth:roughly334 seconds of numerical
work by that coarse model,not a bound. Keep600 seconds with profile flush and
20/30-minute controller/scheduler headroom. New shape/oracle/file setup and all
checks remain inside the job deadline. Do not use a kernel timing as the complete
runtime estimate. All partial cases/profiles and progress logs survive failure.

Two controller regressions passed:historical dimension22 cases and odd-domain flag
accounting;unchanged budgets/cache-footprint checks. Ordinary planner/admission/
coalesced and fixture-directory tests passed. The same fixture-directory check runs before
numerical work in allocation. No new CUDA kernel or broad sanitizer rerun.
Check source snapshot, selectors,tool/path/fresh namespaces/free space and exact
scheduler admission before submission. Actual phase/pass/tile events flush every
30–60 seconds; resource-only observations are not forward progress. Logging and
profiling are inside complete profiled timings,not an unprofiled latency baseline.

```sh
python3 -B -m unittest discover -s experiments/streaming-memory-width -p test_controller.py
python3 -B experiments/streaming-memory-width/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-memory-width/slurm-%j.log experiments/streaming-memory-width/run.sbatch width-01 --revision <full-commit>
python3 -B experiments/streaming-memory-width/analyze.py
```

Expected results `runs/width-01/`;cache `.cache/liftrs/streaming-memory-width/width-01/`.
No monitoring. On completion verify source/plugin/shared-cache/case evidence and
update the main reference before choosing a larger-RAM point. No new default or
s18 runtime projection follows from this component screen alone.


## Submitted95013

[Receipt](submission.json), literal source
`d746405339a887d2fe4c68e0761fc102a0e50c20`,1348 immutable build inputs checked.
Selectors,source/tool/path/fresh namespaces/free space,ordinary unit/verifier tests,
wrapper syntax and exact scheduler admission passed. Results `runs/width-01/`,
log `slurm-95013.log`,cache `.cache/liftrs/streaming-memory-width/width-01/`.
Same resource envelope; no numerical result before completion. Completion notifier
registered outside Git. No agent monitoring.


## Verified result95013

[Raw results](runs/width-01/results.json), [independent analysis](runs/width-01/analysis.json),
[cases](runs/width-01/cases.json), [profile](runs/width-01/profile.log),
[scheduler log](slurm-95013.log). Analyzer verified1348 immutable source hashes,
plugin checksum,all8 final shared-cache payload hashes totaling1344 MiB,and all12
CPU/GPU forward/inverse oracle/counter/odd-domain flag checks. Seven commands
exited zero,no guards. Controller465.505 seconds;sampled numerical process-group
RSS2613.297 MiB (2.552 GiB),including resident reference/verification arrays,not a
per-case client minimum. Shared-cache reuse succeeded;all per-case decoded hashes
agree with the original input/oracle. Profiles/data retained;no duplicate readback.

Complete means below average one forward and one inverse transform,including
file I/O,conversion/layout,native arithmetic or GPU transfers and writeback/fsync.
Oracle construction and decoded-output verification are outside those phase clocks.

| Setting | CPU mean | GPU-assisted mean | Principal file buffers | Owned GPU |
|---|---:|---:|---:|---:|
|64 MiB/f5|35.844050 s|12.578601 s|328.008 MiB|131.069 MiB|
|128 MiB/f5|37.408298 s (**4.36% longer**)|14.126559 s (**12.31% longer**)|648.008 MiB|259.069 MiB|
|128 MiB/f6|36.349269 s (**1.41% longer**)|13.427936 s (**6.75% longer**)|648.008 MiB|259.069 MiB|

CPU owns zero GPU memory;driver/context excluded. Larger tiles add320 MiB principal
host buffers and128 MiB owned GPU,with unchanged retained file capacity. No
per-case process RSS is available;the suite peak must not be assigned to each mode.
Fixed-order profiled warm HPC NFS single forward/inverse means,not significance
or full-database/laptop/SSD/consumer-GPU timings. Do not extrapolate the earlier
small s10 gain:larger tiles are not a validated faster default on wide data.

64→128-MiB tile-only preserves reads5662583360 bytes/writes2180874240 bytes and
numerical work;vector callbacks halve8→4 per transform but total vector words
stay67108864. Fusion6 lowers reads5369043520/writes2055065600 bytes and Taylor
windows2703→2319. Extra fusion helps that phase but does not offset all vector
phase overhead in this comparison. Transpose edges stay fixed;larger tiles did
not automatically enlarge transpose blocks.

| Vector row+column mean | CPU64 MiB | CPU128 MiB | GPU64 MiB | GPU128 MiB |
|---|---:|---:|---:|---:|
|Complete vector phases|19.925958 s|21.421678 s|1.960428 s|3.486153 s|
|Backend callbacks within those phases|17.955969 s|18.085596 s|0.262619 s|0.260678 s|

Callback times are nested,not extra wall time. Similar reference/transpose timings
and callback arithmetic volume suggest the increase is host work outside vector
callbacks (packing,I/O/conversion/allocation),not extra numerical operations. This
does not isolate a specific cache mechanism. Keep64-MiB defaults;the evidence does
not imply that all higher-RAM architectures are slower or that the resident path
cannot benefit from memory.

Next [independent vector-batch limit](../streaming-vector-limit/report.md):keep
128-MiB storage/fusion tile but bound vector packing/kernel batches to64 MiB.
One shared parameter/executor,not another encoder. Compare final-pair identical
file I/O,arithmetic words/transfers/owned device with different vector call/packing
granularity,CPU and GPU. Same bounded resources;no unadmitted4–16-GiB/full database
run,automatic default or revised s18 projection.
