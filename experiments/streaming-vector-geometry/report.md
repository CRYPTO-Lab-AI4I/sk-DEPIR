# Bounded full-geometry CPU/GPU vector comparison

STREAM-107,December17,2026. **96887 verified on both backends;leading CPU candidate.**
[Runner](run.py),[scheduler script](run.sbatch),[analyzer](analyze.py),
[controller regression](test_controller.py),
[shared fixture](../../encoding/liftrs-shared/streaming_vector_geometry_test.go),
[leading candidate96884](../streaming-field-clmul/report.md#verified-result96884).
No full FFT or database is executed.

## Decision-changing gap

96884 passed both backends and improved CPU coefficient time8–17% with80 bytes
extra metadata. CPU rows44–49%,columns30–39%,pointwise54–57% faster;GPU arithmetic
nearly unchanged. Keep this as the leading CPU candidate,not an adopted default.
That synthetic coefficient component uses2048-point local vectors. Actual s17/s18
vectors have131072/262144 values and row origins above2^32. Before enabling the
CPU arithmetic candidate or updating its model,measure those lengths/offsets using
bounded caller batches. A full encoding would add storage/output work without
isolating this remaining geometry question.

## Shared execution and checks

Use existing makeStreamingBackend/callback adapters,actual field identifiers and
full matrix dimensions34/36,with prefix metadata33/35. Header K1 is only a private
matrix-setup fixture;no verified code artifact is loaded and no database encoder
or public source loader consumes this fixture. Matrix construction allocates only
metadata,never N values. The codeword domain is2^34/2^36,not the allocated array.
Fusing0 is a vector-only planning setting;Taylor/transpose/file schedules are not
executed or calibrated. No alternative production implementation is introduced.

For each field,use8/64-MiB caller batches(2^20/2^23 native uint64 words),row and
column callbacks,first0 and last fitting vector range. This gives16 shape cases
per build,each CPU/GPU forward/inverse:64 calls per build,128 across the pair.
Counts8/64 at s17 and4/32 at s18 keep all four CPU workers usable. The high row
origins exercise true34/36-bit affine addresses. CUDA time includes transfers,
kernels and downloads;CPU time includes validation/gather/scatter/native execution.

Deterministic dense inputs use the exact seeded xorshift recipe in the fixture.
Each forward checks whole CPU/GPU equality and four independent Go Horner spots;
each inverse checks the complete original input. For full split s,the row subspace
is GF(2^s),with monic polynomial X^(2^s)+X. Its value on b*Y is b,so column
coordinates are canonical base-field powers;row coordinates include the high
origin. This derivation is beside the independent Go check. Both builds' input,
forward and inverse hashes must match. Baseline portable arithmetic is retained;
exhaustive/wide/Go/forced-fallback proofs also precede numerical work.

Only CPU LIFTRS_FIELD_CLMUL=0/1 differs across builds. Both hold scalar shortcuts1
and four-bit tables fixed. No instruction-set requirement on ordinary builds:
requested acceleration still dispatches/falls back safely. Actual feature status
is recorded by the shared analyzer. No GPU benefit is inferred from CPU timing.

## Timing,resources and retention

Each callback clock excludes setup,input generation,copies,hashes,reference checks
and persistence. Record backend/field setup separately;GPU setup includes first
context when applicable. Profiles include the complete fixture,including Go
Horner checks,so they are not isolated native-kernel sample shares. This is a
compute/transfer batch measurement,not complete-client latency or bandwidth.

Principal live input/CPU/GPU arrays are3×batch bytes:24/192 MiB. Native vector
scratch,metadata,Go heap/runtime and CUDA context are extra. At s18 the two owners'
CPU scratch is at most32 MiB by the existing callback allocation rule. Metadata
uses the unchanged64-MiB per-backend reserve;device allocations remain below the
admitted512-MiB aggregate cap(context extra),with no larger allocation admitted.
No on-disk transform workspace or database output. Save an8-MiB input and forward
reference per field/build(64 MiB total) with source/parameters/checksums. Larger
cases retain complete hashes plus deterministic regeneration rather than repeated
64-MiB input/CPU/GPU arrays. No expensive preprocessing cache is discarded;
existing verified code artifacts remain intact. Profiles/binaries/logs retained.

Unchanged HPC admission:one node/one H200/four CPU cores,16 GiB requested RAM,
12 GiB process RSS guard/8 GiB Go soft cap,512 MiB owned GPU,2 GiB new retained/
4 GiB scratch,450s numerical per build within1200s controller/1800s Slurm,no requeue.
Projected retained data/binaries/profiles under256 MiB. Useful counted callback
start/completion and native worker events plus resource observations are active.
Partial completed cases flush to cases.json. No agent monitoring.

Previous paired component controllers took~7 minutes. This adds longer vectors,
8/64-MiB batches and Go Horner spots but removes repeated file FFT work;project
roughly8–15 minutes after allocation,not a bound. Existing deadlines retain
headroom. Warm buffers,fixed baseline-first and CPU-forward/GPU-forward/CPU-inverse/
GPU-inverse order,profiling,single shape samples and HPC CPU/H200 remain limitations.
This does not validate fulls18 encoding or consumer hardware performance.

```sh
python3 -B -m unittest discover -s experiments/streaming-vector-geometry -p test_controller.py
python3 -B experiments/streaming-vector-geometry/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-vector-geometry/slurm-%j.log experiments/streaming-vector-geometry/run.sbatch geometry-01 --revision <full-commit>
python3 -B experiments/streaming-vector-geometry/analyze.py
```

Before submission check source/tool paths,shared/fresh namespaces,permissions,
free space,test allowlists and scheduler admission. Allocated proofs and the
small8-MiB case precede64-MiB work,with results preserved before larger shapes.
Do not repeat full encoding or sweep every RAM point for this decision.


## Submitted96887

[Receipt](submission.json),frozen source1cfff5c586cae719ce300e26f7e38d51f8cb317d,
1483 source inputs. Results:runs/geometry-01/;log:slurm-96887.log;cache:
.cache/liftrs/streaming-vector-geometry/geometry-01/. Source/tool paths,shared/fresh
namespaces,free space and scheduler preflight passed. CUDA-free library/CLI0.095s/
0.015s and three controller regressions/resource/shell/diff checks passed. The
paired runner resolves its binary name from the selected fixture label rather
than an arithmetic-specific filename;regression checks this. Nested scope labels
now name the actual fixture. Mode-specific native/Go/CUDA compilation/proofs and
full-geometry Horner/CPU/GPU checks await allocation. Small batches on both fields
precede64-MiB growth. Completion notifier registered locally(excluded from Git);
registration valid,delivery/wakeup not tested. No agent monitoring or default claim.


## Verified result96887

[Analyzer](analyze.py),[analysis/dispatch](runs/geometry-01/analysis.json),
[raw/controller](runs/geometry-01/results.json),[cases](runs/geometry-01/cases.json),
[Slurm log](slurm-96887.log). Frozen1cfff5c5:1483 build inputs,8 retained payloads,
both binaries/libraries and32 paired shape cases/128 timed vector calls verified.
Every Go Horner spot,whole CPU/GPU forward,whole inverse/input and cross-build
hash check passed. All32 controller commands exited0,no guard events. Hardware
active in candidate dispatch proofs/inventory;portable baseline retained.

| Actual full geometry | Portable CPU aggregate callback time | Carryless CPU aggregate time | Change |
|---|---|---|---|
|s17 rows |13.143 s |7.665 s |−41.7% |
|s17 columns |10.840 s |7.353 s |−32.2% |
|s18 rows |15.485 s |9.122 s |−41.1% |
|s18 columns |12.464 s |8.095 s |−35.1% |

Each aggregate sums matching8/64-MiB batches,first/end origins and both directions;
these are conditional callback totals,not an encoding time or statistical bound.
Every individual CPU call improved7.3–55.0%. GPU aggregates changed−0.06%..+0.45%,
with individual variation−4.3%..+6.3%;no GPU arithmetic benefit is established.
Controller297.343 seconds;baseline numerical58.803 s,candidate39.393 s include
fixtures/Go oracle/hashing/profiling. Peak sampled numerical RSS659.969/774.602
MiB;this is complete fixture memory,not isolated client RAM or a demonstrated
algorithmic regression.64 MiB retained input/forward references plus binaries and
profiles. HPC four Xeon6710E workers/one H200;exact ownership/setup per sample in
raw cases. High row origins exercise34/36-bit coordinates.

Decision:the geometry gap is closed for these CPU/H200 shapes,without a full FFT
or database. Integrate the leading arithmetic route as an explicit per-client
runtime choice rather than require a special compiled binary. Keep portable
owners/defaults and availability checks,then validate coexistence and both
backends in the ordinary build. Phase-based estimates must keep Taylor/private
I/O/output clocks unchanged unless separately measured;do not multiply total
encoding time by this vector ratio. Consumer-hardware calibration remains unknown.
