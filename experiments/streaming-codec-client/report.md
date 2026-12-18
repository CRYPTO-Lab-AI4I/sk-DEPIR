# Explicit client codec integration

STREAM-116, December 17, 2026 (UTC). **Verified96928; CPU/GPU integration and ordinary recovery passed.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller regression](test_controller.py),
[CPU integration](../../encoding/liftrs-shared/streaming_codec_client_cpp_test.go),
[CPU/GPU gate](../../encoding/liftrs-shared/streaming_codec_client_gpu_test.go),
[ordinary plan/model/recovery checks](../../encoding/liftrs-shared/streaming_codec_policy_test.go),
[shared factory](../../encoding/liftrs-shared/streaming_backend_cpp.go).
Source revision, tool paths, exact commands, resource observations and immutable
source/plugin/payload seals are saved with submission and worker results.

## Decision and implementation

[96926](../streaming-union-codec/report.md#verified-result96926) passes24 CPU/GPU
coefficient cases. Native conversion consistently improves Taylor, but complete
rankings vary with unrelated transpose timing; neither native policy dominates.
Keep Go default and expose measured alternatives explicitly. Do not repeat that
performance study or a full database benchmark for a configuration/factory change.

Public `StreamingClientOptions.FieldCodec` and CLI `-field-codec` accept empty/go,
native-both (`native`) or native decode with Go encode (`native-decode`). Native
choices require byte private fields. They convert five-byte private FFT words on
the host, independently of CPU/GPU arithmetic; narrower fields retain generic
conversion. Input artifacts, field arithmetic, output ordering/packing and final
storage are unchanged. Both backends use one factory; the experiment no longer
has a separate policy implementation. Codec counters wrap production-selected
callbacks only, proving native execution without replacing the selected factory.

Range/transform models and source bindings distinguish codec policies. Existing
Go prices do not silently price native modes. Ordinary builds can plan and verify
completed output without native/CUDA initialization; fresh encoding retains its
existing native build requirements. CPU acquires no CUDA dependency and the codec
adds no GPU plugin symbol. [API/CLI usage](../../docs/streaming-client.md#explicit-private-field-codec-selection).
Forecast08 remains unchanged, with Go-codec prices and packed alternatives.

## Validation and timing boundaries

Six backend/policy groups: CPU/GPU × Go/native/native-decode. Each performs four
small canonical encodings covering independent packed/union Prefix/Full choices,
checks independent scalar-Go output and source policy, then verifies committed
output recovery without backend setup. These field4 cases use generic narrow
conversion: they test dispatch/binding/output, not five-byte execution.

Each group also performs six real-field17/18 synthetic coefficient cases at
2^8 elements, explicitly unfused, with zero and partial serialized/native caches.
They exercise actual five-byte conversion via the production factory and require
native decode/encode call proofs and independent coefficients/source preservation.
Native-decode must keep Go encoding. Cross-policy/backend hashes must match.
This complements narrow canonical checks; no full-size/canonical wide benchmark
or preprocessing artifact is claimed.

Retain source/input/commit/output files for all24 tiny canonical cases and all
wide fixture references. After the native/GPU process exits, an ordinary Go-only
process reopens those actual commits and verifies all24 outputs without backend
initialization. Separate pure-Go metadata fixtures check that changing a codec
invalidates binding and that planning/CLI/model validation require no native code.
A local plan test initially used a header helper supporting only s16–18 for s4;
replaced with the valid range-client fixture before any allocation.

The gate saves complete tiny API/encoding/recovery times and owned host/device
metadata, with sampled process RSS/resources from the controller. These are
validation costs, not estimates of large-size codec performance. Profiles cover
validation, setup, independent oracles and readback. The existing96926 component
clocks remain the performance evidence. No new gain is imported into forecasts.

## Memory/time costs and resources

Codecs borrow existing raw/word tiles and add no principal payload buffer, device
array, private I/O/disk layout, transforms or recomputation. Native conversion
adds cgo and validation work; decoder-only preserves the Go writer. Small callback/
policy metadata fits existing backend/runtime reserves. No lower RAM or universally
faster complete encoding is claimed. Default Go and faster fitting alternatives
remain available, as do exact memory constraints and representation flags.

Unchanged HPC admission: one node/one H200/four CPU cores,16 GiB requested RAM,
12 GiB process RSS guard/8 GiB Go soft cap,512 MiB owned device cap(context extra),
2 GiB new retained/4 GiB scratch,120 seconds gate work inside1200-second controller/
1800-second scheduler,no requeue. Tiny data and metadata project below16 MiB plus
binaries/profiles/source snapshot, well inside the storage cap. Existing reusable
caches/profiles remain intact. No full-size arrays or new GPU budget.

Expect roughly2–4 minutes after allocation,not a bound: similar single-build gates
used about90 seconds, mostly compilation. Shared guards/deadlines and source/path/
free-space/scheduler preflight remain. Each backend/policy case flushes counted
start/completion events and partial results; long builds retain resource observations
without claiming numerical progress. Native logging remains bounded. Submit then
yield, with no scheduler/log monitoring until completion notice.

```sh
python3 -B -m unittest discover -s experiments/streaming-codec-client -p test_controller.py
python3 -B experiments/streaming-codec-client/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-codec-client/slurm-%j.log experiments/streaming-codec-client/run.sbatch client-01 --revision <full-commit>
python3 -B experiments/streaming-codec-client/analyze.py
```

Expected results runs/client-01/; retained references/binaries at
.cache/liftrs/streaming-codec-client/client-01/. Freeze literal source before
submission. Check six groups,24 canonical/recovery records,36 wide coefficient
cases and codec calls, source/plugin/payload/profile seals, ordinary replay and
resource guards. No new performance sweep or full-size/default promotion.

## Submission96928

Submitted at revision `49abf6936f1905b125befc0cc4ffa7414a681c9f`.
[Receipt](submission.json), [submission preflight](submission-preflight.json),
[local checks](local-preflight.json), expected [results](runs/client-01/) and
[Slurm log](slurm-96928.log). All1534 selected source inputs were frozen and
required paths/tools/free storage/scheduler admission checked before submission.
Resources and timing boundaries are unchanged above. Ignored local notifier
registered; no scheduler or log monitoring after submission. Completion remains
unverified; ordinary replay of actual GPU outputs awaits saved job evidence.

## Verified result96928

[Analyzer](analyze.py) passes [saved evidence](runs/client-01/analysis.json),
[controller record](runs/client-01/results.json), [six groups](runs/client-01/cases.json),
[native/GPU checks](runs/client-01/codec-client.log) and
[ordinary Go replay](runs/client-01/ordinary-checks.log).
The receipt matches job96928 and frozen revision49abf693. All1534 source inputs,
300 retained payload files, binary/plugin and profile seals pass. All nine
controller commands exited0 and no guard fired.

| Check | Result |
|---|---|
| CPU/GPU × Go/native/native-decode | All six groups passed |
| Canonical output and in-process recovery | All24 passed independent Go reference |
| Real-field17/18 private coefficient/cache checks | All36 passed; native callback and Go-writer proofs passed |
| Subsequent ordinary Go-only replay | All24 actual retained commits passed without backend setup/device allocation |
| HPC allocation controller wall time |92.062 seconds |
| Numerical validation process sampled peak RSS |156.410 MiB |
| Largest command sampled peak RSS (build) |635.969 MiB |
| Maximum owned GPU allocation |6.144 MiB; CUDA context extra |

HPC resources: four CPU cores, one H200,16 GiB requested RAM; all existing guards
retained. RSS includes fixture/oracle/runtime work, not an isolated client budget.
Tiny API clocks include validation/setup and are not large-size speedup evidence.
The performance comparison remains96926. Explicit codec selection is now verified
on both backends; Go remains default, full-size codec timings remain unknown.
