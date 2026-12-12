# GPU execution of complete fused Taylor blocks

STREAM-057. Prototype implemented; job94797 passed and verified. CPU blocks and
current client defaults stay unchanged. [Runner](run.py), [Slurm wrapper](run.sbatch),
[offline regressions](test_controller.py), [analyzer](analyze.py),
[bounded API](../../encoding/liftrs-cuda/vector_taylor.go),
[stage execution](../../encoding/liftrs-cuda/vector_stage.cuh),
[reused resident kernel](../../encoding/liftrs-cuda/preparation_kernels.cuh),
[shared arithmetic](../../encoding/liftrs-cuda/transform.cuh),
[CPU/GPU block checks](../../encoding/liftrs-shared/streaming_gpu_blocks_test.go),
[complete-transform comparison](../../encoding/liftrs-shared/streaming_gpu_blocks_profile_test.go),
[optimization plan](../../docs/streaming-optimization.md).
Producing revision is pinned by the submission receipt when submitted.

## Why this follows the composed-product result

[94777 passed](../streaming-rows-product/report.md#verified-result94777): exact I/O
savings and scalar-convolution agreement,but native gains were modest and compact/
s16-CPU results regressed. Keep that prototype private. Native hybrid CPU fused
Taylor callbacks still cost roughly23–24% of complete bounded product time. GPU
windows/vector kernels do not remove this CPU work. This supports a focused
comparison of CPU versus GPU blocks,not a promise of full-size speedup.

## Reuse the algorithm and bounded storage

`TaylorBlocks32/64(data,first,end,inverse)` adds an optional synchronous stage API.
Data is row-major,nonempty,multiple of2^(split+end),within local capacity. Levels
are[first,end). Forward visits high→low levels with quotient then remainder;
inverse reverses levels and pass order. Complete blocks have the same polynomial
coefficients regardless of global origin; affine vector evaluation remains a
separate operation where origins are required.

The implementation uploads the complete buffer once,launches the **existing
resident `taylor<Word>` kernel** for each pass,then downloads once. It does not
copy arithmetic formulas or add another CUDA recurrence/kernel. A checked
single-shard view uses a virtual power-of-two extent covering the loaded words;
complete-block alignment ensures no target or source touches its unused tail.
The focused non-power-of-two test allocates only the exact loaded extent,so
memcheck can detect accidental virtual-tail access. Inter-pass device sync
preserves source independence. Width/state/levels/extent/field errors are checked
before host mutation. Runtime failures leave private state unusable/partial;
no artifact publication or numerical restart is implied.

The optional dynamic symbol leaves older plugins/ordinary CPU builds compatible;
selecting GPU blocks with a missing symbol returns an error,never a hidden CPU
fallback. Methods serialize with the owner's lock and retain Go buffers through
the synchronous call only. This is basis conversion,not a full FFT/encoding.
Current library/client CUDA adapters retain CPU fused blocks. Only the test
adapter explicitly selects the new operation; there is no new default/CLI option
before measuring and reviewing integration.

## Resource and runtime trade-off

No additional host/device tile,file pass or disk capacity. The stage reuses its
already admitted device tile/metadata. **Extra transfers:** one full buffer upload
and one full buffer download for every fused-block call,where CPU blocks used
none. Existing high-window/vector calls/transfers stay unchanged. A dimension22
transform adds16 MiB each direction at s16,32 MiB each direction at s18. At a full
s18 transform,this would add512 GiB each direction (1 TiB combined). These are
exact payload counts,not PCIe hardware counters or runtime bounds. Device context/
driver and metadata setup remain separate; full-size physical memory is unknown.

CPU block work moves to GPU,with host validation/cgo/copy/synchronization and
launch costs included. No extra transformations or recomputation. Complete gain
is unknown and consumer GPUs may differ; compare total time rather than discard
added transfers. The native CPU reference/default and faster fitting paths stay
available. This prototype does not automatically adopt a memory/time trade-off.

## Validation and timing boundaries

Before numerical profiling,run focused CPU/GPU block comparisons at s4/dim8 with
three blocks,and s18/dim12 with a partial level interval/three blocks. Exact
non-power-of-two buffer lengths expose virtual-shard bounds. Compare complete
CPU results,then inverse recovery; check unchanged owned allocation,empty/bad
levels/misalignment/wrong width/out-of-field/closed-owner errors without input
mutation. A separate normal case uses genuine s18/dim36 metadata and values above
2^32 with one bounded complete block,not a full-domain allocation. Its pass is
required in saved logs. Focused owner cap64 MiB stays inside the512-MiB envelope.
Then run compute-sanitizer memcheck on the two small cases only,requiring zero
errors; do not instrument a full-domain or large calibration workload. New API
nil-owner checks and fake callback-label/error/count regressions also run.

One current CPU/CUDA-tagged binary and sealed plugin compares CPU-blocks then
GPU-blocks mode,each with s16/native,s18/native and s18/five-byte data. Each case
uses dimension22 (2^22 values),1M-word tile/batch,edge512,fused Taylor8 levels at
s16 or5 at s18,in-place files/packed source reads. CPU control always retains CPU
blocks,including in GPU-block mode. Hybrid changes only block callbacks; all
other backends/scheduling/parameters match. Complete forward output/native oracle
and inverse bytes must agree. Save every completed case and both directional
samples,profiles and payloads before later work.

Require identical file calls/bytes,disk payload,host buffers,owned GPU allocation,
vector/window/product arithmetic and hashes. GPU blocks replace CPU callback
labels with `GPU_fused_blocks`,never misreport device time as CPU time. Exact
added transfers and API calls are independently checked from callback words/calls;
source-window return savings remain unchanged. The shared diagnostic verifier
accepts explicit gpu_blocks,defaulting to historical CPU behavior. Counter
methodology counts synchronous API payloads/calls,not kernel launches or measured
bus traffic. No minimum speedup is required for correctness success. Retain all
regressions/control variation; nested callback clocks are not additive to phases.

CPU profiling is retained. Sample clocks include full file read/decode/layout/
GPU upload/validation/kernel/sync/download/write/fsync. Metadata/fixture/oracle,
focused validation and sanitizer are outside sample clocks,inside controller.
Fixed order,single forward/inverse per mode/backend,profiled warm HPC NFS: not
statistical/full-size/laptop/SSD/consumer-GPU timings or a new s18 ETA. Complete
client/default integration and full s16 validation remain later decisions.

## Admission,preflight and reproduction

Existing admitted bounded envelope unchanged: one H200,4 cores,16 GiB requested
RAM /12 GiB process RSS guard /8 GiB Go soft cap,512 MiB owned GPU cap(context/
driver extra),2 GiB new retained cache /4 GiB scratch,600-second numerical test
plus15-second flush,1200-second controller,1800-second scheduler.
Go1.27.3/GCC14.2/CUDA12.9.1,sm90,shared HPC NFS. Retention upper estimate1280 MiB
plus256 MiB binaries/metadata fits2 GiB. Main executor buffers16/32/40 MiB match
prior runs; focused references/metadata add bounded host memory under the guard.

Previous same24-transform suite used154–189 seconds including builds. Add bounded
normal validation135-second phase limit,small memcheck180-second phase limit and
API checks120-second build limit. These limits include headroom,not expected
latencies; recent build~30 seconds/CUDA~21 seconds and numerical~40–80 seconds
leave ample controller/scheduler headroom. Sanitize only small shapes; no extra
calibration allocation. Compile/library/path/selection checks precede expensive
work. Shared runner sets the library environment before checks and exposes a
bounded pre-numerical hook; historical default has no hook. Required tools include
compute-sanitizer. Bounded native level/Go phase and resource logging remains on.

```sh
python3 -B -m unittest discover -s experiments/streaming-gpu-blocks -p test_controller.py
python3 -B experiments/streaming-gpu-blocks/run.py --check
bash -n experiments/streaming-gpu-blocks/run.sbatch
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-gpu-blocks/slurm-%j.log \
 experiments/streaming-gpu-blocks/run.sbatch blocks-01 --revision <commit>
# After completion notice only:
python3 -B experiments/streaming-gpu-blocks/analyze.py
```

[Local check record](checks.txt). Python selection/budget/transfer and malformed
comparison regressions pass. Ordinary CPU checks verify no CUDA dependency.
The host optional Go/C ABI build and nil-owner checks passed without loading a
GPU library (0.002-second tests,GCC14.2). CUDA device compilation/focused native-oracle/memcheck/numerical execution occur inside
the allocation; none is claimed before completion. Future receipt`submission.json`,
results`runs/blocks-01/results.json`/`cases.json`,profile`runs/blocks-01/cpu.pprof`,
Slurm log`slurm-<job>.log` are destinations,not results yet. Payloads outside Git:
`.cache/liftrs/streaming-gpu-blocks/blocks-01/data/`; regenerate through pinned
command. Preserve previous caches/profiles; notifier remains ignored outside Git.


## Submission94797

[Receipt](submission.json), [results destination](runs/blocks-01/),
[Slurm log destination](slurm-94797.log). Source
`5c15db7a8e58c47c0fb15fb352fcf4c7e2bd043a`;1275 build inputs checked.
Exact quick/numerical selection,fresh paths,tools including nvcc/compute-sanitizer
and storage headroom passed preflight. Existing one-H200/four-core/16-GiB-host/
512-MiB-device/2-GiB-retained/4-GiB-scratch/30-minute envelope unchanged.
Normal global36 parity,small exact-allocation memcheck and API checks precede
complete profiled transforms. Host notifier registered outside Git;no job state/
logs/results inspected. Current client defaults remain CPU fused blocks.


## Verified result94797

[Receipt](submission.json), [results](runs/blocks-01/results.json),
[analysis](runs/blocks-01/analysis.json), [samples](runs/blocks-01/cases.json),
[native CPU parity/global36 metadata](runs/blocks-01/gpu-block-checks.log),
[memcheck](runs/blocks-01/gpu-block-memcheck.log),
[profile](runs/blocks-01/cpu.pprof), [Slurm log](slurm-94797.log).
Source5c15db7a,1275 source hashes,library seal,48 payload hashes912 MiB,all24
directional CPU/hybrid oracle/inverse/file/callback/GPU/allocation checks,ordinary
checks and guards passed. Focused partial-level/irregular-block/validation/native
comparisons passed,including actual s18/dim36 metadata;small memcheck zero errors.
Controller166.858 seconds,numerical sampled group RSS398.559 MiB. No guard tripped.

Mean of one forward plus inverse transform,4 CPU workers/one H200,2^22 points,
profiled warm HPC NFS,CPU-block then GPU-block fixed order:

| Field /storage | Hybrid CPU blocks → GPU blocks | Sample time reduction | Extra upload /download per transform |
|---|---|---|---|
| s16 native |0.793 →0.449 seconds |43.4% |16 MiB /16 MiB |
| s18 native |1.262 →1.063 seconds |15.8% |32 MiB /32 MiB |
| s18 five-byte |1.468 →1.276 seconds |13.1% |32 MiB /32 MiB |

Both forward/inverse hybrid totals improved in all cases. GPU-block callbacks
include transfer/validation/kernel/sync/download:about0.010–0.013 seconds per
transform versus CPU block callbacks0.21–0.39 seconds. Other phases/control CPU
times varied:CPU controls s16 1.2% slower,s18 native3.8% faster,compact3.5% slower.
Do not treat all complete differences as isolated kernel gain or a statistical
claim. Planned host/device buffers and actual owned GPU allocations matched:8.785
MiB at s16/19.069 MiB at s18,context extra. No extra work-file bytes or traffic.
Extra API calls and full-buffer upload/download matched exact accounting.

**Decision:** proceed to explicit client integration,retain CPU blocks as default
and do not change full s18 projection. Share the same CUDA block adapter with the
measured fixture. `StreamingClientOptions.GPUBlocks` is omitted when false to
preserve existing recipe/source identities;true requires explicit CUDA backend.
This selection alters execution/transfer costs,not parameters/representation or
allocation plan. [Complete CLI and ordinary recovery gate](../streaming-client-blocks/report.md).
Full s16 timing is next only after that integration passes,inside its separately
admitted envelope. No new full s17/s18 admission follows from component gains.
