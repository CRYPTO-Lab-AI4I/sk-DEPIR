# Verified range inputs and streamed output

`EncodeStreamingRanges` is the library transport boundary for mathematical
Lift-RS encoding on CPU or optional GPU. It uses the same coefficient/output
schedule as `EncodeStreamingClient`, with digest-checked range inputs and a
provisional upload sink. It retains two private random-access workfiles, but no
complete local preprocessing, packed input or encoded output copy.

**Status:**95618 passed ordinary/race checks and local CPU/GPU fresh/recovery,
but the first range case was rejected before arithmetic by a remaining file-only
admission check. That check is corrected with a focused regression; range CPU/GPU
integration awaits **submitted95770**, the [bounded retry](../experiments/streaming-range-client/report.md#partial-result95618-and-correction).
There is no HTTP/Hugging Face/object-store adapter or CLI transport wiring yet.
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
