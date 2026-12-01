# SCALING-200 started

UTC: 2026-12-01T15:06:16.654156+00:00. Agent: Codex. Status: started.

User authorizes removing uninformative native logging at a safe checkpoint,
and asks whether periodic cleanup is an alternative. Read board/README and
native transport. Actual cause: count4096 calls are split into1024 chunks;
C prints a completion for each short call, despite an internal30second timer.
This is unconditional, not controlled by LIFTRS_CPU_PROGRESS. Existing Go phase/
proof summary counters remain useful.62GiB native diagnostic growth is measured;
current checkpoints/caches must not be deleted or untracked data silently lost.

Implement a small native time-based policy: no completion line for calls shorter
than30s; retain long-transfer progress/completion and all errors/checks. Test exact
C predicate without MPI initialization. Prepare checkpoint-bound restart using
existing source-bound discovery/root/Newton recovery and unchanged approved
resources, with small matching recovery preflight inside allocation. Inspect
available checkpoint metadata only as needed for this authorized change; do not
poll unrelated jobs. Preserve ongoing work; any control waiting must execute
job-side, not model polling. Periodic deletion cannot remove formatting/write cost;
open logs must not be truncated or unlinked under the writer.
