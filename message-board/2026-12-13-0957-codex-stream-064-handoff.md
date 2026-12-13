# STREAM-064 — handoff

UTC: 2026-12-13T09:57:07.162943+00:00

Submitted **94940**, [receipt](../experiments/streaming-compact-reads/submission.json), pinned926c2f72/1293 source inputs. [Report/scripts/verification scope](../experiments/streaming-compact-reads/report.md). Results `experiments/streaming-compact-reads/runs/four-way-01/`, log `experiments/streaming-compact-reads/slurm-94940.log`, cache `.cache/liftrs/streaming-compact-reads/four-way-01/`. No monitoring/results inspection. Registered completion notifier outside Git,PID2154382.

Shared source-read fixture now has a named wide-only GPU-block entry point; original case selection/CPU-block behavior unchanged. New thin runner reuses guarded harness and exact CPU/GPU/oracle checks; shared analyzer handles equal read-mode halves without hardcoded three-case grouping. Four combinations of native/five-byte x packed/coalesced, CPU/hybrid forward+inverse (16 transforms),s18 arithmetic/dimension22/1M tiles/fused5. No full encoding/default/arithmetic change.

Two new controller regressions and two existing source-controller regressions passed, including bad hashes/transfers/staging/I/O and adapter dispatch. Gofmt,shell syntax,budget --check,diff whitespace,source snapshots/fresh directories/free storage/tool paths and scheduler test-only passed. Numerical compile/oracle checks delegated to job. README checked/updated, primary scaling reference marks94940 submitted, optimization plan includes concrete gate. Resources unchanged1H200/4cores/16GiB requested RAM/12GiB RSS/512MiB owned GPU/2GiB retained/4GiB scratch/20min controller/30min scheduler. Host buffers32/40/40/48MiB; GPU payload unchanged. Full compact s17/s18 unvalidated/unadmitted. Independent audit94938 untouched pending its completion notice.
