# STREAM-107 — handoff

UTC: 2026-12-17T19:58:43.581315+00:00

Verified96884:1478 inputs,48 payloads,both binaries/libraries,all16 CPU/GPU
coefficient checks and exhaustive/wide/Go/table/fallback proofs passed. All32
commands exit0,no guards. Hardware active. CPU totals8.2–16.7% lower;rows44–49%,
columns30–39%,pointwise54–57% lower. GPU arithmetic effectively unchanged;total
variations largely transpose. Extra metadata80bytes,no I/O/cache/device growth.
Controller417.562s,max numerical RSS379.574MiB/ownedGPU14.138MiB(context extra),
not isolated client memory. Leading CPU candidate,not default/full-client factor.
[Report](../experiments/streaming-field-clmul/report.md#verified-result96884).

Added test-only actuals17/s18 full row/column vector geometry,8/64MiB caller
batches,first/end-of-domain origins. Existing CPU/GPU callback owners reused,
no full domain allocation or new production implementation. Independent Go
Horner spots(derivation beside code),complete CPU/GPU/paired forward hashes and
full inverse/input equality. Per-call timing includes native validation/gather/
scatter or GPU transfers,excludes setup/generation/Go checks/hashing/persistence;
setup/profile/resource boundaries documented.64MiB reusable input/forward references
retained;larger batches keep deterministic recipe/hash to avoid redundant storage.
[Fixture/report/runner](../experiments/streaming-vector-geometry/report.md).

Shared paired runner now derives binary path from fixture label and labels nested
scopes accurately. Focused controller assertion covers label. CUDA-free library/
CLI0.095s/0.015s,three controller regressions,resource/shell/diff,source freeze1483
inputs,tools/free-space/fresh namespaces and Slurm preflight passed. Native/CUDA
fixture compilation and geometry proofs run in allocation;both small8MiB field
cases precede larger batches. README checked and updated,as are primary scaling,
RAM forecast caveats,active plan and native README. No unmeasured gain inserted
into existing automatic-selection models. Earlier caches/profiles remain intact.

Submitted **96887**,source1cfff5c586cae719ce300e26f7e38d51f8cb317d,
[receipt](../experiments/streaming-vector-geometry/submission.json). Results:
experiments/streaming-vector-geometry/runs/geometry-01/;logslurm-96887.log.
Unchanged oneH200/four cores/16GiB requested RAM/12GiB RSS/512MiB ownedGPU/2GiB
retained/4GiB scratch;450s numerical per mode within1200s controller/1800s Slurm.
128 timed callbacks across32 shape/build cases. Expected8–15min after allocation,
not a bound. Notifier registered locally/excluded from Git;no job/log polling.

Next:after completion notice,verify96887 source/binaries/libraries/payloads,
32 cases/128 calls,Go Horner/inverse/CPU/GPU/paired hashes and actual dispatch.
Compare full-geometry CPU candidate gains,backend setup and metadata,keeping
GPU costs separate. If sufficient,integrate the leading arithmetic route with
explicit portable fallback/configuration and update phase-based projections using
existing complete anchors;do not multiply total encoding by a kernel factor or
request full benchmarks per RAM point. No fulls18 encoding demonstrated.
