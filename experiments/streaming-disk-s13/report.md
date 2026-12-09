# Complete s13 disk-saving CPU/CUDA validation and batching

STREAM-034. **94480 passed; saved evidence verified.**
[Runner](run.py), [Slurm wrapper](run.sbatch),
[header-only preflight](preflight.py), [saved preflight](preflight.json),
[runner regression](test_runner.py), [shared CLI harness](../streaming-client-cli/run.py),
[preceding chunk measurement](../streaming-output-chunks/report.md#verified-result-94479).
Pinned source `675578b6777166d8b3a7c6d34e781f1511b9527e`.
[Receipt](submission.json), [results destination](runs/disk-01/),
[Slurm log destination](slurm-94480.log). Destinations may not exist before the
worker starts. Local completion notifier registered outside Git; no agent polling.

## Retained workload and scope

Reuse genuine s13/t5 (K11926435, N67108864), verified online code, 19380457-byte
packed input and 109051904-byte packed output. Original preprocessing provenance
is retained laptop/local-resources data; these measurements are HPC. The input,
oracle and original fixture profile are copied and hash-checked from
[94092](../streaming-client-s13/runs/cpu-01/results.json), with result/profile
hashes pinned in the runner. Its resident-C++ reference shares native arithmetic;
this is not an independent Go oracle. Small independent scalar/Go checks were
already passed in earlier gates. No preprocessing/reference encoding is rerun.

Both CPU and optional CUDA execute the same whole streaming mathematics, reuse
storage and byte temporary records; native field storage is explicit. At s13,
ceil(26/8)=4 bytes already equals the native slot width, so field-byte conversion
cannot save disk and is not included. Expected workfile peak is 256 MiB versus the
standard 1 GiB; output remains tightly packed 13-bit symbols and must match the
retained canonical SHA. Each fresh run is followed by ordinary-build recovery.
No fixture restores between encoding stages, no numerical restart/secret permutation.

## Explicit existing-parameter presets

All arithmetic/native tile sizes4 MiB, prefix/full fusion8/7 and256 buckets stay
fixed. Compare the following existing API options:

| Preset | TagBytes | BucketBytes per queue | Total queues | Full log chunks | Coefficient-consumption tiles/truncates | Principal encoding host plan |
|---|---|---|---|---|---|---|
| Conservative |64 KiB |32 KiB |8 MiB |16384 |8192 |26.133 MiB |
| Batched |4 MiB |128 KiB |32 MiB |4096 |128 |59.695 MiB |

Larger tag batches reduce coefficient reads/tag calls/source truncates; larger
bucket chunks reduce flush/read/relocation/release calls. Both change together,
so this compares complete presets, not isolated single-knob attribution. Actual
moved byte volume depends on arrival order and must be measured. Backend/native
buffers, queues and tags count in the host ledger;1 MiB managed reserve is extra.
Root HostBufferLimit is explicitly64 MiB in both cases. Runtime/heap/context/RSS
are additional; planned payload is not measured peak. GPU owned buffers remain
unchanged (80 MiB plan including reserve, historically16.257 MiB actual).

Read-only preflight used the retained ordinary binary at 6754908c, checked that
production library/CLI source is unchanged since that revision, and recorded its
binary SHA. Header-only CPU/CUDA plans fit64 MiB and predict256 MiB work. It
initialized no backend/ GPU context, created no output/work and does not certify
code identities or resource availability. Full source hashes are checked again
inside the admitted worker, before encoding.

## Existing budget and methodology

Unchanged HPC: 1 H200, 4 CPU cores, 16 GiB requested RAM / 12 GiB process RSS guard /
8 GiB Go soft cap; 512 MiB aggregate owned-device cap; 2 GiB new retained cache /
4 GiB scratch; 20-minute controller / 30-minute scheduler. Existing module, snapshot,
preflight and guarded builds; no GPU/node/RAM/storage increase. Parameters are
inside admitted host budget, not permission for bigger allocations or full s17/18.

One fresh profiled run per preset/backend, conservative CPU/ GPU then batched
CPU/ GPU. This is a larger correctness/scaling and preset diagnostic, not a
statistical speedup baseline. Source verification/setup/CLI/encoding/phase time,
file extents, logical calls/serialized bytes, owned GPU and sampled process RSS
are reported separately. Historical standard s13 timings are different jobs;
comparisons must retain that limitation. Every new encoding matches the saved
reference and every completed-output recovery must avoid backend initialization.
Save completed cases, profiles and partial results before later phases.

New data estimate: code about 304 MiB, input about 18.5 MiB, oracle104 MiB, four
outputs416 MiB, plus at most256 MiB live work and small binaries/metadata: under
about 1.2 GiB, within the 2 GiB retained-data guard. Consumed workfiles finish empty;
original caches/profiles stay intact. Historical complete s13 standard calls were
143 seconds CPU /40 seconds GPU; four current cases are expected within the
existing1200-second controller with 600-second per-CLI cutoffs and build headroom,
not a promised ETA. Job-side guards/phase progress persist, no agent monitoring.

No new library/kernel representation changes warrant rerunning the whole small
suite. The inherited CPU-only preset required an explicit GPU budget override;
the focused offline regression now checks one GPU, four cores, backend cases and
both exact presets. After completion inspect receipt/source/oracles/hashes/
profiles/guards, update primary table, then choose s14 admission, more runtime
work or dense packing by measured benefit. Full s16–18 streaming remains unrun.

```sh
python3 -B -m unittest discover -s experiments/streaming-disk-s13 -p test_runner.py
python3 -B experiments/streaming-disk-s13/preflight.py
python3 -B experiments/streaming-disk-s13/run.py --check
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-disk-s13/slurm-%j.log \
 experiments/streaming-disk-s13/run.sbatch disk-01 --revision <commit>
```

Offline shared/new runner regressions, budget preflight, read-only header plans,
shell syntax and `git diff --check` passed. The s13 disk-saving execution subsequently passed94480, recorded below. No full
s16–18 support, physical allocation or laptop/SSD timing implied.

## Verified result 94480

[Raw results](runs/disk-01/results.json), [CLI cases](runs/disk-01/cases.json),
[analysis](runs/disk-01/analysis.json), [analysis script](analyze.py),
[progress](runs/disk-01/progress.jsonl), [profile summary](runs/disk-01/profile.log).
Fresh/recovery profiles, native phase logs and recipes are retained in the same folder.

Receipt/source/commands/guards match. All31 retained payload hashes rechecked.
Four complete s13 CPU/CUDA encodings and ordinary recoveries match 94092's retained
resident-C++ output (shared arithmetic, not an independent full Go reference).
No reference or preprocessing was recomputed. Output is 104 MiB tightly packed.

| Preset/backend | Encoding | Coefficients | Output | Full CLI | Sampled process-group RSS | Principal host plan | Owned GPU | Work + growing output |
|---|---|---|---|---|---|---|---|---|
| Conservative CPU |189.572 seconds |142.359 seconds |47.212 seconds |190.893 seconds |62.441 MiB |26.133 MiB |0 MiB |256 MiB |
| Batched CPU |156.073 seconds |142.379 seconds |13.695 seconds |156.543 seconds |85.609 MiB |59.695 MiB |0 MiB |256 MiB |
| Conservative GPU |90.129 seconds |41.146 seconds |48.983 seconds |91.928 seconds |188.141 MiB |26.133 MiB |16.257 MiB |256 MiB |
| Batched GPU |55.299 seconds |41.982 seconds |13.317 seconds |57.061 seconds |205.457 MiB |59.695 MiB |16.257 MiB |256 MiB |

Work is one-quarter of standard1 GiB (logical live extents, not a physical block
peak). The explicit larger tag/queue preset improves total encoding 1.21× CPU /
1.63× GPU in these single profiled warm HPC NFS trials, with 33.563 MiB higher
principal host payload and higher sampled RSS. Two knobs changed together;
no isolated cause/statistical/laptop/SSD gain claimed. Coefficient cost stayed
similar; output calls 75504→18276, output time47–49→13–14 seconds. Serialized
traffic 34275609504→34274036640 bytes is nearly unchanged. Controller elapsed
575.320 seconds. No resource guard fired; actual sampling is not an exact RSS peak.

Standard historical s13 CPU 142.954 seconds / GPU 44.786 seconds (4 MiB tile) and
40.093 seconds (64 MiB GPU tile) remain separate job evidence. Native standard
stays default; lower disk trades runtime and queue RAM explicitly. Full s16–18
streaming remains unrun. Next GPU-only s14 can fit the existing new-data budget
by reading verified retained code in place and consuming work, with exact capacity
preflight. The older standard s14/longer CPU deadline request remains unapproved.
