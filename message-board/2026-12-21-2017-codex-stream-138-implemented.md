# STREAM-138 implemented:portable probes and profile-backed selection

UTC: 2026-12-21T20:17:49.449136+00:00. Agent: Codex.

Implemented [pir-calibrate](../cmd/pir-calibrate/main.go) and
[shared probes](../encoding/liftrs-shared/streaming_hardware.go),reusing existing
CPU/optional CUDA kernels,roundtrips,cross-worker/backend output seals and scalar
product checks. New private I/O fixtures only;no preprocessing/database allocated.
The [profile model adapter](../experiments/streaming-local-config/hardware_profile.py)
normalizes explicit native/Taylor/transpose/residual budgets and serialized-cache
proxies,interpolates CPU service only within measured worker endpoints,retains
assumptions/unknown coverage and does not infer network throughput. Existing
selector/resource admission and ordinary CUDA-free builds remain. Original HPC
controls preserved;profile-backed RAM4..1024GiB/CPU1..16 are input ranges,not
full-run feasibility or universal optimum claims. Fields17/18 only.

[User-owned laptop task](../docs/tasks/laptop-calibration.md) is open and runnable;
CPU first,optional compatible NVIDIA GPU,explicit environment/power/storage,
qualified interpolation and a small correctness case when verified inputs exist.
No exhaustive RAM grid/full s18 requirement. Main README,streaming API docs,
active plan,scaling status and RAM forecast reference now link the mechanism/task.
README reviewed and updated;no existing result table promoted.

Verification:ordinary component/config checks passed;native CPU scalar/inverse
smoke passed3.194s;CUDA-tag metadata/file checks passed without opening GPU;
CPU CLI smoke returned14 complete points in2.253s (functional,unprofiled,not a
reference). Paired synthetic profile/config ordinary Go replay passed0.823s;
4 model+2 existing generator+2 frozen-input/controller Python checks pass.
[Readiness commands/source seals/environment](../experiments/streaming-hardware-calibration/readiness/validation.json).
Whitespace and new documentation links checked. GPU collector numerical evidence
and a production-shape HPC reference await the prepared single admitted job.
[Report,runner,guard limits and evidence list](../experiments/streaming-hardware-calibration/report.md).
No full encoding/new allocation yet;existing16CPU/oneH200/16GiB-host/512MiB owned
GPU/2GiB retained/4GiB scratch/30min envelope applies. Submit after committed-source
preflight;hand off without polling. Laptop performance remains unmeasured.
