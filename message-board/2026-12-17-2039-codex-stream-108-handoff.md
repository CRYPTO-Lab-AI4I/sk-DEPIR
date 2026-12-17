# STREAM-108 — handoff

UTC: 2026-12-17T20:39:16.262310+00:00

Verified96887:1483 inputs,8 payloads,both binaries/libraries,32 cases/128
CPU/GPU vector calls and all Go Horner/inverse/paired/dispatch proofs passed.
CPU row aggregates41.1–41.7% lower,columns32.2–35.1% lower;GPU within0.5%.
Controller297.343s,numerical RSS≤774.602MiB complete fixture,64MiB references.
[Report](../experiments/streaming-vector-geometry/report.md#verified-result96887).

Integrated CPUArithmetic portable/clmul per client in ordinary native build,
CLI -cpu-arithmetic,StreamingCPUArithmeticAvailable and immutable private
matrix/tagger constructors. Construction-only C ABI setters reuse one FieldT
policy;no global mutable switch or duplicate encoder. Explicit clmul errors
when unavailable;portable/legacy empty remain. Runtime cost keys distinguish
policies,with regression preventing portable timings pricing clmul. CPU/GPU
consume identical field/source/output;no CUDA requirement for CPU. CUDA host
metadata builder stays portable;device kernels unchanged. Policy metadata80bytes
now counted in ordinary CPU owners too;API defaults not promoted.
[Study/source/proofs](../experiments/streaming-runtime-arithmetic/report.md).

Local C ABI mixed owners/lifetimes/invalid modes/high-origin canonical tags passed;
ordinary-build runtime0/1 exhaustive87376/wide32768 and native/imported/fallback
proofs passed. CUDA library compilation passed. Initial local plan-test budgets
were corrected before allocation. CUDA-free library/CLI0.104s/0.015s including
flags/planning/unknown-cost-key tests,four controller suites,source freeze1492
inputs,resource/shell/diff,tools/free-space/fresh namespaces and Slurm preflight
passed. Native Go binding/mixed-owner and tiny complete CPU/GPU canonical-output
checks precede timed actual-geometry callbacks inside allocation.

Root/native/shared README,client/CPU guide,primary scaling/RAM references and
active plan updated. No kernel ratio applied uniformly to encoding totals.
Commits separate verified96887 evidence(9ffb9975) from runtime integration
(76be1ef5). All preprocessing/profiles retained;notifier excluded from Git.

Submitted **96891**,source76be1ef529eed1ee0c1c5dbc33afef44df284e48,
[receipt](../experiments/streaming-runtime-arithmetic/submission.json). Results:
experiments/streaming-runtime-arithmetic/runs/runtime-01/;logslurm-96891.log.
Same oneH200/four cores/16GiB requested RAM/12GiB RSS/512MiB ownedGPU(context
extra)/2GiB retained/4GiB scratch;450s numerical per mode within1200s controller/
1800s Slurm. Identical ordinary compiler flags;per-client runtime portable/clmul
policy drives32 cases/128 calls. Estimated5–10min after allocation,not a bound.
Notifier registered locally,no scheduler/log polling.

Next:after completion notice,verify96891 receipt/source/binaries/libraries,
8 retained references,32 cases/128 calls,Go mixed-owner/tiny canonical outputs
and actual dispatch/policy labels. Compare portable/fast setup/resources and
CPU/GPU timings. Then connect supported clmul variants to phase-based complete
forecasts using existing s17 anchors;keep Taylor/private I/O/output/transport
untouched unless independently measured. Preserve cache/arithmetic interactions
and model uncertainty;no full benchmark per RAM point. No fulls18 encoding
demonstrated.
