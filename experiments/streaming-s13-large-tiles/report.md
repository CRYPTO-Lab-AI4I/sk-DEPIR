# Explicit larger tiles for s13 GPU streaming

STREAM-025. **Explicit larger-buffer validation passed94094.** [Runner](run.sbatch),
[configuration](run.py), [controller regression](test_controller.py),
[shared controller](../streaming-client-cli/run.py), [analyzer](analyze.py),
[public API](../../encoding/liftrs-shared/streaming_api.go).
No production kernel/arithmetic or default schedule change.

## Why and workload

[GPU s13 validation94093](../streaming-client-s13-gpu/report.md#verified-result94093)
encoded in44.786 seconds; Taylor28.389 seconds dominates vectors5.796 seconds and
transpose5.341 seconds. Before larger storage admission, test a practical larger
client-buffer setting, still far below the16 GiB laptop target and existing job
caps. It is an explicit performance option, not a memory-saving default.

Same genuine s13,t5,N67108864,K11926435 code/message/104 MiB tightly packed output,
CPU94092 pinned results/profile and input/oracle hashes. Reuse shared trusted
reference-copy logic, no preprocessing or reference rerun; historical reference
shares native arithmetic and is not an independent full Go proof or current-job
allocation. Sources/pinned hashes are inherited from
[GPU configuration](../streaming-client-s13-gpu/run.py). CPU caches/work preserved.
One GPU fresh CLI, ordinary header-only dry run/recovery, retained profiles/logs,
source/input/commit/ownership/byte/output checks unchanged.

## Memory/time trade-off

Explicit tile4→64 MiB, transpose edge1024→4096, prefix fused levels8→12/full7→11.
Public principal host cap32→512 MiB within unchanged16 GiB job request. Exact
public dry-run plan: principal296728810 bytes (282.983 MiB), managed1 MiB reserve,
input staging19380458 bytes, GPU335544320 bytes (320 MiB including64 MiB reserve).
Old host plan26.125 MiB+1 MiB, device80 MiB including64 MiB reserve. Thus about
**256.858 MiB extra principal host capacity and240 MiB extra device capacity**.
Runtime/allocator/file cache/GPU context extra; actual RSS/owned memory unknown.

No new transforms or workfile extents. Larger fused CPU blocks replace four more
levels of native/GPU windows, potentially reducing file reads/writes and GPU
transfers/calls, while increasing CPU block work and reducing independent block
parallelism (prefix two64 MiB blocks). Larger transpose tiles also reduce strided
file call count, and vector batches grow. Measure complete phase/traffic/time
rather than assuming free savings or attributing a result to one change. GPU
payload movement for unchanged vector/product work remains; Taylor traffic may
fall. The smaller validated setting stays available; no default adoption.

Workspace1 GiB/two512 MiB files, local-file plan1518708626 bytes, plus104 MiB oracle/
profiles/binaries, expected under1.7 GiB new retention, unchanged2 GiB ceiling.
Same approved HPC1 H200,512 MiB aggregate owned-device cap,4 CPU cores/16 GiB
requested RAM/12 GiB process RSS/8 GiB Go soft cap,4 GiB scratch,20-minute controller/
30-minute scheduler. Go1.27.3/GCC14.2.0/CUDA12.9.1 sm90. Device plan320 MiB leaves
192 MiB below the owned-device cap; driver/context are separate on a full H200.
Public dry-run validates dimensions/caps and creates no files/backend. Existing
bounded transform measurements and94093 provide headroom; CLI600-second guard.
Projected encoding20–90 seconds/controller1–5 minutes after start excluding queue;
runtime penalty remains unknown, including possible fewer-worker CPU regression.

## Boundaries and next gate

Same profiled fixed-order warm HPC NFS as prior runs; comparison is against a
prior baseline, not a contemporaneous repeated pair. Tile/fusion/transpose change
together, no isolated or consumer-GPU/laptop/SSD/full-s18 speedup claim. CLI includes
code scan/setup/profile flush; API/encoding clocks narrower. Reference/build/hash/
profile processing outside CLI; historical reference profile labelled as copied.
Full s16–18 streaming/remote adapters/numerical restart unvalidated.

```sh
python3 -B experiments/streaming-s13-large-tiles/test_controller.py
python3 -B experiments/streaming-s13-large-tiles/run.py --check
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-s13-large-tiles/slurm-%j.log \
 experiments/streaming-s13-large-tiles/run.sbatch tiles-01 --revision COMMITTED_REVISION
```

On completion verify frozen source/reuse/output/commit/profiles/guards, record
actual memory and phase/call/byte changes, select explicit target-buffer settings.
Then prepare larger complete data/storage/runtime admission; avoid unrelated small
validation. Current2 GiB retained-storage limit cannot fit s14's4 GiB workfiles,
so full larger jobs need a concrete reviewed storage increase before submission.
Source/receipt/results linked after submission.

## Submission94094

[Immutable receipt](submission-tiles-01.json), sourceba0e895b,
1138 committed inputs and pinned CPU94092 result/reference-profile hashes passed
preflight. [Results](runs/tiles-01/), [Slurm log](slurm-94094.log), raw retained data
`.cache/liftrs/streaming-s13-large-tiles/tiles-01/`. Existing admitted limits unchanged;
actual output-agreement/runtime/RSS/device results verified below. Projected controller1–5
minutes after start excluding queue. No default adoption/reference rerun. Completion
notifier registered outside Git; yield without polling.

## Verified result94094

[Independent analyzer](analyze.py), [analysis](runs/tiles-01/analysis.json),
[saved results/reference/CLI profiles](runs/tiles-01/), [receipt](submission-tiles-01.json).
All1138 frozen inputs,1627372318 raw retained bytes, pinned CPU reference/code/input/
commit/profiles/guards and104 MiB tightly packed output pass. Same output SHA as
94092/94093. No preprocessing/reference rerun; historical native oracle shares
arithmetic, not a full independent Go proof. Controller107.816 seconds.

| s13 HPC1 H200/4core setting | Encoding runtime | Initial CLI runtime | Sampled peak process-group RSS | Owned GPU memory |
|---|---|---|---|---|
|4 MiB tiles,94093 |44.786 seconds |47.096 seconds |186.469 MiB |16.257 MiB |
|64 MiB tiles,94094 |40.093 seconds |42.382 seconds |743.926 MiB |256.257 MiB |

Backend setup0.98465 seconds, ordinary recovery0.95607 seconds. Larger planned host
282.983 MiB+1 MiB reserve, device320 MiB including64 MiB reserve; actual RSS is
larger than principal buffers and includes phase/allocator/runtime/context effects,
which are not separately attributed. Metadata host635.070 KiB, not total memory.
Work1 GiB/raw retained1.516 GiB unchanged. Encoding improved about10.5%, for about
4 times host RSS and15.8 times owned device memory. Both settings remain explicit;
use the faster measured setting when its admitted budgets fit, smaller mode when
memory constrains it. No implicit default or consumer-GPU prediction.

Taylor28.389→18.446 seconds, but rows/columns5.796→10.866 seconds; transpose5.341→5.362
seconds. Larger batches/fusion/edge change together, and measurements are separate
profiled warm-NFS allocations; no isolated cause/general speedup claim. Coefficient
reads504823→99174/writes465291→91375; read bytes22456568740→9437645732, write
bytes8757460992→6475956224. Packed input reads12→1, same19380457 bytes. Output
ordering/packing3.146 seconds, same104 MiB output and logical output bytes.

Next [concrete s14 resource plan](../streaming-client-s14/report.md) reuses verified
laptop s14 online code/packed output and reconstructs its seed71 input in bounded
memory, avoiding new preprocessing/reference encoding. CPU then GPU;8 GiB new
retention and longer controller/deadline limits require agreement before submission.
Full s16–18 streaming/remote adapters/numerical restart unvalidated.
