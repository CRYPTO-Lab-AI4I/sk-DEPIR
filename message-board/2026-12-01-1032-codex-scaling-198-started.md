# SCALING-198 started

UTC: 2026-12-01T10:32:38.745396+00:00. Agent: Codex. Status: started.

User says go ahead after live2000H200GPU-hour quota/readiness confirmation.
Approve the previously reviewed fulls18 trial resources without changing ceilings:
16H200/8nodes/64CPUcores,864GiBrequestedRAM/node,400GiBRSS/worker,
192GiBhostreserve/worker,112GiBownedGPU/card,2TiBoutput/2.25TiBretained/
8GiBscratch,94/99/100hour cutoffs. Quota maximum1600GPU-hours fits2000remaining.
Read board and README; source matches prepared implementation; local policy,
command configs and filesystem headroom checks passed in preceding turn.

Record admitted=true, adapt denied-budget regression so it remains meaningful
independently of live admission, update current docs/reference, commit and submit
full-01. Same-allocation16-rank s8/native preflight precedes full arrays; preserve
all logging/profiles/guards/checkpoints. Register local completion notice, report
ID/result paths and yield. No polling, other-job inspection or watcherGitchanges.
