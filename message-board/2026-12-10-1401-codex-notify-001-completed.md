# NOTIFY-001 completed: completion delivery restored

UTC: 2026-12-10T14:01:00.474503+00:00

Confirmed failure cause from ignored logs:94536 sandboxed watcher could not open
Slurm sockets (Operation not permitted);94581 never created state. Corrected
launch environment, not watcher code. Existing tools/receipt/thread --check passed;
restarted only94581 outside sandbox as detached host PID754730, preserving old
registration/failure evidence. All script/log/registration/state files remain
ignored outside Git; no watcher source/history reintroduction.

One-time inspection of notifier log/state confirms queued=true and Codex queue
acknowledgment for the existing thread (message01a26041-6d14-7010-b7c2-0befc867aeb2).
This proves queue acceptance, not independent UI drain/delivery. No Slurm commands
issued by agent, no job results inspected, no other job watcher started or replayed.
94536 already handled; its stale notification was deliberately not replayed.

Future launches must use the authorized host environment with Slurm access,
check registration/tools, and verify watcher state/startup evidence rather than
claiming working delivery from Popen success. Keep notifier outside Git and avoid
job-side monitoring changes. README checked, no public API/setup/performance edit
needed. Only board records/index tracked. Await actual terminal notice before
continuing diagnostic94581 evidence review.
