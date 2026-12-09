# Retained-oracle s14 streaming: resource admission pending

STREAM-026. **Prepared, not submitted; deferred for the user-requested
[recomputation-free disk exploration](../streaming-workspace-study/report.md).
The previous storage/deadline request remains unapproved.**
A separate [GPU-only disk-saving trial](../streaming-disk-s14-gpu/report.md) now
fits the existing2 GiB new-data/deadline envelope by borrowing retained code and
consuming intermediates. It does not submit or approve these older standard-layout
CPU/GPU scripts or the longer CPU cutoff.
[CPU runner](run.sbatch), [GPU runner](run-gpu.sbatch),
[CPU configuration](run.py), [GPU configuration](run-gpu.py),
[controller regression](test_controller.py), [shared controller](../streaming-client-cli/run.py),
[seeded bounded fixture/regression](../../encoding/liftrs-shared/streaming_seeded_fixture_test.go),
[analyzer](analyze.py). No production encoding/kernel or default change.

## Existing verified source, no new preprocessing/reference encoding

Retained laptop s14,t5,N268435456,K50976325 data:
`.cache/liftrs/parallel-s14/s14-m2-t5/online.bin`,1277647153 bytes,
SHA256 `88d5ff39c5df8bdd4aa0f85fc19833ae673df95365b4fd862bb83936e5a0adf8`;
`word-packed.bin`,469762048 bytes (448 MiB), SHA256
`f56ca77b8b50416105b711f5d0399bee9fcd2f4fbd975587478ed2f22e9ed08c`.
[Verified laptop experiment](../parallel-s14/report.md),
[producing cached manifest](../parallel-s14/cached/results.json),
source9ac6ae86dee32d5d6f1387607c0d045e25fb14eb plus its frozen input seals.
Both retained file hashes were independently reread and match published cache seals.
Old code/packed word/support/generator files remain read-only and retained.

Historical output was checked at every systematic position and16 curve restrictions
with independent carryless base arithmetic, plus canonical/packed full hashes.
No independent full Go arithmetic reference exists at s14; this is agreement with
that validated resident native output, whose arithmetic is partially shared with
current CPU/GPU paths. This new measurement runs on **HPC**, distinct from laptop
provenance and old92.118-second/4.59 GiB resident laptop latency/memory.

Regenerate only its original message using Go1.27.3 `rand.New(rand.NewSource(71))`
and `Intn(1<<14)`, matching the producing source. A bounded64 KiB packed sink writes
89208569 bytes (85.076 MiB), with correct tail padding, progress, SHA and fsync;
no full input/output/database array. Streaming code verification checks trusted
SHA/ranges, and retained oracle is hashed with bounded buffers. Fixture profile
covers code/oracle checks and deterministic input preparation, **not new reference
encoding**; metadata reports zero reference runtime/workspace. Small full adapter
and boundary/flush tests compare against genuine independent Go/bit-address output.
The RNG is a benchmark fixture, not protocol randomness. Shared file-hash checks
use streaming buffers rather than reading multi-GiB workfiles into RAM.

## Proposed admitted resources: CPU first, GPU after evidence review

**“Retained data” is disk space, not RAM.** The proposed8 GiB is a per-job ceiling
for files kept after completion:4 GiB working files, about1.19 GiB copied public
code,85.076 MiB input,448 MiB encoded output and448 MiB extra test-reference output,
plus binaries/profiles/metadata. Estimated actual retention is6.148 GiB; a real
client would not need the duplicate test oracle. RAM is separately16 GiB requested
with a12 GiB process RSS guard; these are experiment limits, not measured client
requirements. No RAM increase is requested. The8 GiB disk/deadline request remains
pending; a clarification question is not resource approval.


| Per-job limit | Existing validation | Requested s14 |
|---|---|---|
| Retained disk files: cache/work/output |2 GiB |**8 GiB** |
| CLI worker deadline |10 minutes |**20 minutes** |
| Controller deadline |20 minutes |**30 minutes** |
| Slurm scheduler cutoff |30 minutes |**40 minutes** |
| Host request / process RSS guard / Go soft cap |16 GiB /12 GiB /8 GiB |Unchanged |
| CPU cores / nodes |4 /1 |Unchanged |
| GPU job |1 H200,512 MiB aggregate owned-device cap |Unchanged; CPU job uses0 GPUs |
| Scratch |4 GiB |Unchanged |

Two separate jobs with separate retained namespaces; do not submit GPU until CPU
terminal notice/evidence reconciliation. Maximum retained allocation8 GiB each,
16 GiB across both, actual projected about6.15 GiB each. No cache/work deletion to
make room. The filesystem reported12063306940416 bytes available during preflight;
capacity is not authorization. AGENTS.md says: “Capacity estimates are not
implementation support or authorization to increase experiment budgets.”
The existing2 GiB cap cannot fit **4 GiB of work files alone**, so no submission
is authorized yet. Source scripts/tests/docs can be prepared within current scope.

## Buffer and storage plan

Explicit64 MiB tiles/4096 transpose edge, prefix11/full10 fused levels derived from
8192/16384 columns,512 MiB principal host cap/8 MiB metadata reserve,4 workers,
packed Taylor reads, bucket8/64 KiB tag/chunks/4 KiB queues. Same shared CPU/native
and optional GPU windows/vector/product callbacks, no duplicated encoding logic.
At s13 this larger GPU setting was fastest measured but gained10.5% for much more
RAM; it stays explicit, and the smaller setting remains available. CPU s14 at this
setting is unmeasured; memory/work placement can change runtime.

Ordinary public dry run passed both backends: principal host307232769 bytes
(293 MiB plus1 byte), managed1 MiB reserve, device0 CPU /335544320 bytes GPU
(320 MiB including64 MiB reserve). Actual host RSS/device ownership/context/cache
unmeasured. Expected client RSS under2 GiB is only a projection. No resident oracle
arrays are loaded. Workfiles4294967296 bytes (4 GiB, two2 GiB files); local-file plan
6131978282 bytes includes code/input/output/metadata. Plus448 MiB copied oracle:
6601347114 bytes (6.148 GiB) before binaries/profiles, comfortably under8 GiB guard.
Packed output469762048 bytes is448 MiB with no slot-layout padding.

## Runtime and evidence boundaries

Projection: CPU encoding8–15 minutes/controller10–20 minutes; GPU encoding2–8
minutes/controller3–10 minutes after start excluding queue. Fourfold more points
than s13, larger field and matrix dimensions, different seed and fewer fused levels
make simple scaling unreliable. Longer20-minute CLI/30-minute controller/40-minute
scheduler cutoffs prevent tight-limit failures while keeping admission bounded.
No preprocessing or expensive resident reference is repeated. Save each completed
phase/report/profile before later checks, native/CLI progress and guards active.

CLI wall includes code scan/setup/profile flush; API/encoding narrower. Source
copy/hash/input preparation/build/readback/profile analysis outside CLI, inside
controller. Profiled warm HPC NFS, not laptop/SSD/consumer-GPU or full s18 timing.
Canonical output/source/input/commit/profile/resource checks and ordinary recovery
must pass. Existing kernel tests plus focused new fixture tests suffice; no extra
full sanitizer/calibration suite. Mathematical encoding only; secret permutation/
masking, remote download/upload and numerical restart remain deferred/unvalidated.

```sh
python3 -B experiments/streaming-client-s14/test_controller.py
python3 -B experiments/streaming-client-s14/run.py --check
python3 -B experiments/streaming-client-s14/run-gpu.py --check
# Only after explicit resource agreement and a frozen source commit:
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-client-s14/slurm-%j.log \
 experiments/streaming-client-s14/run.sbatch cpu-01 --revision COMMITTED_REVISION
# After CPU terminal notice/evidence review, same agreed per-job caps:
sbatch --parsable --output=experiments/streaming-client-s14/slurm-%j.log \
 experiments/streaming-client-s14/run-gpu.sbatch gpu-01 --revision COMMITTED_REVISION
# After respective terminal notice:
python3 -B experiments/streaming-client-s14/analyze.py cpu-01
python3 -B experiments/streaming-client-s14/analyze.py gpu-01
```

Review and freeze source, reconcile both retained source hashes and requested
plans, obtain budget agreement, then submit CPU and yield with receipt/notifier.
No job ID/results claimed. Full s16–18 streaming remains unvalidated.

## Frozen readiness, awaiting agreement

Prepared source **bca26aa02a72c2fcdf5b70f474f24763abb2911b**;1145 committed build inputs
passed snapshot preflight. Both retained code/oracle digests independently match
published cached seals. Ordinary and native/CUDA-tag streaming/CLI tests, full
small historical-reference adapter, packing boundary/flush tests, controller
namespace/resource/historical-reference checks, combined vet, shell and public
CPU/GPU dry runs pass. No full-size job, job ID or scheduler receipt exists yet.
Requested storage/deadline increases await explicit agreement; code and setup are
reviewable, no resource admission inferred from capacity or these tests.
