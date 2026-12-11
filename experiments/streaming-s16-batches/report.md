# Full s16 encoding: explicit Taylor batch comparison

STREAM-050. **Submitted as 94755; full integration performance pending.**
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
