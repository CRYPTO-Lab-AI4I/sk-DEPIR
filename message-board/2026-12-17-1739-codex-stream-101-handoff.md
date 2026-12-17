# STREAM-101 — handoff

UTC: 2026-12-17T17:39:54.078770+00:00

Executed complete-model priority:inventory anchorsCPU94713/94945,GPU94839/94900/
94946 and coupled95592/95609. Added experiments/streaming-complete-forecast(model,
runner,tests,report,raw135-row grid,45 explicit projection configs),shared Go
planner/config replay test,and [visible budget table](../docs/encoding-budget-forecasts.md).
Source1b4ff851 complete offline export passes135 scenarios and45 public-client
config reranks. Fields s16–s18,CPU/GPU compact/GPU native-file,16/24/32/48/64 GiB,
10/20/30% headroom;all resource/traffic plans use shared validators. Changes to
tile geometry/lifetime with unsupported costs stay unranked. Config export needs
--allow-projection-configs and never runs encoding;ordinary defaults unchanged.

Stage models separate coefficient/output/setup and hypothetical100-MiB/s source/
output,5-ms fetch,50-ms commit. Normalized coupled-cache response transfers from
s10 as an explicit hypothesis,not measured RAM speedup;unseparated warm source
read service can overcount transport. Historical cross-schedule GPU s16→17 check
+6.92% error,CPU s15→17 +53.53%;neither is a controlled RAM residual/bound. CPU s16
baseline especially weak. Partial field/layout/cache costs and physical OS-cache
behavior remain uncertainties. Public source/digest validation not bypassed.

Cheap initial forecast-01 static export found s17 fused7/6 does not fit64-MiB tiles
at s18. Preserved original failed metadata input/log/partial models. Shared validator
now derives6/5 for target and labels schedule adjustment projected;CPU/GPU static
regression added. Fixed local Python syntax and optional-zero JSON-summary handling;
no expensive job failed. Exact current byte-record work20/80/384 GiB compact and
20/128/512 GiB native-file;older32-GiB s16 tables describe different record layout.

Nominal compact GPU forecast crosses native-file reference near48–64 GiB,and s16
full native16-GiB coverage fits24-GiB allowance. This is a material unknown,so added
[bounded coupled cache profile](../experiments/streaming-coupled-cache/report.md):
real s16/s18 arithmetic,synthetic dense P/message,sparse extension G,2^22 full/2^21
prefix,fractions0/3/10/16/100%,CPU/GPU. Uses existing five-FFT executor and backend
owners. Fixture header intentionally NOT canonical code;private test only,no public
API/source-validation relaxation. Small direct-Go convolution plus Go field products/
resident-matrix reference validate coefficients. Large native FFT arithmetic is
shared;generator/geometry/decoded-input scope limits documented. No protocol,
canonical-output,security or full-size performance claim.

Changed Go forecast/coupled test fixtures,experiment scripts/reports/results,
README.md,library README,docs/encoding-status,streaming-optimization,new budget
tables and board. README checked/updated for evidence and conditional scope.
CUDA-free focused library/CLI0.096/0.015 s,native CPU tiny zero/partial/full proofs
0.047 s(two field widths),two Python arithmetic tests,controller and syntax/shell/
diff checks passed. Tiny vector batches were clamped to test domain before proof;
large profile vectors unchanged. GPU tiny validation pending allocated worker.
Original95592/95609 source/library/payload/profile seals reverified;all expensive
preprocessing/profiles retained. No full-size benchmark or default promotion.

Submitted **96875** source289cca7caf2c2ade0e227a2bd27461b046674ce3:
[receipt](../experiments/streaming-coupled-cache/submission.json),
[preflight/resource plan](../experiments/streaming-coupled-cache/report.md#submitted96875).
Results experiments/streaming-coupled-cache/runs/coupled-01/;
log experiments/streaming-coupled-cache/slurm-96875.log;
cache .cache/liftrs/streaming-coupled-cache/coupled-01/.
One H200/four CPUs/16 GiB request/12 GiB RSS guard/8 GiB Go soft cap/512 MiB owned
GPU(context extra),2 GiB new retained/4 GiB scratch,900-s numerical/1200-s controller/
1800-s scheduler,no requeue;unchanged admission. Estimated6–13 minutes after
allocation,not bound. Native counted progress and profiles active;CPU hardware
captured.1455 frozen inputs,paths/tools/fresh namespace/free space/scheduler check
passed. Notifier registered outside Git;no post-submission monitoring or other-job
polling. Watcher/registration remain ignored and uncommitted.

Next after notice:verify complete immutable evidence,small GPU preflights,32 timed
coefficient/oracle cases,logical/private I/O and device invariants. Refit field/
lifetime-specific response hypotheses,update24–64-GiB scenarios,and retain known
fitting alternatives where geometry/storage uncertainty still reverses winners.
Only after useful coverage optimize dominant CPU/GPU bottlenecks. Generic upload
and deferred masking/permutation unchanged. No critical non-obvious decision was
needed to make this progress;dependent work now waits under job-handoff rule.
