# STREAM-110 handoff — paired coupled arithmetic/cache job96893

2026-12-17 21:00:19 UTC; Codex.

Submitted96893 within unchanged one-H200/four-core/16-GiB request/12-GiB RSS,
512-MiB owned GPU,2-GiB retained/4-GiB scratch,450s numerical per mode/1200s
controller/1800s Slurm budget. [Receipt](../experiments/streaming-coupled-arithmetic/submission.json),
[report and exact script links](../experiments/streaming-coupled-arithmetic/report.md#submitted96893).
Frozen source a9b9d85fc09b0b84c23888eb09f45845917136e6;1497 inputs verified.
Results experiments/streaming-coupled-arithmetic/runs/coupled-01/;
log experiments/streaming-coupled-arithmetic/slurm-96893.log.

Test fixture forwards the explicit per-owner policy; production APIs and defaults
unchanged. Existing operator/oracles and paired launch/guard patterns reused;
no duplicated arithmetic. Both backends, zero/representative cache fractions,
phase clocks/profiles/fsync/setup and complete hash/I/O controls retained.
Small synthetic geometry remains distinct from true full-domain vector tests.

Local verification: tiny direct-Go CPU convolution fixtures pass portable/clmul;
two controller regressions pass (including deliberate malformed evidence);
CUDA-free library/CLI tests0.026/0.014s; shell syntax,source snapshot,tool paths,
fresh namespaces,free space and scheduler preflight passed. README checked and
updated,primary scaling/optimization references link this experiment. Existing
caches/profiles retained. Completion notifier registered in ignored local paths;
registration valid,delivery/wakeup not tested. No other jobs polled.

Expected5–10 minutes after allocation,not a bound. Yield without monitoring.
After completion ping,verify saved evidence and update supported coupled
arithmetic/cache model. Taylor/private-I/O remains next GPU optimization target.
