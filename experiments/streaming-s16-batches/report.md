# Full s16 encoding: explicit Taylor batch comparison

STREAM-050. **94755 passed; both cases independently verified by audit94768.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [offline checks](test_controller.py),
[analyzer](analyze.py), [shared CLI controller](../streaming-client-cli/run.py).
Pinned source `0546df60fc4bb7a729ccaec723a6cf26a372106f`; [receipt](submission.json).
Result destination `runs/paired-01/`, new
files `.cache/liftrs/streaming-s16-batches/paired-01/`, log `slurm-<job>.log`.

## Why this follows the bounded gate

[94754 passed correctness](../streaming-taylor-batches/report.md#verified-result-94754):
72.2% fewer window calls with identical allocation/data/transfer work. s16 GPU
complete transform improved7.7%; wider-field results were mixed. Two large
regressions occurred in unchanged transpose phases. Preserve all timings rather
than deleting outliers. The validated one-million-word default is restored;
`TaylorWords` explicitly selects larger windows within the same admitted tile.
It is backend independent and does not create another encoder implementation.

Follow the recorded complete-integration gate rather than another component sweep.
Two full s16 GPU encodings use the same current binary/plugin/input/options except
`Prefix.TaylorWords`/`Full.TaylorWords`:2^20 for `small-cuda`,2^24 for `large-cuda`.
The smaller schedule reproduces the validated94747 batch boundaries. The larger
schedule is the candidate. Fixed order small→large, one profiled warm HPC NFS pair;
no statistical/unprofiled/SSD/laptop/consumer-GPU inference. A complete performance
claim waits for both cases and measured memory. Native/packed-field s17 remains
unselected; this job uses native four-byte fields and byte output records at s16.

## Reused data and exact parameters

Use independently audited [94747 evidence](../streaming-s16-gpu/report.md#verified-result-94747-audit-94753),
result SHA256 `8ac88cc5a38b1c9234ef1235a4fe8e6dc9edd410b0f45c242116ca5130b05dee`.
Copy its packed seed71 input1837344842 bytes and benchmark oracle8589934592 bytes
once; borrow original19.422-GiB preprocessing read-only. Reuse its input-preparation
profile with explicit historical provenance, not current allocation/profile work.
No preprocessing, input generation or reference encoding rerun. Expected complete
output SHA256 `1c68bfe60f3914b06e31995afc67d5bb3d0a6776c4750af836f8c9794ee18bb9`.

s16, dimension2, curve degree5, K918672421, N4294967296;64 MiB tiles, prefix/full
fused levels9/8,4096 transpose edge, b12/256-KiB queues (1 GiB total),4 MiB tags,
explicit disk reuse, native fields/byte-aligned output records. Packed Taylor
reads and explicit batch size only change ticket granularity. Verify full output,
source binding, ordinary-build recovery, plugin/input/oracle seals and phase
costs after each arm. Keep both outputs/profiles and completed-arm JSON if a later
arm fails. New public TaylorWords admission rejects values above tile/2^24/staging
before work; default zero keeps the old cap and metadata omission.

## Existing approved resources and headroom

| Resource | Reviewed request or guard |
|---|---|
| HPC hardware |One H200,4 CPU cores, one node |
| Requested host RAM / process RSS guard |16 GiB /12 GiB |
| Go soft cap / library host limit / backend reserve |8 GiB /2 GiB /8 MiB |
| Owned device cap / allocation reserve |512 MiB /64 MiB; context/driver extra |
| New retained files / node-local scratch |48 GiB /4 GiB |
| Per-encoding CLI / complete controller / scheduler cutoff |4 /5 /6 hours |
| Estimated entire pair |2.5–3.5 hours from measured79-minute baseline; not a bound |
| Maximum allocation charge |6 GPU-hours, excluding queue wait |

Same hardware/memory/storage/deadlines as the approved full-s16 envelope; no budget
increase. Each encoding uses20 GiB work plus growing output. During the second,
retain the first8 GiB final output +shared8 GiB oracle +1.711 GiB input:
**37.711 GiB** projected new payload peak, plus binaries/profiles/metadata, below
48 GiB with over9 GiB headroom even allowing1 GiB overhead. The second final output
overlaps consuming workspace; do not double count it. Borrowed code remains real
storage; a production client omits the duplicate benchmark oracle/first output.
No useful cache is removed. Planned RAM/device buffers unchanged by batch tuning;
sampled/physical peak behavior must be measured, not assumed equal.

Current-source builds and header-only dry plans run before either full encoding.
The existing planner/kernel/field/canonical high-coordinate checks plus94754 cover
the unchanged arithmetic; no extra calibration/sanitizer allocation is needed.
The allocation repeats source/input hashes, selected-option/resource checks and
free-space preflight. Flush native phase/pass/work counters and controller resource
observations about every30–60 seconds; keep profiles and partial results. The
controller has about two hours of headroom over the measured expected pair, but
limits are not a completion guarantee. Numerical mid-transform restart is unimplemented.

```sh
python3 -B -m unittest discover -s experiments/streaming-s16-batches -p test_controller.py
python3 -B experiments/streaming-s16-batches/run.py --check
bash -n experiments/streaming-s16-batches/run.sbatch
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-s16-batches/slurm-%j.log \
 experiments/streaming-s16-batches/run.sbatch paired-01 --revision <commit>
```

Pure-Go public/default/oversized batch, shared scheduler/coalesced and CLI recipe/
dry-run checks passed. Offline reuse/options/budget/headroom checks passed. Current
full CPU/GPU integration builds/encodings/recovery remain pending allocation.
Full s17–18 streaming and revised runtime projections remain unvalidated. Keep
or reject large batches for s16 using the complete measured result; keep default
and backend choices explicit rather than selecting s-dependent implementations.


Submitted94755 after1239 source inputs, exact reviewed runner/wrapper/shared
controller/API/executor paths and sealed94747 result/profile hashes passed preflight.
Existing approved full-s16 limits unchanged; two cases fit the reviewed48-GiB cap
and5/6-hour controller/scheduler headroom. Host completion notifier registered
outside Git; no monitoring/results or other-job inspection after submission.
The current verified primary s16 result remains94747 until this pair is reconciled.


## Worker result 94755; independent audit pending

[Raw results](runs/paired-01/results.json), [cases](runs/paired-01/cases.json),
[phase progress](runs/paired-01/progress.jsonl), [Slurm log](slurm-94755.log).
Both encodings and ordinary recovery have worker status passed. Receipt/revision,
selected plans, output/recovery metadata and equal serialized-byte totals passed
handler consistency checks. All commands exited zero and no resource guard fired.
Independent full source/plugin/payload readback remains pending.

| Worker measurement | Small:2^20 words | Large:2^24 words |
|---|---|---|
| Encoding |4710.514 seconds (1 h 18 min 31 s) |5431.752 seconds (1 h 30 min 32 s) |
| Fresh CLI including setup/checks/profile flush |4733.352 seconds |5454.782 seconds |
| Coefficient phase |3927.547 seconds |4587.128 seconds |
| Taylor work within coefficients |2572.308 seconds |2805.505 seconds |
| Row / column phases |377.687 /401.926 seconds |532.312 /575.421 seconds |
| Transpose phase |447.623 seconds |549.747 seconds |
| Output phase |782.967 seconds |844.624 seconds |
| Sampled peak process-group RSS |1377.012 MiB |1351.418 MiB |
| Owned GPU buffers |257.569 MiB |257.569 MiB |
| Observed work plus growing output |20 GiB |20 GiB |
| Tight output |8 GiB |8 GiB |
| Ordinary-build recovery CLI |60.993 seconds |62.108 seconds |

Large batches took **15.3% longer** in this complete pair. Coefficient read calls
13551732→8106612 and writes8318974→7773694, but bytes remain2177832317372 read /
685044531200 written. Output bytes/calls also identical. Both outputs report the
expected full SHA256. Controller10471.587 seconds (2 h 54 min 32 s), including
builds, copied-reference/source verification, both encodings, recovery and profiles.

Unchanged vector/transpose/output phases also slowed in the second arm; this is
not an isolated causal measurement of batch size. Retain the result and all phase
costs; do not subtract unrelated-phase differences or promote the earlier small
subdomain gain. Smaller default stays. Larger TaylorWords remains explicit,
experimental tuning; no reduced-memory benefit or general speedup is established.
The current verified primary s16 measurement remains94747 until audit completion.

The independent saved-file inventory is58889008454 bytes (54.845 GiB), expected to
exceed30 seconds. Use [the CPU-only audit wrapper](verify.py), [Slurm runner](verify.sbatch),
and [shared verifier](../streaming-s16-gpu/verify.py): zero GPUs/four cores/16 GiB
requested RAM/4 GiB address-space cap,480-second worker plus15-second kill grace/
600-second scheduler cutoff, small metadata/logs only. Same existing CPU budget,
no numerical rerun or data copy. The shared audit accepts the experiment context
and source list; job/case derive from its own receipt rather than hardcoded94747.
[Context/path regression](../streaming-s16-gpu/test_verify.py) passed. Every original
extent/SHA/output/source/recovery check remains, with bounded byte progress. Save
audit status separately from immutable benchmark evidence. No new profile needed
for checksum-only work; numerical profiles retained.

After the audit, proceed toward full s17 readiness/admission using the small
validated default. Review actual retained code/oracle extents/checksums, loader
payload limits, full-width backend metadata reserve, tile/fusion geometry and
storage/deadline headroom before submission. Present native128 versus optional
packed80 GiB work and unknown full runtime trade-off for a user decision. Further
runtime work should target measured data movement/fused arithmetic, not assume
that fewer calls alone improve latency. No full s17 budget is admitted here.


Independent audit **94768 submitted**, pinned audit source
`7d8e69bf7443182710f1f2c135c09c7baa59cfab`.
[Receipt](verification-submission.json), results destination `verification/results.json`
and `runs/paired-01/analysis.json`, log `slurm-verification-94768.log`.
Zero GPUs/four cores/16 GiB requested RAM/4 GiB address-space cap,480-second worker
plus15-second kill grace/600-second scheduler cutoff; existing CPU budget unchanged.
Six audit source/wrapper/analyzer/controller files sealed before submission.
Host notifier registered outside Git; no post-submission state/log/result or
other-job inspection. Full pair validation remains pending until this notice.
The raw scope string's historical-comparison wording is superseded by the exact
method above: this was a same-binary fixed-order small→large pair, with94747 data
reused as the correctness reference. Raw provenance is preserved unchanged.


## Verified result 94755; audit 94768

[Independent analysis](runs/paired-01/analysis.json), [audit result](verification/results.json),
[audit receipt](verification-submission.json), [audit log](slurm-verification-94768.log).
The complete worker table above is now independently verified:1239 producing
source hashes, plugin/source/payload/reference seals, both full canonical outputs,
per-arm source/commit binding and ordinary recovery all passed. Readback covered
58889008454 bytes (54.845 GiB). Audit111.156 seconds,44.914 MiB peak Python RSS,
zero GPUs. Handler verified audit source/receipt/analysis and small-evidence seals
without repeating the large reread.

Keep the small default: **1 h 18 min 31 s** versus **1 h 30 min 32 s** for large
batches,15.3% slower in this fixed-order pair. No general large-batch performance
claim; several unchanged phases also slowed. Primary table now uses this verified
small-arm result (source0546df60) and retains94747 as earlier provenance.
Next [full s17 readiness and explicit resource choices](../streaming-s17-gpu/report.md)
use the small default, reviewed source/oracle bounds and geometry; no further
batch-size-only sweep or full s17 resource admission implied by this audit.
