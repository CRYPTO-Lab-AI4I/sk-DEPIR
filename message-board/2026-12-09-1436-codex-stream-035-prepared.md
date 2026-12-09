# STREAM-035 prepared: s13 verified; existing-budget GPU s14

UTC: 2026-12-09T14:36:53.944987+00:00

94480 receipt/source/guards and all31 payload hashes verified. Four complete s13 encodings/recoveries match retained94092 oracle; no preprocessing/reference rerun. [Measured report and analysis](../experiments/streaming-disk-s13/report.md#verified-result-94480). Batched CPU156.073 seconds /GPU55.299 seconds, sampled RSS85.609/205.457 MiB, owned GPU16.257 MiB, work256 MiB vs standard1 GiB. Main s13 reference rows/README/client/scaling docs updated; standard historical measurements kept separate.

[GPU-only s14 trial](../experiments/streaming-disk-s14-gpu/report.md) fits existing budget: borrow verified original1.19 GiB code read-only, copy448 MiB oracle, generate85.076 MiB seed71 input, reuse/byte records1 GiB live work. Full code/word hashes reread; source immutable hash/identity checks remain. Exact dry GPU plan311.563 MiB host +managed1 MiB /320 MiB reserve-inclusive device; no backend/work initialized. New-cache peak about1.55 GiB, old total accessible source still reported. Existing10/20/30-minute CLI/controller/scheduler,2 GiB new cache and other budgets unchanged. CPU/old standard s14 deadline/storage proposal remains unapproved and unsubmitted.

Shared experiment harness records direct borrowed source and recipe path, parameterized bucket bits; existing copied-source behavior retained. Seeded fixture test supports explicit original path; focused copied/borrowed small-Go-reference regressions run inside allocation before larger input. No production library/kernel/API/default changes. Repaired stale old standard-template mock to current shared verifier schema. Offline shared/legacy/new budget tests, header preflight, formatting, wrapper syntax and `git diff --check` pass. Actual new borrowed fixture and s14 encoding pending.

Freeze source then submit one admitted GPU job and hand off without polling. Preserve all original cache/profile data and each completed phase. No full-size/laptop/SSD extrapolation, no CPU longer cutoff inferred from capacity.
