# Shared Lift-RS encoding

This package (Go name `liftrs`) supplies the public API used by the Go, C++ and optional CUDA execution
paths: code specifications, field arithmetic, discovery, reusable preprocessing,
polynomial multiplication strategy and codeword assembly. The dense oracle and
reference tests also live here. `field/` holds common scalar arithmetic used by
preprocessing, orchestration and the Go transform backend; native kernels perform
identical field operations in C++.

Go-only transform execution is in [liftrs-go](../liftrs-go/README.md); native
transforms and their binding are in [liftrs-cpp](../liftrs-cpp/README.md). The
shared adapter chooses whole-buffer native calls explicitly. Code preparation uses shared Go orchestration with explicit native/CUDA
execution in the experimental server session. See the [overview and run commands](../README.md) and the examples below.
The import is `github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-shared`;
`encoding/liftrs-go` no longer contains the complete encoder API.

## Maintained workflows

Use `RunStreamingEncoding` for the public verified range-input/generic-upload
client with CPU/optional GPU backends. Source files are organized by phase and
backend;the[implementation map](../../docs/implementation.md) identifies ownership
and build boundaries. Config/profile models live in
[`tools/encoding_config`](../../tools/encoding_config/README.md),and bounded MPI
transport in[`encoding/liftrs-mpi`](../liftrs-mpi/README.md). Runtime code imports
no experiment packages. Same-node/distributed preprocessing commands wrap the
shared runtime without requiring a benchmark checkout.

The[current scaling reference](../../docs/encoding-status.md) records full s17
encoding and full s18 preprocessing;full s18 encoding remains pending. Slower
memory modes and useful resident/Go/reference alternatives retain explicit APIs.
No numerical/default change follows from relocating configuration/transport code.

## Historical implementation notes

The notes below retain API/milestone provenance. Parameter limits in an older
experiment describe that API/run,not a global limit for the newer streaming or
distributed entry points. Use the maintained workflow map and scaling reference
for current capabilities.

The private [wide packed scalar reference](orbit_arithmetic64.go) starts the
s17 port while retaining the existing tower and32-bit base values. Its
[bounded validation](../../experiments/s17-arithmetic/report.md) passes scalar/oracle
and legacy-ordering checks through s20. It does not extend
encoder, cache or native/CUDA support beyond s16.

The separate [ScalingCodeData APIs](../../docs/scaling-code-data.md) load/write
old code data without widening legacy values and add an explicit s17–20 spectrum
representation. LoadScalingCode requires trusted SHA-256 and count/byte caps;
VerifyScalingCode checks a stream without resident arrays. See the
[runnable example](scaling_code_example_test.go) and
[bounded validation](../../experiments/s17-code-data/report.md), passed as job74396
with legacy/header/slot checks and shared Go/CPU regressions.
This does not extend the shared encoder/cache-preprocessing admission beyond s16.

Experimental scaling preparation uses a private base-field lookup table for
public code coefficients (less than 768 KiB through s16), released before online
use. General field APIs remain table-free and artifact coordinates are unchanged.
The [arithmetic experiment](../../experiments/preparation-arithmetic/report.md)
records kernel and complete smaller-code checks; the later
[full s16 preparation](../../experiments/gpu-preparation/report.md) and
[GPU encoding](../../experiments/cuda-s16-encoding/report.md) checkpoints are separate.
The [subsequent CPU comparison](../../experiments/preparation-kernels/report.md)
also removes per-coefficient field dispatch inside private polynomial leaves,
with exact prefix checks and complete smaller-code regressions. It leaves the
general field path and global native-transform cutoff unchanged.


The Go reference implements code preprocessing and systematic encoding for
small curve-lifted Reed-Solomon codes with locality `q-1`. It takes field elements
directly; the application wrapper owns partitioning, padding, and bit conversion.
There is no permutation, masking, storage access, or secret state here. The
separate [cryptographic reference](../cryptoref/README.md) can consume its codewords.

```go
code, err := liftrs.Preprocess(liftrs.Spec{
    FieldDegree: 4, // GF(16), polynomial X^4 + X + 1
    Dimension:   2,
    CurveDegree: 2,
})
if err != nil {
    return err
}
message := make([]uint32, code.Dimension()) // exactly K field elements
// Fill message with integers in [0,16).
word, err := code.Encode(message)
if err != nil {
    return err
}
positions := code.SystematicPositions()
// word[positions[j]] == message[j]. A PIR query for message j targets positions[j].
```

Import `github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-shared`. The runnable
[example](example_test.go) demonstrates the complete preprocessing/encoding call
sequence.

## Monomial membership and rate estimation

`GoodMonomial(spec, exponents)` checks whether a reduced monomial belongs to the
code. It supports `s=2..20`, `m=2..3`, and `1<=t<q-1` without field arithmetic or
code preprocessing. The [example](example_test.go) tests a monomial in a target-size
code; this does not make that code available to `Preprocess`.

The [implementation](monomial.go) rewrites the paper's reachability condition using
binary carries. For each possible positive multiple `j*(q-1)`, track the interval
of reachable carries from initial carry `j` to final carry `j`. This uses
`O(s*m*t)` time, constant auxiliary space, and no heap allocations. The original
residue DP remains in reference preprocessing as an independent check.
[Tests](monomial_test.go) compare them exhaustively on small codes and on randomized
larger fixtures; the original tests additionally check membership against actual curves.

The [standalone estimator](../../cmd/pir-rate/README.md) samples uniform exponent
tuples. See the [experiment report](../../experiments/liftrs-rates/report.md) for
all 13 target rates, confidence intervals, and reproducibility details.

## Supported reference instances

| Field degree | Polynomial bitmask | Allowed evaluation dimensions |
|---|---|---|
| 2 | `0x7` (`X^2+X+1`) | 2, 3 |
| 3 | `0xb` (`X^3+X+1`) | 2 |
| 4 | `0x13` (`X^4+X+1`) | 2 |

Accept `1 <= t < q-1` and `N=q^m <= 256`. These small fields are test fixtures,
not members of the initial security catalogue. Larger inputs are rejected before
matrix allocation. The dense matrix has `K*N` uint32 entries, bounded by 256 KiB
of element storage, plus slice headers and temporary data. This backend provides
no evidence of resource feasibility at the target catalogue sizes.

Preprocessing classifies exponent tuples using the positive-residue reachability
criterion, evaluates the good monomials, and applies deterministic Gauss-Jordan
elimination. The first available pivot columns give the systematic positions.
Coordinates and exponents use `x_0 + q*x_1 + ...` order. Encoding multiplies the
message by this systematic matrix. See [the contract](../../docs/encoder-contract.md#small-reference-encoder)
and [paper, Section 4.2.1](../../paper.pdf#page=25) for the code definition and
membership criterion. This dense backend does not implement the paper's fast
encoder from Section 4.2.4.

The preprocessed `Code` can be reused concurrently. It copies exported position and
monomial slices; encoding neither changes the message nor shares output buffers.
A zero/uninitialized `Code`, incorrect message lengths, and out-of-field values
produce errors.

## Verification

From the repository root:

```sh
go test ./encoding/liftrs-shared
go test ./pir -run '^TestReferenceLiftedRSEncoderOnlineRecovery$'
go test -race ./encoding/liftrs-shared
```

[Reference tests](reference_test.go) check field arithmetic with an independent
polynomial oracle, monomial membership against all tiny curves, an explicit
GF(4) golden vector, every message and curve through every grid point for a tiny
code, all supported configurations on deterministic recovery fixtures, input
errors, artifact ownership, and concurrent reuse. Exhaustive tests include repeated
curve positions and codewords beyond the corresponding low-degree RM code.

The [online integration test](../../pir/liftrs_reference_test.go) uses the existing
client, permutation/masking helpers, and plain in-memory reads to retrieve every
systematic position of a genuine GF(16) lifted codeword. It does not qualify the
prototype cryptographic components for production. The existing file-based
`LiftedRS.Encode` still calls its clearly marked RM placeholder.

## Paper and cyclic encoders

The separate `OrbitBasis` API implements the paper's omega-power information set
and two equivalent encoding algorithms for `m=2`, `s=2..13`, `1<=t<q-1`, with
`N<=67,108,864`. This extends the comparison backend, not the dense `Preprocess` API
or the legacy file-based PIR encoder. Output remains unmasked canonical-grid
polynomial-basis field elements. See the [algorithm review](../../docs/encoding-algorithms.md)
and [initial table-backed comparison](../../experiments/encoder-comparison/report.md).
The [table-free checkpoint](../../experiments/tablefree-encoding/report.md) measures
the earlier implementation through s=9, including packed output and separate
preparation processes.
The [s=10 checkpoint](../../experiments/encoder-scaling/report.md) extends exact
encoding to N=1,048,576 and K=103556 for t=6, retaining JSON artifacts. The complete
artifact loader limit is 64 MiB because the paper solver occupies 35.74 MiB;
this input-size cap is separate from any publication or working-memory budget.
[Progressive cyclic measurements](../../experiments/cyclic-scaling/report.md) now
cover s=11,t=6 and s=12,t=6 with exact K=455434 and K=1965739. They reuse prepared
constants in memory; existing basis/complete JSON loader caps remain 2/64 MiB and
may reject larger serialized caches. No larger paper comparison is claimed.
The [s=13 cyclic benchmark](../../experiments/cyclic-s13/report.md) adds exact
K=11926435,N=67108864 at t=5, with three encodings and final-output systematic,
independent-curve and packed-readback checks. First use is 33.94 min, preparation
29.42 min and median encoding 185.15 s, with 5.34 GiB whole-case peak RSS.
It uses a two-hour case timeout and the same memory guard. That unprofiled run
did not measure large-cache JSON loading; the later profiling run below does.

### Reusable preprocessing and database encoding

See the [runnable example](orbit_example_test.go), which checks errors at each step:

```go
basis, err := liftrs.DiscoverOrbit(spec, liftrs.OrbitOptions{})
// Handle err, then prepare once (or load a published complete artifact).
encoder, err := basis.PrepareCyclicFFT() // alternatively PreparePaper / PrepareCyclic
artifact, err := encoder.MarshalBinary() // public, database-independent constants
// Handle errors and persist artifact with its generation provenance.

encoder, err = liftrs.LoadCyclicEncoder(artifact) // once per process/code
// Handle err, then reuse encoder for distinct databases of exactly K field elements.
word, err := encoder.Encode(message)
```

The three stages have different costs:

1. **Discovery:** exact good-monomial enumeration and random support discovery;
   complete only when the observed degree set has the exact dimension K.
2. **Preparation:** method-specific constants, independent of any database.
   The paper solver caches its product tree, reversed-divisor reciprocals and
   denominator inverses. Cyclic encoders cache P/G; the FFT variant also caches
   the fixed generator's spectrum. These constants are included in their artifacts.
3. **Encoding:** receives a database's K field elements. No discovery, product-tree
   construction, denominator inversion or fixed-generator transform occurs here.

Loading complete artifacts parses the constants and reconstructs field/transform
runtime tables, without rerunning discovery or polynomial preparation. Count that
load cost once per process/code. `OrbitBasis.MarshalBinary` is a smaller discovery
artifact; loading that alone still requires `PreparePaper` or `PrepareCyclic`.
All initialized encoders are immutable and can encode concurrently; each call
owns its message-dependent buffers and output.

Artifact version 1 fixes the documented field polynomials, tower and generator
selection; incompatible changes require a new version. Artifacts use JSON and contain
no database data, masking/permutation keys,
or randomness needed for PIR queries. They can be published on GitHub with their
exact code specifications and reproducible generation evidence. The experiment
includes [example public artifacts](../../experiments/encoder-comparison/artifacts/).
Load only independently verified artifacts: loaders check shapes, bounds and field
ranges, not mathematical provenance. Basis artifacts are limited to 2 MiB and
complete encoder artifacts to 64 MiB in this bounded backend.

### Algorithms, coordinates and limitations

For the paper path, set `beta_i=omega^i` for support exponents i. A product-tree
transposed-Vandermonde solve recovers the univariate coefficients; an additive FFT
evaluates the full extension field. The cyclic path computes `H=(P*M) mod X^K`
and `Y=G*H`, where `P*G=1+X^(N-1)`. Polynomial products now use a hybrid
[additive-FFT/Karatsuba backend](orbit_product.go); `PrepareCyclicFFT` additionally
caches the fixed generator spectrum for the large `G*H` product. Both paths may
use extension-field arithmetic internally, even for base-field coefficients.

The extension uses `u^2=u+delta`, with delta the first polynomial-basis element
of absolute trace one. The deterministic primitive generator is the first
primitive packed extension element at least q. `phi(a+b*u)=(a,b)`, so the packed
integer is also the canonical coordinate `a+q*b`. For message j, use
`basis.SystematicPosition(j)` to compute `phi(omega^(j+1))` without storing a
K-entry coordinate table. No discrete logarithm is required. Both algorithms
return the same word in canonical coordinate order, before permutation/masking.

The FFT uses general binary subspace polynomials and costs `O(N log² N)` field
operations, including monomial-basis conversion. The product backend uses
power-of-two subspaces sized for the full convolution, including when only a
prefix is returned. Outputs beyond the available field domain use overlap-add
chunks. Small products use Karatsuba, low products prune irrelevant recursive
branches, and very unequal operands are split into balanced blocks. FFT work
is `O(n log² n)` per padded local product; this is not a specialized truncated FFT
or the asymptotically best known multiplier. Immutable transform data are reused;
all database-dependent scratch is per call and excluded from public artifacts.
The [comparison](../../experiments/fast-polynomial/report.md) records thresholds,
correctness, allocation and whole-encoder effects. The backend remains in memory;
there is no external-storage, streaming or constant-time implementation in this
default path. The separate [GPU matrix experiment](../../experiments/gpu-matrix/report.md)
validates complete transforms, resident convolution and GPU-assisted s10
preprocessing under `liftrs_cuda`; it does not change ordinary constructors or
move the complete online encoder to GPU.
Its [resident product adapter](../../experiments/gpu-products/report.md) optionally
keeps both transforms, pointwise products and inverse on device for each local
convolution, returning only the required prefix. The existing overlap-add and
single-caller workspace contract remain in the shared layer. Default executors
keep the CPU path; the optional private hook accepts immutable inputs and checks
the returned prefix length. CUDA support remains experimental and bounded.
The accepted s<=13 range supports resource-limited experiments, not a guarantee
that every code or serialized cache fits RAM or loader limits. Completed catalogue
benchmarks cover the public cyclic path through s=13. The experimental
[s=14 first-use path](../../experiments/parallel-s14/report.md) additionally
validates exact K=50,976,325 and cached native encoding in about 91 s, with
separate preparation and fresh-process memory measurements. s≥16 and automatic
application-plan integration remain unverified.
Do not extrapolate the small comparison's speed or artifact sizes to those codes.

[Tests](orbit_test.go) check transforms against Horner evaluation, polynomial
operations against schoolbook multiplication, complete message bases against the
independent dense oracle, prepared-artifact reuse, malformed inputs and concurrency.
The oracle uses different systematic coordinates: compare codewords after matching
information-set values, not by reusing the same raw message across both conventions.

## Table-free field arithmetic

`NewBinaryField(s, polynomial)` validates an irreducible polynomial and provides
polynomial-basis XOR addition, multiplication/reduction, powers, inverses and
absolute trace for s=2..20. `BinaryPolynomial(s)` returns the fixed conventional
identifier, preserving existing prototype choices. `NewQuadraticField(base)`
constructs u²=u+delta using the first trace-one base element; a `QuadraticElement`
is the pair `A+B*u`, with two uint32 components even at s=20. See the
[runnable example](binary_field_example_test.go).

Arithmetic contains no log/exp table or cardinality-sized allocation. Its field
state is fixed-size; multiplication is portable shift/XOR reduction. Operand
addition/multiplication/power methods require canonical inputs; inverse validates
its operand and rejects zero. These methods are not constant-time cryptographic
primitives. The public arithmetic does not imply full validated encoder support at s=14..20.

The bounded orbit adapter still uses uint32-packed extension coefficients and
in-memory transforms, restricted to s<=13. It preserves version-1 artifact bytes,
polynomials and primitive-generator selection. Discovery now samples four bytes
per monomial coefficient for s=9, masking to 9 bits; a single byte would not yield
uniform coefficients. The [tests](binary_field_test.go) independently check all
supported field degrees, historical codeword hashes and sampled s=9 curve constraints.
The legacy `utils.GF2n` table-based backend and its field coverage are unchanged.


The bounded transforms additionally use small reusable
[fixed-constant tables](orbit_constant.go), capped at 256 KiB of row entries per
transform. These accelerate repeated level constants without changing the public
table-free field API, coordinate conventions or serialized artifacts. They are
rebuilt during discovery/loading and reused across encodings; changing offsets
still use general multiplication. Table indexing is not constant-time. See the
[portable multiplication experiment](../../experiments/field-multiplication/report.md).


### Retained local caches

`LoadCyclicEncoderWithLimit(data, maxBytes)` loads the same trusted version-1 JSON
with an explicit size cap for both the complete cache and its embedded basis.
The default loaders keep their 64 MiB complete / 2 MiB basis limits. Bound the
file read before calling this API (see the [runnable example](orbit_cache_example_test.go))
and budget decoded-memory use separately;
structural checks do not authenticate mathematical contents. Large local caches
are distinct from public artifact distribution. The
[s=13 profiling runner](../../experiments/encoder-profile-s13/report.md) retains
cache checksums/provenance under ignored `.cache/liftrs/` and can profile encoding
again with `--reuse-cache`, without repeating discovery/preparation.

The completed profile checkpoint retains a 432 MiB s=13 cache and reloads it in
4.83 s. Encoding from the reloaded cache takes 186.35 s under CPU sampling and
matches the complete unprofiled output. See the report for separate setup/reuse
runs, resource observations and raw CPU profiles.


## Parallel language comparison

This directory contains shared Go orchestration (package `liftrs`), used by both
backends. The full encoder import formerly named `encoding/liftrs-go` moved here.
Pure-Go transform execution is separate in `../liftrs-go/`. Parallel experimental
[C++ kernels](../liftrs-cpp/README.md) originally covered fixed products and additive
transforms; the opt-in matrix path now also provides complete native online
execution, described below. The historical
[comparison report](../../experiments/kernel-languages/report.md) records shared
fixtures, validation, language/compiler boundaries and measured stage gains.

## Optional C++ transforms

`CyclicEncoder.WithCPPTransforms` creates an experimental adapter for the same
codeword encoder. Build with `-tags liftrs_cpp`, cgo and a C++17 compiler; default
builds return `ErrCPPUnavailable` and retain the Go path. See the
[runnable example](cpp_example_test.go) and [ownership/build details](../liftrs-cpp/README.md).
Go preprocessing, cached generator spectra and all polynomial optimizations are
shared by both paths. `EncodeWithStats` exposes per-encoding boundary accounting;
`Close` releases native code metadata after active encodings finish.
The native plan importer accepts field degrees 2–16 (s=16 has small-buffer
validation only). The original orbit/artifact
API remains bounded to s≤13; the opt-in minimal-artifact matrix path below adds
validated s=14 execution.

## Scaling experiments (opt-in)

The [step-3 prototypes](../../experiments/scaling-prototypes/report.md) add
`PrepareCyclicScalingPrototype`, which uses sparse transform setup, root-only
Frobenius-paired multiplication and reciprocal-based G construction. It verifies
P·G and preserves the original information set and artifact format. Default
preparation remains unchanged. This is not a bounded-memory setup implementation;
roots/factors, division/products and discovery still need resource work.

`ScalingPlan` constructs minimal online P/spectrum state, omitting G/support.
`NewWorkspace` provides a reusable arena, aliasing prefix work with the final
convolution buffer; the final canonical output remains separately allocated.
Use a separate workspace per concurrent call. `ResidentBytes` and `Bytes` count
array payload, not RAM. The [example](scaling_example_test.go) shows the Go path.
The initial native prototype used an internal workspace; the opt-in public
matrix workspace is described below. No supported streaming backend exists.
High-rate cases
whose full prefix convolution exceeds the transform domain are rejected by this
prototype; the ordinary encoder retains overlap-add support.

The minimal binary loader and native matrix path are now exposed experimentally
below. Their file layout is not a public artifact format and requires an
independently trusted digest/code provenance. External bucket routing remains
test-only: it uses scalar disk calls and Go tile kernels and tests
exact decomposition, not high-throughput I/O or a full native external encoder.

## Experimental parallel matrix encoder

With `-tags liftrs_cpp`, a verified minimal `ScalingOnlinePlan` can prepare
`WithCPPMatrix(workers)`. Allocate one `encoder.NewWorkspace()` per concurrent
encoding and call `encoder.Encode(message, workspace)` (or `EncodeWithStats`).
The [runnable example](scaling_matrix_cpp_example_test.go) demonstrates this API.
Close the encoder after its calls finish. Code P/spectrum is shared immutably;
transpose scratch initially adds `4*N` bytes to the workspace. Complete native
encoding reuses it for final output and transfers the slice to the caller; the
workspace allocates fresh scratch on its next complete or hybrid call. Earlier
outputs remain valid, and `Bytes()` excludes transferred storage. Keeping old
outputs still costs their full size. The Go/hybrid paths retain separate outputs.
See [CPU memory validation](../../experiments/cpu-buffer-reuse/report.md) for the
completed memory/runtime comparison: s16 sampled RSS58.351 GiB, two complete
outputs match CPU/GPU hashes and retained-output/overlap/race/sanitizer checks
pass. Timing samples are mixed, not a general runtime-equivalence claim. This opt-in path
preserves the canonical codeword and information set. `Encode`/`EncodeWithStats`
now run buffer setup, five transforms, pointwise products and assembly in one
native call, without duplicating large preprocessing arrays. Preprocessing and
loading remain Go. `EncodeHybridWithStats` preserves the previous Go scalar/
assembly path for comparisons. The original `CyclicEncoder` and
`WithCPPTransforms` APIs/defaults are unchanged.

`LoadScalingOnline(reader, trustedSHA256, maxElements)` uses buffered blocks to
read the experimental minimal binary. The digest must come from independently
verified preprocessing; matching a checksum does not prove code validity. The
format is experimental; count/header handling accepts s≤16 (s=14 first-use evidence is tracked
[separately](../../experiments/parallel-s14/report.md)), and is not a public artifact-distribution
commitment. Usage and profiling commands are in the
[parallel integration report](../../experiments/parallel-encoding/report.md).

`WriteScalingOnline(writer, plan)` streams the same minimal constants. It selects
the count width from s: s≤15 retains exact `LRSprobe1` bytes and 32-bit K/N;
s=16 uses `LRSprobe2` and 64-bit K/N, adding eight header bytes. Both versions
store coefficients as uint32. Writers own atomic persistence and trusted digest
metadata (for example, hash an `io.MultiWriter` stream). The loader reads both
versions and checks wide counts against the caller's element cap and host byte
offset range before allocating. Internal count calculations use uint64; this
widens a few scalar fields, not the large arrays. Native descriptions likewise
retain versions 1/2 for smaller domains and use 3/4 only for the 2^32 count.
See [s16 readiness](../../docs/encoding-s16.md): small-buffer field/transform and
header checks do not establish a full s=16 discovery/preparation or encoding run.
Experimental preparation now admits s=16 only under the
[first-use resource controller](../../experiments/hpc-s16/report.md); full
feasibility remains unverified. Ordinary discovery remains bounded to s≤13, and
s≥17 still requires wider extension values. The controller persists completed
support/constants with source provenance and retains profiles; incomplete
preparation still requires recomputation. Its small first-use/cached cases match
the retained reference bytes before the large case is admitted.


The [complete native backend documentation](../liftrs-cpp/README.md#complete-native-online-encoding)
explains stage counters, borrowing rules and the profiled comparison. The
immutable plan is shared; each concurrent encoding needs its own workspace.
`Close` waits for active calls and releases only small native metadata.

### Bounded preparation workspace

Support validation and discovery membership now use one bit per exponent rather
than hash-map entries or a byte per position. The opt-in scaling preparation
builds roots from at most 32,768 factors in flat leaf storage, merging completed
polynomials with a balanced schedule. Its private FFT buffers are reused across
convolutions and released before spectrum construction/return. Prepared objects
retain no mutable workspace; ordinary encoding calls keep their existing buffer
ownership. Newton inversion reuses full-length fresh results, preserving zero
padding when the product is shorter than the requested precision.

The [preparation checkpoint](../../experiments/preparation-checkpoint/report.md)
compares exact generated constants and separately labels diagnostic GC/heap
snapshots. This is an in-memory improvement, not an s=15 support extension or a
process-RSS guarantee. Normal preparation does not force collection; only the
opt-in diagnostic observer does so.


### Guarded s=15 admission

The [local s=15 experiment](../../experiments/parallel-s15/report.md) extends only
experimental native import, preparation and minimal-file limits to s=15 after
small-buffer 30-bit-field and allocation-free shape checks. The ordinary public
DiscoverOrbit limit remains s=13. Large execution now passes exact discovery, bounded preparation with heap
checkpoints, three complete native encodings, packed output checks and a fresh
cached run. Exact K is 216,914,047; median native encoding is 393.19 s and
fresh cached peak RSS 18.46 GiB (20.55 GiB first use). Preparation timing spans
a manual pause; these are standalone results, not application integration.
Retained source, profiles and cache hashes distinguish its evidence from the
completed s=14 measurements. Preparation remains Go with native transforms;
database-dependent encoding uses the complete C++ path.


The optional [GPU scaling harness](../../experiments/gpu-scaling/report.md) uses
versioned private plan counts through2^32 while keeping field values at32 bits.
Allocation-free metadata checking is separate from explicit engine workload and
device-memory limits. Workspace growth releases disposable old arrays first;
CPU constructors and production preprocessing defaults remain unchanged.


The [actual preparation harness](../../experiments/gpu-preparation/report.md)
optionally saves a normalized root product bound to its support digest/spec.
Replay checks its shape, field, normalization and digest, and still performs the
full generator identity check. Default callers use no checkpoint or persistence
callback. Preparation-only mode streams complete constants, closes executors and
stops before database encoding; atomic metadata distinguishes reusable files from
unfinished writes. No intermediate root-batch checkpoint is implemented.


### Explicit CPU and optional CUDA client encoding

The same verified `ScalingOnlinePlan` supports ordinary Go `Encode`, native CPU
`WithCPPMatrix(workers)` (liftrs_cpp,cgo), and optional `WithCUDA(options)`
(liftrs_cuda,cgo). Preprocessing may be obtained elsewhere; it does not select
client hardware. CPU-only builds require no CUDA toolkit, library or device.
CUDA-only builds do not require the C++ CPU binding. No silent fallback occurs:
choose CPU explicitly when GPU capability/resources are absent.

```go
// Native CPU client (build with liftrs_cpp,cgo):
cpu, err := plan.WithCPPMatrix(32)
if err != nil { return err }
defer cpu.Close()
word, err := cpu.Encode(message, cpu.NewWorkspace())
```

```go
// Optional CUDA client (build with liftrs_cuda,cgo):
gpu, err := plan.WithCUDA(liftrs.CUDAOptions{
    LibraryPath: "/trusted/path/libliftrs-cuda.so",
    DeviceMemoryLimit: 96 << 30, // Explicit full-s16 cap, not a universal default.
})
if err != nil { return err }
defer gpu.Close()
word, stats, err := gpu.EncodeWithStats(message)
```

Both return identical canonical uint32 arrays; packed storage remains s bits per
symbol. `CUDAArrayBytes()` reports the plan/workspace array payload without GPU
initialization; budget additional table/plan/driver overhead. GPU initialization
copies immutable public code constants; its object does not retain host plan
arrays. Calls serialize and Close waits; CPU workspaces remain independently
owned. Reuse the GPU object to avoid repeating code upload/setup.

Current GPU arithmetic bounds s2..16 are parameter-driven.
[Full s16 GPU encoding](../../experiments/cuda-s16-encoding/report.md) passes two
repeats against retained CPU word hashes:85.95/60.22 s with7.19 s setup,
67.423 GiB owned device allocations and39.024 GiB peak sampled host RSS. See [CUDA deployment/ownership](../liftrs-cuda/README.md) and the
[validation report](../../experiments/cuda-encoding/report.md). GPU table arithmetic
is variable-time and does not add production-security or cryptographic/application
encoding guarantees. Stable public discovery/TRL scope is unchanged.

The [buffer-reuse prototype](../../experiments/cuda-buffer-reuse/report.md) is
selected only by opt-in tests (`PIR_CUDA_REUSE=1` with the CUDA cached/oracle
workers). It does not change `WithCUDA`, `CUDAArrayBytes` or CPU selection.
It requires2L<=N, shares two work arrays and adds small parity storage. Validation
now passes with s16 CPU hash agreement,51.427 GiB device ownership and57.418/56.975 s
encoding. The matched s10 comparison shows no observed encoding penalty; s16 timing
comparison is historical. No public-default switch or s17 support is implied.

The [bounded GPU output experiment](../../experiments/gpu-output-memory/report.md)
adds a private compact constructor to opt-in tests (`PIR_CUDA_COMPACT=1`, selected
by the runner's explicit `--memory-mode compact`). It returns the same owning
uint32 canonical word after bounded device compaction and backwards host expansion.
Normal WithCUDA and CPU paths are unchanged. Extra work and half-sized bulk
download are measured separately. Validation now passes at s16 with35.429 GiB
owned GPU memory and101.5/93.3 s encoding. Historical reuse calls took57.4/57.0 s;
matched s10 compact is9.6–10.7% slower. See the report for comparison limits.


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


The [fast-layout streamed GPU experiment](../../experiments/gpu-streamed-constants/report.md)
is selected privately by `PIR_CUDA_STREAM=1`, driven by explicit
`--memory-mode streamed` (runner default resident). Its adapter retains immutable
host P/spectrum in Go until Close; C/CUDA borrow them per encode and retain no Go
pointer. This differs deliberately from ordinary WithCUDA, which copies code once
and need not retain the host plan. Both return owning canonical uint32 words.
Streamed P initializes prefix data directly and spectrum tiles borrow dead scratch
between full forward/inverse, retaining fast rows. Measured32.005 GiB device memory
at s16, plus host plan/input/output about39 GiB; extra19.422 GiB uploads per encoding.
Stream counters separate code bytes/time/chunks/tile without double-counting H2D.
Validation passes both full s16 encodes with retained CPU hashes:63.49/58.85 s,
about2.24 s code uploads, host RSS39.03 GiB. Matched s14 is5.6–6.7% slower; full
s16 timing comparison is historical. Resident remains default when it fits, and
ordinary CPU builds still require no CUDA. No s17/application/cryptographic
support is added.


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


## Explicit GPU packed sink

With the optional CUDA build, `gpu.EncodePackedTo(message, destination, bufferBytes)`
returns `CUDAPackedStats` and writes the same canonical s-bit database format.
It allocates no full host canonical uint32 array. The native fast-layout kernel
packs directly into dead scratch, using atomic bit-field writes; streamed-code
adapters retain their existing code upload contract. Ordinary Encode/EncodeWithStats
remain owning APIs with unchanged defaults. Compact/direct-row constructors do
not support this new sink. CPU-only builds provide an unavailable stub and need
no CUDA dependency. Full s16 validation passes:65.5–66.2 s including writing/hash,
23.01 GiB encoding RSS, separate verifier31.01 GiB; GPU32.005 GiB unchanged. See
[GPU packed-output evidence](../../experiments/gpu-packed-output/report.md).

```go
stats, err := gpu.EncodePackedTo(message, outputFile, 8 << 20)
if err != nil { return err } // Discard/retain partial output according to caller policy.
// For files, Sync/Close and publish only after successful completion.
```

The sink buffer must be1 byte..64 MiB; destination-owned buffers/file cache are extra.
The writer must consume bytes synchronously and must not reenter the encoder.
Calls/Close serialize. Errors may leave partial output; the digest describes a
full result only on success, not a durable-storage transaction. NativeTotalNS
includes preparation+downloads; ElapsedNS includes buffer allocation/write/hash.
WriteNS/HashNS are separate, download time already belongs to D2H/native totals.
Keep this explicit slower-memory option optional when owning memory fits. s<=16
and canonical coordinates/cryptographic scope remain unchanged; s17 unsupported.


The next [host-backed GPU transform component](../../experiments/gpu-host-backed/report.md)
uses explicit low-level `liftrscuda.NewHostBacked`/`ApplyBacked`; it is not yet
integrated into ScalingCUDAEncoder. It retains the full host domain, bounds GPU
tiles, and introduces repeated transfers. The first component passes correctness
but costs60.5x resident latency at2^22 values with very small tiles;
[parallel work inside each tile](../../experiments/gpu-backed-parallel/report.md)
is being validated at unchanged memory/transfer bounds. These are component costs,
not full encoder estimates.
Resident shared encoder defaults remain unchanged; CPU output/backed gates follow.


## Explicit host-backed GPU online encoding

`plan.WithCUDAHostBacked(options,tileElements)` retains immutable host code and
uses bounded GPU tiles for the complete five-transform online schedule. Select
it explicitly for low device memory; `WithCUDA` and CPU defaults stay unchanged.
It requires2L<=N and s<=16, one host4N arena, a new owning4N result and at most4T
native staging, plus code/message. Products/transforms/orbit generation execute
on GPU; native CPU scatters canonical values and XORs zero-coordinate parity.
No full orbit map. It can be much slower than resident mode, even after the
[validated tile parallelism](../../experiments/gpu-backed-parallel/report.md).

```go
gpu, err := plan.WithCUDAHostBacked(CUDAOptions{
    LibraryPath: library, DeviceMemoryLimit: 512 << 20,
}, 65536)
if err != nil { return err }
defer gpu.Close()
word, stats, err := gpu.EncodeWithStats(message)
// stats reports retained host arena, peak native staging and transferred bytes.
```

Code stays immutable/alive until Close. Calls/Close serialize; failed calls
return no usable output and later calls initialize work again. Owning results
are detached across calls. This mode rejects EncodePackedTo; the validated
resident packed sink remains separate. CPU-only builds expose unavailable
behavior without CUDA dependencies. [Complete encoding validation](../../experiments/gpu-host-encoding/report.md)
passes full s10 correctness:1.61 s versus native CPU0.31–0.32 s, explicit GPU
560400 bytes. Full s16 time/RAM and s17 support are not demonstrated.


## Explicit CPU packed sink

With `liftrs_cpp,cgo`, `OpenScalingCPPFile` also supports
`EncodePackedTo(message,writer,bufferBytes)`. It packs canonical s-bit values
into dead scratch and reuses both N-word transform arrays across calls. No full
canonical uint32 result is detached or separately packed. The8N-byte transform
peak remains; output storage, file cache and caller-retained words are extra.
Atomic byte packing can cost runtime; owning methods remain unchanged/default.

```go
stats, err := encoder.EncodePackedTo(message, outputFile, 8 << 20)
if err != nil { return err } // Partial destination may remain.
// Sync/Close and publish separately after success.
```

The buffer must be1..64MiB. Writer consumption is synchronous; it must not reenter
this encoder. Calls/Close serialize through emission. Full digest is populated
only on success. Stats include workspace/read bytes, native stages, compute,
writer/hash and whole-call times. [CPU validation](../../experiments/cpu-packed-output/report.md)
passes small/reference/ASan checks and matched s10 file pipelines. The twoN
transform arrays remain counted. Full s16/s17 timing is not demonstrated.


## Explicit CPU disk-backed encoder

With `liftrs_cpp,cgo`, `OpenScalingCPPDisk(codePath,digest,maxElements,workers,
tileElements,workspaceDirectory)` streams verified code and creates exclusive
`data.bin`/`scratch.bin` workspace files (4N bytes each). No existing work file is
replaced. `EncodeWithStats` returns a new owning uint32 canonical word; it retains
no full host transform/code arrays. All arithmetic and orchestration are native.
Calls/Close serialize. Close preserves work files; callers manage their lifetime
and must exclude other access/truncation. They are not resumable checkpoints.

```go
encoder, err := OpenScalingCPPDisk(codePath, digest, maxElements, 16,
    65536, workspaceDirectory)
if err != nil { return err }
defer encoder.Close()
word, stats, err := encoder.EncodeWithStats(message)
```

This explicit memory mode is slower than resident/file-fast paths. Owning output
still costs4N bytes and message4K; native tiles conservatively16T+128KiB plus
metadata/runtime. Two backing files8N and filesystem cache are additional. At
s16, output/message project19.42GiB payload, backing32GiB; full storage is not
admitted under current budgets. Slower selection must remain explicit in CLI
programs; defaults stay unchanged. Stats label nested logical file I/O versus
compute; no fsync is timed. Errors discard the returned output; retry starts the
whole schedule after restoring workspace availability. [Full validation](../../experiments/cpu-disk-encoding/report.md)
passes small/ASan and complete s10 checks:2.86/1.14 s first/reused versus
file-fast0.33/0.31 s on NFS. Native buffers1.125MiB plus4MiB owning output and
8MiB backing files; cache/runtime extra. Full s16 storage/run is not admitted.
No bounded packed sink for disk mode or s17 support is added.


## Experimental wide CPU encoding

`ScalingCodeData.WithWideCPP(workers)` connects verified width-aware code data
to an optional complete native schedule; use `Resources`, capped `NewWorkspace`,
`EncodeWithStats`, then `Close`. The [example](scaling_wide_cpp_example_test.go)
shows the API. Source spectra stay32-bit through s16 and64-bit thereafter;
messages and canonical results remain uint32. Ordinary builds return
`ErrCPPUnavailable`; existing CPU/GPU defaults remain.

Each successful result owns the dead scratch allocation:4N logical bytes retain
8N backing bytes. Repeated calls allocate new scratch and preserve prior words.
Workspace caps exclude code/input, native metadata, transient parity, retained
older results and runtime headroom. Do not copy/concurrently reuse workspaces.
See the [full accounting](../../docs/scaling-code-data.md#optional-native-encoding)
and [bounded validation experiment](../../experiments/s17-encoding/report.md),
passed in bounded job74412. Full s17 preprocessing75832, resident CPU76645 and four-H200 resident GPU76706
now pass; see the maintained scaling reference for measured phase boundaries.


## CPU implementation and validation

The [CPU implementation guide](../../docs/cpu-encoding.md) explains shared native
encoding order,32/64-bit kernels, resident/compact/file/disk/output modules,
Go/native ownership and optional job progress. Public constructors remain
compatible. Legacy resident and file loaders reuse the width-aware decoder/
verifier; native prefix/full metadata setup is common. Closed/uninitialized
resident encoders return nil/error from workspace creation instead of allocating
or panicking. Independent Go/dense/hybrid encoders remain correctness references.
[Cross-mode and baseline validation](../../experiments/cpu-encoding-modules/report.md)
passes74448; the [larger s14 comparison](../../experiments/cpu-encoding-regression/report.md)
passes76055. Full resident CPU76645 also passes at s17; other wider memory modes
remain unvalidated.

## Shared server preprocessing

The experimental [preprocessing guide](../../docs/preprocessing.md) describes
the shared discovery/root/reciprocal procedure, width-selected native executor,
explicit backend/budgets, ownership and trusted support/root artifacts. Source
implementation extends through s17, with full GPU preprocessing75832 and
verified reusable cache measured. The legacy CUDA adapter remains s≤16; the new resident GPU server prototype
extends through s17 with full validation75832 passed. Ordinary client builds remain CUDA-free.

## Resident GPU server preprocessing

The [GPU preprocessing prototype](../../experiments/gpu-s17-preprocessing/report.md)
implements width-selected kernels and1/2/4/8 same-node peer shards through s17,
reusing the shared discovery/polynomial flow. Select `GPUDevices` explicitly in
`PreprocessingOptions`; `GPUBytes` caps each card. Build the server library from
both `matrix.cu` and `preparation.cu`. Common arithmetic/FFT/Taylor and sparse-plan
headers avoid separate s17 algorithms. Ordinary clients remain CUDA-free.
Bounded CUDA/peer validation and full s17 preprocessing75832 pass; larger
parameters remain separate implementations/admissions.
The old empty-device CUDA32 adapter remains a reference through s16. GPU server
execution is the active target; CPU preprocessing supplies correctness oracles.

## Resident GPU encoding from code data

`ScalingCodeData.WithCUDA(CUDACodeOptions)` explicitly selects the experimental
same-node resident client path through s17, independent of CPU backend choice.
It returns `ScalingCUDAEncoder` canonical uint32 words and shares the native
cyclic order and verified code data with CPU. See the [API/buffer guide](../../docs/gpu-encoding.md)
for source ownership, per-device/host admission, build/example and remaining
s17 packing/memory modes. Optional CUDA is not needed for CPU-only builds.
[Bounded runtime validation](../../experiments/gpu-code-encoding/report.md) passes76426;
fulls17 resident GPU encoding passes76706 (7 min14.930 s on4H200), with complete
canonical/packed hashes matching passedCPU76645. Other s17 memory modes remain
unvalidated; see [current measurements](../../docs/encoding-status.md).

### Verified polynomial stage and canonical export

`CodePreprocessor.PreparePolynomials` returns immutable verified P/G without a
spectrum. `CodePreprocessor.WriteCode` explicitly streams canonical code through
a bounded resident-GPU tile; `PreparedPolynomials.WriteGenerator` writes G.
This shares all polynomial arithmetic/full identities with the default `Prepare`
path and preserves caller-owned support/checkpoints. Publication remains the
caller's responsibility; the CLI integrates existing atomic verification via
`--spectrum-tile-bytes`. Complete bounded GPU validation76710 passes; full-size costs remain unmeasured. See
[API usage and lifetime rules](../../docs/preprocessing.md#explicit-bounded-host-canonical-export)
and [reproduction](../../experiments/preprocessing-export/report.md).

### Collective preprocessing transpose reference

[distributed_transpose.go](distributed_transpose.go) owns only contiguous input/
output row bands and one bounded tile. Its generic32/64-bit implementation uses
operation/shape/count descriptors, deterministic blocking peer rounds and no full
matrix gather; it performs no field arithmetic. Private API and MPI test adapter
are experimental preprocessing components, not client encoding dependencies.
[Design, memory/time limits and validation](../../experiments/distributed-transpose/report.md).
CPU serial/rendezvous/race tests and distributed MPI validation78279 pass;
all16 operations and7,312 endpoint checks match independent output coordinates.
GPU vector/Taylor composition and collective polynomial products are not implemented
by this permutation. No production layout/default or fulls18 claim follows.

The internal [rank matrix-vector composition](distributed_vectors.go) joins
existing rank transposes and bounded complete-vector callbacks. Forward/inverse
ordering, local interleaving and empty/tail ownership have independent CPU tests;
[bounded MPI/GPU validation](../../experiments/distributed-gpu-vectors/report.md)
78302 passed. This is a separable stage, not a Taylor-complete FFT or a production
GPU-resident storage layout. Ordinary builds require neither MPI nor CUDA.

[Rank Taylor conversion](distributed_taylor.go) now wraps the separable stages
to implement a bounded additive transform. Parallel source-window waves omit
inactive values, preserve sparse term order and synchronize every quotient/
remainder pass. CPU/race and independent Horner/Lagrange tests pass;
[full bounded MPI/GPU validation](../../experiments/distributed-gpu-fft/report.md)
78307 passed. No fulls18 or production GPU-resident layout claim follows.

The internal [rank polynomial product](distributed_product.go) now composes those
FFTs with an injected pointwise backend. Disjoint zero-padded operands are consumed;
the domain must exceed their summed degree. Independent CPU/schoolbook tests pass;
[bounded MPI/GPU validation](../../experiments/distributed-gpu-product/report.md)
78321 passed. This host-shard control path does not select a production layout.

The [resident storage adapter](distributed_storage_cuda.go), built only with
`liftrs_cuda,cgo`, now uses the same `transposeStored` schedule as the host
reference. GPU local copy and row/interleaved pack/scatter do not change ownership,
message order, proofs or slot representation. It retains one bounded host tile;
three owned GPU shards and device transfer workspace are cap-accounted.
[Bounded storage gate](../../experiments/distributed-gpu-storage/report.md)
passed78392 with208 normal/208 sanitized outputs and zero CUDA errors/leaks.
Host serial/rendezvous/race regressions and storage-error
propagation checks pass. Complete resident Taylor/FFT/product integration remains
pending; no client/production default changes.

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

[Partitioned discovery78909](../../experiments/distributed-discovery-pilot/report.md)
passed the complete genuine pipeline and small CUDA sanitizer. The next
[restart/publication gate](../../experiments/distributed-restart-pilot/report.md)
adds bounded trusted-manifest loading and canonical ordered32/64-bit publication,
reusing one typed MPI codec/proof adapter. Explicit stream mode avoids coordinator
publication arrays; prefix resume skips discovery/roots in a fresh MPI process.
Both are implemented but not yet integrated-validated. Defaults remain unchanged;
this does not establish s18 support, elastic restart or node-failure recovery.

## Streaming-client resource planning

`PlanStreamingEncoding` is a planning-only API for the proposed low-memory
CPU/CUDA client. It validates shape, field-slot width, tile size and explicit
buffer caps, reporting SSD extents, packed sizes and independent vectors per
batch. It loads no payload, initializes no CUDA and does not implement a
streaming encoder. Supply a header from trusted, verified preprocessing; the
planner does not check payload hashes, field identifiers or code identities.

```go
// h is the header returned by VerifyScalingCode for trusted code data.
plan, err := liftrs.PlanStreamingEncoding(h, liftrs.StreamingPlanOptions{
    Backend: "cpu", Workers: 8,
    TileBytes: 64 << 20, HostBufferLimit: 4 << 30,
})
if err != nil { /* report failed admission before allocating */ }
// plan.Transforms reports available batch jobs, not guaranteed utilization.
```

For an explicit CUDA resource model set `Backend: "cuda"`,
`DeviceMemoryLimit: 512 << 20` and a separately justified `DeviceReserve`
(for example64 MiB in the initial proposed profile). Pinned staging is included
in host-buffer totals. CPUVectorScratchBytes reports explicit uint64 vector
scratch even for four-byte stored tiles; small narrow batches can need more than
four host tile equivalents. Device reserve is not measured context/driver usage;
those allocations and host runtime/file cache need additional headroom. The
first planning slice covers transform/staging buffers; ordering and source/sink
queues still need an inventory within the same host cap. The future executor
must reconcile its complete live allocation inventory before work.
No CPU fallback is selected implicitly. Both planners work in ordinary Go builds.

A small tile can starve worker parallelism: at s16 a256 KiB tile holds only one
complete local vector. The [retained-evidence audit](../../experiments/streaming-bottleneck-audit/report.md)
and [next comparison](../../experiments/streaming-batch-cpu/report.md) explain why
this capacity is exposed. Existing resident encoders and defaults are unchanged.


The shared row/interleaved adapter retains its simple scalar traversal.
[Matched comparison90702](../../experiments/streaming-file-tiles/report.md#verified-result90702)
validated the blocked candidate but did not show a consistent copy benefit;
that candidate remains in tests only. No extra block scratch or public layout
mode is required. [Complete-block Taylor fusion90705](../../experiments/streaming-taylor-blocks/report.md#verified-result90705)
passed with an s18 component improvement from0.65–0.71 s to0.14–0.21 s under
identical128 MiB explicit host payloads. Full streaming encoding remains unrun.


The internal `newFileTransposePlan` / `transposeWordFile` pair plans and executes
out-of-place4/8-byte slot transposes for either arithmetic backend. The plan
allocates no payload and checks file extent, two-tile RAM and exact logical I/O
calls/bytes. Execution owns two bounded tiles, preserves slot bytes without
field decoding, and checks real-file aliases/truncation before writes. Other
ReaderAt/WriterAt adapters must guarantee disjoint backing stores. Errors leave
private output partial; the caller handles fsync, verification and publication.
It is not a field verifier, packed-record mapper or full FFT. Caller must admit
runtime/heap retention, OS cache and file extents separately from live tiles.

[Layout tests](streaming_transpose_test.go) cover independent coordinates, inverse,
odd tails, wide offsets, malformed extents, aliases, truncation and short I/O.
[File worker](streaming_transpose_bench_test.go) regenerates each expected value
by global coordinate in bounded chunks; no full reference matrix is held.
[Tile-size experiment](../../experiments/streaming-file-transpose/report.md)
compares complete file/layout/fsync latency against buffer/call costs before a
shared executor selects tiling. Ordinary Go builds need no CUDA or C++.


`newFileFFTPlan` / `applyFileFFT` compose those transposes with the existing
`rankAdditiveSchedule`, `rankSeparableSchedule` and bounded Taylor window schedule.
Fused local groups use the same native recurrence; higher levels gather snapshots
from the private file. Row/column vectors keep checked global origins and canonical
layout. The first work file is both input and final result, the second private
transpose scratch. Shape, width, regular-file alias/extent and all degree metadata
are admitted before mutation. Errors leave private files partial; callers own
sync/recovery/publication. Never pass immutable preprocessing as work files.

The storage core imports no C++/CUDA packages. Explicit arithmetic callbacks must
match the exact field/domain and admit their own scratch/device/runtime overhead;
there is no backend fallback. Plan storage peak is four tile equivalents, with
runtime/heap retention, OS cache and backend allocations additional. The general
`PlanStreamingEncoding` CPU worker scratch now takes the maximum over every
prefix/full axis, including extra short-vector workers at non-power-of-two tiles.

[Independent CPU Horner/inverse checks](streaming_fft_cpp_test.go) pass for forced
window/fused schedules and odd shapes; [CPU/CUDA integration](../../experiments/streaming-file-fft/report.md)
passed90709 source/file/oracle/inverse review on small full domains and bounded s16/s18 subdomains. The declared
hybrid uses CPU local groups and CUDA windows/vectors. Full products, artifact
streaming, canonical packed sink and complete database encoding remain unfinished.


`filePointwise` streams a read-only spectrum section into one private working
file through the same bounded word-I/O helper. It admits signed64-bit section
extent, unaligned byte offsets and three live tiles, checks real-file source
aliases/truncation, and preserves partial-output errors. ReaderAt adapters must
ensure immutable disjoint backing. This is not a code checksum/authenticity
loader: verified provenance/field metadata must come from the upstream artifact
layer. Arithmetic callbacks are explicit CPU or CUDA, with backend scratch/device
memory admitted separately. No new workspace file is introduced; caller handles
fsync/publication. [Tests](streaming_product_test.go) cover odd tails, offsets,
resource/extent/alias/short-read/kernel failures; [product integration](../../experiments/streaming-file-product/report.md)
compares file FFT/product/inverse against scalar coefficient convolution before
claiming the complete cyclic encoding pipeline.


`fileRegion` admits a bounded byte range of a sized private file, checks overlap
by actual file identity, and rejects I/O outside that range. The existing FFT and
pointwise bodies now accept these regions; whole-file wrappers remain. Region
execution never truncates or closes its owner. Metadata checks precede resizing
scratch; bounds/alias/truncation and guard-byte regressions preserve sibling data.

`filePrefixProduct` uses those siblings for P/M in the first work file and the
second for scratch. It streams uint32 base-field slots (not packed input), checks
P[0]=1/ranges, computes/truncates the prefix product and zero-pads H to the full
domain. It requiresK≥2 and2L≤N, with L=nextPowerOfTwo(2K-1); no third work file or
full host array. Backend/field/code provenance is explicit upstream; I/O or
arithmetic errors leave private scratch partial, never published. Prepare peak
≤3 tiles, FFT peak4 plus backend costs, promotion2; runtime/heap/OS cache are extra.
[Independent CPU tests](streaming_prefix_cpp_test.go) cover scalar convolution,
even/odd/minimum shapes and failed admission before resize; [scheduled integration](../../experiments/streaming-prefix-product/report.md)
checks the same region flow on CPU/hybrid. Verified artifact loading, packed input
and final canonical packed output are separate remaining steps.


`openStreamingCode` reuses bounded `VerifyScalingCode` to check a local immutable
cache against trusted SHA-256/range/count/extent limits, retaining only a file,
header and identity. Synchronous `useSections` lends read-only P/spectrum sections,
rejects actual-work aliases, and checks file identity before/after; Close serializes.
Digest identity is not mathematical validity or digest provenance. Source must
remain immutable; inode/size/mtime checks cannot catch adversarial changes that
preserve all metadata. No downloader or partial-chunk authentication is implied.
Cold full-artifact verification needs its own timing; warm operation does not
rehash the payload. Shared legacy CPU file/disk identity checks are preserved.

`fileCyclicCoefficients` composes prefix/full FFT/products through those sections,
leaving Y=G*((P*M) mod X^K) on the first private work file. It uses no resident
P/spectrum/message/output arrays or third workspace. Arithmetic callbacks must
match the exact verified field/domain and admit their buffers; CPU/hybrid choice
stays explicit. Errors leave partial private files, never publish output.
**Y is polynomial coefficients, not canonical codeword order or tight packing.**
[CPU reference tests](streaming_coefficients_cpp_test.go) use genuine preprocessing
and independent direct scalar convolution; [scheduled integration](../../experiments/streaming-verified-coefficients/report.md)
checks the same pipeline on CPU/CUDA. Canonical mapping/parity/packed sink and
large genuine-code validation remain separate gates.


`newFileOutputPlan` / `fileCanonicalPacked` prototype explicit `radix` and `bucket`
canonical ordering after the last FFT. They consume the two private files as8N-byte
tag records and emit exactly s bits/value; tags are workspace metadata, not output
padding. A native primitive-coordinate callback supplies tagged positions and XOR
parity, sharing the resident mapping loop. The sort checks overflow/underfill,
then every coordinate or bucket slot exactly once while packing; no global orbit
map is allocated. Bucket mode admits one N/B uint32 block, while radix holds only
bounded queues/tiles. The planner reports peak payload and exact logical byte
traffic before allocating. Native/runtime/heap retention, source/sink queues and
OS cache are additional; no automatic mode/default or fallback is selected.

Sink chunks remain provisional until success; a late duplicate or sink failure
can leave staged prefixes and private work, never a published valid database.
Final fsync/commit belongs to the caller. [Independent ordering/error tests](streaming_output_test.go)
include balanced duplicate-key histograms; [genuine CPU codeword tests](streaming_output_cpp_test.go)
compare separate bit-address packing; [scheduled comparison](../../experiments/streaming-canonical-output/report.md)
will measure CPU/hybrid small output and synthetic ordering. At s18 the bucket
projection uses about1.063 GiB stage payload versus256 MiB radix and4 TiB fewer
logical ordering bytes; runtime remains unknown and requires explicit choice.
This stage does not implement secret permutation, upload/recovery or full s18 support.

### Complete-client memory schedules

For the working local client, use `PlanStreamingClientMemory(h, options)` to compare
explicit larger tiles and extra local Taylor fusion through `PlanStreamingClient`.
The first entry preserves the baseline; later entries are feasible candidates,
not a runtime ranking. It changes neither workers nor budgets/defaults and creates
no database payload or backend. CUDA device limits can stop host tile growth.
Pass a deliberately selected returned `Options` to `EncodeStreamingClient`;
ordinary Go builds can inspect plans without C++/CUDA dependencies.

[API/CLI usage and memory headroom](../../docs/streaming-client.md#memory-budget-schedules),
[implementation/tests](streaming_memory.go),
[resource catalogue and complete CPU/GPU validation](../../experiments/streaming-memory-client/report.md).
The initial spectrum keeps the same file executor; convergence with the resident
path and RAM-backed full intermediates remain later work; a bounded serialized
FFT-prefix cache is implemented below.

`StreamingTileOptions.VectorWords` independently bounds vector packing/backend
batches within each storage tile;zero keeps full-tile behavior. The same executor,
file I/O,read-ahead lifetimes and spectrum-product shortcut use the explicit limit.
It is preserved by `PlanStreamingClientMemory`;default JSON/source identity stays
unchanged when omitted. [Units,CLI override and limits](../../docs/streaming-client.md#vector-batches-independent-of-storage-tiles),
[ordinary correctness tests](streaming_vector_reads_test.go),
[paired complete-transform validation](../../experiments/streaming-vector-limit/report.md).
Bounded95028 passed on both backends with2.18%/5.67% lower complete means than
baseline;full encoding comparison is deferred,not validated. Smaller batches mean
more calls,no automatic policy or reduced principal/device admission.


`StreamingTileOptions.ResidentBytes` / CLI `-resident-bytes` keeps a bounded
serialized prefix of private in-place FFT storage in RAM across stages, sharing
the existing file executor and CPU/CUDA arithmetic. Zero preserves behavior.
Planning charges the effective capacity; initial load/final dirty flush and
cache/backing traffic are reported in `StreamingIOStats.Resident`. Flush errors
propagate before publication. This first scope ends at each FFT and does not
reduce backing-file capacity or provide crash recovery. Extra copies, GC/runtime
headroom and synchronization matter; no faster-runtime or hard-RSS promise.
[API/CLI units and trade-offs](../../docs/streaming-client.md#retaining-intermediate-data-in-ram),
[implementation](streaming_resident.go), [ordinary tests](streaming_resident_test.go),
[paired CPU/GPU microbenchmark](../../experiments/streaming-resident-memory/report.md),
[RAM-budget selection plan](../../docs/streaming-optimization.md#ram-budget-driven-execution-stream-083).
General full-size calibrated selection remains unavailable;optional model-based
ranking and CLI selection are described below.


For reuse storage, `PlanStreamingClientMemory` also enumerates quarter/half/all of
additional admitted retention at each tile schedule. It searches the normal
complete-client validator per phase,then checks combined options and deduplicates;
explicit retention is a floor and the original baseline stays first. This changes
only inspectable candidate planning,not execution defaults or worker/GPU/file
capacity at fixed tiles. [Admission tests](streaming_memory_test.go),
[verified cache curve95050](../../experiments/streaming-resident-memory/report.md#verified-result95050).


`RankStreamingClientMemory` adds explicit total RAM/headroom and complete-cost
ranking over that same family using a supplied `StreamingRuntimeEstimator`.
Uncalibrated configurations are counted/omitted,invalid estimates fail,and ties
preserve baseline order;no automatic execution or CUDA initialization. This is
not a shipped full-size calibrated selector or hard RSS limit.
[Public API/usage](../../docs/streaming-client.md#runtime-ranking-under-a-ram-allowance),
[implementation](streaming_runtime.go), [ordinary CPU/CUDA-plan/anchor tests](streaming_runtime_test.go),
[reproducible offline validation](../../experiments/streaming-runtime-ranking/report.md).


`StreamingRuntimeModel` version1/api-total composes fixed complete-client cost with
five transform clocks and exact-shape prefix/full retention curves. Its snapshotted
`Estimator(environment)` plugs into the ranker and rejects unsupported settings
or extrapolation. Optional CLI model/RAM/headroom flags use it for dry selection
or encoding. [Schema,CLI example and limitations](../../docs/streaming-client.md#complete-cost-model-and-cli-selection),
[implementation](streaming_runtime_model.go), [tests](streaming_runtime_model_test.go),
[CPU/GPU calibration/selection gate](../../experiments/streaming-runtime-model/report.md).
Full-size memory-dependent curves remain uncalibrated;exact historical anchors
are supported below. No change to default execution.


Retained prefix/full capacities are now independently combined at minimum/quarter/
half/all admitted extra capacity,with normal validation and deduplication (up to16
per tile/fusion schedule). Model cases also accept exact historical
`APITotalSeconds` with no component curves;retention is then an exact binding too,
with no interpolation. Measured anchors take precedence over composed predictions.
[Verified complete95580 model/selection evidence](../../experiments/streaming-runtime-model/report.md#verified-result95580),
[offline full-run anchor export and limitations](../../experiments/streaming-runtime-anchors/report.md).
No new numerical behavior or execution default changes in this planner expansion.


`StreamingClientOptions.ResidentScope="pipeline"` retains one shared serialized
coefficient workspace across preparation/transforms/products/promotion. Capacity
is the maximum requested phase retention,clamped to the full stored domain,and
charged throughout host admission. Views share storage;zero initial load follows
write-before-read,then one flush precedes output ordering. CPU/GPU arithmetic is
unchanged. Old transform-scoped execution is retained. [User/API units](../../docs/streaming-client.md#persistent-coefficient-workspace),
[workspace owner](streaming_workspace.go), [ordinary tests](streaming_workspace_test.go),
[CPU/GPU component evidence plan](../../experiments/streaming-workspace/report.md).
Serialized workspace validation95592 passed both backends; partial CPU regressed,
so defaults remain unchanged. `ResidentFormat="native"` explicitly retains typed
32/64-bit arrays under pipeline scope. Host admission uses native width and rounds
capacity to whole values; backing-file/output packing remains unchanged. Cached
values bypass packing; final serialization uses bounded staging. At s18 equal
coverage costs60% more cache RAM (8 versus5 bytes/value); equal RAM retains fewer
values. [Implementation](streaming_native_workspace.go),
[ordinary boundary/error/concurrency tests](streaming_native_workspace_test.go),
[equal-budget/coverage CPU/GPU validation](../../experiments/streaming-native-workspace/report.md).
Native95609 passed both backends: full cached coefficient work improved22.2% CPU/
62.4% GPU with33.3% more RAM; partial coverage regressed. These small measurements
do not establish a full-size curve. Optional `ResidentBorrow` removes staging
copies for fully cached fused Taylor/vector tiles, with locked synchronous ownership,
checked output and unchanged fallback/budgets. [Shared helper/tests](streaming_native_workspace.go),
[focused boundary/error tests](streaming_borrow_test.go),
[CPU/GPU comparison](../../experiments/streaming-borrowed-tiles/report.md).
Output-scope reuse and remote streams remain pending; independent per-transform
runtime models cannot infer pipeline cost.


95611 borrowing checks passed both backends; gains with full caching were only
1.3% CPU/0.6% GPU and partial coverage regressed, so native-copy remains default.
The shared file vector executor now reuses bounded packing scratch across storage
batches, preserving callback geometry, I/O, read-ahead ownership and peak admission.
Other callers keep the allocating wrapper. [Scratch-aware shared helper](distributed_vectors.go),
[32/64-bit allocation/layout/tail/error tests](streaming_vector_scratch_test.go),
[CPU/GPU integration evidence plan](../../experiments/streaming-vector-scratch/report.md).
No full-size runtime improvement is inferred from allocation reduction.


`BuildStreamingRangeManifest` publishes chunk metadata from an exact, full-digest-
checked byte stream; `NewStreamingRangeReader` verifies fetched chunks with one
bounded cache. `OpenStreamingCodeRanges` validates header/P constant and checks
field values on access. `PlanStreamingRangeClient` charges both reader caches/
digest metadata; `EncodeStreamingRanges` uses the existing numerical/output stages
with packed range input and `StreamingUpload` provisional writes/final commit.
No complete local sources/output copy, but private random-access workspace remains.
Local API checks, source binding/recovery and defaults remain. CPU/GPU range
integration passed95770; ordinary range/bounds/corruption/admission tests pass.
[Public API/usage and limits](../../docs/streaming-transport.md),
[range reader](streaming_ranges.go), [source sections](streaming_range_code.go),
[client/commit](streaming_range_client.go), [ordinary tests](streaming_ranges_test.go),
[CPU/GPU integration and local regression](../../experiments/streaming-range-client/report.md).
No storage-specific upload, unfinished numerical restart or secret permutation/masking.


Range integration95618 passed ordinary/race and local CPU/GPU fresh/recovery
checks, then stopped at a stale prefix guard requiring a message file. The guard
now accepts an active range source and preserves local inode alias/extent checks.
`TestStreamingRangePrefixAdmission` reaches metadata without native code, rejects
missing/wrong-shape sources and still rejects local aliases. Range arithmetic and
uploads remain unvalidated pending the bounded retry; local partials are verified
and retained. [Failure/correction](../../experiments/streaming-range-client/report.md#partial-result95618-and-correction).


95770 passed local/range CPU/GPU encoding and all source/write/commit faults;
[verified scope/resources](../../experiments/streaming-range-client/report.md#verified-result95770).
Optional `HTTPRangeSource` now supplies bounded synchronous range GETs with
request/parent deadlines, exact response bounds/encoding and optional ETag pin.
It reuses the verified chunk layer and owns no chunk buffer or retry/prefetch pool.
Caller owns HTTP transport memory/authentication. [Implementation](streaming_http.go),
[ordinary protocol/deadline/corruption tests](streaming_http_test.go),
[public usage and limits](../../docs/streaming-transport.md#http-range-input),
[CPU/GPU loopback integration and chunk-size probe](../../experiments/streaming-http-input/report.md).
Real loopback HTTP CPU/GPU encoding and six transport probes passed95786;
[verified evidence](../../experiments/streaming-http-input/report.md#verified-result95786). Public endpoints remain untested. Upload remains generic by user choice; no cloud dependency is introduced.


`RankStreamingRangeClientMemory`/`EncodeStreamingRangesWithBudget` now connect
shared memory/runtime ranking to actual range execution, accounting for both
reader caches, transport reserve and headroom. Available backend/layout variants
and cost estimates are explicit; unknown regions do not become zero-cost choices.
[Usage, timing boundaries and constraints](../../docs/streaming-transport.md#ram-and-runtime-selection),
[implementation](streaming_range_policy.go), [ordinary regressions](streaming_range_policy_test.go),
[CPU/GPU execution validation](../../experiments/streaming-range-policy/report.md).
No CLI/default promotion or full-size remote timing is implied.


Selected low/high RAM range execution **passed95805** on both backends;
[verified evidence](../../experiments/streaming-range-policy/report.md#verified-result95805).
`StreamingRangeRuntimeModel.Estimator` composes explicit local work,fetch/hash,
provisional Write and Commit costs for exact calibrated shapes,including pipeline
native cases. Zero required throughput and unknown configurations remain
uncalibrated. [Public model/units](../../docs/streaming-transport.md#explicit-component-forecasts),
[model source](streaming_range_model.go),
[ordinary tests](streaming_range_model_test.go),
[offline CPU/GPU replay](../../experiments/streaming-range-model/report.md).
No new numerical backend/default or full-size remote performance claim.

`PlanStreamingRangeInputTraffic` forecasts shared sequential source passes with
chunk rounding/padding/cache-boundary reuse without source I/O or domain arrays.
It excludes construction and assumes cold caches; retries/concurrent use remain
outside the forecast. [Source](streaming_range_traffic.go),
[read-pattern/large-header tests](streaming_range_traffic_test.go),
[usage and limits](../../docs/streaming-transport.md#explicit-component-forecasts).


`StreamingRangeClientConfig`/`NewStreamingRangeClient`/`ReadStreamingRangeClient`
bind budgets,explicit CPU/GPU variants,model/environment and revision to an
immutable application client with `Rank`/`Encode`. Strict bounded JSON support
adds no source/backend I/O or cloud protocol. [Usage/ownership](../../docs/streaming-transport.md#reusable-client-configuration),
[implementation](streaming_range_config.go), [tests](streaming_range_config_test.go).
Kernel RAM coverage is being extended through a [larger component curve](../../experiments/streaming-memory-spectrum/report.md),not another full-size encoding.


The larger RAM curve **passed96202**; [table/evidence](../../experiments/streaming-memory-spectrum/report.md#verified-result96202).
`StreamingTransformCalibration` imports independent serialized per-transform
CPU/GPU curves with exact geometry/environment and explicit boundary;it is not a
complete client forecast or native/pipeline-cache model. [Usage/limits](../../docs/streaming-transport.md#component-calibration-boundaries),
[source](streaming_transform_model.go), [tests](streaming_transform_model_test.go),
[reusable import](../../experiments/streaming-transform-calibration/report.md).


[Complete RAM-grid forecasts](../../experiments/streaming-complete-forecast/report.md)
reuse the public planner/ranker/configuration without numeric execution. Models
and native/serialized cache gains remain explicitly projected;45 opt-in configs
are reranked offline and do not change defaults. [Visible tables](../../docs/encoding-budget-forecasts.md).
The [coupled-cache test fixture](../../experiments/streaming-coupled-cache/report.md)
uses bounded real-field polynomial operators rather than a canonical Lift-RS
artifact;it never relaxes public source validation or claims protocol encoding.
Tiny direct-Go checks and resident-matrix references precede both backend profiles.


96875 verified both backends and refit the [conditional budget grid](../../docs/encoding-budget-forecasts.md).
Low-fraction native cache can regress;measured-width curves replace older s10
assumptions without changing library defaults. The shared coupled fixture now
supports selectable test-only case lists;[field17/boundary and order checks](../../experiments/streaming-coupled-s17/report.md)
reuse the same operator/oracle. No public admission or source contract is relaxed.

The offline [complete-forecast tool](../../experiments/streaming-complete-forecast/report.md#direct-field-and-combined-selection-update-stream-103)
can export combined CPU-only or CPU/GPU-available StreamingRangeClientConfig
examples for explicit16–128-GiB planning allowances and a private-disk cap. Use
--allow-projection-configs to opt in:these contain microbenchmark extrapolations,
not measured deployment calibration. They use the existing Rank/Encode API and
generic source/upload interfaces;planning requires no CUDA. Treat a model's
hardware/storage/transport assumptions as application inputs,not detected facts.

## Native CPU arithmetic selection

StreamingClientOptions.CPUArithmetic accepts portable or clmul for both CPU
execution and CUDA's remaining host work. Empty preserves existing build policy.
In an ordinary -tags liftrs_cpp build no special compiler flag is needed:

```go
if liftrs.StreamingCPUArithmeticAvailable("clmul") {
    options.CPUArithmetic = "clmul"
} else {
    options.CPUArithmetic = "portable"
}
```

Record the selected options and use matching cost cases. Planning does not probe
hardware;availability is separate and explicit clmul errors when unsupported.
Trusted model variants should include only locally available policies;cost keys
keep portable/clmul distinct. Matrix/tagger policy is immutable per owner,shared
numerical/source/output contracts unchanged. Ordinary planning needs no C++/CUDA;
CPU execution still uses the optional native build. CLI:-cpu-arithmetic portable
or-clmul. [Study and validation status](../../experiments/streaming-runtime-arithmetic/report.md).


The experimental [Taylor union snapshot](../../experiments/streaming-taylor-union/report.md)
retains the existing coalesced source representation through native CPU/GPU work,
using shared read/interval geometry and the existing arithmetic recurrence. It now has
explicit per-transform streaming-client options; packed defaults are unchanged.
Window CPU/GPU validation passed96918; coupled I/O/cache validation is pending. Counts from the [true-domain audit](../../experiments/streaming-taylor-transfer/report.md#verified-result96906)
are payload estimates, not measured encoding gains.


Union snapshots now have an explicit client selection:
`Options.Prefix.TaylorSnapshot` and `Options.Full.TaylorSnapshot` accept `"union"`
with coalesced reads; empty/`"packed"` retains the old path. The file adapter
borrows one compact live prefix per scheduler ticket and never sends unused
padding to the native callback. A consumed or failed snapshot cannot be replayed.
CPU/GPU adapters share the existing source ordering and arithmetic; missing union
callbacks are rejected before private-file mutation. No domain/extra persistent
payload allocation is added. Existing staging admission remains unchanged.
[CLI/API usage and limits](../../docs/streaming-client.md#explicit-taylor-snapshot-selection),
[paired I/O/cache validation](../../experiments/streaming-union-client/report.md).


The shared client now exposes `Options.FieldCodec` / `-field-codec` for Go,
native-both and native-decode/Go-encode conversion of five-byte private FFT words.
Both CPU/GPU use one codec factory; ordinary planning/recovery stays CUDA/native
free, and Go remains the default. Narrower byte fields keep generic conversion.
Input artifacts and canonical packed output are unchanged. Existing buffer/device/
disk admission is retained. [Usage and evidence](../../docs/streaming-client.md#explicit-private-field-codec-selection),
[focused integration validation](../../experiments/streaming-codec-client/report.md).


`SelectStreamingRangeClient` compares trusted calibrated configurations under a
current RAM/headroom/transport/disk budget while retaining their previous principal
caps and explicit compute/mode flags. The chosen immutable client uses those same
settings for Rank/Encode. Ordinary planning needs no native backend or CUDA;
CPU encoding retains its existing native build,optional GPU remains explicit.
[API example and limits](../../docs/streaming-transport.md#retaining-known-fitting-configurations),
[selection implementation](streaming_range_selection.go),
[CPU/GPU validation](../../experiments/streaming-config-selection/report.md).
