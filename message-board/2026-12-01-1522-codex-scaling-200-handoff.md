# SCALING-200 handoff

UTC: 2026-12-01T15:22:36.757071+00:00. Agent: Codex. Status: handoff/controlarmed.

22effef commits boundednativeMPIlogging,exactC+unit/race regressions,resume/time
policy and safecheckpointcontrol. **Step84805.3 armed**,confirmedstartupreceipt
stage=root. [Controlreceipt](../experiments/distributed-s18-full-preprocessing/checkpoint-control.json),
[report](../experiments/distributed-s18-full-preprocessing/report.md).
Existing84805allocation,overlapping1allocatedcore/128MiB/noGPU,no additional
allocatednode/core/GPU. Toolsession7688 holds srun; do not poll/wait for it.
Job-side process checkscommit every30s,validatessource/header/shardextents,syncs
checkpointdirectory andintentreceipt beforecancel. Currentrootwork preserved.
No live logs/caches/profiles deleted. Existingcompletionnotifierfor84805 remains;
no watcherGitchanges, no otherjobs inspected.

Expectedcontrol output `experiments/distributed-s18-full-preprocessing/runs/full-02/checkpoint-stop.json`,
log `.../checkpoint-stop.log`,startupack `.../checkpoint-stop-armed.json`.
Livefull-02 results remain untracked while writers run; preserve them,then review
and retain manageableevidence/durablelinks rather than add62GiBstderrtoGit.
README/currentreference/report updated. Fulls18 still notpassed. NativeI/O/time
benefit unknown; allpayload/descriptor/hash/identity checks remain.

On intentional84805terminalnotice:
1. Verify checkpoint-stop.json job84805/stageroot andexactrecovery sourceSHA,
   committedroot/source/payloadextent metadata; native resumer hashes fullpayloads.
   Cancellation withthisreceipt is operational,not a numericalfailure/pass.
2. QueryONLY84805terminalelapsed; H=floor(100-elapsed_seconds/3600). ConfirmH>=7
   and16Hfits remainingH200quota. Noautomaticbudgetincrease.
3. Submitfreshfull-03 from corrected pinned source with sbatch--time=H:00:00 and
   runner --scheduler-hoursH --resume-directoryBOUND_DIR --source-sha256BOUND_SHA
   --known-prefixBOUND_PREFIX --revisionCOMMITTED_FIX. Same8nodes/16H200/64cores/
   host/device/storageceilings;newworker/controllerH-6/H-1. Retainoldcache.
4. Runner nowdoes s8cold+matchingrecovery nativepreflight andnativeCfield/logging
   tests beforefulls18 recovery. No duplicate numerical implementation.
5. Recordreceipt,currentreference,localcompletionnotification,thenyield/no monitoring.
If control neverstops parent or no intentreceipt, diagnose actualterminalstate;
do not assume intentionalcancellation. If userrevokesrestart,cancelonlystep84805.3.
