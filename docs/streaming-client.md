# Streaming encoding client

`PlanStreamingClient` and `EncodeStreamingClient` provide an experimental Go API
for mathematical Lift-RS encoding from immutable local code/input files. One
bounded schedule supports native CPU and explicit single-GPU/CPU hybrid execution.
The two retained workfiles replace database-sized arrays; output is tightly packed
at exactly s bits per value. The local API does not download/upload; the new
[verified range-input/provisional-upload API](streaming-transport.md) supplies
generic transport boundaries validated on both backends in95770. HTTP input
validation is pending separately. Neither API adds
secret permutation, masking or unfinished-transform restart. This is not the application PIR API
or production-security/constant-time validation. See [current measured scope and
capacity](encoding-status.md#public-local-streaming-client-api).

## Current candidate default and alternatives

The low-memory candidate default is **disk reuse + byte temporary fields and
output records + coalesced Taylor reads + small Taylor batches**,for both CPU-only
and GPU-assisted execution. GPU-assisted candidate explicitly enables GPU blocks.
[Paired full s17 validation](../experiments/streaming-s17-candidate/report.md).
Candidate status is provisional;existing API defaults and historical recipes stay
explicit. Future optimization validation covers both backends,with separate
correctness,complete-runtime and resource evidence;backend-specific limits/skips
must be recorded. CPU-only never requires CUDA.

CLI overrides are `-field-packing native|byte`, `-record-packing native|byte`,
`-disk-mode standard|reuse`, `-taylor-reads packed|coalesced`, `-backend cpu|cuda`,
and `-gpu-blocks=true|false`. Keep compatible plugin/device budgets in the recipe;
GPU blocks require CUDA. Read override sets both prefix/full;omission preserves
recipe options,including GPUBlocks. Explicit false disables recipe GPU blocks.
The candidate can be selected on a suitable CPU recipe with:

```sh
pir-encode -config recipe.json -backend cpu -gpu-blocks=false -disk-mode reuse -field-packing byte -record-packing byte -taylor-reads coalesced
```

Use a CUDA-configured recipe with `-backend cuda -gpu-blocks=true` for the GPU
candidate. Native fields and packed reads remain available with their own flags.

## Build and backend choice

Fresh CPU encoding requires cgo, a C++17 compiler and `-tags liftrs_cpp`.
Fresh CUDA encoding requires `-tags liftrs_cpp,liftrs_cuda` and a trusted plugin
built as described in [the CUDA guide](../encoding/liftrs-cuda/README.md).
The default hybrid uses CPU fused Taylor blocks/tags and CUDA windows/vectors/
products. Explicit `GPUBlocks: true` moves complete Taylor blocks to CUDA too;
canonical tags remain CPU. There is no unavailable-backend fallback. Ordinary builds require neither native
nor CUDA libraries for planning or completed-output recovery. Linux is tested;
macOS CPU/locking code is present but not executed by the HPC tests.

CPU arithmetic admits s2–20 and the CUDA tile constructor through s18; full-size
low-memory CPU and GPU-assisted encoding are measured through s17; see the
[verified candidate reference](encoding-status.md). Earlier s16 evidence includes [independently verified GPU blocks94839/audit94855](../experiments/streaming-s16-blocks/report.md#verified-result94839-after-audit94855).
[Approved native s17 run94900](../experiments/streaming-s17-gpu/report.md#approved-native-gpu-block-run94900)
passed independent audit94938 (encoding6 h3 min35 s). Full s18 remains unrun. Bounded wider-field kernels are separate evidence. Backend selection
does not change code parameters, representation or functionality. Existing
resident APIs/defaults remain unchanged. The public command is described [below](#command-line-wrapper).

## Optional modes and experiment selection

“Optional” means explicitly selected by the caller or experiment recipe; it does
**not** mean untested or enabled in every experiment. Validation may cover a
bounded component,a small complete codeword,or a full database;the links below
state which. Keep those evidence levels separate. Private prototypes and designs
are not advertised as public modes. Parameter choices do not depend on backend.

The full native-temporary-field **s17 measurement94900** enabled GPU blocks,disk reuse and byte output
records,with native temporary fields and small default Taylor batches. It does
not enable source coalescing,large batches,compact fields or private row fusion.
[Exact submitted recipe/preset and resource plan](../experiments/streaming-s17-gpu/report.md#approved-native-gpu-block-run94900).
No live job logs/results need inspection to establish these submitted settings.

| Setting / availability | How to select and where exercised | Measured or projected trade-off | Selected in94900? |
|---|---|---|---|
| Optional CUDA backend;CPU remains supported | `Backend: "cuda"` with explicit plugin/device/budgets;CPU is `Backend: "cpu"`. [Build guide](#build-and-backend-choice),[full s16 evidence](../experiments/streaming-s16-blocks/report.md#verified-result94839-after-audit94855). | Needs CUDA-compatible GPU/toolchain and separate device capacity. Ordinary CPU builds need no CUDA. Both execute the same verified code/representation;GPU and CPU-only timing must not be conflated. | Yes,one H200 |
| GPU fused Taylor blocks,public | Recipe `GPUBlocks: true`;false/omitted keeps CPU blocks within CUDA backend. [Selection/API](#explicit-gpu-fused-taylor-blocks),[bounded94797](../experiments/streaming-gpu-blocks/report.md#verified-result94797),[complete s10 gate94838](../experiments/streaming-client-blocks/report.md#verified-result94838),[full s16 pair94839/audit94855](../experiments/streaming-s16-blocks/report.md#verified-result94839-after-audit94855). | Full s16 encoding3990.755→3117.731 seconds,21.9% lower time;owned GPU257.569 MiB/work20 GiB unchanged. Adds a block upload/download:56 GiB each way per full s16 encoding,448 GiB each way projected at s17. Complete s17 benefit unknown. | Yes |
| Experimental native vector layout,public explicit option | `VectorLayout: "native"` or `-vector-layout native`;empty/scalar keeps Go packing. [Bounded94948](../experiments/streaming-native-layout/report.md#verified-result94948),[complete paired client gate](../experiments/streaming-client-layout/report.md). | Same principal tiles,file/GPU traffic;C++ worker creation/stacks remain costs. Wide compact hybrid screen8.79% lower complete time,CPU0.64% lower(inconclusive),s16 hybrid0.47% higher. Complete small client94954 passed output/recovery on both backends;CPU9.343→10.239 seconds/GPU8.067→8.088 seconds,no end-to-end gain or default promotion. | No,scalar retained |
| Disk reuse,public | CLI `-disk-mode reuse` or `DiskMode: "reuse"`;requires bucket output. [Usage](#optional-disk-reuse-prototype),[paired s10 measurements94476](../experiments/streaming-disk-scale/report.md#verified-result-94476);used in full s16 and94900. | Reuses/transforms/consumes private files to lower peak disk;can add row/chunk moves,truncation/index work. At s10,work16→8 MiB but encoding1.437→5.301 seconds CPU/0.500→4.708 seconds GPU. Tiny warm-NFS penalty is not a full-size forecast. Consumed intermediates cannot be reused after failure;completed recovery remains supported. | Yes |
| Byte temporary output records,public | `-record-packing byte` with reuse,or `Output.RecordPacking: "byte"`. [Usage](#optional-temporary-record-packing),[94477](../experiments/streaming-byte-records/report.md#verified-result-94477);used in full s16 and94900. | Drops redundant record bits/common bucket prefixes;adds pack/unpack checks. s10 work8→4 MiB,roughly unchanged complete latency in two trials. With s16/b12,capacity model32→20 GiB;20 GiB measured in the full selected route. At s17 native8-byte field files still set128-GiB peak. Final codeword remains tight either way. | Yes |
| Byte temporary fields,public | `-field-packing byte` with reuse;combine byte records,or `FieldPacking: "byte"`. [Usage](#optional-temporary-field-packing),[small/full-field validation94478](../experiments/streaming-byte-fields/report.md#verified-result-94478),[current wide kernel comparisons](../experiments/streaming-gpu-blocks/report.md#verified-result94797). | Eight-byte temporary field slots become5 bytes at s17/18. Joint field/record work projects128→80 GiB at s17,512→384 GiB at s18. Adds one bounded conversion tile and CPU conversion;GPU transfers and public artifact size stay native. Historical s10 CPU/GPU costs were~16%/~22% higher;later codec work changed that path. Current full s17/18 trade-off unknown. | No,native fields |
| Coalesced Taylor source reads,public | `Prefix.TaylorReads`/`Full.TaylorReads: "coalesced"`;default experiments use `"packed"` per-term source reads. [94776 comparison and exact shapes](../experiments/streaming-taylor-sources/report.md#verified-result94776). | Current bounded case read volume41–55% lower with4/8 MiB extra host staging,extra scatter copies,unchanged GPU traffic/writes/disk. Native s18 hybrid2.0% slower,compact hybrid9.9% faster;mixed total timings prevent a general faster default. | No |
| Larger Taylor snapshots,public tuning | Recipe `Prefix.TaylorWords`/`Full.TaylorWords`;zero/omitted keeps min(tile,2^20). [Usage](#explicit-taylor-batch-tuning),[full s16 pair94755/audit94768](../experiments/streaming-s16-batches/report.md#verified-result-94755-audit-94768). | Fewer calls but identical bytes/arithmetic/planned buffers;large2^24 snapshots took90 min32 s vs78 min31 s (15.3% slower) in the full pair. Not selected as a speed optimization. | No,small default |
| Row/product pass fusion,private prototype | Only internal composed-product helper/test selects fuseRows. [94777 script/result](../experiments/streaming-rows-product/report.md#verified-result94777);no public API/CLI switch. | Removes two working-array reads and writes per product. Product phase adds one row tile but fits prior FFT peak. Native s18 bounded CPU6.8%/hybrid5.1% faster;compact/s16 CPU regressions. No automatic client integration. | No |

[Four-way GPU-block comparison94940 passed](../experiments/streaming-compact-reads/report.md#verified-result94940):
native+coalesced mean1.059212 seconds versus native+packed1.241642 (14.7% lower);
compact+coalesced1.102778 (4.1% slower than native+coalesced),37.5% fewer field-file
bytes. Host buffers32/40/40/48 MiB,owned GPU19.069 MiB unchanged. These bounded
CPU/hybrid forward/inverse cases do not establish full-size speedups or change
defaults. Earlier94776 used CPU blocks;its mixed results retain that provenance.

Byte-field/record storage,coalesced reads and GPU blocks are independent settings,
not separate implementations of the mathematical encoder. Tested combinations
are not proof that every combination is faster or validated at every s. Full
s17 compact/coalesced GPU94946 passed independent audit94972;CPU94945 passed independent audit95009. Dense bit-packed
workfiles remain a design. Vector read-ahead and padding-only initialization are
verified private prototypes with mixed/no wide complete benefit;neither is a
public client switch or enabled by default.

Earlier resident reuse/compact/file-streamed/disk-backed CPU/GPU architectures
have their own evidence/status/capacity rows in the [scaling reference](encoding-status.md#preprocessing).
Those are distinct implementations and should not be confused with settings of
this low-memory client. Capacity projections there are not full-run validation.

Bulk native file I/O is an automatic shared implementation improvement on
little-endian hosts,not an optional mode. It preserves formats/buffers/failure
semantics and has a portable scalar fallback;[evidence](../experiments/streaming-native-io/report.md#verified-result94775).
No slower memory/storage-saving option is silently selected when the faster
validated route fits. An experiment records its explicit choice and exact resource
constraint;benchmarks compare relevant choices rather than every cross-product.

## Plan before execution

Read `ScalingCodeHeader` from a local code file, then call `PlanStreamingClient`.
It opens no payload files, allocates no database-sized arrays and initializes no
backend. It checks explicit prefix/full tile/fusion/read modes, output ordering
and complete principal host/device/storage capacities. Planning does not verify
payloads, authenticate metadata or establish backend availability.

```go
options := liftrs.StreamingClientOptions{
    Backend: "cpu", Workers: 4,
    Prefix: liftrs.StreamingTileOptions{
        TileBytes: 64 << 20, TransposeEdge: 256,
        FuseLevels: 3, TaylorReads: "packed",
    },
    Full: liftrs.StreamingTileOptions{
        TileBytes: 64 << 20, TransposeEdge: 256,
        FuseLevels: 3, TaylorReads: "packed",
    },
    Output: liftrs.StreamingOutputOptions{
        Mode: "bucket", BucketBits: 8,
        TagBytes: 64 << 20, BucketBytes: 64 << 10, ChunkBytes: 64 << 10,
    },
    HostBufferLimit: 4 << 30, BackendHostReserve: 128 << 20,
}
plan, err := liftrs.PlanStreamingClient(header, options)
if err != nil { return err }
```

Import `liftrs` from `github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-shared`.
This explicit configuration is a large-domain capacity template, not a measured
full-size recommendation or automatic experiment admission. Smaller domains may
need fewer fused levels/bucket bits. `bucket` saves I/O using more RAM; `radix`
and `coalesced` reads remain explicit alternatives. Tune from complete measured
CPU/hybrid latency; larger settings are not always fastest.

Host capacity includes packed-input staging, both backend vector scratch buffers,
the maximum phase payload and caller-selected metadata reserve. Another1 MiB is
admitted for managed checksumming/metadata. Native metadata is queried after
bounded construction; insufficient reserve fails before workspace allocation.
CUDA setup includes bounded Go field tables, checks CPU/GPU sparse metadata and
splits the aggregate device plan across both owners. Reported backend host bytes
are principal metadata/setup-table capacities, not scratch or RSS; resources are
released before the function returns. Runtime/allocator/Go heap/OS cache and CUDA
context/driver overhead need headroom. There is no hard process allocator cap.

`WorkspaceBytes` is two8N-byte files. `LocalFileBytes` includes those files, full
artifact cache, packed input/output and up to384 KiB commit metadata/temporaries;
it excludes unrelated files and storage margin. Do not equate reported capacities
with measured RAM or authorization to allocate more experiment resources.

## Execute and retain work

Supply immutable regular code/input files, trusted code SHA256, explicit code
limits, an implementation revision and a **new** private destination directory.
The parent must exist. Code limits are mandatory; code verification scans bounded
buffers and checks representation/digest, not the polynomial identities established
by trusted preprocessing. Input is exactly `ceil(K*s/8)` bytes, base values LSB
first with zero trailing padding. No expanded uint32 input file is required.

```go
result, err := liftrs.EncodeStreamingClient(liftrs.StreamingClientFiles{
    CodePath: codePath, CodeSHA256: trustedCodeSHA256,
    MessagePath: packedMessagePath, Directory: newRunDirectory,
    Revision: implementationRevision, // exact 40/64-hex source revision
    CodeLimits: liftrs.ScalingCodeLimits{
        MaxElements: maxElements, MaxPayloadBytes: maxCodePayloadBytes,
    },
}, options, progress)
if err != nil { return err }
// result.OutputPath names committed encoded.bin; result.SHA256 binds its bytes.
```

For CUDA set `Backend: "cuda"`, explicit `CUDAPath`/`CUDADevice`,
`DeviceMemoryLimit` and `DeviceReserve`. Plugin paths are normalized to absolute
paths, must exist on fresh runs and are trusted executable code. A revision is
caller-supplied provenance; the library cannot authenticate a claimed source build.
Neither CUDA nor a C++ dependency is introduced into ordinary Go builds.

The API verifies sources, creates/retains `work-first.bin` and `work-second.bin`
only inside the encoding callback, and closes backend owners/files before return.
Those mutable files are not numerical checkpoints. Existing namespaces are never
overwritten by a fresh invocation. Backend setup failure preserves the namespace
and any partial output, with no success commit. There is no automatic workspace
cleanup/recomputation. `progress(phase, completed, total)` reports counted work;
throttle UI/log output and keep callbacks lightweight. Existing native progress
logs can be enabled with `LIFTRS_CPU_PROGRESS=1` and
`LIFTRS_GPU_TAYLOR_PROGRESS=bounded`. There is no in-process cancellation yet.

## Recover completed output

Set `Resume: true` with the same revision/options and identical source contents.
Source file locations and the namespace may move; the contents and exact plan
must match. Recovery verifies ready/final metadata and rehashes completed output,
then returns `Recovered: true` without creating workfiles or backend owners.
It can finish a publication interrupted after a durable output-ready record.
An ordinary `CGO_ENABLED=0` build can recover CUDA-produced output; the original
CUDA configuration must match, but its plugin/device need not exist on recovery.

Normal managed execution adds one packed-input checksum pass and small metadata/
fsync operations. Recovery adds a complete output checksum read. No full-size
payload copy or extra workfile is introduced. Missing/truncated ready metadata
means unfinished numerical work cannot resume: preserve/refuse, use a fresh
separately admitted namespace. Public command-line/remote adapters and numerical
checkpoint trade-offs remain subsequent work.

The namespace lock releases on exit. Payloads are fsynced, ready metadata precedes
rename, and final commit metadata is written last. Require a matching commit;
filenames alone are not success evidence. Checks assume immutable inputs/trusted
private metadata and filesystem sync behavior, not an adversarial filesystem.
A torn final metadata temporary may be regenerated only after full payload/ready
verification; useful cache/work/profile data are retained.

`TotalSeconds` includes this invocation's source verification, setup, binding,
encoding/recovery and publication. Separate fields report code verification,
input admission, backend setup, binding, recovery and final publication. Nested
`Encoding` stats in a recovered result describe the **original** encoding; do not
count them as work repeated. Logical decoded input bytes and physical packed
input counters are distinct. Nested Go duration fields serialize as nanoseconds
in JSON; fields ending in Seconds are seconds. See [validation scripts/evidence](../experiments/streaming-client-api/report.md).

## Command-line wrapper

`cmd/pir-encode` uses the same API. Build CPU encoding with
`go build -tags liftrs_cpp ./cmd/pir-encode`; use `liftrs_cpp,liftrs_cuda` for the
hybrid. An ordinary `CGO_ENABLED=0 go build ./cmd/pir-encode` can plan/recover
completed output. Supply the actual40/64-hex implementation revision in the
recipe, or inject `main.sourceRevision` with Go's `-ldflags -X`. A revision-injected
binary rejects a conflicting recipe revision. This is provenance supplied by the
build/operator, not binary authentication or automatic version migration.

The version1 recipe is capped64 KiB, rejects unknown/trailing JSON and requires
`memory_mode: "disk-stream"`. It directly contains `StreamingClientFiles` and
`StreamingClientOptions`; their JSON field names are the exported Go names.
Paths inside it resolve relative to the recipe file. Byte budgets are integers
in bytes (67108864=64 MiB,4294967296=4 GiB), not implicit MiB/GiB strings.
For example, save the following as `client.json`, replacing the digest/revision
and adjusting the explicit capacity template to the checked header:

```json
{
  "version": 1,
  "memory_mode": "disk-stream",
  "files": {
    "CodePath": "code.bin",
    "CodeSHA256": "REPLACE_WITH_TRUSTED_64_HEX_SHA256",
    "MessagePath": "message-packed.bin",
    "Directory": "run-01",
    "Revision": "REPLACE_WITH_EXACT_IMPLEMENTATION_REVISION",
    "CodeLimits": {"MaxElements": 68719476736, "MaxPayloadBytes": 1099511627776}
  },
  "options": {
    "Backend": "cpu", "Workers": 4,
    "Prefix": {"TileBytes": 67108864, "TransposeEdge": 256, "FuseLevels": 3, "TaylorReads": "packed"},
    "Full": {"TileBytes": 67108864, "TransposeEdge": 256, "FuseLevels": 3, "TaylorReads": "packed"},
    "Output": {"Mode": "bucket", "BucketBits": 8, "TagBytes": 67108864, "BucketBytes": 65536, "ChunkBytes": 65536},
    "HostBufferLimit": 4294967296,
    "BackendHostReserve": 134217728
  }
}
```

This is a s16–18 capacity example, **not a full-size run admission or validated
performance recommendation**. Smaller cases can reject its fusion/digit settings.
Use `-dry-run` first; it reads only the bounded code header/extent and resource
limits, never payload SHA, input, backend, profiles or output writes. Its JSON is
explicitly `header_only_unverified: true`. It cannot establish source correctness,
backend availability or full-size feasibility.

```sh
./pir-encode -config client.json -dry-run > plan.json
./pir-encode -config client.json -profile encode.pprof > result.json
./pir-encode -config client.json -resume -profile recovery.pprof > recovery.json
```

`-resume` verifies only completed output, as above. Profiles use exclusive fresh
paths; omitting `-profile` creates a unique retained profile beside the destination.
Dry runs create none. Profiles must be outside a fresh namespace so the API can
create it exclusively. CPU profiling remains enabled while optimization continues.
CLI wall time includes its configuration/header preflight and profile flushing;
API total and original encoding clocks are narrower. Profiling can perturb timing.
Default timestamped stderr logs bound Go work updates to phase boundaries/about30s;
native logging is enabled if unset, with GPU Taylor diagnostics bounded. JSON result
alone goes to stdout. Errors retain partial work/profile; process signals may leave
an incomplete profile. There is no in-process cancellation/numerical restart yet.
[CLI reproduction and retained s8 reference](../experiments/streaming-client-cli/report.md).


The [complete retained s8 CLI validation](../experiments/streaming-client-cli/report.md#verified-result91430)
passed for CPU/CUDA and ordinary-build recovery. The [s10 complete validation](../experiments/streaming-client-s10/report.md#verified-result93924)
passed CPU/CUDA10-bit packing and ordinary-build recovery. It is not full-size client
validation. See the [scaling reference](encoding-status.md#command-line-client-and-retained-s8-validation)
for timings, memory measures and hardware. Resident encoding defaults are unchanged.

## Earlier measurements and implementation history

The following chronology retains measurements and decisions at each checkpoint.
Statements about work remaining apply to that historical checkpoint. Use the
[mode index](#optional-modes-and-experiment-selection) and [maintained tables](encoding-status.md)
for current support and whether a mode is selected in the active experiment.

The shared transpose now combines contiguous complete row bands without additional
buffers or byte traffic for a fixed schedule. Larger tile choices remain explicit;
[the validated follow-up](../experiments/streaming-contiguous-io/report.md#verified-result93930)
compares a4 MiB/1024-edge schedule with the earlier1 MiB/512-edge case. The larger
plan uses12 MiB more host capacity and8 MiB more GPU capacity; measured small-case encoding improved from1.716→1.477 seconds on CPU and
0.836→0.567 seconds on GPU. Resident and client scheduling defaults are unchanged.

[The passed schedule comparison94084](../experiments/streaming-taylor-schedules/report.md#verified-result94084)
keeps these buffers fixed and increases explicit fused Taylor levels8→10. At s10
this puts all Taylor stages in native CPU blocks, removing remaining GPU Taylor
windows/file passes; it trades CPU versus GPU work. It reduced CPU encoding1.515→1.425 seconds and GPU0.563→0.465 seconds in the small case,
and the supported fusion limit depends on the admitted tile and domain dimensions.

The [passed s13 CPU validation94092](../experiments/streaming-client-s13/report.md#verified-result94092) derives
prefix8/full7 fused levels from larger matrix dimensions under the same4 MiB tile.
CPU encoding took142.954 seconds at66.688 MiB sampled RSS, with GPU following.
Its larger oracle uses resident native64-bit encoding, which shares native
arithmetic; Go arithmetic independence is established through s10. Oracle arrays/
RSS/timing are separate from the streaming client's buffer plan and latency.

The [passed GPU validation94093](../experiments/streaming-client-s13-gpu/report.md#verified-result94093) reuses the
completed CPU run's input/oracle and historical reference profile with pinned
checksums. The experiment controller copies/rechecks these into a new namespace;
the client itself still consumes only verified code and packed input. No reference
arrays are loaded by the GPU client, and copied reference clocks/memory are not
current-job measurements. CPU work remains retained; no implicit regeneration.

GPU s13 encoding passed in44.786 seconds at186.469 MiB sampled host RSS and16.257
MiB owned device memory (context extra). [The passed explicit candidate94094](../experiments/streaming-s13-large-tiles/report.md#verified-result94094)
uses64 MiB tiles/prefix12/full11 fused levels/4096 edge: host plan282.983 MiB+1 MiB
reserve versus26.125+1 MiB, device plan320 versus80 MiB including reserves, unchanged
work storage. More CPU block work and fewer file/GPU windows may help, but runtime
penalty is measured: encoding44.786→40.093 seconds, host RSS186.469→743.926 MiB,
owned device16.257→256.257 MiB. The smaller validated schedule stays available. It changes
no defaults or public backend requirements.

The [prepared s14 experiments](../experiments/streaming-client-s14/report.md) need
new retained-storage/deadline agreement before submission. Existing verified
laptop code/output are reused; a bounded deterministic seed71 fixture reconstructs
only the packed input. This is benchmark data generation, not protocol randomness.
New measurements run on HPC, with historical native reference limits documented.


Resource labels distinguish disk from RAM. An experiment's retained-data limit is
on-disk files kept after completion; it does not reserve that amount of RAM.
The [s16–18 sizing model](../experiments/streaming-client-plan/report.md#ram-versus-disk-clarification-2026-12-08)
targets16 GiB RAM with at most8 GiB process RSS, not demonstrated full-size bounds.
Current local disk projections include preprocessing cache/input/output staging
and two workfiles, totaling112 GiB/528 GiB/2.08 TiB including20% margin at s16/17/18.
Remote-source/sink adapters may remove cache/staging after implementation and
measurement, but not the current1 TiB of s18 workfiles. Runtime remains unmeasured.


The current [disk-reduction study](../experiments/streaming-workspace-study/report.md)
explores in-place transforms, consuming bucket output and packed temporary fields
without repeating encoding transforms/products. It models 32/128/512 GiB working
payload at s16/17/18 before further packing (20/80/384 GiB byte aligned, 18/78/336 GiB
dense). Tiny file-layout proofs are not production CPU/GPU/PIR integration.
Reclaiming private intermediate chunks can share capacity with the growing final
output; original input/preprocessing/profile files stay intact. Added disk moves,
CPU packing/hash/index costs and failure semantics need measurement. No default
changes or numerical restart guarantees. s14 jobs/budget request are deferred.

### Optional disk reuse prototype

`pir-encode -config recipe.json -disk-mode reuse` selects a new experimental
storage route; library callers set `StreamingClientOptions.DiskMode = "reuse"`.
Empty or `"standard"` retains the existing path. Reuse requires `Output.Mode =
"bucket"`, power-of-two `BucketBytes` and power-of-two transpose edges. It uses
unchanged arithmetic callbacks and verified source formats for CPU and CUDA.
Small genuine s4/s6 CPU/CUDA integration and ordinary recovery passed 94467;
full s16–18 streaming remains unrun. Tiny NFS cases were 1.8–2.1× slower at s6;
this does not estimate a full-size penalty. The next
[representative measurement](../experiments/streaming-disk-scale/report.md) precedes packing.
See the [implementation/measurement report](../experiments/streaming-disk-reuse/report.md).

Square transforms swap paired tiles; 2:1 prefix rectangles additionally shuffle
rows. Canonical output reads coefficients backwards, truncates only the consumed
private suffix and routes each tag once into hashed bucket chunks. Consuming a
chunk moves at most one live tail chunk into its slot before shrinking the log.
The original code cache and packed plaintext remain untouched. Coverage, range,
parity, source binding, final SHA and managed publication checks stay required.
No unfinished numerical restart is added; consuming intermediate files sacrifices
post-failure access to those values. Completed-output recovery remains available.

The allocation-free plan includes both log queues and a conservative 64-byte
index entry per chunk, plus bucket values, tiles and row flags. Choose chunk sizes
within the host budget; tiny queues can imply an impractically large index.
`WorkspaceBytes` projects `8*N` rather than `16*N`; `LocalFileBytes` conservatively
adds the whole output/cache/input and metadata rather than assuming physical
reclamation. Logical output counters include tail moves; `PeakWorkBytes` and
`PeakWorkAndOutputBytes` measure live file payload extents, not allocated blocks,
page cache or snapshots. Consume-mode ordering `ReadBytes/WriteBytes` in the plan
are zero (unknown until execution), not a claim of zero traffic. No slower mode
is automatically selected. Packing and remote download/upload remain separate work.

### Optional temporary-record packing

`-disk-mode reuse -record-packing byte` (library `Output.RecordPacking="byte"`)
passed small-case validation94477. Empty/native remains the record default.
It omits common bucket coordinate prefixes and unused high bits on disk only;
full native tags are hashed before packing and reconstructed for verification.
`BucketBytes` keeps its native queue/record count, so RAM and chunk counts stay
comparable. Extra CPU packing/hash work is unknown until measured. The final
codeword and preprocessed source format do not change.

The [94476 representative run](../experiments/streaming-disk-scale/report.md#verified-result-94476)
passed; s10 reuse work fell 16→8 MiB, while profiled mean encoding grew CPU
1.437→5.301 seconds / GPU0.500→4.708 seconds on HPC NFS, dominated by output.
Byte records project another 8→4 MiB whole-work reduction at s10 but cannot alone
shrink the native 8-byte transform-file peak at s17/18. Native-width arithmetic
will remain separate from any future byte field-storage codec. See the
[byte-record experiment](../experiments/streaming-byte-records/report.md) for precise
I/O/RAM/provenance limits. No packing mode is automatically selected.

### Optional temporary-field packing

`-disk-mode reuse -record-packing byte -field-packing byte` selects an optional,
small-case validated field-storage prototype (library `FieldPacking="byte"`).
The shared private-file view exposes native bytes to unchanged CPU/CUDA arithmetic
and stores ceil(2s/8)-byte slots, checking range, padding, alignment and physical
region overlap. Immutable preprocessing and the final packed codeword stay unchanged.
Native/empty is the default. Byte fields require reuse; combine byte records to
remove the output-log peak too. All choices remain explicit and bound to recovery.

The adapter reserves an extra native tile for conversion; CPU pack/unpack and
per-I/O allocations may cost runtime. Source read formats, native host queues and
device transfers do not shrink. Successful byte counters describe serialized
payload; call counts exclude filesystem metadata. At s10, the projection is 4→3 MiB
working payload with about 4 MiB extra principal host scratch for a 4 MiB tile.
At s17/18, joint byte field/record work projects80/384 GiB, still unmeasured.
[Validation plan and scope](../experiments/streaming-byte-fields/report.md).

[94477](../experiments/streaming-byte-records/report.md#verified-result-94477) already
validated byte records/native fields at 4 MiB s10 work versus 8 MiB native records,
with roughly unchanged 5.4-second CPU /4.3-second GPU encoding on profiled HPC NFS.
Dense packing, metadata-call optimization and larger runs remain subsequent,
measurement-driven decisions; no faster or cost-free field mode is claimed.

The field view subsequently passed [94478](../experiments/streaming-byte-fields/report.md#verified-result-94478),
including scalar references and wide CPU/CUDA transforms. At s10, measured work
fell 4→3 MiB and matched mean encoding rose CPU 5.408→6.265 seconds / GPU 4.366→5.305
seconds, with 4 MiB more principal conversion scratch. Full-size latency/support
remains unmeasured. Next compare the existing `Output.BucketBytes` setting for
metadata/call reduction ([resource trade-off](../experiments/streaming-output-chunks/report.md));
dense packing remains deferred until the runtime bottleneck is better addressed.

The chunk setting then [passed 94479](../experiments/streaming-output-chunks/report.md#verified-result-94479):
s10 mean encoding CPU 6.273→2.809 seconds / GPU 5.344→1.827 seconds, work 3 MiB
unchanged, output file calls 8560→1398. Queues grow 1→8 MiB but FFT remains the
principal phase maximum; sampled RSS is not proof of no memory increase.
Next [s13 complete validation](../experiments/streaming-disk-s13/report.md) reuses
retained reference data and compares explicit tag/queue batching. Its native
fields already occupy4-byte slots, so select native fields and byte records;
prototype work 256 MiB and host 26.133/59.695 MiB are header-only projections until
that job is checked. Dense packing stays conditional; standard remains default.

Complete s13 disk saving [passed 94480](../experiments/streaming-disk-s13/report.md#verified-result-94480):
work 256 MiB, batched156.073-second CPU /55.299-second GPU encoding, sampled
RSS85.609/205.457 MiB and unchanged 16.257 MiB owned GPU, matching retained output.
The batched principal host plan 59.695 MiB remains separate from RSS. Next GPU-only
[s14 trial](../experiments/streaming-disk-s14-gpu/report.md) borrows original verified
code read-only and counts all newly allocated files under existing guards; it
projects 1 GiB work and does not authorize the deferred longer CPU deadline.

GPU s14 then [passed 94483](../experiments/streaming-disk-s14-gpu/report.md#verified-result-94483):
278.886-second encoding, sampled RSS780.992 MiB, owned GPU 256.444 MiB and 1 GiB
work, retained 448 MiB canonical output/recovery matched. Original code was borrowed
read-only, no reference regenerated. Next compare fewer/larger buckets with
identical total queues and 4-byte slots ([plan](../experiments/streaming-s14-buckets/report.md));
root capacities/runtime remain explicit. CPU s14 longer deadline and older standard
layout budgets remain unapproved. No full-size/laptop/SSD/physical-peak inference.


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


### Bounded Taylor batch candidate

The file executor's packed Taylor path can explicitly reuse more of the tile
already admitted by its host/device plan, up to2^24 words. The default retains
the validated min(tile,2^20) limit.
CPU and optional CUDA share this schedule. Coalesced reads remain limited by their
existing staging buffer; multi-rank transfers retain their2^20-word cap. This
adds no planned buffers, changes no representation and introduces no new CLI mode.
[Larger-batch validation](../experiments/streaming-taylor-batches/report.md#verified-result-94754)
passed correctness with mixed performance; full encoding timings remain tied to
the measured source revisions.
Do not infer a full encoding speedup until the candidate passes comparison and
integration measurement. Existing resident paths and explicit disk-saving modes
retain their role.


### Explicit Taylor batch tuning

`StreamingTileOptions.TaylorWords` controls the maximum target/source snapshot
words for that transform, independently of s and CPU/CUDA backend. Zero (or an
omitted JSON field) retains the validated smaller limit. A positive value must
fit the admitted tile and remain at most2^24; coalesced reads must also fit their
existing staging buffer. Planning rejects larger values before work. This changes
only batch granularity, not arithmetic or serialization, and allocates no new
planned buffers. Larger batches are experimental: fewer calls did not produce
uniform CPU/wide-GPU gains in94754.

For an already admitted64-MiB tile with four-byte slots, explicitly select the
candidate for both transforms:

```go
options.Prefix.TaylorWords = 1 << 24
options.Full.TaylorWords = 1 << 24
```

The CLI uses the same `TaylorWords` field inside each recipe's `options.Prefix`
and `options.Full`; omit it to keep the default. For eight-byte slots a64-MiB tile
can hold at most2^23 words. [Full s16 comparison](../experiments/streaming-s16-batches/report.md)
measures complete encoding with2^20 and2^24 explicitly; no general speedup is claimed.


The complete s16 pair94755 passed independent audit94768 and reported larger
batches15.3% slower,with identical planned/device allocations and data bytes. Unchanged phases also slowed, so causality is not isolated. Keep zero/
default small batches; larger TaylorWords is experimental, not a recommended
speedup. [Independently verified measurements](../experiments/streaming-s16-batches/report.md#verified-result-94755-audit-94768).


## Runtime optimization and native file I/O

The [optimization plan](streaming-optimization.md) defines current goals, resource
trade-offs and acceptance gates. The shared file executor uses bulk native-byte
operations on little-endian hosts for native-width temporary fields and code-file
reads. Writes synchronously borrow pointer-free word storage; reads retain the
admitted byte staging and only copy after a complete successful read. This
preserves short/error-read destinations, file/region bounds and counters.
Big-endian hosts use explicit little-endian scalar conversion. Five-byte compact
fields keep their separate validated codec, including padding checks. No new
public option, buffer, artifact/output format, arithmetic or GPU requirement.
[Bounded native-I/O comparison94775 passed](../experiments/streaming-native-io/report.md#verified-result94775);
full-size benefit and s18 support remain unmeasured. [Source-read comparison94776](../experiments/streaming-taylor-sources/report.md#verified-result94776)
saved bytes with mixed complete times; coalescing stays explicit/optional.
The [row/product fusion prototype94777](../experiments/streaming-rows-product/report.md#verified-result94777)
passed with mixed timing and remains private. [GPU complete blocks](../experiments/streaming-gpu-blocks/report.md#verified-result94797)
are integrated as explicit `GPUBlocks`;the default still keeps CPU fused blocks.
Row/product fusion remains private. [Current selections and evidence](#optional-modes-and-experiment-selection).


## Explicit GPU fused Taylor blocks

With `Backend: "cuda"`,set `GPUBlocks: true` in `StreamingClientOptions` or the
CLI recipe `options` to execute both prefix/full fused Taylor blocks on GPU:

```json
{"Backend":"cuda","GPUBlocks":true}
```

These two fields are an excerpt;keep the explicit plugin/device,memory and
scheduling options from a complete recipe. False/omitted keeps CPU fused blocks
and is omitted from saved JSON to preserve older recipe identities. CPU backend
rejects true. No code parameters,arithmetic,storage format,principal buffer plan
or tight-output layout change. Selection is included in managed source/options
binding;recovery verifies the same choice without loading CUDA. An older plugin
missing the optional block API errors when selected;there is no silent fallback.

[Bounded94797 validation](../experiments/streaming-gpu-blocks/report.md#verified-result94797)
passed CPU parity/global36 metadata/memcheck and improved complete hybrid
transforms,but adds one complete block upload and download per callback.
[Complete client94838](../experiments/streaming-client-blocks/report.md#verified-result94838)
and [full s16 pair94839/audit94855](../experiments/streaming-s16-blocks/report.md#verified-result94839-after-audit94855)
passed. Full s16 time fell21.9% in its matched pair without extra owned buffers;
full s17 run94900 passed independent audit94938 (6 h3 min35 s,1.352 GiB sampled RSS,259.138 MiB owned GPU). CPU remains fully supported
without CUDA and GPUBlocks remains explicitly selected.


Latest full wide-field status: [s17 run94900 independently verified by94938](../experiments/streaming-s17-gpu/report.md#independently-verified94900-after-audit94938).
Native GPU blocks/reuse/byte records were exercised;five-byte fields and other
optional combinations remain at their separately linked evidence levels.


## Explicit experimental vector layout

`StreamingClientOptions.VectorLayout` accepts `"native"` or `"scalar"`;empty keeps
scalar behavior and is omitted from JSON for old source-binding compatibility.
CLI `-vector-layout native` overrides a recipe;`-vector-layout scalar` retains the
original packing. Native layout uses the existing checked C++ transpose for both
CPU and CUDA prefix/full vector tiles;it does not change arithmetic,representation,
GPU transfers or principal buffers. It may add native thread overhead and is not
a universal speedup. Ordinary builds can plan/recover an explicitly selected layout
without loading native/CUDA libraries. The selection participates in managed
source/options binding. [Complete CPU/GPU client validation](../experiments/streaming-client-layout/report.md)
passed94954 on both backends,including independent output and ordinary recovery.
Small complete times showed no gain;[wide bounded evidence94948](../experiments/streaming-native-layout/report.md#verified-result94948)
is not full-size performance support. Scalar is still the default.


[Verified complete layout client94954](../experiments/streaming-client-layout/report.md#verified-result94954)
is a correctness/integration checkpoint,not wide-size performance support. Keep
scalar/full clearing/synchronous defaults. Full compact/coalesced CPU94945/audit95009
and GPU94946/audit94972 are independently verified. Use their retained full profiles;
do not multiply component gains
or add another small sweep.


Latest full compact/coalesced GPU result is [independently verified94946/audit94972](../experiments/streaming-s17-candidate/report.md#independently-verified-gpu94946-after-audit94972):
7 h0 min7 s encoding,80 GiB work,2.320 GiB sampled RSS,259.138 MiB owned GPU,
34 GiB tight output. Relative native/packed baseline:37.5% less working disk,
15.55% longer observed encoding. [Verified CPU94945 result](../experiments/streaming-s17-candidate/report.md#independently-verified-cpu94945-after-audit95009)
took20 h38 min1 s,2.205 GiB sampled RSS,zero GPUs and80 GiB work;independent CPU
audit95009 passed. Candidate remains provisional pending a configuration decision;
checksum verification is not automatic default promotion.

[Actual-width vector phase97032](../experiments/streaming-vector-phase/report.md#verified-result97032)
now shows host rearrangement dominates aggregate selected GPU vector-phase time.
The [new matched native-layout probe](../experiments/streaming-vector-layout/report.md)
passed97034 with arithmetic/codec fixed at real s17/s18 lengths:all64-MiB
phase cases improve,but most8-MiB cases regress. This closes a geometry gap in
earlier shorter-vector screens. Keep scalar for small batches;native remains an
explicit option,with no global default promotion. [Evidence and batch limits](../experiments/streaming-vector-layout/report.md#verified-result97034).

## Memory-budget schedules

`HostBufferLimit` is a principal-buffer admission limit, not a total-RAM limit and
not an automatic tile-size setting. `PlanStreamingClientMemory(h, options)` lists
explicit schedules that fit the supplied host/device budgets. Entry0 preserves
`PlanStreamingClient(h, options)`. Later entries grow tiles, with separate
unchanged-fusion and additional-local-fusion variants. At the first joint-growth limit, feasible single-phase increases are also offered.
This bounded family is not an exhaustive search. Workers, transpose edges,
output queues, TaylorWords, storage packing and backend stay fixed; disabled
fusion stays disabled. All schedules use the same encoder. The list is ordered
by tile size, **not measured runtime**; larger is not necessarily faster.

```go
plans, err := liftrs.PlanStreamingClientMemory(h, options)
if err != nil { /* invalid baseline or budget; report before allocating */ }
// Inspect each plan's Options and resource ledger, then benchmark explicit choices.
// Calling EncodeStreamingClient(files, plans[i].Options, notice) uses the normal executor.
```

The CLI can print this list in an ordinary Go build:

```sh
pir-encode -config recipe.json -memory-plans
```

It reads only the header, reports `mode: "memory-plans"` and
`header_only_unverified: true`, and creates no session/profile or backend. The
`memory_plans` array contains complete resource plans and Options. Explicitly copy
one chosen Options object into the recipe's `options` for a fresh normal encoding;
no candidate is executed automatically. Increasing the recipe's `HostBufferLimit`
permits more choices, but does not itself enlarge execution buffers. Leave room
for runtime, allocator retention, file cache and CUDA context beyond planned bytes.

Current validated numerical baselines use64-MiB tiles. Planning at s17 under a
2-GiB principal cap admits up to256-MiB tiles (~1.364 GiB planned host), and4/8/16
GiB caps admit512/1024/2048-MiB tiles (~2.681/5.314/10.579 GiB planned host).
Those are capacity estimates, not measured RSS, faster schedules or new experiment
admission. The current512-MiB GPU cap stops joint growth at64-MiB tiles: both prefix/full
owners coexist, and128-MiB tiles for both need576 MiB including reserve. The
planner also offers128/64-MiB and64/128-MiB phase combinations (448 MiB each).
Host/device geometry is coupled within each phase; RAM alone does not remove
the device limit.

[Current shared spectrum plan](streaming-optimization.md#ramruntime-spectrum-immediate-implementation-plan-stream-079)
and [reproducible capacity/complete-client validation](../experiments/streaming-memory-client/report.md).
The first execution gate is a small real CPU/GPU client; full s17/18 timings at
larger RAM budgets remain unknown. This does not merge the resident and file-backed
implementations or integrate remote output upload. Larger tiles retain the same
large intermediate file capacity; final output streaming alone cannot remove it.


[Complete memory-schedule validation95011 passed](../experiments/streaming-memory-client/report.md#verified-result95011)
on CPU-only and GPU-assisted genuine s10. Larger tiles/fusion lowered CPU encoding
5.5–6.7% with6 MiB more planned host buffers;GPU timing was near-flat with4 MiB
more owned device memory. This verifies selecting returned plans,output/source
binding and ordinary recovery,not a full s17/18 speedup or fastest-policy/default.
The next comparison uses representative wide fields within existing job limits.

## Vector batches independent of storage tiles

`Prefix.VectorWords` and `Full.VectorWords` limit how many native field values are
packed and sent to a vector callback at once. Zero/omitted keeps the full storage
tile, preserving previous behavior and recipe identity. A positive limit must fit
the tile and hold a complete row or column; planning rejects invalid bounds before
execution. Workers, file I/O batches, fusion, source coordinates and output packing
are unchanged. Both CPU/GPU executors and the spectrum-product shortcut share it.

For s17/18,8388608 native eight-byte values correspond to64 MiB:

```sh
pir-encode -config recipe.json -dry-run -vector-words 8388608
# After reviewing the normal resource plan, use a fresh destination for encoding:
pir-encode -config recipe.json -vector-words 8388608
```

The flag overrides both phases;explicit `-vector-words 0` resets a recipe limit.
The JSON/API fields permit different prefix/full limits. These are native values,
not five-byte disk slots or bits. The shared memory planner preserves an explicit
limit while growing storage tiles/fusion,so extra RAM does not have to enlarge the
vector packing working set. `-memory-plans` can preview the resulting schedules.

[Wide comparison95013](../experiments/streaming-memory-width/report.md#verified-result95013)
found128-MiB tiles slower despite stable backend callback time;host vector-phase
work increased. [Verified bounded CPU/GPU limit comparison95028](../experiments/streaming-vector-limit/report.md#verified-result95028)
measured2.18%/5.67% lower means than baseline;this is not full encoding validation. Smaller batches add callback calls and can
also hurt runtime;default remains zero. Conservative principal/device plans and
file capacity do not shrink;no extra principal buffer or data pass is added.
Do not infer RAM savings or a full-encoding speedup before measurement. Ordinary
planning/recovery remains CUDA independent and includes the nonzero limit in source
binding;changing it cannot reuse a differently configured completed session.


The prepared [full s16 comparison](../experiments/streaming-memory-s16/report.md)
is deferred in favor of the [RAM-retention/cost-model work](streaming-optimization.md#ram-budget-driven-execution-stream-083).

## Retaining intermediate data in RAM

`Prefix.ResidentBytes` and `Full.ResidentBytes` retain that many **serialized
bytes** of a private in-place FFT working region across its stages. The effective
capacity is clamped to the stored region size. CLI `-resident-bytes` overrides
both; explicit zero resets a recipe. For example, with a recipe already selecting
`DiskMode: "reuse"` and adequate host buffer headroom:

```sh
pir-encode -config recipe.json -dry-run -resident-bytes 268435456
pir-encode -config recipe.json -resident-bytes 268435456
```

This selects up to256 MiB extra principal RAM for each transform, including packed
five-byte storage when selected. The phases execute separately; this is not256 MiB
per concurrent worker. Planning rejects nonzero retention without in-place/reuse
storage or insufficient host buffer capacity. Tile/fusion/vector settings and
CPU/GPU selection remain independent; GPU allocations do not increase. Nonzero
options are included in source binding. Defaults/omitted JSON remain unchanged.

The executor preloads the region prefix once, serves its reads/writes in RAM, and
flushes dirty bytes before returning, including an error return. An unsuccessful
flush is an error and cannot publish a valid result. It currently does not retain
state between transforms, eliminate backing-file extents, add crash recovery or
remove field conversion. Extra copies/synchronization and initial load/final flush
may outweigh the saved I/O, so this is explicit and not automatically selected.
The planner charges the effective capacity in addition to existing phase buffers;
runtime/GC retention, queues and OS file cache require further headroom. It is not
a hard total-RSS limit or a claim that more retained RAM always improves runtime.

`StreamingIOStats.Resident` is present only when used. It records peak
`ResidentBytes`, summed cache-served bytes, backing `Read/WriteCalls/Bytes`, preload
`LoadBytes` and final `FlushBytes`, plus load/flush durations. Backing requests may
hit the OS page cache; these counters are not physical disk measurements. Logical
I/O counters keep their old meaning. Complete execution time includes preload/flush;
FFT phase durations do not. In aggregate statistics the resident fields cover only
cached FFT scopes, not unrelated source/pointwise/output I/O. Duration values in
raw JSON are nanoseconds. [Implementation and failure tests](../encoding/liftrs-shared/streaming_resident.go),
[CPU/GPU measurement plan](../experiments/streaming-resident-memory/report.md).

The goal is selection by predicted runtime under a client RAM limit. Today explicit
retention and feasible tile enumeration are implemented; the calibrated selector
and whole-pipeline resident lifetime are subsequent work.


### Retention candidates in memory planning

With `DiskMode: "reuse"`, `PlanStreamingClientMemory` / CLI `-memory-plans`
also offers retained intermediates for every tile/fusion schedule. Each phase's
maximum additional capacity is found through `PlanStreamingClient`; minimum,quarter,
half and all of that extra capacity are independently combined and revalidated.
Existing explicit retained bytes are a floor,duplicates are omitted and the
original baseline stays first. No payloads/backend are allocated. This can spend
additional RAM without enlarging vector batches or GPU buffers. Principal buffers
still need runtime/GC/page-cache headroom; more memory is not a fastest-plan rule.

[95050](../experiments/streaming-resident-memory/report.md#verified-result95050)
verified the cache and measured6.6% CPU/15.2% GPU-assisted lower bounded transform
means with20 MiB extra RAM. This does not rank full-client candidates. Calibration
of larger working regions and both arithmetic widths precedes runtime selection.
Explicit options/defaults remain available and no plan is selected automatically.


## Runtime ranking under a RAM allowance

`RankStreamingClientMemory(header, options, budget, estimate)` combines resource
admission and predicted runtime. `StreamingMemoryBudget.TotalBytes` is the user
allowance; `HeadroomBytes` is an explicit reservation for runtime/GC,queues and
file cache. The principal cap is their difference,also respecting a smaller
nonzero `options.HostBufferLimit` (zero derives it). Device limits and explicit
workers/backend/layout stay fixed. This is planning,not OS enforcement of RSS.

The supplied `StreamingRuntimeEstimator` receives each normal complete plan and
returns positive finite predicted seconds with calibration provenance. It must
include source verification,setup/load,encoding,output and persistence within a
documented boundary. For unsupported configurations return
`ErrStreamingRuntimeUncalibrated`. Other errors or malformed estimates reject
ranking. `Choices` are sorted by seconds,stable for ties; `Uncalibrated` counts
feasible plans that could not be ranked. An empty calibrated set stays empty.
The first choice is fastest only among calibrated members of the bounded family,
not every possible implementation. No numerical execution or CUDA initialization
occurs during ranking;default APIs/flags remain unchanged.

For example,with a deployment-calibrated callback `estimate`:

```go
ranking, err := liftrs.RankStreamingClientMemory(header, options,
    liftrs.StreamingMemoryBudget{TotalBytes: 16 << 30, HeadroomBytes: 4 << 30}, estimate)
// Handle err and an empty Choices list. Review Uncalibrated and model provenance
// before explicitly choosing ranking.Choices[0].Plan.Options for encoding.
```

The12-GiB difference in this example is a principal-buffer cap,not measured RSS
headroom for every deployment. `estimate` is caller supplied;the library does not
ship a validated full-size memory-dependent automatic cost model. Optional versioned CLI model loading
is described below. Component
curves95050/95052 alone cannot predict complete encoding. Existing full CPU/GPU
anchors validate admission/ranking without rerunning encoding at every point;
[offline policy checks and limitations](../experiments/streaming-runtime-ranking/report.md),
[implementation](../encoding/liftrs-shared/streaming_runtime.go).


## Complete-cost model and CLI selection

`StreamingRuntimeModel.Estimator(environment)` provides a versioned serializable
complete-cost estimator. Version1 boundary `api-total` sums fixed client overhead
and the current five FFT calls:two prefix forwards,one prefix inverse,one full
forward/inverse pair. Fixed cost includes source verification,setup,input/products,
output and publication;CLI startup/profile shutdown are outside this boundary.
Prefix/full curves contain `ResidentBytes`, `ForwardSeconds`, `InverseSeconds`,
including preload/dirty flush. Curves interpolate within their calibrated ranges;
other geometry/settings/workers/backends require separate cases. Headers and all
options except principal cap/retained capacities must match. Environment is an
explicit hardware/storage calibration identity,not automatic detection.

Models carry version,boundary,environment and cases;each case has `Header`,
`Options`, `FixedSeconds`, `Prefix`/`Full` curves, `Provenance` and `Uncertainty`.
Invalid curves,duplicate cases,nonfinite costs and missing provenance/uncertainty
fail validation. Compiled estimators snapshot their data. Model predictions are
not statistical bounds. [Exported schema and comments](../encoding/liftrs-shared/streaming_runtime_model.go),
[reproducible exporter/validation](../experiments/streaming-runtime-model/report.md).

```sh
pir-encode -config recipe.json -dry-run \
  -runtime-model runtime-model.json -runtime-environment 'my-hardware-calibration' \
  -ram-bytes 17179869184 -ram-headroom-bytes 4294967296
```

This selects under16 GiB total allowance minus4 GiB explicit headroom,and respects
any smaller recipe principal cap. Remove `-dry-run` to encode the selected plan.
All four model/RAM controls are explicit;`-memory-plans` cannot be combined.
Models are strict regular JSON files <=4 MiB;relative plugin paths resolve beside
the model. Dry planning initializes no backend and creates no output/profile.
Report `runtime_ranking` includes alternatives,predicted API seconds,uncertainty
and uncalibrated count. If no calibrated feasible configuration exists,the command
fails before execution;unknown costs never select a fallback automatically.
No-model recipes retain their previous behavior. Selection can change tile/fusion/
retention within the shared family;other configured settings/backend stay fixed.

Use the selected report's `Plan.Options` in a resolved recipe when resuming a
completed output,so later model changes cannot rerank its source binding. New
`Encoding.Coefficients.Transforms` records the five complete FFT durations in
seconds;aggregate phase durations remain Go nanoseconds. Old completed records
without clocks still recover. Headroom is caller supplied,not OS enforcement.
Small CPU/GPU composition/selection validation95580 passed;held-out API prediction
errors+1.36% CPU/−3.96% GPU. [Verified evidence](../experiments/streaming-runtime-model/report.md#verified-result95580).
Full-size memory-dependent curves remain unvalidated and full encoding estimates
remain unchanged.


### Independent phase retention and historical anchors

Prefix/full retention now vary independently over minimum/quarter/half/all extra
admitted capacities (up to16 combinations per existing tile schedule). Resource
validation and explicit floors still apply. The model can favor zero prefix
retention and more full-domain retention;the two phases execute separately.
This expands policy choices without changing arithmetic or making the largest
memory allocation a selection rule. Saved95580 models retain their selected
options/forecasts when replayed over the larger family.

For older complete measurements without component clocks,a case can instead
provide positive `APITotalSeconds`,with `FixedSeconds: 0` and empty prefix/full
curves. This exact anchor matches retained capacities too;only the host admission
cap is ignored. There is no retention/geometry/worker interpolation. A matching
complete measurement takes precedence over a composed forecast. Provenance and
uncertainty remain mandatory. [Exporter and full s16/s17 source measurements](../experiments/streaming-runtime-anchors/report.md).
These historical baseline costs do not establish a full-size memory/time curve,
new-code latency or support for the separate full-resident encoder in this planner.


## Persistent coefficient workspace

`ResidentScope: "pipeline"` / CLI `-resident-scope pipeline` retains one private
workspace cache across prefix preparation,all transforms/products and promotion.
It flushes once before output ordering. Empty/`transform` scope keeps the existing
per-transform load/flush behavior. Both CPU/GPU paths use the same storage logic.

```sh
pir-encode -config recipe.json -disk-mode reuse \
  -resident-scope pipeline -resident-bytes 268435456 -dry-run
```

This admits a256-MiB shared serialized cache when the full stored domain is large
enough. In pipeline mode its capacity is the maximum of requested Prefix/Full
ResidentBytes,clamped to the full stored domain;the shared pool can serve either
phase. It is not a smaller independent limit for each phase. `ResidentPoolBytes`
reports effective capacity,charged throughout principal host planning in addition
to the existing phase buffers/metadata. GPU memory and backing-file capacity are
unchanged. Runtime/GC/page-cache headroom remains additional;this is not hard RSS
control. Defaults stay transform-scoped until execution evidence justifies choosing
another fitting path. Explicit/manual modes remain available.

Preparation and promotion establish write-before-read for the private cached data,
so there is no initial load. Operand views borrow the same allocation. On success
`Resident.LoadBytes` is zero and `FlushBytes` is one retained extent;fully cached
coefficients need zero private backing reads and one final write. Those counters
cover the shared private workspace,not immutable preprocessing/input or physical
hardware traffic. Dirty flush errors prevent publication;failed work is not a
restart checkpoint. Output ordering currently consumes the final flushed file.

The default shared representation remains serialized; typed native RAM is an
explicit alternative below. Backing disk extents remain present. Stream adapters
remain subsequent work.
Independent per-transform JSON cost curves are rejected for this scope because
its lifetime and I/O differ;use calibrated pipeline anchors/custom models when
available. [Implementation/invariants and verified CPU/GPU component validation](../experiments/streaming-workspace/report.md).


### Typed native RAM values

`ResidentFormat: "native"` / `-resident-format native` requires pipeline scope and
retains arithmetic values in typed32/64-bit arrays. Empty/`serialized` retains the
serialized cache. This flag controls **RAM** representation; `FieldPacking` still
controls the backing file, and canonical output remains tightly packed.

```sh
pir-encode -config recipe.json -disk-mode reuse \
  -resident-scope pipeline -resident-format native \
  -resident-bytes 268435456 -dry-run
```

The shared allocation is the maximum requested retained bytes, rounded down to a
whole native word and clipped to N values. `ResidentPoolBytes` reports actual
bytes charged throughout host admission, in addition to buffers, metadata and
runtime headroom. Sub-word capacity retains no values. Same RAM can cover fewer
values: s18 uses8 RAM bytes versus5 packed backing bytes per value; matching cached
coverage costs60% more RAM. s16 uses4 bytes in either format. Cached operations use
typed copies and avoid packed conversion; uncached values still use checked codecs.
A bounded staging buffer serializes final cached values once before output ordering.
Final flush uses the full executor's `FieldCodec`:native encoding is honored;
Go/decode-only retains Go encoding. This host policy is shared by CPU/GPU paths.
The codec owner stays alive through flush. A conversion failure propagates before
publication and leaves partial work diagnostic. No extra payload buffer or change
to the8-versus5-byte cache trade-off is introduced. Successful native encode/decode
calls no longer allocate a diagnostic buffer;invalid inputs take a second validation
pass to preserve detailed errors. [Scope and checks](../experiments/streaming-workspace-codec/report.md).
Byte views validate field padding; callers cannot access stale backing bytes through
raw adapters. Write-before-read, flush-error propagation and backend independence
remain the same. No new unsafe casts or asynchronous ownership are introduced.

`Resident.CachedReadBytes`/`CachedWriteBytes` count avoided **serialized** bytes;
`ResidentBytes` counts actual RAM; `FlushBytes` counts serialized bytes written.
Thus native capacity need not equal flush bytes. Final flush and fsync belong inside
coefficient timings. Neither mode reduces backing-file extents yet. [Measured
serialized behavior](../experiments/streaming-workspace/report.md#verified-result95592)
includes a partial-cache CPU regression, so selection must account for coverage,
not assume more retention is faster. [Native comparison and limitations](../experiments/streaming-native-workspace/report.md).
95609 passed: full native coverage reduced coefficient time22.2% CPU/62.4% GPU
with33.3% extra cache RAM; partial coverage regressed. These are s10 coefficient
measurements, not complete latency or full-size projections. Flags preserve
alternatives and current defaults.


### Borrowing cached native tiles

`ResidentBorrow: true` / `-resident-borrow` requires native pipeline storage.
Existing fused Taylor and synchronous vector kernels can then update a whole
cached tile directly, avoiding the copies into/out of a word staging tile. Cache
capacity, principal buffers, file/device sizes and logical I/O are unchanged;
existing staging allocations remain available for fallback. Partially cached
operations, unfused Taylor windows, pointwise products, transposes and vector
read-ahead retain their existing staging paths. This is a bounded copy reduction,
not full-array kernel execution or an additional parallel worker strategy.

The callback borrows the slice only synchronously; it must not retain its pointer
or reenter the store. A mutex spans native/GPU completion. Backend output retains
field checks. Callback errors may leave diagnostic partial private data; errors
propagate and cannot publish output. `Resident.BorrowedCalls` and `BorrowedValues`
count successful borrowed updates; each value avoids two word-staging copies.
Cached byte counters continue to count avoided serialized bytes. Explicit
`-resident-borrow=false` or JSON false retains the native-copy reference, including
when overriding a recipe. CPU-only builds still need no CUDA.
[95611 CPU/GPU evidence](../experiments/streaming-borrowed-tiles/report.md#verified-result95611)
shows modest full-cache reductions1.3% CPU/0.6% GPU and partial regressions0.9%/
6.9%; these fixed-order component differences do not justify promotion.


### Reused vector packing buffer

The file executor now allocates its existing interleaving tile once per vector
stage and reuses it across storage batches. CPU/GPU callbacks, compute batch size,
cache coverage, I/O and admitted peak buffers are unchanged. This also applies to
read-ahead: only the main goroutine uses packing scratch; the reader has its own
byte/word staging and is joined before reuse or return. Each active prefix is fully
overwritten before callback use, so short final batches need no whole-buffer clear.
Callbacks remain synchronous and cannot retain the tile. Other distributed callers
keep allocation-per-call behavior through the existing wrapper.

Ordinary32/64-bit tests compare layouts, tails and errors and isolate16 transient
packing allocations versus zero with a supplied tile. That is an allocation count,
not a runtime claim. [CPU/GPU integration scope and resources](../experiments/streaming-vector-scratch/report.md).
No new user flag, retained domain data, numerical variant or larger-memory mode is
needed for this lifetime change. Storage and runtime/GC headroom remain required.


## CPU arithmetic policy

Use -cpu-arithmetic portable or -cpu-arithmetic clmul to override the recipe's
Options.CPUArithmetic. The ordinary native build supports per-owner selection;
no special CXX flags or CUDA are required for CPU-only execution. clmul requires
local CPU support and includes scalar shortcuts;portable retains the reference.
Empty preserves existing constructor/build policy. Query
StreamingCPUArithmeticAvailable before supplying a fast runtime-model variant.
Planning alone does not establish hardware availability. Model cases must match
the arithmetic option;unknown policies remain uncalibrated. No global mutable
switch or output-format change. [Evidence/integration status](../experiments/streaming-runtime-arithmetic/report.md).


The [Taylor union-source prototype](../experiments/streaming-taylor-union/report.md)
is now available through explicit per-transform client options and a CLI flag;
packed remains the configuration default. It reuses coalesced source geometry and arithmetic, with
small bounded map metadata instead of padded per-term source expansion. Existing
packed client paths/options remain unchanged. Actual CPU/GPU runtime measurements
must justify integration; [traffic counts96906](../experiments/streaming-taylor-transfer/report.md#verified-result96906)
only establish payload potential, not encoding acceleration or private-disk savings.


### Explicit Taylor snapshot selection

`StreamingTileOptions.TaylorSnapshot` selects `"packed"` (also the empty default)
or `"union"` independently for Prefix and Full. Union requires
`TaylorReads: "coalesced"`. It keeps each merged source interval once through the
native CPU/GPU update instead of expanding padded per-term slots. The scheduler,
source dependencies, arithmetic and canonical output stay shared. Ordinary CPU
builds require no CUDA; optional GPU plugins must export `pg_taylor_union`, with
an explicit unsupported error for older plugins.

For both transforms using a local recipe:

```sh
pir-encode -config client.json -taylor-reads coalesced -taylor-snapshot union
```

Use the per-transform JSON fields for mixed choices (for example union Prefix
and packed Full). `-taylor-snapshot packed` explicitly restores packed snapshots.
A dry run records the choice without loading CUDA or opening payload streams.
The RAM/runtime selector distinguishes snapshot modes in exact configuration keys;
packed measurements never silently price union. Existing forecast configurations
remain packed until supported complete component costs are imported.

[Window validation96918](../experiments/streaming-taylor-union/report.md#verified-result96918)
passed both backends and found lower aggregate assembly/update time, with small
absolute clocks and one GPU case regression. This is not a full encoding speedup.
[Coupled client validation96922](../experiments/streaming-union-client/report.md#verified-result96922)
passed byte-field I/O, cache handling, final flushes and tiny independent canonical
output on both backends. Taylor improves consistently; total timings include
transpose variation. Packed paths/defaults remain available.

Initially retain existing coalesced staging allocation/admission and batch limits
in both modes. Union adds at most 1 KiB transient map/kernel metadata within backend
reserves and reduces source copies/uploads; map validation/indexing adds work.
No host/device capacity saving, private-disk/output reduction or extra transforms
are claimed. Faster fitting validated alternatives and explicit memory constraints
remain required; this integration does not make union a library default.


The [conditional complete-cost configurations](encoding-budget-forecasts.md) now
include matched compact clmul/union choices and packed alternatives. They apply
an explicit fraction of measured Taylor gain to projected large geometry and
preserve zero/full sensitivities. Native-file union, portable CPU-union and s16
union complete costs remain unknown. Do not copy these HPC-specific prices to
unmeasured hardware or silently use packed cases for union. Library defaults and
explicit source/backend availability checks remain unchanged.


### Explicit private-field codec selection

`StreamingClientOptions.FieldCodec` accepts empty/`"go"` (default), `"native"`
(native decode and encode), or `"native-decode"` (native decode, Go encode).
Native choices require `FieldPacking: "byte"`. They select host conversion of
five-byte private **FFT intermediate words**, independently of CPU/GPU arithmetic.
Narrower fields keep their generic converter. Input artifacts, protocol field
representation, canonical output packing and output storage remain unchanged.
CUDA clients use the same host codec; no new GPU kernel/plugin symbol is needed.
CPU encoding does not acquire a CUDA dependency.

```sh
pir-encode -config client.json -disk-mode reuse -field-packing byte \
  -field-codec native-decode
```

Use `-field-codec go` to restore the default. The recipe's `Options.FieldCodec`
records the exact policy; dry-run planning and completed-output recovery need
neither a native backend nor CUDA. Fresh encoding uses the existing native client
build. Recovery binds the policy in source metadata, so changing it does not reuse
an incompatible run's statistics. Range/transform models keep codec keys separate;
existing Go prices never silently apply to a native choice.

[96926 measured both backends](../experiments/streaming-union-codec/report.md#verified-result96926).
Native conversion consistently reduced Taylor time, but neither policy won all
complete component cases and transpose timing varied. **Go remains default.**
Native options reuse the admitted buffers and add validation/cgo overhead; no new
principal RAM/device/disk allocation or full-size runtime saving is claimed.
The [focused integration gate96928 passed](../experiments/streaming-codec-client/report.md#verified-result96928):
shared factory, wide five-byte execution, independent canonical output, recovery,
flags and model keys on both CPU/GPU. All24 retained actual outputs also passed
ordinary Go-only recovery after the native/GPU process exited.
[97028](../experiments/streaming-codec-forecast/report.md#verified-result97028)
now supplies conditional codec forecasts with Go controls and zero/full transfer
sensitivities. Full-size codec benefit remains unmeasured; library defaults stay Go.


### Shared in-place private-tile transpose

The shared file stage transposes admitted square tiles, and shuffles complete rows
for2:1 rectangles. Its local opaque4/8-byte slot swaps now traverse32-by-32 blocks
instead of a strided byte loop. Both CPU-only and GPU-assisted paths use this
portable Go helper; no CUDA requirement,additional buffer/file extent,I/O call or
field transform is introduced. Slot bytes and canonical output remain identical.
File-region conversion still handles compact private fields;this does not pad the
encoded output. Failure still leaves private work partial and unsuitable as a
checkpoint. Existing memory admission and configurable backend/layout/cache options
remain unchanged. [Independent tests and paired validation](../experiments/streaming-square-transpose/report.md)
document verified97090 correctness and mixed complete coefficient timings;no
complete-runtime forecast gain is credited. Internal opt-in read/layout/write
clocks support a separate storage/conversion diagnostic. Ordinary CPU/GPU
encoding does not enable these clocks. Read/write observations include region
conversion/allocation and backing I/O;final fsync is measured separately.


### Reused conversion storage during private transpose

Compact private-field views now accept borrowed internal conversion buffers.
The shared transpose retains one buffer during its tile phase and a separate one
during row shuffling. Each is the size of that phase's largest existing transfer;
its maximum size replaces an earlier per-transfer allocation. Tile staging is not
held through the shuffle. Existing FFT conversion reserves and host/device/disk
admission remain unchanged; cumulative Go allocation and actual RSS are measured
separately. Native storage/workspaces retain their existing byte access.

Buffered and unbuffered field transfers share padding/range/alignment/short-I/O
checks, physical offsets and conversion. Source validation completes before backing
writes. Supplied staging is synchronous and disjoint from native data; no pointer
is retained by the field view. Both CPU/GPU client paths use the shared transpose,
without a new flag, arithmetic change, extra I/O or encoded-output padding.
[Paired validation and limitations](../experiments/streaming-transpose-buffer/report.md)
record verified97098 allocation savings and mixed complete coefficient timings.
Cumulative allocation falls81–82%;sampled numerical process-group RSS rises
455→477 MiB. Neither a full-size speedup nor lower actual RAM is established.


### Explicit in-place transpose readers

`StreamingTileOptions.TransposeReaders` controls how many tile rows may be read
in flight,independently for prefix/full transforms. Zero/one preserves serial
reads;2..16 enables the shared bounded pool for `DiskMode: "reuse"`. Out-of-place
concurrent settings are rejected. This is one CPU/GPU file executor with a reader
policy,not a separate numerical encoder. No CUDA requirement is introduced.

```go
options.DiskMode = "reuse"
options.Prefix.TransposeReaders = 4
options.Full.TransposeReaders = 16
plan, err := liftrs.PlanStreamingClient(header, options)
// plan.TransposeReadBytes is included in plan.EncodingHostBytes.
```

The local-file CLI accepts `-transpose-readers 4` for both transforms. An explicit
`-transpose-readers 0` resets a configured value. JSON/API keeps prefix/full choices
independent. Default settings stay serial;the current runtime models do not
silently inherit a price for new counts. Unknown counts/schedules require their
own calibration before automatic selection can rank them.

Each tile phase joins all disjoint-row reads before any paired-tile write. Field/
padding/extent/EOF checks are shared with serial access;failed batches drain and
join before returning. Full-square contiguous reads bypass the pool. Writes and
2:1 row shuffling remain serial. Native workspace/cache synchronization is retained
and may limit benefit. Device storage and logical I/O do not change.

Extra phase admission is`active*edge*storedWidth +64*edge +active*16 KiB`,covering
per-reader conversion,queues and a conservative metadata/stack reserve. At compact
2048-edge,four/16 readers reserve232/544 KiB. Prefix/full pool lifetimes are separate;
the reported peak is already in host admission. Actual RSS still needs runtime/
GC/OS headroom. [Implementation,evidence and paired validation](../experiments/streaming-transpose-readers/report.md)
distinguish measured I/O gains from pending complete CPU/GPU results. No universal
reader count or full-size runtime improvement is claimed.


### Generate a local-storage projection configuration

The[maintained configuration generator](../tools/encoding_config/README.md)
packages existing phase evidence for the range-client API,without a new benchmark:

```sh
python3 -B -m tools.encoding_config --s 18 --ram-gib 32 \
  --disk-gib 384 --backend cpu --output /tmp/my-local-config
```

Use `--backend both --cuda-path /trusted/plugin.so` to offer GPU as well. Load the
trusted JSON with the existing range-config API and compare offered backends using
`SelectStreamingRangeClient` and the manifest's environment. Code/message range
readers and the upload adapter remain caller-owned. This is a range-client config,
not a `pir-encode` local-file recipe. Ordinary CPU use needs no CUDA.

Local export offers serial/4/16 transpose readers with no extra application cache,
exact RAM/disk admission and a qualified transpose-only runtime hypothesis.97172
passes both numerical backends,native cache and the race check. Local configs now
optionally price serialized caches using explicit read/preparation/flush assumptions;
[RAM choices and limits](encoding-budget-forecasts.md#local-ram-selection-with-explicit-cache-costs). Use `--transpose-readers 0`
to pin serial or `4`/`16` to pin concurrency;`auto` offers all three to the existing
selector. `--reader-gain-transfer` exposes the explicit0..1 tile-read transfer
assumption(default0.5). Writes/layout and serial row shuffle get no concurrency gain.
Caller storage-state assumptions stay separate;no warmer scenario can win a ranking
against an advised-rate scenario merely by having more optimistic prices.

### Single selection and encoding entry point

`RunStreamingEncoding` composes the existing selector and streamed encoder into
one application call. Supply already verified range readers,the trusted configs
from the local generator(or matching calibration),current budgets,available compute,
a fresh private directory and the generic upload adapter. It does not choose a
cloud provider or construct/admit manifests on your behalf.

```go
result, err := liftrs.RunStreamingEncoding(liftrs.StreamingEncodingRequest{
    Code: codeRanges, Message: messageRanges,
    Configurations: configs, Environment: modelEnvironment,
    Budget: liftrs.StreamingRangeMemoryBudget{
        Memory: liftrs.StreamingMemoryBudget{
            TotalBytes: 32 << 30, HeadroomBytes: 7 << 30,
        },
        TransportBytes: 256 << 20,
        LocalFileBytes: 384 << 30, // Combined private work/output cap for s18.
    },
    Compute: liftrs.StreamingComputeAvailability{
        MaxCPUWorkers: 4,
        CUDA: hasGPU, CUDADeviceBytes: ownedDeviceBudget,
    },
    Directory: "/local/work/new-upload-001", // Parent exists;this path must be fresh.
    Upload: upload,
    OnSelected: func(s liftrs.StreamingEncodingSelection) error {
        return json.NewEncoder(logWriter).Encode(s)
    },
    Notice: progress,
})
```

`configs` are decoded trusted `StreamingRangeClientConfig` values,with matching
model environment;do not pass the config generator's manifest as a client config.
CPU-only applications set CUDA=false and need no plugin. If CUDA=true,the owned-device
budget must be positive and leave driver/context headroom outside it. CPU-worker
limits also apply to GPU host work. The function filters actual admitted device
buffers/reserves,not just a plugin path or a promise to allocate less. Compute
availability does not imply a price for an uncalibrated worker count or device.

Set `Preview: true` to inspect the same selection without creating workspace files,
reading source payloads or calling numerical backends/upload. Selection reports the
exact options,RAM/device/disk ledger,predicted seconds,provenance and uncertainty.
Unranked counts include unavailable-compute and unpriced candidates. The chosen
client retains compute/resource constraints for execution;it cannot later choose a
GPU disallowed during selection. This is fastest among the offered admitted priced
choices,not a universal hardware optimizer. No default encoder settings change.

On execution,the entry owns a fresh0700 directory and two0600 workfiles,closing and
retaining them on success/failure. It never deletes existing work or overwrites a
workspace. Readers and upload stay caller-owned. Random-access scratch remains
necessary despite streamed final output. Caller transport/manifest memory and
runtime/GC/OS/device-context headroom must be included in budgets separately.

Before execution,a selection/report/workspace error aborts a supplied unpublished
upload once. After delegation,the existing upload contract applies:Commit failure
may be ambiguous and must be reconciled by commit identity,not automatically
aborted or retried. Check `result.Encoding.Result.Committed` even if an error is
returned after local workfile closing. `SelectionSeconds` and outer `TotalSeconds`
include orchestration separately from the nested numerical/upload timings.

[Focused orchestration validation](../experiments/streaming-client-entry/report.md)
covers compute filtering,preview side effects,workspace ownership and publication.
It reuses the established CPU/GPU numerical kernels and generic transport contract;
no new full-size benchmark or additional GPU job is needed for this composition.
The local-config estimates retain HPC/phase-transfer limits. The generator offers
no-cache and serialized pipeline cache policies under an explicit cost hypothesis;
`--cache-policy off` retains no-cache only. With `auto`,the same memory planner
prices fitting extents and retains no-cache if caching is slower. Preparation and
final flush cost extra time;file extents remain allocated. This does not price
native caches,other workers or arbitrary client hardware. Read-cost transfer and
preparation/flush rates remain configurable;selected provenance names the hypothesis. `pir-encode` remains a local-file CLI;this entry is the streamed Go API.


### Worker choices under an execution cap

The local generator accepts `--cpu-workers 4|8|16` as the maximum admitted native
CPU workers (default4). `--worker-policy auto` offers every known count up to that
cap;`fixed` offers only the specified count. GPU keeps4 host workers. Example:

```sh
python3 -B -m tools.encoding_config --s 18 --ram-gib 32 \
  --disk-gib 384 --backend both --cuda-path /trusted/plugin.so \
  --cpu-workers 16 --worker-policy auto --worker-gain-transfer 0.5 \
  --output /tmp/client-worker-configs
```

Pass these trusted configs to `RunStreamingEncoding` with the actual
`Compute.MaxCPUWorkers` and CUDA availability/budget. Preview and returned-client
execution retain the same cap;16-core prices cannot authorize16 workers on a
four-core client. Direct selection callers must filter their offered compute.
The native worker limit does not set process-global Go scheduling or enforce an
OS CPU/RSS limit;runtime headroom and process limits remain caller-owned.

The shared planner charges the existing per-worker scratch:CPU4→16 adds24 MiB at
s17/48 MiB at s18,and can reduce cached bytes at fixed total RAM. More native threads
also need runtime/OS headroom. It introduces no extra full-domain buffer,CUDA
requirement for CPU-only clients,disk extent change or canonical-layout change.

Prices are conditional phase composition:97677 actual-width callback ratios apply
only to the existing clmul native-work floor;its Taylor response applies after
union/codec reductions. `--worker-gain-transfer` makes the fraction explicit
(default0.5,zero keeps four-worker prices). No transpose/layout/setup/output/
transport gain is inferred. GPU callback scaling stayed flat,so extra GPU host
workers are not offered as an optimization. Unknown hardware/counts remain unpriced.
[Method and selected costs](../experiments/streaming-local-config/report.md#worker-aware-selection-stream-137),
[current RAM/worker table](encoding-budget-forecasts.md#worker-aware-local-projections).
This adds no universal fastest-policy guarantee or full s18 validation.


## Portable component calibration

`CalibrateStreamingHardware(ctx, options)` collects bounded,explicit CPU/optional
CUDA service points;`cmd/pir-calibrate` provides the CLI. Require native C++ for
the probes;no CUDA library is opened unless explicitly supplied. Results include
shape,medians,output seals,host/device payload caps,skipped coverage and completion.
The caller persists partial results on error and owns CPU/resource admission.
Context is checked between synchronous callbacks;an external process deadline
is needed for a hard cutoff. File probes remove only their new temporary files.

The[profile adapter](../experiments/streaming-hardware-calibration/report.md) accepts
matching source/target profiles,retains exact resource admission,and generates
trusted configs for `RunStreamingEncoding`. Its inverse-worker interpolation is
bounded by measured points;different field/batch shapes and missing backend
coverage are rejected. Hardware phase/residual scaling is approximate and labeled;
input/output transport remains explicit. The fastest ranked option is conditional
on those prices and offered implementations,not a universal hardware guarantee.
[Laptop commands and pending acceptance](tasks/laptop-calibration.md) are separate
from HPC reference validation. GPU architectures require compatible local plugins;
no provider-specific upload API or new GPU runtime is introduced.


The[verified97901 HPC source profile](../experiments/streaming-hardware-calibration/runs/calibration-01/profile.json)
is available in Git. Its collector checks cover CPU1/4/16 and one H200 with four
host workers;ordinary metadata selection was checked separately from GPU kernel
execution. [Resources,clock boundaries and conditional replay](../experiments/streaming-hardware-calibration/report.md#verified-result97901)
are published. This closes the HPC calibration gate,not the deferred laptop test
or full s18 encoding. Use the same probe shape and a target profile for another
client;do not copy H200 execution prices into a consumer-GPU model unchanged.


Configuration generation is maintained in `tools/encoding_config`,including its
sealed model-data bundle and profile reference. The old experiment script is a
compatibility entry only. [Implementation boundaries](implementation.md) identify
the shared runtime/kernel/command paths and experimental benchmark adapters.
