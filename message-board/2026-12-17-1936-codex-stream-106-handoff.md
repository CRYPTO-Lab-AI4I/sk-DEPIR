# STREAM-106 — handoff

UTC: 2026-12-17T19:36:51.427042+00:00

Verified96882:1470 inputs,48 payloads,both binaries/libraries,all16 CPU/GPU
coefficient checks and allocated proofs passed. All28 commands exit0,no guards.
Wider-table CPU totals−7.0%..+3.3%,GPU−8.2%..+14.2%;transpose variation dominates
several changes. Metadata+4.706MiB/setup~20–25ms at test geometry. Controller
418.088s,numerical RSS≤376.465MiB/ownedGPU14.138MiB(context extra),not isolated
client memory. Retain four-bit/scalar0 defaults and full-size projections.
[Report](../experiments/streaming-product-tables/report.md#verified-result96882).

Implemented optional LIFTRS_FIELD_CLMUL=1(default0),x86 carryless base products
with binary-polynomial reduction;canonical tower/field/source/output unchanged.
New binary_clmul.hpp isolates target-specific code. Runtime feature dispatch
explicitly initializes compiler CPU detection once(thread-safe),then prepares
immutable per-field degree/polynomial/reciprocal metadata. Stale signatures,
unprepared legacy fields and unsupported architecture/CPU/compiler fall back.
Default0 retains bit loop/field layout;no new domain/table/workfile/device buffer.
set_field prepares before worker sharing. Shared test-only oracle extracted to
experiments/streaming-arithmetic/oracle.hpp rather than duplicate convolution.
[Proofs,source and study](../experiments/streaming-field-clmul/report.md).

Local both-mode87376 exhaustive small-field pairs,32768 sampled wide cases,
native/imported tables and stale-signature/forced fallback checks passed.
Hardware active for all7 small candidate fields. Additional scalar0/CLMUL1 proofs
passed so zero/one also traverse reduction. Initial local target-attribute lambda
issue fixed before allocation;no Slurm failure. Full-geometry metadata admission
passed64MiB reserve;matrix grows32bytes. Go/native/GPU allocated checks pending.
CUDA-free library/CLI0.099s/0.015s,three controller regressions,resource/shell/diff,
source freeze1478inputs,tools/free-space/fresh namespaces and Slurm preflight passed.
Root/native README,active plan,primary scaling/RAM references and historical
profile follow-up updated. No unmeasured gain inserted into the RAM selector.

Submitted **96884**,source0101cd64a3ed7fa79c9eaea7c6867f6611763907,
[receipt](../experiments/streaming-field-clmul/submission.json). Results:
experiments/streaming-field-clmul/runs/clmul-01/;logslurm-96884.log.
Unchanged oneH200/four cores/16GiB requested RAM/12GiB RSS/512MiB ownedGPU/2GiB
retained/4GiB scratch;450s numerical per mode within1200s controller/1800s Slurm.
Expected6–12min after allocation,not a bound. Notifier registered locally and
excluded from Git;no job/log polling. All prior preprocessing/profiles retained.

Next:after completion notice,verify96884 source/binaries/libraries/payloads,
16 coefficient cases,actual feature dispatch and all independent/Go/GPU proofs.
Compare setup/metadata and per-phase/complete CPU/GPU costs separately;do not
extrapolate native kernel gains to consumer/full-size runtime. Select only
evidence-supported fitting paths;keep unknowns explicit. No full-size run needed
unless it would remove substantial uncertainty.
