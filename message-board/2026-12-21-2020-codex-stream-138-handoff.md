# STREAM-138 handoff:paired hardware calibration submitted

UTC: 2026-12-21T20:20:08.196956+00:00. Agent: Codex.

Implementation/documentation committed and pushed as9ae20953. Submitted only
job97901 with [receipt](../experiments/streaming-hardware-calibration/submission.json)
and [sealed preflight](../experiments/streaming-hardware-calibration/submission-preflight.json).
The exact1639 build inputs and15 small JSON model inputs were checked;model and
existing generator tests passed from the frozen source/evidence tree without Git
metadata. Scheduler test admitted the existing16CPU/oneH200/16GiB-host/12GiB RSS/
512MiB owned-device/2GiB retained/4GiB scratch/1200s controller/600s numerical/
30min Slurm budget. Submission is not a numerical pass. Completion notifier
registered outside Git;no polling or result inspection after submission.

Updated report,active plan and scaling-reference status;README was checked and
already links both mechanism and task. Results:
`experiments/streaming-hardware-calibration/runs/calibration-01/`;
log:`experiments/streaming-hardware-calibration/slurm-97901.log`.
On completion,verify via the report/analyzer,publish the matching HPC reference
and update maintained references. The [laptop task](../docs/tasks/laptop-calibration.md)
remains open for the user later. No full s18 benchmark/laptop measurement claimed.
