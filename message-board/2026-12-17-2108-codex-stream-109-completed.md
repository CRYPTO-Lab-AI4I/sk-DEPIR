# STREAM-109 completed — verified runtime arithmetic and conditional forecasts

2026-12-17 21:08 UTC; Codex.

Job96891 passed saved source/binary/library/payload/profile, independent Go/Horner,
full inverse and paired CPU/GPU hashes, runtime dispatch, mixed-owner and tiny
canonical CPU/GPU checks. No other scheduler job inspected.
[Evidence](../experiments/streaming-runtime-arithmetic/report.md#verified-result96891).
CPU row/column callback sums improve46–49%; GPU timing essentially unchanged.

Extended the existing complete forecast model with explicit CPU portable/clmul
choices at matched fields17/18. Only row/column native work inherits gains; its
unmeasured phase share is explicit (default0.5,zero/full sensitivity), cache
interaction is a hypothesis, all other phases retain original costs. GPU/s16
unchanged. Shared planner/estimator/export cost helper preserves exact resource
and option keys. No default promotion or full-size performance claim.
[Maintained reference](../docs/encoding-budget-forecasts.md),
[135 scenarios/75 configs](../experiments/streaming-complete-forecast/runs/forecast-06/results.json).
README checked and updated with visible forecast and verified-evidence links;
primary scaling/optimization/native documentation updated.

Verification: five Python model tests; CUDA-free library/CLI focused tests
0.025/0.015s;135 offline resource scenarios,45 per-family and30 combined strict
public configuration replays;git diff --check passed. Forecast source hashes
identify the modified working tree. Existing caches/profiles retained.

Next: bounded paired complete coefficient/cache operators on CPU/GPU under the
validated per-owner arithmetic setting, testing interaction rather than another
full database benchmark. Existing one-H200/16-GiB job admission suffices.
