# Complete streaming client at s10

STREAM-020. **Complete CPU/CUDA CLI validation passed93924.** [Runner](run.sbatch), [configuration](run.py),
[shared controller](../streaming-client-cli/run.py), [controller regression](test_controller.py),
[shared independent Go reference](../../encoding/liftrs-shared/streaming_cli_fixture_test.go),
[CLI guide](../../docs/streaming-client.md#command-line-wrapper).
[Independent analyzer](analyze.py). Source df242d96; [receipt](submission-s10-01.json), [saved results](runs/s10-01/results.json).

## Reuse and method

Read-only genuine s10,t5,N1048576,K146641 artifacts from
[verified preprocessing82199](../distributed-discovery-restart/report.md#verified-outcome82199),
[saved provenance](../distributed-discovery-restart/runs/recovery-01/results.json),
revision0f02d726e55107fe716fe16826ab7f985a73a91d:
`.cache/liftrs/distributed-discovery-restart/recovery-01/cold/s10-code.bin`
(4780897 bytes,SHA3ab552f2ea40fe7b8ee39e2aabde2852f8fc536e9945fb7237fee188f357877e)
and`s10-support.bin` (1173128 bytes,SHA21571d985385cf06cab68d9089c74879048b3f9a00592a5880798a5899cd4693).
Verify both against published cache seals before copying to a fresh namespace;
no preprocessing or discovery. This historical support is uint64 little-endian,
unlike the uint32 s8 fixture. Test-only manifest specifies that width explicitly.
Independent Go orbit/prefix/array-FFT/canonical-map plus bit-address packing uses
seed530019, field values0..1023. Packed input183302 bytes, packed output1310720
bytes; unused high input bits remain zero. Reference arrays are outside CLI clocks
and inside job RSS/profile; they are not production streaming allocations.

Reuse the s8 controller, API and CLI, without duplicate encoding. CPU fresh then
CUDA fresh, each preceded by ordinary header-only dry run and followed by a
separate CGO-disabled CLI recovery. All source/input/commit/payload SHA, identical
Go-reference output, resource/ownership reports, JSON/stderr/profiles and guard
results must pass. Preserve each completed arm before any later failure. Full
phase/call/traffic counters remain available; profile both commands. Target Go
reference120 seconds, each CLI arm300 seconds, controller20 minutes, Slurm30 minutes.

## Resource and runtime trade-offs

HPC1 H200,4 CPU cores,16 GiB requested RAM/12 GiB RSS guard/8 GiB Go soft cap,
512 MiB aggregate owned-device cap with64 MiB metadata reserve (context extra),
2 GiB new retained cache/4 GiB scratch. Same approved subset; no increase.
Go1.27.3/GCC14.2.0/CUDA12.9.1 sm90. Shared-node preflight checks paths/source,
retained hashes, memory headroom, fresh output ownership and tile capacity.

Explicit1 MiB tiles,512 transpose edge,8 fused levels, packed Taylor reads,
bucket8/64 KiB tag/chunks/4 KiB per-bucket queue;32 MiB principal host cap/8 MiB
backend-host reserve. The full1024-column fused block fits exactly262144 words.
Compared with the s8 run's64 KiB tiles, increased bounded memory can amortize
native/GPU calls and file I/O. It is an experiment option, not a new default.
Two workfiles total16 MiB per backend; raw retention under64 MiB plus binaries/
plugin. Exact aggregate capacity and actual owned memory are saved before encoding;
RSS, filesystem cache and driver/context are distinct. Estimated controller2–8
minutes excluding queue, not a measured runtime; full s18 runtime remains unknown.

CLI wall includes preflight/profile flush; API total includes code scan/backend
setup, encoding excludes them. Reference, compilation, hashes/readback and profile
analysis are inside controller but outside CLI clocks. Warm fixed-order profiled
HPC NFS is not laptop/SSD/consumer-GPU latency. Size, field width, message and tiles
change together; no isolated scaling ratio or speedup claim. No new arithmetic,
synthetic/sanitizer suite or memory-saving default. Numerical restart, remote
adapters and full s16–18 streaming remain unvalidated.

```sh
python3 -B experiments/streaming-client-cli/test_controller.py
python3 -B experiments/streaming-client-s10/test_controller.py
python3 -B experiments/streaming-client-s10/run.py --check
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-client-s10/slurm-%j.log \
 experiments/streaming-client-s10/run.sbatch s10-01 --revision COMMITTED_REVISION
```

After the completion notice, reconcile frozen source, reference/CLI files, SHA,
profiles and resource guards, update the main scaling reference, then use measured
complete bottlenecks to choose further runtime optimization or size progression.

## Prepared preflight

Retained code/support bytes independently matched published82199 seals. Ordinary
CLI from ddbaf387 header-only dry-ran both s10 recipes with deliberately absent
message/plugin and no output creation, confirming the unchanged public planner:
encoding host12831751 bytes plus1048576 managed reserve; GPU plan71303168 bytes
(68 MiB, includes64 MiB reserve); workfiles16777216 bytes; input183302/output1310720
bytes; complete local-file plan23445351 bytes per backend. These are admitted
capacities, not measured RSS or actual GPU ownership. Source fixture/controller
ordinary and combined-native tests, combined vet, shell and runner checks passed.

## Submission93924

[Immutable receipt](submission-s10-01.json), source df242d96,
1117 committed source inputs and both retained preprocessing hashes passed preflight.
[Results](runs/s10-01/), [Slurm log](slurm-93924.log), raw cache
`.cache/liftrs/streaming-client-s10/s10-01/`. Same admitted validation budget.
The initial estimate was2–8 minutes excluding queue; measured controller77.810
seconds and reference/CLI results are verified below. Completion notifier registered outside Git;
no agent monitoring. Submission is not success.

## Verified result93924

[Independent analysis](runs/s10-01/analysis.json), [analyzer](analyze.py),
[reference](runs/s10-01/fixture.json), [CLI reports/profiles/logs](runs/s10-01/).
All1117 producing source files and43633483 retained raw bytes reconcile, including
source/preprocessing/input/commit bindings and full independent Go output SHA.
Packed input183302 bytes and packed output1310720 bytes are tight10-bit values;
both backends match the Go bit-address reference. Reference4.09310 seconds,
outside CLI latency. Controller77.810 seconds includes builds/reference/checks.
All commands/guards passed. No preprocessing rerun or untracked useful-cache deletion.

| HPC backend | Initial CLI runtime | API runtime | Encoding runtime | Setup runtime | Ordinary CLI recovery runtime | Sampled peak process-group RSS |
|---|---|---|---|---|---|---|
| CPU,4 workers |1.76015 seconds |1.75325 seconds |1.71567 seconds |0.00374 seconds |0.04546 seconds |36.285 MiB |
| CPU/CUDA,1 H200 |1.96103 seconds |1.95648 seconds |0.83598 seconds |1.08528 seconds |0.04915 seconds |158.336 MiB |

Backend-owned host capacities244.242/256.234 KiB; GPU-owned4.093 MiB, context extra.
Principal plan12.237 MiB plus1 MiB managed host reserve, GPU plan68 MiB including
64 MiB reserve. Workfiles16 MiB per backend; all raw retained payloads41.612 MiB.
Short ordinary recovery samples were absent; zero samples are not zero process RAM.

The GPU encoding phase was about2.05 times faster than CPU in this paired case;
initial CLI still includes cold GPU setup and is slightly slower. These are one
profiled fixed-order warm HPC NFS pair, not universal hardware/size speedups.
CPU row/column computation0.588/0.421 seconds falls to0.040/0.041 seconds on GPU;
transpose remains0.332/0.365 seconds and Taylor0.198/0.237 seconds. Coefficient
stage still makes15157 logical reads/14510 writes. The Go CPU profile is sampled,
not a CUDA kernel profiler or direct measurement of NFS waiting.

Next [contiguous transpose I/O](../streaming-contiguous-io/report.md) combines full
row-band reads/writes and uses an explicit4 MiB tile/1024 edge on this same retained
shape/message. It spends12 MiB more principal host capacity and8 MiB more reserved
GPU capacity to reduce call count; no default schedule change. Full s16–18 streaming,
remote adapters and numerical restart remain unvalidated.
