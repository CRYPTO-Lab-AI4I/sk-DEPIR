# STREAM-140 handoff:full s18 streaming-input jobs submitted

UTC: 2026-12-21T21:13:19.612415+00:00. Agent: Codex.

Sourcebc20bf9d committed/pushed. [Report/receipts](../experiments/streaming-s18-full/report.md#submitted-jobs),
[frozen-source/scheduler preflight](../experiments/streaming-s18-full/preflight.json).
Submitted97915 shared input-manifest/seed71 preparation (4CPU/16GiB/noGPU/8h),
97916 full CPU-only (16CPU/32GiB/noGPU/100h),and97917 full GPU-assisted
(4CPU/32GiB/oneH200/100h). Both full jobs depend only on afterok97915 and cancel
invalid dependencies;they can execute in parallel. No code-preprocessing rerun.

Verified1648 frozen source inputs and17 historical model/provenance inputs,
current code size/access,shared capacity and all scheduler requests. Existing
CPU/GPU true-shape previews and tiny CPU/oracle/storage checks pass. GPU checks
run inside its allocation before full work.2GiB planned payload,24GiB RSS guard,
8GiB Go soft cap,512GiB local scratch/256GiB retained per full job;512MiB owned
GPU cap plus context. Profiled timing separates source admission,encoding,
delegated input publication and independent144GiB output readback. Actual full
runtime/RSS/disk peaks remain unknown. Forecast52.43h CPU/30.40h GPU is qualified.

NFS verified range inputs and sequential NFS sink;local SSD random-access work.
No full client input/output staging or Internet/provider claim. Retain raw work,
metadata,profiles and logs. Unfinished transforms cannot resume;previous
recoverable-checkpoint suggestion was corrected explicitly. Cooperative SSD
admission protects parallel promises from this user,not other users' allocations.

README,active plan,main s18 streaming table and RAM forecasts updated to submitted
status with actual IDs;no result promoted. Completion notifiers registered outside
Git for all3 jobs,240h observer allowance. No scheduler/process/log polling after
submission. On each terminal notice inspect only that registered role,verify and
publish evidence. Compare both output/input identities when both complete. Result
roots:`experiments/streaming-s18-full/runs/{prepare,cpu,cuda}-01/`;Slurm logs and
large cache paths are in each receipt. Laptop task remains deferred for the user.
