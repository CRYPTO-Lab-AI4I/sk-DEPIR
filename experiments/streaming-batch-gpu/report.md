# Bounded parallel CPU/GPU vector work

STREAM-002. **90693 passed normal and small sanitized validation on independent review. Earlier90673 fixture failure is retained below.**
[GPU worker](check.cu), [guarded controller](run.py), [Slurm entry](run.sbatch),
[compile probe](compile_probe.cu), [CPU component evidence](../streaming-batch-cpu/runs/batch-01/analysis.json),
[original bottleneck audit](../streaming-bottleneck-audit/report.md).
Producing revision is pinned at submission. No new full encoding timing is claimed.

## Implementation and reuse

`VectorPreparation` already provides a one-GPU bounded tile with32/64-bit
extension values and independent global domain coordinates. Reuse it instead of
creating another engine or requiring a resident full host/device array.
Existing `Apply32/64` dispatches one CUDA thread per complete vector, which can
underutilize the GPU with a handful of long vectors. New explicit
`ApplyParallel32/64` dispatches a butterfly pair per thread. It uses the same
parallel quotient/butterfly/unjoin formulas as the previously validated legacy
host-backed executor, now shared in
[parallel_vectors.cuh](../../encoding/liftrs-cuda/parallel_vectors.cuh).
Legacy [backed.hpp](../../encoding/liftrs-cuda/backed.hpp) imports these templates;
its API/default behavior stays unchanged. Arithmetic remains the maintained
shared field multiply, with no floating-point conversion.

The width-generic affine origin is essential: s18 row origins exceed2^32.
Sparse quotient corrections read only the unchanged upper range; inverse unjoin
reads an immutable joined snapshot. Those dependency invariants are checked
against plan metadata before execution. The parallel stage validates extents,
retains the existing coefficient-major layout and invalidates loaded state on
execution failure. The bridge symbol is optional for older plugins; selecting
parallel execution with a missing symbol returns an error, never a fallback.
Global field parameters stay independent of backend/tile choice.

### Explicit memory/time trade-off

Parallel execution allocates **one additional capacity-sized device tile**,
reused across stages. At a64 MiB payload capacity, retained payload rises64→128
MiB plus tables/plans; at the largest comparison case the extra tile is8 MiB.
No extra full host array, PCIe roundtrip or SSD work is added. It adds kernel
launch boundaries and may add one final device-to-device tile copy depending on
level parity. Complete latency/speedup is unknown until measured. Old one-tile
execution remains selectable; no slower mode/default or automatic backend switch.
Existing512 MiB aggregate owned-device comparison ceiling includes simultaneous
reference/exported-ABI engines; CUDA context/driver memory remains extra.

## Validation and timing boundaries

Fields s4/s16/s18, narrow uint32 through s16 and wide uint64 at s18.
Normal cases: s4 dimensions4/5/8; s16 dimensions12/32; s18 dimensions12/36.
Both row/column axes and a tail origin are exercised, with at most4 vectors/case.
Full-domain names specify metadata, not resident grids: the largest host tile is
8 MiB; only bounded tile/reference arrays are retained. The complete CPU
polynomial-basis native oracle supplies dense small outputs. Large wide cases
use independent degree-three Horner evaluation at every coordinate, so high
origins are checked without allocating an enormous reference grid.

Every case compares complete legacy/parallel outputs with that oracle, verifies
inverse recovery and error-preservation, checks the extra-tile allocation ledger,
and exercises the exported optional ABI separately. Meanings of input zero and
canonical field bounds stay unchanged: all32-bit patterns are valid at s16, so
there is no representable out-of-range uint32 value to test for that field.
The extracted legacy formulas also retain the existing independent
[stage/layout self-check](../gpu-backed-parallel/check.py).

Complete forward times include host upload, transform, synchronization and
host download; setup and CPU oracle generation are separate. Fixed order/single
sample timings are diagnostic component evidence, not a robust latency baseline,
SSD encoding benchmark, consumer-GPU measurement or projected s18 client speedup.
Native gprof CPU profiles and field-fixture CPU profiles are retained; phase
logging is enabled with bounded joined level/vector counters. The worker's
resource heartbeat is explicitly not forward progress. Controller reports phase
start/completion/error, sampled group RSS and deadlines.

Compute-sanitizer memcheck repeats14 small cases across all fields/axes, including
odd dimensions and eight-byte values; full-size vectors are normally checked
but excluded from sanitizer due its previously measured high overhead. Require
exactly one clean error summary and one zero-leak summary. Sanitized timing is
not a latency baseline. Save normal case results/profile before sanitizer work;
a later sanitizer failure must not erase the normal results.

## Resources, preflight and reproduction

One HPC H200 GPU,16 CPU cores,16 GiB requested host RAM,12 GiB process-group RSS
guard,8 GiB Go soft limit. **512 MiB aggregate owned-device cap**,2 GiB new cache,
4 GiB scratch,20-minute controller/30-minute scheduler. Normal worker cutoff8
minutes; small sanitizer cutoff5 minutes. Uses the existing
[one-GPU host-backed validation ceiling](../gpu-host-encoding/report.md), with
smaller cache/scratch and no increase in GPUs/nodes/host/device budgets.
No full-size workload or new ceiling is inferred from this comparison.

Source is frozen from a committed revision; build source is node-local but
launch cwd is explicit. Check allocation, fixture paths, executable permissions,
required modules and initial32 GiB host availability/16 GiB continuing headroom
before measured work. Python controller reuses the already validated
[bounded batch lifecycle](../streaming-batch-cpu/run.py), through an explicit
workload callback rather than duplicated polling/guard logic. CPU runner behavior
is preserved; cache namespace follows experiment directory to avoid collisions.
The new header has compile-only narrow/wide instantiations and the legacy CUDA
translation unit is rebuilt to catch shared-header regressions.

```sh
python3 -B experiments/streaming-batch-gpu/run.py --check
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-batch-gpu/slurm-%j.log \
 experiments/streaming-batch-gpu/run.sbatch tiles-01 --revision COMMITTED_SOURCE
```

Results will be under `runs/tiles-01/`, retained field fixture/binary/native
profiles in `.cache/liftrs/streaming-batch-gpu/tiles-01/`. Code preprocessing is
not regenerated. Both normal and sanitized results remain durable even when a
later phase fails. CPU-only build tests never load CUDA. Runtime GPU checks
remain pending until the submitted job finishes; no monitoring after submission.


## Submission90673

[Immutable receipt](submission-tiles-01.json). Producing source **386f701**;
results `runs/tiles-01/`, log `slurm-90673.log`. Existing one-H200/512MiB-owned /
16core/16GiB-host /30min envelope, reduced cache/scratch. Source pin and guards
are explicit. Submission is not success; await completion notice and independently
verify normal/sanitized evidence before any speedup claim. No agent monitoring.


## Fixture failure90673 and correction

[Source-verified review](runs/tiles-01/analysis.json), [review script](review_failed.py),
[raw results](runs/tiles-01/results.json), [failure log](runs/tiles-01/fixtures.log).
Controller14.467 seconds; fixture-build passed, fixture execution exited2 with a
nil table dereference. No CUDA compilation, normal GPU case or sanitizer ran.
The failed profile is empty; it is retained along with the partial public-field
file at `.cache/liftrs/streaming-batch-gpu/tiles-01/fields.bin`. No numerical pass
or GPU timing is inferred from this allocation.

The fixture used the ordinary `newPreparationProducts` admission, limited to17,
with a new18-degree input. The opt-in fixture test skipped when its environment
path was absent, so earlier build/CPU checks did not exercise this boundary.
This was an avoidable fixture/preflight bug, not GPU capacity or kernel failure.
The corrected helper uses `newBoundedPreparationProducts(field,18)` explicitly
and checks for unavailable tables. Ordinary CPU lookup admission stays17.

`TestStreamingGPUFieldFixtureRoundTrip` now always creates and parses complete
s4/s16/s18 fixtures, checking field identifiers, table lengths, every nonzero
logarithm/power identity, duplicated power entries and exact EOF. The allocation
also runs that regression before/alongside actual fixture generation.
[Actual local generation evidence](fixture-check.json), [test output](fixture-check.log)
passed without a GPU; retained complete fixture is3.75 MiB. Source hashes and
commands are recorded. The regression and controller tests pass; kernels and
resource limits are unchanged. Retry uses a fresh namespace/source pin within
the same one-H200/512MiB-owned/16core/16GiB-host/30min ceiling. No costly numerical
phase needs repeating because the failed attempt never reached one.


## Corrected retry90693 submitted

[Immutable receipt](submission-tiles-02.json), pinned **d6f2e4c**, fresh output
`runs/tiles-02/`, log `slurm-90693.log`. Same1H200/512MiB-owned/16CPU16GiB-host/
30min ceiling; no extra capacity. Actual fixture generation and regression run
before CUDA. Submission is not success; hand off without monitoring and verify
saved normal/sanitized evidence after completion. Old partial evidence retained.


## Verified result90693

[Immutable receipt](submission-tiles-02.json), [raw results](runs/tiles-02/results.json),
[independent analysis](runs/tiles-02/analysis.json), [review script](analyze.py),
[normal cases](runs/tiles-02/normal-results.json), [sanitizer log](runs/tiles-02/memcheck.log),
[native CPU profile summary](runs/tiles-02/native-profile.log).
Source d6f2e4c;987 pinned source inputs, binary, fixtures and retained native
profiles reconcile.14 normal and14 small sanitized cases passed, with exactly
one zero-error and zero-leak summary. Full independent CPU/Horner arrays,
inverse/error preservation, high affine origins, exported optional ABI and
one-extra-tile allocation ledger all pass. Large vectors have normal coverage;
sanitizer coverage is small shapes only.

HPC oneH200,16 allocated cores/16 GiB requested RAM,512 MiB aggregate owned-device
cap. Controller **70.518 s**, including builds/oracles/profile/sanitizer; normal
worker **25.408 s**, sanitizer **2.524 s**. Maximum sampled normal worker RSS
**157.793 MiB**; maximum primary executor owned device payload **19.069 MiB**,
context/driver extra. The separate optional-ABI engine is simultaneously admitted
with the primary executor below512 MiB. No reported ownership is a whole-card peak.

| Shape (four vectors) | Old complete forward | Parallel complete forward | Extra device tile |
|---|---:|---:|---:|
| s16 row, length65536 |0.706906 s |0.00140835 s |1 MiB |
| s16 column, length65536 |0.695246 s |0.00118695 s |1 MiB |
| s18 row, length262144 |4.875370 s |0.00318146 s |8 MiB |
| s18 column, length262144 |4.832840 s |0.00327281 s |8 MiB |

Times include upload, transform, synchronization and download, and are single
fixed-order profiled samples. Large inputs are **degree-three sparse**, not a
dense database; first-use device/context effects visibly inflate some tiny old
samples. Do not treat component ratios as dense throughput, a whole encoder
speedup or a laptop estimate. This confirms correctness and removes an extreme
long-vector underparallelization issue; it does not measure SSD/Taylor/ordering
costs. Keep both old one-tile and explicit parallel two-tile APIs, no default switch.

Next [dense file-fed CPU/CUDA comparison](../streaming-file-tiles/report.md) uses
one shared layout driver and the new bounded CPU operation. It includes local
file decoding, layout conversion and fsync, while keeping scope distinct from
full FFT/database encoding and consumer hardware. No new s18 ETA yet.


The retained native gprof summary is verbatim producer output and has trailing
padding on two column-header lines. Preserve its SHA-256 identity; source and
document whitespace checks exclude that raw diagnostic formatting. This does not
alter measured evidence or numerical behavior.
