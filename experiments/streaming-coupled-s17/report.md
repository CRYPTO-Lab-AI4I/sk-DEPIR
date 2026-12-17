# Direct s17 cache coverage and paired s18 order check

STREAM-102,December17,2026. **Prepared; measurement pending.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller check](test_controller.py),
[shared operator/oracle](../../encoding/liftrs-shared/streaming_coupled_profile_test.go),
[verified predecessor96875](../streaming-coupled-cache/report.md#verified-result96875).
Submission/worker records pin literal source,commands,resource and payload seals.

## Decision and scope

96875 rejects a universal s10 cache-response transfer:CPU s18 small partial gains
are negligible and native can regress,while GPU serialized response is stronger.
Updated complete forecasts now use field16/18 response but field17 is still an
explicit8-byte-native/5-byte-stored proxy. Its16–64-GiB allowances correspond to
roughly14–62% serialized coverage or9–39% native coverage. This range approaches
and crosses the half-workspace prefix-view threshold missing from96875's3–16%/full
samples. A mode recommendation around48/64 GiB could change. Measure this field
and range before treating proxy interpolation as useful calibration.

Direct s17 choices:zero cache;serialized14/22/30/46/50/62/100%;native9/14/19/29/39/
100%,both CPU/GPU (28 samples). These rounded fractions bracket the exact shared
resource plans,not new physical RAM allocations. Real field17,2^22 full/2^21 prefix
values,K=floor(N/5),same tile/vector/in-place/field packing as96875.50% explicitly
checks when a complete prefix view can fit;do not assume response varies linearly
across that threshold without evidence.

Also repeat s18 zero,serialized3%,native3%,serialized16% twice in opposite orders
on both backends (16 samples). The first run's GPU partial-mode gap can affect
48–64-GiB ordering;these pairs check order/run variation before recommending it.
Do not call two samples a statistical confidence interval. Preserve individual
results and order,then report means/ranges rather than choose the fastest sample.
All samples use a fresh workfile namespace and the same field-specific input.

The fixture remains **synthetic coefficient algebra,not canonical Lift-RS
preprocessing or complete encoding**:dense deterministic P/message,sparse degree-
one extension G. Tiny direct Go convolution and Go arithmetic protect the oracle;
large whole-matrix FFT reference shares native arithmetic but independently checks
tiled/cache choreography. Sparse generator,decoded-message input,smaller geometry,
warm storage and implementation environment remain extrapolation limits.

## Resources,checks and reproduction

Unchanged HPC admission:one node/one H200/four CPU cores/16 GiB requested RAM,
12 GiB process RSS guard/8 GiB Go soft cap/512 MiB owned GPU cap(context extra),
2 GiB new retained/4 GiB scratch,900-s numerical/1200-s controller/1800-s scheduler,
no requeue. Native cache at most32 MiB/serialized20 MiB plus bounded phase buffers;
reference arrays/runtime/backend/context extra. Retained source/oracle/work files
project about1021 MiB plus binaries,under1.3 GiB;not measured until run. Tiny CPU
proof now includes fields16/17/18 and passed0.070 s. GPU proof for all three fields
runs first inside allocation,then44 timed samples. Field17 code uses existing
operator/owners,no numerical or public source-validation change.

Based on96875(296-s numerical/398-s controller for32 samples),project roughly6–12
minutes numerical/8–15 minutes overall,not a bound.900/1200/1800-s deadlines retain
headroom. Save each completed sample/profile and timestamped counted native/phase
progress with resource observations;agent does not monitor after submission.
CPU topology/model retained in cpu-hardware.log. Reuse shared launch/validation
patterns;preflight paths/tools/fresh namespaces/free space/shell/scheduler and
allowlists excluding all historical JSON/opt-in profiles. Existing caches retained.

```sh
python3 -B -m unittest discover -s experiments/streaming-coupled-s17 -p test_controller.py
python3 -B experiments/streaming-coupled-s17/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-coupled-s17/slurm-%j.log experiments/streaming-coupled-s17/run.sbatch s17-01 --revision <full-commit>
python3 -B experiments/streaming-coupled-s17/analyze.py
```

Expected results runs/s17-01/;cache
.cache/liftrs/streaming-coupled-s17/s17-01/. On completion verify source/library/
payload/profile/oracle and all44 samples,five-transform/logical-I/O/device controls,
then replace the s17 field proxy and assess s18 repeated-order sensitivity.
Recompute both CPU/GPU grid recommendations while preserving uncertainty and
known fitting alternatives. No full-size benchmark or default promotion.

## Submitted96878

[Receipt](submission.json):job96878,frozen revision29cb044eede7e7e3812701b3592a50de44732608,1459 source inputs.
Results:runs/s17-01/;log:slurm-96878.log;cache:.cache/liftrs/streaming-coupled-s17/s17-01/.
Source snapshot,tool paths,fresh namespaces,free space and scheduler test passed.
CUDA-free library/CLI checks passed0.090s/0.015s;native CPU tiny references
passed0.071s;five Python controller/model tests passed. GPU correctness awaits
the admitted allocation. Completion notifier registered locally and excluded
from Git;registration passed,delivery/wakeup not tested. No agent monitoring.
