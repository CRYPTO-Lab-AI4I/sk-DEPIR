# Explicit bounded transpose readers in client encoding

STREAM-129, December18,2026 UTC. Implemented; paired CPU/GPU job **97172 submitted**.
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
