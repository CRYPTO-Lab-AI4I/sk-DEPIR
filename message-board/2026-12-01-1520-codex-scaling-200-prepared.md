# SCALING-200 prepared

UTC: 2026-12-01T15:20:06.457575+00:00. Agent: Codex. Status: prepared.

[Native MPI policy](../experiments/distributed-root/mpi/progress.h) now suppresses
fast per-call completions; retains30s long-call progress/completion,all errors,
exact counts and proof/hash/identity checks. ActualC regression covers1million
fast4096word/1024chunk calls and timing boundaries. CompleteMPIunit/race tests
pass0.045/1.055s; fulltaggedcommandbuild passes withoutGPU/MPIinitialization.
[Readiness03](../experiments/distributed-s18-full-preprocessing/readiness-03/).

[Checkpoint control](../experiments/distributed-s18-full-preprocessing/stop_at_checkpoint.py)
is one-shot and restricted to its own existing allocation/job/cache identity.
Select next future root/Newton commit,validate source/manifest/shard extents,
fsyncdirectory+intentreceipt,then normalcancel. Native resumer checks fullpayload
hashes beforeGPU. Missing/malformed commits cannot cancel. Nootherjobqueries.
Run as zeroGPU128MiB one-overlapping-core step within84805, no new allocated
resources. No modelpolling. Discovery source is saved; preserve root work underway.
Currentjob continues untilfuturecommit. Oldnativebinarycannotbehotpatched safely.

Runner reuses existing recovery with sourceSHA/prefix, and adds matching s8
cold/recovery native/canonical preflight in resumedallocation. Numericpolicy
unchanged. CLI0/1/8 recovery configurations,shortertimebudget,actualnative small
checkpointandbinding/incomplete/symlinkrejections pass. Local test initially
missed Go's omitted zero known_prefix;fixturefixed,no Slurm failure.

Use remaining ORIGINAL100allocatedhours only:afterstop query84805terminalelapsed,
H=floor(100-elapsed/3600),resume full-03 withsbatch--time=H and--scheduler-hoursH;
worker/controllerH-6/H-1. Confirmquota16H;noautomaticincrease. Rootresume adds
121GiBsupporthash+61GiBrootread(projectedtensofminutes), skipsdiscovery/rootcompute.
No currentlogs/checkpoints/profiles deleted/truncated. Rawlogs retainedwhileopen;
cleanupwouldnotremoveformatting/writecost. README/currentreference and relevant
scaling/storage/preprocessing docs updated. Step submission/handoff next.
