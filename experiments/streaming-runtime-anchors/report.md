# Reusing full encoding measurements as exact runtime anchors

STREAM-087, December16,2026. **Offline model export/validation passed.**
[Exporter/test runner](run.py),
[model API](../../encoding/liftrs-shared/streaming_runtime_model.go),
[ordinary anchor/selection tests](../../encoding/liftrs-shared/streaming_runtime_model_test.go),
[full s16 evidence](../streaming-s16-blocks/report.md),
[full compact/coalesced s17 evidence](../streaming-s17-candidate/report.md),
[full native-field s17 evidence](../streaming-s17-gpu/report.md).
Results record pinned implementation revision,input SHA256 and exact commands.

## Why exact anchors

Older complete s16/s17 runs predate separate five-transform clocks. Their measured
API totals are useful without inventing a decomposition or repeating encodings.
`StreamingRuntimeCase.APITotalSeconds` represents an exact complete API observation;
FixedSeconds/Prefix/Full must be empty. It matches header and all options including
retained capacities,except the host admission cap. No retention,worker,hardware or
geometry interpolation. Duplicate/invalid/mixed anchor definitions fail validation.
An exact anchor takes precedence over a composed forecast at matching options.
Source/environment/provenance/uncertainty remain explicit;historical measurements
are not freshly validated runtime predictions for changed implementations.

Export five preserved full runs: s16 CUDA CPU-block/GPU-block arms;s17 compact/
coalesced CPU/GPU arms;native-field GPU-block s17. This does not choose between
backends,plugin versions,GPU-block flags or storage layouts automatically;those
remain explicit settings. It supplies baseline costs only. Source JSON hashes and
producer revisions are embedded in provenance;timing boundary is original complete
API TotalSeconds,excluding CLI startup/profile shutdown. Earlier output/checksum
verification remains linked above;no costly payload rehash or numerical rerun is
performed by this offline export.

The shared planner now combines prefix/full retention independently at existing
minimum/quarter/half/all extra capacities:up to16 combinations per tile/fusion
schedule,with duplicate removal and full resource validation. Explicit floors,
workers,device caps and disk capacities remain unchanged. This exposes asymmetric
optima rather than tying both fractions together. It is still a bounded family,
not every continuous retention value or every encoder architecture. Current
phase caches do not coexist,so principal peak admission remains appropriate;
GC/runtime/file-cache headroom remains additional.

## Verification and reproduction

```sh
python3 -B experiments/streaming-runtime-anchors/run.py
```

Fresh default namespace `runs/anchors-01/`;`--name` permits a different fresh run.
Exported model `runtime-model.json`,result/input hashes `results.json`,ordinary
Go test JSONL/stderr alongside. Environment identity in the model is
`HPC-historical/4workers/H200/warm-NFS/profiled/api-total`. It is an explicit
calibration label,not hardware detection or portability evidence. Model plugin
paths retain original provenance;new plugin/settings require separate calibration
or an explicitly reviewed compatibility decision.

Ordinary CGO_ENABLED=0 tests verify all five real full-run anchors through current
resource planning/ranking,unmeasured alternatives staying unranked,exact measurement
precedence,invalid/duplicate anchors and no retention extrapolation. Synthetic
CPU/CUDA models select a prefix-zero/full-retained asymmetric optimum and preserve
explicit floors. Replaying verified95580 models expands supported combinations
from4 to16 per backend without changing their selected options/forecasts. No
numerical kernel/storage behavior changed in this planner update;existing eight
CPU/GPU correctness runs remain applicable. No new GPU timing benefit is claimed.

Two Go workers,existing cached Go1.27.3 toolchain/build cache,15-second test/
25-second command cutoff. Previous targeted tests took8.3 s including cached build;
expected under30 seconds. No Slurm resources,new encoding or numerical profiling:
this is metadata/policy analysis. Retain all existing large caches/profiles. Export
is not an s18 cost model or a larger-memory full-size validation. The separate
resident-array encoder endpoint is outside the current streaming candidate family.


## Verified offline export

[Exported model](runs/anchors-01/runtime-model.json),
[results/input hashes](runs/anchors-01/results.json), [ordinary tests](runs/anchors-01/tests.jsonl).
Source `30b6d2ef337bc043f48dea07988025dd8510ab3a`;elapsed0.868 s,
command zero. All five real full-run anchors passed current header/resource/ranking
checks;each matched its saved options and total exactly,with unmeasured alternatives
unranked. Invalid/duplicate/mixed anchors and unsupported retention tests passed.
No numerical run,new latency measurement or GPU allocation.

| Historical full measurement | API total retained in model |
|---|---:|
|s16 CUDA,CPU Taylor blocks,native fields|4013.450888 s (1 h6 min53 s)|
|s16 CUDA,GPU Taylor blocks,native fields|3139.647827 s (52 min20 s)|
|s17 CPU,compact/coalesced|74505.752674 s (20 h41 min46 s)|
|s17 CUDA,GPU blocks,compact/coalesced|25426.224543 s (7 h3 min46 s)|
|s17 CUDA,GPU blocks,native fields|22037.649303 s (6 h7 min18 s)|

These are original API totals,not encoding-only numbers or newly measured
performance. Models preserve original plugin paths/settings/producer provenance.
They do not infer s18 time,intermediate-memory costs,worker/hardware changes or
speed on the current implementation. Exporting an old baseline is distinct from
validating a general RAM/runtime predictor. Separate resident-array endpoints
remain outside the streaming family.
