# Complete Taylor fusion schedule comparison

STREAM-022. Prepared; no new result claimed. [Runner](run.sbatch),
[configuration](run.py), [controller regression](test_controller.py),
[shared CLI controller](../streaming-client-cli/run.py), [analyzer](analyze.py),
[CLI/client guide](../../docs/streaming-client.md),
[existing shared FFT](../../encoding/liftrs-shared/streaming_fft.go).
No production encoding/kernel change in this work item. The existing scalar-Horner
FFT regression also covers full fusion, forward/inverse and4/8-byte slots.

## Method and source

Same retained genuine s10,t5,N1048576,K146641 preprocessing, code/support SHA,
dense seed530019 packed message and independent Go reference as
[93930](../streaming-contiguous-io/report.md#verified-result93930), sourced from
[verified82199](../distributed-discovery-restart/report.md#verified-outcome82199).
The [shared s10 configuration](../streaming-client-s10/run.py) pins both artifact
hashes, paths and source provenance; recheck before copying, no preprocessing rerun.
Input183302 bytes/output1310720 bytes, tight10-bit packing and identical oracle.

Build native/CUDA CLI, ordinary CLI and Go reference once. Run four explicit
fresh isolated sessions: f8-cpu,f8-cuda,f10-cpu,f10-cuda. Each has an ordinary
header-only dry run, fresh CLI profile/progress/JSON and ordinary output recovery.
All source/revision/input/commit/profile/byte/oracle/resource checks remain; every
finished arm is saved before later work. Controller validates schedule coverage
and namespace isolation. Same tile4 MiB/transpose1024, bucket8/64 KiB tag/chunks/
4 KiB queues,4 CPU workers, packed Taylor reads. Only fused levels differ8→10.
Go reference arrays/setup are test-only, outside CLI clocks and inside job RSS.

## Runtime/memory trade-off

At s10 the full1024-column/1024-row block and prefix512-column/1024-row block fit
existing tiles. Fusion10 covers all Taylor stages using the existing native CPU
fused-block callback; at fusion8, the remaining stages use native windows on CPU
or CUDA windows on hybrid. Thus the comparison exchanges remaining GPU-window
work/transfers and file passes for CPU block work. No extra transform, buffers or
workfile capacity; exact call/byte and time changes must be measured, not assumed
free. The larger CPU block can use fewer independent workers, another reason to
measure complete latency. Both settings remain explicit; no default is changed.

Both plans: principal host25414663 bytes (24.237 MiB) plus1 MiB managed reserve,
GPU79691776 bytes (76 MiB, includes64 MiB reserve); runtime/context/cache extra.
Actual ownership/RSS separate. Two16 MiB-workfile sessions per backend, four total;
under128 MiB raw retention plus binaries/plugin, versus under64 MiB for one schedule.
This extra retained experiment data remains inside the approved2 GiB ceiling;
a single selected schedule still needs only16 MiB of work files. Old caches kept.

Existing HPC admission:1 H200,4 cores/16 GiB requested RAM,12 GiB process RSS guard,
8 GiB Go soft cap,512 MiB aggregate owned-device cap,2 GiB new retained cache/
4 GiB scratch,20-minute controller/30-minute scheduler. Go1.27.3/GCC14.2.0/
CUDA12.9.1 sm90. Both fusion10 public plans dry-run within identical capacities
without output creation using the ordinary CLI. Shared regression covers exact
schedules, namespace collisions/missing cases and wrong fusion metadata.
Reference120 seconds and each CLI300 seconds have measured headroom; estimate
controller1–4 minutes excluding queue (projection). No new kernel/synthetic/
sanitizer suite for unchanged arithmetic. Profiles/phase/progress/guards active.

CLI wall includes preflight/profile flush; API includes source scan/setup; encoding
excludes setup. Reference/build/hash/profile summary outside CLI, inside controller.
Fixed-order profiled warm HPC NFS, one sample per schedule/backend. Compare within
backend and setup-inclusive clocks separately; no full-size/laptop/SSD/consumer-GPU
speedup claim. Full s16–18 streaming/numerical restart/remote adapters remain unrun.

```sh
python3 -B experiments/streaming-taylor-schedules/test_controller.py
python3 -B experiments/streaming-taylor-schedules/run.py --check
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-taylor-schedules/slurm-%j.log \
 experiments/streaming-taylor-schedules/run.sbatch fusion-01 --revision COMMITTED_REVISION
```

After terminal notice, reconcile frozen source/reference/files/bindings/guards,
compare Taylor and complete runtimes/call/traffic and memory, then update the
primary reference. Use the best measured schedule to prepare a larger complete
case, reviewing retained source availability and storage/runtime admission rather
than adding unrelated small validation. Source/receipt/results linked on submission.

## Submission94084

[Immutable receipt](submission-fusion-01.json), source0edf59a9,
1126 committed inputs and retained code/support hashes passed preflight.
[Results](runs/fusion-01/), [Slurm log](slurm-94084.log), raw retained data
`.cache/liftrs/streaming-taylor-schedules/fusion-01/`. Existing admitted limits
unchanged; measured correctness/runtime/ownership results pending. Estimate1–4
minutes after start excluding queue; register ignored notifier and yield, no polling.
