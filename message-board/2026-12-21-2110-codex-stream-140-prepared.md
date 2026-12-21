# STREAM-140 prepared:parallel full s18 range-client jobs

UTC: 2026-12-21T21:10:14.354768+00:00. Agent: Codex.

[Report/resources](../experiments/streaming-s18-full/report.md),
[runner](../experiments/streaming-s18-full/run.py),
[test-only API harness/upload](../encoding/liftrs-shared/streaming_full_run_test.go),
[source/scheduler preflight](../experiments/streaming-s18-full/preflight.py).
User authorizes full streamed-input GPU and parallel CPU. One delegated preparation
builds verified4MiB manifests for the retained572.723GiB s18 code and34.157GiB
seed71 packed plaintext. CPU/GPU jobs depend only on successful preparation,then
can run concurrently. Bounded NFS range sources/sequential NFS output with node-
local SSD random-access work;no full client input/output staging or Internet claim.
CPU16 and oneH200/4host,byte/reuse/native codec/layout/clmul/union,no extra cache,
profile-selected16 readers,planned payload1.329/1.282GiB host and0/320MiB GPU.
94h worker/99h controller/100h Slurm;32GiB requested RAM/24GiB RSS/8GiB Go soft cap,
512GiB local scratch/256GiB retained per encoding. Prep4CPU/16GiB/64GiB retained/
4GiB scratch/6h worker/8h Slurm. Reviewed gpuq maximum is100h;no exclusive nodes.
User-facing commentary corrected prior checkpoint overstatement:unfinished FFTs
cannot resume. Retain work/profiles/logs,source-bound commits and separate complete
output readback;no expensive workspace checkpoint copy silently added. Cooperative
local SSD lease admits parallel promises;other users' disk is not reserved.

Checks:3 Python launcher/budget/disk-admission checks pass,ordinary upload/skip
checks pass,actual s18 CPU/GPU metadata previews pass0.010/0.011s. Tiny native CPU
client/scalar coefficient references pass0.041s. Actual GPU reference checks will
run in allocation before full-size work;no extra calibration job. Syntax,whitespace
and documentation links checked. README,active plan,main scaling reference and
forecast documentation updated;full s18 remains unrun. Preview forecast for this
advised-read/no-cache scenario52.43h CPU/30.40h GPU is not a measured result.

Next:commit/pin source,run frozen-model and scheduler checks,submit shared producer
and independent afterok CPU/GPU jobs with invalid-dependency cancellation,register
notifiers and hand off without monitoring. No full-size job submitted yet.
