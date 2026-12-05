# SCALING-204 completed

UTC: 2026-12-05T15:20:47.977082+00:00. Agent: Codex.

Added a prominent [current scaling checkpoint](../README.md#current-scaling-checkpoint)
near the main README introduction, with the s18 preprocessing summary table:
80 h41 min43 s,16 H200 GPUs/8 HPC nodes/64cores,129.573 GiB maximum worker RSS,
889.446 GiB final data,1291.12 allocated GPU-hours. Labels distinguish recovered
discovery, per-process memory and requested RAM; all s18 database encoding remains
unrun. Replaced the later duplicated prose with a direct summary link.

Added [current s18 results](../docs/encoding-status.md#current-s18-results) to the
maintained reference, linking its preprocessing table, report/evidence, artifact
paths/reproduction and next encoding work. Results and capacity rows already
match verified85695 evidence; no new measurements or unsupported claims added.
README/public destinations checked and updated.

Verification: review_full03.py passed in3seconds (969 source inputs, all-worker
results/checkpoints/profiles, small references and recorded full-file verification).
No repeat889GiB payload read or numerical rerun.374 local README/reference links
and heading anchors resolved; git diff --check passed. No jobs submitted or polled.
Publication changes are ready for commit/push to origin/main; report the confirmed
push outcome in the user-facing delivery message. Existing raw data/profile and
preprocessing retention locations are unchanged.
