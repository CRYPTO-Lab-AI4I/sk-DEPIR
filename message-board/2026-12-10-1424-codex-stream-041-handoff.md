# STREAM-041 handoff: direct field-word validation94610 submitted

UTC: 2026-12-10T14:24:16.170711+00:00

Verified94603 paired codec benefit and source/data/ordinary checks as recorded in
[prepared message](2026-12-10-1422-codex-stream-041-prepared.md). Updated README,
main reference and plan/design. Evidence/candidate source committed/pushed as
`5f9edf46040885915c51eaace53d6f314084e2c0`.

Submitted **94610** at exact source above. [Report](../experiments/streaming-field-words/report.md),
[receipt](../experiments/streaming-field-words/submission.json), results
`experiments/streaming-field-words/runs/words-01`, log
`experiments/streaming-field-words/slurm-94610.log`, retained data
`.cache/liftrs/streaming-field-words/words-01`. Baseline549e5727 includes the verified
codec improvement; candidate direct word transfers use identical callbacks,
format, arithmetic, I/O and GPU work. New boundary tests and ordinary CGO-disabled
checks selected explicitly. Candidate correctness/performance pending.

No new default/layout/ABI/bulk buffer; preserve read destination on padding/short
read, invalid-write backing, offsets/bounds and successful serialized counters.
Other readers/widths/native sources retain generic path. Conservative host plans
remain, since generic byte/transpose phases still need conversion scratch.

Resources unchanged one H200,4cores,16GiB requested RAM/12GiB RSS/8GiB Go soft cap,
512MiB owned device,2GiB new cache/4GiB scratch; worker600s plus15s flush grace per
version/controller1200s/scheduler1800s. Offline regressions,budget,shell/Python
syntax,Go formatting/parser,report links and diff check passed. Worker compiles
and runs new I/O/ordinary checks; no device result yet. All useful caches and
profiles retained. CPU s15/full streaming s16–18 remain unvalidated.

Host completion notifier registered outside sandbox with unchanged ignored script;
receipt/tools preflight and detached host creation confirmed. A one-time startup
log check recorded successful Slurm access (`waiting`), not just Popen success. Watcher source,
registration/logs/state stay outside Git. No agent scheduler polling, job-log
following, waiting for completion or result review. After terminal notice verify
both pinned source maps, raw payloads, profiles/guards, exact work/output identity,
typed-I/O and ordinary build; update reference and select next optimization using
complete costs. No additional full database or budget increase authorized.
