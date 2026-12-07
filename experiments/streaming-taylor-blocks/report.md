# Complete-block Taylor pass fusion

STREAM-006. **90705 passed independent source/file/profile review.** Source1c95aef is pinned in the
[immutable receipt](submission-blocks-01.json). This is a bounded component test,
not full s18 encoding or preprocessing.

## Implementation and question

[Native API](../../encoding/liftrs-cpp/taylor.go), [shared recurrence](../../encoding/liftrs-cpp/matrix.hpp),
[independent tests](../../encoding/liftrs-cpp/taylor_test.go), [worker](main.go), [small file/retention preflight](main_test.go),
[controller](run.py), [Slurm runner](run.sbatch), [controller regression](test_controller.py).
The recurrence accepts a first-level offset; existing complete-matrix callers
keep offset0. Forward visits levels high→low; inverse visits low→high. Each
complete aligned block is independent at these levels, so local buffers need no
global affine origin. All arithmetic and thread/gather joins are reused.

Can retaining several local Taylor stages in one admitted block reduce complete
file latency? Compare four separate complete-block level calls with one four-level
call, rather than porting the old tiny-I/O pattern. Both modes use identical
buffers and arithmetic; this isolates persistence/grouping cost. It does **not**
compare every possible sparse-window schedule, optimize high levels or establish
a full-transform speedup. The optional CUDA window arithmetic remains available;
a fused CUDA block operation has not been added.

## Parameters and admitted environment

HPC CPU-only allocation: one node in gpuq,16 allocated cores/8 active native
workers,16 GiB requested RAM,12 GiB process RSS guard,8 GiB Go soft cap,
2 GiB new retained cache/4 GiB scratch,10-minute worker cutoff,
20-minute controller/30-minute scheduler. No GPU requested. These reuse the
existing bounded CPU ceiling; no new resource admission or increase. GCC14.2.0,
Go1.27.3, explicit `liftrs_cpp` build; no CUDA/MPI dependency.

| Field | Matrix metadata | Local values | Group | Explicit host payloads | Retained input+four outputs |
|---|---|---|---|---|---|
| s16 | dim32,split16 |32 rows ×65536 words,4 bytes/word =8 MiB |levels[0,4),2 blocks |8 MiB values +8 MiB serialization =16 MiB |40 MiB |
| s18 | dim36,split18 |32 rows ×262144 words,8 bytes/word =64 MiB |levels[0,4),2 blocks |64 MiB values +64 MiB serialization =128 MiB |320 MiB |

Metadata/runtime/OS file cache are additional to these payloads, and guards apply
to the complete process. No native payload scratch is hidden. Data is dense,
deterministic xorshift under the canonical field mask; it is a benchmark fixture,
not cryptographic randomness. Public field polynomials come from the shared field
package. No full-size preprocessed payload is loaded or modified.

**Memory–time trade-off:** a complete group needs at least one aligned block
(32 MiB at s18 for four levels), larger than an arbitrarily small source window.
The comparison deliberately keeps the two buffers equal in both modes. Within
that budget, grouping removes repeated serialization/read/write work without
adding arithmetic, transfers or retained output. Smaller-buffer clients will
need a smaller group or source windows. Runtime and filesystem results are reported below; reduced byte counts alone are not evidence of an equal runtime reduction.
No resident/default path or implicit lower-memory selection changes.

## Timing, evidence and limitations

Two reversed-order repeats per field/mode; each sample reads and decodes input,
executes native arithmetic, serializes and writes/fsyncs after each persisted
pass. Per-level mode runs levels3,2,1,0 with four full-block read/write pairs;
fused mode runs all levels with one pair. Exact logical traffic per s18 sample:
per-level256 MiB read +256 MiB write; fused64 MiB read +64 MiB write.
No claim is made about physical device traffic through filesystem caches.

Time native callbacks separately and retain total/read-decode/pack-write-sync
clocks. Allocation, matrix setup, input generation, initial input write,
output SHA readback and inverse validation are outside sample latency but inside
controller time. Worker timestamps start/progress/verified events for every
persisted pass; bounded8/64 MiB native calls are expected well below30 seconds.
The existing native workers are reused; controller resource observations alone
are not work progress. Retain the CPU profile and profile summary; profiled
latency must stay labeled. Shared filesystem type is recorded with `df -T`;
this is warm HPC filesystem evidence, not local SSD or laptop performance.

All four forward hashes/field must agree; independently tested inverse conversion
must recover input hashes. Controller verifies every retained file SHA/size,
mode/repeat/pass coverage, timing boundaries and caps. Each completed field is
saved before later work. On failure retain raw profiles/partial results; do not
claim the whole suite passed. No final artifacts are published.

## Reproduction

```sh
python3 experiments/streaming-taylor-blocks/test_controller.py
python3 experiments/streaming-taylor-blocks/run.py --check
# With the project Go toolchain and a C++ compiler:
CGO_ENABLED=1 go test -tags liftrs_cpp ./experiments/streaming-taylor-blocks -run TestTaylorFileWorker
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-taylor-blocks/slurm-%j.log \
  experiments/streaming-taylor-blocks/run.sbatch blocks-01 --revision COMMITTED_REVISION
```

Controller pins the source snapshot, checks paths/environment/host headroom,
uses a fresh result/cache namespace and retains `results.json`, `cases.json`,
`cpu.pprof`, `profile.log`, `filesystem.log` and phase logs under
`runs/blocks-01/`. Large binary payloads remain outside Git under
`.cache/liftrs/streaming-taylor-blocks/blocks-01/data/` (360 MiB total).
Re-run the same pinned command with a fresh name to regenerate them.
Submit then hand off; do not monitor or inspect other jobs.

Next: retain grouped local stages within an admitted buffer and compose high-level windows, file transposes and shared CPU/optional GPU scheduling. Four local levels leave14
higher Taylor levels at full s18; no complete encoder or new full ETA is claimed.

## Submission90705

Pinned1c95aef, fresh `runs/blocks-01/`, [Slurm log](slurm-90705.log).
[Receipt](submission-blocks-01.json) records resources/commands/cache location.
Exact committed source snapshot preflight passed1003 build inputs. Native and
file-worker correctness checks, controller rejection tests, vet and syntax checks
passed before submission. Source and receipt are committed separately so the
receipt can name the producing revision. No agent monitoring; submission is not
a performance or correctness result. The completion notice arrived; verified results follow.

## Verified result90705

[Receipt](submission-blocks-01.json), [review script](analyze.py),
[analysis](runs/blocks-01/analysis.json), [raw results](runs/blocks-01/results.json),
[samples](runs/blocks-01/cases.json), [CPU profile](runs/blocks-01/cpu.pprof),
[profile summary](runs/blocks-01/profile.log), [filesystem](runs/blocks-01/filesystem.log),
[Slurm log](slurm-90705.log). Review with `python3 experiments/streaming-taylor-blocks/analyze.py`.

Source1c95aef,1003 pinned build inputs and360 MiB retained input/output payloads
reconcile independently. All commands exit0 with no guard events; every mode,
repeat, forward SHA and inverse check passes. Controller37.727 s includes build,
setup, profile and file checks; worker3.519 s. Sampled worker RSS158.867 MiB.
HPC16 allocated cores/8 native workers,16 GiB requested host RAM,zero GPUs;
filesystem is warm **NFS**, not local SSD. Go CPU profiling was enabled.

| Four local Taylor levels | Per-level file time | Fused file time | Paired component improvement | Explicit host payloads |
|---|---|---|---|---|
| s16,8 MiB values |0.0735–0.1015 s |0.0215–0.0229 s |3.21–4.72× |16 MiB |
| s18,64 MiB values |0.6458–0.7060 s |0.1410–0.2126 s |3.04–5.01× |128 MiB |

Native fused calls take3.39–3.51 ms at s16 and15.83–16.05 ms at s18. Complete
sample timing includes read/decode/native/encode/write/fsync; setup, hashes and
inverse validation are separate. Read+write traffic per s18 sample falls512→128 MiB
with no additional arithmetic, host buffers or retained storage relative to the
matched per-level case. Two reversed samples are diagnostic, not a stable cold
SSD/laptop baseline. Profile totals overlap validation and native calls; do not
add profile CPU seconds to phase wall clocks.

**Decision:** retain the grouped local Taylor primitive for shared file scheduling
when the explicitly admitted complete-block buffer fits. This component shows no
runtime sacrifice for its buffer size. Smaller-window clients still need smaller
groups/windows; this did not measure that alternative. Existing resident defaults
stay unchanged. Four local levels leave14 higher full-s18 levels; full FFT,
canonical packing and complete streaming encoding remain unrun. Continue with
[bounded file transposes](../streaming-file-transpose/report.md) rather than GPU
micro-tuning a16 ms native call while complete file work remains larger.
