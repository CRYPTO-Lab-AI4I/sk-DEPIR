# Optional CUDA encoding backend

This is the maintained optional GPU path alongside liftrs-go/liftrs-cpp. Client
hardware determines backend choice; public code preprocessing may be obtained
elsewhere. CPU-only clients/builds do not require this package, CUDA headers,
toolkit or a GPU. CUDA-only Go builds do not require liftrs_cpp.

The shared API is `ScalingOnlinePlan.WithCUDA(CUDAOptions)`, built with
`liftrs_cuda` and cgo. Prefer that API to these lower-level trusted-metadata
primitives. It accepts the same verified P/spectrum/code specification as CPU
encoding, supports packed arithmetic s2..16, and returns the same canonical
uint32 codeword. This is standalone mathematical encoding, not masking,
application/cryptographic integration or production-security validation.

For the width-selected `ScalingCodeData.WithCUDA(CUDACodeOptions)` client API,
full resident s17 encoding passes76706 on4H200, with CPU-identical canonical and
packed output. See [API and measured boundaries](../../docs/gpu-encoding.md#full-s17-resident-gpu-validation).
The older API's s≤16 limits/memory modes remain unchanged.

## Build and deployment

On a CUDA machine, build a trusted shared library for its target architecture:

```sh
nvcc -std=c++17 -O3 -lineinfo -arch=native -shared -Xcompiler=-fPIC encoding/liftrs-cuda/matrix.cu -o /path/to/libliftrs-cuda.so
# CPU and CUDA are independently selected build features:
go build -tags liftrs_cuda ./...
go build -tags liftrs_cpp,liftrs_cuda ./...
```

Supply the verified library path explicitly. Dynamic loading keeps ordinary Go
and native CPU builds independent of CUDA. The CUDA driver/runtime and device
must support that compiled binary; an architecture-specific build is a deployment
cost, not a prerequisite for CPU clients. This first GPU implementation uses
NVIDIA CUDA; the shared code data/CPU path is not tied to CUDA. Keep existing
preprocessing/cache hashes when transferring data between machines/backends.

## State and ownership

Initialization copies public base-field tables, two matrix descriptions and
P/spectrum to the device. The high-level encoder does not retain host P/spectrum
slices. It owns three reusable full-domain arrays, uses a padded prefix domain
covering the full P*message product, and retains all five transforms, pointwise
products and canonical assembly on device until final download. Only the input
message and output word transfer per call; code uploads are separate reusable
setup. Device-owned scratch is repurposed for assembly parity/error flags after
transforms. No Go pointer is retained after a synchronous call.

Calls serialize; Close waits for active work and releases explicit state.
Canonical assembly validates a primitive generator before use, so scatter
positions are disjoint. One chunk computes a disjoint source interval and local
parity; a joined reduction writes position zero. Reject out-of-field inputs
before kernel access, detect escaped base-field results before host output copy,
clear every reused padding region and reset the error flag each call.

Explicit caps include arrays/tables/plans, exclude driver/context memory. The
array payload for s16 is about67.42 GiB:48 GiB workspace plus19.42 GiB code.
This is a model, not measured peak or minimum total device capacity; small plans,
tables and driver overhead require headroom. The completed s16 experiment
records explicit admission: the [full cached runner](../../experiments/cuda-s16-encoding/report.md)
uses a96 GiB cap and requires at least98 GiB free device memory. Smaller s uses
smaller arrays; neither s nor a particular database capacity is hardcoded.
Low-level legacy transform/product ABIs remain available. Old binaries missing
online symbols fail clearly for online construction while remaining usable for
historical primitives. Experiment import/build shims preserve old commands.

Field arithmetic and table indexing are **not constant-time**. Inputs/code
metadata are trusted within the academic prototype contract; checksums establish
identity rather than mathematical authenticity. No claim of production side-channel
security is made. CPU and GPU correctness/performance validation is recorded in
[the online experiment](../../experiments/cuda-encoding/report.md): builds, small
full outputs, s10 workflow and CUDA memcheck/leak checks pass. The
[full s16 run](../../experiments/cuda-s16-encoding/report.md) also matches CPU:
85.95/60.22 s encoding,7.19 s reusable setup,67.423 GiB owned device allocations
and39.024 GiB peak sampled host RSS. Transfers are included; load/packing/checks
are separate. Timing comparisons with earlier CPU runs are historical.

## Opt-in buffer-reuse experiment

`NewBoundedReuse`/`gm_create_reuse` provide an experimental online-only engine
with two work arrays; default constructors and the public shared `WithCUDA` keep
the validated three-array layout. Reuse requires2L<=N; Apply/Product are rejected.
Prefix operands share an arena, and final assembly uses dead transpose scratch
with separate parity storage. Small shapes outside this prefix bound fail clearly,
not through silent fallback. Old libraries without the reuse ABI remain usable
for their existing operations. See the [validation runner/report](../../experiments/cuda-buffer-reuse/report.md)
for test-only selection, resource limits and completed measurements: s16 uses
51.427 GiB owned device memory,23.7% less, with57.418/56.975 s encoding and matching
CPU hashes. Matched s10 shows no observed encoding slowdown; s16 timing comparisons
are historical across nodes. Public shared selection remains unchanged.

## Transform-only scratch study

`NewTransformBounded(..., directRows)` explicitly selects a component experiment:
false owns data+full transpose scratch; true operates rows in original layout
and owns data only, potentially trading coalescing/runtime for memory. Product
and SetOnline are rejected. The [runner](../../experiments/gpu-transform-memory/report.md)
defaults to `--layout fast`; testing the lower-memory mode requires `--layout direct`
or `--layout compare`. Validation now passes through2^25 values; buffers256→128 MiB
at that size, with2.1% forward/2.8% inverse slowdown (larger tested cases roughly
2–8%). Per policy, fast stays default when it fits; direct remains capacity-driven
or explicitly selected. Public online defaults are unchanged; safe canonical
output assembly remains a separate memory gate, so this is not fulls16 encoding
memory/performance evidence.

## Experimental compact online output

`NewBoundedCompact` explicitly selects direct-row transforms and a single full
arena. After the final inverse it compacts base values through a bounded2 MiB
tile into one uint16 half, then writes canonical output into the disjoint other
half. It downloads half as many bytes and expands backwards into the existing
owning host uint32 result. Range checking precedes narrowing. Requires s<=16 and
2L<=N; it may run slower from direct access, compaction and host conversion.
`CompactStats` exposes those costs for the most recent call, interpreted only
after successful EncodeOnline and with other encodes excluded. Older libraries
missing optional symbols fail clearly. Public WithCUDA/default constructors are
unchanged. The [explicit CLI experiment](../../experiments/gpu-output-memory/report.md)
defaults resident; `--memory-mode compact` is required when trying this mode.
Validation passes two full s16 calls at35.429 GiB owned device memory and
101.5/93.3 s encoding, versus prior resident-reuse51.427 GiB and57.4/57.0 s
(historical timing comparison). Matched s10 compact is9.6–10.7% slower. Host RAM
remains39.03 GiB. It stays explicit and optional; s17 is unsupported.


## Experimental fast-layout streamed code

`NewBoundedStreamed` retains the two-work-array fast-row layout but no device
P/spectrum arrays. Add prefix/full plans and call `SetOnline` as usual; this
constructor validates code and installs metadata without retaining host pointers.
For each call, use `EncodeOnlineStreamed(message, word, p, spectrum, tileElements)`
with the same verified immutable host code and a tile of1..min(N,2^26) elements.
The method borrows code until synchronous return and rejects output/code overlap.
Ordinary `EncodeOnline` rejects this engine because code must be supplied per call.
Missing optional library symbols fail explicitly. Close and owning host outputs
retain their ordinary lifetime rules; no automatic mode switch is added.

P uploads directly to prefix data; spectrum tiles borrow dead transpose scratch
between full forward/inverse. Copy/kernel joins precede tile overwrite and scratch
reuse. `StreamStats()` reports code-copy seconds, bytes, spectrum chunks and tile
bytes after a successful encode, excluding other encodes while reading it.
Code-copy time is already included in H2D/native totals. The tile needs no extra
GPU allocation. The [explicit experiment](../../experiments/gpu-streamed-constants/report.md)
uses `--memory-mode streamed` (default resident) and now measures32.005 GiB at s16,
with19.422 GiB code upload per encoding and unchanged resident host backing.
Validation passes:63.49/58.85 s full s16 encodings with retained CPU hashes,
about2.24 s code upload per call, and39.03 GiB host RSS. Matched s14 is5.6–6.7%
slower than resident; full s16 timing comparisons are historical. Memchecks report
0 errors/leaks. Public WithCUDA/CPU defaults remain unchanged; s17 is unsupported.


## Explicit packed output sink

`EncodePackedTo(message, writer, bufferBytes)` handles resident code;
`EncodePackedStreamedTo(message, p, spectrum, writer, bufferBytes, codeTileElements)`
borrows immutable streamed code. Both keep the engine lock through writes, so the
writer must not reenter it. Buffer1 byte..64 MiB bounds encoder staging only. Optional
ABI symbols fail clearly on older libraries. Fast resident/reuse layouts pack
s-bit canonical output directly into dead scratch; compact/direct-row mode rejects
this sink. Neighboring bit fields use atomic OR after zero fill, with range
checking before writes and a joined parity reduction. No full canonical array is
assembled on host or device; coefficient/transform arrays remain counted.

The packed read state is sequential and cleared after completion/error. Native
code retains no host pointer. Writer failures may leave a partial destination;
caller handles publication/Sync. PackedStats SHA256 is valid as the full emitted
result only on success. Write/hash timing is separate, download is included in
native transfer/total timing. GPU workspace is unchanged. Validated s16 packed
pipelines take65.5–66.2 s including writing/hash (23.01 GiB encoding RSS; separate
verifier31.01 GiB). Matched s14 file pipelines are27–29% shorter in two fixed-order
samples, including CPU packing in the owning reference. See the
[measured boundaries and cache costs](../../experiments/gpu-packed-output/report.md).
Owning/default constructors and s<=16 arithmetic bounds stay unchanged.

## Explicit host-backed transform component

`NewHostBacked(..., maxPoints, deviceBytes, tileElements)` and
`ApplyBacked(hostData, inverse)` keep the mutable uint32 domain in caller RAM,
with two device tiles and at most one host staging tile. AddPlan requires a tile
large enough for a full row and column. All arithmetic runs on GPU; CPU gathers
columns. Transfers repeat at each Taylor correction and row/column batch.
Resident transforms remain the default. No host-backed online encoder exists yet.

```go
engine, err := liftrscuda.NewHostBacked(library, s, polynomial, delta,
    logs, powers, maxPoints, deviceCap, tileElements)
if err != nil { return err }
defer engine.Close()
if err := engine.AddPlan(matrixWords); err != nil { return err }
stages, err := engine.ApplyBacked(hostData, false)
if err != nil { return err } // hostData may be partially modified on GPU failure.
_ = stages // Timing/transfer indices are documented in gpu_api.h.
```

Only s2..16 arithmetic; maxPoints<=2^32 is a format bound. Tile4..2^26 elements,
explicit allocation cap includes plans/tables but excludes driver context. Host
array4N bytes remains required, plus at most4T staging; GPU arrays8min(N,T).
No host pointer survives a call. Calls/Close serialize. Product and ordinary
Apply reject this engine. New ABI symbols are optional for older libraries.
The initial [component experiment](../../experiments/gpu-host-backed/report.md)
passed correctness, but N2^22/T65536 is60.5x slower than resident Apply despite
32.76→1.26MiB device savings. Per-stage kernels now parallelize work within
tiles at unchanged workspace/transfer bounds;
[their GPU comparison](../../experiments/gpu-backed-parallel/report.md) is pending.
Repeated transfers and extra launches can still make it much slower. Do not select this path
when the faster validated resident path fits without an explicit CLI choice.


`EncodeOnlineBacked(p,spectrum,message,arena,word,omega)` integrates five
host-backed transforms with bounded GPU products and orbit point generation.
Two disjoint host N buffers are required: one mutable workspace and one owning
canonical output. Native CPU scatters values and XORs coordinate-zero parity;
no N-sized orbit map is allocated. All borrowed pointers expire on return;
Go checks all mutable/immutable overlaps, native validates shape/fields and
primitive omega. Errors may leave workspace/output partial. The new online ABI
is optional: older transform libraries still load and reject this operation.
Stats[16] extends the ordinary10 online counters with bytes/staging/routing,
transform count and arena size (see gpu_api.h). The total excludes admission.
This is explicit and may be much slower: [validation and memory costs](../../experiments/gpu-host-encoding/report.md)
passes complete s10 correctness:1.61 s, device560400 bytes, versus native CPU
0.31–0.32 s. No full s16 runtime, host-backed packed sink or s17 support is claimed.

## Resident GPU server preprocessing

The [GPU preprocessing prototype](../../experiments/gpu-s17-preprocessing/report.md)
implements width-selected kernels and1/2/4/8 same-node peer shards through s17,
reusing the shared discovery/polynomial flow. Select `GPUDevices` explicitly in
`PreprocessingOptions`; `GPUBytes` caps each card. Build the server library from
both `matrix.cu` and `preparation.cu`. Common arithmetic/FFT/Taylor and sparse-plan
headers avoid separate s17 algorithms. Ordinary clients remain CUDA-free.
CUDA/peer validation is pending; source support is not a full s17 run or admission.
The old empty-device CUDA32 adapter remains a reference through s16. GPU server
execution is the active target; CPU preprocessing supplies correctness oracles.

## Width-selected resident client

The new experimental `ScalingCodeData.WithCUDA(CUDACodeOptions)` selects explicit
same-node devices and resident constants through s17. It reuses the preprocessing
executor's width-selected transforms/peer storage and the CPU cyclic schedule;
client views, transfers and canonical assembly are separate adapters. Build the
plugin with both `matrix.cu` and `preparation.cu`, and `-Xcompiler=-fPIC,-pthread`.
Read the [client API/ownership guide](../../docs/gpu-encoding.md) and
[bounded integration experiment](../../experiments/gpu-code-encoding/report.md).
Bounded runtime validation passes76426; no fulls17 encoding result is implied. Existing legacy
constructors/modes and CPU-only dependencies remain unchanged.

## Bounded server spectrum export prototype

`Preparation.SpectrumTo(g, n, writer, tileBytes)` shares the resident generator
spectrum's zero-padding/upload/forward transform and streams canonical extension
slots through one bounded host tile. The explicit tile cap is8 bytes..64 MiB,
rounded down to an8-byte boundary. Use n=2^(2s) for a full generator spectrum;
smaller admitted powers of two are diagnostic transforms. The writer runs under
the engine lock and must not reenter it. Errors leave partial output, which the
caller must not publish; no caller pointer survives return. Old preprocessing
plugins still load, but return an error if streaming symbols are unavailable.

This is a low-level server prototype, not an integrated preprocessing mode. It
removes the full host spectrum allocation but keeps resident device workspace;
bounded scalar/memcheck validation passes76704. The32 MiB in-memory hash-sink
component is measured; full-size transfer/disk latency remains unmeasured. The existing resident path/default
and s<=17 engine limit remain. See [tests, budget and lifetime model](../../experiments/preprocessing-memory/report.md).

## Experimental preprocessing components

`tiled_preparation.cuh` and `split_preparation.cuh` are diagnostic adapters
compiled with `preparation.cu` by the [bounded component driver](../../experiments/preprocessing-tiles/report.md).
They reuse field validation, allocation caps, plans and arithmetic recurrences.
The tiled adapter borrows a fresh resident executor exclusively; the caller owns
the full host array, with bounded per-card staging and device tiles. Split
products borrow immutable inputs and assemble characteristic-two overlaps by XOR.
These prototypes introduce no public ABI, automatic fallback or default change.
Bounded GPU validation76756 passes complete independent CPU/hash comparisons
and CUDA memcheck. The report gives measured allocation savings and substantial
latency penalties (about5.53 times forward-transform latency and5.60 times product
latency on four cards at2^22 points). Full-size costs/feasibility remain unknown.

## Experimental cross-node staging gate

The optional [CUDA/MPI probe](../../experiments/gpu-staged-transport/report.md)
reuses `transform.cuh` multiplication, canonical Go field metadata and independent
native CPU arithmetic to validate a GPU-producer/D2H/MPI/H2D/GPU-consumer pipeline.
Each rank uses one GPU and bounded pinned buffers; MPI sees host pointers only.
It introduces no backend/CLI default, public API, distributed transform/root
support or CUDA-aware-MPI requirement. Normal CPU-client builds stay independent.
Retry77281 passed on two HPC nodes with one H200 NVL and2CPU/4GiB requested
host RAM each. At32MiB input/rank, median complete pipeline is11.827ms versus
2.269ms matched host-only exchange. Full CPU/result/roundtrip checks and both
CUDA memchecks pass. Peak normal rank RSS421.016MiB; largest owned device
allocation33.500MiB/card. Actual root-polynomial transfer/merge is next;
GPU-direct, distributed preprocessing and fulls18 costs remain unmeasured.

The next [distributed-root component](../../experiments/distributed-root/report.md)
reuses this executor for partial roots and receiving-GPU polynomial merges.
Optional MPI transport is experiment-only (`liftrs_mpi` plus the existing CUDA/
native tags); bounded validation77285 passed on2H200/2HPC nodes with full
cross-rank/CPU coefficient equality and both CUDA memchecks. Largest synthetic
s17 subset262,144 exponents takes1.180s median pipeline; peak normal rank RSS
410.523MiB and ownedGPU15.241MiB/card. No ordinary client dependency or full
scalable distributed-preprocessing capability is added.

The bounded [rank-owned GPU preprocessing tree](../../experiments/ucx-cache-gpu-tree/report.md#review-of-78261)
**passed its full four-round crossover in job 78261**. All CPU/state/ownership/
transfer checks passed, with 16 clean CUDA memory-check processes. The validated
configuration explicitly selects UCX with `UCX_RCACHE_ENABLE=n`; earlier direct
failures under the default cache remain recorded, and no runtime default changes.

HPC: **2 H200s across 2 nodes, 4 logical ranks/CPU cores, 8 GiB requested host RAM**.
The largest partial synthetic s=17 fixture (262,144 exponents) took **1.153–1.247 s**
per-round median; normal process peak RSS was **410.836–412.703 MiB/rank**, owned
GPU arrays **15.241 MiB/rank** (contexts additional). Mode advantage reversed
between pairs, so no consistent staging/direct speed winner is established.
These are profiled, setup-excluded diagnostic timings, not full preprocessing.

Next: collective large-product/distributed FFT integration, followed by distributed
discovery and generator/checkpoint/publication composition. The coordinator still
holds a full source/reference and the final product still uses one executor.
Full s=18 preprocessing remains unrun; current full s=17 results and CPU-client
support are unchanged. [Original failed gate](../../experiments/root-merge-tree/report.md)
and [partial logging-failed retry](../../experiments/ucx-cache-gpu-tree/report.md#review-of-78249)
remain preserved in the evidence.

The internal [VectorStage adapter](vector_stage.cuh) borrows a fresh single-GPU
preparation executor exclusively, with global metadata/origin independent of
local capacity. Separate upload/apply/download operations retain a bounded
interleaved device tile across calls; no full host grid or public ABI is added.
[Bounded validation](../../experiments/gpu-vector-stage/report.md) independently passes48 normal /42 split-sanitized cases in78293, zero CUDA
errors/leaks. Raw controller failed a stderr-only summary check, now fixed;
component evidence verified without GPU rerun. It reuses the existing vector kernels and s≤17 admission.
Vector/transpose composition passed78302 and small Taylor-complete transforms
passed78307; full-size scaling and s18 support remain pending.

### Experimental distributed vector owner

`NewVectorPreparation(options, localWords)` creates a dedicated single-GPU
server stage owner; `options.MaxElements` fixes the global domain while
`localWords` caps one interleaved tile. It requires the optional `pg_vector_stage`
plugin symbol; older plugins remain usable for existing preparation APIs.
`Apply32`/`Apply64` transform complete columns or affine rows at global vector
origins, with synchronous transfers and no transpose/Taylor conversion. Close
the owner after use. CPU-only client builds retain no CUDA/MPI dependency.

Given trusted s17 `PreparationOptions` for a4096-word domain and device0:

```go
stages, err := liftrscuda.NewVectorPreparation(options, 192)
if err != nil { return err }
defer stages.Close()
// Three length64 rows, interleaved as coefficient*3+vector.
if err := stages.Apply64(tile, false, false, 10, 3); err != nil { return err }
```

The [bounded composition experiment](../../experiments/distributed-gpu-vectors/report.md)
joins these stages to the shared rank transpose. Validation78302 passed all small CPU/output/proof and CUDA checks. Taylor-complete composition is now implemented and awaits the bounded GPU gate
below. The host-shard control layout/extra transfers are explicit and
do not change resident defaults or establish fulls18 feasibility.

`TaylorDegrees(level)` returns sparse source displacements in canonical order.
`Taylor32`/`Taylor64` update a `TaylorTile` snapshot in the same capped storage;
the caller supplies target words followed by one equally sized source window per
term. Unused source prefixes and beyond-block suffixes may be zero-filled.
The current plugin uploads the full snapshot but downloads only the first
`Count` updated target words. The source suffix stays unchanged on the host;
no additional host/device buffer or ABI argument is needed. Ordinary vector
transforms still download their complete loaded tile. Transfer measurements must
count uploads and downloads separately; an older compatible plugin may return
the entire snapshot with the same output values.
Global scheduling/barriers remain the caller's responsibility, not implicit API
behavior. Given a populated snapshot and validated target extent:

```go
terms, err := stages.TaylorDegrees(level)
if err != nil { return err }
// snapshot has (len(terms)+1)*count canonical slots in returned term order.
_ = terms
window := liftrscuda.TaylorTile{Level: level, Quotient: true, Block: block, First: first, Count: count}
if err := stages.Taylor64(snapshot, window); err != nil { return err }
```

The [complete bounded FFT gate](../../experiments/distributed-gpu-fft/report.md)
reuses the extracted host-tiled source accessor/kernel. New Taylor symbols are
optional; missing symbols return errors without a CPU fallback. Local interface/
CPU checks pass; composed MPI/GPU/Taylor validation78307 passed. Existing s≤17
field admission, client independence and resident defaults remain unchanged.

`Pointwise32`/`Pointwise64` replace a left spectrum tile with its extension-field
product with a disjoint right tile, using the existing kernel; right is preserved.
The optional `pg_stage_pointwise` symbol is required for these calls. A second
bounded GPU tile is allocated lazily, included in the owned-memory cap; FFT-only
owners keep their prior allocation. These calls are not polynomial multiplication.

```go
if err := stages.Pointwise64(leftSpectrumTile, rightSpectrumTile); err != nil { return err }
```

The [distributed polynomial-product gate](../../experiments/distributed-gpu-product/report.md)
composes two forward FFTs, this local operation and an inverse. Small validation
78321 passed. Complete resident FFT78396 and products78399 also pass bounded
validation; fullsize runtime and s18 admission remain pending.

## Experimental resident rank storage

[`RankStorage`](rank_storage.go) owns three capped device arrays (slots0–2) and
one bounded transfer tile on a dedicated single-GPU executor. `Reset` selects
original/transposed global dimensions and row-major or interleaved physical
layout, clearing just that slot. `Transfer32/64` upload/read logical row-major
intervals of at most `tileWords`; `Local` copies the owned intersection, and
`Tile32/64` pack/scatter peer rectangles in the existing transpose wire order.
All moves preserve raw slot bits; arithmetic/field validation belongs to the
caller. A target remains incomplete until every shared scheduling call succeeds.
On failure reset/discard the target. Source and third slot remain intact.

Given trusted s17 options with a4096-word maximum, one GPU and an admitted cap:

```go
store, err := liftrscuda.NewRankStorage(options, 64, 64, rank, ranks, 127)
if err != nil { return err }
defer store.Close()
if err := store.Reset(0, 64, 64, false); err != nil { return err }
// Upload this rank's logical row band in <=127-word chunks.
if err := store.Transfer64(0, offset, inputChunk, true); err != nil { return err }
if err := store.Reset(1, 64, 64, true); err != nil { return err }
if err := store.Local(0, 1); err != nil { return err }
// The shared rank scheduler must still exchange/scatter all remote rectangles.
```

The optional rank-storage ABI leaves older plugin operations usable; this owner
requires all rank symbols and destroys the borrowing handle before its executor.
OwnedBytes includes all arrays/transport/tables, excluding CUDA context/driver.
No complete host matrix is retained by the adapter. Diagnostic tests separately
materialize small input/output/reference shards. [Validation and resource limits](../../experiments/distributed-gpu-storage/report.md).
Resident separable vectors pass78394; complete Taylor/FFT passed78396. Products passed78399.

Resident complete vectors now use `RankStorage.Vectors(slot, columns, inverse)`:
canonical balanced dimensions and an interleaved view are required. The selected
GPU slot is range-checked before writes, then the existing shared vector launcher
runs in place; the plan is retained lazily under the same cap. For example, after
transposing into an interleaved column slot, call `store.Vectors(1, true, false)`.
Host and resident adapters share separable stage order. No complete host shard is
staged for vector arithmetic. [Resident composition validation](../../experiments/distributed-resident-vectors/report.md)
passed78394; complete resident Taylor/FFT validation passed78396. Resident products passed78399.

Resident Taylor now uses the same ticket/wave and level/pass scheduler as the host
reference. `TaylorDegrees(level)` supplies metadata; `Taylor32/64(slot, snapshot,
capacity, tile)` borrows canonical target/source windows and commits only owned
targets to the GPU slot. For example: `store.Taylor64(0, snapshot, capacity, tile)`.
The physical view may be row-major or interleaved; logical coordinates retain
original ownership. Two bounded host buffers and one cap-accounted device window
replace full host shards. Local sources still round-trip through bounded host
windows. Native window arithmetic and FFT plans/order are shared with the existing
adapters; no second recurrence. [Complete resident FFT gate](../../experiments/distributed-resident-fft/report.md)
passed78396, including the old complete host-tile regression. No default/client
CUDA dependency or fulls18 support change.

`RankStorage.Pointwise(left, right)` now multiplies matching resident views in
place with the existing extension-field kernel (for example,
`store.Pointwise(0, 1)`). Slots must be distinct, with equal dimensions/layout;
both operands are range-checked before writes. Right and the third slot survive,
with no new full device array or host staging. Shared product plans/order compose
left/right forward FFTs, pointwise and inverse-left using one scratch slot.
[Bounded resident product validation](../../experiments/distributed-resident-product/report.md)
passed78399; fullsize throughput, pipeline integration and s18 admission remain
separate. No client/default change.

[Matched synthetic product sizes/tiles](../../experiments/resident-product-scaling/report.md)
now compare host/resident implementations on the same admitted HPC nodes, including
constructor, operand I/O and separately timed validation capture. Test defaults
remain127 words; the explicit experiment also uses4096-word transport andN16384.
No library default or fullsize support/performance claim changes.

The [matched comparison78432](../../experiments/resident-product-scaling/report.md)
passes; both paths use GPU arithmetic, and resident arrays remain slower at the
tested sizes. Optional `TaylorLocal32/64` now use owned GPU values directly,
with the same recurrence and remote snapshot layout. For example,
`store.TaylorLocal64(0, remoteSnapshot, capacity, tile)` leaves local snapshot
entries zero. Private slot validity is invalidated before raw writes; canonical
values are checked before local arithmetic when needed. No local host readback
or target copy is required. Remote transfer, barriers, buffers and existing
methods remain. [Local-access validation](../../experiments/resident-taylor-local/report.md)
passed78460, including full-extension FFT/product sanitizers and raw-write guards;
defaults and fullsize claims are unchanged.

[Local access78460](../../experiments/resident-taylor-local/report.md) is faster than
host-stored GPU products atN16384 in the matched synthetic benchmark, with the
same resident payload. [Larger structured products](../../experiments/resident-product-larger/report.md)
now use an exact streaming/prefix oracle and bounded proof files; arbitrary input
references are retained. These are explicit experiments, not a production default
swap or fulls18 support/performance claim.

[Larger products78469](../../experiments/resident-product-larger/report.md) passed
all22 arms: at262144 values, resident net1.554 s vs host-stored GPU4.911 s for
structured inputs, with4.612 MiB maximum owned GPU/card. The next
[root merge gate](../../experiments/distributed-root-merge/report.md) injects
local GPU roots and a native/scalar oracle into the shared product driver;
no second FFT/transport/field implementation is introduced. Root leading
coefficients need not be1; normalization fixes the constant coefficient.
The bounded gate replicates support/native reference and exchanges local
polynomials before using owned coefficient shards. This is not a fullsize
ownership plan, Newton integration or an ordinary-build CUDA dependency.

[Root merge78508](../../experiments/distributed-root-merge/report.md) passed all
five arms, including small CUDA memcheck/leak checks, through65532 synthetic
roots; largest final distributed product net0.603 s. The next
[operand routing comparison](../../experiments/distributed-root-routing/report.md)
uses one transport-independent owner/interval/tile scheduler; CUDA-free CPU/race
tests cover uneven and empty partitions across1/2/3/5ranks. A small MPI adapter
reuses existing descriptors/codec/payload proofs. Explicit `peer|routed` input
selection keeps the old reference; no production default changes. Per-shard memory
admission counts each of two output arrays, with additional source/runtime costs.
Diagnostic global support/native references still remain in the bounded gate.

The [integrated genuine pilot](../../experiments/distributed-preprocessing-pilot/report.md)
joins the existing discovery/root algorithms with one reusable sharded GPU
executor for Newton products, identity verification and spectrum generation.
Host and distributed inverses share prefix doubling; sparse sharded squaring
reuses base-field multiplication/operand transport, adding no FFT. CPU/native
checks pass; GPU validation is pending. Coordinator discovery/publication and
in-allocation prefix reload remain explicitly bounded pilot behavior. No public
API/default or ordinary-build CUDA/MPI dependency changes.

[Integrated preprocessing78898](../../experiments/distributed-preprocessing-pilot/report.md)
passed genuine s4/s6 and the smallest CUDA sanitizer, including every prefix and
canonical code bytes. The [partitioned discovery pilot](../../experiments/distributed-discovery-pilot/report.md)
now uses local monomial enumeration, grid and union bits, and direct closed-orbit
ownership. Sampling width/order/masks are shared with ordinary discovery; the
native entropy-stream digest and final canonical hashes must match. GPU validation
of this new mode is pending. Coordinator diagnostic archive/publication and
fullsize/s18 admission remain separate. No ordinary CPU-client dependency change.

`RankStorage.BaseVectors(slot)` exposes one forward Fq tensor-vector stage through
axis2 of the existing rank-vector ABI; axes0/1 retain their existing meaning.
It reuses the existing kernel/base metadata, requires a full q-by-q global shape,
an interleaved slot and base-field values, and rejects invalid input before
mutation. It uses no affine row origin. Complete distributed discovery composes
two rank transposes/tensor stages and the existing extension interpolation.
For an already admitted, interleaved slot (loaded through bounded logical I/O):

```go
if err := storage.BaseVectors(0); err != nil {
    return err
}
```

This call transforms the owned complete vectors, not the complete two-axis grid.
Old preprocessing libraries reject the explicit new axis; no fallback is chosen.

[Partitioned discovery78909](../../experiments/distributed-discovery-pilot/report.md)
passed the complete genuine pipeline and small CUDA sanitizer. The next
[restart/publication gate](../../experiments/distributed-restart-pilot/report.md)
adds bounded trusted-manifest loading and canonical ordered32/64-bit publication,
reusing one typed MPI codec/proof adapter. Explicit stream mode avoids coordinator
publication arrays; prefix resume skips discovery/roots in a fresh MPI process.
Both are implemented but not yet integrated-validated. Defaults remain unchanged;
this does not establish s18 support, elastic restart or node-failure recovery.


## Explicit bounded parallel vector stages

The existing `VectorPreparation` owner offers `ApplyParallel32/64` alongside
`Apply32/64`. Both use coefficient-major tiles and the same global affine
origins. The parallel methods distribute butterfly pairs within vectors and
explicitly allocate one extra capacity-sized device tile; at64 MiB capacity,
payload rises64→128 MiB plus field tables/plans. Context/driver memory is extra.
No full host/domain array is introduced and no CPU fallback is selected.
The existing single-tile methods remain unchanged.

```go
stage, err := liftrscuda.NewVectorPreparation(options, localWords)
if err != nil { /* report explicit admission/plugin failure */ }
defer stage.Close()
// data contains count vectors in coefficient*count+vector order.
err = stage.ApplyParallel64(data, false, false, firstGlobalRow, count)
```

Global domain/options and validated code/field parameters remain independent of
local capacity. The optional `pg_vector_stage_parallel` plugin symbol is required
only when these methods are selected; old plugins continue serving existing
operations. Failure returns an error, not another execution strategy. Kernels
share the legacy host-backed parallel formulas through `parallel_vectors.cuh`,
including eight-byte affine coordinates at s17/s18. This is a bounded component,
not full streaming encoding. [Runtime/memory comparison and validation scope](../../experiments/streaming-batch-gpu/report.md)
**passed90693** for14 normal/14 small sanitized cases, including wide high
origins and full CPU-oracle output checks. Sparse-input component timings are
not dense/full-client or laptop performance; the separate dense file-fed comparison
remains pending. Existing defaults stay unchanged.


## Local streaming client API

[PlanStreamingClient / EncodeStreamingClient](../../docs/streaming-client.md) use
one shared file schedule with explicit CPU/CUDA factories. Fresh streaming CUDA
requires `liftrs_cpp,liftrs_cuda` plus cgo because local fused stages/tags use CPU;
other CUDA APIs retain their existing independent build behavior. Both bounded
GPU owners share an admitted aggregate cap, with sparse metadata checked against
CPU and all setup/transfers accounted for. Completed-output recovery initializes
neither backend and is available in ordinary builds. The [public API integration91327](../../experiments/streaming-client-api/report.md#verified-result91327)
passed genuine CPU/CUDA and separately built ordinary recovery; full-size s16–18 streaming client encoding remains unrun.


## Complete bounded Taylor blocks

`VectorPreparation.TaylorBlocks32/64(data,first,end,inverse)` explicitly converts
complete row-major blocks at levels[first,end),using the existing resident Taylor
kernel. Nonempty length must be a multiple of2^(split+end),within the owner's
capacity; first<end≤dimension−split. Block coefficients are origin independent.
Calls upload/download the full buffer,serialize,validate before host mutation and
retain no Go pointer. Runtime errors can leave private state partial; this is not
a complete FFT or encoding. No additional device tile is allocated.

The optional`pg_taylor_blocks` symbol preserves older plugin support for other
operations; missing support returns an error rather than falling back. CPU blocks
remain the client default. [Prototype resource,transfer and validation plan](../../experiments/streaming-gpu-blocks/report.md),
[CPU oracle/global-metadata/memcheck tests](../liftrs-shared/streaming_gpu_blocks_test.go).
Example after deriving trusted options and admitting both host/device buffers:

```go
// stage is an admitted *VectorPreparation; tile holds complete aligned blocks.
err := stage.TaylorBlocks64(tile, 0, 3, false)
```

The candidate adds a full upload/download compared with CPU blocks.
[94797 passed](../../experiments/streaming-gpu-blocks/report.md#verified-result94797)
CPU parity,global36 metadata,memcheck and complete bounded transform comparisons.
[Explicit client GPUBlocks integration](../../experiments/streaming-client-blocks/report.md)
retains CPU blocks by default;full-size benefit remains unmeasured.
Ordinary Go builds retain no CUDA requirement.


### Optional compact Taylor snapshots

`VectorPreparation.TaylorUnion32/64` accepts `Count` target words followed by the
sorted merged union of active source intervals instead of one padded window per
term. Use the same `TaylorTile` coordinates as `Taylor32/64`. The plugin derives
and validates the map from immutable degrees before upload; only the targets are
downloaded. Source words remain unchanged and no host pointer survives the call.
The existing bounded device tile is reused, with at most1 KiB additional kernel
argument metadata and no new persistent device allocation. Sparse coefficients
and the update recurrence remain shared with packed/resident windows.

This optional `pg_taylor_union` symbol is checked only when the explicit operation
is requested. Older plugins retain packed behavior and report an unsupported-ABI
error for union; no silent layout fallback occurs. CUDA remains optional for
ordinary client builds. Example after assembling a compact snapshot:

```go
err := vectors.TaylorUnion64(snapshot, liftrscuda.TaylorTile{
    Level: level, Quotient: quotient, Block: block, First: first, Count: count,
})
```

Less source copying/upload competes with map construction and kernel indexing;
benefit is unmeasured pending the [CPU/GPU window comparison](../../experiments/streaming-taylor-union/report.md).
No private-disk/output reduction, asynchronous overlap, complete encoding speedup
or default promotion is implied; explicit client integration is described below.


The shared streaming client now exposes these operations through explicit
`Prefix.TaylorSnapshot` / `Full.TaylorSnapshot` options and `-taylor-snapshot`;
[usage and retained defaults](../../docs/streaming-client.md#explicit-taylor-snapshot-selection).
Window checks passed96918 and [coupled file-I/O/cache validation96922](../../experiments/streaming-union-client/report.md#verified-result96922)
also passed both backends. No new complete encoding/runtime or memory-saving claim.
