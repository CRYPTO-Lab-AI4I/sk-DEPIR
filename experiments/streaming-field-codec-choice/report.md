# Choosing five-byte codec directions

STREAM-075/076, December13,2026. **94979 independently verified;experimental,not promoted.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [regressions](test_controller.py),
[analyzer](analyze.py), [shared fixture](../../encoding/liftrs-shared/streaming_field_codec_profile_test.go),
[production Go fallback/I/O](../../encoding/liftrs-shared/streaming_field_words.go),
[shared native descriptor](../../encoding/liftrs-shared/streaming_backend_cpp.go),
[prior complete/kernel evidence94975](../streaming-native-field-codec/report.md#verified-result94975).
Source/commands pinned in [receipt](submission.json);[raw results](runs/choice-01/results.json),
[cases](runs/choice-01/cases.json),[independent analysis](runs/choice-01/analysis.json),
[CPU profile summary](runs/choice-01/profile.log) and [scheduler log](slurm-94979.log).

## Decision and minimal implementation

94975 passed complete s17/s18 compact transforms with native codec CPU3.32%/1.53%
lower time,GPU9.98%/9.57% lower. However64-MiB kernels showed native decode23–30%
lower time and encode17–18% higher time. Do not select both directions merely
because one is fast or assume kernel choices combine into a complete benefit.

Compare three explicit per-executor choices:`go` (both Go),`native` (both C++),
`native-decode` (C++ reader,Go writer). Reuse unchanged checked C++ kernels and Go
reference. The native descriptor simply leaves Encode=nil for the mixed choice;
existing independent nil-callback fallback retains the Go writer. A focused
ordinary I/O regression now checks each nil direction independently,as well as
no-mutation/short-read/error behavior. No public client/default selection yet.
No format,arithmetic,field parameters,validation policy or new buffer/thread.
The private fixture uses one enum instead of accumulating conflicting booleans.

## Matched complete method

One source/binary/plugin. Fixed Go→native-both→native-decode order,each with s17/
five-byte and s18/five-byte workfiles,dimension22,1M-native-word tiles/batches,
edge512,fused5,coalesced reads,GPU blocks,scalar layout/full clearing/synchronous
I/O. CPU-only and GPU-assisted forward/inverse per shape:6 configurations and24
complete transforms. Independent resident native arithmetic/scalar-storage oracle,
inverse hashes,exact file calls/bytes,GPU work/allocations/transfers,callback counts
and48-MiB principal host buffers must match. Only conversion direction varies.

94975's24 checked64-MiB kernel samples are reused;do not rerun their calibration.
Shared fixture's old entry point preserves two-choice behavior. Shared analyzer
compares equal shape groups against the first named choice;old two-choice keys/
shape remain unchanged. New three-way summary labels each comparison explicitly.

No new retained file bytes per case or recomputation;the extra choice retains
another pair of synthetic case files. Prior672 MiB for4 cases predicts1008 MiB
for6,plus conservative256 MiB binary/metadata allowance (<2 GiB cap). No extra
principal buffers,GPU memory or threads. Cgo/validation/Go-write costs are inside
complete time;no claim they are free. Fixed-size metadata/nil selection is not a
large memory trade-off. Small/kernel results do not set full-size runtime/defaults.

## Resource admission and checks

Existing admitted bounded envelope unchanged:one H200/one node/4 CPU cores,
16 GiB requested RAM,12 GiB process RSS guard,8 GiB Go soft cap,512 MiB owned device
cap (context extra),2 GiB new retained cache,4 GiB scratch,600s numerical+15s profile
flush,1200s controller,1800s scheduler,no requeue. Go1.27.3/GCC14.2/CUDA12.9.1,sm90,
profiled warm HPC NFS. Prior4-case controller142.449s;two additional cases add roughly
one-half the numerical work while removing repeated kernel/unit steps,within
20/30min headroom. No full-size codec/s18 resource admission or CPU94945 inspection.

Ordinary field I/O/callback/directional fallback/native-I/O checks passed0.004s.
Two new controller/summary/resource regressions and two existing native-codec
controller regressions passed. Corrupt mode,GPU payload,host buffers and mis-grouped
summary comparisons rejected. Existing two-choice summaries retain old structure.
Unchanged native kernels/binding validation already passed94975;no repeated broad
sanitizer/kernel unit suite. Allocation-side ordinary and complete CPU/GPU oracles
remain mandatory. Stateful selector,budget,shell/source/path/fresh namespaces/free
storage and exact scheduler admission checked before expensive phases.

```sh
python3 -B -m unittest discover -s experiments/streaming-field-codec-choice -p test_controller.py
python3 -B experiments/streaming-field-codec-choice/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-field-codec-choice/slurm-%j.log experiments/streaming-field-codec-choice/run.sbatch choice-01 --revision <commit>
python3 -B experiments/streaming-field-codec-choice/analyze.py
```

Results `runs/choice-01/`;cache `.cache/liftrs/streaming-field-codec-choice/choice-01/`.
Preserve profiles,all raw case files/source/plugin/payload seals and partial cases.
Logs emit bounded actual phase/tile work plus resource observations every30–60s
in long work. No agent monitoring while jobs run. Independent saved-file audit
required on completion. CPU94945 and full GPU94946 profile evidence remain separate.

## Next gate

Choose using complete CPU/GPU directional timings,not the faster kernel alone.
If mixed mode is consistently useful,prepare explicit shared client integration
with exact option/error/representation/buffer propagation and explain narrow versus
wide validation limits. Do not automatically promote or launch a full-size codec
run. Negative/mixed results remain reproducible and Go fallback remains available.
No extra full encoding,combined native-layout/padding/read-ahead factor,or revised
s18 ETA is justified by this fixed-order screen alone.


## Submitted94979

[Receipt](submission.json),literal ed999d233d48e34194017d38831666889873e9b2,
1334 source inputs preflighted. Results `runs/choice-01/`,log `slurm-94979.log`,
cache as above. Ordinary independent fallback/error tests,offline regressions,
budget/shell/source/path/fresh namespaces/free-space and exact scheduler test-only
passed. Complete native/CPU/GPU oracles run in admitted allocation. No monitoring.
CPU94945 was not inspected;candidate defaults unchanged.


## Verified result94979

The independent analyzer passed receipt/job/revision binding,all1334 source hashes
against immutable ed999d233d48e34194017d38831666889873e9b2,the plugin checksum,
48 retained payload hashes totaling1008 MiB,and saved case equality. All24 complete
CPU/GPU forward/inverse transforms passed independent resident arithmetic/storage
oracles and inverse hashes. All file-call/byte,callback,GPU allocation/work/transfer
and principal-buffer equality checks passed across conversion choices. Seven
commands exited zero with no guard;ordinary Go fallback/error and native I/O tests
passed. Existing native kernel validation from94975 was reused,not repeated.

Complete time below is the mean of one forward and one inverse transform,including
file I/O,conversion,layout,arithmetic,transfers and writeback. It is not a full
encoding or an isolated codec time. All entries use48 MiB principal file buffers.

| Field width | Backend | Go conversion | Native both directions | Native decode +Go encode |
|---|---|---|---|---|
| s17/five-byte | CPU-only |3.543792 s|3.465928 s (**2.20% lower**)|3.395630 s (**4.18% lower**)|
| s17/five-byte | GPU-assisted |1.073860 s|1.039977 s (**3.16% lower**)|1.071112 s (**0.26% lower**)|
| s18/five-byte | CPU-only |3.604096 s|3.550783 s (**1.48% lower**)|3.512817 s (**2.53% lower**)|
| s18/five-byte | GPU-assisted |1.085379 s|1.019673 s (**6.05% lower**)|1.015810 s (**6.41% lower**)|

Percentages are relative to Go in this job. Controller152.335 seconds;sampled
numerical process RSS442.340 MiB,max sampled child RSS601.484 MiB during build.
Neither is whole-node/page-cache usage. CPU cases own zero GPU bytes;GPU cases
own17.569–19.069 MiB,identical across choices;driver/context excluded. Raw files
remain in the receipt's ignored cache;profiles and small evidence are retained
beside this report. Actual principal buffers,file/GPU traffic and retained file
sizes per case are unchanged;conversion itself adds no large memory/storage cost.
The comparison's third arm accounts for the extra synthetic retained payloads.

### Decision and next gate

Mixed conversion is not a consistent GPU winner. At s17 width its GPU forward
transform took1.208907 seconds versus1.158829 seconds with Go (**4.32% longer**),
while inverse0.933318 versus0.988891 seconds was faster;the mean is nearly flat.
Native both directions is lower in all four means,but s17 GPU forward is also
slightly slower (1.163120 versus1.158829 seconds). At s18 the two native choices
are within0.4% on the GPU. These directional/fixed-order results do not establish
statistical significance or a universal fastest choice. Prior94975's larger GPU
reductions were not reproduced at the same magnitude;retain both measurements.

**Keep Go as the public client conversion default.** Do not integrate or promote
mixed conversion as a universal candidate based on its kernel result. The private
fixture retains explicit `go`, `native`, `native-decode` selections;these were not
public CLI flags at that checkpoint. The later [explicit client codec integration](../streaming-codec-client/report.md)
retains Go defaults after combined-path evidence96926. Existing client packing/read/layout/backend flags remain available.
Native both directions remains a plausible later optimization,not a demonstrated
full-client speedup. No additional screening sweep or full-size allocation is
submitted. Conditional shared-client integration is deferred until the outstanding
full CPU94945 result/profile can be assessed alongside the independently verified
GPU94946 profile. If integration is then justified,expose explicit selection,
propagate it through both backends,and validate actual five-byte conversion plus
complete output/recovery;an s10 client alone does not exercise the wide codec.
Full s18 encoding remains unrun;~30-hour compact GPU and4–12-day CPU projections
are unchanged. CPU94945 and all other jobs were not inspected.
