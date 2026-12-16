# Encoding scaling study

The [encoding scaling reference](encoding-status.md) is the maintained source for
preprocessing and CPU/GPU results, memory/runtime estimates and multi-GPU capacity.
The performance goal is **reasonable performance through s=18 inclusive** on
the HPC system; retain **s=19–20 as exploratory targets**. Update its tables with every
relevant result or design change. Current standalone mathematical encoding is
validated through s17 on resident CPU reuse and four-H200 resident GPU reuse,
with complete canonical/packed hash agreement (76645/76706). Other wider modes remain unvalidated. Numerical
latency targets and larger experiment budgets still require agreement.

**Current checkpoint (2026-12-05): full s18 preprocessing passed85695** on
16 H200s across8 HPC nodes. Recovered-discovery allocation wall time was
80 h41 min43 s, maximum reported RSS129.573 GiB/worker; final payloads889.446 GiB.
[Verified result](../experiments/distributed-s18-full-preprocessing/report.md#verified-full-s18-result85695-scaling-203).
All s18 database encoding modes remain unrun. **Current next step:** the
[low-memory streaming client](#low-memory-streaming-client-plan-scaling-205),
prioritizing CPU/local SSD under a laptop memory budget; GPU remains optional.
**Current focus (2026-12-14):** implement the
[RAM-budget-driven executor and calibration plan](streaming-optimization.md#ram-budget-driven-execution-stream-083).
Complete low-memory s17 CPU94945/audit95009 and GPU94946/audit94972 are verified;
full s18 encoding remains unrun. Explicit bounded intermediate RAM retention is
implemented in the shared CPU/GPU executor; first component curve95050 passed.
Shared planning now offers feasible retention sizes;larger two-width95052 calibration
passed,with full-size results unchanged. Runtime ranking under explicit RAM/headroom
is implemented with a supplied complete-cost estimator;calibrated full-size
models remain future work. Optional versioned model-based CLI selection is now
implemented;small CPU/GPU composition validation95580 passed. Independent phase
retention and exact historical full-run anchors extend candidate coverage without
new full-size runs;larger-memory curves remain uncalibrated.
Use microbenchmarks to choose across the memory/runtime spectrum rather than full
encoding at every point. The proposed full s16 schedule comparison is deferred.
Automatic fastest selection under a total client RAM limit remains future work.
Provisional s18 goals remain GPU-assisted at most24 hours (stretch12),CPU-only at
most4 days (stretch48 hours),with16 GiB client RAM and optional bounded GPU memory.
These are goals,not measurements or resource admission. Preserve native arithmetic
optimization and explicit tile/vector/fusion controls as independent cost choices.

**Execution priority (STREAM-088):** shared persistent coefficient RAM is now
implemented,with focused CPU/GPU component validation pending. Native RAM values
and streamed source/sink integration follow;selector calibration must support this
execution work rather than replace it. [Active execution plan](streaming-optimization.md#execution-priority-persistent-workspace-and-native-ram-stream-088).

Retain CPU and optional GPU client encoding paths and independent correctness
references. Delegated preprocessing targets the fastest measured server execution;
it has no local-hardware or CPU-only fallback requirement. CPU/GPU/language
boundaries are open; preserve useful Go references and verified caches. Preserve the information set and canonical field/grid representation.
The sections below retain the study's chronological plans and evidence, including
the laptop s≤15 checkpoint and [larger-host handoff](development-handoff.md).
Use the reference for current status and the
[current memory-route status](#current-memory-route-status) for implementation work.

Throughout, q=2^s, m=2, N=q² and K is the code's message dimension. Resource
figures describe **one field-element database encoded under one code**. Encoding
an application layout can invoke several such encodings and reuse code-only setup.

## Current execution plan for s17

The [resident CPU and four-H200 client baselines](encoding-status.md#aim-for-s17)
now both pass at s17; current scaling work targets the remaining s18 memory gates. **Server preprocessing proceeds GPU-first**: implement and
validate resident width-selected multi-GPU preparation, using CPU arithmetic as
a reference. Do not prioritize a full CPU preprocessing launch.
The table-gap batch and full s17 runs have reviewed results in the maintained
reference. Continue with the s18 prototypes below; hand off new long jobs until
the user's completion ping. Preserve
s≤16 CPU/GPU paths and code-cache compatibility throughout.

| Step | Work and acceptance gate | Status |
|---|---|---|
| 1. Width audit and scalar reference | Inventory coordinates, counts, field values and narrowing boundaries. Establish uint64 packed extension arithmetic through s20 against an independent oracle and s≤16 coordinate ordering, without a full-domain allocation | Scalar reference validated: job74290; width audit continues |
| 2. Native CPU arithmetic and transforms | Port extension kernels/plans to uint64 while retaining uint32 base inputs/outputs. Compare small dense/Go/native cases, >32-bit boundary witnesses, sanitizer checks and s16 regressions; measure kernel overhead before whole-run forecasts | Bounded wide interface/matrix/oracle/race/sanitizer/CPU regressions validated (74330); Complete wide CPU integration passes bounded job74412; CPU schedule/modules deduplicated; bounded correctness passes74448, small setup regression flagged; then larger kernel calibration |
| 3. Representation and reusable code data | Extend coordinates/counts/cache formats and loaders explicitly. Keep old32-bit artifacts readable; reject truncation, unsupported widths and incompatible specifications. Verify hashes and round trips; preserve existing caches | Bounded format/loader/stream verification and shared Go/CPU regressions passed (74396); Native data integration passes bounded job74412; genuine s17 cache verified in75832 |
| 4. GPU s17 preprocessing | Implement width-selected GPU classification, roots, transforms/products and same-node resident peer shards; reuse shared sampling/polynomial flow. Validate independent small/wide cases, peer visibility and communication, then exact K/identities and reviewed full-size budgets | **Full HPC run75832 passed**; 348.393 GiB sampled RSS, 9 h 58 min 38 s resumed worker plus prior discovery |
| 5. First full CPU baseline | Prefer resident reuse (~427GiB principal arrays) on one large-RAM node when the admitted budget fits. Validate systematic values, independent curves, hashes and34GiB packed output; separately measure code loading, encoding, packing, verification and peaks | **Full HPC run76645 passed**; 1 h 45 min 11.087 s encoding, 427.845 GiB sampled RSS, verified34 GiB packed output |
| 6. Multi-GPU prototype and selection | Partition same-node arithmetic across GPUs; measure transfers, topology and synchronization. Compare fast-layout streamed constants (~256GiB aggregate/two-card capacity floor) with resident reuse (~398GiB/three-card floor), including all host/device lifetimes and headroom | Bounded resident1/2/4GPU integration passed76426; full four-H200 resident baseline passed76706. Other full-size card counts and streamed/compact modes remain separate |
| 7. Full GPU comparison | Validate exact canonical/packed agreement with the CPU baseline and independently check correctness. Compare complete measured latency and deployment cost; keep CPU available without CUDA | **Full retry76706 passed**,7 min14.930 s encoding,221.591 GiB sampled RSS,398.463 GiB device-owned; CPU canonical/packed hashes match. Observed14.51× encoding-stage ratio, not controlled end-to-end speedup;76646 remains historical guard failure |
| 8. Progress toward s18 | Recompute preprocessing/encoding/communication capacities using measurements, then select same-node versus multi-node or memory-saving designs. Retain s19–20 exploratory rows | **Active:** exact s18 K verified76647; bounded spectrum76704 and complete export76710 passed. Bounded host-backed transform and split product76756 passed; measured penalties are recorded in the [memory plan](#s18-preprocessing-memory-design-and-comparison-scaling-096). Route comparison completed (SCALING-105): [four-node distributed host/root/GPU design recommended](../experiments/s18-preprocessing-routes/report.md); distributed prototyping selected; two-node host exchange77127 and bounded root-worker77148 and matched subset-validation77213 passed; explicit sorted membership improves measured sparse workers; GPU/four-node communication and complete runtimes unknown |

For preprocessing, choose the fastest measured complete server workflow within
agreed budgets; GPU and multi-GPU requirements are acceptable. GPU count is a
performance parameter, not a fixed two-card target or the minimum needed to fit.
Compare1/2/4 GPUs on one node, then larger/multi-node groups where useful. Select
using complete discovery/preparation/verification/persistence latency and setup,
host memory, communication and I/O costs. A faster kernel alone is insufficient.
The initial two-GPU validation budget is a bounded experiment, not a design cap.
A CPU-only preprocessing fallback is not an acceptance requirement. Existing s16 preparation
already uses GPU products and the spectrum transform, while saved support is
loaded and host root/small-product/assembly/persistence work remains Go. Its
2h20m15s measured preparation excludes original support discovery; see the
[phase report](../experiments/gpu-preparation/report.md#completed-actual-preparation).
The s17 port must cover discovery and preparation, not just encoding kernels.
Measure transfers, identity checks and saving as part of full setup cost. This
clarification does not authorize larger allocations or remove CPU-only clients.

Steps1–3 are implementation prerequisites, not authorization for larger allocations.
Any validation expected to exceed30seconds is submitted and handed off. Mode
combinations remain candidates where a real memory constraint justifies them;
they do not block a faster CPU baseline if it fits. Host-backed GPU and disk-backed
CPU remain optional fallback routes with explicit transfer/I/O/runtime penalties.
Unknown preprocessing peak and multi-GPU communication are separate gates. Update
[the maintained reference](encoding-status.md) after every relevant measured result.

Initial audit: the common component-field implementation already supports s2–20;
`orbitField`, `OrbitBasis` coordinates, transform/preprocessing arrays, native
C/Go bindings and CUDA descriptions still use32-bit packed extension values.
Count headers alone were widened earlier and do not solve34-bit arithmetic.
The [scalar-port experiment](../experiments/s17-arithmetic/report.md) starts step1
with a private64-bit packed adapter. Job74290 passes independent scalar and
legacy-ordering checks through s20; source/binary/evidence hashes reconcile.
This clears the scalar gate for native CPU work, without raising encoder limits.
The [native kernel prototype](../experiments/s17-native/report.md) shares recursion
across32/64-bit types. Job74295 passes120 optimized and120 sanitizer cases,
independent fixtures/oracles and shared CPU regressions;410 source files and all
recorded cache/evidence hashes reconcile. Next are wide interfaces/ownership and
parallel matrix execution; the [interface/matrix prototype](../experiments/s17-matrix/report.md)
passes corrected job74330 after the first harness cwd failure. Wide interfaces,
small independent matrix oracles,32K/64K parallel Taylor, lifetime race,112 direct C
optimized/112 sanitized matrix cases and shared/legacy CPU regressions all pass.
All421 source files and31 evidence/10 cache digests reconcile. Next extend explicit
wide code-data formats/loaders and preprocessing integration. The
[code-data prototype](../experiments/s17-code-data/report.md) now implements
explicit width/field metadata, old-byte compatibility, resident caps and streaming
verification; job74396 passes bounded legacy/header/slot and Go/CPU regressions,
with426 source/13 evidence/2 binary identities reconciled. A genuine s17 cache,
preprocessing proof remain. The [complete wide CPU schedule](../experiments/s17-encoding/report.md)
now consumes loaded data explicitly; bounded validation passes job74412
(438 source/24 evidence/18 cache identities reconciled). The [CPU implementation](cpu-encoding.md) now shares the native
online sequence, arithmetic/scatter, file I/O and output helpers, while retaining
width/memory-specific adapters and existing APIs/defaults.
[Cross-mode/sanitizer and matched timing validation](../experiments/cpu-encoding-modules/report.md)
is pending before further wide preprocessing integration. It retains
the ~427GiB s17 principal model, including 8N-byte output backing, without an
extra output array or compaction pass. No full-size budget is admitted. Larger kernel calibration precedes
runtime forecasts or full-run admission. Full s17 encoding is
still unimplemented; no full-encoding memory/time cell changes from these checks.

## Five-step plan

| Step | Work | Required output | Status |
|---|---|---|---|
| 1. Resource accounting | Audit arrays, lifetimes, widths, accesses and preprocessing/output costs at s=13..20 | Source-linked inventory and reproducible analytical model | Complete: source audit/model |
| 2. Execution designs | Compare blocked in-memory and external-memory transforms/products, selective preprocessing and spectrum choices | Concrete candidates, cost models and explicit unresolved dependencies | Complete: candidates/gates |
| 3. Focused prototypes | Implement uncertain operations at manageable sizes under constrained RAM; compare with the existing code | Verified decompositions and measured memory/I/O, not just timings | Prototype round complete; performance gates open |
| 4. Local calibration | Measure useful-core scaling, sustained storage and compute/I/O overlap; assess GPU suitability | Calibrated resource model and reasons for any larger hardware test | Bounded local calibration complete; sustained/integrated gates open |
| 5. Design selection | Select from measured evidence; integrate and validate progressively at s=13,14,15 when budgets permit | Canonical outputs, measured resource use and next hardware recommendation | Local s=13/14/15 CPU integration complete; larger-memory design gates open |

The first local feasibility target, s=15, is demonstrated on the 48 GiB host.
The design must still account for s=16..20.
No runtime/RAM/disk budget is increased by this plan. Agree numerical budgets
before larger runs. Reuse comparable baseline results, durable preprocessing and
profiles. Keep setup, cache loading, database encoding, output and validation
separate. Measure temporary storage and bytes transferred as well as peak memory.

The initial local study justified its prototype designs. The current scaling
objective extends performance work through s18; s19–20 remain exploratory rather
than required implementation milestones. See the maintained reference above.

## Current step: larger-memory preparation efficiency

The verified s15 checkpoint and Linux cached baseline remain the starting point.
The first full s16 attempt completed discovery but was stopped because preparation
progress exceeded its budget. Support is retained; see the
[stop report](../experiments/hpc-s16/report.md). Private base-field lookup now
improves complete s10 preparation by 1.56× and the measured s16 leaf kernel by
3.55×; see the [matched comparison](../experiments/preparation-arithmetic/report.md).
Full s16 preparation now completes in the actual GPU-assisted run below; s16
database encoding remains unverified. Expand the current
design-selection/scaling step with these sub-steps:

1. **Targeted profile.** Separate root generation, small polynomial products and
   larger native convolution/transform work. Use bounded s16 kernels and existing
   complete smaller-run profiles; sample saved s16 support without repeating
   discovery. Retain exact sources, checksums, CPU profiles, stage clocks and RSS.
   A partial kernel profile cannot establish the full s16 stage proportions.
2. **Specialized CPU kernels.** Compare reduced Go dispatch overhead and native
   C++ small-product loops with the lookup baseline. Preserve the field basis,
   exact coefficients and full identity/output checks.
3. **Bounded parallel batches.** Evaluate independent root/factor batches on
   multiple CPU cores, accounting for per-worker buffers and coordinated merges.
   Do not share the current single-caller convolution workspace across workers.
4. **Root-generation reuse.** Test cheaper powers/inverses and reuse between
   sorted exponents, verifying every generated factor against the current method.
5. **Matched GPU trials.** Verify an available GPU allocation/toolchain, then
   compare batched root/product and transform kernels against CPU alternatives.
   Include device setup, allocation, transfers, synchronization, reusable state
   and complete pipeline effects; record device memory and deployment requirements.
   GPU benefit is unmeasured and is not assumed from hardware specifications.
   Retain a practical CPU path; no backend or ordering is settled in advance.
6. **Select and admit.** Choose from kernel and complete smaller-code evidence,
   then measure a bounded integrated s16 preparation interval using reviewed saved
   support provenance. Reassess time/RAM/I/O budgets before another full run;
   preserve preprocessing/profiles and publish no full-feasibility claim early.

Sub-step 1 now passes in the [targeted profile](../experiments/preparation-profile/report.md):
sampled Go leaf/merge work and native transforms remain distinct opportunities.
Sub-step 2 now has [CPU kernel and crossover results](../experiments/preparation-kernels/report.md):
direct private Go leaf loops are integrated and full smaller-code checks pass.
Global cutoff remains unchanged; optimal choices depend on field/shape/workers.
Root generation was smaller than product work in this
sample, so defer sub-step 4 until product improvements are checked unless later
integrated evidence changes the ranking. The GPU tile results below justify a
complete-transform comparison; benefit for that full operation remains unmeasured.
Later sub-steps can be
reordered or omitted with recorded measurement-based reasons.
Initial profiling budget: one CPU-only Slurm job,
four cores, 16 GiB requested, 12 GiB sampled process-group RSS guard, 30-minute
allocation and 25-minute controller deadline. Cap representative convolution
buffers at 2^22 points and sampled support at 65,536 exponents. No full s16
executor allocation, discovery, or preparation is part of that job. GPU trials
need a separate explicit device/workload budget recorded before submission.

### Next comparisons: CPU products and GPU transform tiles

The targeted profile supports these concrete comparisons within sub-steps 2/5:

1. Measure lookup-specialized Go versus native C++ polynomial loops with the
   same deterministic coefficients and exact output comparison. Sweep the
   existing Go/native-transform cutoff on representative s16 product sizes;
   include allocation, plan setup and complete smaller-code checks before choosing
   a production setting. Keep generic arithmetic as the correctness reference.
2. Validate one available GPU and its compiler/driver. Prototype batched affine
   transform tiles over the existing packed extension field, matched exactly to
   native CPU tiles. Sweep tile sizes and total buffer sizes up to 2^22 values;
   separately measure initialization, reusable tables/buffers, host/device copies,
   forward/inverse kernels, synchronization and complete transfer-inclusive calls.
   These tiles are components of the larger transforms, not a full GPU matrix/
   Taylor backend. Report that scope even if the kernel is faster.
3. Use both results to choose the next integration. GPU tile gains alone do not
   justify moving the full pipeline or predict full s16 runtime. If the GPU
   prototype loses, report its algorithm/layout limitations rather than treating
   the result as a limit on other GPU implementations.

Trial budget per job: four CPU cores, 16 GiB requested RAM, 12 GiB sampled process
RSS guard, 30-minute Slurm allocation and 25-minute controller deadline. GPU trial
requests one device and caps explicit device allocations at 512 MiB. Keep all
large-code caches intact and retain generated fixtures/profiles/binaries outside
Git with checksums. No full s16 run is included. CPU and GPU experiments can run
independently under these per-job bounds; log every attempt and any correction.

### Completed comparison checkpoint and next integration

The CPU trials pass specialized Go/C++ kernels and three cutoff settings in
complete s10 codes. Direct private Go leaf loops are selected; they avoid adding
a native-call API. The unchanged cutoff still needs wider field/shape calibration.
The [GPU tile trials](../experiments/gpu-transform-tiles/report.md) also pass all
exact forward/inverse comparisons. On one H200 NVL, warmed transfer-inclusive
tiles at 2^22 values are 19–25× faster than the four-core CPU reference using the
same lookup arithmetic. Context initialization is separate; no whole-encoder
speedup is inferred. This completes the initial component trial in sub-step 5.

The composition checkpoint covers matrix/Taylor conversion, transposes and
persistent buffers. It measures complete transforms and smaller-code preparation
against the improved CPU path, including setup, transfers and CPU core scaling.
Checks cover row and arbitrary column bases, canonical outputs, memory ownership
and repeated calls. Its acceptance work is:

1. Compose canonical row tiles and arbitrary-basis column tiles with exact
   h-adic Taylor conversion and transposes. Verify independent small Horner
   outputs, complete native CPU outputs and forward/inverse round trips.
2. Own tables/plans and device workspace once per executor. Keep buffers resident
   across forward/product/inverse sequences where possible, with explicit
   ownership and no retained Go input pointers. Repeated calls must not reuse
   stale values. Reject shapes outside the admitted bound.
3. Measure complete transforms and resident convolution against 4/16-core CPU
   references, including initialization, plan preparation, transfers, staging,
   synchronization and memory. Preserve per-stage diagnostic timings/profiles.
4. Connect the experimental executor to complete s10 preprocessing/encoding with
   the existing exact identity, systematic, curve, output-hash and readback checks.
   Compare CPU and GPU-assisted runs and fresh cache use; leave ordinary CPU
   constructors available. Record CPU/GPU boundaries and all remaining transfers.
5. Select the next integration from complete pipeline evidence. A full s16 attempt
   requires a separate reviewed budget/provenance decision after these checks;
   tile or transform gains alone do not establish its runtime or feasibility.

Initial composition budget per job: one GPU, 16 CPU cores for 4/16-core comparisons,
16 GiB host RAM requested, 12 GiB sampled process RSS guard, 512 MiB explicitly
allocated device buffers/tables, 30-minute allocation/25-minute controller deadline,
and at most 2^22 transform values. CUDA driver/context memory is separate from
explicit buffers and must be reported. Preserve caches, source/binary hashes and
all attempts; no full s16 discovery/preparation is included.
The [composition experiment](../experiments/gpu-matrix/report.md) now passes items
1–4 and supplies the selection evidence for item 5: complete forward/inverse
transforms, arbitrary column bases, persistent buffers, resident convolution,
independent small Horner/Taylor checks, small CUDA memcheck and exact full s10
preparation/cached outputs. At 2^22 values, complete forward transform time is
0.137 s versus 0.760 s on 16 CPU cores; resident convolution is 0.379 s versus
2.737 s. GPU-assisted s10 preparation is 2.719 s versus 6.806 s, while complete
worker observations including setup/checks/I/O are 6.790 s versus 10.743 s.
These instrumented measurements apply to one H200 NVL, not consumer GPUs or full
s16. The default CPU constructors and complete CPU online encoding remain intact.

The [resident integration](../experiments/gpu-products/report.md) now passes
arbitrary/unequal operands, low prefixes, padding, overlap-add, old-library
compatibility, CUDA memcheck and complete smaller pipelines. At the same cutoff,
s10 preparation falls from2.735 to2.400 s; cutoff1024 measures1.528 s versus
6.647 s CPU. Default CPU constructors and the global cutoff are unchanged.

The [bounded s16 measurement](../experiments/s16-resident-intervals/report.md)
also passes exact partial products. Two consecutive2^19-position root-product
intervals total36.691 s on the current CPU path,20.205 s resident at cutoff1024,
or17.267 s at4096. The latter is2.12× faster for this early work; artificial
partial finalization is separate. The census captures exact root-batch degrees
and a logical later-operation inventory without rediscovery or large allocations.

Next estimation gate: later reciprocal/identity/spectrum need transforms up to
2^32 points, outside the measured/admitted2^22 CUDA prototype cap. Extend and test
the private domain count/17-level row metadata or select a validated blocked
alternative, record its memory/workload budget, then measure representative later
sizes and test extrapolation across scales. The existing C ABI call lengths are
already size_t and field values remain uint32. This limit is not evidence that
the hardware cannot fit s16; no whole-run speedup or deadline is inferred yet.
Keep CPU batch/root alternatives eligible as profiles change. Full s16 readmission
still needs a separate budget/provenance decision; do not start it automatically.

Proceed in this order:

1. Extend private GPU plan counts through 2^32 and row descriptions through
   17 levels. Keep field values at 32 bits, reject unsupported shapes, and retain
   old-library compatibility. Test the full-domain description without allocating
   a full-domain workspace.
2. Review workspace growth and peak allocation, including temporary replacement
   buffers, tables/plans and separate driver overhead. Compare contiguous device
   execution with a bounded-block alternative before requesting larger budgets.
3. Validate and measure progressively larger forward/inverse transforms and
   resident products against CPU/reference outputs. Initially retain the existing
   512 MiB explicit device, 12 GiB RSS and 25-minute controller limits; any shape
   increase must fit those bounds or have a new recorded budget before submission.
4. Combine measured scaling with the exact s16 operation inventory, CPU root work,
   reusable setup, memory and I/O. Report an estimate with its unmeasured portions
   and uncertainty; a full s16 run remains a separate admission decision.

Gate1 and the initial bounded portion of gates2/3 now pass in the
[GPU scaling experiment](../experiments/gpu-scaling/report.md): versioned2^32
counts,17 row levels, allocation-free metadata validation and exact CPU/GPU
operations through2^25. Per-engine limits preserve the512 MiB cap. Releasing old
workspace before growth admits384 MiB array payload at2^25 without replacement
buffer overlap. The full-domain contiguous payload model is48 GiB for three
arrays; this excludes tables/plans/context and host arrays. The remaining choice
is a larger explicitly budgeted contiguous test or a validated blocked schedule.
Neither full-domain execution nor the whole-run estimate is complete.
User approved the next bounded increment:2^26..2^28 points,4 GiB explicit
device cap,16 GiB host request/12 GiB sampled RSS,one GPU/16 CPUs,30-minute
allocation/25-minute controller. This admits only that operation sweep, retaining
all output checks/profiles and resource guards; full s16 remains separate.
The approved sweep now passes: at2^28, GPU forward2.651 s vs16-core native
CPU65.114 s, inverse2.533 s and resident product6.669 s. Exact full-array checks
pass. Explicit device peak3.001 GiB and sampled process RSS4.141 GiB remain under
the approved bounds. See the scaling report for CPU-product methodology and
provenance. Four doublings remain to2^32; review the next device/host/time budget
and validation schedule before submitting another increment. Full preparation
speedup remains unmeasured.

User selected the [actual guarded preparation](../experiments/gpu-preparation/report.md)
instead of further synthetic sweeps. Reuse saved s16 support, integrate full-domain
resident products/spectrum, validate complete smaller preparation plus normalized
root checkpoint replay, then launch preparation-only under one GPU/32 CPUs,
256 GiB host request/224 GiB sampled RSS,128 GiB Go soft target,64 GiB explicit
device cap,64 GiB new cache/128 GiB scratch and a24-hour allocation (23.5-hour
controller/23-hour worker). These limits are for the actual attempt; they are not
a runtime forecast. Preserve profiles and completed stages; stop after constants
are saved. Full s16 completion and database encoding remain separate outcomes.

## Step 1: resource accounting

The [reproducible model](../experiments/encoding-resources/report.md) audits the
current code at revision f2aedf8. It counts array payloads and selected schedules;
it does not predict peak RSS or new encoding times. K is verified at s=13 and
Monte Carlo estimated at s=14..20. N=2^(2s). Current slots are four-byte field
values and eight-byte Go support indices. Model rows above s=16 use eight-byte
packed extension values; that backend does not exist yet.

The current cyclic encoder computes `H=(P*M) mod X^K`, then `Y=G*H` and the
canonical codeword. M contains K input field elements. Code-only P and G satisfy
`P*G=1+X^(N-1)`; the cached spectrum is the additive transform of G. Omega is the
primitive extension-field element defining the systematic positions and final
coordinate mapping. These choices are shared by the baseline and candidate paths.

### Arrays and lifetimes

| Stage | Arrays retained or created | Access / lifetime |
|---|---|---|
| [Discovery](../encoding/liftrs-shared/orbit.go) | Good-monomial indices 8K bytes, sampled coefficients up to 4K, grid 4N, found flags N, column buffer 4q, eventual support 8K | Enumerates all N monomials; row transforms, gathered columns, full extension interpolation; may repeat samples. Exact K discovery remains required. |
| [Transform preparation](../encoding/liftrs-shared/orbit_fft.go) | Dense polynomial p and next, reaching 4(N/2+1)+4(N+1) bytes for the extension transform; retained constants/tables are small | Builds on discovery **and cache loading**. The last next polynomial is unused. Arrays are temporary; GC may retain earlier allocations. |
| [Cyclic preparation](../encoding/liftrs-shared/orbit.go) | K extension roots, full product tree, P of K+1 base coefficients, dividend N, G of N−K | The cyclic path needs only the product-tree root polynomial. The paper solver separately needs its full tree. |
| [Product tree/division](../encoding/liftrs-shared/orbit_polynomial.go) | 2K−1 nodes; all tree polynomials; reversed dividend/divisor, reciprocal iterates, quotient, product and remainder; nested FFT buffers | The tree retains every level. Division allocates several long arrays; their capacities/GC overlap need stage measurements, so summing every allocation is not a valid peak bound. |
| Complete prepared encoder | P+G: 4(N+1); spectrum: 4N; support: 8K | Immutable, shared between databases. Total logical array payload: **8N+8K+4 bytes**, excluding small metadata and spare capacity. |
| [JSON loading](../encoding/liftrs-shared/orbit_artifact.go) | Original JSON, copied raw basis JSON, decoded arrays, rebuilt transform state and a support-validation map | Whole-file decoding and map construction. Serialized bytes and runtime memory are different quantities. |
| [Prefix H=P·M mod X^K](../encoding/liftrs-shared/orbit_product.go) | Input M: 4K; output H: 4K; two extension arrays of length L=nextpow2(2K−1) | Three transforms, one point product. L must fit the full convolution, even though only K coefficients are returned. Large products use overlap-add when needed. |
| [Cached G·H](../encoding/liftrs-shared/orbit.go) | y: 4N, shared generator spectrum | Two full transforms and one point product; spectrum read sequentially during multiplication. |
| Canonical output | word: 4N, alongside y until assembly completes | Reads y sequentially, writes word at powers of omega; accumulates parity at position zero. This is a large scatter, not sequential output. |
| [Native boundary](../encoding/liftrs-shared/cpp_encoder.go) | Small immutable plan; borrowed Go work arrays | Five transform calls at measured s=13, zero interface buffer copies. Native transforms allocate no database-sized scratch. |
| Packing / crypto | Packed output Ns/8; current benchmark uses bounded output buffers | Packing is separate from encoding. Large-scale masking, secret permutation and grouped-storage writing are not part of this mathematical-encoder benchmark. Their future I/O must not be omitted. |

The final assembly maps polynomial coefficient j to the canonical coordinate
omega^(j+1), with a parity value at zero. The [paper's information set](../paper.pdf#page=31)
and [encoding steps](../paper.pdf#page=32) remain fixed. `SystematicPosition(j)`
needs no K-entry map. Storing only orbit order would instead require an efficient
inverse address map for arbitrary query points; a discrete-log lookup is not a
free replacement for canonical storage.

At that resource audit the bounded code/plan APIs stopped at s=13;
default complete/basis JSON loader limits are 64/2 MiB, and the retained-cache
benchmark uses an explicit 2 GiB read limit. They are API/harness constraints,
not mathematical memory bounds. A larger-size prototype needs reviewed format,
width and resource-limit changes rather than simply lifting the degree guard.

### Work and movement, beyond array sizes

Discovery performs N exact monomial tests; each sample performs 2q base-field
transforms of length q and one extension interpolation of length N. Root generation
currently performs K extension powers and inversions. Product construction has a
balanced tree of polynomial products, followed by Newton-based division and one
cached-generator transform. These costs remain even if buffers are on disk.

For one cached encoding, the principal transform work is three length-L transforms
for H and two length-N transforms for G·H. There are L+N pointwise extension
products, plus input validation, copies, field checks and N−1 orbit/scatter steps.
Current transforms include monomial-basis conversion and O(n log² n) arithmetic.
A smooth N-only forecast misses L's power-of-two jump, field-width changes,
cache effects and the output scatter. No new CPU-time prediction is made here.

### What changes the scaling assessment

1. **Setup currently allocates dense arrays to construct sparse constants.**
   S_(k+1)=S_k²+delta_k·S_k is linearized: only powers of two occur. Updating its
   nonzero coefficients directly can remove the N-sized setup arrays without
   changing field coordinates or transform output. The opt-in step-3 sparse
   constructor now verifies this; default constructors still use dense setup.
2. **The cyclic product tree retains information it will discard.** Logical tree
   coefficients satisfy C(1)=2 and C(K)=K+1+C(floor(K/2))+C(ceil(K/2)); node headers
   are 72 bytes on the laptop. At s=15, coefficients plus headers alone account for
   about **54 GiB**, excluding allocator/capacity overhead. A cyclic-specific
   consuming product builder can retain only a frontier; division scratch must
   also be bounded. Do not remove the tree from the paper reference solver.
3. **Cached online encoding does not read G or the support values.** It reads P,
   the spectrum, K, fields and the coordinate generator. A separately validated
   online plan can omit G/support, retaining the full artifact for provenance and
   independent verification. This needs an explicit API/artifact design; existing
   loaders and validation are not silently weakened. Step 3 now tests a minimal
   online plan and internal binary file; it has not selected a public file format.
4. **Domain widths and prefix padding have discontinuities.** s=16 needs wider
   cardinality/size accounting (N=2^32); s>=17 needs >32-bit packed extension
   elements. The s=20 point capacity gives L=N rather than N/2. At s=19 the Monte
   Carlo interval crosses K=N/4, so either prefix size is possible until K is exact.

| s | Current resident arrays | Principal current buffers | Proposed lean buffers | Packed online P+spectrum |
|---:|---:|---:|---:|---:|
| 13 | 0.59 GiB | 1.18 GiB | 0.88 GiB | 0.22 GiB |
| 14 | 2.38 GiB | 4.76 GiB | 3.57 GiB | 0.96 GiB |
| 15 | 9.62 GiB | 19.23 GiB | 14.42 GiB | 4.13 GiB |
| 16 | 38.85 GiB | 77.70 GiB | 58.28 GiB | 17.71 GiB |
| 20 | 14.08 TiB | 32.16 TiB | 27.12 TiB | 5.65 TiB |

These are **logical payload scenarios, not measured RAM or upper bounds**. The
lean scenario still keeps a separate canonical output array. JSON, support maps,
capacity slack, garbage retention, runtime and OS memory are excluded. Full tables
and formulas are in the [model report](../experiments/encoding-resources/report.md).
Measured s=13 loading/encoding RSS remains 2.26 GiB, above these payload counts;
first-use preparation peaked at 5.34 GiB. Earlier proportional RSS forecasts remain
historical estimates, not unavoidable memory requirements. The study improves
accounting; it does not establish that s=15 fits or how fast it will run.

Fixed-width packing of a full s=20 support/P/G/spectrum artifact is about 8.8 TiB;
a P+spectrum online artifact is still about 5.65 TiB. These are storage scenarios,
not compression lower bounds. Dense spectra are not moderately sized GitHub
artifacts. Small field/transform metadata can be public; huge optional caches need
separate storage/regeneration or exploitable structure. That distribution problem
is unresolved, and no public artifact-size budget is increased here.

## Step 2: execution designs

### A. Lean in-memory CPU path

Start from the current native transforms. Generate sparse transform constants;
build the cyclic root product without retaining all child trees; bound division
scratch. Replace whole-JSON online loading with a versioned sectioned binary plan,
loading only P and the cached spectrum. Reuse two prefix FFT workspaces and one
full convolution workspace; explicitly release/reuse allocations across stages.
Retain separate canonical output initially, so the design does not rely on a
free in-place permutation. Also test Frobenius-paired root factors: m=2 gives
orbits of length one or two under alpha -> alpha^q. A pair contributes
`X²+(alpha+alpha^q)X+alpha^(q+1)`, entirely over the base field; fixed roots give
linear factors. Their product is the same P before normalization. This derives
from the already-validated support closure, not a new code or information set.
It may reduce preparation work; its benefit and exact output require a prototype.

Generic division is another avoidable allocation source: since P[0]=1 and
P·G=1+X^(N−1), the first N−K coefficients of `1/P` are exactly G. A dedicated
Newton-series construction can omit the dense dividend and reversed-division
copies. It still needs bounded product scratch and independent verification of
P·G before publishing artifacts. Compare it with the current division in step 3;
this study has not changed preparation. Scalar arithmetic and output conventions stay unchanged.

For base-slot width b=4, extension width e and prefix length L, online resident
payload is R=b(K+1)+eN. The modeled principal schedule is the larger of
`R+2bK+2eL` (prefix) and `R+2bK+(e+b)N` (assembly). At s=15 this is about 14.42 GiB,
which makes a local prototype worth testing. Setup, allocator/GC and actual
lifetimes still need measurement. At s=16 the same schedule is about 58 GiB;
it does not fit the 48 GiB laptop simply by tuning arithmetic. A hybrid retaining
in-memory transforms but routing output to disk removes the full word array;
its principal payload is about 42 GiB at s=16, **before** routing buffers and runtime
overhead. This borderline option deserves measurement, not a claim of feasibility.
The designs are composable; disk output does not require disk-backed FFTs.

**Gate:** reproduce constants/artifacts/codewords and demonstrate bounded setup
and workspace use. This is the first local candidate, not a guaranteed solution.
The setup/format work is reusable in the other designs, limiting wasted effort.

### B. Tiled external-memory CPU path

Keep the same polynomial operations but replace whole-array transforms with an
exact matrix/tiled additive transform. Use bounded in-RAM tiles, explicit temporary
files and blocked transposes. Stream the generator-spectrum point product. The
prefix convolution requires the same treatment; fixing only the final N-transform
leaves a large 2L workspace. Product generation/division also need external-memory
schedules if preprocessing itself exceeds the host budget. Discovery also needs a
bounded tensor-evaluation/interpolation schedule and streamed support unions;
a fast online transform alone does not remove its N-sized grid/flags or exact
monomial enumeration. Preprocessing may run on a larger machine and be reused,
but that deployment cost must be reported separately.

A relevant construction is the general-basis Algorithm 1 in
[Samanta–Badakhshan–Gong, §III](https://arxiv.org/html/2608.20855v1#S3): Taylor
expansion in a subspace polynomial followed by column and row additive transforms.
Its arbitrary ordered basis avoids assuming our fields have a full Cantor basis.
An inverse, exact coordinate ordering, Taylor-expansion memory/I/O and file schedule
are now checked by the small Go matrix/Taylor/file prototype. The current native plan builder assumes the
canonical packed basis, and native Apply starts at zero; matrix subtransforms need
arbitrary ordered-basis/affine-offset plan semantics and validated output ordering.
A tile API alone is insufficient. The scalar-I/O correctness probe is not yet
a practical external-memory encoder. Its specialized Cantor timings do not
predict this implementation's speed.

[Bailey's external-memory FFT](https://www.davidhbailey.com/dhbpapers/fftq.pdf)
provides the hierarchical-transfer motivation. Its multiplicative FFT is not a
drop-in binary-field algorithm, and its small pass counts cannot be assumed for
our additive transform with monomial-basis conversion.

The current native recursion performs ordered polynomial division before recursive
half-transforms. Long-offset updates have dependencies. Merely mmap-ing that code,
or independently transforming arbitrary tiles, supplies neither a RAM bound nor
a correct blocked factorization. An exact decomposition is the central prototype.

Canonical output needs its own schedule: route `(local offset, value)` pairs into
bounded-fanout grid buckets, then reorder each in RAM and write contiguous output.
Use multiple partition levels if too many buckets/buffers would otherwise be
open. Four-byte local offsets require each final bucket to span at most 2^32
positions; intermediate larger buckets need wider offsets and more traffic.
An alternative is a measured in-place permutation; it must account for cycle
tracking, random accesses and index computation. Crypto/grouped output can later
compose routing stages only if mask/permutation semantics remain intact.

**Gate:** prove the forward/inverse and output mappings against the reference,
then measure actual file passes and scratch. With p read/write sweeps per
transform, the five-transform scenario transfers `2pe(3L+2N)` bytes, before point
products, routing, cache reads and other intermediates. p=2,4,8 in the model are
sensitivity choices, not measured or guaranteed pass counts. At s=15, p=4 gives
112 GiB of transform traffic; at s=20 it gives 320 TiB. At an assumed sustained
1 GiB/s, the latter alone takes 91 hours. Disk fit is not practical throughput.

### C. GPU tile executor for the same design

Use A's bounded buffers or B's proven decomposition; transfer batches of tiles
and overlap transfer/compute only when measurements justify it. Preserve the CPU
fallback and exact field representation. Device workspace is limited by the tile
budget; the host still needs a complete preprocessing/output schedule. A GPU does
not solve the tree, cache distribution or canonical scatter by itself.

Compare kernel time plus uploads/downloads and synchronization against CPU tile
execution. The laptop's integrated GPU shares memory; it does not add a separate
RAM pool. A discrete GPU may supply a different bandwidth/capacity balance, but
no vendor stack, GPU requirement or performance gain is selected in this study.

**Gate:** demonstrate that offload saves end-to-end time within generic deployment
constraints. GPU kernels wait until tile semantics and movement costs are known.

### Cache and hardware choices common to all candidates

The current uncached-G path already exists: `PrepareCyclic` retains P/G and
uses general overlap-add. At these catalogue sizes G has more than N/2 coefficients:
it is split into two chunks, costing three length-N and three length-N/2 transforms
for G·H, versus the cached path's two length-N transforms. A dedicated full-domain
convolution could instead use three length-N transforms, but that is a candidate,
not current behavior. Removing the spectrum shrinks persistent storage but can
increase workspace, compute and I/O; it is not automatically better. Compare cached, regenerated and disk-streamed
spectra by setup frequency and actual transfers. Never change the full-product
padding rule to save memory; it would alias high coefficients into H.

A larger shared-memory CPU server can validate a candidate once its resource model
is measured. Distributed HPC is not the starting design. Kernel speedups are
welcome where reusable, but do not select a hardware architecture or resume a
long tuning campaign before these memory and access dependencies are resolved.

### Handoff to step 3

The first focused probes should be:

1. Sparse constant generation and cyclic root-only/Frobenius-paired product construction versus
   existing constants and root polynomials; measure setup/division lifetimes.
2. An online-plan/workspace prototype under controlled RAM, retaining a normal
   canonical output array; validate full small codewords and existing hashes.
3. General-basis matrix forward/inverse transforms at several splits, including
   full and prefix products, followed by tiled canonical output routing. Count
   every byte read/written and temporary file before extrapolating larger cases.

The [step-3 probe report](../experiments/scaling-prototypes/report.md) now records
these prototypes and their measured limits. Sparse constants match through s=13
and setup alone is exercised at s=14/15. Root-only paired preparation, reciprocal
G and minimal binary online state preserve P/G/spectra/words on bounded fixtures.
A native reusable workspace matches the complete s=13 baseline hash in 153.37 s.
The matrix forward/inverse, disk convolution and canonical bucket routing are
correct on small cases; scalar I/O is not a practical external backend yet.

Steps 1–2 and this step-3 correctness/probe round are complete. Before extrapolating
or selecting hardware, implement blocked I/O for Taylor/column stages, measure
large preparation scratch/GC lifetimes and a minimal-loader-only process peak,
and port general-basis/affine tile semantics into native execution as needed.
The old default constructors remain unchanged. No s=14/15 encoding, public binary
format, RAM bound or full native external-memory encoder is claimed by that
prototype checkpoint. The following sections record subsequent calibration and
local integration; sustained storage and larger-size resource gates remain.


## Step 4: local calibration checkpoint

The [calibration report](../experiments/local-calibration/report.md) records three
repeat CPU/file/overlap tests and fresh-process resource observations. Independent
native tiles scale 6.87–6.99× at eight workers and 12.42–12.77× at sixteen, across
4 MiB and balanced-matrix-sized 32 KiB tiles. This does not establish parallel
speedup of complete encoding or generalized image-basis matrix stages.

MiB-sized transfers substantially reduce file-call overhead compared with 4 KiB
calls. F_NOCACHE is explicitly requested on the laptop, but the 256 MiB tests are
short filesystem/device-path calibrations, not sustained or durable-media
bandwidth promises. Simple one-compute-stage overlap gives no material improvement.
Retain this distinction before extrapolating the external-memory model.

Fresh s=10 preparation reduces peak process RSS from 78.4 to 50.6 MiB and measured
phase time from 12.00 to 8.80 s, preserving the exact complete prepared artifact.
Cumulative allocation grows, so scratch/GC improvements remain necessary. The
fresh minimal s=13 loader peaks at 623 MiB RSS in 1.01 s, without workspace/output;
its arrays occupy ~302 MiB and per-element decoding still creates temporary
allocations. Larger-size feasibility remains unmeasured.

The GPU inventory is recorded, with no available Metal compiler through xcrun and
no GPU benchmark or installation. CPU-first remains the preferred implementation
candidate on current hardware. Step 5 should combine bounded state, native
arbitrary-basis/affine tiles and parallel scheduling with blocked Taylor/transpose
I/O; improve minimal binary decoding, verify the combined s=13 path, and then
review budgets before larger runs. Longer storage qualification and integrated
parallel I/O remain gates when required by the chosen design. No HPC/GPU platform,
higher memory budget, worker default or additional supported field is selected.

## Parallel integration work item

Following step 4, implement these three steps before larger runs:

1. Extend C++ transforms to arbitrary ordered bases and affine offsets, preserving
   canonical field coordinates. Integrate the verified matrix decomposition with
   parallel row/column tiles, blocked transposes and Taylor conversion. Account
   for all scratch explicitly and make concurrency configurable.
2. Load the minimal P/spectrum plan with buffered binary decoding and reuse
   database workspaces. Keep artifact generation, validation and loading separate
   from database encoding; code preprocessing remains Go.
3. Check complete small codewords against existing references, then encode the
   retained s=13 fixture with profiles. Measure initialization, loading, encoding,
   output validation, process RSS and scratch separately. Compare to the retained
   153-second native baseline without repeating expensive preparation.

A 3–6× end-to-end improvement is an exploratory target, not a measured prediction.
Local s=14/15 runs follow only after this integration and a resource-budget review.
Larger commodity hosts and disk-backed intermediates remain subsequent options;
GPU offload depends on measured compute/movement costs. This work does not claim
that independent-tile speedups apply to the whole encoder.

### Parallel integration checkpoint

Expanded steps 1–3 above are complete for the opt-in in-memory path. The
[report](../experiments/parallel-encoding/report.md) records arbitrary-basis/affine
native transforms, reusable Taylor tables, blocked matrix transposes, explicit
workers and buffered minimal loading. Six full s=13 outputs match the retained
canonical hash. Profiled medians are 29.8/20.2 seconds at eight/sixteen workers;
whole-process peak RSS is 1.15 GiB. The historical serial native median is 153.4 s.

This validates a practical local CPU schedule through s=13. Extra transpose
scratch is counted, and no disk/GPU implementation or larger support is implied.
Large discovery/preparation remains a separate measured gate: proceed to s=14
under reviewed time/RAM/storage budgets before admitting s=15. For larger sizes,
retain the same mathematical/tile semantics with larger commodity hosts or bounded
file schedules as needed, rather than assuming all state fits the laptop.

## Measured s=14 checkpoint

The [profiled first-use experiment](../experiments/parallel-s14/report.md) completes
exact discovery (K=50,976,325 in 254.9 s), reusable sparse/paired preparation
(2,018.0 s), binary save/load and three full native encodings (median 90.53 s).
Every systematic symbol, 16 independent curves, repeat hashes and packed readback
pass. A fresh cached process gives 92.12 s and 4.59 GiB peak RSS, versus 13.73 GiB
for first use. Code-only support/P/G/spectrum total 2.19 GiB; the online file is
1.19 GiB. Profiles, native samples, constants and provenance are retained.

Default public discovery and JSON basis loaders stay at s≤13. Experimental
preprocessing and the minimal native path establish this s=14 evidence; they do
not add application/cryptographic execution or a disk backend. s=15 admission now
needs a budget based on preparation lifetimes as well as online memory. Do not
multiply retained first-use RSS and treat it as an unavoidable online requirement.

## Next step: complete C++ online encoding

**Implemented and validated** in the [native-online experiment](../experiments/native-online/report.md).
At that checkpoint, all seven cached s=14 words matched and peak RSS remained
about 4.59 GiB. Its paired runs gave a descriptive 6.3% time reduction, qualified
by clock discrepancies and host variance. The timing verification below now
provides a consistent comparison; the original measurements remain unchanged.

The recorded step before s=15 admission was to move the remaining database-dependent work into C++:
buffer preparation, pointwise field products and canonical output assembly.
Reuse the existing parallel Taylor transforms, fixed-constant maps, blocked
transposes and explicit workers. One coarse native call borrows pointer-free
input, preprocessing and workspace arrays; no database pointers are retained.
Discovery and reusable code preprocessing remain Go.

Validate identical full codewords against the Go path and small independent
references. Profile cached s=14 with the retained preprocessing, reporting setup,
interface/copy costs, encoding stages and fresh-process peak memory. Use this
complete native online baseline to choose further optimizations. Mathematical
encoding remains separate from cryptographic/application encoding.

## Timing verification before further tuning

The [timing experiment](../experiments/encoding-timing/report.md) brackets complete
encoding with the native stage clock and independently records Go/POSIX/wall
intervals, process CPU time and peak RSS. Short busy/sleep controls and small
encoding fixtures must pass before the cached s=14 comparison. Native stage sums
must fit their same-clock total. Three ordered pairs alternate native/hybrid
execution with identical inputs, workers and profiling, reusing one plan and
workspace; retain the first cold-workspace result and all later measurements.
The completed study has agreeing large-run clocks (within 0.376 ms) and matching
hashes. The first pair precedes/overlaps an observed battery-to-AC transition;
the two subsequent AC pairs give 84.47 s full C++ versus 94.55 s hybrid, about
10.7% less elapsed time with similar CPU cost and 4.59 GiB process peak RSS.
These are profiled, warm-workspace observations, not a universal speedup or a
historical root-cause diagnosis. Reuse this consistent baseline for further
measurements. Code discovery/preparation was not repeated; the next scaling
work remains the s=15 preparation-memory audit below.

## s=15 preparation-memory audit checkpoint

The [audit](../experiments/preparation-memory/report.md) is complete; no s=15
preparation or encoding was run and its guards remain unchanged. Source-based
simultaneous coefficient arrays are about 21.62 GiB, or 22.02 GiB with a support
capacity scenario. Cached online arrays are about 18.42 GiB. These are analytical
payloads using estimated K, not RSS bounds. Scaling s=14 RSS by four does not
establish a requirement for a larger machine.

Small layout measurements identify a projected 4.54–6.02 GiB validation map and a
4.65 GiB retained-factor scenario. Those objects belong to earlier phases and
must not all be added to the final FFT peak. A proposed membership bitset needs
128 MiB. The existing s=14 endpoint/CPU profiles do not measure in-stage live
heap, so they cannot establish that unchanged s=15 preparation fits the 32 GiB
RSS guard.

Compact support validation, bounded factor batches, private reusable FFT buffers
and fresh Newton-result reuse are now implemented. Small reference comparisons
pass. The [targeted s=14 checkpoint](../experiments/preparation-checkpoint/report.md)
passes complete P/G/spectrum digests from its retained basis. Diagnostic
preparation took 34m 32.5s, with 9.01 GiB process peak RSS and 5.42 GiB peak
reachable Go heap at checkpoints; reusable convolution buffers were released
before spectrum generation. Forced GC/profiling and loading the retained basis
change the measurement boundary from the historical run, so this is not a
controlled latency comparison. The live heap is consistent with the roughly
22 GiB s=15 principal-array model, but does not prove a 32 GiB RSS bound. Review
s=15 guards before launching; the 48 GiB host remains a plausible target.
HPC/GPU or external-memory work is not yet required by the evidence.

## Subsequent admission: s=15

1. Use the completed audit and diagnostic s=14 live-heap/RSS measurements to
   review s=15 time/RAM/storage limits. Online encoding suggests roughly 6–9
   minutes and 18–22 GiB RAM on the laptop; these remain planning estimates.
   Preparation has a roughly 22 GiB principal-array model plus runtime/native
   overhead. Neither multiplying historical RSS nor extrapolating live heap
   alone establishes its process RSS.
2. Retain the implemented compact membership, bounded factor batches and
   preparation-only scratch reuse. Full s=14 constants and small independent
   references pass; use the profiles to identify any additional memory change
   needed before admission. Make no change solely to fit proportional RSS.
3. Extend and test the experimental native/loader guards for s=15 (30-bit packed
   extension elements and N=2^30 still fit the current element representation).
   Review numerical time/RAM/storage limits before launching; retain checkpoint
   resume, profiling and sampled RSS guards.
4. Run exact discovery/preparation and three encodings, then one fresh cached
   process for online RSS. Persist constants/profiles and update evidence only
   after correctness checks. If live preparation exceeds the local budget, use
   the measured shortfall to choose bounded external memory or a larger commodity
   RAM machine. s=16+ architecture decisions follow those results.


### Local s=15 admission experiment

The [experiment](../experiments/parallel-s15/report.md) implements the next local
attempt: experimental preparation/native/loader guards allow s=15, while public
DiscoverOrbit remains at s≤13. Small-buffer 30-bit arithmetic, loader shape caps
and full suites must pass before launch. The run separates exact discovery,
reusable preparation, artifact persistence, three complete native encodings,
packed I/O and fresh-process cached execution. Preparation retains internal
heap checkpoints and diagnostic GC; encoding does not add forced internal GC.

Use a 24 GiB Go soft target, 32 GiB process RSS guard, 20 GiB new cache budget
and initially four hours of active compute. The current initial run has a
[user-authorized 5.5-hour override](../experiments/parallel-s15/report.md#live-time-guard-extension),
without restarting the worker or changing RAM/cache limits. The s=14 measurement suggests s=15 preparation
alone may exceed two hours; this extends time, not the memory limit. Low battery
pauses preserve running memory; completed stages persist across process restarts.
A guard stop is evidence of the encountered resource limit, not success or proof
that a larger commodity machine is required. Full results are now recorded in the completed checkpoint below.

The completed s=15 attempt [resumed after its manual sleep break](../experiments/parallel-s15/report.md#resumed-after-manual-break)
on the same worker, under a new active-time monitor. Break time is excluded from
the 5.5-hour budget. Do not rerun its resume command or resume the old fixed
monitors directly. Preparation latency must be labeled interrupted; later online
measurements remain a separate boundary.


## Completed local s=15 checkpoint and next step

The [first-use and cached runs](../experiments/parallel-s15/report.md) pass for
s=15,m=2,t=5, with exact K=216,914,047 and N=2^30. Three complete native encodings
take 391.35/393.19/396.48 s; fresh cached encoding takes 393.69 s and reproduces
the full output hash. Whole-process peaks are 20.55 GiB first use and 18.46 GiB
cached. All systematic positions, sampled independent curves and packed readback
pass. Reusable code files total about 8.81 GiB, with a 4.81 GiB minimal online
file. Profiles, exact sources and cache hashes remain retained outside Git.

This demonstrates this standalone configuration locally, completing the s=15
admission gate described above. Earlier resource models/forecasts remain historical
scenarios. Preparation spans a manual sleep pause; its raw elapsed time is not an
uninterrupted latency baseline. Public discovery defaults still stop at s≤13;
application-plan/cryptographic execution, TRL 5 acceptance and s≥16 remain open.

Next, design the s=16 memory schedule before another full run. Audit the retained
s=15 profiles and simultaneous buffers, then specify which arrays can be reused,
fused or processed in blocks. Address 2^32 cardinalities/indexing separately from
field-element width. Compare a bounded-RAM design with a larger commodity-RAM
baseline, including I/O and preprocessing costs; do not assume more kernel tuning
alone solves the memory gap. Validate any selected design against retained s=15
words/constants and small references before requesting a new large-run budget.


## Development moves to a larger-memory host

Local laptop development stops at s=15. The [development handoff](development-handoff.md)
is the continuation entry point: begin on a single shared-memory commodity CPU
node, provisionally 256 GiB RAM, validate the host/toolchain and transferred s=15
cache, then perform the s=16 audit above. The [destination receipt](../message-board/2026-11-09-1316-codex-orient-001-completed.md)
now verifies transferred reference data; [HPC setup](hpc-setup.md) records the
toolchain and scheduler inventory. A [cached CPU baseline](../experiments/hpc-cached-s15/report.md)
now passes full suites and s=15 output checks on a compute node. Larger s remains
unverified; the move does not select distributed
HPC or a GPU, change protocol scope or require every field to use specialized hardware.
Keep the generic local path and references intact, and retain all source-machine
caches/profiles until verified transfer. New host/job budgets replace laptop values
only after resource review; no additional large laptop run is planned.


## Actual GPU-assisted s16 preparation checkpoint

The [actual preparation report](../experiments/gpu-preparation/report.md) records
job72875 COMPLETED/0:0:2h20m15s preparation,46.0 s final persistence and2h24m15s
allocation elapsed. Saved support was reused; no rediscovery. Full P*G identity
passes, normalized P and final G/spectrum are retained. Sampled process RSS72.575
GiB and new cache35.430 GiB stay below the admitted guards. Large artifact hashes
were computed by the controller; source/log/metadata reconciliation passes.
No full-domain synthetic sweep was needed. Next is separately admitted cached
s16 database encoding and its output checks; do not restart preparation or launch
encoding automatically. A matched full CPU baseline/whole-run speedup, application
integration and TRL5 acceptance remain unverified.


## CPU encoding profile after preparation

The [cached s14 profile](../experiments/cpu-encoding-profile/report.md), job72955,
passes six full canonical hashes. Median encoding248.7/140.7/91.2 s at8/16/32
workers; Taylor49.9/40.9/38.9 s. At32 threads Taylor consumes42.7%, while rows and
columns/transposes scale much better. Prioritize within-block CPU Taylor
parallelism, using the validated gather algebra as a candidate and the current
recurrence as reference. Do not first optimize the small buffer/pointwise/assembly
stages from this evidence. No implementation selected or new job submitted;
s16 memory-pressure/encoding validation and GPU-online integration remain open.


### Current CPU step: parallelize inside Taylor blocks

1. Implement the two-pass gather decomposition in native C++: correct the low
   quotient coefficients from the untouched upper quotient, then compute the
   remainder. Reverse the pass order for inverse conversion. Preserve the
   existing recurrence as a one-worker/small-work reference, constant-product
   maps, field coordinates and caller-owned in-place storage.
2. Split coefficient ranges inside large blocks when independent block count
   underuses requested workers. Each destination must have exactly one writer;
   join workers between dependent passes. Avoid a full-size extra buffer and
   retain coarse block scheduling where it already offers enough parallelism.
3. Validate against independent sequential polynomial division, single-worker
   transforms, forward/inverse round trips and complete canonical codewords.
   Cover varied splits, sparse/dense lower terms, zero/one coefficients and
   multiple worker counts. Run sanitizer checks plus existing native suites.
4. Compare published recurrence and candidate in one CPU allocation at16/32
   workers with two complete cached s14 encodings per case. Retain code/data
   hashes, setup, CPU profiles, stage clocks, RSS and full output checks. Select
   from whole-encoding and Taylor timings, including any regressions or extra
   scheduling/memory cost; do not assume gather is faster on CPUs.
5. If accepted, update the implementation/docs and reassess one cached s16
   encoding under a separate reviewed memory/time budget. No GPU-online claim
   or s16 speedup follows from the smaller run.

Initial validation/comparison budget:one CPU-only32-core job,16 GiB requested
host RAM,12 GiB sampled process RSS,30-minute allocation/25-minute controller,
8 GiB new-cache cap. Existing preprocessing/profiles remain intact. Build old
and candidate from recorded exact sources; no discovery or preprocessing.
Submit once prepared, then hand off under rule8 and wait for the user's completion
ping before analysis or dependent work. The accepted comparison below closes
the smaller-code implementation gate; larger sizes retain their own validation gate.


CPU-023 implementation and correctness/comparison gates1–4 now pass in
[cpu-taylor](../experiments/cpu-taylor/report.md), job73099/taylor-01. Full suites,
independent Taylor/matrix tests, ASan/UBSan/TSAN and eight complete s14 hashes pass.
At16 workers encoding142.2 to118.5 s (1.20x), Taylor39.4 to15.4 s; at32 encoding
87.9 to61.0 s (1.44x), Taylor35.7 to8.8 s (4.07x). Other transform stages remain
close. Select the hybrid within-block schedule, preserving the recurrence for
one-worker/small/coarse-parallel cases. Gate5 remains: review budget and validate
one cached s16 encoding; do not assume this ratio at full size or launch it
automatically. No new job was submitted during result review.


User authorized [one cached s16 CPU encoding](../experiments/cached-s16-encoding/report.md)
after publishing the selected Taylor implementation. One32-worker/no-GPU job,
256 GiB host request/224 GiB sampled RSS,2-hour allocation/110-minute controller/
90-minute worker,16 GiB new-cache/scratch guards. Reuse verified actual-01 online
constants; focused native checks and tiny cached smoke precede full systematic/
curve/packed-readback checks. No code preparation or automatic second encoding.
The attempt now passes as recorded below; any further job must be handed off
under rule8 after submission.


## Completed cached s16 CPU encoding

[Encoding-01](../experiments/cached-s16-encoding/report.md), job73131, passes:
32 CPU workers/no GPU,20m52.503s encoding and34m53s job elapsed. All918,672,421
systematic positions,16 sampled independent curves and1027 packed readbacks pass.
Peak sampled RSS74.370 GiB, packed output8 GiB retained with hashes/profiles.
The accepted Taylor schedule now executes full s16; no matched old-code s16
speedup ratio or independent complete-reference word was measured. Stage costs
are rows44.1%, columns/transposes36.0%, Taylor16.0%; profiling alone does not pick
a new optimization. Source/log/metadata reconciliation passes, with the packed
digest taken from completed controller hashing rather than a fresh bulk reread.
One cached mathematical run closes this admission gate, not fresh-repeat equality,
application/cryptographic integration or TRL5. No further job is auto-launched.


## Completed step: optional primary CUDA client encoding

Retain CPU (Go/C++) and CUDA as peer client paths; preprocessing origin does not
select the client's encoding hardware. Promote reusable CUDA code to
encoding/liftrs-cuda, leaving historical experiment shims/provenance intact.
Share field/matrix/code data across backends without linking CUDA into ordinary
CPU builds or requiring liftrs_cpp for CUDA-only builds. Parameterize by s within
the current2..16 packed arithmetic bounds, with s16 as the full-size target.

1. Add WithCUDA to verified online plans, explicit library/device cap, owned
   resident code/workspace, serialization/Close and CPU-only unavailable behavior.
2. Keep all five transforms, products and canonical assembly resident between
   message upload and final word download; reuse code constants and buffers.
3. Validate across small s against independent Go and optional native CPU paths,
   repeated/zero/invalid inputs, error recovery and resource release. Preserve
   CPU-only/CGO-disabled builds, old GPU library compatibility and existing
   transform/preprocessing regressions. Record variable-time arithmetic limits.
4. Submit one bounded validation job (one GPU/16 CPUs,16 GiB host/12 GiB RSS,
   512 MiB explicit device,30-minute allocation/25-minute controller). Hand off
   under rule8; no dependent full run until the user's completion ping.
5. After validation, separately admit cached s16 GPU encoding against the retained
   CPU canonical/packed hashes. Account for persistent19.42 GiB code plus48 GiB
   arrays (~67.42 GiB total payload); provisionally96 GiB device cap and explicit
   host/time limits. Include setup/transfers/checks/reuse, and distinguish any
   historical CPU timing comparison from a matched allocation. No full run or
   speedup claim before admission and verified completion.

This is standalone mathematical client encoding, not full application/cryptographic
encoding or server-side query computation. CPU remains a maintained main path.

Validation job73243 passed (see the [report](../experiments/cuda-encoding/report.md)):
small independent Go matches, complete s10 repeats, build compatibility, race/vet,
historical matrix checks and zero CUDA memcheck errors/leaks. Steps1–4 are complete.
Step5 is admitted in the [full cached s16 runner](../experiments/cuda-s16-encoding/report.md):
one GPU/16 CPUs,96 GiB device cap,128 GiB requested host RAM/96 GiB RSS guard,
64 GiB Go soft limit,2-hour allocation/110-minute controller/90-minute worker.
It performs two same-message encodings through one session; no preprocessing or
CPU re-encoding. Full-size performance and output agreement are recorded below.


Step5 completed in job73257: [evidence](../experiments/cuda-s16-encoding/report.md)
passes full CPU canonical/packed hash agreement across both GPU calls. Encoding
85.954/60.216 s, reusable setup7.193 s, owned device67.423 GiB, host RSS39.024 GiB,
30m02s whole validation allocation. No guard tripped. The earlier32-thread CPU
encode was1252.503 s; ratios14.6–20.8x are historical, not matched benchmarks.
No next experiment is auto-launched. Runtime opportunities remain in matrix
row/column kernels, output-buffer/transfer reuse and packed writing. The next step
below prioritizes memory feasibility before standalone runtime tuning.
First-download overhead needs diagnosis before attributing its cause.
Application/cryptographic execution and TRL5 remain separate.


## Current step: memory optimization for s17

User priority: reduce memory requirements before further standalone runtime tuning.
Retain the verified s16 CPU/GPU encoders as baselines and maintained main paths.
Use the [capacity reference](encoding-status.md#hpc-capacity-and-feasibility)
when evaluating larger host memory and multiple GPUs/nodes. Their observed
availability does not authorize larger jobs; distributed execution needs its own
implementation, communication measurements and budget review.
Code parameters and output representation remain independent of backend choice.

The [catalogue](../pirconfig/configs_catalogue.json) estimates K3,870,933,765 for
s17,m2,t5; N=2^34 is exact. Relative to s16, N grows fourfold and internal field
values grow from32 to34 bits. A straightforward64-bit internal representation
therefore makes major arrays about eight times larger; base values still fit
uint32 and final packed output is34 GiB. The existing GPU layout would need
roughly530–550 GiB device memory plus220–260 GiB host RAM; the CPU path roughly
500–600 GiB host RAM including allowance for overhead. These are rough port
models, not measured peaks, memory bounds or admitted budgets. In particular,
current arithmetic does not support s17 and this layout exceeds the measured
H200's roughly140 GiB device capacity. Preprocessing requires its own analysis.

1. **Audit memory by phase.** Count sizes and overlapping lifetimes for discovery,
   preparation, save/load, reusable constants, encoding workspace, canonical
   assembly, packing and validation. Separate peak host RAM, pinned host buffers,
   owned GPU allocations/context, persistent storage and temporary disk. Compare
   modeled s16 lifetimes with measured baselines before projecting s17. Identify
   which34-bit quantities require wider arithmetic and which base values can
   retain32-bit slots; do not widen all arrays indiscriminately.
2. **Compare bounded-memory designs.** Evaluate buffer reuse and earlier release,
   in-place transforms, streamed or recomputed code constants, tiled CPU/GPU
   transforms and streamed packed output. Consider compact34-bit or split-word
   internal layouts where useful, accounting for unpacking and arithmetic costs.
   Streaming the final word alone cannot resolve the transform-workspace gap.
   Whole-domain operations must retain correct padding, ordering and dependencies;
   tiled kernels alone do not establish a bounded-memory encoder.
3. **Present the memory–time choices before selecting one.** For each viable
   option report peak host/device memory, disk requirements, extra CPU/GPU work,
   transfer/I/O bytes and passes, setup cost, first-message and reused-session
   encoding time, and implementation/deployment costs. Distinguish measurements,
   estimates and unknowns. State explicitly when lower GPU memory moves data to
   host RAM/disk or requires recomputation. Show the alternatives and recommendation
   to the user before adopting a material memory–time trade-off; analysis may
   continue without selecting that trade-off. No silent slower default, larger
   resource budget or replacement of a maintained backend.
   Preserve the faster validated mode as default whenever it fits the admitted
   memory budgets. Slower memory-saving modes address insufficient memory; when
   memory is sufficient they require explicit command-line opt-in. See the next
   part below for shared CPU/GPU work and the selection rule.
4. **Validate the chosen schedule on s16 first.** After the choice, implement the
   smallest representative prototype with explicit memory caps, profiles and
   retained reusable data. Check CPU/GPU canonical and packed hashes against the
   saved baseline; measure setup, transfers, encoding and I/O separately at matched
   budgets where practical. Test the claimed peak-memory reduction, not only kernel
   latency. Each experiment needs its own runner/report/results and any job over30
   seconds must be submitted and handed off under rule8.
5. **Gate s17 implementation and admission on the evidence.** Review actual host
   and device capacity, the selected memory schedule and its measured time penalty
   or benefit. Then extend field arithmetic, indices/metadata and tests for34-bit
   values; audit preprocessing and storage as well as client encoding. Agree on
   full-run resources/deadlines before submission. Update runtime estimates using
   representative wider-arithmetic/streaming measurements; the earlier resident
   GPU projection cannot predict a streamed encoder's runtime.

Packing/writing and GPU row/column speed work follow memory feasibility unless
needed by the chosen memory schedule (for example, streamed packed output).
Maintain shared canonical field/record conventions and independent CPU builds.
This step does not establish s17 feasibility, change PIR/security contracts or
complete application/cryptographic integration or TRL5 acceptance.


### Memory audit checkpoint and choice

The [source/measurement audit](../experiments/encoding-memory/report.md) and its
[allocation-free model](../experiments/encoding-memory/run.py) reconcile large s16
CPU/GPU arrays with saved measurements and inventory discovery/preparation/output
lifetimes. This completes the initial inventory and alternatives comparison;
transient preparation peaks, pinned staging and proposed-schedule timings remain
unmeasured. No design selection, new budget or s17 support follows from the model.

The s17 current GPU principal model is526.420 GiB if base arrays stay32-bit;
sharing two work arrays lowers it to398.420 GiB. Buffer reuse alone cannot fit.
An in-place work array plus streamed code models130 GiB before overhead (needs
a new algorithm and separate cap/headroom review). Host/disk-backed tiles can
use less GPU memory, with potentially large transfer/I/O costs. Compact34-bit
storage alone still models286.420 GiB in the current layout.

Recommendation: validate two-work-array reuse and host-plan release first on s16,
with no added transforms/recomputation/transfer passes; keep resident baselines.
Alternatively prioritize the tiled s17 route if the user prefers a direct capacity
solution despite extra traffic. Present the in-place/tiled time-memory choices
before selecting one. The report quantifies modeled traffic sensitivity and disk
inventory, distinguishing all projections from measurements. Prototype and
long-job admission await the user's choice; no experiment is auto-launched.


User selected buffer reuse first. [GPU-029 prototype](../experiments/cuda-buffer-reuse/report.md)
implements the two-array schedule as an opt-in online-only mode; public CUDA
layout and CPU paths are retained. Validate small oracle/memcheck cases, matched
s10 default/reuse timing and two full s16 reuse calls under56 GiB device cap,
within previous host/time budgets. No added transforms or host transfers, but
address/allocation effects on latency must be measured. Fulls16 comparison with
job73257 is historical, not matched. No larger s17 memory–time route is selected.


GPU-029 completed: [job73576](../experiments/cuda-buffer-reuse/report.md) passes
323 source identities, all oracle/lifecycle/build checks,80 matrix records, zero
CUDA memcheck errors/leaks and full CPU canonical/packed hash equality across both
s16 calls. Owned device memory is51.427 GiB versus67.423 GiB (23.725% saved), exactly
one full array minus parity/error storage, under56 GiB cap. Encoding57.418/56.975 s;
matched s10 default/reuse differs by less than0.1%, with no observed slowdown.
The prior fulls16 timing is historical on another node. Host RSS39.031 GiB;
host-plan release remains unimplemented in this harness. Full job19m05s, no guards.
This closes validation of the selected buffer-reuse prototype, which remains
opt-in; no default switch is made by results review. The remaining s17 gate is
still a material memory–time choice (new in-place/streamed-code schedule or
host/disk-backed tiles), not more runtime tuning. No next job or budget increase
is auto-authorized by successful completion.


User authorized CPU memory optimization after publishing GPU checkpoint999f4a5.
[CPU-030](../experiments/cpu-buffer-reuse/report.md) transfers dead native transpose
scratch as owning output, detaching it from the workspace; future calls allocate
fresh scratch so old results remain valid. Exact scratch/output alias only is
admitted; other overlaps stay rejected. Same five transforms, no added copies or
recomputation. s16 principal CPU target74.267→58.267 GiB when old outputs are
released; retained caller results cost extra. Go reference/hybrid schedules stay
as before. Validate ownership/errors/concurrency, ASAN/UBSAN, matched s10 buffer
schedules and two s16 CPU calls under68 GiB RSS guard,128 GiB requested RAM,
32cores/noGPU,64 GiB Go soft and prior2h time/cache limits. Full-size validation
now passes as recorded below; no s17 route or runtime equivalence is selected by this step.


## Next part: shared CPU/GPU memory schedules

This planning track proceeds alongside the submitted
[CPU-030 validation](../experiments/cpu-buffer-reuse/report.md), job73586. Its
results remain pending until the user's completion ping; do not inspect the job,
logs or results while doing independent documentation/design work. Use completed
GPU-029 evidence and the source-based memory audit for current facts. New CPU
measurements must wait for CPU-030 before evaluating its actual savings/latency.

### Selection rule for memory modes

Prefer the faster validated implementation whenever it fits the admitted host
RAM and GPU-memory budgets, including runtime/driver/staging headroom. A memory
optimization that slows execution is a capacity solution, not a general default:
use it when the faster compatible path cannot fit. If memory is sufficient, that
slower mode must remain optional and require explicit command-line selection.
Keep the faster path available; saving memory alone does not justify a slowdown
for a run that already fits. Do not infer an improvement from smaller allocations.

Before adopting a trade-off, state which memory limit prevents the faster mode
from fitting and quantify saved host/device bytes, disk requirements, added
computation/transfers/I/O, setup and first/reused encoding latency. Distinguish
measurements, projections and unknowns; an unmeasured penalty is not zero.
Explain the selected mode/reason to the user and keep CPU/GPU backend selection
explicit. CLI option names and automatic capacity selection are not implemented
by this plan; future CLI exposure must obey this opt-in rule. Larger budgets
and material trade-offs still need the existing user decision/admission step.

### Ordered work for both backends

1. **Remove full-size transform scratch while transforms run.** Investigate
   in-place transposes, alternate layouts and bounded scratch tiles, starting
   with the decomposition shared by native CPU and GPU. Current reuse only
   reclaims scratch after transforms finish. Prove prefix/full and rectangular
   layout dependencies, ordering and alias lifetimes before changing kernels.
   CPU/GPU need separate execution kernels and locality measurements. Compare
   RAM/VRAM saved with extra passes, synchronization and slower accesses; retain
   the full-scratch fast mode if the smaller mode is slower.
2. **Stream reusable preprocessing constants.** Load spectrum/P chunks when
   needed instead of retaining full arrays. GPU host-to-device streaming saves
   VRAM but retains host backing and repeats uploads; CPU streaming saves RAM
   through disk reads, unless a different backing source is explicitly counted.
   Assess mapped-file residency, pinned staging, disk/page-cache accounting and
   cold versus reused code. Report lost setup amortization and recomputation
   alternatives. This step complements scratch reduction; neither alone has
   demonstrated s17 feasibility.
3. **Stream canonical/packed output.** Evaluate a bounded output sink that avoids
   retaining a full canonical word, accounting for scattered coordinate order,
   routing buffers, packed writes, checksums and validation/readback. Preserve
   existing owning-array APIs and their memory needs; introduce streaming as an
   explicit mode/API rather than silently changing returned-output lifetime.
   Measure extra routing/storage work and end-to-end latency, not just packing.
4. **Evaluate host/disk-backed transforms if resident schedules still do not fit.**
   Keep only working tiles on GPU or in CPU RAM while host RAM/disk backs large
   arrays. Count every transform/Taylor pass, staging buffer, temporary file and
   transfer, including page-cache/cgroup memory. Choose a bounded dependency
   schedule before estimating runtime. Larger host/disk traffic is an explicit
   penalty, not free GPU-memory savings. Preserve cache/checkpoint provenance.
5. **Combine and validate before s17 admission.** Compare the viable schedules
   under the same resource limits on small cases and s16, using exact baseline
   words, owning/streamed-output checks, profiles and total peak memory. Review
   the memory–time alternatives with the user before selecting a slower route
   or changing budgets. Then extend34-bit arithmetic/serialization/indexing and
   audit preprocessing separately. The roughly130 GiB one-array/streamed-code
   s17 scenario is a model with tight headroom, not an implemented capacity or
   runtime result. Slower routes remain capacity-driven or explicit CLI opt-ins.

This records the next work; no new implementation, CLI flag, job or resource
increase is introduced. Jobs over30 seconds keep the submit-and-handoff rule.
CPU and GPU remain maintained, explicitly selected paths; mathematical encoding,
application/cryptographic integration and TRL5 acceptance stay distinct.


GPU-032 starts the first shared-plan item on GPU: [transform scratch study](../experiments/gpu-transform-memory/report.md).
Direct rows operate in the original layout, removing full scratch and physical
transposes but potentially losing coalescing. A fair transform-only fast baseline
owns data+scratch; direct mode owns data only. CLI defaults fast and requires
`--layout direct`/`compare` for the potentially slower option. Validate square/
rectangular forward/inverse/native/Go matches and memcheck through2^25 values,
512 MiB device cap,16 GiB host/12 GiB RSS,16 CPU cores/one GPU,30m allocation/25m
controller. No online-default switch or fulls16 encoding: safe canonical output
still needs a separate memory schedule. CPU job73586 is left untouched and its
results awaited the completion ping. Both completed reviews are recorded below.


### Completed CPU-030 and GPU-032 checkpoints

User confirmed both jobs finished. [CPU73586](../experiments/cpu-buffer-reuse/report.md)
passes328 source identities, full repeated CPU/GPU canonical/packed hash agreement,
retained-output/overlap/error/concurrency tests, native/Go suites, race/vet and
ASAN/UBSAN. Sampled host peak58.351 GiB versus prior74.370 GiB,16.019 GiB lower,
matching the one-array saving. Encoding1281.328/1247.173 s, full two-call validation
allocation1h04m36s. Matched s10 times differ in both directions (+2.34% first,
-0.73% second); historical full-size comparisons also have both signs. No stable
runtime penalty/benefit or universal equality is established. Profiles/output kept.

[GPU73669](../experiments/gpu-transform-memory/report.md) passes333 source identities,
all square/rectangular forward/inverse/native/small-Go comparisons and zero CUDA
memcheck errors/leaks. Direct rows save exactly4N bytes and perform no transpose.
At2^25 values working arrays256→128 MiB, but forward/inverse medians are2.10%/2.82%
slower. Larger tested cases show roughly2–8% penalties. Keep fast as default when
memory fits; direct remains explicit CLI opt-in or a capacity solution. This
proves only the transform component, not fulls16 online execution. Job2m14s,
512 MiB cap, no guard tripped. CPU and GPU ran on separate allocated nodes.

Next GPU gate: design safe canonical assembly/output without recreating a full
scratch array after the transforms. Evaluate bounded routing/streaming or a proven
in-place schedule, then combine with code/spectrum chunking. One candidate is
narrowing the final base-field values before assembly, using bounded staging and
disjoint compact source/destination regions; it needs alias/dependency proof,
correctness tests and explicit accounting of compaction, conversion and I/O time.
It is an unimplemented design, not another memory saving or an approved default.
The extra runtime of direct rows and any output/code-streaming costs must be shown
before selecting an end-to-end slower mode. No new job or budget is admitted by
completion of these checkpoints. s17/preprocessing/cryptographic/TRL5 gates remain.


### Completed GPU-033 and CPU-034 compact-output gates

[GPU-033](../experiments/gpu-output-memory/report.md) passes job73815: two full
s16 compact calls match retained CPU/GPU words, all systematic positions, sampled
curves and packed readback. Oracle/staging-boundary/ownership checks,80 matrix
regressions, build compatibility, race/vet and memchecks pass with0 errors/leaks.
Device ownership is35.429 GiB versus51.427 GiB prior reuse (31.11% less), exactly
one16 GiB array removed plus2 MiB staging. Host peak remains39.028 GiB. Full
encoding takes101.526/93.332 s versus prior57.418/56.975 s on a separate allocation;
this historical comparison cannot isolate the penalty. Matched s10 compact is
9.60%/10.67% slower. Direct rows take about55 s versus prior24 s; compaction only
0.043 s, host expansion4.6–9.6 s. Setup/load/checks/I/O are separately reported.
Allocation completes28m59s. Retain resident reuse as the experiment default;
compact requires `--memory-mode compact`. Public WithCUDA defaults are unchanged.

[CPU-034](../experiments/cpu-output-memory/report.md) passes job73818. Bounded
columns replace full transpose scratch; the H prefix stays in place and checked
two-byte assembly uses disjoint arena halves before backwards expansion and
ownership transfer. Old words remain valid. Go reference/fast native APIs stay
available. Go/native suites, ownership/alias/error checks, ASAN/UBSAN and TSAN
pass; matched s14 and one full s16 word match retained hashes with complete
systematic/sampled-curve/packed-readback checks. Peak RAM is39.409 GiB versus
58.351 GiB fast (32.46% less), under48 GiB guard; modeled principal arrays39.345
GiB plus overhead. Full encode1289.759 s (21m29.8s), compaction/move23.586 s and
expansion6.064 s. Prior fast calls1247.173–1281.328 s are historical comparisons.
Matched s14 compact costs3.86–6.13% more encoding time. Independent full validation
806.8 s and setup25.5 s are separate costs; allocation completes49m22s. Normal
fast methods remain default when memory fits; compact is an explicit API/CLI mode.

Both jobs ran on gnode17 within admitted host/device/time budgets, with no guard
tripped. Exact source/evidence reconciliation passes (GPU338 / CPU344 source
identities); profiles, reusable preprocessing and packed outputs remain retained.
The completed controller hashes, metadata and file lengths verify full8 GiB
outputs without another bulk rehash during recorded-cache review. Accounting and
analysis are linked in the reports. No new validation job or default switch follows.

### Next decision: resident constants and s17 representation

Transform/output memory gates now have measured s16 implementations on both
backends. Continue the ordered plan with an allocation/representation audit and
streamed reusable spectrum/P design. GPU streaming saves device memory through
extra uploads and host backing; CPU streaming trades resident RAM for disk/page-
cache reads. Count staging, pinned memory, retained host plans, code load/setup,
repeated transfers and packing/I/O before proposing a concrete mode or job budget.
Preserve faster resident paths and require explicit opt-in when memory fits.

The compact uint16 schedule requires s<=16 and2L<=N. s17 has17-bit base values and
34-bit extension values, so it needs wider arithmetic/storage and a reviewed
assembly layout; current byte counts do not establish feasibility. Code/spectrum
residency, preprocessing support and complete peak accounting remain open. Present
those memory–time alternatives before selecting a material trade-off. GPU row
locality is a measured runtime opportunity, but does not replace the memory-first
s17 gate. Application/cryptographic/TRL5 acceptance remains separate.


### MEMORY-035: constants/representation audit and selected route

[Allocation-free audit and design](../experiments/streamed-constants/report.md)
with [reproducible results](../experiments/streamed-constants/results.json) closes
the source-width/peak-inventory part of this gate. The recommended next prototype
is fast-layout GPU streaming at s16: P uploads straight to the prefix arena and
spectrum chunks borrow dead transpose scratch before inverse. Model32.005 GiB
owned VRAM versus compact35.429 GiB, retaining fast rows and the host verified
plan (~39 GiB host RAM). Extra19.422 GiB code upload per encoding replaces
amortized resident setup; kernel/copy/synchronization latency remains unknown.
No pinned staging or new GPU tile allocation is assumed. Keep resident fast default.

Alternatives: one-arena/direct-row GPU streaming16.25 GiB arrays with the known
compact access penalty; file-backed CPU streaming20.172 GiB principal RAM plus
page-cache/runtime overhead, reading19.422 GiB per encode and initial integrity
verification. Both require explicit selection and measured end-to-end costs.
The user subsequently selected fast-layout streaming, implemented/validated by
GPU-036 below. The audit itself introduced no mode/default or budget increase.

At s17 (catalogue K still estimated), two fast GPU arrays alone256 GiB exceed
available140.40 GiB. A uint64 one-arena layout with uint32 disjoint halves can
potentially hold17-bit base output in128 GiB plus256 MiB staging, but requires
wider coordinate arithmetic/ABI/plans and correctness proofs. Retained host plan
+message+output projects220.841 GiB; file-backed code reduces principal host
storage to78.670 GiB plus cache/runtime overhead and142.420 GiB file backing.
Bounded CPU file-backed arrays project144.670 GiB, before additional ownership
copies if required. These exceed existing host/device admission or require new
streaming/width code; the numerical projection is not feasibility evidence.


### GPU-036: selected fast-layout streamed constants

The user selected fast-layout GPU streaming after reviewing trade-offs.
[Prototype/validation report](../experiments/gpu-streamed-constants/report.md)
implements the MEMORY-035 recommendation without changing ordinary CPU/GPU or
resident defaults. Optional streamed constructor installs verified shape; every
call synchronously borrows host P/spectrum. P uploads directly to prefix arena;
spectrum chunks borrow dead transpose scratch before inverse, retaining fast rows.
No device code array or new GPU tile is allocated; no C/CUDA host pointer persists.
Private Go adapter retains immutable host code until Close, unlike ordinary WithCUDA.

Job73940 now passes on gnode03/H200 NVL, exit0:0,16m22s allocation, within
admitted budgets and no guard tripped. Reconciliation resolves350 source identities
and sealed evidence/cache digests. All systematic positions, sampled independent
curves, retained CPU/GPU hashes, packed readbacks, small/boundary/ownership/range/
old-ABI tests,80 matrix regressions, build combinations, race/vet and memchecks
pass (0 errors/leaks). Existing profiles, verified caches and outputs are retained.

Measured s16 owned34,364,742,932 bytes (32.005 GiB), saving19.422 GiB /37.77%
versus resident reuse. Host RSS39.029 GiB is unchanged. Two full encodes63.487/
58.851 s include19.422 GiB code uploads in2.234/2.239 s through64 scratch tiles
of256 MiB. Rows remain fast at23.65–23.71 s, columns20.57–20.58 s; native totals
56.94/56.99 s differ from outer Go latency. Code-copy time is already in H2D.
Load/setup/independent checks/packing/I/O are separately reported; do not infer
encoding speed from the much shorter complete validation allocation.

Matched s14 resident5.1790/5.1759 s versus streamed5.5273/5.4666 s measures6.72%/
5.62% extra encoding time, two fixed-order samples. Full s16 comparison against
prior57.418/56.975 s on another allocation is historical, not a matched penalty.
First-use setup and repeated code uploads remain separate costs. Explicit
`--memory-mode streamed` is required; resident experiment and public defaults stay.

This completes the selected s16 streamed-constants gate. No new job starts from
this review. s17 fast two-array storage would still be256 GiB, beyond this GPU.
Next capacity work must combine streaming with a reviewed one-arena layout and
34-bit arithmetic/coordinates/artifacts, while accounting for host backing and
preprocessing. Keep material one-arena/file-backed trade-offs explicit before
selection; prior128.25 GiB one-arena s17 projection is not run admission or proven
feasibility. s17/application/cryptographic/TRL5 gates remain open.


### CPU-037: selected file-backed fast CPU constants

After publishing GPU-036 as ce29557, the user requests the CPU counterpart.
[File streaming prototype](../experiments/cpu-streamed-constants/report.md) verifies
existing LRSprobe1/2 bytes without retaining P/spectrum arrays. P reads directly
into prefix data; preserve H prefix and clear only the tail; read spectrum through
dead full transpose scratch between forward/inverse. Keep five fast transforms
and detach scratch as owning output. No extra tile or compact passes; resident/
compact CPU and GPU paths remain. Explicit `--memory-mode file`, default resident.

Model s16 principal8N+4K =35.422 GiB versus58.267 GiB fast resident; savings include
19.422 GiB constants and3.422 GiB saved H. Adds19.422 GiB logical reads per encode,
initial checksum/range pass and potentially cache/disk pressure. No timing benefit
assumed. Kernel file cache is additional memory, not hidden savings. Measure input/
output page residency without faulting it into process RSS or dropping caches;
record job-scoped cgroup memory if identifiable. Guard RSS48 GiB, RSS+tracked cache
96 GiB and job cgroup96 GiB when available, within existing128 GiB host request.
These are sampled observations and exclude untracked shared/node cache; do not
claim a total35 GiB cap. Code backing must remain immutable; stat/descriptor checks
are not protection against hostile concurrent writes. Existing formats stay intact.

Job73976 now passes on gnode17,32 CPUs/no GPU, exit0:0 in36m45s, with no guard
tripped. Reconciliation resolves358 exact sources/sealed evidence/cache digests.
Go/reference/ownership/error/header/file mutation/chunk tests, ASAN/UBSAN/TSAN,
normal/compact regression suites, Go-only build, race/vet, all systematic values,
16 sampled curves,1027 packed readbacks and full retained CPU/GPU hashes pass.
Profiles and backing caches remain retained. No kernel correction/default change.

Measured full s16 encoding1249.616 s (20m49.6s), read/range-check8.963 s for exact
19.422 GiB /78 logical chunks. Process RSS35.484 GiB versus prior58.351 GiB is
39.19% lower, but tracked file cache adds RAM. Sampled RSS+tracked resident files
peaks61.820 GiB; current charged batch-task subtree peaks47.917 GiB (recorded
memory.peak47.919 GiB). Shared cache/charging differ, residency sampling30 s can
miss peaks, and untracked node memory is excluded. No matched full-size resident
cache/cgroup comparison exists; do not claim a39% total-memory saving or35 GiB
total cap. Initial verification warms cache; cold-disk latency remains unmeasured.

Matched s14 resident58.853/58.667 s versus file59.377/59.357 s costs0.89%/1.18%
encoding time, two fixed-order cached samples. RSS3.595→2.214 GiB, inclusive tracked
RSS+cache20.385→19.009 GiB. Full s16 timing versus prior resident is historical.
Open/verify/native metadata37.181 s, independent checks178.754 s and pack55.768 s
remain visible separately; first encoding includes work-array allocation.

This closes the selected CPU file-streaming gate. Both CPU/GPU constant streaming
now have s16 evidence and remain explicit options alongside resident fast defaults.
Current fast CPU s17 two-array/message model~270.42 GiB before output-conversion
copies/cache/overhead still exceeds
256 GiB. Next capacity design must combine bounded/one-arena workspaces with
streamed code, wider arithmetic/coordinates/artifacts and cache-aware admission.
Prior144.67 GiB bounded CPU /128.25 GiB one-arena GPU projections are not total-
memory guarantees, implemented s17 support or admitted runs. No new job follows
this review; s17/application/cryptographic/TRL5 gates remain open.


### Remaining output/backed-transform gates: GPU then CPU

User authorizes finishing the two remaining options in this order:
1. GPU packed output to a bounded sink, without a full host canonical word.
2. GPU host-backed transforms with bounded VRAM and measured host/transfer costs.
3. CPU packed output to a bounded sink, preserving existing owning results.
4. CPU disk-backed transforms with bounded RAM and page-cache/I/O accounting.

GPU-038 starts gate1: direct packed canonical scatter into dead GPU scratch and
bounded packed download/writer. Retain fast workspace32.005 GiB in streamed-code
mode; target~16 GiB less host encoding memory at s16, plus writer buffer. Extra
atomic packing work and writer/hash costs unknown; transfer16→8 GiB. Output file
8 GiB and OS cache remain counted. Benchmark verifies mapped packed artifact in
a separate phase; no full uint32 verification array. Preserve existing APIs and
resident/owning defaults; use explicit stream-output CLI. No s17 claim or budget
increase. Gate2 needs dependency/transfer design and bounded checks before full
admission; do not confuse streamed constants with backed transforms. Dependent
work waits for the user's job-completion ping; no monitoring >30s jobs.

GPU-038 packed-output validation submitted as job74091 (one explicit H200 under
unchanged budgets). Gate1 remains pending; await completion ping without
monitoring, then continue GPU backed transforms and both CPU gates.


GPU-038 job74091 stopped at the s8 packed-output oracle before matched/full runs.
The new coordinate-zero reduction wrote a local chunk sum instead of the joined
shared sum; corrected to the established reduced value, with an independent
16-chunk constant-word regression in both layouts. Failed evidence/profiles are
retained. Retry uses a fresh run under unchanged budgets; GPU host-backed and
CPU routes remain dependent on a passed output gate. No measured memory/time
claim or completion of either remaining option follows from this failed run.

Corrected GPU-038 retry submitted as job74094 /packed-02 under the same budgets.
Await completion ping without monitoring before continuing dependent gates.


GPU-038 retry74094 passes gate1: two full packed s16 outputs match CPU/GPU hashes,
all systematic/curve/readback and parity/memcheck checks pass. Sink66.227/65.485 s
includes packing/write/hash, plus Sync; encoding RSS~23.01 GiB, mapped verifier
~31.01 GiB, GPU32.005 GiB unchanged. Matched s14 output pipelines27–29% shorter;
not an encoding-only speedup. Source/evidence reconciled, caches/profiles retained.
Proceed gate2 GPU host-backed transforms before CPU output/backed work. No default
or s17/budget change.


GPU-039 starts gate2 with an explicit host-backed **transform component**, before
full online integration. Two device tiles replace two full arrays, while the
full mutable uint32 array stays in host RAM plus one column staging tile.
GPU arithmetic is unchanged; Taylor corrections and row/column batches add
H2D/D2H transfers and launches. Runtime cost is unknown, never treated as free.
[Component experiment](../experiments/gpu-host-backed/report.md) checks Go/resident
agreement, inverse, batch tails, admission and exact allocation through2^22 values;
full s16 metadata only. First job budgets: oneH20016CPU,16 GiB host request,
12 GiB RSS,512 MiB device cap,20-minute controller/ 30-minute Slurm deadline.
These are lower than previous admitted limits. Existing resident paths remain
default; any slower backed encoding later needs explicit CLI selection and
memory/time admission. Gate2 remains incomplete until online integration and
validation; CPU packed output and CPU disk-backed transforms follow GPU work.

GPU-039 component job74121 /backed-01 submitted under those reduced budgets.
No monitoring: await the user completion ping; full online integration and both
CPU gates remain dependent on measured validation and subsequent admission.

GPU-039 job74121 passed/reconciled370 sources: full progressive correctness and
memcheck/regressions pass. At2^22 values, GPU32.76→1.26MiB, host data16MiB+256KiB
staging, but forward0.1278→7.7341s (60.5x slower), H2D1.105GiB/D2H0.160GiB.
GPU-040 parallelizes arithmetic within tiles under the same memory cap before
online integration; rows/columns dominate, not copies. Resident defaults remain
unchanged. Full encoding integration and CPU output/disk-backed gates remain.

GPU-040 implementation now uses one thread per butterfly pair within each
bounded tile. Joined quotient stages read the unchanged high half; inverse
corrections read immutable joined scratch. Row origins and column layout are
preserved; explicit row transposes disappear. Native sm90 compilation and an
independent sequential-vs-parallel GF(256) stage/layout check pass.
[Fixed-input GPU comparison](../experiments/gpu-backed-parallel/report.md) repeats
job74121 cases within identical budgets, requiring identical fixtures, tracked
memory, host staging and transfer counts; runtime validation remains pending.
Full online GPU integration and CPU gates remain subsequent work.

GPU-040 same-memory comparison submitted as job74125 /parallel-01. Await the
user completion ping without monitoring; GPU online integration and both CPU
gates remain subsequent, dependent work.

GPU-040 job74125 passes374-source reconciliation and full component validation.
AtN2^22,T65536, forward7.734→1.338s, row/column GPU6.496→0.03943s; memory and
transfers unchanged. Still10.47x the prior resident sample; tiny s4 cases20–43%
slower. GPU-041 now integrates the complete five-transform online schedule as
an explicit host-backed mode, retaining faster resident defaults. Host code,
N arena plus N canonical output and bounded staging count toward RAM; repeated
transfers/latency remain an explicit penalty. Small/cached s10 validation first,
not a fulls16/s17 admission. CPU packed/backed gates follow GPU work.

GPU-041 implements `WithCUDAHostBacked(options,tileElements)` plus optional
native online ABI, five transforms, tiled products and GPU orbit generation;
native CPU scatters canonical values/XOR parity. One hostN arena plus owning
N output, retained code/message and one native tile are accounted. s16 principal
host payload projects54.84GiB plus staging/runtime/cache; full runtime unknown.
This explicitly trades VRAM for RAM/PCIe/latency and leaves faster resident
defaults intact. Current backed output is owning; its packed sink still needs
integration. [Validation](../experiments/gpu-host-encoding/report.md) covers
s2/s3/s4 constant subcodes, retained s6/s8 and full s10 CPU/GPU workflows under
512MiB device/16GiB requested host budgets before any large-run choice.
Native/Go builds and controller self-check pass; runtime validation pending.

GPU-041 complete small/cached-s10 validation submitted as job74129 /online-01,
with explicit `--memory-mode host-backed` under the same reduced budgets.
Await completion ping without monitoring; full backed packed output, large-run
admission and both CPU gates remain subsequent work.

GPU-041 job74129 passes382-source/evidence reconciliation and complete s10
correctness. Backed GPU1.606–1.617s vs native CPU0.313–0.319s, device560400bytes,
host4MiB arena+4MiB owning output+256KiB staging+code/message, H2D456069120/
D2H128913404bytes. Keep explicit slower memory mode; no fulls16/s17 claim.
Proceed CPU-042 direct packed sink on fast file-streaming path, retaining twoN
transform arrays and reusing dead scratch for packed scatter and bounded writes.
No reduction in two-array transform peak claimed; output detachment/extra pack
pass avoided. CPU disk-backed transforms remain the next authorized gate.

CPU-042 adds direct canonical s-bit packing in dead scratch through native
atomic byte OR and joined coordinate-zero parity. File sink holds its lock
through bounded copied writes/hash, preserves earlier owning results and reuses
scratch. TwoN transform arrays remain counted; no peak transform-RAM reduction
is claimed. [Validation](../experiments/cpu-packed-output/report.md) uses
constant s2..8 and retained s6/s8 codes,1/16workers, writer/input/error recovery,
ASan and matched cached s10 owning+pack versus direct-sink pipelines. CPP/combined
local file-encoder/format checks and byte-boundary self-check pass; new runtime
checks pending. CPU disk-backed transforms follow, with I/O trade-offs explicit.

CPU-042 validation submitted as job74131 /packed-01 with explicit
`--output-mode packed`,16CPU/16GiB requested RAM, no GPU,30min Slurm and
20min controller. Await user completion ping without monitoring; CPU disk-backed
transforms follow this output gate.

CPU-042 job74131 passes389-source/cache/evidence reconciliation, small Go
oracles/ASan and matched s10 packed hashes. Direct pipeline0.32457/0.32736s vs
owning+pack0.33997/0.32778s, fixed-order two samples; no robust speedup claim.
TwoN arrays remain; atomic assembly costs6.06/7.11ms vs2.16ms owning.
CPU-043 starts remaining disk-backed transform component: two N-word files,
two T-word RAM tiles, repeated Taylor/file transpose/row I/O, filesystem cache
extra. s16 requires32GiB backing storage, beyond current16GiB new-cache budget;
not admitted. Small/progressive N<=2^22 prototype fits current budgets and
precedes full online integration. Runtime/physical-disk cost unknown.

CPU-043 native component now uses exclusive pre-sized little-endian data/scratch
files, joined bounded Taylor passes, blocked file transposes and native affine
vector batches. No full array/mmap is allocated by execution; twoT private
vectors plus64KiB serialization, with filesystem cache/metadata/runtime extra.
[Component validation](../experiments/cpu-disk-transform/report.md) compares
retained Go/GPU oracles and current resident CPU through2^22, offsets/canaries,
FD/length/tile/range/error checks and ASan. Record logical I/O/time, filesystem,
end-state retained-file cache and job-scoped cgroup when available. CPP/combined
local builds and bounded transpose/dependency self-check pass; native runtime
and full disk-backed online encoding remain pending. Fulls16 storage32GiB not
admitted within current16GiB new-cache cap. No default path changes.

CPU-043 component validation submitted as job74134 /disk-01, explicit
`--memory-mode disk`,16CPU/noGPU/16GiB RAM request/16GiB new-cache guard,
30min Slurm. Await user completion ping without monitoring; full disk-backed
CPU online integration remains subsequent work.

CPU-04374134 passes395-source/evidence reconciliation and full component/ASan
checks. N2^22,T65536:589824bytes private buffers vs32MiB resident arrays,
4.721s forward/2.600s inverse vsresident0.631s. Backing32MiB; logicalI/O
1.137GiB read/0.191GiB write per transform. NFS/cache/writeback effects vary;
end mincore0pages does not prove no cache during execution. Full job cgroup
peak1.419GiB includes build/validation. CPU-044 integrates five-transform disk
online encoding with one owning N-word host output plus bounded tiles; code
stays streamed. s16 host payload projects19.42GiB+tiles/metadata/runtime,
32GiB backing+code/output storage/cache extra. Fulls16 not admitted. Small/full
s10 validation first, faster resident/file-fast defaults unchanged.

CPU-044 now implements `OpenScalingCPPDisk` and one native online call containing
five file transforms, bounded file products/code copies/zeroing and canonical
assembly into a new owning N-word host result. Code stays streamed, mutable
work files are created exclusively and retained after Close. Actual nested
buffer liveness is counted conservatively as4T words+128KiB, not component2T.
[Validation](../experiments/cpu-disk-encoding/report.md) covers CPU042 small
Go fixtures/constant words,25/33-byte code headers, errors/recovery/ownership,
ASan and complete cached s10 file-fast/disk workflows. Existing CPP/combined
local checks and resource/offset self-check pass; runtime pending. Fulls16
backing32GiB not admitted. Full output still4N private bytes; a disk packed
sink is a separate combination, with no hidden large allocation/fallback.

CPU-044 full small/cached-s10 validation submitted as job74141 /online-01,
explicit `--memory-mode disk`, same16CPU/noGPU/16GiB requested RAM and16GiB
new-cache cap,30min Slurm. Await user completion ping without monitoring;
fulls16 disk storage remains unadmitted and optional output-mode combinations
remain separate from completing the current disk online route.


### Current memory-route status

A [bounded table-gap batch](../experiments/encoding-table/report.md) covers all22
originally unmeasured, implemented encoding cells at s10/14/15/16 before the next
design selection. It reuses code caches; no s≥17 support is implied.

The performance objective now extends through s18, with s19–20 exploratory.
Use the [maintained results and capacity tables](encoding-status.md) for measured
results and multi-GPU projections; the immediate work below remains the gate to
s17 before progressing to s18.

CPU-044 job74141 passes401 source identities and sealed cache/evidence checks,
small Go oracles/ASan and two full s10 encodings per mode with systematic,
independent-curve, canonical/packed hash and readback agreement. Disk encoder
first/reused2.860/1.136s versus file-fast0.332/0.311s, owning output4MiB plus
1.125MiB conservative native buffers and8MiB backing files. All comparisons are
profiled fixed-order samples on NFS; file cache/runtime remain extra.

The first four implementation investigations are now done for both backends.
Validation sizes differ; this is not completion of combined s17 admission.

| Approach | GPU evidence | CPU evidence |
|---|---|---|
| Bounded transform scratch/compact layout | [Compact path](../experiments/gpu-output-memory/report.md), full s16 | [Compact path](../experiments/cpu-output-memory/report.md), full s16 |
| Stream preprocessing constants | [Fast streamed code](../experiments/gpu-streamed-constants/report.md), full s16 | [File-streamed code](../experiments/cpu-streamed-constants/report.md), full s16 |
| Direct packed output without owning canonical word | [Bounded GPU sink](../experiments/gpu-packed-output/report.md), full s16 | [File CPU sink](../experiments/cpu-packed-output/report.md), small/ASan and matched s10 |
| Back transforms with host RAM/disk | [Host-backed GPU](../experiments/gpu-host-encoding/report.md), small/ASan and full s10; components through2^22 | [Disk-backed CPU](../experiments/cpu-disk-encoding/report.md), small/ASan and full s10; components through2^22 |

Owning API defaults, verified CPU/GPU paths and canonical representation remain.
Slower modes stay explicit API/CLI choices; fitting faster paths remain default.
Backed encoders currently return owning arrays: their packed sinks are not
implemented. Compact transforms/streamed constants/output do not all combine in
one path yet. Existing stream/sink modes must not be mistaken for full backing
or a total-RAM bound; cache/driver/runtime/retained outputs are additional.

**Next: execute the [s17 CPU-first/multi-GPU plan](#current-execution-plan-for-s17).**
Start width/scalar/native work independently of the running table-gap jobs.
Combinations and full lifetimes remain part of mode selection, with host/device/
storage/runtime costs explicit. Fulls16 CPU disk is now admitted under the user's
64GiB retained-storage guard and submitted with extended deadlines; see the
[retry report](../experiments/encoding-table/report.md#extended-cpu-retries).
Current full execution still supports s≤16. Wider scalar reference work alone
is not s17 encoding support, preprocessing admission or TRL5 acceptance.

### Shared preprocessing extension (SCALING-066)

Implement one sampling/support and root/reciprocal/identity procedure through s17,
selecting native value width from s and reusing existing polynomial kernels and
sparse plan construction. Persist support-bound root checkpoints and canonical
code data; preserve independent scalar references. See the
[implementation guide](preprocessing.md) and
[bounded validation](../experiments/s17-preprocessing/report.md).

Source implementation is in place; validation results are pending. First reconcile
small exact references, high-bit s17 primitives, restart/artifact checks and
regressions. Then validate CUDA32 execution compatibility, calibrate native work
and implement wider/distributed GPU execution for the fastest-server target.
Current CUDA preparation rejects s17 explicitly. Full s17 discovery/preparation
needs reviewed aggregate host/device/storage/time budgets; existing kernel
validation caps are not admission. No slower memory mode or default changes.

### Completed-job review (SCALING-067)

Preprocessing job74424 passes targeted small-code and high-width checks but
stops at the CPU all-mode fixture (s4,t2 exceeds2L≤N). Correct the fixture and
retain a dense-prefix admission/oracle test; retry unchanged bounded validation
and CPU refactor timing/sanitizers. No production admission change. Disk s16
job74253 completes and passes source/log/profile/phase evidence review:10h12m40s
encoding,19.469GiB process RSS plus file cache,32GiB work files. Record in the
[reference](encoding-status.md), independently reread retained cache in a bounded
job, and keep the large time/I/O cost explicit. No full s17 run follows.

### GPU preprocessing priority and table readability (SCALING-069)

The active server route is the [resident GPU prototype](../experiments/gpu-s17-preprocessing/report.md).
It shares value-width arithmetic, FFT/Taylor recurrences, sparse construction and
membership logic; no independent s17 algorithm or CPU fallback. CUDA kernels cover
classification, roots, base grid, extension transforms and products. One-node
peer shards support1/2/4/8 cards in source; the available four-card nodes model
96GiB/card for s17's384GiB product arrays, before metadata/runtime headroom.

Validate one GPU with existing512MiB aggregate payload budget; request agreement
before using two cards (256MiB/card, same aggregate memory) for peer/hash/tile
comparison. Keep4CPU/8GiB host and600/900/1200s guards. Host simulation and metadata
checks are not CUDA validation. After bounded proof, measure actual peer costs,
calibrate larger resident GPU work within reviewed budgets and prepare the full
checkpointed s17 GPU runner. CPU remains an oracle/client path, not the next full
server preparation run. Cross-node GPU execution and full-size admission remain.

The [reference](encoding-status.md) now splits the large tables and labels status,
runtime units, host RSS versus arrays, device allocations, work files and cache
explicitly. Formatting changes do not turn projections or unreviewed job output
into measurements; s19–20 remain exploratory rows.

### Preprocessing GPU count is selected for speed (SCALING-071)

User confirms no two-GPU limit. The current small peer check is an initial
correctness experiment only. The resident backend already parameterizes1/2/4/8
same-node shards; the available-node runner now accepts1/2/4 and compares every
power-of-two prefix inside one allocation. The three-array s17 fit on four H200s
is a capacity model, not a claim that four is the fastest achievable count.

After completed-job evidence is reviewed, compare representative larger GPU
workloads and full-stage timings on1/2/4 cards. Investigate more GPUs/multiple
nodes when they can reduce complete preparation latency, including necessary
host sharding and inter-node exchange. Cross-node execution is not implemented
by adding ordinals to the current same-node device list. Preserve explicit
reviewed numeric budgets; the new performance policy does not infer unbounded
allocations or silently change current job requests. Jobs already submitted are
not monitored, modified or replaced by this documentation/test update.

### Completed validation and next GPU work (SCALING-072)

Jobs74447/74448 pass native preprocessing and CPU refactor correctness/race/
sanitizer checks. CPU small s10 encode medians are1–3% slower; resident-load/file-
open setup is44%/27% slower (about2–3 ms). Profile those setup flags later; do not
claim performance equivalence. Disk s16 artifacts now pass a full independent
retained-cache rehash. Reconcile all22 completed table cases in a CPU-only bounded
analysis job before publishing remaining measured cells; retain original profiles.

GPU job74453 passes complete bounded one-card validation. Peer job74454 passes
arithmetic/hash comparisons but fails memcheck on repeated peer enabling. Correct
peer lifecycle with shared leases and cross-width lifetime tests, then retry the
same approved two-H200 budget. No full s17 launch follows this correction.
The [component reference](encoding-history.md#bounded-preprocessing-components-hpc-not-full-table-rows)
records the32 MiB tile: two GPUs17.8%/19.8% slower than one, not a full-size forecast.

After clean peer validation, prototype whole-vector local FFTs with bulk peer
redistribution and compare to current remote recurrence access. Proposed device
payload stays3N words; four extra local transpose passes add about8N word traffic
(~1 TiB local traffic per fulls17 FFT). Host/storage unchanged; setup/runtime
benefit unknown. Present actual costs before changing defaults. Benchmark1/2/4
cards, then larger groups/nodes when useful and admitted; no two-GPU speed ceiling.
A full s17 run still requires exact support, complete invariants, checkpointed
persistence and agreed host/device/storage/time headroom.

### Corrected peer validation and table publication (SCALING-073)

Jobs74466/74467 pass. GPU peer overlap/close/reopen and memcheck report zero
errors/leaks;498 source,35 evidence,36 cache identities reconcile. All22 encoding
cases now pass complete checksum/cross-mode review and are published in the
[reference](encoding-status.md). Existing CPU setup regression flags stay open.
The peer retry's32 MiB tile still makes2GPUs17.4%/19.7% slower than1GPU; correctness
is established at this bounded scale, useful full-size speedup is not.

Next: prototype local-vector FFTs/bulk peer redistribution with explicit measured
transpose/communication costs, then compare GPU counts within reviewed budgets.
No new job is submitted by this review. No full s17 preprocessing or encoding is
admitted; exact support/invariants, checkpoint persistence and full-size resource
headroom remain gates. Preserve both CPU and optional GPU client paths.

### Agreed priority: finish GPU preprocessing (SCALING-074)

Complete the GPU preprocessing workflow before investigating CPU setup regressions.
The measured2–3ms setup increases at s10 are not a correctness blocker; their
larger-size behavior is unknown and the follow-up remains open. Do not describe
CPU refactor performance as settled. Prioritize local-vector transforms/bulk peer
communication, reproducible GPU-count comparisons, complete checkpointed s17
preprocessing and resource admission. No fixed two-card limit; use measured
complete latency, memory/headroom and deployment costs to choose GPU count.
Existing experiment budgets remain in force; capacity is not allocation approval.

### Local-vector prototype and remaining completion gates (SCALING-074)

Implemented an explicit local-vector comparison using shared recurrences and
existing buffers, retaining the validated peer default. Host oracles and CUDA
linking pass; GPU runtime/sanitizers/timing remain pending. See the
[experiment](../experiments/gpu-s17-preprocessing/report.md#local-vector-comparison-scaling-074).
The implemented straightforward schedule adds8 transpose passes (4 local plus
4 gather/restore), not just the previously discussed4 local passes. Total extra
array read/write traffic is16N words (~2 TiB per fulls17 FFT); actual link traffic
is a subset. Same2N/3N device payload, host/storage unchanged; latency unknown.

Completion order: (1) validate/compare peer and local schedules under existing
two-GPU caps; (2) select/fuse communication using measured costs and calibrate
GPU count/larger components with reviewed budgets, including4GPU when admitted;
(3) finish full checkpointed discovery/preparation/verification/persistence harness,
verify exact support and complete code identities, and size concurrent host/device/
storage/time headroom; (4) obtain full-run resource agreement, submit and hand off
fulls17 preparation; (5) reconcile retained cache and update the reference before
client encoding. No fulls17 cache or latency is claimed. CPU setup profiling stays
deferred until GPU preprocessing is complete; CPU/client support is retained.

### Local-vector result and repeated GPU-count comparison (SCALING-075)

Bounded job74468 passes local preparation, high-width/peer lifetime checks, zero
CUDA errors/leaks, shared recurrences and Go/native/legacy CUDA regressions.
The32 MiB tile records18.9%/9.7% lower two-GPU forward/inverse time than peer,
equal owned memory, but only2.6%/2.5% gains over one local GPU. One local inverse
is7.2% slower than one peer inverse; fixed-order single samples are insufficient
for default selection or fulls17 forecasting. Preserve peer default and profiles.

Prepare256 MiB tiles with3 repeated samples for each peer/local and1/2/4 GPU
prefix. [Exact plan](../experiments/gpu-s17-preprocessing/calibration-plan.json)
uses4 H200s and4 GiB aggregate owned cap (1 GiB/card), unchanged4CPU/8 GiB host,
6 GiB RSS,2 GiB cache/4 GiB scratch and600/900/1200s guards. The one-GPU prefix
fits512 MiB transform arrays plus metadata. Runner/analyzer record and validate
shape/repetitions/caps explicitly; previous defaults and evidence remain compatible.
Await numeric resource agreement before submission. Then assess median costs/
GPU-count benefit before full checkpointed s17 preparation admission. CPU setup
investigation remains deferred; no fulls17 cache, encoding or latency is claimed.

### Four-GPU calibration reconciled (SCALING-077)

Job74635 passes source/evidence/cache, small full GPU preparation, high-width,
peer-lifetime, regressions and zero CUDA errors/leaks. Three256MiB-tile samples
per layout/count yield four-card local0.778 s forward/0.754 s inverse versus
one-card peer0.866 s/0.755 s. Four-local versus four-peer improves28.5%/23.0%;
versus one-peer, forward improves10.1% and inverse is essentially equal. No
full-preparation speedup or default switch follows. Owned payload stays equal;
profiles/caches and exact sample ranges remain in the report/reference.

The approved repeated count-calibration step is complete. Next implement and
validate the persistent complete-workflow runner rather than queue another tile
benchmark: certified discovery/support publication, support-bound root checkpoint
save/reload, final mathematical identities, streamed canonical cache publication/
readback and restart/source/resource accounting. Present the full4GPU host/device/
storage/time admission plan using the current explicit local candidate and its
extra traffic; fulls17 execution still needs agreement. Full-domain vector grids
are larger than these small tests (source inference), so avoid extrapolating their
modest GPU scaling into a full-run promise. CPU setup investigation stays deferred.

### Persistent workflow implementation (SCALING-078)

Implement the server CLI using existing code preprocessing/artifact APIs, with
atomic stage publication, source/binary/plugin/checksum provenance, unique profiles
and advancing progress logs. Completed-cache verification streams without GPU setup
or another code array; root restart skips discovery/root construction and repeats
full identities. Local publication/corruption/Go-oracle/restart tests pass. Submit
bounded complete s8/s4 workflows on the existing4H200/4GiB,4CPU/8GiB,2GiBcache/
4GiBscratch and600/900/1200s budgets, then await completion ping.

Fulls17 still needs exact support, concurrent host peak audit,~235GiB projected
retained-file storage plus headroom and complete runtime/guard admission. Fresh
persistence includes streamed writes and one readback, an explicit I/O cost.
User permits8/16GPUs if needed; four-node16GPU and two-node8GPU require new
cross-node execution/collectives, not a changed same-node ordinal list. Keep those
options open without promising linear speedup or assuming replicated host arrays
fit. No fixed GPU ceiling; choose by complete measured workflow costs.

### Persistent workflow fault review (SCALING-079)

Job75194 passes builds, native/Go-oracle, race/ASan/vet and one-GPU complete fresh/
root/final/canonical readback. Four-GPU fresh stops at its first discovery transpose
on gnode03; NVML later reports reset required, with cause unproven. No ordinary
preprocessing runtime or fulls17 result follows. Later local/memcheck cases unrun.
Fix bounded controller shutdown (old post-KILL wait was unlimited), add60second
runtime-peer-copy/same-transpose preflight before builds, retry unchanged budget
on the previously successful gnode02. Preserve all caches/profiles and unresolved
node03 deployment evidence. No hardware reset or cross-node/full-size launch.

### Persistent workflow validation complete (SCALING-080)

Job75342 ongnode04 passes in3min42s including builds and every small complete
peer/local1/4GPU workflow, checkpoint/final/CPUreadback path, independent Go bytes,
peer probe, native/race/ASan/vet and fresh CUDA memcheck (zero errors/leaks).
509source/37evidence/73cache identities reconcile. Retain all profiles/cache and
prior gnode03 failure; node04 success does not establish its reset cause.

Mark persistent-runner small validation complete. Next finish fulls17 exact
cardinality/support and aggregate live host/device/storage/time admission plus
full-job guard configuration. Existing384GiB device arrays/~235GiB retained
files are projections, not the full budget. User permits8/16GPUs if helpful;
cross-node execution still needs implementation. No fulls17 run launched here.

### Exact dimension and admission preparation (SCALING-081)

Workflow results committed40fdaaa; requested HTTPS push failed for missing session
credentials. Continue admission independently. Add shared count-only native/GPU
APIs and CLI dimension stage, reusing enumeration/ABIs without full host grid or
index list. Ordinary preparation admission unchanged; local independent-Go s4,
known s10 K146641, restart/failure tests pass. Bounded run will repeat small
workflow/race/sanitizer checks, verify s16 K918672421 and obtain exact s17 K under
existing4GPU/4GiB/8GiBhost caps. Not another tile benchmark or full preparation.

[Exact size calculator and draft](../experiments/s17-preprocessing-admission/report.md)
separate counts, representation-derived file sizes and unknown peak RSS/runtime.
Successful retained payload ≤288 GiB+61 bytes forK≤N/2; incomplete stages and
headroom additional. Draft full-node RAM/storage/time/exclusive-CPU budget is
not approved. Finish count/heap/resource checks and obtain numeric full agreement
before launching s17.8/16GPU options remain eligible but need cross-node execution.

### Exact counts validated; full resource agreement next (SCALING-082)

75810 passes513source/41evidence/85cache identities, all workflows/references,
race/ASan/vet and zero CUDA errors/leaks. Exact s17 K3876566203,N17179869184;
235.324GiB successful files from the verified format. No full sampled support or
prepared s17 cache yet.189.765GiB discovery principal model includes both possible
bitmaps,220.883GiB final retained arrays; transient/GC/driver/cache peak unknown.

[Full guarded controller/budget](../experiments/gpu-s17-full-preprocessing/report.md)
prepared: one exclusive node128allocated cores/32workers,864GiB RAM request,
800GiB RSS/720GiB Go soft limit,4H200112GiB owned/card,512GiB retained/16GiBscratch,
45hworker/46hcontroller/48hSlurm cutoffs. Explicit local layout candidate; peer
library default retained. No resource agreement or submission yet.8/16GPU options
remain available for future distributed execution; existing four-card route fits
the device array model, not a proven full-runtime guarantee.

Audit controller startup/source/count guards, bounded shutdown, shared/storage/
RSS/headroom watches and no hidden235GiB exit rehash. Long host validation and
normalization progress added without arithmetic changes/new large arrays;
independent reference and cross-chunk/controller tests pass. Request full numeric
agreement only after concrete configuration/reproduction is reviewable. No extra
tile benchmark or full run during this review.

### Approved first local-layout full trial (SCALING-083)

User directs proceeding with local after numeric resources/trade-off review.
Use exactly the proposed exclusive node/4H200/864GiBhost/512GiBretained/48h budget,
recorded in the full experiment budget.json. No fixed node; excludegnode03.
Configuration checks/commit precede submission, then reportID and yield without
monitoring. All profiles/checkpoints and partial-stage retention remain active.
Approval is not measured fulls17 feasibility, completion or a runtime estimate.

Full local-layout preprocessing job75819 is submitted with the exact approved
budget; [submission](../experiments/gpu-s17-full-preprocessing/submission.json).
Resultsfirst-01; retain guards/checkpoints/profiles and yield without monitoring.
No measured s17 cache/latency claim until completion and evidence review.

### Longer full preprocessing attempt with recovery (SCALING-084)

User requests100h available scheduler limit and inexpensive partial-work saves.
Prepare a replacement for75819 under the same approved resource caps, with97h
worker/98h controller, one-hour checkpoint warning, and explicit2h/adaptive
rolling saves. Validate completed sample/root-batch/Newton-prefix restart against
independent Go output, damage/source rejection and two-generation recovery before
replacement. Save no FFT workspace and perform no extra transforms. Model about
132GiB extra retained snapshots, within512GiB cap; full I/O overhead unmeasured,
periodic target about1%, forced shutdown save excluded from that target. Completed
canonical stages remain immutable; an in-flight transform is not recoverable.
See [contract](preprocessing.md#incremental-recovery),
[checks](../experiments/preprocessing-recovery/report.md), and
[full-run report](../experiments/gpu-s17-full-preprocessing/report.md).

Execution: replacement75832 submitted from dd9d86a with `resume-02 --resume` and
`afterany:75819`; old75819 then cancelled. Completed support observed and retained,
so discovery is reusable. Do not monitor; await user's completion ping. Exact
[submission](../experiments/gpu-s17-full-preprocessing/submission-resume-02.json).

### Larger CPU refactor comparison before GPU client integration (SCALING-085)

While fulls17 preprocessing runs, compare resident encoding at verifieds14,m2,t5
against the same pre-refactor671bf5e baseline. Separate cache load, file open,
native metadata and workspace setup from encoding. Four balanced old/new pairs,
one warmup and one measured complete encoding per process; both outputs must
match the historical independent-curve/systematic-verified canonical hash.
Collect separate profiles in both versions. Old source receives an explicitly
sealed progress-only patch so both versions emit native pass/block logs; timings
include logging and cannot be called pristine unlogged comparisons.
Reuse the previously approved32CPU/32GiBhost/24GiBRSS/30GiBcgroup/16GiBretained/
16GiBscratch/2h s14 envelope, no GPU and no new preprocessing. See
[runner/report](../experiments/cpu-encoding-regression/report.md).
If larger-size encoding stays near the small1–3% difference and setup overhead
is small in absolute time, record it and proceed with GPU integration; investigate
a substantial repeatable larger regression first. No pass/fail or performance
claim precedes completion and evidence reconciliation. Hand off without monitoring.

Execution: CPU comparison **76055 submitted**, revisione07f308; exact
[receipt/budget](../experiments/cpu-encoding-regression/submission.json).
Results `experiments/cpu-encoding-regression/runs/comparison-01/`, log
`experiments/cpu-encoding-regression/slurm-76055.log`. Preprocessing75832 untouched
and not inspected. No new-job monitoring; await the user's completion ping.

### Larger CPU comparison complete (SCALING-086)

76055 passes. See the authoritative [analysis](../experiments/cpu-encoding-regression/runs/comparison-01/analysis.json):
521source/31evidence/17cache/141baseline identities reconciled, full canonical
word checks pass,23min24s scheduler elapsed. Matched s14 encoding60.346→61.119s
(+1.28%); resident load1.894→2.540s, file open1.501→2.042s. Native plan setup
is essentially unchanged; workspace allocation samples are bimodal, with memory
clearing dominant in both profiles, so no fixed38x penalty is established.

The larger CPU regression gate is complete: record the small encoding cost and
proceed to GPU client integration when its implementation work begins. Shared
code decoder setup optimization remains a follow-up; no CPU rewrite/new benchmark
is needed first. Logging costs, one load outlier, allocator variability and all
sample ranges remain visible in the [report](../experiments/cpu-encoding-regression/report.md#completed-comparison-scaling-086).
Preprocessing75832 was untouched/not inspected; no fulls17 result is claimed.

### GPU client integration and validation (SCALING-087)

After the completed larger CPU comparison, implement the resident client from
verified `ScalingCodeData`, preserving CPU and old GPU defaults. Share the native
ten-step cyclic schedule; reuse width-selected GPU transforms, field recurrences,
peer leases and slabs. Keep client views/transfers/assembly in dedicated adapters.
No hidden slower memory mode or automatic fallback. [Design](gpu-encoding.md).

1. Source integration, pure host capacity/ABI checks and CPU regressions.
2. Bounded1/2/4GPU peer/local Go/CPU comparisons, both storage widths and actual
   s17 high-bit kernel/mapping checks; ownership, invalid/retry/caps/lifetime;
   shared preprocessing regressions and CUDA memcheck. Use the existing4GPU/
   4GiB,4CPU/8GiBhost small-validation budget; submit and hand off.
3. Reconcile evidence after completion; resolve correctness failures first.
4. When genuine s17 preprocessing is verified, admit CPU/GPU complete workloads
   separately and measure setup, encoding, communication, RAM/device peaks and
   canonical/packed output. Fulls17 packed sink integration remains a separate
   next step; resident source availability is not all memory-mode support.

The four-card resident array model is398.457GiB aggregate/104.004GiB per-card
maximum before metadata/headroom, with220.883GiB retained code/message/output
host arrays. No new measured runtime or capacity claim. Full allocations still
need explicit reviewed budgets. [Validation runner/report](../experiments/gpu-code-encoding/report.md).
Preprocessing75832 stays untouched and uninspected while this work proceeds.

Execution: integration validation **76426 submitted**, sourcebf2bffc;
[exact receipt](../experiments/gpu-code-encoding/submission.json). Results
`experiments/gpu-code-encoding/runs/validation-01/`, log
`experiments/gpu-code-encoding/slurm-76426.log`. No monitoring; await completion
ping before dependent work. Running preprocessing75832 was not inspected/modified.

### Full s17 preprocessing complete (SCALING-088)

75832 passes with reusable genuine support/P/G/spectrum, complete polynomial
identity and cache readback;523source/17evidence/14cache seals reconciled.
[Measured report](../experiments/gpu-s17-full-preprocessing/report.md#completed-full-preprocessing-scaling-088):
worker9h58min38s after reusing certified support (discovery21min38s in75819),
construction/identity/spectrum9h16min46s, sampled hostRSS348.393GiB on4H200.
Canonical data235.324GiB; client online file142.441GiB. Root construction8h33min57s
is the largest phase; no CPU/kernel cause or logging speedup is established.

Four periodic root saves cost78.525s (0.219% worker wall), retaining latest two
snapshots23.426GiB. Full partial-snapshot restart remains unmeasured. Keep the
large raw progress log/CPU profile; analyzer now streams large evidence and
filters selected events instead of loading gigabytes of JSON at once. Future
logging should reduce repeated short-stage volume while retaining phase/progress
visibility; any performance claim needs a matched comparison.

Preprocessing gate complete. Next admit a full CPU encoding baseline using the
verified file and complete the separately submitted GPU client validation before
full GPU encoding. All s17 encoding, packing/output and runtime/memory claims
remain unvalidated until those jobs pass; do not silently inherit preprocessing
budgets for client encoding. No new encoding job is launched by this review;
76426 is untouched and not inspected.

### Bounded GPU client validation complete (SCALING-089)

76426 passes ongnode10,4min28s. Genuine small codes1/2/4GPU peer/local,60direct
native32/64-bit cases,12CUDA memcheck cases, true34-bit positions and s17 short
kernel/peer regressions pass; zero CUDA errors/leaks. Shared preprocessing
regressions pass. [Evidence/provenance](../experiments/gpu-code-encoding/report.md#completed-validation-scaling-089)
reconciles544source/47evidence/76cache; three unrelated review-script snapshots
are explicitly retained and matched to producer hashes, executed encoder sources
match recorded revision. FullGPU client correctness validation is still limited
to smaller complete domains and s17 components. Next is full CPU/GPU workload
admission with genuine verifieds17 data/output checks; no automatic resource
increase or large run launched during this review.

### First full s17 CPU/GPU client jobs (SCALING-090)

User requests both now that preprocessing75832 and boundedGPU76426 pass.
[Shared probe/controller/report](../experiments/s17-full-encoding/report.md)
freezes the exact committed source, independently launches CPU and GPU, retains
profiles, phase/progress logs,34GiB packed outputs and all checks. CPU uses32cores/
768GiBhost request; GPU32cores/384GiBhost plus4H200112GiB cap/card. RSS/cgroup/Go
limits,64GiB new retained/16GiB scratch perjob and46/47/48h deadlines are explicit.
Per-job ceilings stay below previous full-run budgets, combined new retained
caps128GiB below512GiB envelope. No preprocessing rerun or existing cache deletion.

Before large loading each worker runs a genuine small Go/CPU or Go/CPU/GPU
pipeline, actual17-bit packing and34-bit verification-map checks. Full runs
separately measure load, seeded input, setup, one encoding, complete systematic
check,16scalar curves, canonical hash, tight output and disk readback. Compare
complete CPU/GPU hashes after both pass. Timings include phase profiling/logging;
no unprofiled speedup claim. No full-domain encoder restart exists, so retain a
conservative48h scheduler window and preserve completed phases/output/profiles.
Submit and hand off immediately; user will ping after jobs finish.

Fulls17 encoding jobs submitted: **CPU76645 /GPU76646**, independent, both frozen
to revisioned0c026. [Exact submission/caps](../experiments/s17-full-encoding/submission.json).
Results `experiments/s17-full-encoding/runs/first-01/{cpu,gpu}/`; logs
`cpu-76645.log` /`gpu-76646.log` in that experiment directory. No monitoring or
measurement claims after submission; await completion ping. Existing caches remain.

### s18 preprocessing: exact count before layout selection (SCALING-091)

User authorizes initial count and audit. [Recipe](../experiments/s18-preprocessing-admission/report.md)
uses oneGPU weighted sum of the existing3^s membership classes, avoiding an8GiB
bitmap; independentGo small counts and historicals16/s17K gate the s18 result.
Shared class decoder preserves criterion/normal classifier outputs; full APIs
remain s<=17.1GPU/512MiB owned ceiling,4CPU/8GiBhost/6GiBRSS,2GiBretained/4GiBscratch,
20min scheduler within prior small ceilings; immutable source and profiles/logs.
Do not inspect/change encoding76645/76646 or monitor after submission.

After exactK, update capacity/file models and present choice: distributed resident
layout (current1536GiB product arrays imply16power-of-two GPUs at112GiB/card,
at least4nodes) plus host-array distribution, versus an optional lower-memory
strategy with explicit computation/transfers/I/O/time costs. Grid512GiB and final
8K+768GiBhostarrays exclude transient/cache/headroom. No fulls18 run, new transport,
large budgets or slower memory option authorized from this initial study alone.

s18 dimension/audit **76647 submitted**, frozen sourcebb524d3,1GPU/small ceilings.
[Receipt/results locations](../experiments/s18-preprocessing-admission/submission.json).
No monitoring; await completion ping. Fulls18 preprocessing is not submitted;
CPU76645/GPU76646 unchanged/uninspected.

### s18 exact count/audit complete; choose full design next (SCALING-092)

76647passes:K16300262095,N68719476736,37.4ms weighted GPU sum excluding setup,
59s suite;560source/29evidence/4cache seals and independent/known references pass.
Exact current-layout files950.170GiB, final host889.446GiB, discovery770.893GiB,
device products1536GiB; peaks unknown.16power-of-two cards at112GiB/card implies
fournodes and still needs host distribution. Existing single-node RAM/512GiB
storage budget does not admit fulls18. Recovery envelope another528.001GiB.

Present distributed resident design (preferred speed-first direction) versus
optional lower-memory route with concrete memory/time/transfers/network/I/O/
storage tradeoffs; neither chosen/implemented by this count review. Audit easy
host-lifetime savings, retain modular shared kernels, and do not relax existing
full APIs or claim runtime from count speed. [Evidence/audit](../experiments/s18-preprocessing-admission/report.md#completed-exact-count-and-memory-audit-scaling-092).
No new GPU job/fullallocation or encoding76645/76646 inspection.

### Full s17 CPU baseline passed; GPU guard correction next (SCALING-093)

76645passes:fullcode load29min12.498s,encoding1h45min11.087s,sampledRSS427.845GiB,
scheduler2h22min49s. Allsystematic/16scalarcurves/range/hash/34GiBpacking/diskreadback
checks pass, CPU-only with32workers. Source554/11evidence/37cache reconciled.
Record as measuredresidentwide,not validation of all proposed memorymodes.

76646fails cgroupguard360GiB before firsttransform:GPUsetup398.463GiB owned
aggregate succeeds;processRSS221.577GiB below320GiBguard,sourcecache~143GiB pushes
total. No verifiedword/timing, failedrecord554/16evidence/34cache reconciled.
Initialhost/cgroupplaninsufficient forcache;finiteTERM/KILLcouldnotreapworker,
SlurmFAILED1:0. Propose512GiBhost/480GiBcgroup with unchangeddevice/RSS/Go/compute
caps,fastresidentlayout,andCPUhashmatch;no replacementsubmitted inthisreview.
[Exactmeasurements/failure](../experiments/s17-full-encoding/report.md#completed-first-attempts-scaling-093).

### s18 preprocessing memory design and comparison (SCALING-096)

User authorizes these concrete prototypes and measurements before choosing the
full s18 route. This work proceeds alongside the separate s17 GPU encoding retry
proposal; it does not rerun CPU encoding or authorize full s18 preprocessing.
The [experiment report](../experiments/preprocessing-memory/report.md) tracks
scripts, source-derived lifetime models, validation and eventual measurements.

1. **Audit host lifetimes and prototype streamed spectrum output.** Identify
   support/P/root/G/recovery aliases and stage boundaries. Do not count the root
   checkpoint twice or alter caller-owned immutable data. Existing GPU product
   buffers are already released before the final transform. Prototype a bounded
   download-to-writer using the same GPU transform; final s18 host-array payload
   projects889.446→377.447 GiB with a1 MiB tile, while earlier discovery and product
   peaks remain. Status: audit and low-level primitive correctness/memcheck passed76704; bounded
   transfer component measured. Full workflow memory savings and disk costs remain
   unvalidated; proceed to step2.
2. **Validate/integrate explicit export with scoped host ownership.** First
   compare small canonical spectra against independent scalar arithmetic, then
   integrate atomic canonical code/G publication and safe release of dead caller
   references. Preserve P*G verification, format/digests and recovery guarantees.
   Measure host RSS, cgroup/cache and device allocations, setup, transform,
   transfers, persistence and readback separately. No full-size mode is claimed
   from the low-level primitive alone. Keep resident preprocessing as default.
3. **Measure one representative host-backed tiled transform.** Reuse existing
   finite-field/vector kernels; introduce an explicit bounded slab schedule and
   all required transpose passes. Compare equal inputs/order/hashes with resident
   execution. Record host/device peaks, bytes and time for every pass, staging,
   optional scratch I/O and setup. Start within existing small budgets; agree any
   increase before submitting. Existing resident tile calibration is a reference,
   not a measurement of this host-backed schedule.
4. **Measure one split polynomial product.** Reuse the current product kernel,
   assemble overlapping coefficient blocks and compare against complete current
   and independent CPU products. Measure every subproduct, transfers, overlap
   accumulation, host output and temporary files. The proposed2-by-7 block final
   identity entails14 smaller products; full-size runtime penalty remains unknown.
   Steps3/4 status (SCALING-104): **bounded validation76756 passed**;
   [measured results and boundaries](../experiments/preprocessing-tiles/report.md#completed-component-validation-scaling-104).
   All independent CPU comparisons, hashes and CUDA memcheck pass. On four H200s
   at2^22 points, the8 MiB/card host-backed forward transform takes1.303–1.305 s
   versus235.820–236.090 ms resident, reducing owned allocations70.276→38.276 MiB
   aggregate while adding32 MiB host staging. Fourteen split products take
   3.019–3.020 s versus539.435–539.450 ms, reducing owned allocations
   102.276→30.414 MiB and adding4 MiB-minus4bytes host temporary. These are
   profiled bounded components, not fullsize time/peak measurements. The current
   tiled transform repeatedly gathers Taylor sources (3230.969 MiB H2D per32 MiB
   array) and launches thousands of waves. Review those costs in step5; do not
   adopt this schedule as a fast default or extrapolate its penalty to fulls18.
5. **Present a four-GPU versus sixteen-GPU decision.** Combine measured stage
   costs and memory lifetimes for a four-H200 hybrid; compare with a distributed
   resident layout on16H200/four HPC nodes. Include discovery, roots, Newton,
   identity, spectrum, verification, communication, checkpointing and publication.
   Separate measured costs, projections and unknown network/implementation costs;
   do not infer linear card scaling. Ask the user to choose any material
   memory–time/storage tradeoff before adopting it. Full s18 budgets remain separate.

Step5 comparison (SCALING-105) is [recorded with a reproducible model](../experiments/s18-preprocessing-routes/report.md).
The four-GPU hybrid requires tiled **base-grid discovery**, prefix-aware splitting
of the last three Newton products (3/7/13 contributing pairs), and final-spectrum
integration. Stage-aware Newton arrays plus one split temporary project697.446 GiB,
before overhead; an uncollected old prefix can raise retention to825.446 GiB.
Releasing command-owned support after root publication could reduce the live
stage model to576 GiB, but is not implemented. Discovery remains770.893 GiB.
The256.001 GiB export model is post-transform, not the host-tiled spectrum peak.
Sixteen GPUs across four nodes project96 GiB product arrays/card and balanced
host discovery/Newton payloads192.723/158.362 GiB/node, with genuinely sharded
host state. Network, checkpoints/publication and parallel roots are missing.
Recommend the distributed route for speed, including independent root work;
adding GPUs alone does not accelerate serial host polynomial work. Complete
runtimes remain unknown. User selected distributed prototyping (SCALING-106),
not a full-run budget or default change. Validate shared root/lifetime boundaries,
independent root subtrees and a bounded cross-node transport schedule before
full integration. Intermediate computation uses host/device RAM and direct
node-to-node messages; do not use shared-filesystem arrays for exchanges.
Persistence is a separate gate: use large buffered sequential writes, explicit
per-file ownership and controlled writer concurrency for canonical artifacts and
checkpoints. Measure call sizes/counts, bytes, write/fsync/readback latency and
aggregate load before combining distributed computation with full publication.
More GPUs are not assumed to improve shared-storage throughput. Start with one
writer and compare bounded concurrency with separate output ownership; retain
atomic completion, ordered canonical digests and restart verification. Avoid
per-element/per-block filesystem traffic and unbounded write tracing. Full-size
submission depends on both computation/transport and persistence validation.

SCALING-106 implementation: shared root and generator helpers now separate
normalized-root preparation from Newton/identity work without copying arithmetic
or changing public APIs. Generator work takes K/P; root-save metadata no longer
captures support. Complete Frobenius-orbit subset merge and root-publication
failure tests pass locally. This alone does not release a CLI/public caller's
support or prove a memory saving. [Native/GPU recovery validation](../experiments/preprocessing-root-boundary/report.md)
**passed validation77126** on HPCgnode13,4H200/4CPU/8GiB host request,4min9s.
Native/GPU recovery/export/race and CUDA memcheck pass;589source/45evidence/75cache
identities reconcile with one explicitly preserved ignored-source snapshot.
No measured support-release/RSS saving follows. [Two-node RAM transport gate](../experiments/preprocessing-transport/report.md)
**passed job77127** on HPC gnode13/gnode14, after explicit second-node budget
agreement ([reviewed results](../experiments/preprocessing-transport/report.md#completed-host-memory-exchange-scaling-108));
zero GPUs,2CPU/4GiB requested RAM per node,5s whole job. Complete34bit pattern
and roundtrip checks pass. At32MiB input/node, median forward time2.447ms
corresponds to6.385GiB/s remote payload per node (16MiB remote bytes/node).
Four-node GPU transport and distributed preprocessing remain unmeasured.
Independent root-worker timing, staged GPU/rank communication and actual bounded
normalized-root polynomial transfer/merge now pass the gates below. Large buffered
persistence also passes the bounded gate below; scalable rank ownership and
multi-level merge are next.
Full distributed roots/transforms remain unimplemented; bounded components do not
establish their full-size performance.

SCALING-109 next-work order is explicit:

1. Root/backend prerequisite77126 passed; use the same root/product arithmetic.
2. **Root workers including final merge: bounded gate passed.** Initial
   [comparison77148](../experiments/parallel-root-workers/report.md) established
   CPU/scalar/hash equivalence and identified N-sized bitmap overhead. Its
   fixed-reference setup differs from the matched follow-up below; retain it as
   historical evidence rather than the current performance selection. Fulls18
   and cross-node speed remain unmeasured.
   SCALING-112: [matched comparison77213 passed](../experiments/root-subset-validation/report.md#completed-matched-comparison-scaling-112).
   All CPU/scalar/hash, exhaustive/wide/race and both small CUDA memcheck gates
   pass. Four samples/configuration in bitmap/search/search/bitmap order with
   matched sorted CPU references: largest synthetic s17root262144 case mean
   3.427332s bitmap vs1.039159s sorted, both four workers including partition/merge.
   Sorted whole-root/four-worker ratio2.41; not fulls18 speedup. Process RSS
   4.455–4.685GiB bitmap vs0.5075–0.5097GiB sorted. Scalar membership checks remain
   complete; sorted avoids2GiB/validation ats17 while adding search work. Small
   s8/s12 cases show overhead/no general latency benefit. Recommend explicit
   sorted membership for measured sparse worker subsets, retaining bitmap
   defaults for ordinary/full-support preparation and cache loading. No default,
   density threshold, field-based switch or fullsize mode adoption. The root gate
   can now advance to GPU rank/staging integration; merge remains~30% of largest
   sorted operation and must be included in next measurements.
3. Then measure node-to-node GPU computation/communication, including host staging,
   synchronization and deterministic rank ownership. Host-only77127 is insufficient
   to select GPU count or claim a four-node full-size bandwidth.
   SCALING-116: [two-node GPU staged pipeline](../experiments/gpu-staged-transport/report.md)
   **retry77281 passed**, after correcting snapshot selection from failed77241.
   HPC2nodes/2H200/4CPU/8GiB requested host RAM total;34s job elapsed. At32MiB
   input/rank, matched host exchange is2.269ms and complete GPU/D2H/MPI/H2D/GPU
   pipeline is11.827ms (three-pass medians). Peak normal rank RSS421.016MiB;
   largest owned device allocation33.500MiB/card, pinned buffers64MiB/rank.
   Independent CPU/ownership/reverse-exchange checks and both CUDA memchecks pass;
   source/evidence/cache seals and profiles retained. Phase maxima are not additive,
   pipeline timing excludes independent correctness checks; job duration includes
   them. Field multiplication is the bounded producer/consumer, not a distributed
   FFT/root pipeline. No GPU-direct/four-node/fullsize inference or budget increase.
   The next normalized-root subset/transfer/merge integration has now passed
   the bounded gate below, using existing helpers and explicit sorted subset
   validation. Complete transfer, merge and canonical/CPU checks are included in
   pipeline elapsed time; intermediate arrays stay in RAM.
   SCALING-118: [bounded root/transfer/merge implementation](../experiments/distributed-root/report.md)
   **passed77285**, HPCgnode16/17,2H200/4CPU/8GiB requested host RAM total,
   2min36s complete job. All four historical CPU root hashes, partition/race,
   complete scalar/CPU/cross-rank coefficient checks and both CUDA memchecks pass;
   621 source/20 evidence/35 cache identities verify. Largest synthetic s17 subset
   (262,144 exponents):1.179829s median pipeline,1.010393s local-root phase,
   23.986ms exchange/wait/peer checks and101.660ms GPU merge. Two timed passes after
   warm-up, slowest-rank maxima, not additive. CPU reference/setup/persistence and
   profile reporting are outside pipeline clocks but included in whole-job time.
   Normal rank RSS401.129/410.523MiB; ownedGPU15.241MiB/card, no new pinned buffer;
   retained cache20.498MiB. Exchange includes arrival skew, not isolated bandwidth.
   Replicated bounded support/reference/final merges establish component correctness,
   not scalable support ownership or a multi-level merge tree. Full generator/
   Newton/transforms and fulls18 costs remain unvalidated; defaults/admission unchanged.
4. Separate persistence gate **passed77352** (SCALING-120):
   [buffered publication/concurrency evidence](../experiments/preprocessing-persistence/report.md),
   HPCgnode02/2CPU/4GiB requested host RAM/0GPU/NFS,1min45s complete job.
   Shared checksum/fsync/atomic publication, full readback, actual small CLI
   recovery/reference and full small concurrency race probe pass;628 source/
   14 evidence/106 cache identities reconcile. Fixed96MiB across4files per trial,
   direct64KiB vs4MiB coalescing,1/2/4 owners, mirrored two-sample order.
   Application calls1,536→24; publication medians direct0.336/0.268/0.199s vs
   buffered0.346/0.212/0.184s (1/2/4writers). Readback medians0.896–1.460s dominate
   and complete elapsed ordering is mixed. No buffer/writer default selected;
   no sustained/fullsize bandwidth inference. Buffers add up to16MiB/4writers
   plus copies, no added transforms/network/payload bytes/readback passes.
   Persistence max sampled cgroup charge362.695MiB, group RSS41.137MiB; final
   retained cache111.946MiB. Whole job cgroup high-water718.566MiB includes builds.
   Profiles and final normal/race data retained; only verified cheap synthetic
   payloads were pruned. All earlier preprocessing remains intact.
5. **Next implementation:** scalable support/rank ownership and a multi-level GPU
   polynomial merge using the already verified arithmetic/transport helpers.
   Remove bounded-test replication from the intended production workflow while
   keeping independent correctness references for validation. Integrate generator/
   Newton/distributed transforms and rank-owned checkpoint/final publication with
   shared atomic/checksum helpers; intermediate compute/exchange remains in RAM.
   Investigate coalesced verification reads during that integration, preserving
   all checks; measured readback dominance does not prove a read-buffer speedup.
   Any new buffer trades memory/copies against unknown latency until measured and
   must not silently become default. Do not launch another same-size I/O sweep
   as a substitute for complete-workflow implementation.
   SCALING-121: [rank-owned support/tree implementation](../experiments/root-merge-tree/report.md)
   **job77704 failed correctness** (SCALING-122). Shared routing preserves complete orbits and
   previous greedy ownership in bounded128KiB packets; non-coordinator ranks hold
   only local support and no full CPU oracle. Shared reduction supports odd/empty
   owners and1..64 logical ranks; one final owner, no duplicate final GPU merge.
   GPU maxima follow each owned subtree. Coordinator source remains resident;
   distributed discovery and large-product worker/FFT coordination are not done.
   Validate four logical ranks sharing2H200 across2HPC nodes,1CPU/rank/4GiB RAM
   per node,64MiB owned/rank≤128MiB/card and1GiB RSS/rank,15min scheduler. Hardware
   sharing adds context/coordination overhead with unknown runtime; this is an
   ownership-correctness gate, not a4GPU speedup or fulls18 memory demonstration.
   Normal timing passes exclude a separate artifact snapshot pass. Retain full
   support/transfer/state/final evidence, independent CPU references and profiles;
   all network data stays in RAM. No buffer/default/full-run admission change.
   CPU/shared/race checks pass, but the largest case's second timed pass logs a
   rank2→rank0 sender/receiver mismatch on131,073 coefficients, then final CPU
   inequality. Smaller normal cases pass; GPU memcheck is unrun. No resource guard
   triggered.635source/17evidence/42cache seals verify. Cause remains unknown;
   do not attribute it to GPU hardware or treat partial timings as validated.
   **Immediate next step:** checksum handshake and failure payload capture at the
   transfer boundary, with repeated bounded trials before GPU consumption. Preserve
   existing checks/defaults; evaluate any staging-copy workaround explicitly only
   after diagnosis. Larger/fullsize integration waits for this correctness gate.
   SCALING-124: **job 77782 failed during support-index reception**, largest
   case/sample 5, before GPU root computation. All 78 completed polynomial proof
   records matched; support packets were not covered. No paired failure snapshot;
   memcheck unrun. [Review](../experiments/root-transfer-diagnostics/report.md).
   SCALING-126: **77799 passed staged normal validation and CUDA memcheck**;
   22 normal passes, 516 paired proof endpoints, zero CUDA errors/leaks on four
   ranks. Largest partial synthetic case: 1.201 s median pipeline; 411.309 MiB
   largest normal process peak RSS per rank, 15.241 MiB owned GPU arrays per rank.
   [Evidence and boundaries](../experiments/mpi-owned-staging/report.md).
   Workflow remains failed from a subsequent 30 s profile-summary timeout; all
   four raw profiles recovered with offline symbolization disabled. Future shared
   tree summaries use that option after timings. Earlier direct-buffer failures
   remain unresolved; full s18 remains unrun. Next compare direct/staged modes
   with identical builds, proof coverage and admission. Staging remains explicit:
   512 KiB host scratch/rank (2 MiB total), one CPU copy per send/receive, unknown
   isolated runtime penalty. Do not infer cause or change defaults from a clean
   staged run. SCALING-128: the [same-build comparison](../experiments/mpi-buffer-comparison/report.md)
   **77868 passed staged-a and failed direct-a**. A paired capture records
   rank1→rank0 host-payload disagreement on the same HPC node, before receiver
   GPU work. Sender and receiver hashes each stable locally; 10,239 coefficients
   received as zero. Later direct-b/staged-b unrun; no speed ratio or causal
   diagnosis. Staged-a largest partial fixture median 1.218 s; normal process
   peak RSS 410.676 MiB/rank; CPU/state/proof/memcheck checks pass.
   Keep direct marked failed and staging explicit (512 KiB host scratch/rank and
   CPU copies; isolated speed penalty unknown). Next isolate the host-buffer fault
   in a small host-only reproduction, separately from arithmetic; retain validated
   explicit staging for further bounded distributed discovery/products/FFT work.
   No full-size capability or production default follows.
   SCALING-130: [host-only78000](../experiments/mpi-host-buffers/report.md#review-of-78000)
   reproduced a direct cross-node host payload failure at cycle0/case1, without
   CUDA/arithmetic or forced reclamation. Both staged controls passed256 handoffs
   /512 proofs. Direct-reclaim unrun; source cause unknown. Same2-node/4-core/
   8 GiB host, zero GPUs;29 s elapsed. SCALING-132: TCP control78001 timed out
   on first staged transfer (90 s test deadline), zero handoffs/proofs, no memory
   guard failure; later arms unrun. [Evidence](../experiments/mpi-transport-control/report.md#review-of-78001).
   No speed/fix/corruption conclusion from the unusable control. SCALING-134:
   [78009 native logs](../experiments/mpi-transport-discovery/report.md#review-of-78009)
   prove UCX PML selection on all ranks in both staged controls and direct arm.
   Staged arms pass 256 handoffs / 512 proofs each; direct cross-node root fails
   at cycle0/case1 with paired captures. No guard failure; cause not established.
   SCALING-136: [78218 cache-disabled host replay](../experiments/ucx-registration-cache/report.md#review-of-78218)
   passes all four arms, 1,024 handoffs / 2,048 endpoint checks. Requested flags,
   actual-node UCX1.18 config and native UCX selection verified. Both direct arms
   pass; original failures remain failed. Largest logged RSS296.418 MiB/rank;
   scheduler1min2s, zero GPUs. Supports cache interaction under the probe, not a
   permanent runtime repair or full-size cost estimate. SCALING-138:
   [GPU-tree78249](../experiments/ucx-cache-gpu-tree/report.md#review-of-78249)
   passed three normal rounds and two CUDA memcheck rounds, but stopped on a
   warning-interleaved native JSON event after direct-b computation exited zero.
   Explicit derived recovery preserves raw failure and verifies every original
   CPU/state/proof/byte-hash check. Largest partial-case medians1.187/1.191/1.181 s;
   no complete crossover or fullsize result. Direct-b memcheck/staged-b unrun.
   SCALING-140: [78261 passed the full four-arm GPU crossover](../experiments/ucx-cache-gpu-tree/report.md#review-of-78261),
   including 88 normal passes /2,064 endpoint checks, 16 clean CUDA memcheck
   processes /96 further checks, all worker settings and native UCX selections.
   Largest partial-case medians1.247/1.153/1.247/1.155s; staged/direct pair ratios
   1.0819 and0.9267 reverse, so no consistent mode speed advantage. Normal peak
   RSS410.836–412.703MiB/rank; ownedGPU15.241MiB/rank, contexts additional;
   retained71.843MiB. No recovered/malformed events; strict per-rank streams.
   Bounded transport/tree gate now validated under explicit UCX cache control;
   earlier raw failures remain failed and fulls18 is unrun. No default change.

   **Next concrete integration:** stop repeating this small transport sweep.
   `reduceRootProduct` currently returns early on senders and gives a receiver
   complete host operands plus a single-executor multiply. Implement a collective
   product executor that keeps worker ranks available for later large merges:
   deterministic operation sequence, coefficient ownership, empty/tail handling,
   canonical checks, bounded RAM buffers and explicit memory/communication budget.
   Reuse current field/FFT/transpose kernels and verified transport, and retain
   an independent CPU reference for small collective product/FFT tests. Only then
   connect generator/Newton stages, distributed discovery without a full support
   copy per coordinator, and rank-owned checkpoints/final publication using shared
   atomic/checksum helpers. Extra communication/workspace/runtime are unmeasured;
   present their trade-offs and admit budgets before larger jobs. Retain both
   explicit validated transfer modes; no production/client defaults change.
   SCALING-142: [sharded transpose78279 passed](../experiments/distributed-transpose/report.md#review-of-78279):
   both32/64-bit modes, 16 global operations /7,312 endpoint proofs, exact saved
   output words and unchanged legacy root/support lanes. Empty/odd/tail owners
   and multi-chunk payloads pass; no full coordinator matrix/oracle. HPC2nodes /
   4cores /8GiB host /zeroGPU;1min18s scheduler. Largest64-bit single samples
   5.476ms staged /4.697ms direct; RSS248.145–249.312MiB/rank. Not bandwidth,
   GPU throughput or a fullsize estimate. The reference owns two host shards plus
   a tile (full2^36 grid /16ranks projects1TiB host total), not chosen production
   layout. Next expose existing GPU row/column vector kernels with global plan
   dimension/origin separate from bounded local device storage; validate both
   widths/directions/nonzero origins against CPU arithmetic before composing
   vector/transpose stages and Taylor dependencies. Reuse resident arenas and
   bounded host exchange. Memory/transfers/latency remain unmeasured; no default
   switch or bigger budget from the transpose result.
   Profile-report allowance remains90s within current controller/scheduler caps.

6. Compare complete elapsed time across practical allocations before choosing
   final GPU/node count or giving fulls18 runtime. Full-size/multi-node persistence
   remains unmeasured; larger storage or node/GPU budgets need separate admission.
   Preserve fast defaults, CPU clients and explicit memory–time choices.

Streaming adds no transforms or canonical output bytes, but synchronous chunk
transfers/writes may cost time and filesystem cache remains charged host memory.
No runtime penalty is assumed zero. Slower modes remain explicit command-line
choices when memory is available; use them for insufficient-memory cases only
when needed. The fastest validated resident path remains the default when it fits.

SCALING-096 bounded stream validation **76704 submitted**, executable prototype
commit46d16d2. [Receipt and results](../experiments/preprocessing-memory/report.md#first-validation-submission).
Existing4GPU/4GiB-owned,4CPU/8GiB-host and20min scheduler limits; no monitoring.
Wait for the completion ping before export integration or interpreting timings.

### Full s17 GPU retry with host/cache headroom (SCALING-098)

User authorizes retry and adequate guard margins. Prepare GPU-only fresh
`gpu-retry-02`, retaining encoding sourceed0c026,4H200112 GiB/card,32 CPU cores,
320 GiB RSS/288 GiB Go,64 GiB retained/16 GiB scratch and46/47/48 h deadlines.
Increase host request to640 GiB and total-memory guard to608 GiB: full320 GiB
process guard plus142.441 GiB source cache and34 GiB output cache leaves111.559 GiB
additional margin. This supersedes the512/480 GiB proposal. Existing node capacity
is about907 GiB; all resources remain single-node and gnode03 stays excluded.
Persist exact guard-trigger resource samples and compare final canonical/packed
hashes to passedCPU76645, without repeating the CPU run. Record the actual updated
controller separately from frozen arithmetic. [Recipe and checks](../experiments/s17-full-encoding/report.md#gpu-retry-with-conservative-host-headroom-scaling-098).
The separate spectrum validation76704 passed in its own review and is unrelated
to this retry's frozen encoder source.

SCALING-098 full GPU retry **76706 submitted**, fresh `gpu-retry-02`, frozen
encoding/probeed0c026 and prepared controller9855919. [Receipt](../experiments/s17-full-encoding/submission-gpu-retry-02.json).
Results `experiments/s17-full-encoding/runs/gpu-retry-02/gpu/`; scheduler log
`experiments/s17-full-encoding/gpu-76706.log`. CPU76645 remains the output reference.
No monitoring, result claim or unrelated-job inspection; await completion ping.

### Bounded spectrum primitive passes; integrate publication next (SCALING-099)

76704 passes on HPCgnode04/4H200/4CPU/8 GiB host,3 min59 s whole job;
561source/43evidence/74cache identities reconcile. All independent scalar s8/s17,
1/2/4GPU peer/local, error/reuse and CUDA memcheck checks pass, plus inherited
complete small workflows/regressions.32 MiB spectrum component: resident222–242 ms,
streamed215–218 ms with1 MiB tile; mean6.58% lower over two balanced samples.
This memory-hash-sink component is not disk publication, an end-to-end speedup or
a measured memory reduction. Full-size penalty/RSS remains unknown.
[Evidence/boundaries](../experiments/preprocessing-memory/report.md#completed-bounded-validation-scaling-099).

Step1 primitive gate is passed. Continue step2: explicit canonical artifact export
and scoped host ownership, atomic manifests, complete P*G and byte/digest/readback
checks against resident output. Retain resident defaults; no s18 admission follows.
Host-backed transform and split-product measurements remain steps3/4 before the
four-versus-sixteen-GPU choice. GPU encoding retry76706 remains uninspected.

### Explicit canonical export integration (SCALING-100)

User authorizes step2. Shared `PreparePolynomials` performs the existing complete
P/G construction and identity once; `WriteCode` exports canonical header/P/spectrum
using the passed streaming primitive. `Prepare` remains the resident default,
sharing the same private polynomial helper. CLI `--spectrum-tile-bytes` is explicit;
it drops only command-owned support/recovery references after identity, preserves
checkpoints/save callbacks, and uses existing hash/fsync/readback/atomic publication.
P/G references can die before final bounded readback; no forced GC is added.
Manifest schema and canonical bytes remain compatible. Source-derived final s18
export-stage arrays project256.001 GiB with1 MiB tile; earlier discovery, products,
device workspace and cache/headroom are unchanged. No fulls18 admission follows.

Bounded validation will compare complete streams with independent Go and resident
files, root/cache restart, CUDA-free verification, writer/range/lifecycle errors,
corruption and failed-publication recovery, plus API/CLI CUDA memcheck. Existing
small resident native/race/ASan workflows exercise the refactored common helper.
[Report/scripts/budget](../experiments/preprocessing-export/report.md): existing
4H200/4GiB aggregate-owned,4CPU/8GiBhost,2GiBretained/4GiBscratch,20min scheduler.
Runtime/publication/peak saving remain pending. Next after this gate: tiled FFT
and split-product measurements, then present the four-versus-sixteen-GPU tradeoff.
GPU encoding retry76706 remains uninspected. Submit and hand off without monitoring.

SCALING-100 **76710 submitted**, fresh `export-01`, implementation1deb2ef,
existing bounded resources. [Receipt/results](../experiments/preprocessing-export/report.md#first-validation-submission).
No monitoring; await completion ping before accepting export correctness or
choosing representative larger-memory/latency measurements.76706 remains uninspected.

### Complete bounded export gate passed (SCALING-101)

76710passes, HPCgnode04/4H200/4CPU/8 GiB host request,5 min28 s whole job.
568source/74evidence/169cache identities reconcile without overrides. Six1/2/4GPU
peer/local API cases and four complete s8 CLI stream workflows match independent/
resident canonical+G bytes. Root/cache restarts, immutability, error/reuse,
CUDA-free readback, corruption rejection and unpublished-output recovery pass;
API/CLI CUDA memcheck0errors/0leaks. Shared native/race/ASan regressions pass.
[Evidence and timing boundaries](../experiments/preprocessing-export/report.md#completed-export-validation-scaling-101).

Reviewer was corrected to recognize exactly two declared negative exits and their
specific reasons; default strict zero-success and all guard/hash checks remain.
No execution/producer data was modified or rerun. Step2 correctness gate passes;
full-size memory/time and256.001 GiB final-stage model remain unmeasured.
Proceed to step3 host-backed tiled transform and step4 split product, followed by
end-to-end four-versus-sixteen-H200 tradeoff selection. No fulls18 admission or
new job from this review. GPU encoding retry76706 remains uninspected.

### Full resident s17 GPU retry verified (SCALING-102)

76706passes, HPCgnode04/4H200/32cores/640 GiB host request;22 min11 s scheduler.
Encoding434.930 s (7 min14.930 s), code load318.948 s, setup106.844 s; sampled
host RSS221.591 GiB, owneddevice398.463 GiB at setup and return, cgroup peak
261.071 GiB including cache. All systematic/curve/range/hash/34 GiB packing/full
readback checks pass; complete CPU76645 canonical and packed hashes match.
554source/18evidence/39cache identities reconcile, plus exact controller9855919
and reviewed CPU-reference snapshot. Original failed76646 remains historical.
[Measured phases and limits](../experiments/s17-full-encoding/report.md#completed-full-gpu-retry-scaling-102).

Observed encoding-only ratio14.51× is one profiled sample on different HPC nodes;
load/cache state differs and whole-workflow ratios are not controlled speedups.
No automatic budget reduction or large rebenchmark follows. Resident CPU and GPU
s17 gates now pass. Continue s18 memory work (export gate76710 passed; host-backed
tiled transform and split product next), retaining alternative modes as unvalidated
projections and fulls18 admission separate. No new job from this results review.

### GPU vector-stage integration (SCALING-143)

The [persistent stage adapter](../experiments/gpu-vector-stage/report.md) now
implements separate upload, row/column execution and download, reusing existing
GPU arithmetic and capped resident storage. Global domain/affine origin is
independent of local capacity; consecutive calls retain the tile. No full host
grid, production layout, public ABI or default change. Bounded 32/64-bit CPU
oracle/rejection/reuse/CUDA memcheck validation78285 failed before GPU execution: remote node could not access the
node-local wrapper/cwd. Shared cache wrapper and explicit shared cwd now fix the
launcher, covered by a regression test; retry within the same two-node/two-H200
envelope **78286 is submitted**. GPU correctness and measurements remain pending. Existing executor s≤17
field admission is unchanged. After this gate: compose vectors/transposes and
distributed Taylor dependencies, then validate complete forward/inverse products
and s18 arithmetic before full-run resource admission. Launch joins, transfers,
communication and host work must be measured before choosing a production path.

SCALING-145: [78286 normal GPU stages passed](../experiments/gpu-vector-stage/report.md):
48 normal cases, saved everyword comparisons, both widths/axes/directions and
wide affine origins. Two HPC nodes/two H200s,31.209s normal suites,131.086MiB host
RSS/process and4.569MiB owned/card. Complete job failed at480s sanitizer cutoff;
wide instrumentation took136s/transform. Split retry retains all normal cases,
20 small sanitized cases/rank and one wide tail row/column per respective rank,
with two transforms per wide case. Wide zero-origin/extra reuse calls remain
normal-only.540s sanitizer allowance, same720s controller/15min scheduler and
resources; about5min sanitizer projection, no retry result yet. Full distributed
FFT/s18 admission remains gated on completion and composition.

SCALING-145 split sanitizer retry **78293 submitted**, source2a86336.
Results `experiments/gpu-vector-stage/runs/vectors-03/`; no monitoring, await
completion ping before composition. Same resource/deadline envelope.

### GPU vector-stage gate reviewed (SCALING-147)

[78293 component validation passed independently](../experiments/gpu-vector-stage/report.md):
48normal /42split-sanitized cases, all saved bytes, zero CUDA errors/leaks. Raw
controller reporting failure retained: summary check expected stderr, actual CUDA
summaries were stdout. Strict dual-stream parser/regression now handles both; no
GPU rerun required. Profiles retained and separately reported. Normal31.210s /
sanitizer287.750s /controller357.989s, HPC2nodes/2H200/4cores/8GiBhost request;
131.109MiB normal /167.059MiB sanitized host RSS per process,4.569MiB owned/card.
Split coverage limitations remain explicit. Next compose GPU vectors/transposes
and distributed Taylor dependencies, with independent end-to-end forward/inverse
checks before products, s18 admission or any larger resource budget. No production
layout/default switch; latency/memory/communications remain unmeasured at fullsize.

### Compose rank transposes and GPU vectors (SCALING-148)

[Implementation and bounded gate](../experiments/distributed-gpu-vectors/report.md):
shared rank orchestration, optional dedicated CUDA stage owner and independent
native CPU oracle. Forward column/transposes/affine-row and inverse reverse order;
24 measurements per execution, all repeated under small-case CUDA memcheck.
CPU ownership/order/race and remote shared-path preflight precede GPU work.
Validation78302 passed within existing2node/2H200/4CPU/8GiBhost,720s/15min limits.
No full FFT claim: distributed Taylor conversion is the next implementation gate.
Host reference can retain caller input plus two owned shards; full2^36/16rank
projection1536GiB host principal arrays before overhead, not selected production
layout/admission. GPU uploads/downloads add2N slots each per forward transform.
Keep fast resident defaults and target GPU arena reuse/bounded staging; fullsize
latency/memory/communications and s18 arithmetic/workflow remain unvalidated.

### Taylor-complete bounded FFT gate (SCALING-149)

Reviewed78302:24normal/24sanitized rank/pass results,480proof endpoints,688source/
32evidence/99cache identities verified. Normal2.722s /memcheck3.826s, controller
126.691s; logged hostRSS372.113/412.508MiB per process,1.571MiBowned/card on2HPC
H200nodes. No fullsize throughput projection from the single small samples.

[Distributed Taylor implementation/gate](../experiments/distributed-gpu-fft/report.md)
now connects shared source-window GPU updates to the validated vector/transpose
sequence. Parallel rank-owned target waves, operative-source-only transfers,
explicit quotient/remainder/level barriers, O(ranks) cursor metadata and one
reused bounded snapshot. Extracted GPU accessor/kernel is unchanged; no duplicate
arithmetic. CPU serial-window/race and independent full Horner/Lagrange checks
pass before allocation. Full native CPU FFT oracle, baseline separable regression,
exact source/packet review and all small CUDA memcheck cases are prepared.
Same2nodes/2H200/4CPU/8GiBhost and720s/15min envelope; MPI/GPU validation pending.

This is a host-shard correctness/control layout, not a production selection or
fulls18 support. Extra Taylor source snapshots repeat transfers, launches and
barriers; full costs remain unknown, existing resident defaults unchanged. After
this gate: distributed product/identity validation, s18 arithmetic admission and
GPU-arena/bounded-staging workflow composition (discovery/Newton/checkpoints/
publication), then full resource admission. Preserve logged setup/I/O costs.

SCALING-149 complete bounded FFT validation **78307 submitted**, implementation
bc6a88e. Results `experiments/distributed-gpu-fft/runs/fft-01/`; same admitted
resources/deadlines, no monitoring. Wait for completion ping before dependent
products or interpreting new GPU timings.

### Distributed product gate (SCALING-150)

Reviewed78307 complete FFT passed:24normal/24sanitized rank/pass cases plus
separablebaseline,240transpose+1788Taylor proof endpoints percomplete mode,
696source/41evidence/148cache identities and zero CUDA errors/leaks. Controller
135.343s, normal1.971s/sanitizer3.726s; hostRSS372.031/411.016MiB per process,
1.571MiBowned/card on2HPC H200nodes. No fullsize extrapolation.

[Distributed polynomial product](../experiments/distributed-gpu-product/report.md)
now uses two forward transforms, shared GPU pointwise kernel and inverse.
CPUHorner/Lagrange/schoolbook product and overlap tests pass; bounded MPI/GPU
validation prepared, including both exact-domain and zero-tail products, full
extension-field pointwise checks, right/source immutability and all small CUDA
sanitizer cases. Same2nodes/2H200/4CPU/8GiBhost,720s/15min budget; no new allocation.
We remain on step1 (large products/FFTs), not discovery.

A second bounded GPU tile is lazy; FFT-only memory/defaults unchanged. Product
control keeps two spectra across transforms; conservatively include caller inputs
and transpose work (six host shards, projected3072GiB aggregate at2^36/16ranks/
uint64 before overhead). This is not selected production layout/feasibility.
Three transforms and repeated transfer/barrier costs remain to be measured.
After bounded products: realistic GPU-resident large-product scaling/identities,
s18 arithmetic admission and root/Newton/generator integration before subsequent
discovery/persistence/full-pipeline gates. Fast resident defaults remain unchanged.

SCALING-150 distributed product gate **78321 submitted**, implementation0b6fd9c;
results `experiments/distributed-gpu-product/runs/product-01/`. Same resource/
deadline envelope; no monitoring. Wait for completion ping before product scaling
or integration. Fulls18 preprocessing remains unrun.

### Resident-storage implementation next (SCALING-151)

78321 product gate passed:24 normal/24 sanitized rank-product rows,12 direct
pointwise checks/mode,720transpose+5364Taylor proof endpoints/mode, clean CUDA
summaries and702source/42evidence/148cache identities. Controller141.151s,
normal2.172s/sanitizer7.084s; hostRSS372.293/415.930MiB per process,1.572MiBowned/card
on2HPC H200nodes. Largest4096-point normal products111.395–111.792ms, single
profiled samples; no fullsize estimate. Mainreference/progress table updated.

Proceed to [GPU-resident working storage](distributed-preprocessing-storage.md):
share communication schedules/arithmetic with the host reference; three reusable
device shards, GPU row/interleaved pack/scatter, bounded Taylor/transport buffers,
chunked operand upload/result readback. Prototype inside existing small budgets,
validate both widths/layouts and compare full costs before scaling. No additional
large host-reference calibration is required to establish the storage problem.

Trade-off: proposed s18 product arrays1536GiB GPU aggregate (~96GiB/card on16H200s),
versus current conservative3072GiB host-shard control model. Bounded staging is a
design target, not complete host-memory savings: discovery/Newton/support state,
caller/output buffers and I/O remain additional. Larger allocations/setup andGPU
packing costs unmeasured; reduced repeated staging is not a measured speedup.
No new default, resource admission or fulls18 claim. Stillstep1; discovery, generator/
verification integration, coordinated persistence and whole-pipeline scaling remain.

### Resident storage/transpose gate (SCALING-152)

Proceed without a fresh go-ahead when the next step is clear, including after
completion pings. Keep the long-job handoff/no-monitoring rule and concrete
resource admission requirements. The standing instruction does not authorize
resource increases or skipping correctness gates.

The [first resident-storage prototype](../experiments/distributed-gpu-storage/report.md)
implements three reusable GPU shards, one bounded device transfer tile and GPU
row/interleaved pack/scatter. It shares the rank communication schedule and proof
checks with the host adapter. CPU/race regressions and native/interface build
checks pass. Next: bounded two-node validation under the existing envelope, then
resident vector/Taylor/pointwise composition and complete product comparison.
Resident fullsize speedup/memory peaks are unknown. The main reference reports
this component's pending validation explicitly; we remain on step1.

SCALING-152: resident-storage validation **78392 submitted**, implementation
`f360747`, results `experiments/distributed-gpu-storage/runs/storage-01/`.
Same admitted resources; no monitoring. Wait for the completion ping, review
normal/sanitized output/proofs/allocations, then proceed to the next resident
composition gate without another go-ahead if results justify it.

### Resident vector composition (SCALING-153)

78392 passed:208 normal/208 sanitized storage rows,544 proof endpoints/mode,
710source/33evidence/835cache identities, zero CUDA errors/leaks. Controller
123.480s, normal4.924s/sanitizer4.024s; hostRSS376.137/413.750MiB per process,
1.583MiB owned/card,14.849MiB retained cache. Main reference updated.

Proceed with [resident vector composition](../experiments/distributed-resident-vectors/report.md):
shared kernel launcher and host/resident stage order, resident interleaved views,
third-slot preservation and no extra full host vector arrays. Boundary field scan
adds one device read per stage plus4bytes status readback; runtime cost unknown.
Plan retained lazily under the existing cap. CPU/race/native/interface checks pass.
Validate old host-tile stages and new resident forward/inverse +sanitizers inside
the same2node/2H200 budget. Then resident Taylor-window storage and complete
FFT/product integration, followed by matched larger products. No default, field
admission or resource increase; stillstep1 and no fulls18 claim.

Resident vector validation **78394 submitted**, source `4fe10dc`, results
`experiments/distributed-resident-vectors/runs/resident-01/`. Same admitted
resources; no monitoring. After completion ping, review baseline/resident output,
paired proofs, rejected-value nonmutation, third-slot preservation and reuse,
then proceed to resident Taylor-window storage if passed.

### Complete resident Taylor/FFT integration (SCALING-154)

78394 passed24 normal/24 sanitized resident vector rows,24 host-tile reference
rows,240 paired transpose endpoints/arm,715source/40evidence/147cache identities,
clean CUDA summaries. Controller122.265s,normal2.026s/sanitizer2.772s;RSS372.121/
416.020MiB per process,1.617MiB owned/card,14.217MiB retained cache. Main reference
updated. These are bounded diagnostics, not fullsize speedup.

Proceed to [complete resident FFT](../experiments/distributed-resident-fft/report.md):
shared Taylor Read/Send/Apply storage schedule, conversion level/pass order,
shared window arithmetic and complete FFT plans/order. Two bounded host buffers
and one capped device window replace full host source/target shards. At C192/
uint64:3072bytes/rank host and1536bytes/card GPU extra; local Taylor sources still
make bounded D2H/H2D round trips. Runtime/complete-workflow savings unknown.
Validate old complete host-tile FFT plus resident normal/sanitized forward/inverse
against native/scalar oracles under the same budget. Then resident pointwise/
products and larger matched measurements before discovery/generator/persistence
integration. No default, field-admission or resource increase; stillstep1.

Complete resident FFT validation **78396 submitted**, implementation `2ec5458`,
results `experiments/distributed-resident-fft/runs/fft-01/`. Same resource envelope;
no monitoring. After completion ping, independently verify full-reference/resident
outputs, Taylor/transpose coverage, CUDA checks and allocation reuse. If passed,
proceed to resident pointwise/products using data-left/data-right/scratch lifetimes
and matched measurement, without requesting another go-ahead.

### Resident polynomial products (SCALING-155)

78396 passed24 normal/24 sanitized complete FFT rows,24old complete reference,
240transpose+1788Taylor endpoints/arm,719source/41evidence/148cache identities,
clean CUDA summaries. Controller141.091s,normal2.371/sanitizer3.691s;RSS373.934/
411.531MiB/process,1.618MiBowned/card,16.077MiB retained cache. Main reference
updated. Tiny suites do not imply fullsize throughput.

Proceed to [resident products](../experiments/distributed-resident-product/report.md):
shared three-FFT operation spans/order and existing pointwise kernel; three slots
left/right/scratch reused, right spectrum preserved during pointwise/inverse.
Pointwise adds no array, but two canonical scans/status flags. Input upload and
result readback are included in resident product clocks; diagnostic spectrum
capture is explicitly included too. Host operands/schoolbook oracles/proof code
are shared. Validate old host-shard products plus resident normal/memcheck, exact
coefficients/zero tails, direct extension-field/alias/layout/range checks and reuse.
Same admitted budget; no default or field-admission change. Next: matched larger
costs before root/Newton/generator/discovery/persistence and fulls18 admission.

Resident product validation **78399 submitted**, implementation `a96d7f6`, results
`experiments/distributed-resident-product/runs/product-01/`. Same admitted resource
envelope; no monitoring. After completion ping, review old/resident products,
coefficient/base/tail equality, all three FFT routes, pointwise rejection/right/
scratch preservation and reuse. If passed, proceed to matched larger resident/
host cost measurement within admitted resources, retaining fullsize/s18 limits.

### Matched product sizes and transfer batching (SCALING-156)

78399 passed24 normal/24 sanitized resident products,24old reference,12direct
checks/arm,720transpose+5364Taylor endpoints/arm,724source/41evidence/148cache
identities and clean CUDA summaries. Controller153.300s,normalarm3.121s/
sanitizer6.476s;RSS374.566/414.418MiB/process,1.618MiBowned/card. Main reference
updated. Largest4096 products0.2347–0.2367s resident versus0.1080–0.1111s host;
resident timing includes extra validation capture/input-output transfers, so no
speedup inference. CPU profile foreign-call category78.69% includes transfer/MPI/
GPU waits and is not GPU kernel time.

Proceed to [matched comparison](../experiments/resident-product-scaling/report.md):
same2node/2H200 admission; s17 field synthetic productsN4096/16384,host/resident,
127/4096-word transfer tiles,3samples/pair, backend order alternated. Each buffer
grows1016bytes→32768bytes (+about31KiB), within unchanged128MiBdevice/1GiBRSS caps.
Measure constructor separately and retain both total clocks and per-rank net
clocks excluding the separately timed validation spectrum capture, without
removing checks. Schoolbook/proofs remain identical. Sanitizers coverN4096/
tile4096 only; earlier127-word coverage retained. Named phases reuse one source/
build/preflight/allocation, preserving completed results before later phases.
Projected250–400s controller inside720s/15min limits, unknown until measured.
Default paths unchanged; select subsequent larger/product-integration work from
measured batching/transfer/setup costs, not a presumed resident speedup.

Matched size/tile comparison **78432 submitted**, implementation `e76ef8a`, results
`experiments/resident-product-scaling/runs/matched-01/`. Same concrete budget;
no monitoring. After completion ping, verify every completed arm/sanitizer scope,
net/total timing identities, profiles and three-sample distributions before
choosing further transfer or pipeline integration work.

### Remove local Taylor host round trips (SCALING-157)

78432 passed14 arms:96 normal +8 small sanitized rank/products,728source/
124evidence/212cache identities, clean CUDA summaries,19.571MiB cache. Controller
230.175s. Both paths use GPU arithmetic; arrays reside in host RAM or GPU. At
N16384/tile4096 medians over3samples:host355.987–365.759ms,resident616.580–619.547ms
(two shapes). Tile growth helps resident only3.6–4.1%; capture0.066–0.079ms cannot
explain the gap. Normal RSS377.359/375.188MiB/process;ownedGPU1.575/1.791MiB/card.
Main reference updated with measured costs and the absence of a speedup.

Proceed to [GPU-owned local Taylor data](../experiments/resident-taylor-local/report.md):
shared source/wave/level/pass and arithmetic, direct row/interleaved local access,
remote snapshots/proofs unchanged. Same3arrays/windows/buffers; private3slot flags
track canonical values, invalidated on raw mutation and restored only by scans/
zero reset/successful closed arithmetic. Local mode scans when needed; source
addressing may be strided, so benefit remains unmeasured. Explicit mode only;
legacy/reference defaults unchanged.

Validate legacy products, local full-extension FFT normal/memcheck, local products
normal/memcheck and raw-upload/scatter/local-copy invalidation in both layouts/
widths. Keep guards out of benchmark setup. Then3samples each host/oldresident/
localresident atN4096/16384,tile4096, with existing net/total/capture boundaries.
Same admission/720s/15min; projected200–400s, unknown until measured. Choose larger
scaling/integration from these results; stillstep1 and no fulls18 support claim.

GPU-owned local Taylor validation **78460 submitted**, implementation `d327890`,
results `experiments/resident-taylor-local/runs/local-01/`. Same resource envelope;
no monitoring. After completion ping, verify all legacy/local FFT/product guards,
exact remote coverage and sanitizer results, then compare3sample distributions
before choosing further scaling or integration. Defaults remain unchanged.

### Larger dense products with scalable exact validation (SCALING-158)

78460 passed14arms:legacy products, local full-extension FFT/products normal and
sanitized,24cache-guard events and matched samples.733source/122evidence/388cache
identities, clean CUDA summaries,19.248MiB cache. Controller200.380s. AtN16384/
tile4096 local median net222.795–224.370ms vs host352.875–361.130ms:1.58–1.61x
faster; previous resident613.406–617.378ms. Matched local RSS375.418MiB/process,
ownedGPU1.791MiB/card (unchanged), sanitizer peak418.320MiB/process. Main reference
updated. This is not the production peer-engine/full-preprocessing baseline.

Proceed to [larger products](../experiments/resident-product-larger/report.md):
s17 field,N16384/65536/262144,host vs local-resident,3samples/backend. Both operands
dense, B allones; exact streaming XOR producer oracle and independent prefix
review check every coefficient in linear work. CPU/Python cross-check against
schoolbook; retain arbitraryN16384 references and small structured sanitizer.
Label structured data separately from arbitrary root products; no extrapolation.
N262144 crosses the s17 base-field cardinality without changing s.

Separate each size/one exact-domain geometry per normal arm to keep conservative
proof files below24MiB within32MiB cap; retain zero-tail/geometry reuse in small
references, assert inverse workspace reuse everywhere. Same2nodes/2H200/4CPU/
8GiBhost caps; mainarrays3MiB/card atlargestN, projectedcache32–50MiB.22arms,
projected250–500s inside720s/15min. No resource/default increase or dropped proof.
Future larger proofs need bounded storage planning before another size increase.
After a pass, progress toward distributed root/Newton executor integration and
s18 field admission rather than repeat tiny comparisons. Whole-pipeline discovery,
generator/verification and coordinated persistence remain separate; stillstep1.

Submitted as **78469**, `larger-01`, producer `5525143`;
[receipt](../experiments/resident-product-larger/submission.json).
No monitoring; await completion ping before dependent work or result review.

### Local roots into the distributed product (SCALING-159)

78469 passed all22 arms/52 rank outputs, including every structured coefficient,
arbitrary references, inverse reuse and small CUDA memcheck/leak checks.
738source/184original evidence/108cache identities reconciled. HPC gnode13/gnode14,
2H200/4CPU/8GiB requested RAM; controller4min13.462s, normal RSS383.594MiB/process,
sanitizer414.480MiB/process, ownedGPU4.612MiB/card, retainedcache32.303MiB.
Structured median net host/local resident seconds: N16384 0.349606/0.225291,
N65536 1.245009/0.591319, N262144 4.911230/1.553557. Resident speedups1.55/2.11/3.16×;
not full preprocessing estimates. Proof logs max12.924MiB within32MiB cap.
[Results](../experiments/resident-product-larger/report.md).

Proceed with [root merge integration](../experiments/distributed-root-merge/report.md):
each GPU constructs a normalized polynomial for disjoint Frobenius-closed roots;
both then cooperate on the final product using the existing resident driver,
FFT/Taylor/pointwise schedule and checked transports. Inject real coefficient
shards and an independent complete native CPU reference, plus scalar witnesses;
normalization means constant1, not necessarily leading1. No second arithmetic
implementation or backend-specific root recurrence.

Bounded gate: s17 field, N4096/16384/65536, root count N−4, one merge per arm;
arbitrary regression + small root sanitizer + three normal roots (5arms).
Support/native reference are intentionally replicated and complete local operands
exchanged only in this small diagnostic gate. This adds bounded host work/traffic;
it does not implement partitioned production support or claim zero global copies.
Release factor-engine workspace before distributed FFT work; enforce aggregate
128MiB owned GPU/card during overlap. No allocation/resource/default increase.
Projected controller3–6min inside720s/15min, full root timing unmeasured.

After success, replace diagnostic input exchange with partitioned ownership and
connect repeated/truncated products for Newton/generator identities through the
same executor. Explicit s18 field admission remains separate (tables/fixtures and
independent references); distributed discovery, coordinated restart/publication
and assembled scaling validation are still required before fulls18 preprocessing.

Root gate submitted as **78508**, `roots-01`, producer `0c16446`;
[receipt](../experiments/distributed-root-merge/submission.json).
No monitoring; await user completion ping before result review/dependent work.

### Bounded operand ownership routing (SCALING-160)

78508 passed5arms/12rank outputs and clean small root CUDA memcheck/leak checks;
743source/61original evidence/60cache identities reconciled. HPC gnode13/gnode14,
2H200/4CPU/8GiB RAM; controller148.668s, normal RSS390.387MiB/process, small
sanitizer416.391MiB/process, retainedcache18.609MiB. Final distributed net product
seconds N4096 0.087347,N16384 0.227747,N65536 0.602521. Largest slow local root
0.192915s; complete input1.763340s including native/scalar verification (up to
1.544547s). Separate post-call product/factor owned GPU2.356/3.103MiB/card; not
aggregate/physical peak memory. [Evidence](../experiments/distributed-root-merge/report.md).

Proceed to [routed inputs](../experiments/distributed-root-routing/report.md):
replace whole-peer-polynomial exchange with deterministic owner-to-coefficient-
shard tiles, reusing rank partitioning and MPI control/codec/proof helpers.
Share one CUDA-free scheduler across rank counts/owner choices; no arithmetic
or transport recurrence copy. Admit two owned outputs plus source/runtime memory.
At N65536 this removes about128KiB host peer storage/rank and halves aggregate
input network payload to131068bytes; GPU memory stays unchanged. More handshakes
may cost time. Keep explicit peer/routed selection and same-allocation baseline;
no automatic slower default. Input clocks now include shard assembly, so historical
peer-only exchange times are not a matched comparison. Diagnostic storage grows
slightly for saved input-shard evidence; projectedcache<32MiB.

Validate1/2/3/5rank CPU routing (uneven/empty shards, same/different owners,
source preservation, memory/range admission and transport errors), then5GPUarms:
peer N65536, small routed memcheck and routed N4096/16384/65536. Review every
coefficient, every expected operand-source proof and both owned input shards.
Use same admitted2nodes/2H200/4CPU/8GiB RAM,128MiB aggregate owned/card,1GiB RSS/rank,
128MiB cache/2GiB scratch/32MiB file,720s/15min; estimated3–6min controller, not
measured routed runtime. No resource/default increase.

This removes full peer-polynomial materialization, not replicated diagnostic
support/CPU reference or all host input shards. After success, integrate rank-owned
reduction and repeated/truncated products for Newton/generator identities through
the same executor, with s18 arithmetic admission, partitioned discovery/support
and coordinated restart/publication still separate. Still no fulls18 pipeline.

Submitted operand-routing gate as **78662**, `routing-01`, producer `868a580`;
[receipt](../experiments/distributed-root-routing/submission.json).
No monitoring; await user completion ping before dependent work/result review.

### Fulls18 remaining work after routed inputs (SCALING-161)

78662 passed5arms/10rank outputs, exact source-derived proofs, input shards,
native/scalar output references and clean small CUDA sanitizer. Actual producer
ca57b77 (implementation868a580),750source/63original evidence/76cache identities.
HPC gnode08/gnode10,2H200/4CPU/8GiB requested RAM; controller178.915s,
normal RSS390.715MiB/process, small sanitizer415.520MiB/process, cache21.002MiB.
Largest routed/peer net product0.601303/0.597966s, input assembly32.968/30.703ms;
one sample/arrival skew, not a stable regression/speedup claim. Full peer storage
131068bytes/rank removed; aggregate input payload262136→131068bytes. Separate
post-call product/factor GPU2.356/3.103MiB/card, not aggregate physical peaks.
[Evidence](../experiments/distributed-root-routing/report.md).

We remain at step1 integration, with bounded arithmetic, complete FFT/products,
local root generation/final distributed merge and coefficient routing validated.
Remaining concrete work, before a fulls18 preprocessing submission:

1. Connect the rank-owned root reduction tree to a reusable distributed product
   executor; support repeated and truncated Newton products and the complete
   polynomial identity check and generator spectrum. Current gate performs one
   bounded final merge, with diagnostic full support/native reference copies.
2. Partition actual discovery, grid and support state across ranks, preserving
   deterministic sampling, exact ownership and every correctness check.
3. Explicitly admit/validate s18 canonical arithmetic, parameter/size limits and
   GPU tables/plans against independent CPU/scalar references. Current distributed
   integration uses the s17 field; large evaluation grids do not imply s18 support.
4. Integrate coordinated checkpoints/restart and sharded final artifact assembly,
   checksums and publication into the distributed workflow; existing helpers alone
   do not establish recoverable multi-node preprocessing.
5. Run the assembled pipeline on small genuine code instances, verify complete
   artifacts against references, then a representative larger case including host/
   device memory, communication, setup and I/O. Select/admit GPU/node counts with
   headroom from those measurements, then launch fulls18.

This is substantial integration/scale validation, not readiness for a full launch.
Do not invent a percentage complete or an end-to-end runtime from tiny component
results. Capacity projections and broader GPU-count design are distinct from
resource admission. No new job launched for this requested status review.

### Assemble before further calibration (SCALING-162)

User requested necessary validation without an extended isolated-kernel series.
Proceed with one [integrated genuine-code pilot](../experiments/distributed-preprocessing-pilot/report.md):
existing coordinator GPU discovery/native reference, owned support/root factors,
sharded final root product, shared Newton prefix schedule and bounded sharded
squaring, complete P*G identity, canonical spectrum, coordinated prefix commit/
reload and final byte-identical canonical artifact. Reuse validated GPU kernels,
transport and exact route reviewers; no separate new kernel calibration jobs.

Two arms in one existing allocation: normal genuine s4/s6, smallest s4 CUDA
memcheck/leak. Focus CPU regressions on sparse ownership/iteration and new
checkpoint/publication boundaries, preserving existing polynomial/division tests.
Same admitted2nodes/2H200/4CPU/8GiB host,128MiB owned/card,1GiB RSS/rank,
128MiB cache/2GiB scratch/32MiB file,720s/15min. Estimate3–6min controller;
conservative normal log payload<14MiB/rank before other records. No budget change.

This implements a reusable repeated-operation executor; P/G remain sharded during
root/Newton/identity/spectrum work. Discovery and final artifact assembly use a
coordinator, CPU reference arrays are small diagnostic data, root reduction has
one level at2ranks, and reload stays within one allocation. Explicitly retain
partitioned discovery/publication, multi-level reduction, s18 arithmetic admission,
fresh-process recovery and representative scaling as remaining work. No fulls18
or performance acceptance claim; first measure the assembled correctness gate.

Submitted the consolidated genuine pipeline gate as **78898**, `pilot-01`,
implementation `32d0d12`; [receipt](../experiments/distributed-preprocessing-pilot/submission.json).
No monitoring; await completion ping before dependent work/result review.

### Partition discovery inside the assembled pipeline (SCALING-163)

78898 passed normal genuine s4/s6 plus the smallest CUDA sanitizer with zero
errors/leaks.759source/35original evidence/144cache identities, producer32d0d12.
HPC gnode14/gnode15,2H200/4CPU/8GiB RAM; controller129.545s, normal arm3.925s,
san3.875s, RSS372.371/414.961MiB/process, cache14.700MiB. Canonical code hashes,
all intermediate prefixes and all routes match independent native preprocessing.
Complete s4/s6 case times2.112602/0.426373s include setup/oracles/checkpoint/I/O,
so cold first-context effects preclude scaling comparisons. [Evidence](../experiments/distributed-preprocessing-pilot/report.md).

Next [assembled discovery gate](../experiments/distributed-discovery-pilot/report.md):
local native range enumeration and monomial lists, rank-owned sample grids,
resident two-axis base evaluation plus extension interpolation, local support
union bits and collective exact integer stopping counts. Rank0 supplies the
original random-byte stream in global-good order using bounded coefficient tiles;
compare its digest and sample count to the independent native oracle. Shared
sampling width/decode/mask helpers preserve the ordinary implementation.

Route discovered indices directly to a deterministic Frobenius-orbit owner;
that rule does not promise balanced loads (actual s4 roots62/35, s6 roots1159/751).
Only a small support archive for reference/persistence is gathered afterward;
root computation uses local routed subsets, not that archive. Final publication
still gathers small arrays. Multi-level roots,s18 arithmetic,restart/streamed
publication and representative fullsize admission remain. Retain the coordinator
mode explicitly; one normal s4/s6 arm and smallest s4 sanitizer in the same prior
2node/2H200 resource envelope, with no new kernel-calibration series.

Submitted partitioned discovery in the assembled pipeline as **78909**,
`discovery-01`, implementation `dfc868e`; [receipt](../experiments/distributed-discovery-pilot/submission.json).
No monitoring; wait for completion ping before dependent work/result review.

### Fresh-process continuation and bounded publication (SCALING-164)

78909 passed both integrated arms: genuine s4/s6 sharded discovery through exact
canonical artifacts, and clean smallest CUDA sanitizer. Producerdfc868e,
766source/35original evidence/144cache identities. HPC gnode15/gnode16,
2H200/4CPU/8GiB RAM; controller141.458s, normal/san arms3.174/2.524s,
RSS374.676/410.871MiB/process, cache14.764MiB. Entropy/sample counts and artifacts
match independent native output and78898. Post-call discovery/final ownedGPU
0.075245MiB/card excludes context/transients/factor peaks. [Evidence](../experiments/distributed-discovery-pilot/report.md).

Proceed with [restart/streamed publication](../experiments/distributed-restart-pilot/report.md):
load bounded root/prefix8 files with trusted support/shape/hash/field/padding and
memory checks before GPU work. Fresh MPI processes skip discovery/roots, continue
remaining Newton stages and repeat complete identity/spectrum/canonical checks.
The same rank count is required; arbitrary node loss/elasticity are not claimed.

Stream rank-ordered canonical sections through one bounded tile, retaining the
previous gather default unless stream mode is explicit. Remove12*N bytes of full
publication arrays plus about8*N+8*K serialized buffers on the coordinator;
retain diagnostic native arrays. Extra unified G file costs4*(N−K) bytes beside
shards, runtime unknown. Keep32/64-bit representation and typed transport shared.
No extra FFT or CUDA kernel. One allocation: cold genuine s4/s6 then fresh-process
resume; no repeated GPU sanitizer because native kernels unchanged. Focus CPU/race
and corruption/admission tests on new host boundaries, reusing exact route/artifact
reviewers. Same admitted2nodes/2H200/4CPU/8GiB RAM,128MiBowned/card,1GiBRSS/rank,
128MiBcache/2GiBscratch/32MiBfile,720s/15min; estimated3–6min controller.

Remaining fullsize boundaries are s18 arithmetic admission,more ranks/multi-level
roots,streamed diagnostic support/reference removal,actual failure recovery and
representative capacity/performance validation. No fulls18 launch implied.

Submitted cold/fresh-process resume with streamed publication as **78915**,
`restart-01`, implementation `98695bc`; [receipt](../experiments/distributed-restart-pilot/submission.json).
No monitoring; await completion ping before result review or dependent work.


### Restart verified; canonical s18 field admission (SCALING-165)

78915 passed cold and fresh-process prefix8 restart with streamed canonical/G
publication for genuine s4/s6. Both ranks loaded saved root/prefix state, skipped
discovery/root computation and completed remaining Newton/identity/spectrum with
identical artifacts. Controller2 min2.635 s; host peak RSS373.039 MiB cold /
372.965 MiB resume, post-call ownedGPU0.075245 MiB/card (not peak/context),
retained cache15.216 MiB. [Evidence](../experiments/distributed-restart-pilot/report.md).
The preceding submission/pending statements are historical; this is the reviewed
outcome. Fixed-rank restart is validated; arbitrary failures/elasticity are not.

Proceed with [bounded s18 field admission](../experiments/s18-field-admission/report.md),
reusing the existing recurrences and native/scalar oracles. Admit s18 server
metadata and support widths; preserve full-array/native/GPU guards and ordinary
CPU lookup defaults. Explicit server lookup tables need less than3 MiB/set on
host/device (s17 less than1.5 MiB), within existing caps. No extra transform,
transfer strategy, slower default or larger resource admission is introduced.

One allocation:32/4096-value full-extension forward/inverse FFTs and exact base
products, then32-value FFT/product sanitizers for the new field. Maintain complete
output/transpose/Taylor proofs, profiling, shared-node preflight and checkpointed
phase evidence. This tests s18 arithmetic, not full2^36-value preprocessing.
After passing, integrate more ranks/multi-level root ownership and remove full
coordinator diagnostic/support arrays, then measure representative larger scaling
before selecting/admitting a fulls18 topology/budget. Avoid repeating unchanged
small gates without a new correctness boundary.

Submitted **78917**, `field-01`, frozen implementation `3a8f317` within the same
two-node/two-H200 envelope. [Receipt](../experiments/s18-field-admission/submission.json).
No monitoring; await completion ping before dependent work/results review.


### s18 arithmetic verified; bound coordinator diagnostics (SCALING-166)

78917 passed all canonical s18 bounded FFT/product arms and smallest memchecks:
16 normal/8 sanitized rank outputs,zero errors/leaks. HPC2H200/2nodes/4CPU/8GiB
requested RAM; controller2min25.876s,normal peak RSS378.676MiB/process,sanitized
414.059MiB/process,maximum reported ownedGPU3.118MiB/card (contexts/transients
additional),cache16.478MiB. [Evidence](../experiments/s18-field-admission/report.md).
Earlier submitted/pending text is historical; arithmetic admission now has bounded
evidence. Genuine s18 discovery/root/generator/fullsize execution is still unrun.

Proceed with [coordinator-memory integration](../experiments/distributed-coordinator-stream/report.md):
stream sorted support to the canonical file through the existing tile/codec; retain
only rank-local supports. Use checksummed native reference files from separately
measured bounded setup instead of retaining/rebuilding full CPU oracle arrays in
the distributed job. Preserve exact support/sample/entropy/canonical and complete
P*G identity checks. Reference files remain validation inputs, not discovery inputs.

Explicit retained mode only, requiring distributed discovery and streamed output;
old native-oracle/gather defaults remain. Minimum removed coordinator payload is
8N+20K+4 bytes at current32-bit field width; other native transient setup is also
skipped but its full memory saving is unmeasured. Bounded copy/codec buffers and
reference-file reads replace arrays; reference file copies/extra I/O and reusable
input storage are reported,with runtime trade-off unknown. This is an experimental
validation layout,not a new default or a claim of fullsize native reference
availability. One cold/fresh-process-resume allocation using existing kernels;
no repeated CUDA sanitizer. Same resource envelope and source/reference preflight.
After passing,larger rank counts/multi-level root ownership and representative
scaling/capacity admission remain before fulls18 submission.

Submitted **79202**, `coordinator-01`, implementation `bf2eb86`;
[receipt](../experiments/distributed-coordinator-stream/submission.json). Same admitted
two-node/two-H200 budget. Do not monitor;wait for completion ping.


### Repair runtime input packaging before retry (SCALING-167)

79202 failed after13.676 seconds,before GPU setup or cold/resume math. The source
snapshot excluded the required experiment JSON manifest; local tests had supplied
it directly. This was an avoidable packaging bug,not arithmetic evidence. Keep
failed raw results/receipt and mark the coordinator integration unvalidated.

Move the active manifest to experiment root,admit that exact JSON input path to
the existing bounded Git-blob snapshot,and regression-test selector inclusion/
continued exclusion of results/readiness JSON. Before submitting coordinator-02,
create the actual committed-source snapshot and verify/copy all real reference
inputs from its manifest. No extra calibration job or Go/CUDA arithmetic change.
Retry the same two-arm suite and admitted resources; preserve failed run/cache.
[Failure and correction](../experiments/distributed-coordinator-stream/report.md#failed-launch79202-and-packaging-correction-scaling-167).

Real Git-blob snapshot/input-copy check passed on f6e743e (786 source files,
12 reference inputs/69,746bytes). Submitted retry **79213**,coordinator-02,after
freezing that evidence as53271bf. [Retry receipt](../experiments/distributed-coordinator-stream/submission-retry.json).
Same resources;no monitoring until completion ping.


### Coordinator integration passed;four-worker collectives (SCALING-168)

79213 passed genuine s4/s6 cold+fresh-process prefix8 resume with streamed support
and retained native references. Verified786 source/41 evidence/203 cache files,
controller2min15.180s,cache15.355MiB,HPCgnode09/gnode11,2H200/4CPU/8GiB RAM.
Cold/resume RSS373.082/371.145MiB/process,post-call ownedGPU0.075245MiB/card
(context/transients/factor peaks excluded). Full coordinator archive/native arrays
are absent in this explicit pilot mode; no fullsize RSS/speedup inferred.
[Evidence](../experiments/distributed-coordinator-stream/report.md).

Proceed with [four-worker collective integration](../experiments/distributed-four-worker/report.md)
before more-rank roots/discovery. Reuse FFT/product recurrences,typed MPI codecs,
Taylor schedules and exact native/scalar/schoolbook references. Generalize existing
reviewers to all peer rounds,without duplicating arithmetic or retaining pair-only
proof assumptions. Existing two-worker defaults remain explicit.

Same2nodes/2H200/4CPU/8GiB requested RAM:2workers/card,1CPU/worker;64MiB ownedGPU
cap/worker bounds128MiB/card aggregate. Per-worker arrays shrink,aggregate payload
is unchanged;field metadata and CUDA contexts duplicate. Extra sharing/CPU/routing
cost is unknown and may slow this bounded test; it is not a new performance default.
Use one normal32/4096-value FFT/product suite and smallest32-value sanitizers
for the new worker layout. Then integrate rank-owned multi-level roots/discovery
and perform representative scaling before a fulls18 topology/budget submission.

Submitted **79239**,workers-01,implementation139d75e after recording real snapshot
preflight372cf19 (790 files;reviewer passes from frozen source).
[Receipt](../experiments/distributed-four-worker/submission.json). Same2H200/2nodes/
4CPU/8GiB request,4workers with64MiBowned each/128MiBcard aggregate. No monitoring
until completion ping.


### Four-worker collectives passed;remaining fulls18 integration (SCALING-169)

79239 passed all32 normal/16 small sanitized outputs,8 clean error/leak summaries.
HPCgnode08/gnode09,4workers sharing2H200s,4CPU/8GiB RAM,controller2min27.292s,
normal RSS378.047MiB/process,sanitized413.871MiB,reported ownedGPU3.095MiB/worker
(two/card;contexts/transients extra),cache16.531MiB. Verified790source/78evidence/
100cache files. [Evidence](../experiments/distributed-four-worker/report.md).

Next implementation:generalize rank-owned root reduction beyond the assembled
pilot's two-owner final merge,reusing the now-validated collective executor.
Then remove pair-only discovery/count/support/control and checkpoint-commit
assumptions;carry Newton/completeidentity/spectrum/streamed artifacts through
that topology. Algorithms already exist; preserve their representation/checks
and share implementations instead of adding separate size-specific procedures.
The current genuine integrated pilot remains s4/s6,two workers;the s18/four-worker
result is bounded arithmetic only.

Validate the assembled topology on small genuine cases,then a representative
larger workload rather than repeating already-closed micro-gates. Verify saved
completed stages/prefixes and interruption/relaunch at that topology. Record total
host/device peaks,communication,I/O and complete latency,including setup and
persistence. Choose finalGPU/node count,storage,headroom and deadline using those
results;full-run admission remains separate. Any memory-time trade-off remains
explicit/optional under the existing policy. Then launch fulls18.

The maintained [remaining-work table](encoding-status.md#remaining-work-before-full-s18-preprocessing-scaling-169)
is the current checklist. No new job submitted for this evidence/status update.


### Hierarchical sharded root implementation (SCALING-170)

Implement the next root step as growing isolated MPI groups2,4,...,not repeated
whole-world products for every subtree. Sibling groups execute concurrently;
all intermediate products remain base-coefficient shards. Reuse one generalized
owner/shard operand router and the maintained product executor. Stage admission
uses leaf counts,field-domain cap and minimum canonical matrix dimensions;unequal
child domains are handled by bounded interval redistribution. No fixed s or
language/backend split is introduced into the schedule.

MPI groups own explicit communicators/staging and borrow the root's locked thread;
closing a child must not finalize/unlock the root. Failures abort the original
job before blocked group cleanup. Counts stay integer64-bit metadata. Preserve
legacy world codecs/defaults and test their existing owner-routing semantics.

Validate16/4092 synthetic s18 roots on4workers/2H200,then smallest16-root sanitizer
in one allocation. Check native leaves/subtrees/final output,scalar witnesses,
all per-group FFT/transpose/Taylor proofs and actual inter-level source hashes.
Native preflight covers exact leaf counts/domains before submission;real frozen
snapshot preflight is required. [Report](../experiments/distributed-root-hierarchy/report.md).

Trade-offs:three extension arrays per group domain;current child,two routed inputs
and result host shards may overlap. No full intermediate gather. Per-stage GPU/
communicator setup,metadata and host/network transfers add unmeasured cost;existing
faster/default paths remain. Same physical budget and64MiB/worker ownedGPU cap,
128MiB/card aggregate;no resource increase. Production strategy selection follows
complete measurements. Fulls18 worst-case generator capacity remains unmeasured.
After this passes,integrate more-worker genuine discovery/Newton/identity/spectrum
and coordinated persistence,then meaningful assembled scaling/full-run admission.

Submitted **79376**,hierarchy-01,implementation6785af2 after actual-source
snapshot preflight6bbd8f5 (798files/3,675,323bytes;reviewer passes from snapshot).
[Receipt](../experiments/distributed-root-hierarchy/submission.json). Same physical
resources/aggregate caps;no monitoring until completion ping.


### Hierarchy passed; connect genuine discovery (SCALING-171)

79376 passed:16 normal and8 sanitized worker/product outputs,4 clean CUDA
error/leak summaries;798 source/51 evidence/100 cache hashes reconcile. Complete
controller runtime2 min20.307 seconds;normal arm6.189 seconds;normal peak logged
RSS386.105 MiB/worker,sanitized415.605 MiB;reported ownedGPU3.118 MiB/worker maximum,
excluding CUDA context/driver. Two HPC nodes/twoH200/four CPU cores/8 GiB requested
host RAM. [Measured report](../experiments/distributed-root-hierarchy/report.md).

Proceed with genuine s4/s6 partitioned discovery directly feeding the four-worker
hierarchy,sharing the existing discovery and root executor/review code. Preserve
original global-good random-byte order,integer phase/sequence bounds,closed-orbit
ownership,all routing proofs and independent native references. The count exchange
now supports power-of-two ranks through64;only2/4 have an admitted test entry.
Do not claim tested support beyond the actual allocation.

Use a single composed profiled normal arm under the unchanged2node/2H200/4CPU/
8GiB request,64MiBowned/worker=128MiB/card,1GiBRSS/worker,128MiBcache/2GiBscratch/
32MiBfile,720s controller/15min scheduler. No CUDA arithmetic changes or repeated
sanitizer-only allocation;79376 and previous genuine pilots retain that evidence.
Expect2–4 minutes excluding queue,including build/setup/profiles/review;unknown
larger-scale runtime. Native preflight checks actual K,leaf counts and subgroup
domains before submission,not guessed balanced supports. Replicated bounded native
references are diagnostic only;this is not the production memory strategy.

Then carry Newton,complete identity,spectrum,coordinated completed-prefix commits,
fresh-process restart and streamed publication through the same topology. Perform
representative assembled scaling and choose final resources/headroom/deadline
before separate fulls18 admission. No slower memory mode or production default
changes. [Runner and trade-offs](../experiments/distributed-discovery-hierarchy/report.md).


Genuine four-worker discovery/root integration submitted as **79541**,genuine-01,
implementationb94139c after committed-source preflight17bf5e5.
[Receipt and resources](../experiments/distributed-discovery-hierarchy/submission.json).
GPU results pending;fulls18 and four-worker complete generator/restart remain unrun.


### Genuine hierarchy passed; complete four-worker pilot (SCALING-172)

79541 passed802 source/36 evidence/77 cache reconciliations and all22 commands;
normal arm6.421s,complete controller2 min14.604s,RSS377.020MiB/worker maximum,
ownedGPU0.064MiB discovery/0.048MiB products per worker (context/driver extra),
cache14.718MiB. Two HPC nodes/twoH200/four CPU cores/8GiB request. Exact support,
entropy,closed-orbit ownership and every native root reference/proof matched.
[Evidence](../experiments/distributed-discovery-hierarchy/report.md).

Proceed with the [complete four-worker cold/restart pilot](../experiments/distributed-pipeline-four/report.md):
share fixed-size MPI control gathering for discovery,binding and ordered checkpoint
hashes;retain the existing two-worker default. The same hierarchy returns compact
root shards;reuse interval routing to full-domain ownership before unchanged
Newton/full identity/spectrum. Save/sync all owned prefixes before coordinator
commit,then launch fresh processes from verified root/prefix8 and stream identical
canonical/generator artifacts. Review all ranks,expected transform/Taylor/square/
publication packets and independent retained native prefixes;retain CPU profiles.

One allocation,two profiled arms,unchanged2nodes/2H200/4CPU/8GiB host,64MiBowned/
worker=128MiB/card,1GiBRSS/worker,128MiBcache/2GiBscratch/32MiBfile,720s/15min.
Estimate3–5min excluding queue,with ordinary per-arm deadlines and headroom from
small measured workloads. No CUDA changes/repeated sanitizer-only gate. Root
expansion temporarily holds compact shard and two full-domain host shards;no extra
transform/gather. Small native hierarchy support replication remains explicit
bounded diagnostic overhead,not production memory ownership. See report for units,
logging/timing boundaries and old proof-log sizing evidence. No default/memory mode
or physical resource increase. Replay legacy two-worker evidence and verify actual
committed-source snapshot before submission.

After the assembled topology passes,remove bounded diagnostic/fullsize limitations,
carry canonical wide-slot data through the complete pipeline,validate meaningful
larger cases and interruption/relaunch,measure setup/host/device/communication/I/O,
and admit the chosen fulls18 topology/resources/deadline separately. Fulls18 remains
unrun;passing small components does not finish those boundaries.


Complete four-worker cold/restart validation submitted as **79983**,pipeline-01,
implementatione48a26e after committed-source/native-input preflightbbc1f91.
[Receipt and resources](../experiments/distributed-pipeline-four/submission.json).
Same2HPCnodes/2H200/4CPU/8GiB request and existing caps;new GPU results pending.
Fulls18 remains unrun;this is a genuine s4/s6 topology/correctness allocation.


### Complete four-worker pass;wide adapters (SCALING-173)

79983 passed806 source/56 evidence/387 cache reconciliations,all30 commands and
complete genuine s4/s6 cold/fresh-prefix8 resume. Native canonical/generator bytes,
all completed prefixes,full identity,spectrum and routing proofs matched.
Controller2 min11.447s,cold launcher7.603s,resume4.945s;pipeline-row RSS376.535/377.840
MiB/worker,owned GPU0.064MiB/worker,context/driver/transients additional;cache15.541MiB.
Same2HPCnodes/2H200/4CPU/8GiB request. [Evidence](../experiments/distributed-pipeline-four/report.md).

Remove32-bit-only assembled spectrum/publication assumptions using one generic
extension word type and existing typed MPI/stream codecs;base P/G stay32-bit.
Next allocation combines the genuine cold/restart regression with a bounded
canonical field18 tail:Newton prefixes,complete nonaliasing product,native spectrum,
4-byte base output and8-byte spectrum/high-bit publication. Independent Python
shift/XOR recurrence checks every prefix/convolution and square-route payload;
verify all FFT/Taylor/transpose/publication packets. Raw bounded output is not a
fulls18 code artifact. Native preflight,all-tagged build,byte-truncation regression
and actual committed-source snapshot checks precede submission.

Same2nodes/2H200/4CPU/8GiB,4workers,64MiBowned/worker=128MiB/card,1GiBRSS/worker,
128MiBcache/2GiBscratch/32MiBfile,720scontroller/15minSlurm,0CUDApinned. One three-arm
profiled allocation,no CUDA arithmetic changes/repeated sanitizer-only gate.
Estimate3–5min excluding queue,based on measured prior work and bounded shapes.
Three64-bit extension arrays use24N/r bytes versus12N/r with32-bit slots;streaming
adds at most32KiB of tile storage without another whole spectrum. This is required
representation,not an optional memory trade;fullsize wider-transfer cost is unknown.
[Runner and limits](../experiments/distributed-pipeline-wide/report.md).

Then complete scalable ownership without bounded replicated support/oracles,
canonical wide full-domain execution,meaningful larger scaling/restart and separate
fulls18 topology/resource/headroom/deadline admission. Fulls18 remains unrun.


Wide adapter combined validation submitted as **80962**,wide-01,implementationee36990,
after committed-source/native-input preflight31c360d.
[Receipt and resources](../experiments/distributed-pipeline-wide/submission.json).
Same2HPCnodes/2H200/4CPU/8GiB request and existing caps;GPU results pending.
Genuine complete cold/restart is s4/s6;field18 tail is bounded32/4096 points.
Fulls18 preprocessing remains unrun.


### Wide adapters passed;owned roots without worker diagnostic arrays (SCALING-174)

80962 passed811 source/74 evidence/473 cache seals and all36 commands. Controller
2min27.889s;cold6.097s,resume4.585s,wide6.090s. Maximum measurement-row RSS378.285 /
377.750 /379.883MiB per worker;owned GPU0.064MiB narrow /3.125MiB wide per worker,
context/driver/transients additional;cache16.001MiB. Same2HPCnodes/2H200/4CPU/8GiB.
All genuine cold/restart and bounded canonical field18 scalar/native/packet/high-bit
publication checks passed. [Evidence](../experiments/distributed-pipeline-wide/report.md).

Next share the maintained generic GPU adapter across actual root subgroup merges
and later pipeline stages. MergeRoots consumes only local child shards,counts and
checked transport;reuse resident product and tree normalization checks. Explicit
owned mode constructs GPU leaves directly from locally discovered roots and never
loads complete diagnostic support/native arrays. Keep existing diagnostic default
available. Retain all leaf/stage/final correctness comparisons via independently
verified native files checked by the controller,not supplied to GPU arithmetic.

One four-arm allocation:owned genuine s4/s6 cold/fresh-prefix8 resume,bounded
field18 adapter regression,and owned field18 synthetic16/4092-root reduction.
Same2nodes/2H200/4CPU/8GiB,4workers,64MiBowned/worker=128MiB/card,1GiBRSS/worker,
128MiBcache/2GiBscratch/32MiBfile,720s/15min,0CUDApinned. Estimate3–6min excluding
queue. Required native manifest112,460 bytes plus existing69,746-byte code inputs
is explicitly frozen,checksum checked and reviewed before submission. No CUDA
arithmetic change/redundant sanitizer-only arm. Native geometry,CPU/race ownership,
manifest packaging and actual committed-source tests precede allocation.

Memory/runtime accounting:remove replicated O(K) diagnostic support/native arrays
from genuine root workers;keep owned support/current child/parent shards. GPU
three-array layout and production three-FFT/network work remain. Controller file
copy/verification and diagnostic scratch boundaries change;do not present shorter
arm times as algorithmic speedups. Include setup/reference/review/I/O in complete
job time;fullsize costs remain unknown. Existing faster validated production paths
and defaults remain. [Runner and exact limits](../experiments/distributed-owned-roots/report.md).

After this gate,finish scalable complete field18 discovery/working-set admission,
full-domain generator/spectrum/artifact workflow,meaningful larger scaling and
interruption/relaunch,then choose fulls18 topology/resources/headroom/deadline and
obtain separate admission. Small owned-root correctness is not fulls18 readiness.


Owned-root combined validation submitted as **81079**,owned-01,implementation638a273,
after committed-source/native-input preflight84fe1a7.
[Receipt and resources](../experiments/distributed-owned-roots/submission.json).
Same2HPCnodes/2H200/4CPU/8GiB request and existing caps;GPU results pending.
Genuine cold/restart remains s4/s6;field18 root/tail cases are bounded components.
Fulls18 preprocessing remains unrun.


### Owned roots passed;compact restart storage (SCALING-175)

81079 passed818 source/92 evidence/538 cache seals,all42 commands and every native
leaf/stage/final comparison. Complete narrow cold/restart and bounded wide checks
passed. Controller2min30.945s;arms6.301/5.052/6.355/3.766s;RSS376.793/376.992/
379.969/379.785MiB per worker;ownedGPU0.064MiB narrow/3.125MiB tail/3.149MiB wide
roots per worker,context/driver extra;cache16.211MiB. Same2HPCnodes/2H200/4CPU/8GiB.
[Evidence](../experiments/distributed-owned-roots/report.md).

Next persistence boundary:stop saving the whole padded N/r vector for every
reciprocal prefix. Add optional layout=prefix,store only each rank's completed
prefix intersection in canonical4-byte base slots,hash exact payloads and retain
empty rank files/quorum commits. Derive stored lengths from bound shape/prefix/rank
metadata;restore zero padding into the admitted resident array with64KiB I/O,
exact EOF/hash/range checks. Reject omitted nonzero padding. Retain legacy padded
format/default and bulk-I/O behavior. In-process reload must not add global-support
scans. No coded database packing or GPU layout change.

Explicit compact experiment keeps all existing owned cold/restart,native,packet,
canonical/identity/spectrum and bounded wide regressions;record actual saved bytes
against padded equivalents. Same2nodes/2H200/4CPU/8GiB,4workers,64MiBowned/worker=
128MiB/card,1GiBRSS/worker,128MiBcache/2GiBscratch/32MiBfile,720s/15min,0CUDApinned.
Estimate3–6min excluding queue. No new CUDA arithmetic/sanitizer-only arm. Native/
CPU/race/adversarial-layout/legacy replay and exact frozen-source/input checks
precede allocation. [Runner and trade-offs](../experiments/distributed-prefix-checkpoints/report.md).

Under strict0<K<N/2,cold checkpoint payload falls from4N(2s+1) to4(2N−1) bytes;
s18 projects9.25TiB versus approximately512GiB,excluding all other retained data.
See maintained restart-payload table for s16–20. Extra zero-tail validation and
small-read throughput costs are unmeasured at fullsize;compact mode stays explicit,
not a slower default when padded fits. This is a storage projection,not admission
or a complete fulls18 cache estimate. No useful caches/profiles are deleted.

After codec validation,measure larger real workload/I/O/checkpoint behavior and
finish scalable complete discovery/working-set/full wide-domain execution before
fulls18 topology,resource/storage/headroom/deadline agreement. Fulls18 remains unrun.


Compact checkpoint validation **passed81190**,prefix-01,implementation3dd1845,
producing revisione9d019a.
[Receipt and resources](../experiments/distributed-prefix-checkpoints/submission.json).
Same2HPCnodes/2H200/4CPU/8GiB request and existing caps. Exact small checkpoint
bytes and full cold/restart correctness passed;fullsize throughput remains unknown.
Legacy padded defaults remain. Fulls18 preprocessing remains unrun.


## Larger genuine distributed pipeline (SCALING-176)

Compact checkpoint job81190 passed all four arms and exact storage/native/restart
checks. See the maintained reference and compact experiment report. Keep padded
as default;compact remains an explicit experimental selection with unmeasured
fullsize throughput cost.

Next measure a genuine s8 complete discovery→owned roots→Newton→identity→spectrum→
publication pipeline and fresh-process restart. Reuse shared algorithms,reviewers
and native reference export with explicit bounded case selection;retain historical
s4/s6 defaults. Independent native leaf/merge/final and canonical references are
prepared outside distributed runtime and retained with hashes. Budget source,
files,cache,rank RSS/device memory,packet proof logs and controller time before
submission. Reuse two nodes/two H200s/four CPU cores/8 GiB total requested host RAM
and all existing caps. No repeated wide/sanitizer arms unless changed logic needs
them. After that measurement,use measured phase/memory/I/O costs to finish scalable
fullsize ownership and admission;fulls18 is neither run nor newly authorized.


SCALING-176 **passed81286**,scaling-01,after exact827-file/3,803,974-byte
committed-source and native-byte preflight on7395079/readiness50f4867.
[Receipt](../experiments/distributed-pipeline-scaling/submission.json),
[report](../experiments/distributed-pipeline-scaling/report.md). Explicit s8/curve5
keeps K7381≤N/2;native exporter matches genuine discovery ownership and108014
historical reference bytes. Two nodes/two H200s/four CPU cores/8 GiB requested
RAM;existing caps retained. Measured142.513s controller,11.147s cold/8.003s restart.
Local completion notification registered,no model monitoring. After terminal notice
verify both arms and measured phase/memory/storage costs,update the maintained
reference,then proceed with fullsize ownership/working-set and scalable artifacts
before separately admitting fulls18.


## Bounded spectrum publication (SCALING-177)

Larger complete genuine s8/curve5 cold/restart81286 passed. Update maintained
reference with measured timing/memory/storage;fulls18 remains unrun. Next remove
the full host spectrum shard from an explicit optional publication mode. Share
the existing GPU spectrum transform and canonical typed publisher;read each
resident GPU tile once,verify its field range,and send/write the same tile to
canonical output and retained diagnostic shards. No additional FFTs,device→host
bytes,network payload or retained output bytes intended. Keep live GPU workspace
unchanged until publication completes.

Wide host spectrum saving is8N/r bytes:at s18,512GiB aggregate or32GiB/worker with
16workers,replaced by a bounded tile. This is not a total-RSS saving measurement
or16GPU admission. Fullsize latency remains unknown (interleaving I/O,transfer
and range checks may alter throughput),so retain resident default and select
streaming explicitly. Validate byte-identical narrow complete cold/restart and
wide arithmetic/source boundaries without repeating unaffected large suites.
Same admitted two-node/two-H200 resources/caps;preflight shared paths,ordinary
CPU/race/error/high-bit and exact committed source before submission. After
completion,update scaling reference and remaining fullsize ownership/working-set
requirements before separate fulls18 resource/storage/deadline admission.


The bounded spectrum suite also includes one matched resident-default cold arm
in the same allocation. Extracting the shared transform changes that code path;
this checks legacy behavior and provides one source/resident latency sample
under identical inputs/proof/checkpoint boundaries. Fixed arm order and one sample
are not statistical speedup evidence. Resource caps unchanged;projected extra
approximately11s arm time plus profile review fits the recorded3–6min estimate.


SCALING-177 **passed81365**,source-01,after831-file/3,823,058-byte
frozen-source preflight,11reviewer suites and108014historical native-byte checks.
379 code-file hashes match the compiled readiness binary;fresh snapshot build
runs before GPU phases inside admitted allocation. [Receipt](../experiments/distributed-spectrum-publication/submission.json),
[report](../experiments/distributed-spectrum-publication/report.md). Four arms:
source genuine s8 cold/fresh-process restart,matched resident cold,and bounded
field18 source/high-bit validation. Same two-node/two-H200 caps;estimate3–6min
excluding queue. Local notification registered,no model polling. After completion
verify all saved source/artifact/memory/download evidence and same-allocation
latencies,update reference,then finish fullsize ownership/working-set and
production discovery/persistence admission. Fulls18 remains unrun/unadmitted.


## Bounded discovery-result consumption (SCALING-178)

Spectrum source81365 passed all four arms,with matched identical resident output.
One cold sample:10.713813s source versus10.346982s resident (3.545%slower),so keep
resident default;fullsize latency remains unknown. Maintained reference records
actual memory/source counters and bounded wide/high-bit validation.

Next split the existing discovery GPU transform from full-host result ownership.
An explicit optional tile consumer updates the same local union bitmap in original
index order,reading every GPU result word exactly once per sample. Keep random
bytes,global sample order,stopping criterion,root ownership,reference/identity/
canonical checks and resident default. GPU workspace/output/storage bytes and
transform counts remain unchanged;streaming result latency is unmeasured.
Avoid8N/r host bytes during discovery (s18:512GiBaggregate/32GiBperworker with
illustrative16workers),replacing that array with a bounded tile. Spectrum/discovery
savings belong to different phases;do not sum them as peak-RSS evidence.

Use shared pure union-consumer tests for bounds/range/exact order/duplicates and
64-bit nonzero values,then genuine s8 cold/restart with a matched resident discovery
arm using the same spectrum mode. No repeated unchanged wide arithmetic/sanitizer
arm is needed;retain81365's validated64-bit GPU transfer/publication evidence.
Check actual frozen inputs before any submission. Same two-node/two-H200 resource
caps;fulls18 still requires full ownership/working-set/persistence admission.


SCALING-178 **passed81454**,results-01,implementation1d8e000/readiness77b9c8a.
837 frozen build inputs/3,837,521bytes and12reviewer suites checked;381 code hashes
match compiled readiness source. Frozen helper verified108014historical native
bytes and actual s8/curve5 input/root geometry. Fresh frozen-source build before
GPU phases is inside allocation. [Receipt](../experiments/distributed-discovery-results/submission.json),
[report](../experiments/distributed-discovery-results/report.md). Same two-node/
two-H200 caps,three arms,3–6min estimate excluding queue. Local completion notifier
registered;no model polling. After terminal notice,reconcile all evidence and
matched latency/allocation/count/canonical outputs,update reference,and audit
remaining fullsize discovery/root/reciprocal liveness/ownership and production
persistence/logging before separate fulls18 topology/resource/storage/deadline
admission. Fulls18 remains unrun.


## Fullsize allocation audit and Newton prefix inputs (SCALING-179)

Discovery tiles81454 passed all three arms;one cold sample11.256600s tiled versus
10.994534s resident (2.384%slower). Update maintained reference with actual counters/
resources and unknown fullsize costs. Resident stays default.

Audit actual phase arrays,source-level lifetimes/GC uncertainty,root ownership/
per-group domains,device payload versus runtime headroom,serialization,retained
bytes and bounded-pilot/production limits. Do not extrapolate small RSS or add
separate-phase savings. Current public/distributed execution is not fulls18-ready.

One avoidable allocation is every Newton step's append(root...) then zero-mask.
Prototype an explicit prefix input view:use the existing GPU zero reset,validate/
upload only the selected coefficient intersection,and reuse the same nonaliasing
product transforms. Dense default retains strict padding checks. Prefix views
deliberately omit the unused tail;they must be explicit and must not weaken dense
validation. Avoid4N/r clone bytes per step (s18:16GiB/worker at illustrative16workers)
and expected zero-tail uploads;no extra transforms/network/storage intended.
Measure actual cloned/uploaded words,exact outputs and matched latency before
choosing it;fullsize time remains unknown and default stays dense. Keep topology/
capacity projections separate from implementation support/admission. Same existing
two-node/two-H200 caps and snapshot/native/controller checks apply.


SCALING-179 **passed81729**,prefix-01,implementation2f63e9d/readiness75524c2.
845 frozen build inputs/3,856,765bytes,13reviewer suites plus audit tests and
108014historical native bytes checked;383 code hashes match compiled readiness
tree. Fresh snapshot build runs inside allocation before GPU phases.
[Receipt](../experiments/distributed-prefix-inputs/submission.json),
[report](../experiments/distributed-prefix-inputs/report.md),
[fullsize audit](../experiments/distributed-fullsize-audit/report.md).
Same two-node/two-H200 caps;estimate3–6min excluding queue. Local completion
notification registered,no model monitoring. After terminal notice,reconcile
all evidence and actual clone/upload/memory/latency/native output checks,update
the reference,then follow the audit's production parameter/rank/lifecycle,
bounded persistence/proof/progress and real per-phase count/admission steps.
No fulls18 feasibility or budget increase follows from the payload formulas.


## Bounded production recording (SCALING-180)

Prefix81729 passed all four arms with exact output/counter comparisons. Record
actual161392versus2097152Newton input words and0versus16384root-clone words/worker/
step. Single cold sample11.328589s prefix/11.652888s dense;fullsize latency unknown.
Keep dense default while preparing production integration.

Bound proof recording with per-kind ordered/count/byte/digest summaries and
approximately30s completed-record progress,retaining every live MPI descriptor/
pre-post/payload/peer,field,identity and per-proof RSS guard. Full/default remains
unchanged. Explicit trace mode records both full rows and summaries for independent
small replay;summary mode retains no per-packet rows. Mark incomplete summaries
on failure;digests are public evidence consistency,not authentication.

Also bound native Taylor per-window start/completion output while keeping parent
Go pass/target progress,observed native window/coefficient totals and always-visible
errors. Do not disable LIFTRS_CPU_PROGRESS. Validate full-trace/summary pairs for
genuine cold,fresh restart and bounded field18 in one existing allocation,compare
every canonical artifact and ordered proof digest,and independently predict native
window counts from target intervals. Pure source/golden/error/mode/partial-summary
checks precede allocation. Same two-node/two-H200 caps;no extra resource admission.
After recording validation,proceed to production parameter/rank/lifecycle,non-oracle
verification and bounded persistence/restart ownership from the audit. Fulls18
remains unrun/unadmitted;small paired timings do not establish fullsize costs.

Bounded proof/native recording validation **81738** passed (six paired cold/restart/field18 arms, unchanged two-node/two-H200 budget); [receipt](../experiments/distributed-proof-recording/submission.json). All six arms passed; no full s18 admission.


## Bounded diagnostic serialization (SCALING-181)

Recording validation 81738 passed all six arms and independent ordered proof/native
window/canonical comparisons. Stdout dropped from 22.693 to 2.792 MiB for the cold
pair, with mixed one-sample timings; retain explicit summary selection and no
full-size speed claim.

Next replace the diagnostic writer's full temporary serialization array with an
explicit 64 KiB buffered codec. Preserve all file bytes, widths, exclusive creation,
sync/close, diagnostics and correctness checks; default bulk mode remains. Projected
s18 base temporary saving is 16 GiB per writer at illustrative 16-worker ownership,
with no retained-byte savings. More writes/progress checks could cost runtime;
large-file throughput/RSS remain unmeasured. Measure small CPU allocations and
matched GPU cold/restart plus bounded wide output under existing caps. Do not add
an unchanged arithmetic sanitizer arm. [Plan/resources](../experiments/distributed-diagnostic-writes/report.md).

Then finish production ownership/lifecycle/non-oracle execution, bounded retention,
coordinated restart and actual per-phase count/domain/resource admission. Full s18
remains unrun/unadmitted; bounded diagnostic writes alone do not establish readiness.

Diagnostic serialization validation **81744** failed final controller review after passing bounded cold/restart and bulk control; wide inherited bulk mode. [receipt](../experiments/distributed-diagnostic-writes/submission.json). Retain partial passes; retry only missing bounded wide. Full s18 remains unrun/unadmitted.

SCALING-182: explicitly reset the diagnostic mode after the bulk control, test actual suite configuration before allocation, and rerun only bounded wide using [the targeted runner](../experiments/distributed-diagnostic-writes/run-wide.py). No arithmetic change, repeated cold/restart or resource increase.

Targeted missing bounded-wide validation **81746 passed** under unchanged caps; [receipt](../experiments/distributed-diagnostic-writes/submission-wide-02.json). All72bounded files/native/canonical checks passed;passing81744cold/restart/bulk phases were not repeated.


## Coordinated restart support binding (SCALING-183)

Bounded diagnostic composition is complete through81744retained partial passes
and81746passed targeted wide;original81744overall failure remains visible.
Next use one full coordinator support checksum plus fresh agreement on all workers'
complete root/prefix metadata. Reuse the same recovery/shard validator, maintain
trusted immutable input assumptions and full checksum coverage, retain local mode
as default, and measure coordinated versus local fresh restart from the same cold
cache. Capture both fixed control-frame rounds for independent metadata/digest
review;do not introduce unbounded packet logs or remove checks. Projected support
verification reads at s18/16workers:3.795TiB->121.446GiB aggregate,with two collective
rounds (about30KiB total fixed payload);latency remains unknown. No extra support
storage or GPU transforms;bounded hash/control buffers. [Exact design/resources](../experiments/distributed-restart-binding/report.md).
Same admitted two-node/two-H200 comparison;no unchanged wide/sanitizer repeat.
Production ownership/lifecycle/non-oracle entry,bounded retention and actual phase
count/domain/resource admission remain;full s18 is unrun/unadmitted.

Coordinated restart binding validation **81750 passed** under unchanged caps; [receipt](../experiments/distributed-restart-binding/submission.json). All three cold/coordinated/local arms passed;no fulls18 admission.


## Internal runtime extraction (SCALING-184)

81750validated one coordinator support hash versus eight local hashes,with all
metadata/native/shard/canonical checks. Small cached restart6.792011s versus6.661931s
local;keep local default and distinguish logical traffic from physical I/O/fullsize
latency. Update the main reference with measured resources/counters.

Next move existing operand/transpose/Taylor MPI transports and GPU session wiring
from test-only code into internal runtime,sharing constructor/progress/operation
identity and product/spectrum logic across narrow/wide cases. Keep test error
adapters and independent oracles separate;runtime returns errors,owns GPU close
and rejects failed/closed reuse. Preserve exact protocol checks and storage/kernel
bodies. Explicit build variants retain CPU-only and optional GPU client support.
The current experiment-scoped MPI bridge and bounded harness remain;this does not
create a public production API or admit larger ranks/full s18. [Exact scope](../experiments/distributed-runtime/report.md).

Validate local build matrix/admission/lifecycle errors,unchanged native references
and one existing-budget cold/coordinated-restart/wide composition. No repeated
local-vs-coordinator or unchanged sanitizer arm. Then continue production parameter/
ownership/phase admission,non-oracle entry and bounded retention/publication.

Shared MPI/GPU runtime validation **81763 passed** under unchanged caps; [receipt](../experiments/distributed-runtime/submission.json). All cold/coordinated-restart/bounded field18 arms passed;no public production/full s18 admission.


## Shared reciprocal and full-identity runtime (SCALING-185)

81763 passed the extracted MPI/GPU runtime on genuine s8cold/restart and bounded
field18. Next deduplicate the remaining main/wide Newton loop into one backend-
independent function with parameterized ownership/counts and error-returning
square/product/checkpoint callbacks. Keep all arithmetic, counts, dense/prefix
selection, checkpoint/reload order and native/full-identity checks. Move the
identical full code identity scan to runtime; do not treat inverse refinement alone
as verified code preparation. No oracle input or test framework enters the runtime.

No extra intended arrays/transfers/transforms/storage; dense default and explicit
prefix savings stay unchanged. Single-shard admission is not a whole-process memory
bound, and full-size GC/runtime effects remain unmeasured. [Exact plan](../experiments/distributed-reciprocal/report.md).
Use CPU cold/warm/failure references and one existing-budget cold/restart/default-
dense-preservation/wide integration; no unchanged sanitizer. Then continue production
discovery/root/phase ownership, parameter admission, non-oracle end-to-end entry and
bounded final publication. Full s18 remains unrun/unadmitted.

Shared reciprocal runtime validation **81777 passed** under unchanged caps; [receipt](../experiments/distributed-reciprocal/submission.json). All cold/restart/dense-preservation/wide arms passed;no public production/full s18 admission.


## Root runtime and actual-count admission (SCALING-186)

81777passed shared reciprocal cold/restart/dense/wide integration. Next extract
local root and subgroup lifecycle from test-only helpers, preserving factor/product/
reduction kernels and abort/close ordering. Diagnostic saves become optional runtime
observers while bounded tests retain every native reference comparison. Admit actual
leaf and rounded stage shard lengths before leaf GPU work;this single-array cap is
not aggregate RSS/device/storage admission. [Scope/resources](../experiments/distributed-root-runtime/report.md).
Validate CPU guards/failures, native compatibility and existing-budget genuine cold/
restart plus owned-wide root merges. No unchanged reciprocal/dense/wide-tail/sanitizer
repeat. Then continue production discovery/phase ownership, non-oracle end-to-end
entry, complete resource admission and bounded retention/publication. Full s18 unrun.

Root-runtime validation **82085 passed** under unchanged caps; [receipt](../experiments/distributed-root-runtime/submission.json). All cold/restart/owned-wide arms passed;no full s18 admission.


## Discovery GPU session integration (SCALING-187)

82085passed root runtime/admission/native/canonical checks. Post-run analyzer's
source path corrected with producing-revision/hash binding and a regression;
raw results unchanged, no rerun. Next replace discovery's duplicate session setup
with shared allocation/transport/progress/error/close, retaining sample randomness,
order,union/stopping and native/proof checks. Both stream/resident branches use
one method;resident default remains. No extra intentional arrays/transforms/I/O.
[Plan](../experiments/distributed-discovery-runtime/report.md): same-budget streamed
cold/coordinated restart/resident preservation; no unchanged wide/dense/sanitizer.
Production discovery sampling/ownership, full phase admission/non-oracle entry and
bounded retention/publication remain;fulls18 unrun/unadmitted.

Shared discovery-session validation **82096 passed** under unchanged caps; [receipt](../experiments/distributed-discovery-runtime/submission.json). All streamed cold/restart/resident-preservation arms passed;no full s18 admission.


## Explicit-policy discovery loop runtime (SCALING-188)

82096passed shared session integration. Next move sampling/union/closed-orbit routing/
archive loop from tests into error-returning runtime with explicit randomness,
CUDA/result options and logical list/shard caps. Preserve original good enumeration,
entropy/sample/masking/transform/count/proof/order semantics;seed109stays in test
adapter,not runtime default. Caller aborts peers on errors;no partial publication.
[Plan](../experiments/distributed-discovery-loop/report.md). Native GoodMonomialRange
is still CPU server work;no GPU-only/fastest fullsize claim. No new intentional
arrays/transforms/transfers/files;single-list bounds are not aggregate memory.
Validate local policy/count/wire errors plus same-budget cold/restart/resident
composition,no unchanged wide/dense/sanitizer. Then assemble production parameter/
phase ownership/non-oracle entry,bounded persistence/final publication and agree
larger topology/whole-job resources. Full s18 remains unrun/unadmitted.

Explicit-policy discovery loop validation **82097 passed** under unchanged caps; [receipt](../experiments/distributed-discovery-loop/submission.json). All cold/restart/resident-preservation arms passed;no full s18 admission.


## Reference-independent runtime workflow (SCALING-189)

82097passed discovery runtime. Next compose existing discovery/local-root/subgroup-
root/reciprocal/full-identity/spectrum/canonical sections into one error-returning
workflow without native-reference inputs/testing policy. Caller supplies explicit
random/resource/output/archive/checkpoint policy;test observers save intermediate
arrays for independent comparisons. Preserve operation/kernel/transport identities
and defaults;no intended extra coefficient arrays/transforms/transfers. Fullsize
GC/latency/RSS remain unmeasured. [Plan](../experiments/distributed-workflow/report.md).

Validate same-budget reviewed pilot cold/restart plus assembled cold, comparing
all compact checkpoints,full proof digests/native roots/identity/final bytes. Observer
writes are not production coordinated checkpoint commits;timing boundaries differ,
so no direct speedup claim. No unchanged wide/dense/sanitizer repeat. Afterward
integrate durable restart/atomic publication and parameterized command,then larger
representative topology/complete resource admission. Fulls18 unrun/unadmitted.

Reference-independent assembled workflow validation **82099 controller failed; all executed arms independently verified** under unchanged caps; [receipt](../experiments/distributed-workflow/submission.json). Pilot cold/restart/assembled outputs pass corrected native-metadata review;original failure retained,no production restart/full s18 admission.


## Final workflow publication commit (SCALING-190)

82099executed all three arms successfully;legacy reviewer then incorrectly required
an in-process reference event. Keep raw controller failure,verify native metadata
externally with strict checks/regression,and recover saved outputs/profiles without
GPU rerun. All76comparison files/proof summaries/native/final bytes match.

Next explicit final publication policy stages payloads,hashes/counts during writing,
verifies runtime/header/extents,and commits a synced manifest last. Avoid fullsize
reread/copy;retain incomplete files/reservations on failure. Extra SHA CPU and
manifest/directory sync cost remain unmeasured;direct observer option retained.
[Plan](../experiments/distributed-publication-commit/report.md). Same-budget cold/
restart+committed assembled validation,no unchanged wide/dense/sanitizer. Then
coordinated durable prefix restart/parameterized command/full phase admission and
representative topology. Fulls18 unrun/unadmitted.

Final publication-commit validation **82100 passed** under unchanged caps;
[verified evidence](../experiments/distributed-publication-commit/runs/publication-01/analysis.json).
Controller **2 min38.073 s**; cold **8.907 s**, restart **6.374 s**, committed assembled
**8.510 s**; assembled peak host RSS **378.824 MiB/worker**. All76comparison files,
proof/native checks and three manifest-bound payloads match. Timing boundaries differ;
no direct speedup claim. Fulls18 remains unrun/unadmitted.


## Durable assembled prefix commits (SCALING-191)

82100passed final publication. Connect source-bound compact root/Newton commits
using existing codec and checksum loader, without another support payload copy.
At discovery completion sync/seal the streamed archive and hard-link it under the
checkpoint loader's support name. Bind actual code header/curve/field/ranks/sample
count/raw archive format and digest in a synced source record; bind its digest in
each prefix record. Agree stage metadata before writes; sync all rank shards,
collect digests, publish commit marker last and barrier before advertising success.
Existing legacy checkpoint records remain loadable without the optional source digest.

[Implementation and validation plan](../experiments/distributed-workflow-checkpoints/report.md).
Explicit job option; default observer path unchanged. No added numerical arrays,
transforms, GPU transfers or payload copy/reread on the cold path. Added metadata,
control exchanges and sync latency are unmeasured; same-filesystem hard links and
POSIX sync semantics required. Preserve incomplete data. Source hashes detect
corruption, not malicious rewriting. Logical file inventories count the support
alias again although its physical payload blocks are shared.

Same-budget pilot cold/restart plus assembled durable commits, independent checks
of all17commit manifests/68shards and source alias, then root/prefix8 loader in a
fresh CPU process with profile. This validates persisted recovery inputs; arithmetic
resume in the assembled runtime remains next, followed by parameterized command,
phase admission and representative topology/fulljob approval. No unchanged wide/
dense/sanitizer repeat. Fulls18 remains unrun/unadmitted.

Durable assembled checkpoint validation **82101 passed** under unchanged caps;
[verified evidence](../experiments/distributed-workflow-checkpoints/runs/checkpoints-01/analysis.json).
Controller **2 min41.494 s**; cold **10.400 s**, pilot restart **7.532 s**, assembled
**9.893 s**; assembled peak host RSS **380.570 MiB/worker**. All17commit manifests,
68shards, source binding/alias, native/proof comparisons and fresh-process file
reload pass. Arithmetic restart integration remains next; fulls18 unrun/unadmitted.


## Assembled arithmetic resume (SCALING-192)

82101passed durable source-bound prefix commits and fresh-process file reload.
Now restore root and a completed Newton prefix before GPU allocation, with the
existing coordinated support verifier: one full support hash on the coordinator,
complete metadata agreement for each record, unchanged shard/hash/EOF/range/padding/
normalization checks. Require caller-supplied trusted source digest, matching full
code spec/rank count and checkpoint source binding. No discovery/roots are rerun.
Cold and restarted entries share one Newton/identity/spectrum/publication tail.

[Plan and implementation](../experiments/distributed-workflow-resume/report.md).
Reuse the immutable verified support archive through same-filesystem hard links
rather than copying a fullsize payload into the new publication. New checkpoints
still commit per-rank shards and source metadata; final manifest binds the reused
archive and newly computed code/generator. Source cache must remain immutable.
No new numerical arrays/transforms/transfers; restart needs two resident shards
and their disk reads plus one support hash. Fullsize reload/verification/runtime
remain unknown. This explicit restart policy leaves existing defaults unchanged.

Validate reviewed pilot cold/restart plus assembled cold and fresh-process prefix8
restart under unchanged caps, with full remaining arithmetic proof/native-work,
checkpoint and final-byte equality. Do not repeat unchanged wide/dense/sanitizer
comparisons. Then parameterized command/full phase and working-set admission,
representative larger topology, and complete fulls18 resource approval. Fulls18
remains unrun/unadmitted; failure during discovery/root construction is not yet
covered by this completed-Newton-prefix restart boundary.

Assembled arithmetic-resume validation **82102 passed**;
[verified evidence](../experiments/distributed-workflow-resume/runs/resume-01/analysis.json).
Controller **3 min11.398 s**, assembled cold **10.691 s** /restart **8.297 s**;
restart peak host RSS **381.387 MiB/worker**, owned GPU about **0.244 MiB/worker**
(context/driver extra). Remaining13steps/proof/native work/checkpoints/final bytes
match the pilot, with one support hash/no-copy archive. Fulls18 unrun/unadmitted.


## Parameterized distributed server command (SCALING-193)

82102passed assembled cold/fresh-prefix8 arithmetic restart. Add the actual
[command](../cmd/pir-preprocess-mpi/README.md) around shared runtime, independent of
test oracles, with explicit JSON parameters/modes/limits, all-rank policy agreement,
secure default randomness, mandatory profiles and periodic local resource guards.
At exact K, admit canonical/compact checkpoint/metadata retention before GPU
discovery allocations; retain local list/shard/rounded root/CUDA guards.
[Validation plan](../experiments/distributed-command/report.md): actual binary cold/
restart compared with reviewed pilot under unchanged two-node/two-H200 caps.

Omit test-only support/root-stage/identity copies while preserving live checks and
full proof/native/output comparisons. New admission/watchdog/metadata overhead is
unmeasured fullsize; no numerical array/transform/transfer change intended. Memory/
log policies stay explicit; command does not authorize resource increases.
Complete fullsize host/GC/native working-set/headroom admission still remains,
then representative larger rank/topology and fulls18 resource agreement. Current
samplers and individual array caps are not a complete phase memory model.

Parameterized command validation **82181 passed**;
[verified evidence](../experiments/distributed-command/runs/command-01/analysis.json).
Controller **2 min54.239 s**, actual command cold **10.261 s** /restart **7.896 s**;
peak host RSS **375.211 /376.066 MiB per worker**, respectively. All arithmetic/
native/checkpoint/final comparisons match the pilot. Fulls18 unrun/unadmitted.


## Named host-phase admission and eight-worker plan (SCALING-194)

82181passed the actual parameterized command. Add inventories for enumeration,
discovery, local roots, each rounded root group/reshape, Newton/identity/spectrum
and checkpoint reload. Use actual capacities/root counts, selected layouts and
bounded Taylor/transfer/codec scratch. Require explicit caller runtime/native/MPI/
CUDA-context/predecessor/GC reserve; admit named bytes + reserve against RSS cap.
No forced collection, kernel/transform/transfer change or slower policy selection.
A reserve is a declared allowance, not a measured fullsize bound.

[Implementation and concrete test plan](../experiments/distributed-host-admission/report.md).
Prepare eight-worker command cold/restart on two H200s/two HPC nodes, with logical
outputs pinned to independently verified82181 and complete phase/native/shard/
identity checks. Combine observer validation and the necessary next worker count;
do not repeat unchanged four-worker/dense/sanitizer comparisons. Proposed8cores/
16GiBrequested host RAM exceed the current4cores/8GiB and require agreement before
submission; GPU/card caps/storage/time limits unchanged. No job submitted yet.

Source-derived s18/16worker prefix Newton named base arrays are64GiB/worker (P,G,
G²,product output), dense80GiB, plus scratch and reserve. The historical48GiB
figure counts prefix inputs only; no added array is implied. Update fullsize node
packing/headroom from representative data before full s18 approval; no fullsize
RSS/runtime claim from this small test.

SCALING-194: user approved the exact eight-worker s8 test (8cores/16GiBhost RAM,2HPCnodes/2H200; all other limits in the report). Submitted82194; results pending; fulls18 remains unadmitted.

Eight-worker validation **82194 passed**;
[verified evidence](../experiments/distributed-host-admission/runs/host-01/analysis.json).
Controller **2 min51.032 s**, cold **15.555 s** /restart **11.050 s**;
logged peak host RSS **374.309 /374.105 MiB per worker**. Largest named phase
**0.538 MiB**, separate from768MiB declared reserve. All native/logical outputs and
host/source/checkpoint checks pass. Fulls18 unrun/unadmitted.


## Complete-stage recovery and larger representative case (SCALING-195)

82194passed eight-worker/phase admission. The already sealed discovery archive
must also be loadable before committing a long fullsize trial. Add explicit
known_prefix0 discovery recovery, root-only1 and existing Newton>=2 recovery,
sharing root/numerical code. Coordinator reads/hashes once and routes bounded
owner buckets; exact metadata/order/range/EOF/count/payload checks precede GPU work.
No support payload copy, forced GC or slower default. Fulls18 archive read projects
121.446GiB plus routing; latency remains unknown. Partial discovery/root subtrees
are not checkpointed yet; document that granularity.

[Plan/implementation](../experiments/distributed-discovery-restart/report.md):
combine these boundaries with genuine s10/curve5 (16times larger grid), pinned to
retained verified native cache72839, avoiding setup recomputation. Same approved
2nodes/2H200/8cores/16GiB/RSS/device/cache/scratch/file/time ceilings. Source-derived
shape/output bounds fit; historical native s10 timings provide budget evidence.
Explicit summary proof logging avoids raw-row growth beyond32MiB/file; runtime
checks/native work and full artifact equality remain, no full raw replay for this
new shape. Record that diagnostic boundary; no unchanged s8/sanitizer suite.
Then use representative data for fullsize reserve/root ownership/node packing/
storage/time/checkpoint admission; no automatic fulls18 launch or budget increase.

SCALING-195 representative s10 cold/discovery/root/prefix8 recovery **82199 passed**.
[Verified evidence](../experiments/distributed-discovery-restart/report.md#verified-outcome82199):
controller6 min34.547 s; launcher71.482/70.117/49.614/43.343 seconds; logged peak host
RSS380.117/381.652/382.391/381.242 MiB per worker. Same HPC2nodes/2H200/8cores/16GiB
requested RAM; full native/logical/artifact equality and runtime checks passed.
Summary diagnostics omit independent full raw-proof replay for this larger shape.

## Fullsize ownership and resource audit (SCALING-196)

[Concrete audit and read-only runner](../experiments/distributed-fullsize-plan/report.md).
1. Count exact2–64-worker ownership in the retained verified s17 support archive,
   with one bounded streaming read/hash pass; no new support payload or GPU.
2. Use actual skew/rounded root domains and source inventories to choose s18
   node/card packing, runtime/native/GC allowance and host/device headroom.
3. Budget complete storage, partial-stage recovery exposure and deadline; run a
   representative larger allocation only if unresolved capacity/cost needs it.
4. Present the complete fulls18 resource plan for agreement before submission.

Sixteen-worker prefix Newton has64 GiB/worker in base arrays alone; three GPU
arrays have96 GiB/card. Neither is a complete bound. Small s8/s10 support-set
equality is recorded only as a cross-check; no discovery shortcut is adopted.
All existing experiment ceilings remain; fulls18 unrun/unadmitted.

## Fullsize admission after retained ownership scan (SCALING-197)

82200passed exact retained s17 SHA/order/count/owner checks:2 min23.040 s scan,
14.785MiB peakRSS,1HPCnode/2cores/4GiB requestedRAM/noGPU. The largest16-worker
list is482,718,852 roots,1.992times uniform; this is not an s18 measurement.
[Evidence](../experiments/distributed-fullsize-plan/report.md#verified-outcome82200).

Next [fulls18 trial](../experiments/distributed-s18-full-preprocessing/report.md)
is prepared:16H200s/8nodes,2workers/node,64activeCPUcores total,864GiB requested
hostRAM/node;112GiB ownedGPU/card,400GiB RSS/worker with192GiB explicit allowance.
Worst admitted discovery inventory is176.516GiB/worker; uniform-list assumptions
are avoided. Root cap leaves room for the final polynomial coefficient. Resident
spectrum fits and remains selected; streamed discovery remains explicit because
resident archive allowance would exceed this host policy. No library defaults change.

Same-allocation s8 canonical/native preflight precedes full arrays.2TiB output /
2.25TiB total retained /8GiB scratch;94h worker/99h controller/100h scheduler, with
completed-stage checkpoint retention and independent final readback. Fullruntime
unknown; cutoff is not a promise of completion. Existing small resource ceilings
do not authorize this increase. **Prepared, not admitted or submitted.**

## Approved first fulls18 trial submitted (SCALING-198,2026-12-01)

User approved the complete reviewed budget after H200 quota became2000GPU-hours
with zero reported usage. [Job84718 receipt](../experiments/distributed-s18-full-preprocessing/submission.json):
16H200/8nodes/64cores,864GiB requestedRAM/node,400GiB RSS/worker,
192GiB host allowance/worker,112GiB ownedGPU/card;2TiB output/2.25TiB total retained/
8GiB scratch;94/99/100-hour worker/controller/scheduler limits. Maximum allocation
1600GPU-hours. Native/protocol implementation unchanged. Small actual-topology
preflight runs inside allocation before full arrays. No B200 migration or slower
spectrum substitution. Profile/progress/guards/checkpoints remain. **Submitted;
results pending, no fullsize pass/runtime/peak claim.** No agent monitoring.

## First full trial84718 failure and correction (SCALING-199)

[Verified evidence/fix](../experiments/distributed-s18-full-preprocessing/report.md#verified-partial-outcome84718-and-correction-scaling-199).
16-worker/eight-node s8 passed8.218s with native canonical equality. Fulls18
completed all monomial enumeration but dereferenced a nil17-limited lookup table
before GPU discovery. Controller470.526s,logged enumeration RSS39.033GiB/worker;
not a full working-set measurement. Empty faileds18 profiles and partial output
reservations preserved; no durable s18 checkpoint exists. CPU/client policy stays
unchanged; server constructor explicitly admits18 and is checked before scan.
Focused CPU/race tests and command/policy checks pass. Progress throttled30seconds;
shared Slurm working directory and source pin explicit. Retry full-02 under the
same approved8node/16H200/host/device/storage/time ceilings; no automatic denser
packing from these incomplete memory observations. No other jobs inspected.

SCALING-199 corrected retry **84805 submitted**, [receipt](../experiments/distributed-s18-full-preprocessing/submission-full-02.json),
pinned70a6530; unchanged approved resource ceilings. Resultsfull-02, oldfull-01
retained. Exactfield regression and actual-topology s8/native preflight precede
full arrays. No monitoring; fullsize peak/runtime and denser packing still unknown.

### User-authorized checkpointed logging restart (SCALING-200)

[Plan and tests](../experiments/distributed-s18-full-preprocessing/report.md#bounded-mpi-diagnostics-and-checkpoint-restart-scaling-200):
remove fast per-MPI-call completion records, retain long-call30s progress,
phase/work counters, errors and all protocol/identity/hash checks. About62GiB
native diagnostics were observed live; no completed fullsize timing is claimed.
Do not truncate/delete open logs. Preserve root work underway by stopping at
its next committed root/Newton boundary via a one-shot in-allocation control
step, then use existing source-bound recovery in a fresh namespace. Same resource
ceilings and only remaining original allocation time; no extra GPUs/nodes.
Recovery adds explicit checkpoint/hash-read I/O; no numerical phase is silently
recomputed or security check removed. Retain all data/profiles. No full-memory or
four-node feasibility conclusion from this operation.

### Node-interrupted84805 and discovery recovery (SCALING-201)

[Verified outcome and next step](../experiments/distributed-s18-full-preprocessing/report.md#node-interrupted84805-discovery-recovery-scaling-201):
gnode10 reboot caused NODE_FAIL after4h34min; planned root pause never occurred.
Automatic cold replay failed without overwriting old output; disable requeue and
use a new namespace with explicit recovery. Saved discovery supports known_prefix0,
with native full checksum verification before GPU. Unfinished root work is lost.
Native MPI and GPU event gates now suppress rapid diagnostic spam while retaining
phase/counted progress, errors and all correctness checks. Tests/compile pass.
Same8nodes/16H200/resource caps; remaining95/94/89h scheduler/controller/worker.
Temporarily excludegnode10 pending cause; no permanent fault claim or other-job
inspection. Old logs/profiles/caches retained, no fullmemory/denserpacking inference.

SCALING-201 **discovery recovery85695 submitted**, [receipt](../experiments/distributed-s18-full-preprocessing/submission-full-03.json),
pinned5b4a403/known_prefix0. Same approved resources and only remaining95allocated
hours;89h worker/94h controller. No auto requeue;node10temporarilyexcluded. Native
checksums/recovery preflight remain. Results pending; no fulls18 success claim.


## Full s18 preprocessing passed; encoding readiness next (SCALING-203)

[Verified result, scripts and exact evidence](../experiments/distributed-s18-full-preprocessing/report.md#verified-full-s18-result85695-scaling-203).
85695 completed on December5 at02:08 CET, after80 h41 min43 s allocation wall time
(1291.12 allocated H200 GPU-hours). Completed discovery from84805 was recovered;
root construction, all36 Newton rounds, final identity, resident spectrum,
publication and independent full payload SHA readback passed. This is not a new
cold discovery measurement. Requested host RAM864 GiB/node, reported peak worker
RSS129.573 GiB, owned GPU cap112 GiB/card; these measures are distinct. All16 CPU
profiles, code, generator, support and source-bound checkpoints remain retained.

The primary preprocessing table now records this pass; all s18 encoding-mode
cells remain unrun. The first encoding readiness audit is complete: the existing
runner is s17-specific; resident wide CPU arrays project1718.170 GiB plus runtime;
streaming only code still leaves1145.446 GiB; GPU client execution is node-local.
Source-supported arithmetic alone does not establish a runnable full encoding.

Next steps:

1. Prepare one shared code-artifact input and a source-derived lifetime inventory
   for wide CPU and GPU encoding using the saved s18 code. Reuse existing memory
   strategies and arithmetic; keep backend choice explicit and parameter-independent.
2. Compare lower-memory wide CPU composition and a GPU route that fits available
   cards/nodes. Present host/device savings, additional compute, transfers/I/O,
   retained storage and latency before adopting a material trade-off. Keep faster
   resident defaults when they fit; any slower mode remains an explicit option.
3. Integrate the selected schedule without duplicating core arithmetic. Check
   canonical output against existing independent references on bounded cases,
   then admit and submit a full s18 encoding run with profiling, progress logs,
   guarded resources and enough time/storage headroom. New resource budgets
   require agreement; preprocessing approval does not grant them automatically.

No new allocation was submitted during completion review. TRL5 and PIR protocol
acceptance are unchanged. Historical sections above describe their dated scope;
the maintained result/capacity tables and this checkpoint give current status.

## Low-memory streaming-client plan (SCALING-205)

**Current priority, revised SCALING-207 on 2026-12-07:** a client with limited
RAM/compute must encode using local SSD working storage, stream public
preprocessing into a verified cache, and emit/upload tightly packed output.
**CPU and optional local CUDA tile execution are both initial implementation
paths**, sharing storage, the logical encoding schedule and output handling.
This replaces the CPU-only-first ordering. Distributed/resident GPU encoding
remains a separate optional fast path. **Secret permutation and masking are deferred**
until feasible mathematical encoding; they are not included in this milestone.

[Reproducible resource model and assumptions](../experiments/streaming-client-plan/report.md),
[generated estimates](../experiments/streaming-client-plan/estimates.json),
[maintained status](encoding-status.md#low-memory-streaming-client-target).
This plan specifies new work, not an already supported client or resource approval.

**Objective: fast complete encoding within the client memory/storage budget.**
Runtime optimization starts before the execution interfaces are fixed and is a
completion gate at every stage. A correct bounded-memory port that retains the
old multi-week cost is a diagnostic baseline, not the accepted design. The
rough15-day CPU projection is a warning to improve, not an approved runtime target.

### Architecture and proposed acceptance target

Use portable native C++ arithmetic/I/O kernels with Go orchestration; CPU-only
builds require neither CUDA nor MPI. Explicit `cpu`/`cuda` selection chooses
who processes bounded tiles; it does not change code parameters, representation
or output. Target Linux/x86-64 CPU/NVIDIA clients and macOS/arm64 CPU clients.
Apple GPU support needs a later Metal adapter; it is not supplied by CUDA and
must not be claimed as implemented. GPU timing on HPC H200s is not a laptop-GPU
measurement. Share encoding semantics, storage responsibilities and kernel
contracts, while permitting measured backend-specific tiling, operation fusion
or alternative arithmetic schedules. Neither the old five-transform layout nor
a particular language boundary is fixed if a verified alternative is faster.
Avoid separate s-specific algorithms and duplicated orchestration. Runtime selects the
field representation and file-word width, not an s17/s18-specific algorithm.
Two SSD files replace full in-memory transform arrays; bounded batches replace
full input/output slices. Preserve existing resident APIs and defaults. The slower
mode is explicitly selected, for example by a proposed `--memory-mode=disk-stream`.
Flag/API names are proposals until implementation review.

Initial profile: **16 GiB laptop RAM,4–8 CPU workers**, at most4 GiB configured
native buffers, target process RSS≤8 GiB. Observe file cache/writeback and OS
pressure as well as RSS; validate under a Linux total-memory envelope before
claiming a limited-RAM deployment. A32 GiB small server may explicitly increase
buffers and workers to improve throughput. No GPU is required. For the initial
CUDA prototype, propose a512 MiB owned-device cap,64 MiB payload tiles, up to
four such device buffers and128 MiB pinned host staging. Pinned staging counts
inside the4 GiB native host budget, not on top of it. Context/driver memory is
extra device use and must be measured before claiming a minimum VRAM requirement.
This is a design profile, not an approved experiment budget. The RAM cap must
bound all concurrent buffers/queues/threads, not only one transform tile.
On unified-memory hardware, GPU buffers consume the same physical RAM budget;
a later Metal backend must account for shared allocations without double counting.

At s18, plan **1 TiB mutable workspace** and approximately **2.08 TiB local storage
including artifact cache, input, packed output and20% margin**. A4 TB SSD capacity
class is the practical initial target. At s17 the corresponding reserve is528 GiB
(1 TB SSD class); at s16 it is112 GiB (256 GB SSD class). These are modeled sizes,
not measured client requirements. Current disk mode retains full output/input;
its earlier RSS/traffic results do not meet this new acceptance target.

### Implementation sequence and gates

0. **Cost map and schedule comparison before a full port.** Reuse retained s16
   disk profiles/counters and CPU/GPU measurements to separate arithmetic, Taylor
   passes, transpose traffic, small file calls, transfers, coordinate ordering and
   persistence. Inventory complete reads/writes, device round trips and live
   buffers per operation; identify redundant passes, padding and rereads. Compare
   blocked/fused schedules and justified algorithmic alternatives before freezing
   the tile interface. Also identify public code-only computation that could be
   cached or delegated to preprocessing (for example reusable prefix transforms
   or plans); compare saved client work against extra artifact bytes, cold
   download/setup and storage before selecting it. No database or secret work
   is delegated by this option. Use representative measurements only where existing
   evidence is missing. Produce a ranked bottleneck list and an s17/s18 critical-
   path projection with unknowns, rather than a sum of overlapping kernel clocks.
   Report cold setup separately from warm repeated encoding; include uploads.
1. **Bounded I/O contracts and dry-run admission.** Add a streamed message reader,
   verified artifact reader with explicit offsets, bounded chunk sink and one
   resource plan. Reuse existing code specification, checksum, representation and
   shared arithmetic contracts. Report disk extents, buffer/thread lifetimes,
   source reads, transform passes, output ordering and upload traffic before
   allocation. Never construct full K/N input, output or coordinate-map slices.
   Include CPU/CUDA resource ledgers (pageable/pinned host buffers, device buffers,
   metadata, in-flight work and transfer counts), overflow/extent checks and
   malformed/truncated input checks. A dry run neither opens CUDA nor allocates
   size-N arrays. Backend selection must be explicit and unavailable CUDA fails
   clearly; no silent runtime fallback. Include per-phase operation/pass/byte
   counts and a cost model; parameterize the measured batch/fusion choices rather
   than hard-coding the old slow schedule behind a new resource API.
2. **CPU/CUDA tile executors and the shared file-backed schedule.** Generalize
   current file I/O/transform responsibilities to the validated wide arithmetic,
   retaining one schedule and width-aware storage kernels. Read message/P in tiles,
   execute the existing prefix product and full spectrum product, and leave the
   final coefficients on SSD. Batch column/transpose/Taylor work rather than
   copying the old tiny-call pattern. Adapt existing host-backed CUDA batching
   and validated wide resident kernels to bounded tile pointers/file offsets;
   the old host-backed API retains full host arrays and is not itself this client.
   Both executors implement local transforms, Taylor operations and pointwise
   multiplication with checked global origins. Start with synchronous GPU staging
   for correctness; add at most two in-flight transfers only when measured useful.
   Preserve arithmetic/dependency checks;
   measure I/O sizes/calls and compute separately. Additional CPU threads share
   the configured buffer budget rather than each allocating its own full tile pool.
   **Runtime gate:** measure representative complete batches under the same
   memory cap; compare CPU and CUDA including staging, transfers and synchronization.
   Reuse loaded tiles across dependent local operations before writing them back
   when dependencies allow. Reject a slower candidate for that workload; explicit
   backend selection remains, with no silent fallback. Add bounded overlap only
   when complete batch latency improves. An integrated driver must demonstrate
   reduced dominant I/O/call/pass costs relative to the old schedule and report
   the resulting end-to-end projection before a costly full-size run.
3. **Canonical packed output without a full RAM word.** Mathematical coordinate
   mapping still scatters values even though secret permutation is deferred.
   Prototype64-bit tagged records and external radix ordering using the same two
   work files after transforms die. Then check consecutive canonical positions,
   pack exactly s bits/value and emit chunks. The record method adds modeled
   s18 traffic of6.64 TiB; it also doubles s16 workspace from32 to64 GiB. Compare
   blocked alternatives early using a representative output workload. **Runtime
   gate:** compare complete ordering+packing+sink time and byte counts, not only
   sorter throughput; the five-pass tagged route is a baseline candidate, not a
   locked algorithm. Select the lower complete cost within budget. It does not silently add a third
   work file, retain the whole output or change canonical order.
4. **Transport, progress and recovery.** Start with file input/output for complete
   validation, then HTTP artifact download to verified local cache and a resumable
   packed chunk sink. Keep transport provider-independent. Bound queued/pending
   uploads and retry buffers; preserve chunk identities/checksums and completion
   metadata. Use checksums computed during writes where a committed source file
   remains intact, including out-of-place ordering/upload phases. In-place
   transforms may invalidate the preceding checkpoint; two mutable files alone
   do not guarantee arithmetic restart. An interrupted transform may need to
   restart encoding from the cached input. A retained full-width checkpoint would
   add512 GiB at s18 plus copy/write time and needs an explicit trade-off decision;
   it is not included in the default reserve. Do not reread a TiB after every
   successful pass or promise arbitrary interrupted-tile restart. Emit
   timestamped phase/pass/tile counters every30–60seconds and retain CPU profiles.
   **Runtime gate:** measure cold download/cache validation and warm reuse,
   output backpressure, retries and checkpoint writes. Hash while bytes already
   pass through buffers where possible; preserve every required integrity check.
   Bound queues and overlap delivery only if it reduces the complete critical
   path. Do not trade shorter kernel time for unreported setup or persistence.
5. **One combined bounded correctness/recovery validation.** Compare complete
   small genuine outputs with independent references and existing resident paths;
   compare CPU/CUDA results on identical inputs and byte-for-byte canonical/packed
   output. Use existing reduced-domain wide-field fixtures for36-bit arithmetic, not as
   claims of a small full s18 code. Correctness comparisons accompany each
   scheduling/kernel change, rather than waiting until final integration.
   Exercise zero/nonzero input, bit packing,
   coordinate coverage, detached output ownership, short reads/writes, bounded
   backpressure and phase restart. Check ordinary builds remain CUDA-free. Reuse
   these checks rather than creating a separate job for every component.
6. **Measure and scale under real memory constraints.** Profile a representative
   new transform and ordering workload, then run a full lower-size client case
   under the proposed RAM limit, reusing verified caches and expected hashes.
   Track RSS, total/cgroup memory or OS pressure, physical and logical disk I/O,
   CPU phase time, GPU compute, host↔device bytes/time, cache load, packing,
   transfer and retained storage. Compare the same SSD layout under the same host
   budget, with explicit device caps. A GPU is useful only if complete encoding
   improves after transfers and I/O; no kernel-only speedup claim. Use those
   measurements to budget s17 and s18; do not require redundant calibration runs
   when existing evidence covers the next shape. Present the measured/projected
   runtime and memory/time trade-offs before a costly full-size run, with generous
   deadlines and phase recovery. **Scaling gate:** larger admission requires
   measured representative phase costs, pass/traffic extrapolation, memory/cache
   headroom, cold/warm complete runtime ranges and a stated acceptable latency
   decision. If the projection is still unsuitable, return to the dominant
   algorithm/I/O bottleneck; do not launch merely to demonstrate low RAM. Seek
   specific experiment admission before jobs.

### Feasibility gate and runtime expectations

The naive old-schedule projection is approximately37.5 TiB transform I/O at s17
and150 TiB at s18, before canonical ordering. Scaling the old16-worker HPC run
suggests roughly3.6 and15 days respectively under reference-equivalent behavior;
a laptop may be slower. These are warning projections, not predicted optimized
client runtimes. **Do not call the client practical merely because RAM is bounded.**
First quantify the benefit of larger I/O batches and reduced repeated passes.
The user should choose the acceptable s18 latency after this evidence; an hours-
level laptop claim is currently unsupported. If the measured cost remains too
high, compare smaller-code application partitioning or additional compute as
explicit choices, preserving the requested monolithic s18 target separately.

At completion, the library must produce the existing canonical codeword and
s-bit packed representation within the admitted memory/storage policy. Upload is
chunked I/O only; storage performs no protocol computation. This milestone does
not implement deferred cryptographic permutation/masking or establish TRL5.


### Next concrete work packages (SCALING-206)

Revised by SCALING-207: runtime is a completion gate throughout. The stable
section link is retained. These are reviewable deliverables, not implemented
APIs, measured client results or admitted GPU budgets.

| Work | Deliverable | Correctness/resource and runtime completion gate |
|---|---|---|
| **STREAM-000: bottleneck and schedule audit — first** | Reconcile existing profiles/counters with `disk_matrix.hpp`, `disk_online.hpp`, backed CUDA and wide kernels. Inventory file passes, calls, reuse windows, transfer volume, canonical ordering and checkpoint costs. Rank candidate layouts/fusion/algorithm improvements. | Distinguish measured/estimated/unknown costs; identify which bottleneck each change removes and project its impact on total encoding. No full-size port or fixed old schedule before this review. |
| STREAM-001: resource and cost plan | Allocation-free options/plan in `encoding/liftrs-shared/`, reusing code headers/limits. Include backend, host/device pools, worker/batch choices, source/work extents and phase/pass/byte counts. | Reject overflow/insufficient caps; CPU requires no CUDA initialization. Candidate schedules expose live-buffer and traffic differences; no hidden memory/time exchange. |
| STREAM-002: bounded CPU/CUDA operations | Reuse CPU disk/wide arithmetic and backed CUDA/wide kernels through a narrow tile contract carrying valid lengths and global origins. | Matching small/wide results; measure complete CPU/CUDA batch latency including copies/synchronization and SSD feed where relevant. Tune batching/reuse before integrating; kernel-only improvement does not pass. |
| STREAM-003: optimized shared SSD driver | Compose the selected verified encoding operations over two work files, streaming input/constants. Reduce repeated Taylor/transpose traffic, small calls, padding and unnecessary passes where dependencies permit. | No full host arrays. Compare complete representative phases against the old schedule using identical memory/cache conditions; document reduced dominant costs and updated full-size runtime, including any regression. |
| STREAM-004: canonical packed sink | Compare tagged ordering with a blocked alternative when justified by the cost map; reuse dead transform files and emit bounded chunks. Prototype output early rather than after all transforms are integrated. | Exact coordinate coverage/canonical hashes/s-bit packing; compare ordering+packing+sink latency and I/O. Revise total runtime and storage before selecting a route. |
| STREAM-005: delivery/recovery | Artifact cache, chunk sink/retry metadata and honest phase recovery boundaries. | Failure/backpressure tests pass; measure cold/warm setup, hashing, checkpoint and upload latency. No premature publication or unreported full-size copy. |
| STREAM-006: end-to-end scaling decision | One combined bounded CPU/CUDA suite and constrained lower-size client run, reusing caches/hashes. Performance measurements run throughout earlier packages, not only here. | Complete runtime and physical/logical I/O, host/cache/device peaks and transfers reconcile. Present a credible s17/s18 range and acceptable-latency decision before large admission; otherwise iterate on the bottleneck. |

**Immediate next work: STREAM-000 together with the STREAM-001 inventory.** Start
by reading saved profiles and tracing the largest repeated file/transfer passes.
Produce a short ranked change list with baseline cost, proposed reduction, added
memory/storage and uncertainties. Compare architectural changes before polishing
individual arithmetic kernels. Use an admitted bounded measurement only to fill
an actual evidence gap; do not add a calibration job when retained evidence suffices.

The first implementation slice then comprises the allocation-free resource/cost
plan and one complete CPU/CUDA batch with checked file/input/output extents,
vector origin, width and scratch/error ownership. Prefer existing structs and a
narrow backend call to a general storage/executor framework. Public API comments
and a local-file usage example accompany the first implemented API. Both output
correctness and transfer-inclusive batch cost are required before driver integration.

### Optimization decision record and scaling gate (SCALING-207)

For each candidate, record baseline and changed measurements at matched code,
message, memory/worker/device budgets and cache conditions. State cold setup,
encoding phases, disk reads/writes/call sizes, GPU copies/synchronization,
ordering/packing, checks, recovery and delivery separately, plus whole-job time.
Use observed critical-path overlap rather than adding nested/overlapping timers.
Account for slower CPU hardware and thermal/storage variability when projecting
a laptop result from HPC; an H200 allocation cap is not a consumer-GPU benchmark.

Prioritize: (1) fewer repeated file/transfer passes and better bounded data reuse,
(2) larger useful batched I/O and local operation fusion, (3) backend/kernel
parallelism and measured bounded overlap, (4) lower-cost canonical output and
amortized setup. Reorder this list when profiles identify a different dominant
cost. Consider truncated/pruned work or other encoding algorithms only with a
mathematical justification and independent output checks. Do not suppress
validation, profiling or integrity work to manufacture a speedup.

A proposed improvement must lower complete latency beyond observed variability
or disclose why a memory constraint requires the slower choice. Show its RAM,
VRAM, SSD capacity/traffic, transfer and setup consequences before adoption.
Resident defaults remain faster choices where they fit; slower streaming modes
stay explicit. Storage figures and the two-file layout remain a reference design,
not a prohibition on a better measured plan; revise the maintained model if changed.

No numerical latency threshold or speculative speedup factor is asserted yet.
The next cost review must present alternatives supported by available measurements
and remaining uncertainty for an acceptable-runtime decision. The old ~15-day
projection is **not accepted as practical**; it does not justify a full-size run.

No Metal implementation, secret permutation/masking, GPU auto-selection, full
s18 run or multi-node client work is part of these immediate changes. Ordinary
CPU builds and existing resident modes remain functional. Experiment resource
admission and the no-monitoring rule remain in force.


### STREAM-000 audit and STREAM-001 first slice

[Source-verified audit](../experiments/streaming-bottleneck-audit/report.md):
74253 used about1.257 average process CPU cores, and full-size vectors filled
its entire tile, limiting each vector batch to one job despite16 workers.
Rows/columns together account for81.65% of wall time; nested I/O timers cover
15.88%, not an additional phase. The old small GPU host-backed path copies about
139x its output bytes. Prioritize useful batch parallelism and bounded data reuse,
not an assumption that all runtime is disk wait or that GPUs are automatically faster.

[`PlanStreamingEncoding`](../encoding/liftrs-shared/streaming_plan.go) now provides
the allocation-free shape/buffer/batch inventory, with ordinary Go tests.
It is not a streaming executor and changes no resident defaults. A64 MiB tile
can expose multiple s16/s18 vectors inside a sub-GiB buffer budget; improvement
must be measured, not inferred from worker capacity. Next compare identical
native vector operations in one-vector and batched dispatch using the
[bounded CPU component runner](../experiments/streaming-batch-cpu/report.md), then
continue CPU/CUDA tile integration and reduced-transfer scheduling.


The bounded CPU component comparison **90560 is submitted**, pinned e7d2781,
[receipt](../experiments/streaming-batch-cpu/submission-batch-01.json).
Existing16-core/16-GiB/zero-GPU/ 30-minute validation ceiling; no resource increase.
Results pending, no full-client speedup or new s18 ETA. Await completion notification;
no agent monitoring. Preserve all prior caches/profiles.


### STREAM-002 CPU result and bounded GPU parallel variant

**90560 passed**, [source/binary/profile review](../experiments/streaming-batch-cpu/runs/batch-01/analysis.json).
s16 row batches improve1.218839→0.117603s (10.364×) and s18 row batches
5.979946→0.387610s (15.428×), using sixteen64-bit vectors/native CPU dispatch.
Matching forward outputs and inverse recovery pass. These are fixed-order
component samples; no SSD/full encoding improvement or new s18 ETA is inferred.

Reuse existing bounded `VectorPreparation`, which already separates global
metadata from local tile storage, instead of introducing another engine.
`ApplyParallel32/64` composes the validated legacy butterfly formulas through a
shared width-generic header, preserving high affine origins and default old paths.
It trades **one extra device tile** for more work within each vector; at64 MiB
capacity payload rises64→128 MiB plus metadata, with no added host roundtrip.
Compute, launch/synchronization and final optional device-copy costs must be
measured before selecting the variant. **Runtime validation pending.**

Next [one-H200 bounded comparison](../experiments/streaming-batch-gpu/report.md)
checks narrow/wide and high-origin row/column output against independent CPU
arithmetic, inverse/error paths, extra-allocation bounds and transfer-inclusive
latency. Small sanitizer cases and legacy compilation cover shared-header changes.
Keep the existing512MiB owned-device/16core/16GiB host/30min ceiling; no full-size
or new resource admission inferred. Results decide vector execution; further
Taylor/SSD traffic reductions remain separate mandatory work.


**90673 submitted** for the bounded GPU stage comparison, pinned386f701;
[receipt](../experiments/streaming-batch-gpu/submission-tiles-01.json).
Existing one-H200/512MiB owned-device/16core/16GiBhost/30min ceiling;
results pending, not full encoding admission. Hand off without monitoring and
verify saved normal/sanitized output after its completion notice.


### GPU fixture failure90673 and focused correction

[Verified evidence](../experiments/streaming-batch-gpu/report.md#fixture-failure90673-and-correction):
failed before CUDA compilation/execution at s18 fixture-table generation.
The opt-in helper called the default17-limited table constructor and dereferenced
nil; earlier checks had skipped generation without an output environment path.
This avoidable preflight bug is fixed with explicit bounded18 fixture admission,
a nil guard and an always-on complete writer/parser/logarithm-identity regression.
Actual CPU-only generation of all4/16/18 fixtures passes. Ordinary lookup policy,
numerical kernels and resource ceilings are unchanged. Retain the failed partial
fixture/empty profile and raw evidence; no GPU numerical result or ETA is claimed.
Retry only the never-started GPU validation in a fresh namespace/pinned source,
within the existing1H200/512MiB-owned/16CPU/16GiB-host/30min envelope.


Corrected GPU validation **90693 submitted**, source d6f2e4c, fresh tiles-02;
[receipt](../experiments/streaming-batch-gpu/submission-tiles-02.json).
Existing resource limits unchanged. Actual fixture regression precedes CUDA.
Results pending; no state polling or full-client claims.


### STREAM-002 GPU pass and matching CPU tile operation

**90693 passed**, [reviewed evidence](../experiments/streaming-batch-gpu/report.md#verified-result90693):
14 normal/14 small sanitized cases, zero errors/leaks, CPU/Horner arrays and
inverse/error/high-origin/allocation checks pass. Sparse s18 four-vector calls
fall from~4.8s to3.2ms including transfers; no dense/full-client ETA follows.
Primary device ownership19.069MiB; sampled normal RSS157.793MiB; controller70.518s.

Added bounded CPU `WideMatrix.ApplyVectors32/64`, reusing immutable matrix plans,
shared field arithmetic and worker dispatch. The layout and global origins match
GPU vector stages. Scratch is explicit caller memory: one uint64 vector/active
worker, including for32-bit stored tiles. The resource plan now accounts for
that cost (small narrow batches may require five host tile equivalents instead
of four); default64MiB client profile remains within prior host/storage budgets.
No domain-sized array or new field algorithm is introduced.

Next [matched dense file-fed comparison](../experiments/streaming-file-tiles/report.md)
uses shared row packing and identical32-row s16/s18 inputs, including read/decode,
layout, native CPU8workers or CUDA, encode/write/fsync. Two reversed-order samples
and independent retained-file hashes address sparse-input and omitted-I/O gaps
without a full encode or repeating the just-passed sanitizer suite. Shared HPC
filesystem/cache timing is not SSD or consumer-GPU performance. Use unchanged
1H200/16CPU16GiBhost/512MiB-owned/30min envelope, then continue reduced-I/O/Taylor
schedule work using the full tile cost. All full streaming-mode rows remain unrun.


Dense file-fed component comparison **90698 submitted**, source6311878;
[receipt](../experiments/streaming-file-tiles/submission-dense-01.json).
Existing one-H200/16CPU16GiB-host/512MiB-owned/30min limits, CPU operation8workers;
results pending. No agent monitoring or full-client runtime claim.


### STREAM-002 dense file-fed pass and layout optimization

**90698 passed**, [reviewed evidence](../experiments/streaming-file-tiles/report.md#verified-result90698).
995 pinned source inputs, profile and all360MiB retained input/output file hashes
reconcile. Dense32-row s18 samples include read/decode/layout/CPU8workers orCUDA/
encode/write/fsync: CPU2.139–2.348s, CUDA0.444–0.470s; identical hashes.
Worker RSS588.160MiB; retained owned GPU payload131.069MiB; controller78.264s.
Warm NFS/first-touch/lazy allocation scope is explicit, no fullFFT/client/SSD ETA.

The GPU layout+operation interval is~0.30s and the profile identifies Go packing
as material without isolating it from callbacks. Optimize data locality first:
shared rankVectorRows now transposes through a fixed32x32 local block, reading/
writing contiguous runs. Extra4.125/8.25KiB scratch is exposed in the resource
plan; no new full payload/thread/file/GPU transfer. Independent coordinate/tail
and rank-matrix inverse tests preserve ordering and global-origin semantics.

[Matched follow-up](../experiments/streaming-file-tiles/report.md#matched-layout-follow-up)
retains the exact former scalar traversal only in the experimental fixture,
compares bothCPU/CUDA and records backend-call time separately from layout/
allocation/notice overhead. Complete time still includes file/fsync. Two reversed
repeats and all8-output hash equality/field check the new traversal before
selecting it on performance. Data648MiB within2GiB cache; existing oneGPU512MiB/
16CPU16GiB-host/30min ceiling unchanged. Runtime gain remains unmeasured; if the
new copy strategy loses, retain/revise the faster path before full integration.
Further Taylor/file-pass reductions remain mandatory; no full streaming mode
or canonical packed upload pipeline is claimed.


Matched scalar/blocked layout component comparison **90702 passed** (review below), source
875f6c4; [receipt](../experiments/streaming-file-tiles/submission-layout-01.json).
Existing one-H200/16CPU16GiBhost/512MiB-owned/30min limits unchanged. No agent monitoring or full-client runtime claim.


### STREAM-002 layout decision and Taylor pass reduction

[90702 passed](../experiments/streaming-file-tiles/report.md#verified-result90702):
all source/file/profile hashes reconcile. The blocked candidate does not show a
consistent layout benefit; restore scalar production traversal and keep the
candidate only in tests. s18 scalar backend calls CPU1.706–1.779 s and CUDA
0.058–0.067 s now separate arithmetic/transfers from local layout overhead.
Complete samples still include warm NFS/read/decode/write/fsync; no whole-client ETA.

Proceed to [bounded complete-block Taylor fusion](../experiments/streaming-taylor-blocks/report.md):
reuse the existing CPU recurrence with an explicit level interval, retaining
multiple levels while a complete aligned block is resident. Mathematical block
independence and inverse ordering are independently tested. A64 MiB s18 value
buffer fits four local levels; a second64 MiB serialization buffer gives128 MiB
explicit payload RAM, no additional native payload scratch or GPU. Compare four
per-level read/write/fsync passes to one fused pass with identical arithmetic,
buffers, inputs, worker count and reversed sample ordering. Logical traffic is
512→128 MiB per sample; runtime is not inferred from that factor. Relative to
smaller window processing, the complete-block route needs a larger RAM buffer;
keep buffer caps explicit and do not select it when they cannot admit it. No
slower option/default change is adopted before measurement. Temporary component
payload retention360 MiB remains within the2 GiB ceiling.

This first group does not solve14 higher s18 Taylor levels, file transposes,
canonical packing or full streaming encoding. After measuring, compose the
shared bounded file schedule and compare CPU versus optional CUDA high-level
windows/local groups, including transfers, before advancing to a full workload.
The CPU-only experiment stays within16 allocated cores/8 active workers,
16 GiB requested RAM/12 GiB RSS,2 GiB cache/4 GiB scratch,20-minute controller/
30-minute scheduler; no resource increase or GPU allocation is required.


Complete-block Taylor component **90705 passed** (review below), source1c95aef;
[receipt](../experiments/streaming-taylor-blocks/submission-blocks-01.json).
CPU-only existing16core/16 GiB-host/ 30-minute envelope,8 active native workers.
No agent monitoring or full-client runtime claim.


### STREAM-002 Taylor pass and shared file transpose

[90705 passed independent review](../experiments/streaming-taylor-blocks/report.md#verified-result90705):
source1003 inputs/profile/360 MiB hashes reconcile, no guards. Four local s18
Taylor levels improve0.646–0.706→0.141–0.213 s complete file time under identical
128 MiB explicit host payloads. Native fused calls take15.83–16.05 ms; keep CPU
local fusion within the admitted buffer rather than prioritize a GPU micro-kernel
while file work dominates this component. Two profiled warm NFS samples are not
full-runtime or laptop estimates. Current resident CPU/GPU defaults are unchanged.

Continue [shared bounded file transpose](../experiments/streaming-file-transpose/report.md):
width-aware byte-preserving storage serves both backends. Dry-run plan reports
signed64-bit extents, two-tile RAM and exact logical calls/bytes; executor guards
alias/truncation/short I/O and preserves every slot without a global index map.
Direct-coordinate/inverse/odd-tail/>4 GiB offset tests pass. Measure256×256 (old65536-word buffer) versus
2048×2048 tiles on2048×4096 slots at both widths, two reversed repeats, all read/
layout/write/fsync costs and hashes. At8-byte width, larger tiles trade1 MiB→
64 MiB workspace for65536→8192 calls; bytes remain64 MiB read +64 MiB write,
no extra file or pass. Runtime is unknown; select by complete timings and do not
silently pick smaller/slower tiles when admitted faster buffers fit. One CPU I/O
worker/4 allocated cores (within the16-core ceiling),16 GiB requested RAM/12 GiB RSS,2 GiB cache/4 GiB scratch,
20-minute controller/ 30-minute scheduler,zero GPUs; unchanged resource ceiling.

After this component, integrate selected local groups, high-level source windows,
vector stages and transposes into one file-backed FFT with complete byte/pass/
lifetime accounting. A lower call count or a local Taylor speedup alone does
not establish feasible full s18 encoding or resolve canonical output ordering.


Bounded file-transpose component **90706 passed** (review below), sourcef97bff2;
[receipt](../experiments/streaming-file-transpose/submission-transpose-01.json).
HPC4 allocated CPU cores/16 GiB requested RAM/zero GPUs, within existing CPU
memory/storage/deadline ceiling. Verified result below; no agent monitoring/full ETA.


### STREAM-002 file transpose passed; compose the shared FFT

[90706 independently passed](../experiments/streaming-file-transpose/report.md#verified-result90706):
1010 source inputs/profile/480 MiB file hashes reconcile, no guard events.8-byte
slots on2048×4096: complete time3.905–3.973→0.164–0.166 s for1→64 MiB workspace;
4-byte slots0.938–1.496→0.118–0.122 s for512 KiB→32 MiB. Calls65536→8192 with
identical bytes and no extra file/pass. Retain larger tiling when admitted;
smaller tiles require explicit constrained-budget choice. Warm profiled HPC NFS
with two reversed repeats; no full-size/laptop/SSD extrapolation.

[Shared file FFT integration](../experiments/streaming-file-fft/report.md) now
composes existing additive/separable/Taylor schedules using bounded storage and
two private files. CPU fused low groups and high-window updates share existing
native arithmetic. Explicit hybrid substitutes CUDA high windows/vector stages
while retaining CPU local fusion; unavailable CUDA fails, never falls back.
Independent CPU Horner/inverse tests cover forced windows/fusion and odd dimensions;
new native admission/high-block tests preserve prior matrix regressions.

Next run true s4/s6 plus2^20-point s16/s18 subdomains under existing bounded1H200/
512 MiB-owned,4 cores/16 GiB requested RAM/12 GiB RSS,2 GiB cache/4 GiB scratch,
20-minute controller/ 30-minute scheduler. Keep all source/profile/I/O/phase/owned
memory and oracle/hash evidence. Small tiles here force integration coverage;
this is not a tile-performance competition or full-size admission. After verified
FFT composition, integrate streamed prefix/pointwise products, verified code
sections and canonical tightly packed sink. No full streaming encoder is claimed.


Shared file-FFT integration **90709 passed** (review below), source41aad8e;
[receipt](../experiments/streaming-file-fft/submission-fft-01.json). Existing
one-H200/512 MiB-owned/4-core16 GiB-host/ 30-minute validation envelope. CPU and
explicit hybrid, full s4/s6 and bounded s16/s18 subdomains; verified below,
no agent monitoring or full-encoding ETA.


### STREAM-002 file FFT passed; stream spectrum products

[90709 verified](../experiments/streaming-file-fft/report.md#verified-result90709):
1018 source inputs/profile/96.13 MiB file/oracle/inverse/counter checks reconcile,
no guard events. Shared CPU and explicit hybrid file FFT passed complete s4/s6
plus2^20-point s16/s18 subdomains. Sampled worker RSS200.160 MiB, largest owned
device3.194 MiB, HPC1H200/4 cores/16 GiB requested RAM. One profiled warm NFS
sample/direction/backend is not a full latency/speedup baseline or s18 ETA.

Preserve runtime optimization: s18 subdomain uses7743 synchronous GPU calls and
477.70 MiB payload each way per direction; high-window Taylor costs exceed CPU
in this forced-small-tile diagnostic. Batch/reuse source windows and choose larger
admitted tiles before full-scale execution. Retain explicit backend choice; no
silent per-stage fallback or complete-runtime projection from these samples.

Next [streamed file spectrum product](../experiments/streaming-file-product/report.md):
mutable work ×read-only section with unaligned byte offset support, three host
tiles, no extra workspace. CPU reuses the existing parallel field-product helper;
CUDA kernel unchanged. Verify forward FFT/product/inverse against independent
scalar polynomial convolution on2^18-point s16/s18 subdomains, exact retained
hashes, transfer/I/O counts, explicit storage and unchanged one-H200512 MiB/
4core16 GiB-host/ 30-minute approval subset. This adds missing arithmetic without
locking the integration tile size or accepting current high-window overhead.
Afterward compose prefix/truncation, verified code-section loading and canonical
tightly packed sink; full low-memory database encoding remains unrun.


Streamed spectrum-file product **90832 passed** (review below), sourceb4a236f;
[receipt](../experiments/streaming-file-product/submission-product-01.json).
Existing one-H200/512 MiB-owned/4core16 GiB-host/ 30-minute validation envelope.
CPU/explicit hybrid,2^18-point s16/s18 subdomains with independent scalar oracle;
No agent monitoring or full-encoding ETA.


### STREAM-002 spectrum product passed; two-file prefix integration

[90832 verified](../experiments/streaming-file-product/report.md#verified-result90832):1028 source
inputs/profile/21 MiB+106 bytes raw files/scalar-convolution/traffic/transfer checks
pass without guards. HPC1H200/4 cores/16 GiB requested RAM,155.809 MiB sampled
worker RSS,3.194 MiB maximum owned device payload,99.753 s controller. CPU/hybrid
share file FFT/product/inverse; no full-size or cross-s latency inference from
these deliberately small profiled warm NFS diagnostics. High-window call/transfer
reduction remains required before full-runtime admission.

Proceed [two-file prefix product](../experiments/streaming-prefix-product/report.md):
first workspace stores P/M in disjoint [0,L)/[L,2L) regions, second supplies FFT
scratch;2L≤N already admitted. Existing FFT/product body is reused through checked
regions rather than adding a third temporary file. Stream uint32 base P/message,
validate base ranges/P[0]=1, forward both, product/inverse, retain K base coefficients
and zero-pad to N for the full transform. Promotion/source I/O costs are explicit;
no full P/message/output/index host array or automatic source authenticity claim.
K1 remains unsupported in this adapter; resident support unchanged.

Independent CPU convolution tests pass s4/s16/s18 andK2/9/17 with odd/even splits;
region bounds/alias/truncation and metadata-before-resize regressions pass. Next
scheduled check usesK8193,L32768 (odd dimension15),N262144 at both widths, CPU
and explicit hybrid, same1H200512 MiB/4core16 GiB-host/ 30-minute validation subset.
Then verified code-section loading, full coefficient composition and canonical
tightly packed sink; maintain high-window I/O/GPU traffic optimization gate.


Two-file prefix-product integration **90923 passed** (review below), source847289b;
[receipt](../experiments/streaming-prefix-product/submission-prefix-01.json).
Existing one-H200/512 MiB-owned/4core16 GiB-host/ 30-minute validation subset,
no added work file. CPU/explicit hybrid, odd prefix dimension15 and promoted
2^18-point s16/s18 subdomains; verified below, no monitoring/full-encoding ETA.


### STREAM-002 prefix passed; verified-file coefficient composition

[90923 verified](../experiments/streaming-prefix-product/report.md#verified-result90923):1037 source
inputs/profile/15 MiB+128 KiB+16 bytes files/scalar truncated H/zero tail/sibling
extents/I/O/transfer checks pass, no guards. HPC1H200/4 cores/16 GiB requested RAM,
152.121 MiB sampled worker RSS,3.132 MiB max owned device,86.563 s controller.
Small forced-tile hybrid s18 is slower than CPU; no automatic backend switch or
speedup inference from fixed-order profiled warm NFS samples. Keep optimization
of repeated windows/source reads/transfers before larger admission.

Next [verified-file coefficient composition](../experiments/streaming-verified-coefficients/report.md):
reuse existing bounded VerifyScalingCode, exact read-only sections and shared
file identity checks, with code provenance/immutability assumptions explicit.
One cold checksum/range scan, no P/spectrum resident arrays; per-operation identity
checks are metadata only. Wire prefix/full stages to genuine code sections and
retain Y=G*((P*M) mod X^K) in coefficient order. CPU small direct-convolution checks
pass; next scheduled s4/s6 t4 true-code CPU/hybrid test validates the complete
coefficient pipeline under existing1H200512 MiB/4core16 GiB-host/ 30-minute limits.
A first cheap s3,t2 fixture failed2L≤N admission; t4 fixture fits, no rule relaxed.

Then canonical mapping/parity and s-bit packed sink; do not call coefficient Y a
canonical encoded database. Wide s17/s18 whole-code verification/complete coefficient
runtime, packed input/remote artifact transport/upload remain unmeasured. Full
streaming table rows remain unrun; TRL/security/permutation scope unchanged.


Verified-file coefficient integration **91041 passed** (review below), sourcecf4b33f;
[receipt](../experiments/streaming-verified-coefficients/submission-coefficients-01.json).
Existing one-H200/512 MiB aggregate-owned/4core16 GiB-host/ 30-minute validation
subset. Genuine s4/s6 t4, CPU/explicit hybrid, independent scalar coefficients;
Verified below; no monitoring or canonical packed/full-s18 encoding claim.


### STREAM-004 coefficient gate passed; compare canonical output

[91041 verified](../experiments/streaming-verified-coefficients/report.md#verified-result91041):1046 source
inputs/profile/124386 bytes genuine artifacts, CPU/hybrid scalar coefficient,
section/digest/I/O/transfer/guard checks pass. Small s4/s6 full coefficient pipeline,
not wide/full-size encoding. HPC1H200/4cores16 GiB-requested,139.070 MiB worker RSS,
0.077 MiB max aggregate owned device,64.081 s controller. Fixed-order profiled
hybrid slower on small cases; explicit backend selection preserved.

Next [canonical packed output](../experiments/streaming-canonical-output/report.md):
reuse native primitive-coordinate/range/parity loop to emit64-bit position/value
records; reuse the two dead transform files for stable external radix ordering
or one high-bit partition plus an admitted base-value block. Emit bounded exactly
s-bit chunks with exact coordinate coverage and partial-sink failure semantics.
Tag records are temporary metadata, not padding in the encoded database.

Present the material trade-off before adoption: with64 MiB record tiles and64 KiB
queues, s18 radix stage peak256 MiB versus bucket1088.063 MiB; logical ordering
I/O6.641→2.641 TiB (including packed staging), no third workspace. Runtime/large
bucket initialization/scatter are unknown. Both modes require explicit selection;
no default is chosen. The [primary projection table](encoding-status.md#canonical-packed-output-candidates)
retains s16–20, distinguishing capacity from measured support and admission.

Independent native high-origin/tag tests, ordinary sorting/malformed/sink tests
and genuine CPU codeword/bit-address packing tests pass. Next bounded job combines
true s4/s6 CPU/hybrid coefficients with both output modes, plus a separate synthetic
s10 two-reversed-repeat ordering comparison. Existing1H200512 MiB/4core16 GiB-host/
30-minute subset, about75 MiB raw retention. The synthetic case cannot establish
s18 bucket/runtime or a laptop/SSD ETA. After evidence review, choose the measured
candidate with the user-facing memory/time uncertainty clear, then optimize full
FFT/source/transfer costs and add packed input/transport/recovery before scaling.


Canonical packed-output integration/comparison **91135 verified**, sourcecaeb4e3;
[verified report](../experiments/streaming-canonical-output/report.md#verified-result91135).
Genuine s4/s6 CPU/hybrid scalar codeword/bit-address packed oracles match both modes.
1058 source inputs,78066786 retained bytes/profile/guards verify. HPC1H200/4cores/
16 GiB-requested;142.730 MiB sampled worker RSS,74.203 s controller. Synthetic s10
radix/bucket complete times0.07531/0.04907 s then0.11940/0.11305 s; logical traffic
69.25→37.25 MiB (minus4 bytes), both planned5.006 MiB payload. Bucket is the next
explicit ordering candidate, but large1 GiB scatter cost and runtime remain unknown.
No large default or full-s18 ETA follows from noisy warm HPC NFS diagnostics.

### STREAM-005 reduce repeated Taylor source reads

[Verified source-read comparison91181](../experiments/streaming-taylor-reads/report.md#verified-result91181)
merges active overlapping/adjacent intervals from the existing degree/ticket rules,
reads/decodes the union once, then copies into unchanged packed slots. Preserve
inactive zeros and source independence; shared CPU/CUDA arithmetic, target writes,
transforms and GPU calls/H2D/D2H stay identical. Single-client file storage only;
distributed/reference access remains unchanged.

Trade-off: additional admitted staging≤4 MiB(s≤16)/8 MiB(wider fields), plus tiny
interval metadata and one copy per active source slot. File calls/bytes/decodes
fell in the bounded run; setup and disk capacity are unchanged. Complete latency
is mixed as recorded below; large runtime/copy cost remains unmeasured. Default remains packed; coalesced requires explicit selection and
host cap. Compare2^20-point s16/s18 forward/inverse CPU and explicit hybrid using
the established one-H200/512 MiB-owned/4-core16 GiB-host subset, saving each completed
case/profile/raw files. Focused ordinary snapshot and native Horner/inverse tests
cover active/clipped source ranges, modes/widths, odd dimensions and admission.

After evidence review, update primary reference with exact read/call/time/memory
costs; select only a measured candidate. Then reduce GPU call/transfer duplication,
complete packed message/remote cache/upload/restart adapters and measure the complete
file schedule before larger admission. Full streaming s16–18 encoding remains unrun.

Paired source-read comparison **91181 verified**, source27bbe30; [report](../experiments/streaming-taylor-reads/report.md#verified-result91181).
1064 source inputs/192 MiB raw files/profile/guards and identical output/write/GPU
invariants pass. Read calls91311→70956, bytes−21.81%, but complete times mixed:
s18 CPU forward1.61682→1.57626 s, inverse1.06425→1.06115 s; hybrid forward
1.40055→1.29625 s, inverse0.77739→0.77284 s. s16 hybrid forward slowed3.35% and
CPU inverse0.44%. Profiled fixed-order warm HPC NFS, no reliable total-speedup
claim. Extra32/64 KiB staging here, general maximum4/8 MiB. Packed stays default.
HPC1H200/4cores16 GiB-requested;221.328 MiB worker RSS,88.806 s controller.

### STREAM-005 amortize bounded calls and remove intermediate passes

Next [tile/transpose/fusion comparison](../experiments/streaming-tile-schedule/report.md)
uses the existing schedule knobs before designing a new GPU ABI. Three coupled
settings8192/65536/262144 tile words,64/128/256 transpose edge,3/6/8 local fused
levels on the same2^20-point s16/s18 subdomains. Packed reads throughout; CPU and
explicit hybrid forward/inverse, same full oracle. Reuse shared worker/guards,
persist each completed case, measure total and phase clocks plus exact traffic.
No extra small-case suite/calibration or new arithmetic/kernel.

Storage payload grows128 KiB→1 MiB→4 MiB(s16),256 KiB→2 MiB→8 MiB(s18), plus
native scratch/metadata/runtime/oracles/cache. Device two-tile payload64 KiB→
512 KiB→2 MiB(s16),128 KiB→1 MiB→4 MiB(s18), plus field metadata/tables/context.
Larger bounded memory may amortize calls and avoid intermediate Taylor I/O and
transfers; additional local CPU work can reduce GPU benefit. Setup/runtime are
unmeasured; defaults unchanged and small budgets remain supported. Existing
one-H200/512 MiB/4core16 GiB/2 GiB-cache/4 GiB-scratch/ 30-minute subset suffices;
288 MiB raw retention. The test fixture explicitly admits32 MiB storage payload
so the8 MiB wide plan fits; allocation-free admission regression covers all rows.

After evidence review select only a measured bounded candidate with explicit
memory/setup/runtime scope, then optimize remaining compact transfers/batching if
still needed. Compose packed inputs and complete client/transport/recovery next;
full streaming s16–18 and reliable full-s18 runtime remain unmeasured.

Tile/fusion schedule comparison **91183 verified**, source56bab2e;
[verified report](../experiments/streaming-tile-schedule/report.md#verified-result91183).
1068 pinned inputs/288 MiB raw files/profile/guards/all CPU-hybrid oracles pass.
HPC1H200/4cores16 GiB requested;215.543 MiB worker RSS,92.335 seconds controller.
File read calls91311→20652→8743, writes40639→16971→8272; GPU calls7743→571→76.
s18 GPU payload477.699→279.828→147.914 MiB each way. Larger s18 CPU forward/
inverse1.36611/0.64518 seconds, hybrid0.97176/0.24622 seconds, versus reference
1.62883/1.08541 and1.30049/0.77504 seconds. Medium forward is faster than larger
(CPU1.29304,hybrid0.88340 seconds); one profiled fixed-order warm NFS suite does
not establish a universal default. Medium/larger remain explicit candidates;
complete-client/laptop/SSD/full-s18 runtime is still unknown.

### STREAM-006 bounded packed message input, then complete local client

[Prepared integration](../experiments/streaming-packed-input/report.md): borrow an
immutable regular file of exactly ceil(K*s/8) bytes, LSB-first base values and
zero trailing padding. Decode only a configured chunk into the unchanged uint32
prefix boundary; same P/spectrum data, coefficient/output schedule and CPU/CUDA
arithmetic. Reader ownership/alignment/extent/identity checks and prefix underlying
workfile alias checks must fail before source corruption. No expanded input file
or K-sized production array. Tests cover s2..20 unaligned bit origins, truncation,
padding/caps/mutation and genuine CPU coefficients against scalar convolution.

Extra persistent input staging≤ceil(min(tileWords,K)*s/8)+1 bytes, about32/17/18 MiB
at64 MiB transform tiles for s16/17/18, in addition to existing phase/native/runtime
buffers. Saves input storage/reads4K→ceil(K*s/8) bytes, adds bit decode, locking,
metadata checks and allocation; setup and complete runtime must be measured.
Counter semantics remain explicit: prefix file stats include logical decoded4K
reads; separate physical packed counters replace those bytes, not add to them.
No default changes or claim that the final whole-client resource ledger includes
this new persistent adapter already.

Bounded next job reuses genuine s4/s6,t4 CPU/hybrid coefficient and both canonical
output modes/oracles, saves each case and checks exact packed physical bytes/calls.
Raw uint32 message/oracle files are retained **test fixtures outside sample clocks**.
No synthetic ordering rerun needed. Same1H200/512 MiB/4core16 GiB/2 GiB-cache/
4 GiB-scratch/ 30-minute validation subset; under256 KiB raw fixture retention.
Remote download/upload and restart are not implemented by a local ReaderAt.

After validation compose the reusable complete local client runner/API with explicit
backend, tile/fusion/output/cap settings, an allocation-free full resource/disk/I/O
inventory including input staging, and coherent commit/restart semantics. Then add
remote adapters and increase scale under separate resource admission as needed.
Optimize remaining transfer/batching bottlenecks from complete measurements rather
than delaying this composition for further isolated microbenchmarks. Full streaming
s16–18 and reliable full-s18 runtime remain unmeasured; permutation/masking deferred.

Genuine packed-input integration **91185 verified**, sourcef756064;
[verified report](../experiments/streaming-packed-input/report.md#verified-result91185).
1074 source inputs/210475 raw bytes/profile/guards/all CPU-hybrid and both output
mode codeword/bit oracles pass. s4/s6 read15/442 packed bytes in1/3 calls,
staging16/193 bytes; coefficient CPU0.03405/0.89945 seconds, hybrid0.11330/1.03774
seconds. HPC1H200/4cores16 GiB-requested;145.305 MiB worker RSS,71.797 s controller.
Small profiled warm NFS diagnostics, no speedup/default/full-s18 ETA claim.

### STREAM-007 compose complete execution and resource admission

[Prepared shared local-file prototype](../experiments/streaming-local-client/report.md)
executes existing packed input/coefficient/canonical output stages without fixture
resets, one complete encoding clock, explicit backend/tile/fusion/output options.
Before work, allocation-free plan checks both backend scratch/owners plus packed
input staging, maximum phase payload and explicit host/device metadata reserves.
Disk sum covers code cache, packed input/output and two8N work files; excludes
extra test fixtures/old caches/storage margin. Reserves are admitted estimates,
not measured native host ownership; runtime/allocator/heap/cache/context need
headroom. Check aggregate GPU owned bytes against the plan around coefficient work.
No new arithmetic, transforms, workfile or slower-memory default.

CPU composition checks genuine scalar/Go coordinate/packed-byte oracle and rejects
backend/sink alias/position errors before mutation. New bounded integration reuses
s4/s6 CPU/hybrid fixture/setup/callbacks, one explicit bucket output, exact whole
pipeline stats/physical/logical counters, raw file SHA and profiles. Same1H200/
512 MiB/4core16 GiB/2 GiB-cache/4 GiB-scratch/ 30-minute validation subset; under256 KiB
raw retention. No synthetic or kernel/sanitizer rerun for unchanged arithmetic.

Successful execution requires final immutable source checks, exact output extent
and fsync; a failed borrowed sink remains provisional. **This is not path-managed
publication or a restart checkpoint.** After integration, implement source/code/
option-bound managed paths/commit/recovery and public runner/API, then remote
adapters and larger representative complete runs under resource admission. Keep
remaining performance work tied to the complete schedule. Full low-memory s16–18,
full-s18 runtime and secret permutation/masking remain unfinished.

Complete local-file integration **91225 verified**, sourcea4c598bd;
[verified report](../experiments/streaming-local-client/report.md#verified-result91225).
1081 committed inputs/200875 raw bytes/profile/guards/full packed oracles/combined
plans and source/physical/logical counters pass. s4 CPU/hybrid0.03857/0.08288 s;
s6 CPU/hybrid0.95978/0.91791 s, no fixture restoration. HPC1H200/4cores16 GiB-requested,
144.965 MiB worker RSS,67.793 s controller. Small profiled warm NFS, no full-s18 ETA.

### STREAM-008 managed output commit and completed-output recovery

[Prepared manager](../experiments/streaming-output-recovery/report.md) reuses the
existing bounded metadata writer and directory sync helpers. Source binding is
verified code SHA, packed input SHA, exact plan/options and implementation revision.
A private namespace has a nonblocking Linux/macOS flock released on process exit.
Write/sync staged output, write durable ready metadata, rename payload, sync its
directory and commit final metadata last. Sync parent on fresh directory creation.
Consumers require matching commit metadata; filenames alone do not prove completion.

Recovery checks cheap binding fields before large reads, hashes entire packed
input and completed output, and skips the encoder. Fully written ready temporaries
can be promoted after checksum verification; a torn final-commit temporary is
regenerated only after ready/payload validation. No useful payload/cache/profile
is discarded. Wrong revision/options/input, corrupt output, malformed records or
concurrent owners fail. **Unfinished numerical work has no checkpoint here**;
retain partials and require a fresh admitted namespace. Public managed workfile
lifecycle/API/CLI and finer checkpoints remain next work, not already implemented.

Costs: one packed-input checksum pass per managed invocation; one output checksum
pass only recovery, no payload copies/extra workfile/FFT/GPU work.An extra1 MiB host reserve covers64 KiB hash
staging and metadata, checked against remaining parent host cap before work. Up to384 KiB bounded metadata/
temporaries plus empty lock are additional principal storage; actual records small.
Runtime/fsync cost unmeasured, explicit opt-in layer; no existing default changes.
Input/code metadata assumes immutability and trusted provenance, not adversarial
rewrites; durability depends on filesystem sync semantics. Linux tested, macOS
not executed. Recovery stats preserve original encoding times, measured recovery
clock reports only new work.

CPU tests cover genuine normal output, rename boundaries, ready temporary/final
commit repair, revision/options mismatch, concurrent locks, payload corruption,
strict metadata and preserved unfinished output. Next bounded job uses only one
representative s6,t4 CPU/hybrid case with existing kernels/oracles, normal publish
then committed-output verification, exactly one encode callback. Same1H200/
512 MiB/4core16 GiB/2 GiB-cache/4 GiB-scratch/ 30-minute validation subset. No extra
synthetic/sanitizer run. Then public runner/API and complete managed work lifecycle,
optional numerical checkpoint trade-offs, remote adapters and larger representative
complete runs under resource admission. Full streaming s16–18/time remains unmeasured.

Managed output publication/reuse **91281 verified**, sourcec1b1259b;
[verified report](../experiments/streaming-output-recovery/report.md#verified-result91281).
1089 inputs/198040 raw bytes/profile/guards/full oracle/every source/revision/options/
commit checksum and exactly one encode/backend pass. s6 CPU/hybrid publish0.93038/
1.03379 s, verified reuse0.00672/0.00566 s; original encoding0.90758/1.01158 s not
repeated. HPC1H200/4cores16 GiB-requested;143.156 MiB worker RSS,68.543 s controller.
Small profiled warm NFS, excludes initial source scan/backend setup; no full-s18 ETA.

### STREAM-009 public library API and managed workspace

[API guide](streaming-client.md), [reproducible integration](../experiments/streaming-client-api/report.md).
Expose allocation-free complete `PlanStreamingClient` and `EncodeStreamingClient`:
explicit backend/tile/fusion/read/output/cap settings, immutable verified local
code/packed input, retained private workfiles and committed packed output. Move
existing CPU/CUDA fixture adapters into maintained build-tagged factories and keep
measurement wrappers thin. No duplicate arithmetic or CUDA kernels. Native tag
ownership query plus matrices and bounded CUDA setup tables reconcile with host
metadata reserve. Split aggregate device budget across both two-tile owners and
compare sparse CPU/GPU metadata before mixing stages. Reserves/owned capacities
are not hard process RSS; allocator/runtime/heap/cache/context headroom remains.

Backend construction occurs only inside fresh encoding callback; completed-output
recovery can run in ordinary Go builds without native/CUDA libraries or a present
plugin. Workfiles are created exclusively after metadata admission, closed and
retained; no implicit deletion/recomputation. Public CPU requires liftrs_cpp+cgo;
fresh hybrid requires both tags/cgo and explicit trusted plugin/device. Source
revision/options binding and narrower output-only recovery semantics remain.
Public arithmetic/constructor ranges are not evidence of full-size feasibility.

Ordinary public planning and pure-Go fixture recovery, genuine CPU public encode/
retain/reuse and metadata-underestimate tests pass. Next bounded job: one genuine
s6 CPU/CUDA public fresh/reuse, then a separately built CGO_ENABLED=0 binary recovers
both outputs. Independent scalar/Go coordinate/bit oracle, all metadata/file SHA,
reported ownership/caps and full timing boundaries. Public total now includes
source verification and deferred backend setup; do not silently compare it with
older internal encoding-only/managed clocks. Save each backend before later phases,
retain native and ordinary profiles (ordinary may have few CPU samples).
Same1H200/512 MiB/4core16 GiB/2 GiB-cache/4 GiB-scratch/ 30-minute subset; no extra
kernel/synthetic/sanitizer suite for unchanged arithmetic.

After evidence review, add public CLI and scale complete runs using existing
verified artifacts. Numerical checkpoint trade-offs still need explicit choice;
remote adapters and full-size s16–18 measurements follow within admission. Existing
resident defaults and protocol/permutation/masking/TRL limitations unchanged.

Public API/native+ordinary recovery **91327 verified**, source87b83814;
[verified report](../experiments/streaming-client-api/report.md#verified-result91327).
1104 inputs/165485 raw bytes/profiles/guards/full scalar-Go-coordinate-packed oracle,
source/commit/file hashes and ownership/caps pass. s6 CPU/CUDA public total1.07695/
2.31012 s, encoding1.04158/1.13958 s; CUDA setup1.14491 s. Separate CGO_ENABLED=0
binary recovers both outputs0.00349/0.00339 s without native/CUDA setup. HPC1H200/
4cores16 GiB-requested;143.816 MiB worker RSS,72.519 s controller; ordinary RSS
unsampled due short duration. Small profiled warm NFS; no full-s18/laptop/SSD ETA.

### STREAM-010 public CLI and first larger complete case

[Command/usage](streaming-client.md#command-line-wrapper),
[reproducible retained-s8 experiment](../experiments/streaming-client-cli/report.md).
Add cmd/pir-encode using the API, strict <=64 KiB version1 JSON, explicit disk-stream/
backend/byte budgets, relative paths beside config, source revision binding,
header-only no-write/no-profile/no-backend dry run and completed-output recovery.
Enable retained exclusive CPU profiles for execution; stderr work logs timestamped/
bounded, stdout pure JSON. CLI wall includes config/header preflight/profile flush;
API total and original encoding clocks are narrower. Profiling cost remains visible.
No duplicate encoding algorithms or change to resident defaults.

Reuse verified genuine s8,t5,N65536,K7381 code/support from distributed-command/
command-01, fixed cache hashes independently checked before copying read-only.
No new preprocessing. Ordinary Go orbit basis from canonical support, verified
P/spectrum and independent prefix/array transforms/canonical mapping/bit packing
produce a dense deterministic seed530019 reference. Reference arrays/setup are
outside CLI timings and inside total RSS/fixture profile. Prefix/full64 KiB tiles,
6 fused levels,128 transpose edge, bucket8 bits with64 KiB tag/chunks and4 KiB queues,
4 CPU workers/32 MiB principal cap/8 MiB metadata reserve; GPU512 MiB/64 MiB reserve.
One CPU/CUDA fresh then ordinary CLI recovery; plain binary also dry-runs each.
No synthetic/kernel/sanitizer rerun. Source/revision/input/commit/JSON/stdout-stderr/
all payload SHA/profile/guard checks persist completed arms before later phases.

Same1H200/4core16 GiB-host/12 GiB-RSS/2 GiB-cache/4 GiB-scratch/ 30-minute validation
subset. New raw retention under4 MiB plus binaries/plugin, old caches untouched.
Sixteen-fold larger domain than s6, but curve/input/tiling change too; no isolated
scaling/speedup claim. After evidence review update reference, select next retained
larger fixture and profile complete invocation/runtime bottlenecks before resource
increase. Remote adapters, optional numerical checkpoint trade-offs and full-size
s16–18 streaming remain unfinished; protocol/permutation/masking/TRL goals unchanged.

Retained genuine s8 CLI comparison **91430 passed**, sourceddbaf387;
[verified report](../experiments/streaming-client-cli/report.md#verified-result91430).
CPU/CUDA initial CLI1.43119/2.62281 seconds, encoding1.39265/1.42559 seconds;
CUDA setup1.16317 seconds. Ordinary command recovers both in0.01540/0.02006 seconds.
Sampled process-group RSS28.805/154.430 MiB;2631662 raw bytes retained. All1112
source/oracle/payload/binding/profile/guard checks pass. Small profiled warm NFS;
transpose1.276/1.279 seconds dominates. No default or full-size feasibility change.

### STREAM-011 larger complete client and invocation/I/O costs

[Retained s10 experiment](../experiments/streaming-client-s10/report.md) reuses the
verified published s10,t5,N1048576,K146641 preprocessing, no discovery rerun.
Keep one shared fixture/runner/CLI/API/encoding implementation. Manifest explicitly
names shape/digests and historical support-slot width, with independently checked
source provenance. Independent Go reference and bit-address oracle test10-bit
input/output across byte boundaries (input183302 bytes, output1310720 bytes).
Run native CPU and CPU/CUDA fresh then ordinary command recovery; profiles and
completed phase results retained. Increase explicit tiles64 KiB→1 MiB, transpose
edge128→512, fused levels6→8, within the existing32 MiB principal/8 MiB metadata
host plan and512 MiB/64 MiB-reserve GPU budget. This uses more bounded RAM to reduce
calls; exact aggregate plan is saved before execution. Workfiles16 MiB per backend,
raw retention under64 MiB plus binaries/plugin, below2 GiB allocation ceiling.
No claim that changed workload/tiling isolates s-scaling or that GPU must win.
HPC1H200/4cores16 GiB requested RAM/12 GiB RSS guard/4 GiB scratch/ 30-minute cutoff,
unchanged admission. Target controller2–8 minutes excluding queue (projection;
120-second independent reference and300-second-per-command bounds). Use measured
phase/call/traffic and setup to choose the next runtime improvement or scale step;
do not add unrelated validation. Numerical restart/remote adapters/full s16–18
streaming remain unfinished, resident defaults unchanged.


Retained s10 complete CLI validation **93924 passed**, source df242d96;
[verified report](../experiments/streaming-client-s10/report.md#verified-result93924).
All1117 source inputs,43633483 raw bytes, full independent Go10-bit oracle and
source/input/commit/profile/guard checks reconcile. HPC4 CPU cores/16 GiB requested
RAM and optional1 H200; full streaming s16–18 remain unrun.

| Complete s10 backend | Initial CLI runtime | Encoding runtime | Setup runtime | Ordinary CLI recovery runtime | Sampled peak process-group RSS |
|---|---|---|---|---|---|
| CPU |1.76015 seconds |1.71567 seconds |0.00374 seconds |0.04546 seconds |36.285 MiB |
| CPU/CUDA |1.96103 seconds |0.83598 seconds |1.08528 seconds |0.04915 seconds |158.336 MiB |

Input183302 bytes/output1310720 bytes, tightly packed10-bit values. GPU-owned4.093
MiB (context extra); host plan12.237 MiB plus1 MiB managed reserve, distinct from
RSS. Small profiled warm NFS pair, not laptop/SSD or a full-size speedup estimate.
The [next I/O optimization](../experiments/streaming-contiguous-io/report.md) uses
larger explicit tiles and contiguous transpose spans; resident defaults unchanged.


### STREAM-012 contiguous transpose I/O and bounded tile comparison

93924 shows GPU row/column work only0.081 seconds versus transpose0.365 seconds,
with15157 coefficient reads and14510 writes. Combine complete contiguous row
bands in the shared byte-preserving transpose using existing tile buffers; for a
fixed plan byte traffic, layout arithmetic and memory are unchanged. Plan/stats
must count actual combined calls. Preserve short-I/O/EOF/error behavior, tails,
wide offsets and progress. CPU/GPU both use this storage code. Preserve historical
experiment counters with the producing verifier rather than rewriting old results.

Validate the same retained genuine s10 code/message/Go oracle with explicit4 MiB
tiles/1024 edge/8 fused levels. Both full and prefix transpose matrices now fit a
tile, permitting one read/write per transpose instead of per row. Principal host
plan grows12.237→24.237 MiB plus unchanged1 MiB managed reserve; GPU plan68→76 MiB
including the unchanged64 MiB metadata reserve (actual ownership/context extra).
Workspace/storage remains16 MiB per backend; no extra transforms or disk passes.
Larger batches may change native/GPU invocation and transfer counts, which must
be measured; runtime remains unknown and no new tile default is selected. Same
existing1H200/512 MiB/4core16 GiB/2 GiB-cache/4 GiB-scratch/ 30-minute allocation.
[Runner/resource plan](../experiments/streaming-contiguous-io/report.md). Compare
full phase/call/byte counters and initial setup-inclusive latency before growing
size; avoid unrelated validation suites. Full s16–18/remote/numerical restart unrun.


Contiguous transpose I/O validation **93930 passed**, source2131537e;
[verified report](../experiments/streaming-contiguous-io/report.md#verified-result93930).
1121 frozen inputs,43633433 raw bytes and full source/Go oracle/commit/profiles/
guards verify. HPC4 CPU cores/16 GiB requested RAM and optional1 H200.

| Complete s10,4 MiB tile backend | Initial CLI runtime | Encoding runtime | Setup runtime | Sampled peak process-group RSS | Owned GPU memory |
|---|---|---|---|---|---|
| CPU |1.52326 seconds |1.47716 seconds |0.00342 seconds |53.441 MiB |0 MiB |
| CPU/CUDA |1.58827 seconds |0.56654 seconds |0.98340 seconds |167.023 MiB |12.093 MiB |

Coefficient reads15157→488/writes14510→97, identical byte traffic and packed output
versus93924. Transpose CPU0.332→0.082 seconds/GPU0.365→0.083 seconds. Principal host
plan24.237 MiB plus1 MiB reserve, device plan76 MiB reserve-inclusive; extra runtime/
context/cache distinct from these measures. Prior warm profiled NFS samples,
tiles/coalescing change together; no universal/full-size speedup claim.
Next [matched Taylor schedules](../experiments/streaming-taylor-schedules/report.md)
compares8 vs10 fused levels at the same capacities. Full s16–18 streaming unrun;
no resident/default schedule change.


### STREAM-013 complete Taylor schedule selection

93930 GPU Taylor0.23796 seconds now dominates transpose0.08345 seconds and vector
rows/columns0.08857 seconds. Use the same retained genuine s10 code/support/message,
verified Go oracle,4 MiB tile/1024 edge and resource/output plan to compare8 vs10
fused Taylor levels. At this size the full1024-column/1024-row block and prefix
512-column/1024-row block fit the existing tile; fusion10 covers every Taylor stage.
Existing native CPU fused-block implementation handles these stages, replacing
remaining CPU/GPU per-window storage calls and GPU Taylor transfers. No extra
arithmetic passes, buffer capacity or larger tile admission; CPU work shifts versus
GPU work and runtime benefit is unknown. Keep both schedules explicit and retain
the faster validated mode when capacity fits; no automatic schedule/default change.

One shared build/reference, four isolated fresh cases:8-level CPU/CUDA,10-level
CPU/CUDA; each retains profile/phase/byte/call reports, dry run and ordinary recovery.
Store separate workfiles/commits for all four; under128 MiB raw plus binaries,
still below2 GiB allocation cap. Same existing1H200/512 MiB/4core16 GiB/4 GiB-scratch/
30-minute subset. Regress namespace isolation/schedule coverage and preflight full
fusion capacity; unchanged kernels need no additional sanitizer suite.
[Runner/resource plan](../experiments/streaming-taylor-schedules/report.md).
Compare within backend and setup-inclusive CLI separately; fixed order/small warm
NFS measurements cannot establish full-size speedups. Then select measured settings
and specify next larger complete-case source/storage/runtime admission rather than
continuing unrelated small validation. Remote/numerical restart/full s16–18 remain.


Matched8/10-level Taylor schedule comparison **94084 passed**, source0edf59a9;
[verified report](../experiments/streaming-taylor-schedules/report.md#verified-result94084).
1126 frozen inputs,79818841 raw bytes and all Go oracle/commit/profiles/guards verify.
CPU encoding1.51470→1.42525 seconds, GPU0.56293→0.46519 seconds; setup-inclusive CLI
CPU1.46659/GPU1.50649 seconds for10 fused levels. Sampled process-group RSS55.027/
168.402 MiB, actual GPU-owned12.093 MiB (context extra). Same24.237 MiB+1 MiB host
plan/76 MiB reserve-inclusive device plan. Coefficient calls488/97→32/31 reads/writes,
read bytes170568140→87742924/write bytes105893888→88080384, identical packed output.
One profiled warm HPC NFS sample per schedule/backend; no universal speedup claim.
Next [retained s13 CPU streaming](../experiments/streaming-client-s13/report.md),
then GPU, under existing per-job storage limits. Full s16–18 streaming unrun;
no resident/default schedule change.


### STREAM-014 next larger complete case: retained s13 CPU, then GPU

94084 selects full Taylor fusion where it fits (s10): native CPU blocks reduced
file/GPU-window work without increasing buffers. Scale by deriving admitted fusion
from each domain, not assuming fixed10 levels. At s13 the existing4 MiB tile admits
prefix8/full7. Reuse trusted verified laptop-exported316141225-byte s13 online file,
source/cache seals and dense seed53001913-bit input, no preprocessing rerun.

[Concrete CPU-first runner/resource plan](../experiments/streaming-client-s13/report.md).
Same4cores16 GiB requested RAM/12 GiB RSS guard/8 GiB Go soft cap/4 GiB scratch/
30-minute cutoff, zero GPUs. Native resident64-bit reference agrees with streaming
32-bit layout but shares arithmetic; not full independent Go proof. Validate that
reference route on a genuine small Go fixture, retain its separate profile/RSS,
then run larger reference outside CLI clocks. Workspace reference cap4 GiB, projected
reference RSS under6 GiB, separate from client26.125 MiB+1 MiB buffer plan.

One fresh CPU+ordinary recovery per job retains1 GiB work,104 MiB output,18.483 MiB
input,301.495 MiB copied code and104 MiB oracle, plus metadata/binaries, under1.7 GiB
new retention versus2 GiB cap. Combined CPU/GPU work would exceed that cap; preserve
all CPU data and stage GPU as the next admitted single-GPU job rather than delete
work or silently raise storage. Verify GPU plan before submission. Estimated CPU
encoding2–6 minutes/controller3–12 minutes excluding queue; unknown NFS/shape effects,
reference300-second/CLI600-second cutoffs/controller20-minute guard. Source preflight,
progress/profiles and phase evidence retained. No new production algorithm/default.
Full s16–18 streaming/remote adapters/numerical checkpoints still unvalidated.


Retained s13 CPU streaming **94092 passed**, source6d2f9d59;
[verified report](../experiments/streaming-client-s13/report.md#verified-result94092).
1130 frozen inputs/1.516 GiB raw data, source/input/commit/profiles/guards and
104 MiB tightly packed output agree with resident native64-bit reference. Shared
arithmetic, not independent full Go proof. HPC4cores16 GiB requested RAM, no GPU.
CLI143.550 seconds/encoding142.954 seconds (2 min22.954 seconds), sampled streaming
RSS66.688 MiB, plan26.125 MiB+1 MiB reserve, retained work1 GiB. Reference114.223
seconds/1.497 GiB sampled RSS is a separate process outside CLI timing. Controller
318.858 seconds. Ordinary recovery0.96046 seconds with no backend initialization.
[GPU follow-up](../experiments/streaming-client-s13-gpu/report.md) reuses this
verified input/oracle/profile, no reference rerun; preflight device plan80 MiB
includes64 MiB reserve, within512 MiB cap. Full s16–18 streaming unrun; defaults unchanged.


### STREAM-015 s13 GPU with verified retained CPU reference

94092 establishes complete s13 streaming CPU142.954-second encoding at66.688 MiB
sampled RSS, versus the separate resident reference1.497 GiB RSS. Rows/columns
100.367 seconds dominate; Taylor29.782 seconds and transpose5.264 seconds remain.
[GPU follow-up plan](../experiments/streaming-client-s13-gpu/report.md) uses identical
code/message/4 MiB tile/1024 edge/prefix8/full7/bucket settings, swapping only the
explicit backend. GPU plan80 MiB includes64 MiB reserve, host26.125 MiB+1 MiB reserve;
actual ownership/context/RSS/runtime must be measured. Same existing1H200/512 MiB/
4core16 GiB/2 GiB-cache/4 GiB-scratch/ 30-minute validation admission.

Pin CPU94092 results and reference-profile digests, recheck completed job/shape/
code and all retained input/oracle sizes+SHA, copy/recheck under a new private
namespace before expensive builds. Retain source job/revision/paths/digests and
label copied reference timing/profile/workspace **historical, not repeated or
allocated in this job**. Skip reference compilation/execution; use one GPU fresh
CLI then ordinary-build dry/recovery, retaining all phase evidence. The larger
oracle shares native arithmetic, only narrower layout/pipeline agreement. Preserve
CPU work; new GPU data still under1.7 GiB, existing2 GiB per-job ceiling unchanged.
Projected GPU encoding30–120 seconds/controller1–5 minutes after start excluding
queue, uncertain transfers/window/NFS effects;600-second CLI/20-minute controller
cutoffs retain headroom. After terminal evidence compare complete CPU/GPU bottlenecks
and specify next larger source/storage/time admission, not unrelated small tests.
Full s16–18 streaming/remote adapters/numerical restart unvalidated; defaults unchanged.


Retained s13 GPU streaming **94093 passed**, source5636011b;
[verified report](../experiments/streaming-client-s13-gpu/report.md#verified-result94093).
1134 frozen source inputs/1.516 GiB raw data, source/input/commit/profile/guard and
pinned CPU-oracle checks pass;104 MiB tight output matches94092. No reference rerun,
larger oracle shares native arithmetic. HPC1 H200/4cores16 GiB requested RAM:
CLI47.096 seconds, encoding44.786 seconds, setup0.99727 seconds, sampled streaming
RSS186.469 MiB, actual owned GPU16.257 MiB (context extra). Ordinary recovery0.94225
seconds. Host plan26.125 MiB+1 MiB reserve, device plan80 MiB reserve-inclusive.
Taylor28.389 seconds dominates; same20.914 GiB coefficient reads/8.156 GiB writes.
[Explicit larger-tile trial](../experiments/streaming-s13-large-tiles/report.md)
spends more bounded memory to reduce Taylor/file work within existing admission;
no default change. Full s16–18 streaming/remote adapters/numerical restart unvalidated.


### STREAM-016 select practical client buffers before larger storage admission

94093 GPU encoding44.786 seconds is dominated by Taylor28.389 seconds, versus
vectors5.796 seconds and transpose5.341 seconds. Prepare one explicit larger-buffer
candidate on the same s13 code/input/oracle:64 MiB tiles/4096 transpose edge,
prefix12/full11 fused Taylor levels,512 MiB public host cap. Greater native CPU
fusion replaces more GPU-window and file work; fewer independent CPU blocks may
cost runtime. No default adoption or silent CPU/GPU trade. Smaller4 MiB mode retained.

[Concrete resource/method plan](../experiments/streaming-s13-large-tiles/report.md).
Principal host26.125→282.983 MiB plus1 MiB reserve, GPU plan80→320 MiB including
unchanged64 MiB reserve. Actual ownership/context/RSS unknown. No extra transform
or work/storage:1 GiB work and under1.7 GiB new retention, unchanged2 GiB guard.
Same existing1H200/512 MiB owned/4core16 GiB requested/4 GiB scratch/ 30-minute subset.
Projected encoding20–90 seconds/controller1–5 minutes, uncertain; CLI600-second
cutoff and source/reuse/profiles/logs/guards retain headroom. Multiple parameters
change together; prior baseline is not an isolated/repeated speedup experiment.
After evidence review select explicit target-buffer settings and prepare next
complete source/storage/time admission. s14's4 GiB workfiles cannot fit current
2 GiB retained-data ceiling, so no larger full job submitted without reviewed
storage agreement. Full s16–18 streaming/remote/numerical restart remain unvalidated.


Explicit larger-tile s13 validation **94094 passed**, sourceba0e895b;
[verified report](../experiments/streaming-s13-large-tiles/report.md#verified-result94094).
1138 frozen inputs/1.516 GiB raw data, source/pinned CPU oracle/output/commit/profile/
guards pass. Encoding44.786→40.093 seconds, CLI47.096→42.382 seconds; sampled host
RSS186.469→743.926 MiB and owned GPU16.257→256.257 MiB, context extra. About10.5%
faster encoding for much more memory; explicit settings retained, no automatic
default. Plan282.983 MiB+1 MiB host/device320 MiB reserve-inclusive, work1 GiB.
Taylor28.389→18.446 seconds, vector phases5.796→10.866 seconds; coefficient calls
504823/465291→99174/91375 reads/writes. Separate profiled warm HPC NFS samples,
no isolated/full-size speedup claim. [Prepared s14 admission](../experiments/streaming-client-s14/report.md)
awaits storage/deadline agreement; no s14 job submitted. Full s16–18 streaming unrun.


### STREAM-017 concrete s14 admission, no new reference encoding

94094 gives modest10.5% GPU speed gain at64 MiB tiles for much higher measured
RSS/device memory; keep both explicit settings. Prepare the larger complete test
using retained verified laptop s14 online.bin and word-packed.bin, published cache
hashes and source9ac6ae8. Same canonical output seed71 is reconstructed in a bounded
64 KiB packed-input generator, not a resident database or new reference encoding.
Current HPC measurements remain distinct from that laptop provenance/old resident
result. Independent bit/Go fixture tests validate seed/packing/flush/padding and
full retained-output adapter; historical native full output shares arithmetic.

[Exact scripts/resource review](../experiments/streaming-client-s14/report.md):
CPU first, GPU only after terminal evidence review, each separate retained namespace.
Proposed per-job new-cache ceiling8 GiB (from2), CLI20-minute cutoff (from10),
controller30 minutes (from20), Slurm40 minutes (from30). Same4cores16 GiB requested/
12 GiB RSS/8 GiB Go soft cap/4 GiB scratch,0 GPUs CPU/1 H200 with512 MiB-owned cap GPU.
No submission before explicit budget agreement. Work4 GiB/two2 GiB files; copied
code/input/output/oracle totals6.148 GiB before binaries/profile, below8 GiB guard.
CPU+GPU staged total retained actual about12.3 GiB; old caches never deleted.

Explicit64 MiB tile/4096 edge/prefix11/full10 fused,512 MiB host cap; public dry-run
host293 MiB+1 byte plus1 MiB reserve, device320 MiB including64 MiB reserve. Actual
RSS/ownership/runtime unknown. CPU encoding projected8–15 minutes/controller10–20;
GPU encoding2–8/controller3–10 minutes after start excluding queue; larger matrix/
field and new seed prevent simple scaling. No preprocessing/expensive oracle rerun.
Full proof checks reuse old packed word; new source/input/commit/profile/guards and
ordinary recovery must pass. Shared hashes stream multi-GiB files rather than
allocating workfile-sized buffers in the controller/analyzer. Profile fixture is
current input/code verification work, not historical encoding memory/time.
Full s16–18 streaming/remote adapters/numerical restart remain unvalidated.


s14 CPU/GPU streaming scripts are frozen and tested at **bca26aa0**,1145 source
inputs and both retained laptop code/oracle seals verified. [Reviewable budget](../experiments/streaming-client-s14/report.md#proposed-admitted-resources-cpu-first-gpu-after-evidence-review)
requests8 GiB new retention,20-minute CLI/ 30-minute controller/40-minute Slurm
per job;4cores16 GiB/12 GiB RSS/4 GiB scratch and optional1H200/512 MiB unchanged.
**No s14 job submitted; resource agreement pending.** Full s16–18 streaming unrun.


### STREAM-018 disk-first exploration without arithmetic recomputation

User requests disk reduction before scaling, without repeated arithmetic. Audit
prefix/full transforms and canonical ordering together: two field files and two
8-byte tag streams are different peaks. Tight field packing or one-file FFT alone
cannot remove the current final-record peak. No production changes or jobs.
[Exact study, proofs and capacity model](../experiments/streaming-workspace-study/report.md).

Prototype shared storage-only routes: (1) square in-place tile swaps plus 2:1
prefix square-halves/row-cycle transpose, keeping original arithmetic callbacks;
(2) fuse native tags with bucket routing, read coefficient chunks backwards and
truncate consumed suffix, append compact bucket chunks, relocate one tail chunk
when reclaiming a consumed slot; (3) byte field packing and omitted bucket-prefix
bits, then consider denser bits. Original full-tag chunk digests, exact coverage,
range/padding/duplicate and final output checks retained. No P/message/G transforms
are rerun; first route keeps three prefix and two full transforms. GPU/CPU kernels
and verified source cache formats remain unchanged. A future storage interface
must distinguish compute width from disk packing, not fork arithmetic by s/backend.

Native pipeline work projects 64/256/1024→32/128/512 GiB at s16/17/18. Byte field/
suffix packing projects 20/80/384 GiB; dense 18/78/336 GiB. Full cache/input/output/
20%-spare phase-lifetime model gives dense 46.96/273.74/1131.46 GiB, output allocated
from space released by consumed records. These are models, not implementation
support or physical filesystem guarantees. Existing cache/input/profile data kept;
only newly owned private intermediate data would be consumed. No numerical restart
checkpoint promised; current API already rejects unfinished arithmetic recovery.

Trade-offs before adoption: prefix rectangular transpose adds 96/768/3072 GiB
aggregate read+write with native slots; compacting bucket log can move each chunk
once; packing/hash/index operations cost CPU. At s18 byte suffix layout with 32768
records/chunk needs 768 MiB queues+ 128 MiB compact index+ 64 MiB values, not current
measured RSS or within old 512 MiB principal cap. Future admission must inventory
that phase within the 4 GiB client buffer target and measured whole-process memory.
Keep faster validated path when it fits; any slower disk-saving mode remains
explicit. Full runtime/device/cgroup/filesystem costs are unknown.

Alternative public P-prefix-transform preprocessing removes one client FFT and
lets L operand+L scratch share one N-value file, avoiding rectangle-shuffle I/O.
But native s18 code cache grows from 572.7 to about768 GiB (195 GiB more public
traffic/cache), plus offline preparation/format verification; not a free disk win,
not implemented or approved. Direct random output/in-place generic permutation
can reduce records but risk enormous random I/O; not the first prototype.

Twelve small file transpose/inverse cases, twelve symbolic canonical cases,
32/34/36-bit packing checks and corruption rejection are bounded storage proofs;
no full FFT/PIR/GPU validation. Next integrate the first two storage changes
modularly on genuine small CPU/GPU cases only after the user reviews the disk/I/O
trade. Defer old s14 scaling/budget request; do not submit any larger job. Full
s16–18 streaming and runtime remain unvalidated.

### STREAM-019 implementation sequence after the disk audit

User approved proceeding with the disk-reduction prototype, not a larger resource
allocation. Keep the existing faster streaming path as default.

1. Add a shared, byte-preserving in-place transpose for square and 2:1 prefix
   matrices, including bounded row-cycle flags and region/sibling checks. Reuse
   the existing Taylor/vector/product callbacks for both CPU and CUDA.
2. Add consuming bucket output: tag each coefficient once, truncate its consumed
   private suffix, hash and append fixed chunks, reclaim consumed slots by moving
   at most one live tail chunk. Keep exact coverage/range/parity/source/sink checks.
3. Connect both changes as one explicit disk-saving mode, preserving defaults.
   Admit tile/queue/index/value/hash memory and conservatively retain output staging
   in capacity plans until measured lifecycle evidence supports removing it.
4. Validate genuine small CPU/CUDA encodings and square/rectangular transforms,
   including 32/64-bit slots, independent output oracles, malformed data and sibling
   preservation. Compare identical workloads with the existing path; retain profiles,
   useful phase/progress logs, logical I/O and peak file extents. Hand off long jobs.
5. Measure a representative size within the existing budget before scaling. Report
   extra reads/writes, total latency, host/device memory and filesystem allocation.
   Update the primary scaling reference; no s16–18 support inferred from small cases.
6. Then implement/measure byte-aligned temporary-field and bucket-suffix packing
   separately; consider dense packing only when its incremental disk saving merits
   its CPU cost. Keep arithmetic width separate from storage width and unchanged
   verified source formats. Remote adapters and the secret permutation remain deferred.

Expected working payload remains 32/128/512 GiB before packing at s16/17/18; these
are projections. Rectangular transposes add up to 3 TiB aggregate I/O at s18; chunk
relocation, hashes and indexing add work. Unknown full-size runtime is not free.
No slower mode becomes an automatic fallback. s14 scaling and its pending budget
remain deferred while this work proceeds.

Implementation source `2574b7ae` was submitted as **94467** within the unchanged
one-H200 streaming validation budget. [Receipt/report](../experiments/streaming-disk-reuse/report.md).
No results inspected; await completion notice before dependent work or scaling.

**94467 verified:** all eight genuine complete samples and 32 transform samples,
unit/ordinary/CLI/managed recovery checks passed; 108 payload hashes and binary
hash rechecked. Tiny s6 CPU 1.043→2.222 seconds / GPU 1.201→2.152 seconds while
logical working peak halves to 32 KiB. No full-size runtime claim. See
[verified evidence](../experiments/streaming-disk-reuse/report.md#verified-result-94467).
Next execute step 5 using retained s10 independent-oracle data, paired reverse
ordering and larger s16/s18-field 1024K/2048K-element transforms under the same
budget ([runner/resources](../experiments/streaming-disk-scale/report.md)). One
whole-square coalescing change removes redundant file calls at unchanged byte
traffic/RAM/arithmetic; focused checks accompany that source. Packing remains
subsequent; defaults and original caches stay intact.

Representative step 5 submitted as **94476**, source `3546d828`, unchanged budget.
[Receipt/results destinations](../experiments/streaming-disk-scale/report.md).
Completion notifier registered outside Git; no scheduler or results inspection.

**94476 verified:** eight complete s10 CPU/CUDA encodings and recoveries, 32 larger
transform samples and 124 payload hashes passed. Native reuse work 16→8 MiB;
mean encoding CPU1.437→5.301 seconds / GPU0.500→4.708 seconds, primarily output
ordering. No full-size penalty extrapolation. [Measured report](../experiments/streaming-disk-scale/report.md#verified-result-94476).
Proceed to step 6 as separate substeps: byte suffix records first, at identical
chunk counts and native field slots, then byte field storage (needed to reduce
s17/18 total peak), then dense packing only if useful. Keep full-tag hashes before
prefix omission, strict padding and coverage checks, explicit CLI selection and
native defaults. [Byte-record prototype/resources](../experiments/streaming-byte-records/report.md)
remains pending validation, unchanged experiment budget. Chunk-call/reclamation
optimization may still be necessary regardless of packing; do not describe byte
reduction as runtime improvement without measurement.

Byte-record substep submitted as **94477**, pinned source `85ef650a`, unchanged
existing budget. [Receipt/results destinations](../experiments/streaming-byte-records/report.md).
No results inspected; await completion notice before dependent implementation.

**94477 verified:** 104 payload hashes, eight s10 CLI encodings/recoveries, eight
genuine small native/byte CPU/CUDA samples and codec/coverage/ordinary tests pass.
Byte records halved s10 work 8→4 MiB; mean CPU 5.385→5.473 seconds / GPU 4.366→4.284
seconds, no demonstrated runtime gain. [Measured report](../experiments/streaming-byte-records/report.md#verified-result-94477).
Step 6 now proceeds to optional byte field storage through a shared native-byte
file view, preserving callback arithmetic and immutable artifact formats. Admit
one extra conversion tile and report successful serialized I/O. Correct physical
prefix offsets/alias checks, padding/range validation, unaligned native spectrum,
32/64-bit scalar references and ordinary recovery are required.
[Prototype and unchanged validation resources](../experiments/streaming-byte-fields/report.md).
Joint byte mode projects20/80/384 GiB at s16/17/18; full-size support/runtime/physical
allocation remain unmeasured. Dense packing stays later, conditional on benefit;
metadata/chunk-call overhead may still dominate regardless of packing.

Byte-field substep submitted as **94478**, pinned source `7cd4cfcf`, unchanged
existing validation budget. [Receipt/results destinations](../experiments/streaming-byte-fields/report.md).
No results inspected; await completion notice before dependent work or dense-mode decisions.

**94478 verified:** 136 retained payload hashes, eight s10 CLI encodings/recoveries,
eight genuine small CPU/CUDA samples, sixteen wide s18-field transform samples,
scalar products/FFTs and region/ordinary checks passed. Byte fields reduce work
4→3 MiB but mean CPU 5.408→6.265 seconds / GPU 4.366→5.305 seconds and require 4 MiB
extra principal host scratch for a4 MiB tile. [Evidence](../experiments/streaming-byte-fields/report.md#verified-result-94478).

Before the conditional dense-bit substep, address the measured output chunk-call
bottleneck with existing explicit settings: s10 queues 1→8 MiB and output chunks
2048→256, same byte representation/arithmetic and planned3 MiB work. The FFT still
dominates the admitted host phase; retained heap/RSS may grow. Compare paired
CPU/CUDA CLI latency, phases, calls/I/O, profiles and recovery under the unchanged
budget ([runner/resources](../experiments/streaming-output-chunks/report.md)).
No kernel changes or redundant wide arithmetic suite; every new encoding checks
the independent oracle. Keep native standard default. Larger complete runs and
dense coding remain separate, capacity/runtime/approval-dependent decisions.

Configuration-only chunk comparison submitted as **94479**, source `6754908c`,
unchanged existing validation budget. [Receipt/results destinations](../experiments/streaming-output-chunks/report.md).
No results inspected; await completion notice before dependent decisions.

**94479 verified:** 60 payload hashes, eight s10 complete CPU/CUDA encodings and
ordinary recoveries pass. Larger chunks reduce output calls 8560→1398; mean
encoding CPU 6.273→2.809 seconds / GPU 5.344→1.827 seconds at unchanged 3 MiB work.
Queues1→8 MiB, same28.237 MiB principal maximum, actual sampled heap/context
remain separate. [Evidence](../experiments/streaming-output-chunks/report.md#verified-result-94479).
Proceed to larger complete s13 validation within the existing2 GiB data budget:
reuse 94092 input/historical resident-C++ oracle/profile, no new reference. Compare
explicit conservative/batched TagBytes/BucketBytes together, native fields (no
byte-width saving at s13), byte records/reuse, four total CPU/CUDA fresh runs plus
ordinary recovery. Preflight host 26.133→59.695 MiB, work 256 MiB; source path/hash
and64 MiB cap checks before submission. [Plan/resources](../experiments/streaming-disk-s13/report.md).
No kernel changes/redundant wide suite; dataset scaling and preset costs, not
single-knob or unprofiled performance attribution. s14 larger resource request
stays deferred, dense bits conditional on benefit and runtime evidence.

Larger complete s13 disk-saving validation submitted as **94480**, source
`675578b6`, unchanged existing budget. [Receipt/results destinations](../experiments/streaming-disk-s13/report.md).
No results inspected; await completion notice before dependent implementation/scaling.

**94480 verified:** 31 payload hashes and four complete s13 encodings/recoveries
pass. Batched CPU 156.073 seconds / GPU 55.299 seconds, sampled RSS85.609/205.457 MiB,
owned GPU 16.257 MiB, work 256 MiB vs standard1 GiB. Same-job conservative preset
189.572/90.129 seconds; batching host plan 26.133→59.695 MiB. Historical native
reference shares arithmetic, not rerun. [Measured report](../experiments/streaming-disk-s13/report.md#verified-result-94480).
Proceed GPU-only s14 under existing new-cache/deadline limits using read-only
original code (1.19 GiB not newly allocated), seeded packed input 85.076 MiB and
copied 448 MiB historical oracle, reuse/byte records with 4096 buckets. Preflight
work 1 GiB, host 311.563 MiB +managed 1 MiB, device320 MiB; all newly owned files about
1.55 GiB guarded by 2 GiB limit. Shared experiment harness records borrowed source
path/hash and fixture tests unchanged bytes/no code copy. Native fields need no
byte-width conversion at s14. [Exact runner/resources](../experiments/streaming-disk-s14-gpu/report.md).
No CPU/old standard s14 submission: longer CPU deadline and larger standard-layout
request remain unapproved. No preprocessing/reference encoding repeated. Keep
native default; dense/larger full-size work remain evidence/admission decisions.

GPU-only s14 disk-saving trial submitted as **94483**, source `d39557c8`, unchanged
existing validation limits and borrowed original preprocessing.
[Receipt/results destinations](../experiments/streaming-disk-s14-gpu/report.md).
No results inspected; CPU/older standard s14 budget increases remain unapproved.

**94483 verified:**all 9 newly owned payload hashes and borrowed code hash, copied/
borrowed fixture regressions, full s14 GPU canonical output and ordinary recovery
pass. Encoding278.886 seconds (coefficients184.954/output 93.931), sampled host
RSS780.992 MiB, owned GPU 256.444 MiB, work 1 GiB vs standard4 GiB. [Evidence](../experiments/streaming-disk-s14-gpu/report.md#verified-result-94483).
Next use existing b12/64-KiB→b10/256-KiB bucket parameters: queue total256 MiB and
record slots 4 bytes stay fixed, chunks 32768→8192, work 1 GiB. Header host 311.563→
311.094 MiB, same320 MiB device plan. Reuse94483 prepared input/oracle/profile;
source profile is retained-output/input-preparation, not reference encoding.
[Exact config/unchanged resources](../experiments/streaming-s14-buckets/report.md).
No kernel changes/redundant suite; no CPU longer cutoff or larger-data approval
inferred. Update primary reference after measured evidence, then consider larger
database admission or remaining runtime/dense work from measurements.

Fixed-queue-RAM s14 bucket preset submitted as **94484**, source `7e5a6432`,
unchanged existing validation limits; prepared input/oracle/profile reused.
[Receipt/results destinations](../experiments/streaming-s14-buckets/report.md).
No results inspected; CPU/older standard s14 budget increases remain unapproved.


### Fixed-RAM s14 batching verified; next complete scale (STREAM-037)

[94484 passed](../experiments/streaming-s14-buckets/report.md#verified-result-94484):
full s14 GPU canonical output and ordinary recovery, all nine owned payload hashes,
original/reference hashes and 1184 pinned source-file hashes verified. Encoding
224.483 seconds versus previous 278.886 seconds; output ordering 39.724 versus
93.931 seconds, file calls 40428 versus 139756. Queue RAM stays 256 MiB, work plus
growing output 1 GiB, owned GPU memory 256.444 MiB. Sampled host RSS 781.785 MiB;
principal host buffers 311.094 MiB are separate. Single profiled warm HPC NFS runs,
no statistical/laptop/SSD or full-size claim. Defaults unchanged.

Stop the bucket sweep: fewer prefix bits would widen s14 records beyond four
bytes. Coefficient construction now dominates (184.759 seconds, 82.3% of encoding).
Prepare one complete s15 GPU run using existing kernels and retained laptop code/
output, then use its phase/profile/traffic evidence for runtime optimization.
[Exact next configuration, trade-offs and resource request](../experiments/streaming-disk-s15-gpu/report.md).
Projected work 5 GiB, principal host buffers 1083.688 MiB, device plan 320 MiB
including reserve. Larger queue buffers trade host RAM for fewer file calls;
transform fusion must decrease to fit the same 64 MiB tile at the larger shape.
Expected encoding 15–40 minutes is a rough projection, not a measured bound.
The new 12 GiB data cap, 2 GiB explicit host-buffer limit and 60/75/90-minute
CLI/controller/scheduler limits require admission; no submission yet. No duplicate
preprocessing/reference encoding. CPU s14 longer cutoff remains unapproved;
At the STREAM-037 checkpoint, CPU through s13 and GPU through s14 were validated;
GPU through s15 has since passed 94536 (see STREAM-039 below).
Dense packing remains conditional, standard remains default, full s16–18 unrun.


### Approved runtime optimization sequence (STREAM-038)

The user approved the [s15 GPU profile and its exact resource plan](../experiments/streaming-disk-s15-gpu/report.md)
on 2026-12-09: one H200, four CPU cores, 16 GiB requested RAM / 12 GiB RSS guard,
2 GiB library host-buffer cap, 512 MiB owned GPU cap, 12 GiB new retained data,
4 GiB scratch, 60/75/90-minute CLI/controller/scheduler deadlines. This approval
covers the prepared profile; it does not authorize full s18 encoding or arbitrary
budget increases. Keep existing CPU/optional GPU backends and explicit modes.

1. Run the complete s15 GPU encoding, retaining profiles, setup/integrity costs,
   phase/work counters, logical I/O/calls, host/device ledgers and canonical
   output/recovery checks. Yield after submission; inspect only after completion.
2. Use that evidence to rank coefficient costs. Before larger full databases,
   measure representative s18-width CPU and GPU operations with bounded arrays:
   Taylor windows/fused blocks, vector rearrangement/transform, transpose and
   file traffic where relevant. Reuse earlier wide references and launch checks;
   add no redundant full suite. Record exact shapes/resources before submission,
   remaining within admitted small-validation limits or requesting any increase.
3. Optimize the dominant coefficient operations: fewer intermediate file passes,
   fewer copies/rearrangements and unnecessary CPU/device round trips. Evaluate
   bounded overlap only where measurements justify extra buffers. Keep each
   candidate small, shared by backend where applicable, readable and documented.
4. Check changed arithmetic/storage boundaries, then compare complete operations
   and a representative end-to-end case against the retained baseline at matched
   parameters. Include setup, verification, transfers and I/O; no kernel-only
   speedup claims. Save completed evidence before later phases.
5. Update the primary scaling reference and CPU/GPU s15–18 projections before
   choosing the next full size. Target around one day GPU-assisted s18 and a few
   days CPU-only as optimization goals, not estimates or acceptance already met.
   Do not launch a projected multi-day full encoding merely because RAM fits.

For every material memory/time trade-off disclose host/device savings or growth,
extra computation/transfers/I/O, disk and complete latency (measured/projected/
unknown). Retain the fastest validated fitting default. Slower disk/memory-saving
modes remain explicit; do not silently trade runtime for capacity or preprocessed
artifact size/downloads. Remote adapters and secret permutation remain deferred.


Approved s15 profiling submitted as **94536**, pinned source `b22471b7`.
[Receipt/results/log destinations](../experiments/streaming-disk-s15-gpu/report.md).
Completion notifier registered outside Git. No monitoring or results inspected;
wait for terminal notice before dependent measurements/optimization decisions.


### Verified s15; bounded coefficient diagnosis (STREAM-039)

[94536 passed](../experiments/streaming-disk-s15-gpu/report.md#verified-result-94536):
1040.193 seconds encoding, 865.929 seconds coefficients, 174.264 seconds output;
sampled host RSS 1592.770 MiB, owned GPU buffers 256.819 MiB, work 5 GiB. All saved
source/payload/commit/recovery checks pass; CPU s15 and full streaming s16–18 unrun.
Taylor phase is 571.722 seconds, including CPU fused blocks, GPU windows and I/O.
Do not treat unresolved native CPU samples or overlapping phases as wall-time shares.

Proceed with the approved [bounded coefficient diagnostic](../experiments/streaming-coefficient-profile/report.md):
2^22-point s15/native and s18/native-or-five-byte fields, in-place FFTs, CPU and
explicit hybrid. Reuse shared executor/oracle, add test-only callback timing and
error/argument/count regression. Measure complete transforms and synchronous
callback costs/transfers, keeping file/layout costs visible. No production kernel,
ABI or default change. Existing one-H200/4-core/16-GiB-host/512-MiB-device/
2-GiB-cache/10-minute-worker validation subset; raw retention at most 640 MiB.
New field packing costs one extra 8 MiB host conversion tile (32→40 MiB file
buffers) and unknown latency in exchange for 37.5% smaller temporary field slots.
This is not full s18 geometry or a full-database ETA. Use results to select a
small coefficient optimization before another full database scale.


Bounded coefficient diagnostic submitted as **94581**, pinned source `a0c0e213`.
[Receipt/results/log destinations](../experiments/streaming-coefficient-profile/report.md).
Existing one-H200/4-core/16-GiB-host/2-GiB-cache/30-minute scheduler subset unchanged.
Completion notifier registered outside Git; no monitoring/results inspected.


### Coefficient diagnosis verified; shared five-byte conversion (STREAM-040)

[94581 passed](../experiments/streaming-coefficient-profile/report.md#verified-result-94581):
all 1194 pinned source hashes, 24 payload hashes, 12 complete bounded transforms,
CPU/hybrid oracles and inverse checks, callback/transfer identities and guards
passed. Sampled RSS 375.805 MiB, owned GPU 8.410/19.069 MiB. Means pool one forward
and inverse on 2^22 values, not repeated latency trials or complete global domains.

| Case | CPU transform | Hybrid transform | Hybrid CPU fused blocks | Serialized I/O per direction |
|---|---|---|---|---|
| s15 native |2.846 seconds |0.948 seconds |0.406 seconds |402636800 bytes |
| s18 native |4.117 seconds |1.853 seconds |0.214 seconds |1744732160 bytes |
| s18 five-byte fields |5.562 seconds |3.509 seconds |0.231 seconds |1090457600 bytes |

Packed fields save 37.5% serialized file volume but add 35% CPU /89% hybrid time
in these samples; field encode/decode is visible in the profile. CPU fused blocks
are only about 11.6% of this s18 native hybrid sample, so defer GPU fused-block
implementation until higher-impact shared costs are addressed. This does not
establish full s18 bottleneck shares or runtime.

[Next paired codec experiment](../experiments/streaming-field-codec/report.md)
replaces the five per-byte iterations with little-endian four-byte operations
plus the fifth byte. Preserve field range/padding checks, full-tile validation
before backing writes, serialized representation, memory/I/O/callback work and
native defaults. Shared CPU/optional GPU view; no new API/mode/ABI/dependency.
Other widths stay unchanged. Speedup unmeasured; candidate must pass scalar
format/corruption and ordinary-build checks plus matched old/current CPU/hybrid
transforms. One allocation, existing 2 GiB cache and 30-minute scheduler subset;
raw retention at most 1280 MiB plus binaries, no full database or budget increase.
Full s15 remains the measured GPU encoding checkpoint; CPU s15/full s16–18 unrun.


Paired shared-field codec validation submitted as **94603**, source `549e5727`.
[Receipt/results/log destinations](../experiments/streaming-field-codec/report.md).
Existing small validation resources unchanged. Notifier launched outside sandbox
with registration/tools preflight; no agent monitoring or results inspected.
Candidate performance/correctness validation pending; full s18 remains unrun.


### Five-byte conversion validated; direct field-word candidate (STREAM-041)

[94603 passed](../experiments/streaming-field-codec/report.md#verified-result-94603):
all 1199 candidate/1194 baseline source hashes, 48 raw payload hashes, 24 bounded
transforms, scalar/corruption/view/ordinary CPU checks and exact output/I/O/
callback/transfer/owned-device identities passed. Controller 198.953 seconds;
sampled RSS 375.832/378.344 MiB. Means pool one forward+inverse, fixed-order
profiled warm HPC NFS; shared native oracle, not statistical/full-size/SSD/laptop
or physical peak evidence.

| s18-width five-byte case | Baseline | Candidate | Observed time reduction |
|---|---|---|---|
| CPU transform |5.355 seconds |4.518 seconds |15.6% |
| Hybrid transform |3.271 seconds |2.424 seconds |25.9% |

Native controls varied at most about 2.4%; format, memory plan, serialized bytes,
file/callback work and GPU allocations/transfers are unchanged. Retain the checked
codec implementation. Next [typed private field transfers](../experiments/streaming-field-words/report.md)
avoid the allocated packed buffer/native-byte intermediary in fileWordStore using
existing staging. Both CPU/optional GPU paths remain shared, ordinary builds
CUDA-free, other readers/widths/native defaults untouched. Preserve full padding
validation before read-destination mutation, bounds/offset checks, invalid-write
backing preservation and counters. No unsafe/native-endian casts or new bulk
buffers/layout/API. Conservative host plans stay because generic transpose/byte
views still need scratch. New candidate correctness/performance pending paired
validation against verified549e5727, within the same small resource envelope.
Full s15 remains the measured GPU encoding checkpoint; CPU s15/full s16–18 unrun.


Direct field-word paired validation submitted as **94610**, source `5f9edf46`.
[Receipt/results/log destinations](../experiments/streaming-field-words/report.md).
Existing small validation resources unchanged. Host notifier registered outside
sandbox with tools/receipt preflight; no agent monitoring or results inspected.
Candidate validation pending; full streaming s16–18 remain unrun.


### Typed field transfers verified; GPU Taylor return candidate (STREAM-042)

[94610 passed](../experiments/streaming-field-words/report.md#verified-result-94610):
1206 candidate/1199 baseline source hashes,48 payload hashes,24 bounded transforms,
typed field/counter/padding/backing preservation and ordinary CPU checks, profiles
and exact output/I/O/callback/transfer/owned-device identities passed. Controller
182.778 seconds; sampled RSS401.699/399.918 MiB, unchanged conservative host plans.

| s18-width packed transform | Baseline | Candidate | Observed time reduction |
|---|---|---|---|
| CPU |4.429 seconds |3.781 seconds |14.6% |
| Hybrid |2.333 seconds |1.644 seconds |29.5% |

Native controls varied at most~2.2%; means pool one forward/inverse in fixed order,
profiled warm HPC NFS. Retain checked direct field-word transfer. No compounding
cross-job percentages, statistical/full-size/laptop/SSD/physical-peak claim.

Next [GPU Taylor target-only return](../experiments/streaming-taylor-return/report.md)
downloads only changed Count targets, retaining read-only source windows already
on host. No upload/kernel/buffer/file/layout/ABI change. Ordinary vector downloads
keep exact-loaded-extent checks. Counter adapters/callers distinguish H2D/D2H and
record Taylor return savings; missing fields preserve historical zero-savings model.
Compare separate old/new source-built plugins and identical CPU/hybrid workloads,
plus focused target/suffix validation at both widths and full-domain metadata with
coordinates above2^32, inside the existing small validation budget. New performance
and device correctness pending. After this bounded gate, prepare full s15 GPU
integration comparison from retained inputs under reviewed full-s15 limits, with
explicit disk/deadline headroom; do not continue a long sequence of micro-tuning.
Full CPU s15/full streaming s16–18 remain unvalidated; full s18 runtime unknown.


GPU Taylor target-return paired validation submitted as **94618**, source `c3d1f6ad`.
[Receipt/results/log destinations](../experiments/streaming-taylor-return/report.md).
Existing small test resources unchanged; distinct old/new plugins and target/
suffix/transfer checks. Host notifier registered outside sandbox; no monitoring
or results inspected. Candidate device/performance validation remains pending.


### GPU Taylor return verified; full s15 integration gate (STREAM-043)

[94618 passed](../experiments/streaming-taylor-return/report.md#verified-result-94618):
1211/1206 source hashes, both compiled plugin seals,48 payload hashes,24 bounded
transforms, target/suffix/error/high-coordinate and ordinary CPU checks, exact
output/file/upload/callback/device identity and D2H delta passed. Controller199.931s.

| s18-width hybrid transform | Baseline | Target-only return | Observed time reduction |
|---|---|---|---|
| Native fields |1.834 seconds |1.576 seconds |14.1% |
| Five-byte fields |1.663 seconds |1.531 seconds |8.0% |

Upload1878458368 bytes unchanged; D2H1878458368→218054656 bytes (88.4% lower,
44.2% lower combined API payload). Owned GPU buffers/file work unchanged. Sampled
RSS376.637→460.305 MiB, cause not isolated; do not infer physical peak or no host
cost. Means pool one forward/inverse, fixed-order profiled warm HPC NFS, shared
native oracle, not statistical/full-size/laptop/SSD results. Retain checked return
path and move from components to complete encoding.

[Full s15 GPU integration pair](../experiments/streaming-s15-integration/report.md)
uses sealed94536 input/oracle/profile and original code borrowed, no preprocessing,
reference encoding or input generation. Same current CLI/parameters with separate
source-built old/new CUDA plugins, two complete encodings and ordinary recovery.
Project9.129 GiB peak new payload plus binaries under12 GiB cap,35–45 minutes total
(not a bound) under60/75/90-minute CLI/controller/scheduler limits. Hardware/memory
limits stay reviewed one H200/4cores/16GiB requested RAM/12GiB RSS/2GiB library/
512MiB owned GPU/4GiB scratch. Sealed plugins/current-source dry plan before work;
capacity-only older-header reference and offline routing/budget checks passed.
Full integration performance/correctness pending. Update primary table after
terminal evidence; no component-percentage multiplication or full s18 ETA yet.


Full s15 GPU integration pair submitted as **94621**, source `e0781f2f`.
[Receipt/results/log destinations](../experiments/streaming-s15-integration/report.md).
Reviewed full-s15 one-H200/4-core/16-GiB-host/12-GiB-cache/90-minute scheduler
limits unchanged; two complete encodings plus ordinary recovery. Host notifier
registered outside sandbox. No monitoring/results inspected; existing measured
At submission the s15 row retained94536; verified94621 now supersedes it (STREAM-044 below).


### Complete s15 GPU integration verified; CPU scaling measurement next (STREAM-044)

[94621 passed](../experiments/streaming-s15-integration/report.md#verified-result-94621),
source `e0781f2f`, HPC gnode01/four CPU cores/one H200/16 GiB requested host RAM.
The same current Go/C++ CLI with separately built baseline/target CUDA plugins
encoded the complete database in1000.832→933.521 seconds (**6.73% faster**).
Coefficients 829.229→761.836 seconds; Taylor 558.752→501.298 seconds;
output 171.603→171.684 seconds. Fresh CLI 1008.749→941.122 seconds;
ordinary-build recovery 15.089→14.983 seconds. Sampled host RSS 1610.168→1599.695 MiB;
owned GPU memory 256.819 MiB and observed 5 GiB work plus growing output unchanged.
The bounded RSS rise did not repeat. Both complete 1.875 GiB outputs, source/commit
bindings, 1216 current source hashes, plugin seals, 16 payloads and retained
input/oracle/profile/code checks passed; no guard fired. Controller 34 min 51 s.
Retain profiles and caches. One profiled fixed-order warm HPC NFS pair, historical
native oracle shares arithmetic; not a statistical/unprofiled/laptop/SSD result.
Do not compound bounded kernel percentages into full encoding speedup.

The main streaming table and README now show 94621 rather than a pending result.
Earlier submission notes above describe their historical state and are superseded
by this verified result. Full CPU s15/full streaming s16–18 remain unrun.

Next [complete CPU-only s15 measurement](../experiments/streaming-s15-cpu/report.md)
is prepared with the same streaming schedule and sealed 94536 fixture, original
code borrowed. No CUDA allocation/build, preprocessing, reference encoding or
input generation. Proposed 4 cores/16 GiB requested host RAM/12 GiB RSS guard/
2 GiB library buffers/12 GiB new retained data/4 GiB scratch; projected new payload
7.254 GiB. Estimated 45–90 minutes, not a bound; CLI/controller/scheduler cutoffs
3/4/5 hours. Routing/budget/wrapper and retained-header capacity checks passed.
**Longer CPU deadlines require resource admission before submission.** Disk-heavy
jobs remain sequential. This fills the measured CPU gap before relying on CPU
runtime extrapolations for larger clients; no new numerical implementation.

Then prepare a full s16 GPU streaming run from retained verified HPC code/output,
keeping CPU/GPU backends shared and explicit. Work 20 GiB alone exceeds the current
12 GiB new-retained-data cap. An input 1.711 GiB plus oracle 8 GiB yields about 29.711 GiB
new payload peak; original 19.422 GiB code is borrowed, not free storage. Prepare
source-separated oracle provenance, generic seeded input writing and exact header
preflight before proposing an allocation with storage/deadline headroom. Preliminary
GPU runtime remains 1–3 hours, not a bound; owned device/host requirements must be
rechecked. No s16 job or increased budget is admitted by this plan.

No new full s18 runtime estimate is established by s15; current broad s16–18
ranges remain projections. Larger coefficient geometry, field widths and I/O must
be measured. Continue runtime optimization using those complete scaling profiles
rather than extending the component-only measurement chain.


CPU-only s15 measurement **94713 submitted** (STREAM-045), source `7ef6b210`,
after explicit approval on December 11, 2026. [Receipt and resource plan](../experiments/streaming-s15-cpu/report.md).
Limits: HPC four CPU cores, zero GPUs,16 GiB requested RAM/12 GiB RSS guard,
2 GiB library buffers,12 GiB new retained files/4 GiB scratch,3/4/5-hour
CLI/controller/scheduler cutoffs. Numerical results pending; source snapshot
and reviewed launch paths checked. Completion notifier registered outside Git.
No job monitoring or other-job inspection. Full streaming s16–18 remain unrun.


### Complete CPU s15 verified; GPU s16 prepared (STREAM-046)

[CPU94713 passed](../experiments/streaming-s15-cpu/report.md#verified-result-94713),
source `7ef6b210`: complete encoding3238.081 seconds (53 min 58 s),
fresh CLI3246.569 seconds, recovery16.735 seconds, controller56 min 1 s.
Sampled host RSS1480.527 MiB, zero GPUs, observed work plus growing output5 GiB.
All1221 source hashes, nine payloads, retained code/input/oracle/profile and full
canonical output/commit/recovery checks passed; no guard fired. Row/column work
accounts for2162.664 seconds of3050.948-second coefficients. GPU94621 encoded in
933.521 seconds with the same layout/output; observed3.47-fold time ratio across
single profiled warm HPC NFS jobs, not a statistical/isolated hardware speedup.
Retain both CPU and optional GPU paths. Update the primary table rather than
leaving the CPU submission pending. Earlier pending notes are superseded here.

Next [full GPU s16 streaming runner and resource plan](../experiments/streaming-s16-gpu/report.md)
is concrete and preflighted. Borrow verified HPC preprocessing, copy separately
sealed historical native oracle, generate only the packed seed71 input in bounded
buffers; no preprocessing or reference encoding rerun. Generic fixture bounds
cover the scaling study without claiming unrun sizes. Oracle copy checks its own
producer manifest/file SHA and emits bounded byte progress. This avoids assigning
code provenance to the later producer's symlink; shared numerical code is unchanged.
Focused Go degree16/20 packing/bounds/HPC-historical provenance checks passed;
Python copy/bad-manifest/bad-source/no-overwrite/budget tests passed.

Propose one H200/four CPU cores/16 GiB requested RAM/12 GiB RSS guard/2 GiB library
buffers/512 MiB owned device cap (64 MiB reserve),48 GiB new retained data/4 GiB
scratch. Header-only retained planner checks20 GiB work,1097.688 MiB host including
managed reserve,320 MiB device including reserve. Projected29.711 GiB new payload
includes input1.711 GiB and benchmark oracle8 GiB; final8 GiB output overlaps work.
Original19.422 GiB code remains real existing storage. No useful cache is removed.
CLI/controller/scheduler cutoffs4/5/6 hours, rough1–3-hour encoding estimate, not a
bound. **New disk/deadline limits require admission before submission.** In that
allocation repeat full input/source SHA, current-source builds/planning, focused
fixture checks, then full output identity/recovery; save profiles/progress/partial
results. No separate calibration job needed. Keep disk-heavy jobs sequential.
Full streaming s16–18 and laptop/SSD/physical-memory behavior remain unvalidated;
current larger runtime ranges remain projections, not revised full s18 ETA.


GPU s16 streaming job **94747 submitted** (STREAM-047), pinned source `ab3968b5`,
after explicit user approval of the reviewed storage/time limits on December 11,
2026. [Receipt, runner, resource plan and reproduction](../experiments/streaming-s16-gpu/report.md).
HPC one H200/four CPU cores/16 GiB requested RAM/12 GiB RSS guard,2 GiB library
host buffers,512 MiB owned device cap including64 MiB reserve,48 GiB new retained
files/4 GiB scratch,4/5/6-hour CLI/controller/scheduler cutoffs. Rough encoding
1–3 hours, not a bound. Repeated header capacity/budget/provenance checks passed;
1226 pinned source inputs and exact launch/helper paths checked before submission.
Host notifier registered outside Git; no monitoring/results or other-job inspection.
Full numerical s16 encoding/recovery and streaming s17–18 remain unvalidated.


### s16 worker completed; independent checksum audit pending (STREAM-048)

[94747 worker passed](../experiments/streaming-s16-gpu/report.md#worker-result-94747-and-pending-independent-audit):
encoding4751.869 seconds, coefficient3994.684 seconds, Taylor2552.831 seconds,
output757.185 seconds. Sampled host RSS1379.590 MiB, owned GPU257.569 MiB,
observed work plus growing output20 GiB, final tight output8 GiB. Receipt/revision,
metadata/canonical hash/recovery consistency checks passed; no guard fired.
Independent complete saved-file readback exceeds40 GiB and is expected to exceed
30 seconds, so hand off a zero-GPU audit using the existing analyzer with actual
hash-byte progress. Resource subset: four CPU cores/16 GiB requested RAM,
4 GiB address-space cap,480-second worker plus15-second kill grace/600-second
scheduler cutoff, no large new data. No additional encoding/reference work.
Preserve raw results/profiles and avoid polling other jobs. Update primary table
from worker-passed/audit-pending to independently verified only after the notice.
Then reconcile larger projections and use the dominant Taylor phase (53.7% of
encoding) to choose the next optimization/integration step. s17 widens field slots;
keep native128-GiB versus packed80-GiB work and runtime trade-offs explicit before
requesting a full s17 budget. No new s17 run admitted by these projections.


Independent saved-evidence audit **94753 submitted**, pinned audit source
`b6472ab3`, using [the reviewed zero-GPU audit runner/receipt](../experiments/streaming-s16-gpu/report.md).
The numerical94747 job is not rerun. Completion notifier registered outside Git;
no post-submission audit state/log/result or other-job inspection. Wait for the
completion notice before reconciling full validation and choosing the next run.


### s16 independently verified; Taylor batch comparison next (STREAM-049)

[Audit94753 passed](../experiments/streaming-s16-gpu/report.md#verified-result-94747-audit-94753),
including1226 producing source hashes, compiled plugin,11 payload/source file
extents/full digests, canonical output/source binding/ordinary recovery. It reread
45.133 GiB in125.733 seconds with zero GPUs. Handler verified audit source/receipt/
analysis/small-evidence seals. Main table and README now record94747 as verified.
GPU model references reanchored to measured s16: s17~11 hours, s18~48 hours,
coarse ranges9–26 hours/1.5–5 days, not bounds. CPU projections remain based on s15.

[Next bounded Taylor batch experiment](../experiments/streaming-taylor-batches/report.md)
targets the measured53.7% phase share. File snapshots were capped at2^20 values
even with larger admitted tiles. Candidate packed-read scheduling reuses up to
2^24 already allocated values locally, limited to actual tile capacity. Coalesced
reads remain capped by their existing staging; multi-rank admission remains2^20.
No new buffers/format/arithmetic/backend split. Unknown whole-runtime/RSS behavior
is measured, not declared cost-free. Existing validated source remains baseline.

Compare baseline/candidate with a byte-identical injected benchmark-only fixture:
s16/native, s17/native and s17/five-byte temporary fields,2^22-point subdomains,
2^22-word tiles, eight fused levels, whole forward/inverse CPU/GPU transforms,
oracles, exact bytes/callback totals/ownership and nonincreasing call counts.
Shared CUDA plugin sealed; baseline pristine source and explicit injected fixture
sealed independently. Pure-Go admission/large-window/dataflow/coalesced/distributed
regressions passed, as did Python controller/resource/corruption checks.

Use existing one-H200/four-core/16-GiB-host/12-GiB-RSS/512-MiB-owned-device/
2-GiB-cache/4-GiB-scratch/20-minute-controller/30-minute-scheduler validation subset.
Retain912 MiB numerical files plus binaries/profiles, no expensive preprocessing
or complete database. After the measured gate keep/revert and move to complete
s16 integration under its reviewed limits; do not extend a component-only chain.
Full s17 admission still needs explicit native128 versus packed80 GiB storage/time
trade-off and source/output provenance plan. Full s17–18 streaming unrun.


Taylor batch comparison **94754 submitted**, pinned candidate `477a245b`,
baseline `b6472ab3`; [receipt/report](../experiments/streaming-taylor-batches/report.md).
1235 candidate/1229 pristine-baseline inputs and the exact injected benchmark
fixture were checked before submission. Existing small validation envelope
unchanged. Notifier registered outside Git; no monitoring/results or other-job
inspection. Wait for completion notice, then keep/revert using measured whole
transform time and exact output/work invariants; full s16 integration follows.


### Taylor batch gate verified; explicit full s16 comparison (STREAM-050)

[94754 passed correctness](../experiments/streaming-taylor-batches/report.md#verified-result-94754):
1235/1229 source seals, injected shared fixture and plugin,48 payloads/912 MiB,
all24 CPU/GPU transforms, allocation/serialized/transfer/callback-word invariants.
Window calls115→32 (72.2% fewer), file calls lower, bytes unchanged. Controller
187.432 seconds; sampled baseline/candidate RSS527.797/500.664 MiB. No guard fired.

| Case | CPU complete-transform mean | GPU-hybrid complete-transform mean |
|---|---|---|
| s16 native |3.013→4.497 seconds (49.3% slower) |0.972→0.897 seconds (7.7% faster) |
| s17 native |3.568→3.598 seconds (0.8% slower) |1.373→2.137 seconds (55.6% slower) |
| s17 packed |3.402→3.364 seconds (1.1% faster) |1.251→1.303 seconds (4.1% slower) |

Retain all timings: largest regressions coincide with unchanged transpose spikes,
not an isolated cause. Means pool one forward/inverse, fixed-order profiled warm
HPC NFS; no reliable general speedup. Taylor improves about10% for s16 GPU, is flat
for s17 native GPU and slower for s17 packed GPU. Do not select packed/large batches
for all backends or extrapolate these percentages into full s18 runtime.

Restore the validated min(tile,2^20) default. Public/API/CLI per-transform
`TaylorWords` explicitly tunes larger snapshots up to the admitted tile/2^24/
coalesced staging; zero omitted from JSON preserves existing recipes. Same shared
CPU/GPU implementation, unchanged planned allocation/data format. Public plan/
invalid-bound and ordinary CLI/shared scheduler tests passed.

Next [full s16 integration pair](../experiments/streaming-s16-batches/report.md)
compares explicit2^20 versus2^24 using the same current binary/plugin and sealed,
independently verified94747 input/oracle/profile. Original code borrowed; no input,
preprocessing or reference generation. Existing one-H200/four-core/16-GiB-host/
12-GiB-RSS/512-MiB-device/48-GiB-cache/4-GiB-scratch/4-hour-CLI/5-hour-controller/
6-hour-scheduler limits unchanged. Peak new payload37.711 GiB includes first8-GiB
output during second20-GiB work, shared8-GiB oracle and1.711-GiB input; extra1 GiB
allowance still fits48 GiB. Expect2.5–3.5 hours for the pair, not a bound. Save both
arms/profile/commit/recovery evidence and all phase/IO/memory clocks. This completes
the recorded integration gate; no new component sweep or full s17 admission.
The verified primary s16 row remains94747 until new complete evidence is reconciled.


Full s16 batch comparison **94755 submitted**, pinned source `0546df60`;
[receipt and exact resource/data-reuse plan](../experiments/streaming-s16-batches/report.md).
Both complete encodings explicitly select2^20/2^24 TaylorWords; validated default
retained. Existing one-H200/four-core/16-GiB-host/48-GiB-cache/6-hour-scheduler
envelope unchanged; expected pair2.5–3.5 hours, projected37.711 GiB new payload.
1239 source inputs and sealed reference/profile checked before submission. Host
notifier registered outside Git; no monitoring/results/other-job inspection.


### Full s16 batch pair completed; keep small default (STREAM-051)

[94755 worker passed both cases](../experiments/streaming-s16-batches/report.md#worker-result-94755-independent-audit-pending),
all commands zero/no guards, receipt/plan/output/recovery/data-byte metadata consistent.
Small2^20 encoded4710.514 seconds (1 h 18 min 31 s); large2^24 encoded5431.752 seconds
(1 h 30 min 32 s),15.3% slower. Sampled host RSS1377.012/1351.418 MiB, owned GPU
257.569 MiB each, work20 GiB each, tight output8 GiB each. Read/write calls fell
but bytes were identical. Unchanged rows/columns/transpose/output also slowed;
do not assign all regression to batching or discard those phases. Small default
retained; large TaylorWords remains explicit experimental tuning.

Independent producing-source/plugin/file/output/recovery audit must read54.845 GiB,
so hand off zero-GPU CPU validation within existing four-core/16-GiB-host/
4-GiB-address-space/8-minute-worker/10-minute-scheduler limits. Reuse shared audit
with receipt-derived job/case context and path regression; no numerical rerun or
large new cache. Do not mark the pair independently verified until completion.
After audit, advance full s17 readiness using small batches: code/oracle provenance,
loader payload bounds, backend metadata reserve, tile/fusion geometry and concrete
native128/packed80-GiB storage/time/deadline admission. Full s17 budget remains
unapproved, packed full runtime unknown. No further batch-size-only sweep.


CPU-only independent pair audit **94768 submitted**, pinned source `7d8e69bf`;
[receipt and results destinations](../experiments/streaming-s16-batches/report.md).
Zero GPUs/four cores/16 GiB requested RAM/4 GiB address-space cap/8-minute-worker/
10-minute-scheduler limits, unchanged CPU budget. No numerical rerun or large copy.
Notifier registered outside Git; no monitoring/results or other-job inspection.


### Full pair verified; concrete s17 readiness/admission (STREAM-052)

[Audit94768 passed](../experiments/streaming-s16-batches/report.md#verified-result-94755-audit-94768):
1239 producing source hashes, plugin/reference/payload/full-output/source-binding/
ordinary-recovery checks for both cases verified. It reread54.845 GiB in111.156
seconds, zero GPUs. Handler verified audit source/receipt/analysis/small-evidence
seals without repeating large I/O. Primary s16 row now records verified small-arm
encoding **1 h 18 min 31 s**, RSS **1377.012 MiB**, owned GPU **257.569 MiB**,
work **20 GiB**. Large arm remains15.3% slower in this fixed-order pair. Keep the
small default; no more batch-size-only experiments from these results.

[Full s17 GPU streaming presets and resource report](../experiments/streaming-s17-gpu/report.md)
are prepared, not submitted. Same shared CPU/GPU encoder; native baseline or
explicit optional five-byte temporary fields. Both consume retained verified HPC
code/oracle, generate only packed seed71 input in bounded buffers, and keep small
Taylor batches. Native work128 GiB /new payload169.672 GiB /proposed cap256 GiB;
packed work80 GiB /new payload121.672 GiB /proposed cap192 GiB. Packed complete
runtime remains unknown, with smaller private-file traffic but CPU conversion;
no automatic packing decision. Tight output34 GiB in both modes.

Header-only readiness caught two launch issues without an allocation: the old
8*N loader cap excluded P and was too small for142.441-GiB s17 code, and4096
transpose edge exceeded the64-MiB wide-slot tile budget. Shared harness now uses
exact P+spectrum payload, and the seed fixture derives canonical header payload;
2048 edge/prefix-full fusion7/6 fit wide slots. Explicit source seals come from
pinned stage/phase manifests rather than nonexistent flat cache entries. Source
hashing emits bounded byte progress. Positive/negative header plans and focused
ordinary Go/Python provenance/fixture/resource tests passed.

Both plans:1146.688 MiB principal host plus managed reserve,320 MiB device plan
including reserve, actual full memory unmeasured. Proposed one H200/four cores/
16 GiB requested RAM/12 GiB RSS guard/8 GiB Go soft cap/2 GiB library buffers/
32 MiB metadata reserve/512 MiB owned device cap with64 MiB reserve/4 GiB scratch,
36-hour CLI/40-hour controller/48-hour scheduler. Native encoding model~11 hours,
coarse9–26 hours, setup/recovery extra; no bound or laptop/consumer-GPU ETA.
Slurm test-only accepted the48-hour shape; no job/reservation created. **Increased
storage/deadlines require explicit admission before submission.** Current-source
builds, full source SHA, metadata setup and numerical s17 validation remain pending.


### Concrete streaming runtime goals and first implementation (STREAM-053)

The [current optimization plan](streaming-optimization.md) records baseline phase
shares, ordered work packages, correctness/performance gates, memory/time/storage
trade-offs and resource/deployment boundaries. Shared native file I/O now uses
bulk native-byte operations on little-endian hosts, retaining staging on reads
for error semantics, scalar big-endian fallback and unchanged five-byte validation.
No file pass, buffer, transfer, arithmetic or representation change.
[Bounded paired validation](../experiments/streaming-native-io/report.md) must measure
complete CPU/GPU transforms before claiming any gain or changing projections.
Full s17 resource choice remains pending; no full s18 encoding has run.


Bounded native-I/O comparison **94774 submitted**, source `e679884a`;
[receipt and results destinations](../experiments/streaming-native-io/report.md#submission-94774).
Existing one-H200/four-core/16-GiB-host/512-MiB-owned-device/2-GiB-retained/
4-GiB-scratch/30-minute-scheduler limits unchanged. Native32/64-bit and compact
CPU/hybrid controls, exact same arithmetic, files and transfers. No full s17/s18
run, job monitoring, result claim or changed runtime projection.


### Native-I/O quick-check failure corrected (STREAM-054)

[94774 partial evidence verified](../experiments/streaming-native-io/report.md#failed94774-preserved-partial-evidence-and-selector-correction):
12 baseline samples passed, candidate focused tests passed, candidate numerical
benchmark unrun. Broad quick-test regex accidentally selected the benchmark using
baseline fixture paths. Overall failure retained, no guards tripped, no speedup
or changed s18 projection. Exact selection, early overlap rejection and quick-test
environment isolation now covered by a focused regression; same-budget fresh
`io-02` retry prepared. No new numerical change or full s17/s18 admission.


Corrected bounded comparison **94775 submitted**, source`5066b015`, fresh`io-02`
namespace and [separate retry receipt](../experiments/streaming-native-io/submission-io-02.json).
1255 build inputs/selection guard checked. Same one-H200/four-core/16-GiB-host/
512-MiB-device/2-GiB-cache/30-minute-scheduler limits. Original94774 evidence
preserved; completion notifier registered outside Git, no monitoring or results.


### Native I/O verified; assess current-batch source reads (STREAM-055)

[94775 passed](../experiments/streaming-native-io/report.md#verified-result94775),
1255/1248 source maps,48 payloads912 MiB,24 directional samples, exact output/
inverse/callback/file/GPU/allocation checks, ordinary build and profiles verified.
Native bounded CPU mean improves5.1%/10.7% at s16/s18, hybrid11.5%/23.5%;
compact control CPU0.9% slower/hybrid0.4% faster. Retain native bulk I/O, no
full-size ETA/default mode change. Original94774 overall failure remains recorded.

Step2 compares [existing coalesced Taylor reads](../experiments/streaming-taylor-sources/report.md)
at current1M-word batches, s16/s18 widths and native/compact controls. Extra4/8 MiB
host staging explicitly admitted in the64-MiB fixture cap, same arithmetic/GPU
traffic/disk, optional setting only. One current binary, no old-source build or
new kernel. Existing small experiment envelope unchanged.


Current-batch source comparison **94776 submitted**, source`ee2df156`,
[receipt/results](../experiments/streaming-taylor-sources/report.md#submission94776).
1260 build inputs/selection preflight checked; existing bounded resources unchanged.
Host notifier registered outside Git, no monitoring or results.


### Source reads verified; compose boundary rows/product (STREAM-056)

[94776 verified](../experiments/streaming-taylor-sources/report.md#verified-result94776):
1260 source inputs,48 payloads912 MiB,all24 direction/backend/oracle/inverse,
GPU/file/callback/staging/guard checks and profiles passed. CPU s16/native0.8%
slower,s18/native1.8% faster,s18/byte3.9% faster; hybrid0.5% faster,2.0% slower,
9.9% faster,respectively. Read bytes41–55% lower do not establish a general
complete win. Keep coalescing optional,packed default and s18 ETA unchanged.

[Next internal prototype](../experiments/streaming-rows-product/report.md) composes
forward-final rows/product/inverse-first rows in one visit. Exact saving2*N*stored
bytes read and written,no arithmetic/GPU/storage/recomputation change. Product
uses one existing row tile,raising phase payload3→4 tiles native or4→5 compact,
matching current FFT peak; physical/full-size heap unmeasured. Existing FFT APIs
always execute their full schedule; only private composed validation skips the
two row file passes. Ordinary order/origin/error/native/compact/rectangular tests
passed. Native scalar and CPU/CUDA composed-product checks are next inside the
existing bounded validation envelope. Client/prefix integration remains deferred.


Composed row/product comparison **94777 submitted**, source`657e6176`,
[receipt/results](../experiments/streaming-rows-product/report.md#submission94777).
1267 build inputs/selection preflight checked; existing bounded resources unchanged.
Host notifier registered outside Git,no monitoring or result claim.


### Composed product verified; target CPU fused blocks (STREAM-057)

[94777 verified](../experiments/streaming-rows-product/report.md#verified-result94777):
1267 sources,42 payloads188 MiB,12 CPU/hybrid scalar-convolution cases,exact
I/O/GPU/callback/oracle/guard/native-regression checks passed. Native s18 CPU6.8%/
hybrid5.1% faster,but s16 CPU4.7% and compact CPU7.1%/hybrid1.0% slower. Keep
row fusion private; no full integration or s18 projection improvement.

Measured CPU fused blocks still occupy roughly23–24% of native hybrid bounded
products. [Next prototype](../experiments/streaming-gpu-blocks/report.md) reuses the
existing GPU resident Taylor kernel through an optional bounded complete-block
API. No extra device tile/host buffer/file work; each callback adds one full
upload/download. CPU reference/default stays; global36 metadata parity and
small exact-allocation memcheck precede complete CPU/hybrid transform timing.
Existing bounded resource envelope unchanged; no full s17/s18 admission.


GPU complete-block comparison **94797 submitted**,source`5c15db7a`,
[receipt/results](../experiments/streaming-gpu-blocks/report.md#submission94797).
1275 build inputs/selection/tools including compute-sanitizer checked. Existing
bounded resource envelope unchanged;normal parity/global36 metadata and small
memcheck precede timing. Host notifier registered outside Git,no monitoring.


### GPU blocks verified; explicit client integration (STREAM-058)

[94797 verified](../experiments/streaming-gpu-blocks/report.md#verified-result94797):
1275 sources,48 payloads912 MiB,all24 transform samples,CPU parity/global36
metadata/irregular partial blocks,zero-error small memcheck,allocation/transfer/
I/O/ordinary checks passed. Complete bounded hybrid improves43.4% at s16,15.8%
at s18/native,13.1% at s18/five-byte,with16/32MiB extra upload and download per
transform. CPU controls vary;no full-size ETA change.

`StreamingClientOptions.GPUBlocks` now explicitly selects the same shared CUDA
callback for prefix/full owners. False omitted in JSON preserves historical
recipe identities;CPU backend rejects true. No allocation/storage/representation
change,CPU default retained. [Complete s10 CLI/recovery gate](../experiments/streaming-client-blocks/report.md)
compares both block selections,full independent10-bit output oracle and ordinary
completed recovery using retained preprocessing. Existing small resources;no
new GPU shape/sanitizer rerun. After passing,proceed to the full s16 integration
measurement inside its existing admitted envelope. Full s17 resources pending.


Explicit GPU-block client validation **94838 submitted**,source`f56b69a8`,
[receipt/results](../experiments/streaming-client-blocks/report.md#submission94838).
1279 source inputs/recipes/actual retained paths/tools/free storage checked.
Existing1H200/4core/16GiB-host/512MiB-device/2GiB-cache/30-minute limits unchanged.
Host notifier registered outside Git;no monitoring or result claim.


### Client gate verified; full s16 block integration (STREAM-059)

[94838 passed](../experiments/streaming-client-blocks/report.md#verified-result94838):
1279 source inputs,47.291MiB combined saved files,independent s10 output,explicit
options/source binding/commit/non-CUDA dry/recovery/profile/guard checks verified.
Encoding0.777937→0.709588 seconds,CLI2.116710→2.035813 seconds;owned GPU4.093MiB
both,sampled process RSS109.613→158.352MiB. Preserve RSS observation;no full-size
speedup or memory claim. CPU blocks default remains.

[Full s16 matched pair](../experiments/streaming-s16-blocks/report.md) prepared
within existing1H200/4core/16GiB-host/12GiB-RSS/512MiB-device/48GiB-cache/
4GiB-scratch/4h-CLI/5h-controller/6h-scheduler admission. Two explicit CPU/GPU
block cases,small2^20 Taylor snapshots,current shared CLI/plugin,borrowed original
code and verified94747 input/oracle/profile,no reference/preprocessing generation.
Peak new payload37.711GiB plus1GiB allowance,work20GiB/output8GiB per arm;current
header-only plans1097.688MiB host+managed/320MiB device. GPU blocks add56GiB
each-direction payload over three prefix/two full transforms;file traffic
unchanged. Expected pair2–3hours,not a bound. Full readback handed to CPU audit
after completion;primary94755 result retained until independent verification.


Full s16 block comparison **94839 submitted**,source`2c515fc5`,
[receipt/results](../experiments/streaming-s16-blocks/report.md#submission94839).
1286 build inputs/header plans/recipes/retained paths/tools/free storage checked.
Existing1H200/4core/16GiB-host/512MiB-device/48GiB-cache/6-hour resources unchanged.
Host notifier registered outside Git;no monitoring or result claim.


### Full s16 worker passed; independent audit next (STREAM-060)

[94839 worker evidence consistent](../experiments/streaming-s16-blocks/report.md#worker-result94839-independent-audit-pending):
1286 producing-source hashes,plugin/recipe/options/output/commit/recovery/profile
metadata verified;all commands zero/no guards. CPU-block encoding3990.755 seconds
(1 h6 min31 s),GPU-block3117.731 seconds (51 min58 s),21.9% lower. Same
257.569 MiB owned GPU/20 GiB work/8 GiB tight output/file traffic. Sampled process
RSS1446.766→1433.102 MiB. Controller2 h4 min2 s. Worker output hash agrees with
verified oracle;large source/file readback awaits independent audit.

Actual inventory54.845 GiB matches prior111-second audit;submit zero-GPU4-core/
16-GiB-host/4-GiB-AS/8-minute-worker/10-minute-scheduler inherited checker.
Metadata-only review is explicit and full audit remains default;regression
checks inherited --revision arguments. No numerical rerun,new large cache,
full s17/s18 admission,new default or s18 forecast before audit evidence.


CPU-only independent full-pair audit **94855 submitted**,source`a7d52c3d`,
[receipt/results](../experiments/streaming-s16-blocks/report.md#independent-audit94855-submitted).
Zero GPUs/4cores/16GiB-host/4GiB-AS/8min-worker/10min-scheduler unchanged.
No new numerical run/large cache. Host notifier registered outside Git,no monitoring.


### Full s16 independently verified;s17 GPU-block admission ready (STREAM-061)

[Audit94855 passed](../experiments/streaming-s16-blocks/report.md#verified-result94839-after-audit94855):
54.845GiB readback122.754s/47.309MiB RSS/zeroGPU,1286 producing sources and full
input/oracle/output/commit/recovery verified. Handler checked audit source hashes,
analysis SHA and small evidence seals. Main s16 table now latest3117.731s
GPU-block encoding (51m58s),21.9% lower versus same-source CPU blocks3990.755s.
Historical94755 retained explicitly,not latest performance.

Same-model reference T=3117.731*4^(s−16)*(s/16)*2 for wide slots gives s17~7.36h
(coarse6–18),s18~31.18h(coarse24–80);not bounds/statistical/consumer-GPU/SSD ETA.
CPU forecast unchanged. [Current optimization plan](streaming-optimization.md)
uses current phase shares and still targets24h/stretch12h for s18.

[Explicit native s17 GPU-block preset](../experiments/streaming-s17-gpu/report.md#gpu-block-readiness-after-verified94839)
prepared,not submitted. Shared configure only selects existing backend callback;
CPU-block/native/compact choices preserved. Current audited ordinary CLI plans
all four variants,1146.688MiB host+managed/320MiB device,native128GiB work and
169.672GiB new payload,compact80/121.672GiB with unknown runtime trade-off.
Recommend native GPU blocks under proposed1H200/4core/16GiB-host/12GiB-RSS/
512MiB-device/256GiB-retained/4GiB-scratch/36h-CLI/40h-controller/48h-scheduler.
Extra448GiB upload+448GiB download across wide transforms included in design,
actual cost unmeasured. Expanded storage/deadlines still need admission.


### Approved native s17 run94900 submitted (STREAM-062)

User explicitly approved the proposed native GPU-block budget. Submitted94900,
source387812a4,[receipt/resource/selection details](../experiments/streaming-s17-gpu/report.md#approved-native-gpu-block-run94900).
1 H200/4cores/16GiB requested RAM/12GiB RSS/2GiB library buffers/32MiB metadata
reserve/512MiB owned device incl64MiB reserve(context extra)/256GiB new retained/
4GiB scratch/36h CLI/40h controller/48h scheduler.1287 build inputs,preset/source/
paths/tools/fresh namespaces/free storage preflighted. Host notifier registered
outside Git;no monitoring or result claim. Explicit GPU blocks/reuse/byte records
enabled;five-byte fields/coalescing/large snapshots/private row fusion excluded.
This is the approved first native wide-field run,not all optional combinations.


### Full native s17 worker result94900 (STREAM-063)

[Saved evidence and audit plan](../experiments/streaming-s17-gpu/report.md#worker-result94900-and-independent-audit).
Encoding6 h3 min35 s, CLI6 h7 min18 s; HPC one H200/four cores/16 GiB requested,
1.352 GiB sampled process RSS,259.138 MiB owned GPU,128 GiB peak work/growing output,
34 GiB tight final output. Worker reference SHA and ordinary recovery passed.
Independent CPU-only full-file audit is next within approved s17 resource ceilings.
Updated s18 GPU model~26 hours (coarse24–80 hours,not bounds),CPU unchanged4–12 days.
After audit, target Taylor reads/vector preparation (53.2% measured phase share),
then bounded overlap if supported by a concrete buffer/I/O/runtime ledger.
No full s18 resource admission or consumer-hardware feasibility is implied.


### Native s17 streaming audit gate passed (STREAM-066)

[94900 independently verified by94938](../experiments/streaming-s17-gpu/report.md#independently-verified94900-after-audit94938):
252.113 GiB reread in10 min11 s,45.602 MiB Python RSS,zero GPUs. Full mathematical
native GPU streaming,reference output,commit/source binding and ordinary recovery
passed. Encoding6 h3 min35 s,1.352 GiB sampled RSS,259.138 MiB owned GPU,128 GiB
peak work/output;no timing change from audit. Full compact s17/CPU-only streaming
s17 and full s18 remain unrun. Separate admission is needed for the planned full
compact+coalesced GPU-block comparison;no new job submitted at this gate.


### Compact/coalesced GPU audit passed (STREAM-074)

[Full94946/audit94972 evidence](../experiments/streaming-s17-candidate/report.md#independently-verified-gpu94946-after-audit94972).
GPU candidate independently verified after252.113 GiB reread in8 min20 s. Encoding
7 h0 min7 s,80 GiB peak work/output,2.320 GiB sampled process RSS,259.138 MiB owned
GPU,34 GiB tight final output. Relative native-field/packed-read baseline:37.5%
less disk/15.55% longer observed encoding;not isolated conversion timing. CPU94945
needs separate review;codec94975 already submitted. No default/model/large-job
change follows checksum audit alone;keep both configurations explicit.
