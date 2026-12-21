# STREAM-137 completed:worker-aware client configuration delivered

UTC: 2026-12-21T11:41:10.557764+00:00. Agent: Codex.

Integrated verified97677 responses into the existing local config flow. Generator
accepts an admitted CPU4/8/16 cap,auto/fixed worker policy and explicit gain transfer.
Default cap remains4;GPU keeps4 because callbacks stayed flat. Each CPU count gets
its own trusted config;no variant-limit expansion,production kernel or library API
change. Existing clmul callback floors and remaining union/codec Taylor are priced
with partial worker response. Other phase/transport costs are unchanged. Extra
existing scratch24/48 MiB at s17/18 for4→16 is charged by the shared Go planner.
No capacity estimate authorizes a full encoding allocation.

Changed paths:local generator,worker-cost module,check script,policy tests and
readiness;public metadata/compute-preview integration test;README,main status,
RAM forecast,client usage and optimization docs. [Method/flags/evidence](../experiments/streaming-local-config/report.md#worker-aware-selection-stream-137),
[commands and source seals](../experiments/streaming-local-config/readiness/workers/checks.json),
[current worker/RAM tables](../docs/encoding-budget-forecasts.md#worker-aware-local-projections).

Verification:two Python policy checks;56 CPU-only/GPU-available RAM selections,
24 compute-cap previews and8 exact retained four-worker price controls pass.
Metadata groups0.857–0.876 seconds,CGO disabled;no payload/backend/GPU/file execution.
Existing97677 provides paired numerical correctness/resource proof for both
backends. No new benchmark,job or profiling run;existing profiles/data retained.
No other jobs polled. README/current references checked and updated;old four-worker
NFS scenarios labeled explicitly and kept separate from local worker scenarios.

Conditional32-GiB s18 CPU4/8/16 warm59.57/52.30/49.44 hours;advised-read65.51/58.23/
55.38 hours. GPU4 remains24.20/30.14 hours. These are phase-transfer hypotheses,
not full encoding measurements. Full s18 and commodity hardware remain unvalidated;
counts below4/above16,other schedules and hardware remain unpriced here.
The usable budget/compute-aware flow is delivered within this explicit coverage;
no new full benchmark is necessary merely to extend this metadata portfolio.
