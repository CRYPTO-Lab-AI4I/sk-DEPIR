# Low-memory streaming-client resource model

SCALING-205; revised SCALING-206/207, 2026-12-07. **Full-size s16–18 projections; no full-size streaming measurement.**
Complete local CPU/CUDA streaming now passes through s13; see the maintained
status for current results. Older implementation statements below describe the
original reference paths, not the subsequently added shared streaming client.
[Model and self-checks](model.py), [generated estimates](estimates.json),
[implementation plan](../../docs/encoding-scaling.md#low-memory-streaming-client-plan-scaling-205),
[maintained status](../../docs/encoding-status.md#low-memory-streaming-client-target).

## Reproduction and evidence

```sh
python3 -B experiments/streaming-client-plan/model.py
```

This completes in less than a second; it allocates no database/work files and
launches no job. The source baseline is commit24aa58f; producing script and
assumptions are committed with this report. Exact counts come from verified code
at s16/s17/s18: K=918672421/3876566203/16300262095, N=2^(2s), m2/t5. The s18
artifact size is checked against the passed85695 publication. See
[wide resident allocation formulas](../../encoding/liftrs-shared/scaling_wide_cpp.go),
[current disk schedule](../../encoding/liftrs-cpp/disk_online.hpp),
[disk transforms](../../encoding/liftrs-cpp/disk_matrix.hpp), and
[measured s16 disk run74253](../encoding-table/report.md#completed-disk-s16).
The older reference disk encoder owns full input/output RAM arrays, and its
32-bit extension implementation stops at s16. The proposed path removes both
arrays, supports the appropriate extension width and adds bounded canonical
ordering; the existing disk measurement does not validate those changes.

## Proposed client architecture and memory budget

Shared SSD storage and logical encoding schedule with **CPU and optional local
CUDA tile execution in the initial work**, native C++ arithmetic/I/O kernels and
Go orchestration. CPU builds require neither CUDA nor MPI. Explicit backend
selection changes local execution, not representation or code parameters.
Existing host-backed CUDA still holds complete host arrays and stops at s16;
its transfer/kernel logic is reusable, not a finished low-memory s18 backend.
[Existing adapter](../../encoding/liftrs-shared/cuda_host.go),
[backed CUDA kernels](../../encoding/liftrs-cuda/backed.hpp),
[wide tile/storage kernels](../../encoding/liftrs-cuda/rank_storage.cuh).
Apple GPU support requires a later Metal adapter; CUDA does not cover it. Message input and final packed output are chunked. Two mutable
files hold the transform arrays. The final coefficient-to-grid coordinate map
uses the same mathematical ordering as existing encoders. This is separate from
secret permutation/masking, both explicitly deferred until mathematical encoding
is feasible. The output is an unmasked mathematical codeword, not a complete
stored PIR database encoding.

Initial deployment target: **16 GiB laptop RAM, 4–8 CPU workers**, configured
native buffers at most4 GiB and target whole-process RSS at most8 GiB. Keep queues,
thread scratch, metadata and source/sink buffers inside that RSS target. A
**32 GiB small server, 8–16 workers**, may explicitly select a larger buffer budget
(up to16 GiB target process RSS) for larger I/O batches. These are engineering
targets, not measured requirements or hard whole-system bounds. Filesystem cache,
dirty writeback, runtime and OS memory must be observed; Linux cgroup totals and
macOS memory-pressure observations are different evidence. Do not equate an8 GiB
RSS limit with an8 GiB client requirement or rely on swap to meet the target.

### Proposed local-GPU profile

The CPU RAM/storage table remains the common starting model. For the CUDA tile
prototype, propose a **512 MiB owned-device cap**,64 MiB payload tiles, up to four
device payload buffers (256 MiB) and128 MiB pinned host staging. All pinned and
pageable host buffers fit inside the4 GiB native pool; host context/runtime must
fit the8 GiB process RSS target. Two concurrent transfers are a later measured
option, not an unbounded queue. These are configuration design targets, **not an
approved GPU allocation or measured minimum VRAM requirement**. Context/driver
memory is additional device use and must be measured; the512 MiB cap is not the
required physical GPU size. On a future unified-memory backend, GPU buffers also
consume host physical RAM and must be included without double counting.

No speedup or total host-device transfer estimate is available for this new SSD
schedule. Measure CPU time, GPU time, host-device copies and SSD I/O together.
Keep the same two-file storage model; GPU acceleration does not remove its
capacity or network costs. If GPU-specific ordering or extra storage is proposed,
revise the model explicitly. Initial H200 validation with small allocation caps
would establish correctness/resource behavior, not laptop-GPU latency.

Local SSD is the working store. Remote object storage is the public artifact
source and final packed sink, not the normal transform scratch store. Keep the
source/sink interfaces independent of a provider. Initially stream-download the
existing artifact to a verified local cache using its trusted manifest SHA; reuse
that cache for subsequent encodes. No Hugging Face publication is implied.
Direct uncached ranges require additional trusted chunk hashes and a separately
measured retry/traffic policy; they are not necessary for the first implementation.

## Storage and network projections

All quantities below are GiB (2^30 bytes). Input is tightly packed plaintext;
its runtime representation must be decoded in tiles, not a whole uint32 slice.
The local reserve includes a full artifact cache, a packed output staging file,
an input copy and20% additional space. The20% allowance is a planning choice;
filesystem snapshots, extra copies and additional recovery generations need more.
A direct upload can omit full packed staging after that sink is validated.
The two mutable files do not guarantee recovery of interrupted in-place
transforms. Download/upload and immutable-source ordering phases can resume;
encoding may need to restart from cached input after an interrupted transform.
An optional retained full-width checkpoint adds512 GiB at s18 and additional
copy time/I/O (about614 GiB extra storage with20% margin); it requires a separate
trade-off choice and is excluded from the table. No cost-free arithmetic restart
is claimed.

| s | Packed input | Required encoding artifact | Two reused work files | Packed output | Local reserve incl.20% | Suggested SSD capacity class |
|---|---:|---:|---:|---:|---:|---|
| 16 |1.71 GiB |19.42 GiB |64 GiB |8 GiB |112 GiB |256 GB |
| 17 |7.67 GiB |142.44 GiB |256 GiB |34 GiB |528 GiB |1 TB |
| 18 |34.16 GiB |572.72 GiB |1024 GiB |144 GiB |2130 GiB (2.08 TiB) |4 TB |

SSD capacity classes are decimal advertised sizes, not benchmarked products:
1 TB is about931 GiB,4 TB about3725 GiB. These estimates assume sufficient free
space on that device; the client OS and unrelated files are additional.

The transform-only s16 disk implementation used32 GiB of work files. Our simple
64-bit tagged ordering design increases that to64 GiB; this is a deliberate
storage/time trade-off to remove the full RAM output, not a free memory saving.
At s17/s18, each transform word already occupies8 bytes, so ordering reuses the
same two files without increasing their maximum extent. No third full-size
ordering or canonical-output file is budgeted. Implementing this reuse is an
acceptance requirement; extra full-size copies must trigger a revised inventory.

| s | Cold download + upload | Ideal network floor at100 Mbit/s both ways | At1 Gbit/s both ways |
|---|---:|---:|---:|
| 16 |27.42 GiB |39 min |4 min |
| 17 |176.44 GiB |4 h13 min |25 min |
| 18 |716.72 GiB |17 h6 min |1 h43 min |

These are aggregate transfer time floors, not encoding latency or guaranteed
link rates. A warm artifact cache removes the download (s18 upload remains144 GiB).
Retries/protocol overhead and independent final verification can add time;
compute and transfers may overlap. The full889.446 GiB s18 preprocessing bundle
is not required by the client: only its572.723 GiB encoding artifact is assumed.

## Canonical output ordering with bounded memory

The existing mathematical encoder scatters coefficients into canonical grid
positions. Simply replacing its output pointer with an append-only sink would
produce the wrong order. The reference bounded-memory candidate, subject to runtime comparison, is:

1. Once the final inverse transform completes, read its coefficient file in
   tiles, compute each canonical coordinate with the existing primitive-generator
   mapping, and write64-bit `(position << s) | value` records into the other work
   file. Include the zero-coordinate parity value; use no N-sized orbit map.
2. Reuse those two files for external radix ordering by canonical position,
   with bounded per-bucket buffers and byte-sized digits (four passes at s16,
   five at s17/s18). All54 position/value bits at s18 fit in64 bits. Counts and
   offsets are checked; output must contain every coordinate exactly once.
3. Read ordered records sequentially, check value ranges and coordinate order,
   pack exactly s bits/value, and feed bounded chunks to the output sink.

This adds local traffic: about0.34 TiB at s16,1.66 TiB at s17 and6.64 TiB at s18,
including optional packed staging writes. It is not secret permutation. A
blocked alternative must be compared early if the cost map identifies a material
opportunity; do not lock in the five-pass route before that review. Select by
complete ordering/packing/sink time within admitted memory/storage, and disclose
any changed footprint or traffic.
The formulas are a proposed record-pass inventory, not a measured sorter.

## Runtime and I/O: avoid an unjustified laptop ETA

Measured s16 disk encoding took **10 h12 min40 s on16 native HPC workers**,
3.878 TiB logical reads and0.808 TiB writes. It used19.469 GiB sampled process RSS;
sampled RSS plus tracked residency reached78.736 GiB and was not a true physical
memory total. This does not demonstrate the proposed16 GiB laptop profile.

Scaling that old I/O by N times extension-word width gives the following warning
baseline. Width doubles above s16; ignoring that would understate traffic by2x.
The illustrative time also scales by transform dimension. It holds worker count,
CPU/cache/filesystem behavior fixed, so it is neither a laptop ETA nor a bound.

| s | Naive old-schedule reads+writes | Proposed output-ordering traffic, extra | Illustrative same16-worker encoding time |
|---|---:|---:|---|
| 16 |4.69 TiB |0.34 TiB |10.2 h measured baseline, ordering not included |
| 17 |37.49 TiB |1.66 TiB |87 h (~3.6 days), projection |
| 18 |149.95 TiB |6.64 TiB |368 h (~15 days), projection |

A literal wider port is therefore **not yet a practical s18 laptop plan**.
An initial client could take days to weeks, and a slower laptop could exceed
these reference-equivalent times. We will not promise a shorter duration without
measurements. The implementation must batch transposes and column operations,
keep local vector work in RAM, and reduce repeated Taylor/transform file traffic
where dependencies permit. Larger batches explicitly trade more RAM for less
I/O/call overhead. Two files remain on SSD; intermediate arrays are not sent over
the network. Record logical traffic/call sizes and physical I/O separately;
large logical counts do not directly predict SSD writes, bandwidth or wear.

First measure the new schedule and output ordering under the selected RAM cap,
then estimate larger runs from observed progress and pass counts. Reaching
bounded RAM alone is not the performance acceptance criterion. Before a costly
s18 run, present updated runtime/traffic estimates so the user can decide whether
the cost is acceptable. Smaller-code application partitioning is a separate
possible design decision, not a silent substitute for the requested s18 encoder.


## Immediate implementation handoff (SCALING-206/207)

[Concrete work packages](../../docs/encoding-scaling.md#next-concrete-work-packages-scaling-206)
now start with **STREAM-000: bottleneck and schedule audit**, alongside the
STREAM-001 resource/cost inventory. Reuse existing profiles before requesting
new measurements. Rank repeated Taylor/transpose passes, tiny file calls,
GPU round trips, zero/padded work and output ordering by complete runtime impact.
Compare alternative layouts/fusion/justified algorithms before fixing the driver.
Consider caching/delegating reusable public-code work to preprocessing, while
accounting for any additional artifact bytes, cold downloads and storage; never
delegate database/secret-dependent computation through that optimization.

STREAM-002 requires matched CPU/CUDA correctness and complete batch costs,
including transfers and synchronization. STREAM-003 must improve dominant I/O
costs before large integration runs; STREAM-004 compares complete canonical
ordering/packing/sink costs early. STREAM-005 accounts for setup, integrity,
checkpoint and upload overhead. STREAM-006 is the final scaling decision, not
the first performance evaluation.

For every candidate record measured/estimated/unknown host/device memory,
storage capacity/traffic, transfer volume, cold/warm setup and complete latency
at matched inputs and budgets. Preserve all required checks; account for overlap
without summing nested timers. A slower mode must be justified by the memory
constraint and remain explicit when faster paths fit.

**A correct low-RAM encoder with an unsuitable runtime is not acceptance.**
The ~15-day old-schedule CPU extrapolation is not an accepted target. Before a
costly s18 run, provide measured representative phase costs, revised traffic and
a credible end-to-end range for an acceptable-runtime decision. No arbitrary
speedup factor or laptop ETA is promised by this revision. Unknown hardware
throughput and the current data-movement schedule are reasons for targeted
measurement and optimization, not immediate full-scale benchmarking.

Disk/network size projections remain the reference design, not proof that the
layout is optimal. Revise this model and maintained tables if the selected
algorithm/layout changes their requirements. No numerical implementation or
experiment was performed during this planning revision; CPU timing extrapolations
must not be presented as GPU estimates. Metal and secret permutation/masking
remain deferred; no resource budget is increased.

## RAM versus disk clarification (2026-12-08)

Retained-file experiment caps are persistent **disk**, separate from requested
RAM and sampled process RSS. For example, proposed s14 retention8 GiB caps an
estimated6.148 GiB including4 GiB work and a duplicate448 MiB test oracle. Host
request remains16 GiB /12 GiB RSS guard, not8 GiB. Real clients omit the test oracle.
For s16–18, the profile remains16 GiB RAM/4–8 CPU workers, target RSS at most8 GiB
and at most4 GiB native buffers;32 GiB servers may choose more. These are engineering
targets, not measured full-size requirements. Optional CUDA-owned buffers at most
512 MiB exclude context/driver and do not establish minimum physical VRAM. RAM
capacity is plausible, but optimized full-size runtime remains unknown.

The storage table includes full code cache, input, work, final output and20% spare.
A future authenticated remote input/output adapter could omit full code-cache and
output staging. Keeping input/two workfiles/20% margin yields78.853 GiB at s16,
316.406 GiB at s17 and1269.788 GiB (1.240 TiB) at s18. This is a conditional storage
scenario, not an implemented/validated mode or resource admission. It may incur
repeated downloads and needs trusted chunk verification/retries; network/runtime
costs remain unmeasured. Local1 TiB work at s18 remains. Avoid claiming practical
laptop s18 runtime from these capacities. Reproduce the scenario from the same model:

```sh
python3 -B - <<'PY'
import json
from pathlib import Path
for row in json.loads(Path('experiments/streaming-client-plan/estimates.json').read_text())['rows']:
    print(row['s'], 1.2*(row['packed_plaintext_GiB']+row['two_reused_work_files_GiB']), 'GiB')
PY
```
