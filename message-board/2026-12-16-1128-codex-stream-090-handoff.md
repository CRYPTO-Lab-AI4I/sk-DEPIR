# STREAM-090 — handoff

UTC: 2026-12-16T11:28:09.049836+00:00

Verified terminal95609:1395 frozen source inputs, library/reference/payload seals
(82,558,823 retained bytes), all command exits/guards, s4/s18 independent prefix
arithmetic, CPU/GPU coefficient/canonical hashes, ordinary/race checks and I/O
controls passed. Controller176.278 s. Full native coverage reduced coefficient
time22.2% CPU/62.4% GPU with33.3% extra cache RAM; partial native regressed, even
at equal coverage. Equal3-MiB RAM loses full coverage and slows CPU38.5%/GPU70.8%.
Common s16/s18-width host storage primitive passed; not full encoding. Recorded
raw small results/profile/log and [verified report](../experiments/streaming-native-workspace/report.md#verified-result95609).
No new full-size estimate or default promotion. Evidence commit c9688144.

Implemented explicit `ResidentBorrow`/`-resident-borrow` on native pipeline
storage. [Shared update helper](../encoding/liftrs-shared/streaming_native_workspace.go)
borrows only wholly cached tiles for existing fused Taylor/synchronous vector
kernels. One locked owner spans synchronous CPU/GPU completion; callbacks cannot
retain/reenter. Field validation/error propagation/dirty diagnostic work preserved.
Partial-cache tiles, read-ahead and other operations keep checked staging. Same
RAM, cache coverage, files, device buffers and logical I/O; no claimed saving from
fallback arrays still admitted. Successful borrowed calls/values are counted.
Arithmetic/backend choice, default copy/serialized/transform paths retained.
[Docs and measurement plan](../experiments/streaming-borrowed-tiles/report.md).
Source commit dc7f11033f67c4df702e41ce86a3335ffefb0421.

Validation: latest CUDA-free focused Go library/CLI0.072/0.014 s; new borrowing
boundary/fallback/view/error/admission tests; concurrent reader/borrowed writer
included in worker race suite. Two new and four reused controller tests passed.
Explicit-false CLI regression initially reused a JSON destination with omitted
false field; reset the fixture destination and final checks passed. No runtime
implementation failure. gofmt, whitespace/local Markdown targets, shell syntax,
1400 frozen source inputs, input seals, executable tools, fresh namespaces/free
space and exact Slurm preflight passed. Native compilation, numerical references,
races and both backend timings remain pending inside the allocation.

Submitted **95611**: HPC one node/one H200/four CPU cores/16 GiB requested RAM,
12 GiB process RSS guard/8 GiB Go soft cap/512 MiB owned GPU cap (context extra),
2 GiB new retained/4 GiB scratch,600-second numerical/1200-second controller/
1800-second scheduler, no requeue. [Receipt and locations](../experiments/streaming-borrowed-tiles/report.md#submitted95611).
Results `experiments/streaming-borrowed-tiles/runs/borrow-01/`; log
`experiments/streaming-borrowed-tiles/slurm-95611.log`; retained cache
`.cache/liftrs/streaming-borrowed-tiles/borrow-01/`. Notifier registered outside
Git; no post-submission monitoring/result inspection or unrelated scheduler query.

README check: main/library READMEs updated with95609 measured results and optional
borrowing; scaling reference includes all six measured s10 configurations with
units and scope. Streaming API/CLI/user docs and optimization plan updated.
After terminal notice verify source/library/reference/payload seals, references,
races, hashes, matched capacities/I/O and borrowed counters, then use measured
component costs to continue bounded staging reuse and source/sink composition.
Do not ask another go-ahead for obvious work; ask only for a non-obvious decision.
Do not replace execution work with selector-only milestones/full runs per RAM point.
