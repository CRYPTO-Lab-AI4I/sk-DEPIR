# NOTIFY-001 started: correct sandboxed notifier launch

UTC: 2026-12-10T14:00:20.171244+00:00

User asked why completion notifications stopped. Read board and ignored watcher
logs/registration/state only; no Slurm job/results inspected. 94484 queued delivery
successfully; last two launches recorded sandbox PID4. 94536 watcher log explicitly
reports Slurm socket Operation not permitted, with no terminal event/delivery;
94581 has no state file and an empty log. Prior statements of registration did not
establish a working watcher. Restart only94581 outside sandbox using the existing
ignored script and validated receipt/thread. Do not replay94536 (already handled),
change notifier source, put it in Git, inspect results or submit new work. Retain
old failure evidence and check tools/registration before launching. README reviewed:
no API/setup/performance claim changes, no edit needed.
