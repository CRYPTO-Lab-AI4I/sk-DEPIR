# STREAM-042 prepared: typed gain verified; GPU target-return candidate ready

UTC: 2026-12-10T14:42:57.464434+00:00

[94610 result](../experiments/streaming-field-words/report.md#verified-result-94610):
all1206 candidate/1199 baseline source hashes,48 payloads,24 bounded transforms,
exact work/output/counter identities, typed-boundary/backing/padding tests,
profiles and ordinary build passed, no guards. Packed CPU4.429→3.781s (14.6% lower),
hybrid2.333→1.644s (29.5% lower); native controls≤2.2% drift. Controller182.778s,
sampled RSS401.699/399.918MiB. Means pool forward/inverse, fixed-order profiled warm
HPC NFS—not full database/statistical/SSD/laptop/physical peak evidence. Retain
checked direct field-word code. Updated README/current reference/design/plan.

[Next candidate](../experiments/streaming-taylor-return/report.md): only Taylor's
changed target prefix returns from GPU, instead of unchanged source windows too.
Add guarded private prefix download, retain exact-extent ordinary vector download,
use same ABI/upload/kernel/layout/allocations/host suffix. Update public comment
and CUDA README. No new API mode, buffer or dependency for ordinary CPU builds.

Updated all shared FFT/product/prefix/coefficient test-counter callers for distinct
H2D/D2H plus Taylor return savings; pointwise difference formulas include savings.
Legacy records without target/savings fields retain historical zero-savings model;
no old result rewritten. Add optional callback target word counts and exact
model tests. Paired runner builds/seals distinct old/new CUDA plugins, rather than
sharing candidate plugin with baseline. Same three CPU/hybrid forward/inverse
subdomains, unchanged file/callback/upload/owned-device work; only D2H decreases.
New focused real API test compares s4/32-bit and s18/64-bit target output/suffix to
CPU, quotient/remainder, full-domain metadata/high global addresses, invalid Count0.

Resources unchanged small subset: one H200,4cores,16GiB requested RAM/12GiB RSS,
8GiB Go soft cap; owned GPU512MiB; new cache2GiB,scratch4GiB; numerical suite600s
plus15s flush grace per version/controller1200s/scheduler1800s. Extra old-plugin
compile/focused device checks fit earlier183s paired controller with headroom.
Raw retention≤1280MiB plus256MiB binaries allowance; no larger/full-s18 allocation.

Offline new transfer/model/work/budget/source/plugin-selector regression and all
affected fileFFT/product/prefix/coefficient evidence regressions passed. Python/
shell syntax,Go formatting/parser,report links and diff check passed. Native/CUDA
compile,target/suffix/ordinary/numerical and runtime checks remain unrun before
allocation. Commit/push pinned source,submit return-01 and register verified host
notifier. No monitoring. After terminal evidence gate, prepare full s15 GPU
integration comparison from retained inputs under reviewed full-s15 limits;
stop micro-tuning here, check concrete disk/deadline headroom, preserve admission.
CPU s15/full streaming s16–18 remain unvalidated; no full-size speedup/ETA claim.
