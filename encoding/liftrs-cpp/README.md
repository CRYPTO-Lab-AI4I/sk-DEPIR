# Lift-RS kernels in C++

Portable C++17 fixed-constant multiplication and additive-transform kernels for
comparison with [Go transforms](../liftrs-go/README.md). The optional binding
integrates them with the [shared encoder](../liftrs-shared/README.md). It does not
implement cryptographic or application encoding. `transform.hpp` preserves field
and tower coordinates, four-bit tables and recursion. No vendor instructions,
GPU stack or third-party runtime is required.

[bench.cpp](bench.cpp) reads trusted versioned experiment fixtures and measures
batched products or complete transforms. I/O, allocations and inverse validation
are outside timed calls. The [language comparison](../../experiments/kernel-languages/report.md)
records build flags, shared inputs, correctness checks, CPU-profile availability
and measurements. The binary fixture format is internal to that experiment;
large fixtures and matching binaries remain in the ignored local cache.

## Current module structure

Read the [CPU implementation guide](../../docs/cpu-encoding.md) for the complete
encoding sequence, module map and memory/ownership invariants. Arithmetic and
transforms are shared across32/64-bit values. One native cyclic schedule in `cyclic_schedule.hpp` now
serves resident, wide and disk adapters, including compact/streamed/packed modes.
Output representations and storage access remain small separate modules; C ABI
fragments are included once, preserving standalone compiler commands. Go bindings
are split into plan.go, matrix.go, online.go and disk.go, with common plan locking.
[Refactor correctness validation](../../experiments/cpu-encoding-modules/report.md)
and the [matched larger CPU comparison](../../experiments/cpu-encoding-regression/report.md)
pass. The experimental resident GPU adapter reuses `cyclic_schedule.hpp`; extracting
that order does not introduce CUDA into CPU builds. Its bounded GPU runtime checks
[pass76426](../../experiments/gpu-code-encoding/report.md).

Set `LIFTRS_CPU_PROGRESS=1` in a job to emit timestamped phase/work JSON to stderr.
It logs operation starts/completions/failures and periodic completed native blocks,
column batches and disk tiles/vectors. Logging is disabled in ordinary calls and
matched benchmarks; its enabled cost is not assumed free. This does not permit
agent monitoring after job submission. Historical sections below retain earlier
measurement boundaries; the guide describes current source responsibilities.

## Wide transform prototype

`FieldT`, `ProductT`, `TermT` and `TransformT` share scalar/fixed-product and
recursive execution across uint32_t/uint64_t. Existing names remain32-bit aliases;
`Field64`/`Transform64` are trusted-fixture kernels for the s17 port. Wide values
are packed as a|(b<<s), with32-bit base components; degrees, offsets and table
entries use the selected word width. The [bounded validation experiment](../../experiments/s17-native/report.md)
compares independent Go evaluations, inverse round trips,32-bit agreement and
sanitizers. Job74295 passes120 optimized and120 sanitizer cases plus shared CPU
regressions. The original C ABI/Plan and full CPU encoder remain32-bit. Separate
experimental wide interfaces/matrix plans are described below. Persistent wide
code loading and a complete experimental schedule now exist; full s17 remains
unvalidated.

## Experimental wide plan API

With liftrs_cpp/cgo, NewWidePlan accepts an independent uint64 ordered basis;
ApplyAt evaluates/interpolates on its affine subspace. NewWideMatrix prepares
canonical-grid Taylor/column/row metadata for N=2^dimension points. Apply borrows
disjoint N-element uint64 data/scratch slices, with explicit worker count.
Neither API allocates a full domain at construction. Plans own metadata, retain
no Go pointers and support concurrent disjoint calls; Close waits and is idempotent.
OwnedBytes excludes caller buffers/allocator overhead and becomes zero after Close.
See the [runnable example](wide_example_test.go) and
[interface/parallel validation](../../experiments/s17-matrix/report.md), passed by
job74330 including matrix/range/lifetime/race/sanitizer and CPU regressions. These
separate handles support field arithmetic at s2–20; this does not
extend full-size preprocessing/encoding admission beyond s16. Native clocks
include canonical-input scans; full setup/dispatch/buffer costs remain separate.

## Optional Go integration

Build Go callers with `CGO_ENABLED=1`, `-tags liftrs_cpp` and a C++17 compiler
(`CXX=clang++` or `CXX=g++`). The compiler uses generic `-O3` code; there is no
architecture-specific flag. See the [runnable API example](../liftrs-shared/cpp_example_test.go).
`WithCPPTransforms` imports immutable code-only metadata once into a native plan.
Call `Close` to release it; concurrent encodings borrow distinct Go buffers, and
`Close` waits for them. No Go pointer or database buffer is retained by C++.

The [C ABI](c_api.h) performs one call per complete transform, borrowing a
pointer-free `[]uint32` array without interface copies. Go keeps cached generator
spectra, multiplication cutoffs, truncated Karatsuba, unequal blocking and
overlap-add unchanged. Preprocessing and cache loading remain in Go. This tests
the native FFT inside the actual encoder without replacing the remaining Go
arithmetic. The adapter remains explicit in the API; standard Make commands now select it
by default. Go execution remains selectable.

[The full integration comparison](../../experiments/native-encoding/report.md)
reports initialization, native metadata bytes, whole-encoding time and profiles.
`CPPEncodeStats` counts transform calls, elements, native kernel time and the
Go-observed boundary interval. Their difference also includes locks, validation
and timing, so it is not a calibrated cgo-overhead benchmark. Native allocation
is absent from Go heap statistics; process RSS is measured separately.

## Separation and execution

This directory contains native execution and its Go/cgo ownership binding only.
Shared preprocessing, polynomial strategy, artifact loading, API and adapter live
in [liftrs-shared](../liftrs-shared/README.md). The C++ path imports that API and
calls `WithCPPTransforms`, then `Encode` and `Close`:

```sh
CGO_ENABLED=1 CXX=clang++ go test -tags liftrs_cpp \
  ./encoding/liftrs-shared ./encoding/liftrs-cpp
```

The [encoding overview](../README.md) contrasts this with the compiler-free Go
path. No RM code is used by these kernels; it is archived in `../rme_legacy/`.

The [scaling prototypes](../../experiments/scaling-prototypes/report.md) exercise
the original native executor with minimal online state and a reusable shared-code
workspace. That historical checkpoint used unchanged C++ kernels. Sparse
preparation remains Go. Its scalar disk-backed matrix/Taylor probe is a separate
correctness reference for the newer in-memory native matrix path below.


Standard root commands `make test` and `make encode` enable native support;
`make encode` also selects C++ execution. `BACKEND=go` selects the reference path.
No caller API or preprocessing default has changed; enabling the build tag alone
still does not replace explicit adapter construction in arbitrary Go callers.

## Experimental parallel matrix execution

`Plan.ApplyAt` accepts an ordered basis and a packed affine field offset using
internal descriptor version 2. Version 1 canonical plans remain compatible.
`ApplyMatrix` combines sparse h-adic Taylor conversion, arbitrary image-basis
column transforms, affine row transforms and 64×64 blocked transposes. Workers
are explicit; buffers are borrowed for one call, and scratch must be disjoint.
`ApplyMatrixWithStats` reports elapsed native stages, including thread scheduling.
Code-only Taylor multiplication maps are built once in explicit plan preparation.
The binding compiles/links with `-pthread` for portable standard-library threads.
This is an in-memory backend, with an extra N-element transpose buffer, not a
bounded-disk implementation. See the [integration experiment](../../experiments/parallel-encoding/report.md).

Domain counts now use uint64 while values, offsets and coefficient arrays remain
uint32. Descriptions select a count width: canonical/ordered versions 1/2 retain
their existing bytes for smaller domains; versions 3/4 add a high count word for
the s=16 extension domain of 2^32 positions. Small-buffer tests cover high-bit
values, affine Horner/inverse checks and 32-level matrix metadata. They do not
establish full s16 discovery, preparation or encoding; see
[count-width validation](../../experiments/count-width-validation/report.md).


The [s=14 first-use experiment](../../experiments/parallel-s14/report.md) extends
the native width guard through s=14 after independent scalar/table, affine Horner
and inverse checks on small buffers. Sparse discovery and paired/root-only
preparation remain Go orchestration, using the native matrix executor for FFTs.
The experiment's code-only executor prepares all needed convolution lengths once
and reuses one transpose buffer; default public discovery remains bounded to s≤13.

## Complete native online encoding

The opt-in `ScalingOnlinePlan.WithCPPMatrix(workers)` encoder now performs all
database-dependent mathematical encoding in C++: buffer preparation, the five
matrix transforms, pointwise products, and canonical output assembly. Reusable
code discovery/preprocessing and artifact loading remain Go. The earlier
`WithCPPTransforms` adapter still replaces transforms only.

Use the [runnable example](../liftrs-shared/scaling_matrix_cpp_example_test.go):
prepare or load a verified `ScalingOnlinePlan`, call `WithCPPMatrix`, allocate one
`NewWorkspace` per concurrent caller, then call `Encode` and finally `Close`.
`EncodeWithStats` adds elapsed counters for transforms, buffer preparation,
products and assembly. `EncodeHybridWithStats` retains the previous Go scalar/
assembly path for comparisons. This does not change default library APIs or
standard command selection of the original transform adapter.

One C ABI call borrows the message, immutable P/spectrum arrays, reusable
workspace and newly allocated canonical output. No large constants are copied
into native storage, and no Go pointer is retained after return. Mutable arrays
must be disjoint (the workspace arena deliberately aliases successive phases).
The same Taylor maps, fixed-constant tables, blocked transposes and explicit
worker scheduling remain in use. Pointwise products and output scatter use
independent chunks; primitive-generator validation ensures disjoint output
positions. Assembly uses a small fixed-omega lookup map and reduces chunk parity.

Run the profiled [native-online experiment](../../experiments/native-online/report.md)
for the cached large-instance comparison. The path is in-memory and mathematical
only: no masks, application partitioning or external-memory backend is implied.

## Timing diagnostics

`ReadClocks()` returns nanosecond readings of the exact C++ steady clock used
by stage counters, system wall time, POSIX monotonic time and all-thread process
CPU time. Compare differences within each clock domain; absolute origins differ.
The readings are sequential and introduce small skew. The
[timing harness](../../experiments/encoding-timing/main.go) brackets whole Go/native
encoding calls with this API so native stages can be checked against a total
from the same clock, while Go/getrusage readings provide independent diagnostics.
This observation API does not change encoding or retained preprocessing.


The [s=15 admission experiment](../../experiments/parallel-s15/report.md) extends
the native importer through s=15 (30-bit extension elements) after small-buffer
Horner/inverse tests. The completed first-use and fresh cached runs establish standalone s=15
execution: about 6.5 minutes per encoding and 18.46 GiB cached peak RSS. Ordinary public Go discovery limits are unchanged.


## Within-block Taylor scheduling

The [CPU Taylor experiment](../../experiments/cpu-taylor/report.md) adds parallel
coefficient gathers when large Taylor stages expose fewer blocks than workers.
The existing recurrence remains the one-worker/small/coarse-parallel reference.
A join separates quotient correction and remainder calculation (inverse reverses
passes); linearized lower-degree bounds make source ranges stable and each
coefficient has one writer. It adds no field-value buffer or ABI requirement.
Correctness suites, independent division/matrix tests and native address/undefined/
thread sanitizers pass. Matched s14 encoding improves from87.9 to61.0 s at32
workers (1.44x), with Taylor35.7 to8.8 s. The hybrid schedule is selected; the
threshold/chunk choices and larger-size behavior remain subject to measurement.
The subsequent [cached s16 encoding](../../experiments/cached-s16-encoding/report.md)
passes in20m52.5s at32 CPU workers with74.4 GiB sampled RSS and complete
systematic/sampled-curve/packed-readback checks. This is one measured full-size
run, not a matched s16 speedup or repeated-latency result.

## Complete-encoding output ownership

`EncodeOnline` permits exact scratch/output identity after the final inverse;
partial overlap and other writable aliases remain rejected. Shared
`ScalingCPPEncoder.EncodeWithStats` transfers that scratch buffer as the caller's
owning result and replaces it on subsequent workspace use. Old words survive
workspace reuse and encoder closure. `Bytes()` counts only currently owned arrays;
Go reference/hybrid output scheduling remains unchanged. The
[CPU memory experiment](../../experiments/cpu-buffer-reuse/report.md) tests retained
outputs, alias boundaries, native sanitizers, memory reduction and runtime.

CPU job73586 now validates this ownership transfer on two full s16 calls:
58.351 GiB peak sampled RSS versus74.370 GiB previously,21m21.3s/20m47.2s
encoding with exact retained CPU/GPU hashes. Small matched timing differences
have both signs; no general time equivalence or penalty is established. Full
results and retained-output/race/sanitizer evidence are linked above.


## Explicit compact CPU workspace

The experimental [bounded CPU output route](../../experiments/cpu-output-memory/report.md)
retains normal owning uint32 results while reducing scratch and assembly memory.
Use separate compact methods; ordinary encoding remains the validated fast path:

```go
cpu, err := plan.WithCPPMatrix(32)
if err != nil { return err }
defer cpu.Close()
workspace, err := cpu.NewCompactWorkspace()
if err != nil { return err } // Requires s<=16 and 2L<=N.
word, stats, err := cpu.EncodeCompactWithStats(message, workspace)
```

`stats` adds compaction/move and backwards expansion timings. Bounded column
batches include gather/scatter in column timing. The workspace detaches its arena
on success, preserving earlier words across calls/closure; `Bytes()` excludes that
caller-owned result. Next use allocates a replacement. Slower execution is possible;
when normal memory fits, this route requires an explicit CLI choice. The experiment
provides `--memory-mode fast|compact` (default fast); production CLI integration is
still planned. s16 principal memory is modeled at39.345 GiB with32 workers, versus
58.351 GiB measured for the fast path. Compact validation now passes:39.409 GiB sampled RAM,21m29.8s full s16 encoding
and retained CPU/GPU hash agreement. Matched s14 compact is3.9–6.1% slower; full
s16 timing comparison is historical. No s17 support, default switch or new
cryptographic claim follows.


## Explicit CPU file-backed constants

[CPU file streaming](../../experiments/cpu-streamed-constants/report.md) retains
fast transforms while loading verified constants into existing work buffers:

```go
fileCPU, err := liftrs.OpenScalingCPPFile(path, trustedSHA256, maxElements, 32)
if err != nil { return err }
defer fileCPU.Close()
word, stats, err := fileCPU.EncodeWithStats(message)
```

Build with liftrs_cpp,cgo, without CUDA. The opened LRSprobe1/2 source must come
from verified preprocessing and remain immutable until Close. Open checks the
whole expected SHA256, shape/field ranges and builds native metadata; byte identity
alone is not mathematical validation. Descriptor identity survives path replacement;
size/mtime checks detect common changes but not hostile concurrent writes. Encoding
rejects read/truncation errors before returning a public word. Prevent external
writes. Requires s<=16,2L<=N; ordinary resident/compact methods stay unchanged.

P initializes prefix data directly. Spectrum tiles borrow dead transpose scratch
between full forward/inverse, then scratch becomes detached owning output. Old
words survive reuse/Close. WorkspaceBytes excludes detached words and file cache;
first encoding lazily allocates two N arrays and later calls replace output scratch.
No resident code/saved H or extra read tile is allocated. FileStats separates
logical reads/range-check time, bytes and chunks; prefix read time overlaps buffer
time. Reads can hit kernel cache, so counts are not physical disk traffic.

Model35.422 GiB principal RAM at s16 versus58.267 GiB resident, but cached code can
add19.422 GiB and packed output cache more. The experiment uses explicit
`--memory-mode file` (default resident), records RSS/cache/cgroup observations and
never drops shared caches. Validation passes:20m49.6s full s16 encoding,35.484 GiB
sampled RSS and retained CPU/GPU hashes. Sampled RSS+tracked file pages reaches
61.820 GiB; charged batch-task cgroup peaks around47.92 GiB, a different accounting
view. This is not a total35 GiB cap. Matched cached s14 costs0.9–1.2% extra encoding
time. No automatic default switch, s17 capability, cryptographic/application or
TRL5 claim follows.


`EncodeOnlineFilePacked` selects an explicit fast file-streaming output variant.
It leaves canonical s-bit little-endian bytes in the initialized prefix of dead
N-word scratch. Two full transform arrays are still needed; no lower peak is
claimed. Atomic byte OR joins neighboring bit fields after zero fill and joined
parity supplies coordinate0. Byte stores preserve format across host endianness.
Ordinary owning/resident entry points stay unchanged. The shared
`ScalingCPPFileEncoder.EncodePackedTo` holds the lock through bounded writer/hash
calls and reuses scratch; metadata/immutable-file and borrowed-pointer contracts
are unchanged. [Validation/cost boundaries](../../experiments/cpu-packed-output/report.md)
remain pending. Source checksums establish identity, not mathematical validity.


`ApplyMatrixFile` is an explicit disk-backed transform component: two distinct
exclusive read/write little-endian files and two bounded RAM tiles replace full
RAM arrays. File cache remains extra; it is not a total RAM bound. Caller offsets,
lengths, field ranges and descriptor access are checked. Joined Taylor file
passes, blocked file transposes and contiguous vectors preserve the resident
arithmetic/global row origins. Private buffers, logical reads/writes/syscalls and
nested timings are reported. No descriptors retained or fsync/checkpoint guarantee;
errors leave partial files, so restore verified input before retrying.
[Progressive validation/trade-offs](../../experiments/cpu-disk-transform/report.md)
pass through2^22 values; full online s10 validation also passes below. s16 needs32GiB backing files and at
least64GiB reads+64GiB writes per transform before Taylor passes, so it is not
admitted under current storage budgets. Resident methods remain default.


`EncodeOnlineDisk` integrates five file-backed transforms with tiled products,
zeroing/code copies and canonical assembly into a caller-owned N-word result.
All code/data/scratch files must be distinct and valid for the call; pointers/
descriptors are borrowed only until return. Code P/spectrum byte offsets may be
unaligned (existing25/33-byte headers). Native total excludes admission;
I/O counters are logical and overlap some phase clocks. Four simultaneously
live RAM tiles and conservative128KiB I/O staging are counted, plus owning output,
input, metadata/runtime and OS cache. Errors leave private output/work files
partial, not committed checkpoints. [Complete validation and trade-offs](../../experiments/cpu-disk-encoding/report.md)
pass small/ASan and complete s10 correctness. Disk2.86/1.14 s first/reused versus
file-fast0.33/0.31 s on NFS; filesystem effects vary. Full s16 storage/run is not
admitted; faster resident/default paths remain unchanged.


## Experimental complete wide CPU schedule

`NewWideOnline` and the separate `liftrs_wide_online` C ABI execute the complete
cyclic schedule with uint64 transform arrays and uint32 base inputs/results.
The shared `ScalingCodeData.WithWideCPP` adapter borrows immutable P/spectrum
arrays at their stored width. See [ownership/accounting](../../docs/scaling-code-data.md#optional-native-encoding),
[example](../liftrs-shared/scaling_wide_cpp_example_test.go) and
[validation](../../experiments/s17-encoding/report.md) (bounded job74412 passed).

Scratch becomes the returned canonical word without another allocation,
retaining8N backing bytes for4N logical bytes. No typed uint64 access overlaps
assembly. Relaxed atomic character stores permit aliasing and avoid races when
two output words share an original uint64 memory location. They use GCC/Clang
[atomic builtins](https://gcc.gnu.org/onlinedocs/gcc/_005f_005fatomic-Builtins.html);
thread joins precede parity completion and return. This adds no full compaction
pass, transform or I/O; its assembly cost is unmeasured. Mutable buffers must be
disjoint from each other and code/input. The raw borrowed API requires scratch
ownership transfer before reuse; the shared adapter handles it automatically.
Existing32-bit CPU/GPU defaults and CUDA-free ordinary builds remain unchanged.

## Shared server preprocessing

The experimental [preprocessing guide](../../docs/preprocessing.md) describes
the shared discovery/root/reciprocal procedure, width-selected native executor,
explicit backend/budgets, ownership and trusted support/root artifacts. Source
implementation extends through s17; bounded validation is pending and no full
s17 cache or latency exists. The legacy CUDA adapter remains s≤16; the resident GPU server prototype now
extends source support through s17, with CUDA/peer validation pending. Ordinary client builds remain CUDA-free.

## Bounded CPU vector batches

`WideMatrix.ApplyVectors32/64` processes complete local row/column vectors in
`coefficient*count+vector` order, matching the optional CUDA vector stage.
The immutable matrix sets global metadata; `first` selects the global vector
origin without changing local buffer offsets. Columns use zero affine origin,
rows use `(first+vector)*length`, including coordinates above2^32 at s18.
This component is not a full FFT, encoder or disk implementation.

Caller-owned scratch requires `min(workers,count)*length` **uint64** words;
each active worker reuses one contiguous scratch vector for gather/transform/
scatter. No payload arrays are allocated internally or retained. This wide
scratch also applies to four-byte stored tiles and must be included in the
host-memory plan. Shapes/values/aliasing are checked before input mutation;
execution failures may leave data partial. Concurrent calls need disjoint data
and scratch, and Close waits for all active calls.

[Runnable example](vector_example_test.go), [independent polynomial/Horner tests](vector_test.go)
cover narrow/wide values, both axes, odd dimensions, real s18 row lengths/high
origins, inverse recovery and failed admission. CPU-only compilation needs no
CUDA/MPI. Returned native clocks include validation/layout/arithmetic; whole
workflow measurements must add setup, file I/O and caller allocations.
The next [matched file-fed comparison](../../experiments/streaming-file-tiles/report.md)
includes those data-movement costs; see verified90698/90702 results, with NFS/component limitations.


## Bounded complete Taylor blocks

`WideMatrix.ApplyTaylorBlocks32/64(data, workers, first, end, inverse)` converts
levels `[first,end)` in a bounded row-major buffer using the same recurrence
as full `Apply`. Forward visits levels from high to low; inverse reverses them.
For a matrix with split `s`, buffer length must be a nonzero multiple of
`2^(s+end)` and no larger than the global domain. Each complete aligned block
has the same Taylor coefficients, so global row origin is irrelevant here.
This differs from affine row evaluation, where the global origin is essential.

For example, `matrix.ApplyTaylorBlocks64(tile, 8, 0, 4, false)` combines four
local levels without persisting intermediate data. Eight-byte s18 storage needs
at least32 MiB for one such block (64 MiB in the two-block experiment). No native
payload scratch is allocated; the file adapter must separately budget serialization
and I/O buffers. The caller chooses admitted buffers; no full-domain allocation,
backend switch or runtime default is implicit. This is basis conversion, not a
complete FFT or encoder. Checks precede mutation; runtime failures can leave
private buffers partial. Calls borrow data and use the existing handle lock.

[Independent scalar polynomial-division tests](taylor_test.go) cover32/64-bit
slots, partial level intervals, serial/joined parallel passes, inverse recovery,
per-level/fused equivalence and admission before mutation. The [bounded experiment](../../experiments/streaming-taylor-blocks/report.md)
measures complete file/decode/arithmetic/encode/write/fsync cost rather than
claiming the reduction in passes equals the speedup.


`WideMatrix.TaylorDegrees(level)` and `ApplyTaylorWindow32/64` expose bounded
source-window updates for high levels whose whole blocks cannot fit. `TaylorWindow`
selects aligned global block, level, target-relative first/count and quotient or
remainder pass. The packed buffer contains Count target words followed by Count
source words per returned degree; inactive prefixes/suffixes are zero padded.
Only targets change; source slots and caller pointers are not retained. All shape,
field, width and worker checks precede mutation. No payload scratch is allocated.
The CPU helper reuses the full-array gather update, including constant-product
arithmetic; metadata and blocks remain independent of backend selection.

This layout matches CUDA's existing Taylor window API. For example, after
assembling a verified packed snapshot, `matrix.ApplyTaylorWindow64(snapshot, 4,
TaylorWindow{Level: level, Quotient: true, Block: block, First: first, Count: count})`
updates one quotient interval. The caller must enforce source independence and
joined quotient/remainder ordering; [shared file scheduling](../liftrs-shared/streaming_fft.go)
reuses the established pass/ticket scheduler instead of copying it. Native time
includes validation/arithmetic; whole file measurements include I/O and transfers.
[Tests](taylor_test.go) retain independent division, serial/joined equivalence,
failed admission before mutation and an aligned full-s18 block above2^32.


`WideMatrix.Pointwise32/64(left, right, workers)` replaces an admitted mutable
tile with its extension-field product with a read-only equal disjoint tile.
It reuses the established parallel product loop, has no payload scratch and
retains no pointers. Shape/alias/field/worker checks precede mutation; runtime
failures can leave left partial. For example, `matrix.Pointwise64(values,
spectrumTile, 4)` applies one spectrum tile; this is not polynomial convolution
without the forward/inverse transform schedule. [Independent scalar tests](pointwise_test.go)
cover narrow/wide extension values, unchanged right operand, malformed requests
and closed owners. CPU calls require no CUDA/MPI. File/setup/I/O belongs in whole
workflow clocks rather than the returned native interval.


## Bounded canonical tags

`NewCanonicalTagger(s, polynomial, omega)` retains only small field/constant-step
metadata and checks a primitive generator. On a64-bit host, `Tags32/64(input,
tags, first, workers)` maps a borrowed tile to `(position<<s)|value` records,
returning its XOR parity. Global `first` is a coefficient index; exclude coefficient
N-1, and combine tile parities into the coordinate-zero record. Tags64 retains
origins above2^32. Tags32 follows narrow s≤16 slot conventions. Input values must
fit the base field; output is uint64/disjoint/equal length, no payload scratch or
pointer retention. Validation precedes writes; execution failures can leave tags
partial. Close waits for active calls; never copy live handles or reuse buffers
concurrently. For example, `tagger.Tags64(coefficients, records, first, 4)` prepares
one tile for shared bounded canonical ordering, not a complete packed codeword.

The coordinate/range/parity loop is shared with existing resident scatter; old
wrappers keep their signature and behavior. [Independent scalar tests](canonical_test.go)
cover narrow/wide slots, high origins, parity, invalid generators/values/extents,
aliases and closed handles. Sorting/packing/source authenticity remains outside
this component, and ordinary Go builds do not need CUDA or this native package.


The [local streaming client](../../docs/streaming-client.md) reuses the bounded
wide matrix/vector/Taylor/product and canonical tag adapters. `CanonicalTagger.OwnedBytes`
reports metadata capacities (zero after close), alongside existing matrix ownership
queries; it excludes allocator/runtime/RSS and payload scratch. Client factories
check those reports against explicit metadata reserves before workspace creation.


### Bounded transpose binding

`Transpose32(source,destination,rows,columns,workers)` and `Transpose64` expose the
existing64x64 blocked transpose for disjoint,equally sized row-major slices.
Dimensions may be non-powers of two;positive exact extents,worker range1..64,
overflow and overlap are checked. Calls borrow pointer-free slices synchronously;
no Go pointer or additional principal array is retained. Worker thread stacks and
creation overhead remain runtime costs;native failures can partially write the
destination. Example: `Transpose64(input, output, 33, 65, 4)` with two2145-word
slices. [Focused tests](transpose_test.go),[streaming layout experiment](../../experiments/streaming-native-layout/report.md).
The streaming comparison is experimental;normal client selection remains unchanged.


The client may explicitly select the same binding with
`StreamingClientOptions.VectorLayout = "native"` or `pir-encode -vector-layout native`.
Both CPU/GPU client backends share the adapter;empty/scalar preserves the default.
[Complete small-client integration gate](../../experiments/streaming-client-layout/report.md)
passed94954 output/source binding and ordinary recovery on both backends;small complete
encoding showed no speedup. Scalar remains default;full-size benefit remains unmeasured.


### Five-byte field conversion

`DecodeField40(words, raw, bits)` / `EncodeField40(raw, words, bits)` synchronously
convert disjoint exact-sized buffers (`len(raw)==5*len(words)`),for33..40 meaningful
bits per uint64 slot. Little-endian bytes,padding/range/extent/alias checks precede
destination changes;successful C++ loops allocate no data array or thread and
retain no pointer. Example: `DecodeField40(values, packed, 34)` for s17 temporary
extension-field slots. This does not change arithmetic or the final17-bit database
layout. [Boundary/error/alias tests](field_codec_test.go),[profile-guided CPU/GPU
benchmark](../../experiments/streaming-native-field-codec/report.md). Selection is
currently private to the experiment;Go conversion remains the client default.

## Experimental scalar arithmetic option

LIFTRS_FIELD_SHORTCUTS=1 is an explicit C++ build option(default0) for zero/one
base-field shortcuts and fixed-delta operand ordering. It preserves canonical
field representation and adds no tables or buffers. The [paired CPU/GPU study](../../experiments/streaming-arithmetic/report.md)
records independent proofs,complete coefficient/setup costs and deployment flags.
Until measured it is a prototype,not a validated faster default. Both modes are
variable-time arithmetic;CUDA device code and ordinary CPU build dependencies
are unchanged. Select through CGO_CXXFLAGS when building an experiment;no runtime
client flag is claimed for this compiled comparison.

LIFTRS_PRODUCT_BITS=8 optionally builds wider native-owned constant tables;
default4 and imported Go nibble tables remain unchanged. The [wider-table study](../../experiments/streaming-product-tables/report.md)
measures setup/aggregate metadata alongside both CPU/GPU coefficient paths.
For34/36-bit values,each nontrivial table grows1152→10240 bytes while lookups
fall9→5. This explicit prototype build option is not a runtime flag or a selected
default;fewer lookups do not establish complete encoding speedup.

LIFTRS_FIELD_CLMUL=1 optionally enables x86 PCLMUL base products and polynomial
reduction through [binary_clmul.hpp](binary_clmul.hpp),prepared once per immutable
field by set_field. Runtime feature detection preserves portable fallback;direct
legacy fields without preparation or changed degree/polynomial signatures also
fall back. Default0 preserves portable arithmetic. Runtime policy metadata is now accounted
in every owner;the field/data representation remains unchanged. No global
instruction-set flag is needed. The [paired CPU/GPU study](../../experiments/streaming-field-clmul/report.md)
retains exhaustive/sampled/fallback proofs,metadata inventory and complete
coefficient/setup clocks. This is a prototype build option,not an enabled client
default or a new constant-time primitive;CUDA device kernels do not change.

The carryless prototype [passed96884](../../experiments/streaming-field-clmul/report.md#verified-result96884)
with8–17% lower CPU coefficient time and80 bytes extra metadata. Default0 remains;
[actual s17/s18 vector lengths/origins](../../experiments/streaming-vector-geometry/report.md)
are the next bounded check before adoption. GPU arithmetic was effectively
unchanged;the CPU gain is not a GPU or full-client speedup.

## Per-owner arithmetic

NewWideMatrixWithArithmetic and NewCanonicalTaggerWithArithmetic accept portable
or clmul in the ordinary native build. CPUArithmeticAvailable probes support
without owner/GPU allocation. Explicit clmul fails on unsupported hardware;
portable remains available. Policy is set on a private new owner before sharing,
so portable/fast plans can coexist. Legacy constructors retain build-policy
semantics. No global mutable arithmetic switch or runtime table-format change.
[Verified CPU/GPU integration evidence96891](../../experiments/streaming-runtime-arithmetic/report.md#verified-result96891).


### Explicit compact Taylor source snapshots

`ApplyTaylorUnion32/64` is an experimental alternative to `ApplyTaylorWindow32/64`:
pass `Count` target words followed by the sorted union of active source intervals
(touching intervals merge, inactive padding is omitted). The immutable owner
reconstructs the map from its sparse degrees and window coordinates before any
mutation. Only targets change; source words stay unchanged. No caller pointer or
payload scratch is retained. The API does not perform reads, a full FFT or encoding.
Native timing includes map/field validation and arithmetic; assembly and I/O must
be accounted separately. Existing packed APIs/defaults are unchanged.

The shared [source geometry](taylor_union.hpp) bounds transient map metadata to
1 KiB and reuses the established Taylor recurrence. This can avoid per-term source
expansion and validation but adds indexed lookup/map validation. Runtime benefit
is unmeasured pending the [paired CPU/GPU experiment](../../experiments/streaming-taylor-union/report.md).
Example after assembling the documented compact snapshot:

```go
elapsed, err := matrix.ApplyTaylorUnion64(snapshot, 4, liftrscpp.TaylorWindow{
    Level: level, Quotient: quotient, Block: block, First: first, Count: count,
})
```

The explicit client/CLI snapshot option below now exposes this operation.
Packed remains the default, reference and fitting alternative.


The shared streaming client now exposes these operations through explicit
`Prefix.TaylorSnapshot` / `Full.TaylorSnapshot` options and `-taylor-snapshot`;
[usage and retained defaults](../../docs/streaming-client.md#explicit-taylor-snapshot-selection).
Window checks passed96918 and [coupled file-I/O/cache validation96922](../../experiments/streaming-union-client/report.md#verified-result96922)
also passed both backends. No new complete encoding/runtime or memory-saving claim.


The existing `DecodeField40` / `EncodeField40` kernels are now selectable through
shared-client `FieldCodec` / CLI `-field-codec`, for five-byte private FFT words.
This adds no kernel, payload scratch or CUDA dependency. Go and decoder-only writer
fallback remain explicit. [API/usage and limits](../../docs/streaming-client.md#explicit-private-field-codec-selection),
[96926 component evidence](../../experiments/streaming-union-codec/report.md#verified-result96926),
[CPU/GPU integration gate](../../experiments/streaming-codec-client/report.md).
No universal complete-runtime/default promotion is claimed.
