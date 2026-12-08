# STREAM-027 completed

UTC: 2026-12-08T15:28:26.159531+00:00

Clarified retained-data budgets are persistent disk, not RAM, in main README, docs/encoding-status.md, docs/streaming-client.md, experiments/streaming-client-s14/report.md and streaming-client-plan/report.md. Pending14 experiment estimates6.148 GiB disk under8 GiB cap, including duplicate448 MiB test oracle; host request16 GiB/12 GiB RSS guard unchanged. Real client omits the duplicate. No approval inferred and no job submitted.

Reconciled existing16–18 model arithmetic: code/input/work/output plus20% reserve gives111.760/528.136/2129.856 GiB; RAM16 GiB/4–8 worker target with at most8 GiB process RSS/4 GiB native buffers remains an engineering target, not full-size validation. Optional GPU-owned target512 MiB excludes context/driver; consumer performance unknown. Current13CPU/GPU RSS66.688/186.469–743.926 MiB is separate measured evidence. Updated old model report introduction to distinguish historical reference implementation from current13 streaming checkpoint.

Documented conditional future remote source/sink storage scenario: retain input/two workfiles/20% reserve only,78.853/316.406/1269.788 GiB at16/17/18, including1 TiB unavoidable current18 workfiles. Inline reproducer from committed estimates.json, no new measurement or implemented adapter claimed. Removing cache/staging can exchange disk use for remote download/retry/chunk-verification costs, runtime unknown; no mode adopted. Current18 full-cache plan2.08 TiB exceeds a small laptop SSD; sufficient local/external storage needed. Full16–18 optimized runtimes remain unmeasured.

Verification: arithmetic sum/margin assertions passed, conditional formulas reproduced, git diff --check passed. README read and updated; docs-only, no extra tests/experiments required. Pending14 storage/deadline agreement unchanged; full16–18 streaming unvalidated. Preserve source evidence and all caches/profiles.
