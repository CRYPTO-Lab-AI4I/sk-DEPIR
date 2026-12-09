# Reduce output chunk calls within the existing host plan

STREAM-033. **Submitted 94479; measurement pending.**
[Runner](run.py), [Slurm wrapper](run.sbatch),
[shared CLI runner](../streaming-client-cli/run.py),
[preceding field measurement](../streaming-byte-fields/report.md#verified-result-94478).
Pinned source `6754908cde6f204c4b36b7d2e99407ed750c423a`.
[Receipt](submission.json), [results destination](runs/chunks-01/),
[Slurm log destination](slurm-94479.log). Destinations may not exist before the
worker starts. Local completion notifier registered outside Git; no agent polling.

The joint byte-field/record prototype passed 94478, reducing s10 work to3 MiB
but spending about 4 seconds in canonical output. Dense bits would save only an
additional12.5% of projected s18 work (384→336 GiB) at unknown conversion cost.
First measure an existing queue/chunk configuration, without changing kernels,
algorithms, representations or the fast standard default.

## Explicit RAM/call trade-off

Hold s10/t5 (K146641/N1048576),256 buckets, native4 MiB arithmetic tiles, ten
fused levels, byte temporary fields and byte records fixed. Compare existing
`Output.BucketBytes=4096` with 32768. In consuming mode these are native-tag RAM
queue sizes; they imply 512 vs4096 records per chunk, hence 2048 vs256 full chunks.
Disk payload per chunk is 1536 vs12288 bytes. Both project the same3 MiB peak.

Total queues grow 1→8 MiB; the chunk index drops128→16 KiB, and the two native
chunk buffers grow 8→64 KiB. No claim that RAM is free: the output phase grows,
but remains below the 20 MiB FFT phase (plus shared reserves). Complete principal
encoding host plan therefore remains about 28.237 MiB, plus1 MiB managed reserve;
heap retention/context/actual RSS may grow. Confirm that from dry-run plans and
per-process sampling, rather than assuming physical peak is unchanged.

Larger chunks reduce flush/read/relocation/truncate calls; byte volume and number
of moved chunks may change with arrival order and must be counted. Each coefficient,
FFT/product, record packing/checksum and exact coverage check still runs as before.
No recomputation, cache deletion, default adoption or new publication semantics.
At other s/bucket counts this is not necessarily a whole-bucket chunk or the best
choice; larger full-size queues require a separate resource review.

## Admitted measurement

Unchanged HPC: 1 H200, 4 CPU cores, 16 GiB requested RAM / 12 GiB process RSS guard /
8 GiB Go soft cap; 512 MiB aggregate owned-device cap; 2 GiB new retained cache /
4 GiB scratch; 20-minute controller / 30-minute scheduler. Existing module, snapshot,
preflight and guarded builds; no extra validation job or GPU/node increase.

Retain the s10 independent-Go oracle/input/profile from 94084 with pinned hashes.
Small-a/large-a/large-b/small-b ordering, CPU then GPU for each, two profiled warm
HPC NFS trials per mode/backend. Every case verifies header-only planning, fresh
encoding hash/source bindings and ordinary-build completed-output recovery.
All profiles, recipes, native progress and results are saved. Compare setup/full
CLI/encoding/phase time, sampled process RSS, host/device ledgers, actual serialized
I/O/calls and work+output extent. No new arithmetic code warrants repeating the
wide-field/scalar unit suites already passed in 94478; full end-to-end oracles run.

Byte-fields and byte-records continue to be explicit disk-saving options. Native
standard mode stays available and default whenever it fits. These measurements
cannot establish laptop/SSD/full s16–18 latency or physical allocation/snapshots.
After verifying results, update the main reference and choose representative size
or remaining codec/runtime work from evidence, before any dense-mode adoption.

```sh
python3 -B experiments/streaming-output-chunks/run.py --check
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-output-chunks/slurm-%j.log \
 experiments/streaming-output-chunks/run.sbatch chunks-01 --revision <commit>
```

Shared old/new-disk CLI schedule regressions and budget preflight passed. Shell
syntax and `git diff --check` passed. Actual larger-queue latency/RSS remain pending.
