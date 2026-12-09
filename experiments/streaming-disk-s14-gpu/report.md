# Complete s14 GPU disk-saving trial within existing resource limits

STREAM-035. **94483 passed; saved evidence verified.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [preflight](preflight.py),
[saved header-only plan](preflight.json), [runner regression](test_runner.py),
[shared experiment harness](../streaming-client-cli/run.py),
[seeded/borrowed-code fixture](../../encoding/liftrs-shared/streaming_seeded_fixture_test.go),
[preceding s13 result](../streaming-disk-s13/report.md#verified-result-94480).
Pinned source `d39557c897d001f218821ee3ae746a36a5463bf2`.
[Receipt](submission.json), [results destination](runs/disk-01/),
[Slurm log destination](slurm-94483.log). Destinations may not exist before the
worker starts. Local completion notifier registered outside Git; no agent polling.

## Why this differs from the older s14 request

The [older standard-layout jobs](../streaming-client-s14/report.md) needed 8 GiB new
retention and longer deadlines; that request is still unapproved. This is a new
GPU-only, existing-budget trial. Consuming byte records reduce work 4→1 GiB, and
an original verified preprocessing file is borrowed read-only instead of copied.
All newly allocated private files remain under the existing cache/scratch guards;
borrowing is not an exemption for new data. No original file is deleted or modified.
CPU s14 is not submitted: its expected time still needs the longer deadline decision.

Same retained laptop s14/t5, K50976325/N268435456. Original code
`.cache/liftrs/parallel-s14/s14-m2-t5/online.bin` is 1277647153 bytes, SHA256
`88d5ff39c5df8bdd4aa0f85fc19833ae673df95365b4fd862bb83936e5a0adf8`;
original packed word469762048 bytes, SHA256
`f56ca77b8b50416105b711f5d0399bee9fcd2f4fbd975587478ed2f22e9ed08c`.
Both original file hashes independently rechecked before preparation. Source
provenance remains[parallel-s14](../parallel-s14/report.md)/its cached manifest;
this measurement is HPC, not the laptop historical timing.

Only seed71 plaintext input is regenerated,89208569 bytes (85.076 MiB), with the
existing bounded64 KiB fixture/Go RNG, padding/SHA/fsync and progress. This is
benchmark randomness, not protocol randomness. Retained448 MiB oracle is copied
and hashed; no new reference encoding. Historical output was verified at systematic
positions and curve restrictions, but native arithmetic is partially shared with
current CPU/ GPU paths; no full independent Go arithmetic claim at s14.

## Explicit layout, RAM and time

GPU/CPU-hybrid callbacks unchanged. Select `DiskMode=reuse`, `RecordPacking=byte`,
native fields (28 bits already round to native 4 bytes),4096 buckets,64 KiB native
queues per bucket,4 MiB tag tile,64 MiB arithmetic tiles,4096 transpose edge,
prefix/full fusion11/10,4 workers. Record suffixes use30 bits rounded to4 bytes.
Expected live work plus growing packed output is 1 GiB; final448 MiB packed output
and original preprocessing/source format do not change. No dense bits/permutation.

Queues256 MiB, index about 2 MiB and source-input/native/backend reserves are
admitted. Header-only CPU-independent planner preflight reports311.563 MiB encoding
host payload plus1 MiB managed reserve, under explicit512 MiB root buffer cap;
GPU reserve-inclusive plan 320 MiB, within 512 MiB owned-device cap. Actual RSS,
CUDA context/driver, heap retention and physical peak remain unknown. The retained
ordinary binary source matches production library/CLI; only test code changes.
No backend/context/work initialized during the saved preflight.

New data headroom:1 GiB maximum work+growing-output ledger,85.076 MiB generated
input,448 MiB duplicate test oracle, about 30 MiB binaries/metadata: roughly 1.55 GiB
under 2 GiB new-cache guard. Original1.19 GiB code stays at its pre-existing location
and still counts toward total accessible client data; public LocalFileBytes keeps
that source and conservative full output staging. We do not claim a whole client
needs only1.55 GiB local storage. All code hashes/identity checks remain before and
after each use. No symlink/sparse-hole accounting, no cache deletion or unverified
source substitution. Controller records borrowed path/size/hash explicitly.

Existing HPC limits unchanged:1 H200, 4 CPU cores, 16 GiB requested RAM / 12 GiB
process RSS guard /8 GiB Go soft cap;512 MiB aggregate owned-device cap;2 GiB new
cache /4 GiB scratch;10-minute CLI /20-minute controller /30-minute scheduler.
The worker uses existing module/build/source snapshot/preflight/log/guard patterns.
GPU scaling from s13 suggests roughly 4–8 minutes encoding with larger tiles and
fewer small calls, still an estimate;10-minute CLI and 20-minute controller include
headroom and preserve completed phase evidence. No CPU/longer deadline silently
admitted. If evidence exceeds this envelope, stop with partial results and review.

## Validation and method

Run focused seeded/copied/borrowed fixture regressions first in the allocation.
The fixture accepts an explicitly named original code path and verifies it read-only;
its borrowed-source test requires no copy in the data directory and unchanged bytes.
Then bounded input/oracle preparation, header plan, one fresh profiled GPU encoding,
full retained canonical hash/commit/source binding and ordinary-build recovery.
All newly owned files/profiles/results retained; original caches remain unchanged.
Phase/progress/resource logs are bounded and timestamped, no agent monitoring.

Profiled warm HPC NFS diagnostic; source hash/input preparation/build/readback and
profile summary are inside controller but outside CLI; CLI includes verification,
backend setup, encoding and profile flush. No full s16–18/laptop/SSD/physical peak
or isolated speedup claim. Source copying was deliberately removed for this mode;
account it as zero new data/time, not as evidence of faster arithmetic. Prior
standard-layout templates retain their behavior and pending resource request.

```sh
python3 -B -m unittest discover -s experiments/streaming-disk-s14-gpu -p test_runner.py
python3 -B experiments/streaming-disk-s14-gpu/preflight.py
python3 -B experiments/streaming-disk-s14-gpu/run.py --check
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-disk-s14-gpu/slurm-%j.log \
 experiments/streaming-disk-s14-gpu/run.sbatch disk-01 --revision <commit>
```

Shared historical/new-disk regressions, repaired old standard-template mock,
new exact-budget/preset test, header preflight, formatting, shell syntax and
`git diff --check` passed. Actual borrowed fixture and s14 encoding are pending
in the admitted job. Update primary table after saved evidence verification.

## Verified result 94483

[Raw results](runs/disk-01/results.json), [CLI case](runs/disk-01/cases.json),
[analysis](runs/disk-01/analysis.json), [analysis script](analyze.py),
[fixture regressions](runs/disk-01/fixture-checks.log),
[fixture preparation](runs/disk-01/fixture.log),
[ordinary recovery](runs/disk-01/disk-cuda-reuse.json),
[progress](runs/disk-01/progress.jsonl), [profile summary](runs/disk-01/profile.log).
Fresh/recovery profiles, recipe and native phase logs remain in the results folder.

Receipt/source/commands/guards match. All9 newly owned payload hashes and the
borrowed original code hash independently rechecked. Copied and borrowed small
fixture regressions passed; no code copy appeared in the borrowed data directory
and source bytes remained unchanged. The full GPU s14 output exactly matches
`f56ca77b8b50416105b711f5d0399bee9fcd2f4fbd975587478ed2f22e9ed08c`.
Ordinary recovery passed with zero backend setup and no encoding rerun.

| HPC GPU s14 measurement | Result |
|---|---|
| Encoding |278.886 seconds (4 min38.886 seconds) |
| Coefficient stages |184.954 seconds |
| Canonical output |93.931 seconds |
| Full CLI |282.249 seconds |
| Controller elapsed |369.653 seconds |
| Sampled process-group RSS |780.992 MiB |
| Principal host plan |311.563 MiB (+1 MiB managed) |
| Owned GPU |256.444 MiB (320 MiB reserve-inclusive plan) |
| Measured work + growing output |1 GiB vs standard4 GiB |
| Tight output |448 MiB |
| Serialized read/write traffic |108991286072 bytes |
| Output read/write calls |139756 |

No guard fired, no preprocessing/reference encoding rerun and no original cache
changed. RSS is sampled rather than an exact peak; successful payload counters
exclude filesystem metadata/truncations/physical allocation. Single profiled warm
HPC NFS result, not laptop/SSD performance or full s16–18 support. CPU s14 remains
unrun; longer CPU/old standard budget requests are still unapproved.

Next reduce bucket bits 12→10 and increase each queue64→256 KiB. Total queue RAM
stays256 MiB and suffix records still round to4 bytes (30→32 bits), so work stays
1 GiB. Chunk releases32768→8192, planned host 311.563→311.094 MiB, same GPU/native
tiles. This parameter-only follow-up targets the measured94-second output stage;
no default change or isolated per-knob claim. Reuse prepared input/oracle/profile.
