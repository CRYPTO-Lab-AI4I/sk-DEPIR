# Native workspace flush codec

STREAM-134, December21,2026. The native RAM workspace now honors the full
executor's explicitly selected field codec during its final serialization.
CPU and GPU arithmetic use the same host flush. Serialized RAM and Go/decode-only
conversion remain available;no library defaults change.

[Runnable checks](check.sh),[saved final results](results/final/),
[ordinary policy/error test](../../encoding/liftrs-shared/streaming_workspace_codec_test.go),
[wide-field CPU coefficient oracle and benchmark](../../encoding/liftrs-shared/streaming_workspace_codec_cpp_test.go),
[GPU adapter check](../../encoding/liftrs-shared/streaming_workspace_codec_cuda_test.go),
[codec binding and allocation test](../../encoding/liftrs-cpp/field_codec_test.go).
Exact source hashes,base revision and commands are in [checks.json](results/checks.json).

## Change and resource trade-off

Previously native RAM always flushed through Go conversion,even when the caller
selected `FieldCodec: "native"`. The coefficient workspace now borrows the full
backend's codec until flush returns;no new owner,conversion kernel or data layout.
`native-decode` still uses Go encoding. Narrow/native-width fields keep the same
fallback. Conversion errors stop flush,retain dirty diagnostic work and prevent
successful publication. The existing bounded staging and serialized-byte counters
are unchanged;callback lifetime ends before the backend owner closes.

The first bounded check exposed a512-byte Go diagnostic allocation per successful
native encode/decode call. The binding now passes no diagnostic buffer on success.
Only failed validation is repeated with a diagnostic buffer. C++ validates all
inputs before mutation and cannot fail in its conversion loop;the caller must not
mutate borrowed buffers concurrently. Detailed errors and unchanged destinations
on rejection are preserved. No shared scratch pool,new C API or unsafe cast.
Malformed data therefore takes a second validation pass;valid encoding does not.

Principal cache RAM,device memory,transfer counts and backing/output extents stay
the same. Native RAM remains an explicit8-byte/value alternative to serialized
5-byte/value at s17/18 (+60% RAM for equal coverage). This change does not establish
that native caching wins at equal RAM or make an unpriced native cache selectable.

## Measured bounded host service

HPC `lnode02`,Intel Xeon Silver4516Y+,linux/amd64,Go1.27.3,GCC14.2.0,
GOMAXPROCS2,ordinary CPU host execution,no GPU allocation/context. Files are on
node-local `/tmp` XFS. The main forecast's Xeon6710E/H200 environment is different;
these measurements must not replace its clocks or imply consumer hardware costs.

Each benchmark retains2^20 native values (8 MiB),writes5 MiB using512-KiB staging,
and runs three timed flushes after Go's benchmark warmup. Allocation/population,
Sync and independent chunked Go readback are outside the timer. Every persisted
value is checked. Timing is conversion plus warm buffered WriteAt service,not cold
SSD durability,upload,whole coefficient time or full encoding. Fixed order and
three iterations are a bounded screen,not a statistical speedup guarantee.

| Field | Go flush | Native flush | Decode-only flush | Native vs Go observed |
|---|---|---|---|---|
|s17 /34 meaningful bits |1.663 ms |1.349 ms |1.689 ms |18.9% lower time |
|s18 /36 meaningful bits |1.637 ms |1.279 ms |1.651 ms |21.8% lower time |

All final policies allocate one524,288-byte staging buffer per flush. Successful
native codec calls allocate zero Go heap objects,checked independently.
[Initial screen](results/initial-flush.log) before the diagnostic fix allocated
17 objects/532,480 bytes per native flush;final service uses1 object/524,288 bytes.
This is reduced allocation churn,not an8-KiB reduction in required cache capacity.
No full-size runtime estimate is revised from this small host primitive.

## Validation and reproduction

```sh
module load gcc/14.2.0
experiments/streaming-workspace-codec/check.sh /tmp/workspace-codec-results
```

This invokes focused tests and the six host benchmarks,not scheduler jobs. Each
command has a29-second guard;the reported run uses warm build caches. A cold native
build may require a separately submitted build allocation under repository job
rules. During development one cold shared-library build reached that short guard;
the native codec tests had passed. Retrying the shared suite after compilation
caches were populated passed. This was not a numerical/guarded experiment failure.

- Ordinary policy/readback/error and existing workspace/borrow tests pass0.007 s.
- Native codec padding/range/overlap/allocation checks pass0.004 s.
- Wide-field CPU coefficients match the independent scalar convolution;selected
  codec calls,decode-only fallback and injected second-chunk flush failure pass.
- CUDA-tagged GPU adapter preserves the same codec pointer and decode-only policy.
  The combined shared suite passes0.115 s without creating a GPU context.
- Host benchmark plus independent persisted readback passes0.149 s.

**Actual GPU numerical encoding and complete CPU/GPU timings were not rerun.** The
changed flush is host-only;CPU checks exercise the actual native codec,while the
adapter check covers propagation to the GPU path. Existing numerical GPU codec
client96928 and native RAM/cache97172 remain references,not validation of a new
full-size timing. GPU arithmetic,transfers and canonical output construction are
unchanged. No GPU runtime gain is claimed from the CPU host benchmark.

No new profiling is claimed for a subsecond host service check;existing full and
component CPU profiles/preprocessing remain retained. Temporary5-MiB fixture files
are cheap benchmark scratch,not reusable preprocessing. The next performance step
should target a material unpriced native-RAM/compute choice rather than repeat full
encoding or revalidate every RAM allowance. Main status/RAM references are updated
with this limited result,without promoting native RAM or changing their forecasts.
