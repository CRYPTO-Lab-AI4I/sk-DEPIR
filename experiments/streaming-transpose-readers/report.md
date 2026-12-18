# Explicit bounded transpose readers in client encoding

STREAM-129, December18,2026 UTC. **Verified97172**; paired CPU/GPU, native-cache and race checks passed.
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller proof checks](test_controller.py),
[shared reader pool](../../encoding/liftrs-shared/streaming_transpose_readers.go),
[planner](../../encoding/liftrs-shared/streaming_fft.go),
[API](../../encoding/liftrs-shared/streaming_api.go),
[CLI](../../cmd/pir-encode/main.go).

## Evidence and implementation

[97113](../streaming-local-reads/report.md#verified-result97113) validates1/4/16
readers at actual s17/s18 compact row spacing. At s18,warm read32.19→8.75 ms with
four readers;advised-eviction read425.44→71.37 ms with16. Sixteen is slightly slower
than four when warm. This is I/O depth,not CPU core count. It does not establish a
universal policy or a full-encoding speedup.

Expose `StreamingTileOptions.TransposeReaders` independently for prefix/full.
Zero/one preserve serial reads;2..16 explicitly enable a bounded row-reader pool
for in-place transposes. Reject negative,larger or out-of-place concurrent counts.
CLI `-transpose-readers` applies to both transforms;JSON/API can set them separately.
Keep **serial defaults** and every earlier option. Counts not covered by a runtime
model are uncalibrated;the new option participates in exact cost identity,so a
serial price cannot silently price a concurrent mode. Planning requires no CUDA.

One pool lives within one square-tile phase. Workers read disjoint destination
rows and own conversion staging. The main caller collects every row's result and
updates counters,then reads the other tile before either destination is overwritten.
Writes,local layout,affine/numerical logic and the2:1 row shuffle stay unchanged.
Queues hold a complete batch;all error results are drained and workers joined.
Partial failures cannot leave goroutines blocked or produce a checkpoint. Preserve
padding,field,offset,short-read and EOF behavior. File/resident/native-workspace
views retain their existing synchronization. Whole-square contiguous reads bypass
pool creation. No additional device buffers,GPU transfers or file I/O are added.

## Explicit host admission

At each noncontiguous tile edgeE,active readersA=min(requested,E),reserve:
`A*E*stored-slot-bytes +64*E + A*16 KiB`.
The first term covers conversion staging(the native view is conservatively priced),
the second covers job/result queues,and the last estimates per-reader stack/metadata.
Runtime/GC/OS headroom remains additional;this is not a hard RSS bound. Prefix/full
pool lifetimes do not overlap;complete host admission includes their maximum phase.
`StreamingClientPlan.TransposeReadBytes` reports the peak dedicated reserve,already
included in `EncodingHostBytes`,not added to that total again.

For compact2048-edge tiles,this reserves232 KiB for four readers and544 KiB for16
(about0.227/0.531 MiB). Actual payload queues are smaller than the conservative64*E
allowance. All existing memory limits apply;one byte below the required phase cap
is rejected. Native-file/workspace paths may serialize under existing locks and
need not benefit. Defaults remain serial;no smaller-memory/slower path is selected
implicitly. Runtime benefit outside the measured I/O kernel is still unknown.

## Validation and resources

Unit checks cover native/narrow/five-byte file transposes,rectangular shuffle,
inverse,exact byte counts,failed-file worker joins,tight/invalid/out-of-place
admission,public/CLI flag propagation and exact range-model cost identity. Native
CPU smoke includes cached native workspace;the admitted GPU binary checks the
same view with CUDA work. CPU-only ordinary builds stay free of CUDA dependencies.

Compare0/4/16 production reader settings on the same local-file four-worker
clmul/union/native-codec scalar coefficient operation. Fields17/18,full2^22/prefix2^21,
zero and30%/16% serialized cache,both CPU/GPU:24 cases. Check independent full Go
convolution,hashes,actual option/reserve,identical logical I/O,device/cache ownership
and codec calls. Existing tiny output/recovery checks remain. Retain profiles,
setup,phase/complete clocks and resource observations. Add a focused race check
inside this admitted allocation for the new concurrent storage helper.

Within existing admission: **four CPU cores,one H200,16 GiB requested RAM**,12 GiB
process RSS guard,8 GiB Go soft cap,512 MiB owned GPU cap(context extra),2 GiB new
retained/4 GiB scratch,1200-second controller/1800-second scheduler,no requeue.
Three local data sets plus durable copies require about902.4 MiB in each storage
budget,plus source/build cache/binaries. Expected8–15 minutes after allocation,
not a bound;450-second numerical deadlines per mode and180-second focused race
command remain within the controller. Local payloads are copied/hashed to shared
storage after measurement;all useful data/profiles remain durable.

Warm small geometry and fixed order can hide cold-read benefit or amplify queue
cost. Preserve regressions and keep caller choices explicit. This job establishes
shared implementation/correctness and bounded complete effects,not full s17/s18
performance or universal default promotion. No full database benchmark is proposed.

```sh
python3 -B -m unittest discover -s experiments/streaming-transpose-readers -p test_controller.py
python3 -B experiments/streaming-transpose-readers/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-transpose-readers/slurm-%j.log experiments/streaming-transpose-readers/run.sbatch readers-01 --revision <full-commit>
python3 -B experiments/streaming-transpose-readers/analyze.py
```

Metadata:`runs/readers-01/`;durable data/binaries:
`.cache/liftrs/streaming-transpose-readers/readers-01/`.
[Local preflight](local-preflight.json) records exact CPU/CLI/native checks and source
hashes. Submit then yield with ignored notifier;no job monitoring.

## Submission97172

[Receipt](submission.json), [frozen-source preflight](submission-preflight.json).
Source `c27bed1280eea58a773112d73ff9bab9495cc160`.
Results:`runs/readers-01/`;log:`slurm-97172.log`.
Frozen ordinary Go/API/CLI/admission/error checks passed before submission.
Four cores,one H200,16 GiB requested RAM and all declared guards remain active.
Ignored completion notifier registered;no scheduler/log monitoring or result claim.
An earlier submission attempt was not executed because automatic approval review
hit a usage limit;the same approval path succeeded after the user's resume request.

## Verified result97172

[Receipt](submission.json), [results](runs/readers-01/results.json),
[analysis](runs/readers-01/analysis.json), [all24 cases](runs/readers-01/cases.json),
[focused race check](runs/readers-01/reader-race.log), [Slurm log](slurm-97172.log).
Source `c27bed1280eea58a773112d73ff9bab9495cc160`. All24 CPU/GPU coefficient cases,
native cached-workspace smoke, reader option/reserve and exact I/O/hash/oracle/device/
cache proofs pass. Focused race check passes.1602 frozen source inputs/72 durable
payloads verified;35 commands exit0,no guards. Local payloads copied/hashed to
shared storage after timing;no node-local file is required for verification.

Controller374.768 seconds. Sampled numerical process-group RSS481.289 MiB(serial),
471.297 MiB(four readers),455.961 MiB(16 readers);maximum command RSS653.680 MiB(build).
Owned GPU14.138 MiB plus context;raw payload902.400 MiB retained outside Git. HPC4 CPU
cores/one H200/16 GiB requested RAM,local XFS. RSS differences are observations,
not proof that adding readers reduces memory. The explicit planner reserve remains
additional and must fit the client's budget.

| Field / backend / cache | Serial complete coefficients |4 readers |16 readers |
|---|---|---|---|
|s17 / cpu / 0% |6.485 seconds |6.420 seconds |6.456 seconds |
|s17 / cpu / 30% |6.467 seconds |6.505 seconds |6.448 seconds |
|s17 / cuda / 0% |1.840 seconds |1.793 seconds |1.815 seconds |
|s17 / cuda / 30% |1.801 seconds |1.760 seconds |1.757 seconds |
|s18 / cpu / 0% |6.518 seconds |6.572 seconds |6.488 seconds |
|s18 / cpu / 16% |6.486 seconds |6.520 seconds |6.428 seconds |
|s18 / cuda / 0% |1.842 seconds |1.795 seconds |1.787 seconds |
|s18 / cuda / 16% |1.818 seconds |1.785 seconds |1.768 seconds |

Concurrent settings reduce the measured warm transpose clock about6–11%. Complete
CPU changes are small/mixed(approximately−1.0% to+0.8%);GPU improvements approximately
1–4%. These bounded warm operators do not establish full-size cold-storage benefit.
The actual-stride97113 I/O evidence shows larger advised-read opportunity,with its
cache/locality limitations retained. Serial defaults stay unchanged.

Close the existing integration gate and fold serial/4/16 choices into the
[local configuration generator](../streaming-local-config/report.md). Apply a
qualified fraction of matched read gains to tile reads only;do not credit serial
row shuffling,layout or writes. Existing serial price stays an exact control.
Use public metadata selection/admission once;no new numerical/tuning job is needed.
