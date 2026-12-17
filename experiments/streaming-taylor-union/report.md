# Compact union-source Taylor window prototype

STREAM-112,December17,2026. **Completed: passed96918.** See [verified results](#verified-result96918).
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller regression](test_controller.py),
[CPU numerical/Go oracle](../../encoding/liftrs-shared/streaming_taylor_union_cpp_test.go),
[CPU/GPU profile fixture](../../encoding/liftrs-shared/streaming_taylor_union_gpu_test.go),
[shared read/snapshot tests](../../encoding/liftrs-shared/streaming_taylor_union_test.go).
Exact source revision,commands,hardware,resource observations and payload seals
are retained with submission/results. This is not a full database benchmark.

## Decision and implementation

[96906 verified traffic counts](../streaming-taylor-transfer/report.md#verified-result96906)
show40.31%/40.42% potential Taylor input-payload reduction at true s17/s18 schedules.
Existing coalesced reads already merge sources, but expand them into one padded
source slot per sparse term before CPU/GPU work. Keep the union representation
through the update instead. This changes neither source dependencies nor field
arithmetic, canonical database packing, private I/O or output.

New explicit native APIs: CPU ApplyTaylorUnion32/64 and GPU TaylorUnion32/64.
The snapshot has Count targets followed by sorted, touching/overlapping merged
live source intervals; padding is omitted. Shared [host map geometry](../../encoding/liftrs-cpp/taylor_union.hpp)
derives offsets from immutable owner degrees before any mutation/upload. CPU
uses the existing taylor_gather recurrence with per-term offsets; GPU uses the
existing taylor_update kernel recurrence with a union source accessor. The Go
packed and union readers share validation, interval merging and physical reads;
only packed copies active sources into per-term slots. The optional CUDA symbol
is resolved only for explicit union calls. Old plugins retain packed operation
and return an unsupported-ABI error for union; ordinary CPU builds need no CUDA.

Existing packed APIs/defaults remain unchanged. The union operation is not yet a
streaming-client/CLI mode: assess runtime first, then integrate only supported
choices through explicit flags and the budget selector. Faster fitting paths stay
available. Both backends consume the same canonical field words and coordinates.

## Memory/time trade-off

Union can avoid duplicate/padded source copying, field-value validation and GPU
upload. It reuses existing bounded host/device tiles; this prototype retains the
same three host buffers for fair paired measurements, though a future union file
adapter may avoid the separate expansion buffer. No RAM saving is claimed yet.
Immutable map metadata is at most1 KiB on the host and1 KiB of GPU kernel arguments
(static assertions), covered by existing backend/runtime reserves. No new persistent
device array or domain allocation. Construction/validation and indexed source
lookup add CPU/kernel work; latency gain or regression is unmeasured. PCIe payload
counts exclude kernel argument metadata/launch overhead, which timing includes.
No extra transfer call for a map: it travels as kernel arguments. No asynchronous
overlap, extra transforms, recomputation or private-disk/output space change.

Only consider default/model promotion after measured benefit and correctness.
If full-transform source patterns show no saving, retain their packed path rather
than force a slower union mode. Prefix and full transforms are measured separately
because their degrees differ. Counts alone never become a complete-time speedup.

## Workload, correctness and timing

Actual fields16/17/18; prefix/full dimensions31/32,33/34,35/36,canonical split,
mid/high Taylor levels, quotient/remainder, first/tail target positions and final
global block. One-million-word capacity, matching small default Taylor batches.
No global domain arrays.48 cases,8 calls each: packed/union on CPU/GPU, two repeats
with reverse variant order,384 calls. Packed reference uses immutable portable CPU
arithmetic; timed CPU uses explicit clmul when available (recorded), otherwise
portable. No compiled shortcut/table change. GPU arithmetic is unchanged.

Native CPU tiny tests cover fields4/16/17/18, both widths/policies, clipping/degree
boundaries and coordinates above2^32. Derive sparse subspace-polynomial coefficients
independently in scalar Go, verify target spots against native packed/union.
Large bounded cases compare every target with the portable packed reference and
three independent scalar Go spots per shape. Check source preservation, exact
byte counts and malformed length/block/field rejection before mutation. Small
field4 GPU tests and existing canonical CPU/GPU checks run before timed work.
CPU coalescing/poisoned-padding/grouped-ticket tests protect the shared reader.

Timing is assembly (clear/read deterministic source/merge/copy as applicable)
plus apply (map/field validation/native or CUDA transfer/kernel/target return).
Clear belongs inside the packed assembly clock. Source clone, independent reference,
hashes,persistence and invalid-input checks are outside. Reusable payload arrays
are outside, policy-specific map construction remains inside. Setup/context is
outside timed calls and retained in controller clocks/resources; profiles cover
the entire fixture including oracles. No private-file read/decode/network latency
is simulated: both variants use identical deterministic global-coordinate values.
Do not treat arithmetic-source generation as storage throughput. Keep timings by
field/dimension/level/pass/position/backend; two opposite orders are not confidence
bounds. Six small expected target files are retained for references, input words
regenerate with the documented deterministic fixture formula.

## Resources, guards and reproduction

Unchanged HPC admission:one node/one H200/four CPU cores,16 GiB requested RAM,
12 GiB process RSS guard/8 GiB Go soft cap,512 MiB owned device cap(context extra),
2 GiB new retained/4 GiB scratch,450s numerical work within1200s controller/
1800s scheduler,no requeue. Principal reusable host arrays at most24 MiB plus
portable reference/suffix/hash temporaries,metadata,heap/backend and CUDA context;
these extras remain guarded. One bounded GPU tile plus metadata/tables stays
within512 MiB. No new budget or laptop hardware claim.

Expected roughly2–6 minutes after allocation,not a bound: prior runner96906 took
86 seconds,including63 seconds compilation; this fixture adds384 bounded calls
and reference checks.450s numerical and1200s controller leave headroom. Bounded
per-case start/completion counters flush results; calls are below30s, existing
native progress and periodic process observations remain enabled. Profiles and
references survive later errors. Logs/timing boundaries include instrumentation
as recorded; no transfer-by-transfer global-domain log stream.

```sh
python3 -B -m unittest discover -s experiments/streaming-taylor-union -p test_controller.py
python3 -B experiments/streaming-taylor-union/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-taylor-union/slurm-%j.log experiments/streaming-taylor-union/run.sbatch union-01 --revision <full-commit>
python3 -B experiments/streaming-taylor-union/analyze.py
```

Expected results runs/union-01/;cache
.cache/liftrs/streaming-taylor-union/union-01/. Freeze source before submission;
preflight tools/inputs/shared paths/fresh namespaces/free space/scheduler. GPU
numerical validation runs at allocation start. Submit then yield without polling.


## Submitted96918

[Receipt](submission.json), [preflight](submission-preflight.json),
[local checks/source hashes](local-preflight.json).
Frozen source650f0fb4399225d59ad2df6c1f55d7d944cdabfa;1515 build inputs.
Results runs/union-01/;log slurm-96918.log;cache as specified above. Source
snapshot/shared paths/tools/fresh namespaces/free space/scheduler preflight passed.
CPU union/scalar-Go target/packed-reference and malformed-input/source-preservation
checks passed0.143s; CUDA-free library/CLI0.044/0.014s; controller test passed.
Final CUDA plugin compilation and Go CPU/CUDA bindings compiled locally. GPU
correctness/timing remain allocation work; no device result claim yet. An explicit
Go level-range guard prevents oversized levels wrapping through the C ABI, with
negative tests in the admitted CPU/GPU fixture. Existing clients use packed APIs.

Completion notifier registered locally/excluded from Git; registration valid,
delivery/wakeup not tested. No agent monitoring. On completion verify all48 cases,
384 calls, source/plugin/payload/profile seals, target/source/error controls and
both backend timings. Compare prefix/full patterns separately. Integrate only
modes justified by measured costs, with flags and independent references; do not
promote a payload ratio to a complete-runtime speedup.


## Verified result96918

[Analyzer](analyze.py), [analysis](runs/union-01/analysis.json),
[raw cases](runs/union-01/cases.json), [controller](runs/union-01/results.json),
[Slurm log](slurm-96918.log). Frozen source
650f0fb4399225d59ad2df6c1f55d7d944cdabfa:1515 source inputs,plugin,profile and
six expected-target files (11.165 MiB) verified. All8 controller commands exited
zero/no guard.48 cases/384 CPU/GPU calls passed complete portable-oracle target
hashes,independent scalar Go spots,source preservation and malformed payload/
block/level/field rejection. Quick CPU/GPU numerical and canonical checks passed.

| Field / dimension | CPU packed / union callback+assembly sum | CPU change | GPU packed / union callback+assembly sum | GPU change |
|---|---|---|---|---|
|s16 prefix31 |0.044476 /0.031355 s |−29.5% |0.030761 /0.014163 s |−54.0% |
|s16 full32 |0.021461 /0.018625 s |−13.2% |0.021002 /0.017358 s |−17.4% |
|s17 prefix33 |0.063765 /0.037558 s |−41.1% |0.041539 /0.017571 s |−57.7% |
|s17 full34 |0.028910 /0.019125 s |−33.8% |0.029986 /0.022803 s |−24.0% |
|s18 prefix35 |0.061100 /0.038001 s |−37.8% |0.040765 /0.018148 s |−55.5% |
|s18 full36 |0.031312 /0.021762 s |−30.5% |0.033341 /0.023670 s |−29.0% |

Sums cover mid/high levels,both passes/positions,two reverse orders. These small
absolute clocks are profiled component evidence,not statistical intervals or
complete-Taylor/database ratios. One s16/full32/mid-level GPU case regressed16.5%;
all other case aggregates improved. Full patterns can save assembly expansion/
clearing even when compact payload equals packed. Preserve per-case evidence,
not just averages. No private-file read/decode/network cost was timed here.

Controller90.096 seconds; numerical fixture3.572 seconds including oracle/hash/
profiling work outside listed clocks. Numerical sampled RSS234.250 MiB; maximum
command RSS655.160 MiB during build. Owned GPU≤11.069 MiB,context extra. No new
persistent device allocation; transient map metadata bounded by static assertions.
HPC Xeon6710E,four workers,one H200. References/profiles remain reusable.

The result warrants [explicit streaming-client integration and a coupled-I/O check](../streaming-union-client/report.md).
Both per-transform options remain selectable; no automatic API default or full-size
forecast change. The next comparison includes byte fields,private I/O,caching and
fsync on CPU/GPU,plus tiny canonical output and exact model-key tests. It uses
small coupled components instead of a full database benchmark per RAM point.
