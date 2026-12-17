# Taylor source duplication at true streaming-client dimensions

STREAM-111, December17,2026. **Prepared; no traffic result yet.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller regression](test_controller.py), [local preflight](local_preflight.py),
[grouped/exhaustive counter](../../encoding/liftrs-shared/streaming_taylor_transfer_test.go),
[native/backend metadata audit](../../encoding/liftrs-shared/streaming_taylor_transfer_cpp_test.go),
[shared coalescing geometry](../../encoding/liftrs-shared/streaming_taylor.go).

## Decision and scope

Taylor takes about55% of the measured low-memory s17 GPU encoding total. Existing
coalesced reads remove duplicate private-file reads within a batch, but expand
those words back into fixed per-term slots before host/native/GPU work. A future
indexed-source interface might pass the union directly. Before writing another
backend/ABI, count how much payload and slot expansion this can actually remove
at true s17/s18 schedules. Counts alone cannot predict kernel/runtime benefit.

Use the selected24-GiB compact CPU/GPU plans from forecast06 as metadata: true
field17/domain2^34 and field18/domain2^36, actual prefix dimensions,64-MiB storage
tiles, small default Taylor capacity and existing fused levels. These are planning
allowances, **not24-GiB allocations or new memory admission**. The plans' resident
arrays are never allocated. Clone source plans from the pinned Git object,
save the selected four-plan manifest and seal both source and input bytes.

For each prefix/full forward Taylor schedule, use the production plan validator,
source intersection and coalescing helper. A local block is a translated copy of
any other; interior tickets between degree boundaries have identical traffic.
Count one representative per constant run with its exact multiplicity, checking
both endpoints. Compare against exhaustive production cursors over small domains,
capacities, levels, quotient/remainder passes and source degrees. This avoids
full-size data or billions of loop iterations. Forward/inverse differ in ordering,
not aggregate traffic; coefficient totals weight three prefix/two full transforms.
Fused passes contribute one whole-domain payload per transform; they do not get
an invented saving from the proposed indexed window interface.

Report packed target+per-term input words versus target+source union words,
unchanged target return, active source-slot copying and per-pass counts. On GPU,
these are current/potential payload bytes; on CPU there is no H2D transfer, only
possible avoided slot expansion. Both backends check true-domain degree metadata
against the native owner. The coalescing helper is factored from the existing
snapshot code without changing read order, copies, padding or arithmetic.
Tiny direct-Go/snapshot/poisoned-padding and CPU/GPU numerical checks run before
metadata work, including actual high-level Taylor target returns and tiny complete
canonical outputs. This protects the shared CPU/GPU input behavior.

An indexed interface is **unimplemented**. It could reuse existing admitted staging
and device capacity, but would add bounded per-term map metadata (at most21 terms),
map validation/indexing and potentially extra transfer calls. Kernel/setup costs,
CPU/GPU speedup and complete runtime are unknown. Existing private I/O, output,
disk extents and canonical representation would be unchanged. No memory-time
trade-off, runtime gain, hardware support or default promotion is inferred from
these counts. If the potential is substantial, the next step is a bounded explicit
prototype on both backends; otherwise avoid that rewrite.

## Resources, preflight and reproduction

Unchanged HPC admission: one node/one H200/four CPU cores,16 GiB requested RAM,
12 GiB process RSS guard/8 GiB Go soft cap,512 MiB owned GPU cap (context extra),
2 GiB new retained/4 GiB scratch,120 seconds metadata work inside1200-second
controller/1800-second scheduler, no requeue. Metadata owners reserve bounded
backend tiles/scratch, never domain arrays. No numerical database work. Expect
roughly2–5 minutes after allocation, dominated by compilation/setup,not a bound.
Use existing shared launch guards/preflight/source seals and fresh namespaces.
Retain profiles (setup/metadata,not FFT profiles), commands, hardware, phase logs
and all four completed metadata cases. The native/metadata work should finish
well under30 seconds per phase; phase counters flush after each plan. Longer
builds retain resource observations without claiming numerical progress.

Local CUDA-free tests check exact four-plan admission, grouped/exhaustive counts,
coalesced inputs and poisoned padding. Native CPU tiny direct-convolution checks
passed after the shared helper refactor. GPU/backend degree and numerical checks
run in allocation. Retained metadata/results project below64 MiB plus binaries
and small source snapshot; no large input cache is created because no large
numerical inputs exist. Existing profiles/caches remain intact.

```sh
python3 -B -m unittest discover -s experiments/streaming-taylor-transfer -p test_controller.py
python3 -B experiments/streaming-taylor-transfer/run.py --check
python3 -B experiments/streaming-taylor-transfer/local_preflight.py
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-taylor-transfer/slurm-%j.log experiments/streaming-taylor-transfer/run.sbatch transfer-01 --revision <full-commit>
python3 -B experiments/streaming-taylor-transfer/analyze.py
```

Expected results runs/transfer-01/;cache
.cache/liftrs/streaming-taylor-transfer/transfer-01/. Local preflight refuses to
overwrite evidence; reproduce with fresh output. Submit then yield; no polling.


## Submitted96906

[Receipt](submission.json), [preflight](submission-preflight.json).
Frozen source9b9a57e4b69f8393741b45ccab219c4fcbea3c4f;1505 build inputs.
Results runs/transfer-01/;log slurm-96906.log;cache as specified above. Source
snapshot/shared paths/tools/fresh namespaces/free space/scheduler preflight passed.
CUDA-free four-plan admission, grouped/exhaustive counts, coalescing/poisoned
padding and native CPU tiny direct-convolution checks passed locally. Focused
CUDA-free library/CLI0.044/0.014s; six model tests and one controller test passed.
GPU metadata and numerical checks run in allocation; no result claim yet.

One local metadata path issue was corrected before submission: CPU plans retain
empty CUDA paths. The four-plan admission preflight now checks both CPU/GPU shapes
without loading CUDA. No allocation was spent on that correction. Completion
notifier registered in ignored local paths; registration valid, delivery/wakeup
not tested. No agent monitoring. After completion, verify the saved counts and
correctness before deciding whether the indexed-source prototype is worthwhile.
