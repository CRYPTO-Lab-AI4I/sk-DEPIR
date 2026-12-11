# Fuse transform boundary rows with spectrum multiplication

STREAM-056. Internal prototype implemented; validation job94777 passed and verified. No client/API/default change and no
measured speedup yet. [Runner](run.py), [Slurm wrapper](run.sbatch),
[offline regressions](test_controller.py), [analyzer](analyze.py),
[composed helper](../../encoding/liftrs-shared/streaming_spectrum_product.go),
[shared transform body](../../encoding/liftrs-shared/streaming_fft.go),
[ordinary order/error/I/O tests](../../encoding/liftrs-shared/streaming_spectrum_product_test.go),
[CPU scalar reference checks](../../encoding/liftrs-shared/streaming_product_cpp_test.go),
[CPU/CUDA product fixture](../../encoding/liftrs-shared/streaming_product_cuda_test.go),
[paired benchmark](../../encoding/liftrs-shared/streaming_rows_product_profile_test.go),
[optimization plan](../../docs/streaming-optimization.md).
Producing revision is pinned by the submission receipt when submitted.

## Decision and dependency proof

[94776 passed](../streaming-taylor-sources/report.md#verified-result94776): source
coalescing reduced read volume41–55% but native complete timings were mixed,
including a2% s18 hybrid regression. Keep that setting optional; reduce compatible
file passes before another source-layout/ABI investigation.

The full spectrum multiplication currently runs forward FFT → immutable
canonical-spectrum multiplication → inverse FFT. Forward ends with complete
row transforms in canonical file order; inverse starts with their inverse row
transforms. At that boundary, different row-aligned tiles have no shared mutable
inputs. For each tile, read working values and the same canonical spectrum tile,
apply forward rows, multiply, apply inverse rows, then write once. The transforms
before/after that tile boundary keep the same Taylor,transpose,column schedule.
No division,normalization,spectrum permutation,coefficient truncation,extra
transform,recomputation or cryptographic behavior changes. Row callbacks still
receive the existing interleaved vectors and exact global row origins.

The private FFT core accepts an explicit internal row-pass selector. Existing
whole-file/region entry points always request the full row pass and preserve
all metadata,extent,alias and callback validation. Only the new composed helper
omits those two file row passes and supplies them inside pointwise callbacks.
Intermediate files are not completed FFT outputs or restart/publication artifacts.
Real source-file alias/truncation is rejected before forward work; opaque sources
retain their upstream immutability contract and normal short-I/O checks. Failed
row/product callbacks cannot commit the current pointwise tile; earlier private
work can be partial and never publishes an encoded result.

### Exact cost and memory trade-off

For N values with B stored bytes each, fusion removes **2*N*B bytes read and
2*N*B bytes written**. Canonical source reads,all arithmetic,row/Taylor/vector/
product callback counts and GPU upload/download payloads remain unchanged. The
full-size mathematical saving for one product would be64 GiB total file traffic
at s16,native512 GiB at s17 and2 TiB at s18; optional five-byte s18 saves1.25 TiB.
These are exact pass-count projections, not measured physical storage traffic or
runtime estimates. No peak working-file storage is removed by this prototype.

The product phase uses three native tiles plus one existing row-packing tile,
or five total with compact conversion, rather than three/four. Its peak therefore
rises to the **already admitted FFT peak of four/five tiles**, not above it.
Actual heap retention/RSS/cgroup/page-cache behavior remains unmeasured for full
encoding; do not call phase-local payload growth free. CPU/vector packing work is
unchanged; GPU transfers are unchanged in this first prototype. A future resident
GPU composition could remove transfers but would be a separate kernel/ABI design.
Complete latency is unknown and may not track file bytes on warm storage.

The prototype stays private to validation; current mathematical client encoding
retains its existing complete FFT/product/FFT path. No slower mode is adopted,
no CLI option is added before integration and no full s17/s18 job is authorized.
Prefix-product fusion is a later integration, not implemented here.

## Validation and timing boundaries

Ordinary CGO-disabled tests compare separate/fused schedules against an independent
row-aware expected result for32/64-bit words,including values above2^32,native/
five-byte storage,square and rectangular transforms,in-place and separate-file
transposes. Check exact2*N*B read/write savings,global row origins,short source,
source alias and callback-error behavior. The first test run caught a fake backend
using row-major data instead of the documented interleaved callback layout; the
fixture was corrected before the ordinary suite passed. No numerical change was
made to hide a failure. Existing pointwise/native/coalesced/FFT-plan tests pass.

In the allocation, quick checks include actual native scalar-convolution products
at small s4/s16/s18,compact controls,the unchanged complete FFT/byte/reuse/coefficient
paths and new ordering/error tests. Arithmetic kernels are unchanged; no redundant
GPU sanitizer suite is needed. A new paired benchmark then uses one current
CPU/CUDA-tagged binary and one sealed unchanged CUDA plugin. Separate then fused,
s16 native,s18 native,s18 five-byte; each case executes CPU then explicit hybrid.
Dimension20 (2^20 values),tile65536 native words,transpose edge128,fused Taylor5
levels,in-place work and packed source reads. Independent sparse-polynomial
scalar spectra/convolution produce expected bytes; no FFT generates the oracle.
Each completed case is saved before later cases,with full outputs/progress/profile.

Require identical complete outputs,source input/oracle,product/vector/window/fused
callback work,device owned bytes and GPU transfers. Exactly32 file reads and32
writes disappear per sample;2*N*stored bytes each direction. Product itself still
reads the same working/source tile and writes one tile. Its measured interval
includes both row callbacks in fused mode and is explicitly named
`fused_rows_product_seconds`; do not compare it as plain pointwise arithmetic or
sum it into other FFT clocks. Complete clocks include both transforms,multiplication
and final fsync; fixture/oracle/setup/checksums are outside sample clocks but
inside the controller. No minimum speedup is required for experiment success;
a correct slower result remains evidence,not a harness failure.

Fixed-order single-sample,profiled warm HPC NFS,different field/storage geometries:
not statistical/full-size/laptop/SSD/consumer-GPU timing or a narrowed s18 ETA.
Only after measured correctness/latency decide client integration and the full
s16 correctness/performance gate; preserve faster validated defaults if mixed.

## Resource admission and reproduction

Existing admitted bounded envelope unchanged: one H200,4 cores,16 GiB requested
RAM /12 GiB process RSS guard /8 GiB Go soft cap,512 MiB owned GPU cap(context/
driver extra),2 GiB new retained cache /4 GiB scratch,600-second numerical test
plus15-second profile flush,1200-second controller,1800-second scheduler.
Go1.27.3/GCC14.2/CUDA12.9.1,sm90,shared HPC NFS. Retained raw-file upper estimate
280 MiB plus256 MiB binaries/metadata fits2 GiB. Planned FFT/combined-product
payload1 MiB at s16,2 MiB at native s18 and2.5 MiB at five-byte s18,all within
4-MiB fixture cap. Resident reference/input/native scratch/runtime are additional
inside the guarded process budget. Largest GPU allocation remains under512 MiB.

Earlier2^18-point spectrum-product suite took34 seconds; current transform/profile
suites took40–80 seconds for24 transforms. This suite uses12 transforms on2^20
points with64K-word tiles/larger transpose blocks,plus sparse scalar oracle setup.
The10-minute worker/20-minute controller/30-minute scheduler leave substantial
headroom for fourfold size and the new checked composition. Reuse shared validated
compiler/launcher/resource/progress guards,with early exact quick/benchmark
selection checks. No extra calibration job is needed. Tagged build and native
small checks run before large bounded samples; save partial results on failure.

```sh
python3 -B -m unittest discover -s experiments/streaming-rows-product -p test_controller.py
python3 -B experiments/streaming-rows-product/run.py --check
bash -n experiments/streaming-rows-product/run.sbatch
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-rows-product/slurm-%j.log \
 experiments/streaming-rows-product/run.sbatch rows-01 --revision <commit>
# After completion notice only:
python3 -B experiments/streaming-rows-product/analyze.py
```

[Local checks](checks.txt). Future receipt`submission.json`,results
`runs/rows-01/results.json` and`cases.json`,profile`runs/rows-01/cpu.pprof`,
Slurm log`slurm-<job>.log`; these destinations are not passed results. Payloads
`.cache/liftrs/streaming-rows-product/rows-01/data/` outside Git; regenerate through
the pinned command. Preserve old caches/profiles; notifier remains ignored.
Do not inspect submitted job state/logs until its completion notice.


## Submission94777

[Receipt](submission.json), [results destination](runs/rows-01/),
[Slurm log destination](slurm-94777.log). Source
`657e61760c2f7584be847725d2168cd03ca484d6`;1267 build inputs checked.
Exact quick/numerical selection,fresh paths,tools and storage headroom passed.
Existing one-H200/four-core/16-GiB-host/512-MiB-device/2-GiB-retained/
4-GiB-scratch/30-minute envelope unchanged. Host notifier registered outside Git;
no job state/logs/results inspected. Tagged/native small regressions precede
composed CPU/CUDA samples in the allocation.


## Verified result94777

[Receipt](submission.json), [results](runs/rows-01/results.json),
[analysis](runs/rows-01/analysis.json), [samples](runs/rows-01/cases.json),
[profile](runs/rows-01/cpu.pprof), [profile summary](runs/rows-01/profile.log),
[Slurm log](slurm-94777.log). Source657e6176,1267 source hashes,library seal,
42 payload hashes188.000 MiB,all12 complete CPU/hybrid scalar-convolution
checks,exact source/oracle/callback/GPU/I/O/phase-payload checks,small native
FFT/coefficient regressions,ordinary checks and guards passed. Controller112.517
seconds,sampled numerical group RSS208.629 MiB. No guard tripped.

One profiled warm-HPC-NFS product per schedule/backend,4 CPU workers/one H200:

| Field /storage | CPU separate → fused | Hybrid separate → fused | Removed read /write bytes per product |
|---|---|---|---|
| s16 native |1.577 →1.651 seconds (4.7% slower) |0.477 →0.467 seconds (2.1% faster) |8 MiB /8 MiB |
| s18 native |1.886 →1.757 seconds (6.8% faster) |0.551 →0.523 seconds (5.1% faster) |16 MiB /16 MiB |
| s18 five-byte |4.801 →5.143 seconds (7.1% slower) |3.576 →3.610 seconds (1.0% slower) |10 MiB /10 MiB |

Exactly32 file reads and32 writes disappeared in each sample. GPU calls,upload/
download,owned bytes,arithmetic and output hashes match. Product tile peak3→4
native/4→5 compact fits prior FFT peak; process RSS is a suite-wide peak,not an
isolated per-mode physical-memory measurement. Store/callback timing shifts and
fixed order prevent attributing every difference to fusion or claiming a general
win. Compact regressions remain results,not excluded outliers.

**Decision:** retain the internal prototype,do not integrate/promote it into the
client yet. Native gains are modest and other modes regress; no better s18 ETA.
Measured CPU fused Taylor callbacks still take about0.11–0.13 seconds of the
0.48–0.55-second native hybrid products (roughly23–24%). Next assess moving those
complete local blocks to GPU using the existing resident Taylor kernel. This
adds a balanced block upload/download,not free acceleration. [Prototype and exact
validation/resource plan](../streaming-gpu-blocks/report.md). Existing CPU blocks
and public client selection remain the reference/default.
