# STREAM-054 — started

UTC:2026-12-11 18:48. Agent:Codex.

Completion notice authorizes inspection of94774 only. Receipt/source match; worker failed at candidate quick checks after all baseline numerical cases. NativeIO.* accidentally selects TestStreamingNativeIOProfile while baseline fixture environment remains set, so that benchmark attempts to recreate existing baseline files. Individual candidate native/compact/callback checks pass; candidate numerical comparison did not run. No guards failed. Preserve partial baseline and profiles, label overall failure and make no speedup claim.

Fix exact test selection and shared paired-runner preflight before expensive phases; add a regression reproducing the broad-pattern selection. Preserve failure receipt/evidence, prepare a fresh same-budget retry and source pin. Update report/README/scaling reference/board. Existing one-H200/4core/16GiB-host/512MiB-device/2GiB-cache/30-minute envelope unchanged, no full s17/s18. No other jobs inspected.
