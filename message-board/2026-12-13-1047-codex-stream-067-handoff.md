# STREAM-067 — handoff

UTC: 2026-12-13T10:47:04.222610+00:00

Declared candidate default compact fields/records,reuse,coalesced reads,small batches,GPU blocks for CUDA;existing API defaults preserved. Added explicit backend/read/GPU-block CLI overrides,tests,and paired-backend validation rule in AGENTS.md. README/client guide/primary reference/plan updated. Shared full presets,scripts,header plans and resource rationale in [candidate report](../experiments/streaming-s17-candidate/report.md). CLI tests passed in writable Go cache;controller,budget,syntax,header/source/path/free-space/scheduler checks passed.

Launched CPU-only **94945**,GPU **94946**,source589bfa19/1299 inputs,matching seed71 code/oracle/layout. Separate receipts name all resources/results/logs. Per-job4cores/16GiB requested RAM/12GiB RSS/192GiB retained/4GiB scratch;CPUzeroGPU/84h CLI/88h controller/96h scheduler,GPUoneH200/512MiB owned/36h CLI/40h controller/48h scheduler. User explicitly authorized both full runs. Generous CPU limit accommodates unknown full runtime. Header plans80GiB work,1146.688MiB host inclreserve,0/320MiB device inclreserve. Notifiers registered outside Git PID2172854/2172857. No monitoring/live result inspection. Active outputs excluded until completion. Continue independent vector-layout optimization as requested;running sources pinned.
