# CPU vector-batch comparison for the streaming client

STREAM-001 first measurement; **submitted job90560, results pending**.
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
