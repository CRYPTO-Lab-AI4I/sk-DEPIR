# Independent vector batches inside larger file tiles

STREAM-081, December14,2026. **Implemented; numerical performance pending.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [regressions](test_controller.py),
[analyzer](analyze.py), [shared case fixture](../../encoding/liftrs-shared/streaming_memory_width_profile_test.go),
[shared file/vector executor](../../encoding/liftrs-shared/streaming_vector_reads.go),
[ordinary correctness/error tests](../../encoding/liftrs-shared/streaming_vector_reads_test.go),
[API](../../encoding/liftrs-shared/streaming_api.go), [CLI](../../cmd/pir-encode/main.go),
[prior wide evidence95013](../streaming-memory-width/report.md#verified-result95013).
Source/commands/results pinned in receipt on submission; no speedup claimed.

## Measured trigger and one shared change

95013 passed but128-MiB storage tiles were slower than64 MiB. Complete vector
row+column phase mean CPU19.926→21.422 seconds and GPU1.960→3.486 seconds, while
backend vector callbacks remained CPU17.956→18.086 seconds and GPU0.263→0.261.
Numerical vector words/transfers and total file bytes were equal. This points to
host work surrounding callbacks,including packing,I/O/conversion/allocation,not
more vector arithmetic. It does not isolate a particular cache effect.

Separate vector compute/packing batches from storage/fusion tile size using
`StreamingTileOptions.VectorWords`, propagated through the public complete planner
and normal executor. Zero/omitted keeps the previous full-tile batch and JSON/source
identity. Positive values must hold a complete row or column and fit that phase's
tile. CLI `-vector-words` applies an explicit limit to both phases;explicit zero
resets an existing recipe value. The shared memory planner preserves this setting
while enumerating larger tiles/fusion. No alternative encoder or backend-specific
copy of the scheduling algorithm.

Within each file-tile read,existing rankVectorRowsLayout packs/applies smaller
subbatches with unchanged coordinates and target ordering. File read/write batches,
progress notifications,read-ahead buffers/lifetimes and phase barriers are unchanged.
The existing spectrum-product row shortcut uses the same limit. Ordinary builds
can plan/recover without CUDA/native execution. Nonzero options are source-bound;
recovery with changed settings is rejected. No new arithmetic,representation or
permutation/masking behavior. Validation still applies before file/backend mutation.

## Trade-off and matched cases

Three schedules on identical s18 five-byte dimension25 data (2^25 values):

| Setting | Storage tile / fusion | Vector compute batch | Planned file buffers | Owned GPU |
|---|---|---|---|---|
|baseline|64 MiB /5|64 MiB,zero default|328.008 MiB|Measured,cap512 MiB|
|large|128 MiB /6|128 MiB,zero default|648.008 MiB|Measured,cap512 MiB|
|limited|128 MiB /6|64 MiB (`VectorWords=8388608`)|648.008 MiB conservative ledger|Must equal large|

CPU-only and GPU-block hybrid forward/inverse for each:12 complete transforms.
Four workers,edge2048,coalesced reads,in-place,scalar layout,full clearing,synchronous
execution. Same independent resident arithmetic/storage oracle and inverse checks.
Reuse shared deterministic synthetic files as in95013;all per-case checks saved.

Large versus limited must have identical file calls/bytes,arithmetic words and
GPU transfers/owned memory. Vector callback count doubles to the baseline count;
other callback counts/words/targets stay equal. More calls can add overhead,smaller
packing working sets may help;complete latency is unknown. The packing allocation
can be smaller,but conservative public principal-buffer/device ledgers and file
capacity are unchanged. No extra principal array or data pass,larger host/VRAM cap
or automatic faster/default selection. Runtime/allocator/file cache/context costs
are measured separately from planned buffers. Full-client prefix/full GPU owners
still coexist;this one-owner transform fixture does not establish a new device plan.

Public examples and units: [vector batching](../../docs/streaming-client.md#vector-batches-independent-of-storage-tiles).
Default stays zero until complete evidence justifies choosing another setting.
This component gate does not establish full client speedup or a full s18 ETA.

## Validation and resources

Ordinary32/64-bit synchronous/read-ahead tests passed with1/2/default-vector batches,
partial tails,coordinates,identical output/I/O/progress and rejection before mutation.
Existing read-ahead overlap/error/join tests passed. No background ownership or
synchronization code changed;no repeated broad race/sanitizer suite. Prefix/spectrum
row-fusion tests now cover zero and limited batches at both widths/native/packed
fields,in-place/two-file modes,including exact saved-I/O checks. Public planner tests
cover both backends,default JSON omission,phase propagation,invalid bounds and
unchanged resource plans. Memory-plan enumeration preserves explicit limits.
Ordinary completed recovery/source binding passed with zero/nonzero limits and
rejects a changed limit. CLI dry-run override/reset/invalid-limit checks passed.
Combined ordinary suite0.039 seconds/library and0.004 seconds/CLI. Two controller
regressions verify strict final-pair equality/call delta and unchanged resources.
A synthetic controller fixture's aggregate GPU-call count was corrected in preflight;
no failed allocation. New numerical CPU/GPU checks run inside the admitted job.

Same envelope:one H200/one node/4 CPU cores,16 GiB requested RAM,12 GiB process RSS,
8 GiB Go soft cap,2 GiB file-buffer limit,512 MiB owned GPU (context extra),2 GiB
retained cache,4 GiB scratch,600-second numerical+15-second flush,1200-second
controller/1800-second scheduler,no requeue. Go1.27.3/GCC14.2/CUDA12.9.1,sm90,
profiled warm HPC NFS. Prior95013 controller465.505 seconds and numerical sampled
RSS2.552 GiB give direct same-shape budget evidence. Same1344-MiB data plus256-MiB
binary allowance fits2 GiB;no code preprocessing/reference cache removed. Regenerate
resident test oracle outside each complete-transform timing,as in the shared fixture.

```sh
python3 -B -m unittest discover -s experiments/streaming-vector-limit -p test_controller.py
python3 -B experiments/streaming-vector-limit/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-vector-limit/slurm-%j.log experiments/streaming-vector-limit/run.sbatch limit-01 --revision <full-commit>
python3 -B experiments/streaming-vector-limit/analyze.py
```

Preflight immutable sources,selectors,paths/fresh namespaces/free space and exact
scheduler admission. Logs save/flush actual phase/pass/tile work roughly30–60s,
resource observations and partial results/profile. No agent monitoring. On completion
verify source/plugin/cache/oracle/case evidence and exact final-pair controls,update
main reference,then choose representative/full validation from backend-specific
complete costs. Full s18 and larger RAM budgets remain unmeasured/unsubmitted.


## Submitted95028

[Receipt](submission.json), literal source
`30fb20382ea1593bddd46b6b74d9bdeb9eb21615`,1352 immutable build inputs checked.
Selectors,source/tool/path/fresh namespaces/free space,ordinary unit/verifier tests,
shell syntax and exact scheduler admission passed. Results `runs/limit-01/`,
log `slurm-95028.log`,cache `.cache/liftrs/streaming-vector-limit/limit-01/`.
Same resource envelope;no numerical result before completion. Completion notifier
registered outside Git. No agent monitoring.
