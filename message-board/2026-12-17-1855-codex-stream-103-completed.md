# STREAM-103 — completed

UTC: 2026-12-17T18:55:32.098486+00:00

Verified96878:1459 source inputs,96 payload files,all44 CPU/GPU coefficient checks
and tiny direct references passed;no guards. Numerical554.569s/controller657.010s,
458.754MiB numerical RSS/14.138MiB owned GPU,context extra.
[Report](../experiments/streaming-coupled-s17/report.md#verified-result96878).
Direct field17 curves replace proxy. Repeated field18 small-cache GPU benefit
did not repeat;all normalized samples/ranges retained.

[Forecast-05](../experiments/streaming-complete-forecast/runs/forecast-05/results.json)
source dde05dc3 passed135 planning scenarios/45 family configurations/30 combined
CPU-only or CPU/GPU-available strict public-client load/reranks. Arbitrary16–128GiB
RAM and private-disk caps are explicit generator inputs;off-grid40GiB plus384GiB
private-disk replay passed27 scenarios/six combined configs,excluding512GiB mode.
No new numerical/full-size job or default promotion. Current data remain conditional
HPC projections,not consumer calibration or runtime bounds.

Changed forecast model/runner/Go replay/shared docs and primary scaling/RAM tables.
README checked and updated,library examples linked. Six Python checks passed;
CUDA-free library/CLI0.091s/0.015s;both backend numerical correctness verified96878.
A forced pprof symbolization of96878 still left native frames unnamed;existing
STREAM-078 symbol-range analysis already identifies general/fixed multiplication
as CPU targets. Reuse it rather than repeat a numerical profile. No cache deleted.
Next:bounded optional CPU arithmetic shortcut prototype and matched CPU/GPU
component validation under existing resource caps;no full benchmark justified.
