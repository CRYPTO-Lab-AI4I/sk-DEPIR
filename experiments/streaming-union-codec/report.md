# Existing field codecs on the union coefficient path

STREAM-115, December 17, 2026 (UTC). **Completed: passed96926.** See [verified results](#verified-result96926).
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller regression](test_controller.py),
[shared operator/oracle](../../encoding/liftrs-shared/streaming_coupled_profile_test.go),
[forced-unfused wide byte/cache checks](../../encoding/liftrs-shared/streaming_taylor_snapshot_cpp_test.go),
[existing codec adapter](../../encoding/liftrs-shared/streaming_backend_cpp.go),
[kernel/error/direction evidence94975/94979](../streaming-field-codec-choice/report.md#verified-result94979).
Exact source revision, commands, hardware, resource observations and immutable
source/plugin/payload seals are retained with the submission and worker results.

## Decision and scope

Union snapshots now pass actual coefficient I/O/cache validation96922 on both
backends. [Updated complete models](../streaming-complete-forecast/report.md#union-phase-selection-stream-114)
retain phase-specific uncertainty and fitting packed alternatives. Retained full
CPU/GPU profiles identify byte-field host work; the current coupled union profile
also contains Go decode/encode work. Profiles include setup/oracles, so their CPU
sample shares are not isolated wall-time fractions or a promised speedup.

Native codecs already passed kernel, representation, range/alias/error checks and
complete directional transform comparisons. Do not repeat their kernel sweep or
full database benchmarks. The missing question is their complete coupled effect
under the newly selected union/clmul schedule, with actual private I/O and pipeline
caching. Prior means were modest and backend-dependent; expected improvement may
be only a few percent. A bounded component gate is appropriate; no long full-size
allocation or public/default integration is justified in advance.

Compare three existing policies in one allocation: Go conversion; native decode
and encode; native decode with Go encode. The last choice remains relevant because
native encode adds a whole-input validation pass and had a slower isolated kernel,
while directional complete costs differed by backend. Codec selection exists only
in this experiment fixture. Reuse the established per-executor callbacks and
shared file/scheduler/operator, with no duplicated codec or arithmetic. Atomic
call counters prove native conversion is actually reached; decoder-only preserves
nil Encode and the existing Go writer. Counter overhead is inside native-mode
component timings, not treated as cost-free.

## Workload, correctness and timing

Real fields17/18, synthetic full2^22/prefix2^21 coefficient domains, deterministic
dense P/message and sparse degree-one extension G. Byte fields, union snapshots,
explicit per-owner clmul arithmetic, four workers, five transforms, zero and
serialized30%/16% pipeline cache. Both CPU/GPU, eight cases per policy,24 total.
Ordinary compile flags are identical in all three policies. No public client codec
flag, automatic default, layout or complete-model price changes before evidence.

All coefficients must match the independent portable FFT/Go multiplication oracle
and baseline complete file hashes. Logical reads/writes, device allocation and
cache load/flush controls must match. Native decode/encode counters distinguish
actual execution and the decoder-only fallback; field labels alone are insufficient.
Existing small direct-Go convolution, forced-unfused wide five-byte/private-cache
checks, source/error/padding tests and tiny canonical client output run first on
CPU/GPU. The public client still uses Go conversion; its canonical checks protect
unchanged behavior, while wide private fixtures exercise native conversion.

Timing includes private file reads/writes, validation, conversion, callbacks,
cache flush and final fsync. Setup, independent fixture/oracle construction and
final readback/hash are outside; setup is recorded separately. Profiles include
the entire numerical fixture, including excluded references. Preserve Taylor,
row, column, transpose and pointwise clocks rather than attributing total variation
to the codec. Fixed policy order, small synthetic geometry/sparse G and warm HPC
NFS limit extrapolation; no statistical interval, consumer or full-size ETA follows.
Top-level profile is the native-both mode; all three original profiles are retained.

## Memory/time and resource admission

All policies borrow the same admitted raw/word tiles and pipeline cache. No new
principal payload buffer, device allocation, source traffic, private-file/output
layout, transforms or recomputation. Native conversion adds cgo/validation overhead;
decoder-only retains the Go writer. Counters/closures are metadata-sized and covered
by runtime reserves. Neither lower memory nor faster complete encoding is assumed.
Keep Go and existing faster fitting alternatives until the measured trade-off is clear.

Unchanged HPC admission: one node/one H200/four CPU cores,16 GiB requested RAM,
12 GiB process RSS guard/8 GiB Go soft cap,512 MiB owned device cap(context extra),
2 GiB new retained/4 GiB scratch,450 seconds numerical per policy,1200 seconds
controller/1800 seconds scheduler,no requeue. Three policy payloads project about
902.4 MiB plus binaries/profiles,under the same2-GiB cap with headroom. Earlier
96893/96922 numerical modes used about97–114 seconds each; three modes plus builds,
quick checks and profiles project roughly6–12 minutes after allocation,not a bound.
The1200-second controller retains headroom without increasing scheduler resources.

Save each completed case/profile, retain reusable source/reference/work caches,
and emit timestamped counted phase/native progress plus resource observations.
Existing shared guards, deadlines and preflight patterns remain. No transfer-by-
transfer logs. Agent yields after submission; no scheduler/log monitoring.

```sh
python3 -B -m unittest discover -s experiments/streaming-union-codec -p test_controller.py
python3 -B experiments/streaming-union-codec/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-union-codec/slurm-%j.log experiments/streaming-union-codec/run.sbatch codec-01 --revision <full-commit>
python3 -B experiments/streaming-union-codec/analyze.py
```

Expected results runs/codec-01/; retained references/binaries at
.cache/liftrs/streaming-union-codec/codec-01/. Freeze literal source, check tools,
shared input/executable paths, fresh namespaces, free space and scheduler before
submission. GPU checks run at allocation start. On completion verify all three
mode seals/profiles and24 cases, then decide separately for CPU/GPU whether public
exposure is justified. No repeated full-size sweep is planned.


## Submitted96926

[Receipt](submission.json), [submission preflight](submission-preflight.json),
[local checks/source hashes](local-preflight.json). Frozen source
002d1ef08ab69ec03089cc6ef07925f854c0b0a5;1527 build inputs.
Results runs/codec-01/;log slurm-96926.log;cache as specified above. Source snapshot,
shared paths/tools,fresh namespaces,free space and scheduler preflight passed.
Native-both and decoder-only wide unfused/private-cache tests each passed0.033s,
including actual native-call/Go-writer fallback proofs and independent coefficients.
CUDA-free shared/CLI0.028/0.016s;two three-policy controller/selector/source-proof
regressions passed. GPU checks and24 timed cases remain allocation work.

The expanded three-policy summary initially reused a two-policy verifier through
shared function globals. A focused controller regression caught that mismatch
locally; comparison summaries now validate the complete three-policy shape once
and report each candidate against Go. No allocation spent on that defect.
Existing numerical/operator/codec implementations were not duplicated or changed.

Completion notifier registered locally/excluded from Git;registration valid,
delivery/wakeup not tested. No agent monitoring or result claim yet. After notice,
verify three binary/plugin/profile sets,all72 payload seals,24 complete cases and
actual codec calls. Attribute only supported phase effects,retain Go and faster
fitting alternatives,and decide CPU/GPU exposure separately before changing API
or complete-model prices.


## Verified result96926

[Analyzer](analyze.py), [analysis](runs/codec-01/analysis.json),
[raw cases](runs/codec-01/cases.json), [controller](runs/codec-01/results.json),
[Slurm log](slurm-96926.log). Frozen source
002d1ef08ab69ec03089cc6ef07925f854c0b0a5:1527 source inputs,three binaries/plugins,
all profiles and72 payloads(902.400 MiB) verified. All33 controller commands exited
zero/no guard. All24 CPU/GPU coefficient/hash/logical-I/O/cache/device controls,
actual native decode/encode and Go-encode fallback proofs passed. Quick independent
wide byte/private-cache and tiny canonical/source/error tests passed.

| Field / backend / cache | Go coefficient runtime | Native both | Native decode + Go encode |
|---|---|---|---|
|s17 / CPU /0% |13.370 s |13.394 s(+0.2%) |13.379 s(+0.1%) |
|s17 / CPU /30% |11.882 s |11.855 s(−0.2%) |11.842 s(−0.3%) |
|s18 / CPU /0% |13.904 s |13.001 s(−6.5%) |13.153 s(−5.4%) |
|s18 / CPU /16% |11.966 s |11.997 s(+0.3%) |12.001 s(+0.3%) |
|s17 / GPU /0% |9.889 s |10.067 s(+1.8%) |9.952 s(+0.6%) |
|s17 / GPU /30% |6.790 s |6.934 s(+2.1%) |6.981 s(+2.8%) |
|s18 / GPU /0% |10.663 s |9.485 s(−11.1%) |9.571 s(−10.2%) |
|s18 / GPU /16% |10.201 s |9.471 s(−7.2%) |9.353 s(−8.3%) |

Taylor improves consistently: native both reduces it5.1–7.6% CPU/18.2–20.4% GPU;
decoder-only reduces it4.8–7.0% CPU/17.6–20.4% GPU. GPU row/column phases generally
improve too. Complete results include unrelated transpose variation: s17 GPU
transpose rises8.000→8.447/8.336 s without cache,offsetting the codec savings;
s18 no-cache transpose falls7.462→6.781/6.899 s CPU and8.728→7.848/7.912 s GPU,
contributing substantially to observed total gains. Do not assign those differences
to conversion or claim a universal complete winner. Neither policy dominates.

**Decision for both backends:** keep Go as default. Expose both measured native
choices only as explicit client options,with unknown full-size runtime and faster
fitting alternatives retained. [Focused integration gate](../streaming-codec-client/report.md)
checks the shared factory,configuration/model keys,wide private paths and canonical
output/recovery without repeating this24-case performance study. Forecast08 and
full-size tables receive no extra codec gain before applicable calibration.

Controller502.389 seconds(8 min22.389 s); numerical fixtures98.802/96.401/96.459
seconds for Go/native-both/decoder-only,including oracle/profiling work outside
listed component clocks. Sampled numerical RSS354.031/457.715/362.789 MiB;
maximum command RSS638.531 MiB during build. These are fixture/process values,
not isolated client memory. Owned GPU14.138 MiB in every policy,context extra.
Principal buffers,private file sizes,logical I/O and pipeline-cache controls match.
Counter/cgo/extra-validation overhead is inside timings. Profiles and caches remain
reusable. HPC Xeon6710E,four workers,one H200. Fixed-order small sparse-generator
geometry/warm NFS results are not statistical bounds or consumer/full-size ETAs.
