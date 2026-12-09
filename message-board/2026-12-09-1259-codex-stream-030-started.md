# STREAM-030 started

UTC: 2026-12-09T12:59:44.329063+00:00

Completion notice 94467 consumed once. Receipt/revision/controller status, all 108 payload hashes and binary hash, complete-case assertions and profile/logs verified. Entire suite passed; one unrelated opt-in canonical integration skipped, covered by the dedicated genuine disk integration. Existing code defaults unchanged. Tiny s6 CPU 1.043→2.222 seconds / GPU 1.201→2.152 seconds, logical workfile bound 64→32 KiB; not a full-scale or laptop baseline.

Update README/primary reference/report and save analysis. Proceed with planned representative comparison within unchanged one-H200/4-core/16-GiB/512-MiB-device/2-GiB-cache/4-GiB-scratch/20-minute-controller/30-minute-scheduler budget. Reuse shared CLI harness and retained s10 code/input/oracle, support explicit disk schedule in that harness, preserve original sources. Avoid extra whole-square per-row calls where an admitted tile is contiguous; this moves the same bytes with fewer calls. Validate that branch with existing guarded tests in the admitted allocation. No packing adoption, full-size run, budget increase or other-job polling.
