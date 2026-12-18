# Verified range inputs and streamed output

`EncodeStreamingRanges` is the library transport boundary for mathematical
Lift-RS encoding on CPU or optional GPU. It uses the same coefficient/output
schedule as `EncodeStreamingClient`, with digest-checked range inputs and a
provisional upload sink. It retains two private random-access workfiles, but no
complete local preprocessing, packed input or encoded output copy.

**Status:**95770 passed small local/range CPU/GPU encoding, recovery and all
corruption/write/commit-failure checks; [verified evidence](../experiments/streaming-range-client/report.md#verified-result95770).
Optional HTTP range input passed real loopback CPU/GPU validation95786 and six
controlled chunk probes; [evidence and limits](../experiments/streaming-http-input/report.md#verified-result95786). No dedicated Hugging Face/cloud integration,
CLI transport wiring or storage-specific upload is included. Upload stays generic
until the user chooses storage.
This does not establish full-size remote performance, secret permutation/masking,
production security, unfinished-transform recovery or a new TRL milestone.
[Existing measured full-size CPU/GPU results](encoding-status.md) remain separate.

## Trusted inputs and bounded reads

A `StreamingRangeManifest` contains immutable `ObjectID`, complete `SHA256`,
`Bytes`, `ChunkBytes` and ordered chunk SHA256 values. The manifest must come
through a trusted channel: an untrusted replacement of both data and hashes is
not detected. Its complete digest and chunk list must describe the same verified
preprocessing artifact. `BuildStreamingRangeManifest` scans an exact byte stream
once against a trusted complete digest and emits chunks; it does not prove
polynomial identities or replace preprocessing verification. Delegate that scan
to the preprocessing publisher rather than repeat it on each client.

`NewStreamingRangeReader` wraps an application `io.ReaderAt`. It verifies a whole
chunk before returning any bytes from that chunk, keeps one cache, and copies the
trusted digests so later caller metadata edits cannot change them. A request
crossing a corrupt/short chunk can return a verified prefix and an error; callers
must honor both. The client aborts on such errors. Immutable version IDs, network
timeouts, authentication, retries and transport buffers belong to the adapter.
The library makes synchronous bounded requests; it does not fetch whole objects
or start hidden prefetch workers. Reader lifetime counters report requested
underlying payload, not network framing or physical network traffic.

`OpenStreamingCodeRanges` checks canonical header, resource caps, exact artifact
extent and P's constant through verified chunks. Section adapters check alignment
and every used base/extension field value before arithmetic. Unread portions are
not downloaded or validated by the client; their trusted publisher must verify
the complete artifact. Packed input uses the same window bounds, bit decoding
and final padding checks as the local-file API.

Reader retained payload is one chunk plus32 bytes per chunk for decoded digests.
For example, a1-TiB object with4-MiB chunks needs4 MiB cached data plus8 MiB digest
metadata. This is a capacity example, not a measured network workload. Manifest
construction reserves up to80 bytes per chunk for strings plus its data buffer.
Caller-retained manifests, network buffers, fixed small objects and runtime/OS
headroom are additional; release unnecessary manifest copies or include them in
headroom. Two input readers coexist and are both charged in the range plan.

## Planning and invocation

Fresh CPU builds need `liftrs_cpp`/cgo; GPU builds additionally need `liftrs_cuda`
and the explicit trusted CUDA plugin. Ordinary planning, manifest/range I/O and
validation tests need neither CUDA nor native code. Backend choice and all
existing layout/tile/cache options remain explicit.

```go
// codeBytes and inputBytes are bounded application ReaderAt adapters. upload
// implements StreamingUpload; work contains distinct empty caller-owned files.
codeReader, err := liftrs.NewStreamingRangeReader(codeBytes, codeManifest, readerBudget)
if err != nil { return err }
inputReader, err := liftrs.NewStreamingRangeReader(inputBytes, inputManifest, readerBudget)
if err != nil { return err }
code, err := liftrs.OpenStreamingCodeRanges(codeReader, codeLimits)
if err != nil { return err }
plan, err := liftrs.PlanStreamingRangeClient(code, inputReader, options)
if err != nil { return err }
_ = plan // Inspect HostBytes, LocalFileBytes and Numerical.DeviceBytes.
result, err := liftrs.EncodeStreamingRanges(code, inputReader, work, upload,
    implementationRevision, options, progress)
if err != nil { return err }
_ = result.Commit // Retain this receipt for publication reconciliation.
```

The `liftrs` import is `github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-shared`.
The example assumes supplied sources, manifest metadata, explicit options,
revision and resource limits; it does not hide a network implementation.

`StreamingRangePlan.HostBytes` adds both readers' cache/digest capacities to the
existing numerical host buffers and conservative1-MiB managed reserve. The sum
must fit `options.HostBufferLimit`; this is principal admission, not enforced RSS.
`LocalFileBytes` is the existing private workspace bound. `Numerical` retains the
local-file plan for comparison; its local input/artifact/output ledger does not
describe actual range-path storage. No extra local output spool or upload queue is
created. Disk reuse/byte fields and output records still determine workspace size.
Streaming cannot remove the FFT/sort intermediate data or make a full s18 disk
requirement disappear. GPU/device buffers and compute options are unchanged.

## Provisional upload and failure handling

`StreamingUpload.Write` borrows canonical tightly packed bytes synchronously.
The implementation must copy/send them before returning, use bounded transport
buffers, and keep the attempt invisible until `Commit`. The client checks write
counts and exact output extent; the existing packer computes the accepted-byte
SHA256. Commit binds that length/hash to both trusted manifest identities,
parameters, options and implementation revision. `ID` is the SHA256 of this
versioned commit record with ID empty, suitable for idempotent reconciliation.
A storage adapter must confirm durable bytes/metadata before returning success.

Before a commit attempt, numerical, source, resource or write failure invokes
`Abort`; abort failure is reported too. Once `Commit` has been attempted, its error
can mean that publication succeeded but the reply was lost. The client returns an
error and leaves the attempt for caller reconciliation using the saved commit; it
does not blindly abort a potentially committed object. It never sets `Committed`
until success is acknowledged. There is no automatic cloud retry/resume policy.

Workfiles must be distinct empty regular files and disjoint from all sources,
transport buffers/sinks and local caches. Generic `ReaderAt` cannot reveal inode
aliases, so the caller owns this invariant; content digests still reject changed
input bytes. No concurrent mutation/close or callback reentry is supported. Work
remains caller-owned after success/failure for cleanup/diagnostics; failed work is
not a restart checkpoint. Source construction/manifest generation and transport
setup are separate from encoding timing; range fetching/verification happens
inside the encoding stages. `CodeSourceStats`/`MessageSourceStats` are cumulative
reader counters including constructor access, not per-call deltas.

Next work is bounded HTTP range/upload adapters, deadline/version/fault checks and
representative transport measurements, then constraint selection with transport
cost and buffers included. Avoid full-size runs until they remove substantial
uncertainty; no full-size ETA is inferred from this small integration.


## HTTP range input

`NewHTTPRangeSource(ctx, client, url, HTTPRangeOptions{...})` provides the
`io.ReaderAt` input for `NewStreamingRangeReader`. Constructor performs no requests.
Set trusted `Bytes` from the manifest, `MaxRequestBytes` at least the cache chunk,
and a positive per-request `RequestTimeout`; parent context cancels encoding I/O.
Caller owns the HTTP client, transport pools/authentication/proxy policy and their
buffers. The source adds no payload buffer or retry/prefetch worker.

```go
source, err := liftrs.NewHTTPRangeSource(ctx, httpClient, immutableURL,
    liftrs.HTTPRangeOptions{
        Bytes: codeManifest.Bytes,
        MaxRequestBytes: codeManifest.ChunkBytes,
        RequestTimeout: 30 * time.Second,
        // ETag: `"origin-version"`, // Optional exact strong origin ETag.
    })
if err != nil { return err }
codeReader, err := liftrs.NewStreamingRangeReader(source, codeManifest, readerBudget)
```

The adapter requests one byte range with `Accept-Encoding: identity` and accepts
only206 with the exact start/end/complete object size. It rejects200 full-object
fallback without collecting that body, compressed/automatically decompressed
responses, duplicate/invalid range headers, wrong content length, short/trailing
body data and deadline/cancellation failures. Body reads use caller chunk storage
and at most one extra byte to detect trailing chunked content. Partial body data
on an error is never released by the verified-chunk layer.

Optional `ETag` must be one strong quoted value; it adds `If-Match` and requires
the same response ETag. Omit it when the immutable endpoint has no stable origin
ETag and rely on the trusted chunk digests. ETags do not replace those digests.
Redirects use caller policy with a ten-hop limit and no HTTPS downgrade. URL
userinfo/fragments are rejected; signed queries are supported and ordinary client
URL wrappers are removed from request errors to avoid logging signed queries.
Caller-supplied transport errors/policies remain caller responsibilities.

These policies use [HTTP range/conditional semantics](https://www.rfc-editor.org/rfc/rfc9110.html#section-14)
and [Go client/context behavior](https://pkg.go.dev/net/http#Client); requiring206
and refusing full-object fallback is this adapter's bounded-memory policy. Use
version-pinned trusted endpoints and a client with appropriate connection/header
limits. HTTP transport/TLS/socket buffers are extra to the range cache ledger.
No automatic retry, CDN-specific authentication or claimed public-Hub compatibility
has been validated. [Tests and loopback measurement scope](../experiments/streaming-http-input/report.md).

The user chose to keep uploads generic: `StreamingUpload` is retained without an
invented cloud commit protocol. After HTTP evidence, continue constraint-driven
selection with transport buffers/request latency/throughput and the existing
numerical costs included. No full-size benchmark at each memory point is needed.


## RAM and runtime selection

`RankStreamingRangeClientMemory` enumerates existing tile/fusion/cache plans for
up to16 explicit `StreamingClientOptions` variants. Supply only available CPU or
GPU configurations and their workers/device limits. It reserves runtime headroom,
caller HTTP/upload buffers (`TransportBytes`) and both reader caches/digest lists
before shared numerical search. `LocalFileBytes` optionally limits private work.
No domain-sized allocation or source I/O occurs while ranking. Source construction
already requires its admitted chunk/digest allocations; transport and retained
manifest copies must be budgeted separately. Budgets are planning limits, not OS
RSS or filesystem enforcement. Native shared pools count arithmetic-word RAM,
including when private file fields are byte-packed.

```go
budget := liftrs.StreamingRangeMemoryBudget{
    Memory: liftrs.StreamingMemoryBudget{TotalBytes: ramBytes, HeadroomBytes: runtimeReserve},
    TransportBytes: httpAndUploadReserve, LocalFileBytes: privateDiskLimit,
}
result, err := liftrs.EncodeStreamingRangesWithBudget(code, inputReader, work,
    upload, implementationRevision, availableVariants, budget, predictRangeCost, progress)
```

`predictRangeCost` returns complete range-client seconds with provenance, or
`ErrStreamingRuntimeUncalibrated` for unsupported hardware, code, options or
transport. No model-less automatic choice is made. Local API full-checksum/fsync
costs cannot silently stand in for lazy range verification and remote commit.
Predictions may use approximate component measurements with their limitations
stated. Ranking means best among admitted calibrated choices, not a global optimum.
Rejected variants and unknown-cost counts remain in the result. Explicit options
choose slower storage/borrowing modes; admission does not silently enable them.
Existing API/CLI defaults remain unchanged; this policy is currently a library API.

`InputFetchSeconds` measures only this encoding call's underlying reads and chunk
SHA checks (excluding earlier header/source construction). Cumulative
`CodeSourceStats`/`MessageSourceStats` include construction; `FetchTime` there is a
Go duration serialized in nanoseconds. `ProvisionalWriteSeconds` measures synchronous
sink `Write` calls; `CommitSeconds` measures commit. They are included in API
`TotalSeconds`, not added to it. The residual includes setup, arithmetic, private
I/O and packing. No asynchronous overlap is introduced. Avoid concurrent unrelated
use of the same readers when attributing their fetch time to one encoding.
Selection time is separate in `StreamingRangeBudgetResult`; its total includes
selection and execution. This makes future numerical/transport component models
possible without assuming all RAM points need complete benchmark runs.

[Bounded policy validation](../experiments/streaming-range-policy/report.md) replays
95786's exact s6 anchor configurations and executes low/high selections on both
backends. These anchors are profiled single samples, not a general performance
model. Full-size remote cost calibration, public endpoint measurements, storage-
specific upload, unfinished restart and secret permutation/masking remain open.


## Explicit component forecasts

`StreamingRangeRuntimeModel.Estimator(environment)` produces the callback for
`EncodeStreamingRangesWithBudget`. Its version1 boundary is `range-encode`:
backend setup + numerical/private-I/O/packing seconds + code fetch/verification +
message fetch/verification + provisional upload Writes + Commit. Source construction,
manifest production and selection remain separate. This does not import local
full-checksum/fsync anchors as network costs.

Each `StreamingRangeRuntimeCase` binds exact code/options and verification chunks,
with `LocalSeconds`,per-encoding `Code`/`Message`/`Upload` call and byte demand,
provenance and uncertainty. `StreamingRangeServiceCost` predicts
`Calls * CallSeconds + Bytes / BytesPerSecond`. Input rates must include chunk
verification; upload calls describe the client's sink interface,not automatically
HTTP requests. Services are synchronous; no overlap is assumed. The model also
requires explicit environment,transport provenance/uncertainty and commit seconds.
Models are immutable after compilation and do not probe hardware.

Zero throughput for required bytes returns `ErrStreamingRuntimeUncalibrated`.
Empty demand needs no throughput calibration. Incorrect ledgers,nonfinite costs,
invalid traffic/output extent and duplicate cases fail. Unknown options,chunk
sizes or cache capacities stay uncalibrated. Add measured or honestly projected
cases from component evidence; there is no requirement to benchmark every RAM
point or imply unlimited extrapolation. Runtime predictions remain neither bounds
nor evidence that sufficient memory is available.

```go
estimate, err := rangeModel.Estimator(calibratedEnvironment)
if err != nil { return err }
result, err := liftrs.EncodeStreamingRangesWithBudget(code, inputReader, work,
    upload, implementationRevision, availableVariants, budget, estimate, progress)
```

95805 passed selected execution on both backends; [results](../experiments/streaming-range-policy/report.md#verified-result95805).
[Offline model replay](../experiments/streaming-range-model/report.md) uses saved
s6 residuals and hypothetical transport rates,with constructor-counter overcount
explicit. No new GPU job,full-size remote timing,cloud protocol or default change.


`PlanStreamingRangeInputTraffic(plan)` supplies a constant-space cold-cache input
forecast from the numerical plan and verification chunks. It counts sequential
P/spectrum access,packed input and tail-padding check,whole-chunk rounding and
section-boundary cache reuse. It performs no input I/O or domain allocation.
Header construction remains separate; an already warm first chunk may reduce
fetches. Private FFT/workfile I/O does not become repeated source downloads.
Retries,failures,concurrent source use or future schedule changes require updated
traffic assumptions. Both backend plans and saved95805 counters validate the small
schedule; s16–s20 header arithmetic is not a full-size transfer measurement.
[Derivation,tests and limits](../experiments/streaming-range-model/report.md#analytical-input-traffic).

## Reusable client configuration

`StreamingRangeClientConfig` binds version1,implementation `Revision`,calibration
`Environment`,`Budget`,explicit compute/layout `Variants` and a range `Model`.
`NewStreamingRangeClient` snapshots the configuration; `ReadStreamingRangeClient`
loads exactly one strict JSON value with a caller1-byte–16-MiB limit. Unknown
fields,trailing values and oversized whitespace are rejected. This is trusted
application configuration:resolve trusted CUDA plugin paths before encoding.
No path rewriting,hardware probing,automatic backend fallback or I/O occurs while
loading. Ordinary builds do not need CUDA or native kernels for configuration/ranking.

```go
client, err := liftrs.ReadStreamingRangeClient(configReader, 1<<20)
if err != nil { return err }
ranking, err := client.Rank(code, inputReader)
if err != nil { return err }
// Inspect calibrated/unknown/rejected choices and exact host/device/work ledgers.
if len(ranking.Choices) == 0 { return fmt.Errorf("no fitting calibrated choice") }
result, err := client.Encode(code, inputReader, work, upload, progress)
```

Both methods use the same immutable budget/variants/model/revision. Execution
reuses `EncodeStreamingRangesWithBudget`; publication/abort/ambiguous commit
rules remain unchanged. Caller owns sources,two private workfiles,HTTP policies
and the generic upload implementation. Reader/manifest construction must already
fit the admitted memory;it is not retroactively made safe by ranking. Source
metadata or storage credentials are not embedded into this configuration.

JSON uses the exported Go field names,for example `Version`,`Environment`,
`Revision`,`Budget.Memory.TotalBytes`,`Budget.Memory.HeadroomBytes`,
`Budget.TransportBytes`,`Budget.LocalFileBytes`,`Variants`,`Model`.
Use `json.Marshal(StreamingRangeClientConfig{...})` to export the complete model
and explicit options,retaining their provenance and uncertainty. RAM/transport
budgets do not synthesize missing calibration. Detailed variant admission uses
the actual source header at Rank/Encode time;unsupported options/costs remain
visible. CLI `pir-encode` remains the separate local-file command;this application
API does not choose a cloud upload protocol or claim universally calibrated
consumer performance. [Implementation](../encoding/liftrs-shared/streaming_range_config.go),
[both-backend configuration checks](../encoding/liftrs-shared/streaming_range_config_test.go).


## Component calibration boundaries

`StreamingTransformCalibration.Estimator(environment)` provides an independent
serialized-cache FFT estimate at an exact `StreamingTransformShape`,RAM capacity
and direction. Boundary is `file-transform`:preload/final dirty flush/fsync included,
setup/oracle excluded. Shape pins canonical field,dimension,workers,backend,
representation,tile/vector/fusion/read options and in-place layout. No read-ahead,
persistent pipeline cache or native-word cache is modeled. It interpolates only
within measured cache capacities;unsupported shape/capacity remains uncalibrated.

[Verified CPU/GPU imports](../experiments/streaming-transform-calibration/report.md)
export six exact-geometry curves from95052/96202,with provenance,uncertainty and
held-out interpolation checks. They can supply applicable terms of a complete
forecast;they cannot replace `StreamingRangeRuntimeModel.LocalSeconds` by themselves.
Include every other numerical/setup/private-I/O/output term and the separate range
transport components exactly once. No domain/worker/backend extrapolation is
silently inferred,and these curves do not apply to a different cache lifetime.

## Retaining known fitting configurations

`SelectStreamingRangeClient` compares trusted calibrated configurations under the
current total RAM, headroom, transport reserve and private-disk limit. Supply only
available CPU/GPU, worker and device choices for the same explicit environment.
An application can retain configurations for several RAM allowances and codecs:

```go
client, ranking, err := liftrs.SelectStreamingRangeClient(
    code, message, configs, currentBudget, environment)
if err != nil {
    return err // No model-less fallback; inspect rejected/uncalibrated alternatives.
}
selected := ranking.Choices[0] // Original configuration index, exact plan and forecast.
_ = selected
result, err := client.Encode(code, message, work, upload, progress)
```

The returned client keeps the selected configuration's prior principal cap and
stricter old/current disk constraint. Current RAM/headroom/transport limits still
apply. Thus a faster known smaller-cache plan remains an option when a larger
allowance moves the bounded family's quarter/half/full cache points. Rank and
Encode reuse the same immutable settings. There is no source I/O, backend probe,
CUDA initialization or domain-array allocation during selection. Unknown model
keys remain unknown; invalid models remain errors. No output/upload contract or
numerical algorithm changes.

Compare1–16 configurations, each retaining the existing16-variant/128-cost-case
limits. Calibration/model/ranking metadata needs runtime headroom. The helper
selects the best forecast among supplied admitted calibrated families, not a
universal fastest hardware configuration. A smaller previous configuration must
still fit current reserves/source readers. Extra RAM is not automatically used
or assumed to help. This is an application API. The existing `pir-encode` CLI handles local-file
recipes; range transport/configuration selection is not wired to that CLI.
No new automatic API/CLI default.

[Implementation and CPU/GPU validation](../experiments/streaming-config-selection/report.md).
The [current RAM forecasts](encoding-budget-forecasts.md) distinguish per-budget
projections from retained-configuration selection and measured complete runs.


Configuration environments must also identify compatible calibration assumptions.
Do not rank a legacy50% native-share model beside a93% component-informed model
as if the lower price were a different implementation. The forecast generator
preserves legacy names for default assumptions and adds explicit scenario values
for changed native-share/cache/transfer assumptions. Compare modes within one
consistent scenario;retain alternative scenarios separately for uncertainty.


### Combined application entry point

`RunStreamingEncoding` accepts the already constructed verified code/message range
adapters,trusted configuration portfolio,current RAM/disk/compute constraints,
fresh private workspace and provisional upload. It composes existing selection
and Encode;this does not add a provider protocol or another mathematical pipeline.
[Usage and resource/ownership contracts](streaming-client.md#single-selection-and-encoding-entry-point).
Preview performs no payload/workspace/backend/upload I/O. Sources/manifests and
transport buffers must already be admitted by the caller. Selection-time errors
abort an unpublished supplied upload once;after delegation,the existing ambiguous
Commit behavior remains authoritative. No automatic retry or source/sink lifetime
ownership is introduced.
