# CPU vector-batch comparison for the streaming client

STREAM-001 first measurement; **passed job90560; independently reviewed**.
[Worker](main.go), [controller](run.py), [Slurm entry](run.sbatch),
[reason and retained evidence](../streaming-bottleneck-audit/report.md).
Results will be in `runs/batch-01/`; producing revision is pinned at submission.

## Question and method

The historical s16 disk run fed one full vector at a time to a16-worker executor.
Compare16 independent affine row transforms dispatched in one-vector batches
with the same16 operations dispatched together, using up to16 CPU workers.
Use existing `WidePlan.ApplyAt` on disjoint buffers, without modifying arithmetic.
Fields are s16 and s18 (extension cardinalities2^32 and2^36), vector lengths65536
and262144, sixteen vectors each, deterministic random seed208000+s. Nonzero
origins `(vector_index+7)*length` exercise global affine coordinates.

Both modes use eight-byte native field slots, including s16; this isolates
batch scheduling with the wide implementation, not a direct32-bit s16 timing
comparison. Forward byte hashes must match; batched inverse must reproduce all
input values. Existing independent wide arithmetic tests supply the correctness
reference; the experiment changes scheduling only. Three arrays occupy at most
96 MiB. Plan construction, input generation and checks lie outside each timed
forward batch. Dispatch/validation/native work are included. One fixed-order
serial/batched sample per shape is diagnostic, not a robust latency baseline.
No SSD work, full encoding or GPU runs occur. No CPU/GPU speedup claim follows.

## Resources, guards and progress

One HPC node,16 CPU cores,16 GiB requested RAM,12 GiB process-group RSS guard,
8 GiB Go soft limit, **zero GPUs**. Retained cache2 GiB and scratch4 GiB caps.
Controller20 minutes, worker10 minutes, scheduler30 minutes; build≤7 minutes,
profile review≤1 minute leaves controller headroom. Reuses the existing
[CPU disk-component validation ceiling](../cpu-disk-transform/report.md):
16 cores/16 GiB/zero GPUs/30 minutes, with reduced storage and worker limits.
User's instruction to proceed authorizes the planned bounded CPU work; no
preprocessing-scale allocation or higher experiment ceiling is inferred.

Preflight checks the source pin, allocation sizes, paths/executable permissions,
shared working directory and host headroom before execution. Build in node-local
scratch from a recorded committed source snapshot. Guards/cutoffs remain active;
completed worker evidence and CPU profile are retained. The worker emits flushed
start/completed/error records and completed/total vector progress every30seconds;
controller resource observations are explicitly not progress. Build has no work-
count ETA. Partial results are kept on failure. No runtime monitoring by the agent.

## Reproduction

```sh
python3 -B experiments/streaming-batch-cpu/run.py --check
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-batch-cpu/slurm-%j.log \
 experiments/streaming-batch-cpu/run.sbatch batch-01 --revision COMMITTED_SOURCE
```

The controller saves `results.json`, `progress.jsonl`, worker/build/profile logs
and `cpu.pprof` beneath the results directory. Compiled binary/cache remain in
`.cache/liftrs/streaming-batch-cpu/batch-01/`; source/build scratch is retained
under `/tmp/sk-depir-stream-batch-JOB/` while the node retains it. Source hashes
and the producing Git commit remain durable even if node-local scratch is lost.
After a completion notice verify receipt, worker final pass, both case hashes,
CPU profile and limits before updating the primary reference. Jobs longer than
30seconds are handed off; no scheduler polling or following logs after submission.


## Submission90560

[Immutable receipt](submission-batch-01.json). Producing source **e7d2781**;
results `runs/batch-01/`, log `slurm-90560.log`. Same16-core/16-GiB/zero-GPU CPU
validation ceiling,30-minute Slurm limit; reduced storage and worker limits.
Submission is not success; no speedup or new s18 ETA measured yet. Hand off after
receipt/notification registration without polling or reading live logs.


## Verified result90560

[Review script](analyze.py), [analysis](runs/batch-01/analysis.json),
[raw results](runs/batch-01/results.json), [worker log](runs/batch-01/batch.log),
[CPU profile](runs/batch-01/cpu.pprof), [profile summary](runs/batch-01/profile.log).
Source e7d2781,978 source inputs verified; binary checksum and all worker
completion/hash/inverse records reconcile. Controller45.345s including builds,
profile review and guard sampling. Worker phase9.707s; maximum sampled worker
RSS140.535 MiB, compilation/profile processes extra. Same16-core/16-GiB HPC
allocation, no GPU. Three explicit arrays at s18 occupy96 MiB, not a full grid.

| Field / local vector length | One-vector dispatch |16-vector batch | Component ratio |
|---|---:|---:|---:|
| s16 /65536 words |1.218839 s |0.117603 s |10.364× |
| s18 /262144 words |5.979946 s |0.387610 s |15.428× |

Both modes use eight-byte extension slots. Both full forward hashes match and
inverse restores every input value. These are fixed-order single component
samples, not robust latency baselines; no SSD I/O, full mathematical encoding,
packing/upload or CUDA work is timed. They support improving useful batch
parallelism, not dividing the old fulls18 time estimate by these ratios.
Next reuse bounded GPU stages and compare an explicit parallel variant with
complete transfer-inclusive timing; [prepared experiment](../streaming-batch-gpu/report.md).

The common runner now accepts an explicit workload callback for that related
comparison and chooses its cache namespace from its experiment directory.
The original CPU command/configuration remains unchanged. This lifecycle-only
refactor is validated by pure controller contract checks and the next allocation's
preflight; it does not change the saved90560 numerical evidence.
