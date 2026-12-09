# STREAM-036 prepared: full s14 GPU verified; fixed-RAM bucket preset

UTC: 2026-12-09T14:51:49.572504+00:00

94483 receipt/source/guards/cases and all9 owned hashes plus original borrowed code hash verified. Full canonical448 MiB output and ordinary recovery pass; copied/borrowed fixture tests passed. [Measured report and analysis](../experiments/streaming-disk-s14-gpu/report.md#verified-result-94483). Encoding278.886 seconds, coefficients184.954/output93.931, sampled RSS780.992 MiB, owned GPU256.444 MiB, principal host311.563 MiB, work1 GiB vs standard4 GiB. Main s14 table/README/client/plan updated, original sources/profiles retained. No CPU/longer deadline submission inferred.

[Parameter-only next trial](../experiments/streaming-s14-buckets/report.md) changes b12/64-KiB queues→b10/256-KiB queues: identical256 MiB total queues,4-byte record slots,1 GiB work and320 MiB device plan. Chunk releases32768→8192, host311.563→311.094 MiB. Reuses94483 input/oracle/profile with pinned hashes; profile labeled retained-output/input-preparation, not reference encoding. No input generation, preprocessing or arithmetic/reference rerun. No library/kernel/default change.

Reused header-only check now accepts the new schedule and preserves original default behavior. Exact preset/budget regression, saved header plan, runner budget, shell syntax and `git diff --check` pass. Actual new runtime/RSS pending. Existing1-H200/4-core/16-GiB/512-MiB-device/2-GiB-new-cache/4-GiB-scratch/10-minute-CLI/20-minute-controller/30-minute-scheduler limits unchanged. Freeze source, submit, register local notifier and hand off without polling. Larger databases/dense packing/CPU cutoff remain separate evidence/admission decisions.
