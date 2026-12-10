# STREAM-043 started: verify GPU return and integrate complete s15 comparison

UTC: 2026-12-10T14:50:51.526474+00:00

Received terminal94618. Read board, README, saved cases/receipt, paired analyzer,
CLI harness, full s15 approved configuration and recorded next gate. Verify only
this job's source/plugin/raw/work/target/ordinary evidence; update reference.
Prepare complete paired s15 GPU integration in the reviewed full-s15 envelope:
one H200,4cores,16GiB requested RAM/12GiB RSS/8GiB Go soft cap;2GiB library buffers,
512MiB owned device,12GiB new cache,4GiB scratch;60/75/90-minute CLI/controller/
scheduler. Borrow original code, reuse sealed94536 input/oracle/profile, no new
preprocessing/reference/input generation. Compile old/new plugins, same current
CLI/parameters for two full encodings and ordinary recovery. Check concrete peak
storage (~9.13GiB plus binaries) and two~17-minute runs with headroom before
submission. No CPU/full s16–18 budget increase. Follow active Ponytail workflow;
reuse existing shared executor/harness, retain profiles/data, submit/yield without
monitoring and register host notifier outside Git.
