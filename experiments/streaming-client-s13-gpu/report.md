# Complete GPU streaming client at s13

STREAM-024. Prepared; no GPU result claimed. [Runner](run.sbatch),
[configuration](run.py), [controller/reuse regression](test_controller.py),
[shared controller](../streaming-client-cli/run.py), [analyzer](analyze.py),
[CLI guide](../../docs/streaming-client.md#command-line-wrapper).

## Trusted reference reuse and scope

Same genuine s13,t5,N67108864,K11926435 code/message as
[passed CPU streaming94092](../streaming-client-s13/report.md#verified-result94092).
Read-only original code `.cache/liftrs/local-resources/7554a29d6de9f793/s13-online.bin`,
SHA f9992fa0a354d1154e73ccf110899abd96fb3f08b532fc2ae8a8aa1cfb0b7c47,
verified laptop-export provenance linked in CPU report; new measurement is HPC.
Copy code to new namespace after published calibration seals match, no preprocessing.

Reuse CPU94092's retained input and packed resident-native oracle from
`.cache/liftrs/streaming-client-s13/cpu-01/data/`. Pin exact94092 results SHA and
reference-profile SHA in [configuration](run.py). Validate completed job identity,
shape/code/reference kind, result digest, each retained input/oracle size+SHA,
oracle's output digest; copy input/oracle and rehash the copies. Copy original
reference profile with pinned checksum, record original paths/job/revision/digests
and label it **historical, not re-executed or current-job allocation**. Do not compile
or rerun the large reference test. CPU workfiles/output remain intact. Failure or
mismatch refuses reuse; no implicit regeneration, deletion or altered message.

Oracle is the existing resident64-bit native path plus independent bit packing;
it shares arithmetic with streaming32-bit/native/GPU paths and provides narrower
layout/pipeline agreement, not independent full Go arithmetic. Independent small
Go validation remains through s10. Expected packed output104 MiB SHA:
`4f29904e0411134780c88b4fc12fd2b37696272110e8a074a389a6d6afc81369`.
Input19380457 bytes, output109051904 bytes, tight13-bit packing; no permutation/
masking/network upload/download/numerical restart.

## Resource and time plan

One explicit CPU/CUDA hybrid fresh CLI and ordinary CGO-disabled header-only dry
run/recovery. Reuse shared scheduler, CPU fused Taylor/canonical tags and GPU
vectors/high-window/product callbacks. Same CPU4workers,4 MiB tile/1024 edge,
prefix8/full7 fused levels, packed Taylor reads, bucket8/64 KiB tag/chunks/4 KiB
queues. No production arithmetic/API or schedule-default change. Each completed
phase/report/profile retained; native/CLI progress and automatic guards remain.

Ordinary public dry run: principal host27394049 bytes (26.125 MiB), managed1 MiB
reserve, included CPU vector scratch524288 bytes, GPU83886080 bytes (80 MiB,
includes64 MiB reserve). Actual device ownership, context/runtime/cache and RSS
must be measured separately. Work1 GiB/two512 MiB files, local-file plan1518708626
bytes, plus104 MiB copied oracle/profiles/binaries; expected new retention under
1.7 GiB, below2 GiB guard. Existing CPU retained files not counted as new copied
work and not deleted; new GPU namespace has its own files. No larger tile/memory
trade-off is introduced, only backend choice within admitted capacities.

Existing approved HPC subset:1 H200,512 MiB aggregate owned-device cap,4 CPU cores,
16 GiB requested RAM/12 GiB process RSS/8 GiB Go soft cap,2 GiB new cache/4 GiB
scratch,20-minute controller/30-minute scheduler. Go1.27.3/GCC14.2.0/CUDA12.9.1 sm90.
CPU94092 encoding142.954 seconds, with rows/columns100.367 seconds and Taylor29.782
seconds, suggests GPU encoding roughly30–120 seconds (projection; transfer/windows/
NFS unmeasured for this full shape); controller1–5 minutes after start excluding
queue. Per-CLI600-second cutoff, existing guards with headroom; reference114.223
seconds is historical, not repeated. Build/profile summaries/I/O checks outside CLI.

Fixed-order profiled warm HPC NFS and H200 are not laptop/SSD/consumer-GPU timing.
CPU and GPU runs are separate allocations; no repeated/isolated hardware speedup
claim. Report setup-inclusive CLI/API and encoding separately, along with actual
RSS/device ownership and coefficient/output traffic. Full s16–18 streaming unrun.

```sh
python3 -B experiments/streaming-client-s13-gpu/test_controller.py
python3 -B experiments/streaming-client-s13-gpu/run.py --check
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-client-s13-gpu/slurm-%j.log \
 experiments/streaming-client-s13-gpu/run.sbatch gpu-01 --revision COMMITTED_REVISION
```

After terminal notice reconcile frozen source/reference-reuse provenance/packed
output/commit/profiles/guards and update primary reference; choose the next larger
source/storage/runtime budget from complete measured CPU/GPU bottlenecks. Source,
receipt and results linked at submission. No unrelated small validation suite.

## Submission94093

[Immutable receipt](submission-gpu-01.json), source5636011b,
1134 committed inputs and pinned CPU94092 result/reference-profile hashes passed
preflight. [Results](runs/gpu-01/), [Slurm log](slurm-94093.log), raw retained data
`.cache/liftrs/streaming-client-s13-gpu/gpu-01/`. Existing admitted limits unchanged;
actual GPU/reference-agreement/runtime/RSS results pending. Projected controller1–5
minutes after start excluding queue. Historical reference not rerun. Completion
notifier registered outside Git; yield without polling.
