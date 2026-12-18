# Native worker response of streaming coefficients

STREAM-122,December18,2026 UTC. **Verified97087**; all numerical and source/resource controls passed.
[Runner](run.py),[scheduler wrapper](run.sbatch),[analyzer](analyze.py),
[controller regression](test_controller.py),
[shared coefficient fixture](../../encoding/liftrs-shared/streaming_coupled_profile_test.go).

## Decision and scope

The[verified complete-cost scenario97080](../streaming-phase-forecast/report.md#verified-result97080)
projects s18 CPU encoding plus transport at61–62.5 hours and GPU-assisted at22.8–25.7
hours for16–64 GiB RAM. These are conditional predictions,not measured full encoding.
The current compute coverage fixes four workers. Before pricing another worker
count or changing kernel parallelism,measure the existing selected coefficient
operation at **one,four,two native workers**,holding the allocation and Go scheduler
at four cores. This distinguishes worker-responsive computation from packing,
private I/O,cache and GPU/host overhead. It can change the next optimization and
provide a first compute axis;it cannot prove scaling past four workers or on a laptop.

CPU's original s18-scaled rows/columns total51.2 hours before arithmetic;the93%
native-share scenario saves about22.8 hours there. Its original Taylor portion is
25.2 hours before cache/union/codec adjustments. GPU's original Taylor portion is
16.3 hours. These source-phase projections identify material opportunities without
claiming the selected residual phase shares are measured. Keep both CPU row/column
and Taylor costs in view;do not optimize from GPU kernel time alone.

Use the existing union Taylor snapshot,clmul CPU arithmetic,native decode+encode,
byte fields,coalesced reads and scalar small-batch layout. Vary only the immutable
native `Workers` option,through an experiment-only environment selector. Production
clients already set their worker count explicitly;no production API/default changes.
The fixture rejects values outside1/2/4 before creating a backend. CPU-only uses no
CUDA callbacks;the same admitted suite also checks the GPU-assisted path.

For each count run the existing complete five-FFT coefficient operation with real
fields17/18,bounded full2^22/prefix2^21 domain,dense synthetic P/message and sparse
G,at zero and30%/16% serialized pipeline cache. This is **not a valid full Lift-RS
artifact** and not full s18 vector geometry. Compare all coefficients against the
independent Go convolution oracle and each other;verify unchanged logical I/O,
cache/device payload,actual codec calls and inverse/output proofs. Keep Taylor,
Rows,Columns,Transpose,Pointwise,setup,flush/fsync and total clocks. Counts are
recorded alongside results. Four-worker measurements here are a same-suite control,
not another complete database baseline.

## Resources and trade-offs

HPC allocation:four CPU cores,one H200,16 GiB requested RAM,12 GiB process RSS guard,
8 GiB Go soft cap,512 MiB owned GPU cap(context extra),2 GiB new retained/4 GiB
scratch,1200-second controller/1800-second scheduler,no requeue. This is within the
existing one-GPU admission.1/2/4 are native workers,not Slurm core requests;no CPU
oversubscription or8/16-core projection is introduced. Backend scratch/setup may
vary with workers;record resource observations separately from invariant payloads.
No output/private-disk reduction or memory-free speedup is assumed.

The matched three-policy codec suite96926 used about902.4 MiB retained payload,
roughly300 seconds numerical execution plus build/check/profile time. Allow up to
approximately600 seconds numerical execution for slower serial cases;the current
1200-second controller remains the hard guard. Expected8–15 minutes after allocation,
not a runtime bound. Existing450-second per-mode numerical deadlines and reusable
build patterns retain substantial headroom. New source snapshots/binaries and
profiles must remain inside existing storage caps. Setup/oracle/hash outside each
coefficient clock;final cache flush/fsync inside. Numerical CPU profiles include
fixture/oracle work and must not be interpreted as clean encoding latency.

Fixed order1/4/2 helps separate endpoints but is not a repeated statistical test;
cache/host contention and warm HPC NFS remain limitations. Retain every outcome,
including regressions. Use phase evidence as guidance;do not automatically export
worker prices to full workloads or claim a universal optimum. The small synthetic
shape may hide parallel limits at actual vector lengths. If it changes the choice,
use the existing actual-width helper for a focused follow-up rather than a database.

## Reproduction and safeguards

Freeze source at a literal revision;verify live/frozen inputs before submission.
Reused launchers check tools,source paths,fixture/payload/output directories and
resource guards. Every mode saves its completed results/profile before the next.
Long numerical stages emit timestamped transform/pass/element progress;controller
resource heartbeats are not forward progress. Save exact commands and revision.
After submission,yield with ignored notifier registered;do not monitor jobs.

```sh
python3 -B -m unittest discover -s experiments/streaming-coefficient-workers -p test_controller.py
python3 -B experiments/streaming-coefficient-workers/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-coefficient-workers/slurm-%j.log experiments/streaming-coefficient-workers/run.sbatch workers-01 --revision <full-commit>
python3 -B experiments/streaming-coefficient-workers/analyze.py
```

Expected results:`runs/workers-01/`;cache:`.cache/liftrs/streaming-coefficient-workers/workers-01/`.
The analyzer verifies frozen source,all command exits/guards,plugin/binary/profile
bindings,each payload checksum and all24 cases. Local preflight checks the1/2/4
selector,invalid worker rejection,tiny CPU oracle and directory independence;
controller tests ensure worker/hash proofs reject tampering. No unmeasured complete
runtime or new automatic default is claimed.

## Submission97087

[Receipt](submission.json),[frozen-source preflight](submission-preflight.json),
[local checks](local-preflight.json). Source `237e7781e5d8aac32cd47a86694d4ac52f863782`.
Results:`runs/workers-01/`;log:`slurm-97087.log`. All declared guards remain active.
Frozen-source tiny CPU oracle and1/2/4 selector checks pass;GPU numerical validation
is deferred to this admitted allocation. Two controller regressions pass. The local
preflight caught and fixed reused fixture directories before submission;each tiny
worker case now owns its own deterministic fixture. No production kernel changes.
Ignored completion notifier registered;no scheduler/log polling or result claim.

## Verified result97087

[Receipt](submission.json), [results](runs/workers-01/results.json),
[analysis](runs/workers-01/analysis.json), [all24 cases](runs/workers-01/cases.json),
[Slurm log](slurm-97087.log). Source `237e7781e5d8aac32cd47a86694d4ac52f863782`.
All24 independent oracle/hash/codec/I/O/device/cache cases pass;1566 frozen source
inputs and72 payloads verified. All33 commands exit0, no guards triggered.
Controller543.728 seconds; maximum sampled numerical process RSS481.074 MiB,
maximum command RSS647.434 MiB(build). Owned GPU memory is14.138 MiB, unchanged across
worker counts; context is extra. Retained raw payload902.400 MiB outside Git.
HPC4 CPU cores/one H200/16 GiB requested RAM. Full database encoding was not run.

| Field / backend / serialized cache coverage |1 native worker |2 native workers |4 native workers |
|---|---|---|---|
|s17 / cpu / 0% |25.064 seconds |16.865 seconds |12.686 seconds |
|s17 / cpu / 30% |22.845 seconds |13.977 seconds |11.026 seconds |
|s17 / cuda / 0% |9.996 seconds |9.765 seconds |10.025 seconds |
|s17 / cuda / 30% |7.162 seconds |6.462 seconds |5.895 seconds |
|s18 / cpu / 0% |24.735 seconds |16.643 seconds |12.217 seconds |
|s18 / cpu / 16% |23.276 seconds |15.293 seconds |12.256 seconds |
|s18 / cuda / 0% |9.826 seconds |9.514 seconds |9.769 seconds |
|s18 / cuda / 16% |8.567 seconds |7.962 seconds |8.367 seconds |

CPU complete coefficient time falls47–52% with four workers versus one. Taylor
takes about2.4x less time; rows/columns about3.3x. Transpose improves weakly and
varies with cache/storage. GPU callback phases barely change with host worker
count; complete GPU timings vary mainly with transpose. Four-worker transpose
is about5.0–6.6 seconds for CPU and4.3–8.4 seconds for GPU in these cases.
These synthetic-geometry responses do not establish true-domain vector scaling,
a universal worker optimum or8/16-worker prices. GOMAXPROCS/allocation stayed4,
so one native worker is not a one-core complete-client measurement.

Keep current four-worker complete forecasts unchanged. Next optimize the shared
local private-tile transpose without new payload or I/O;[implementation/paired
validation plan](../streaming-square-transpose/report.md). Reuse both backends and
current memory/device/storage guards;do not derive a full encoding gain from the
component shares alone.
