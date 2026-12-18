# Composed streaming client entry point

STREAM-132,December18,2026 UTC. [Implementation](../../encoding/liftrs-shared/streaming_encode.go),
[focused ordinary tests](../../encoding/liftrs-shared/streaming_encode_test.go),
[tiny CPU output/commit integration](../../encoding/liftrs-shared/streaming_encode_cpp_test.go),
[reproduction](run.sh),[saved checks](results/).

## What changed

`RunStreamingEncoding` accepts verified code/message adapters,trusted runtime
configurations,explicit RAM/headroom/transport/private-disk budget,available CPU
workers/GPU/owned-device cap,fresh workspace path and a generic provisional upload.
It composes the existing range-config selector and CPU/optional-GPU encoder;no new
numerical kernel,cache model,service integration or cloud protocol is introduced.

The compute constraint wraps each selected client's existing estimator **before**
ranking. Its immutable execution snapshot retains the same constraint,so a later
Encode cannot reselect unavailable CUDA or a plan above the declared GPU budget.
CPU-worker availability also limits GPU host work. No cost is inferred for another
worker count. The public selector's previous behavior is preserved for existing
callers. Unranked counts now reported by this entry include unavailable compute and
missing prices;unknown cost remains an error rather than a heuristic fallback.

`Preview` reports selection without source payload reads,workspace creation or
backend/upload calls. `OnSelected` receives options,resource ledger,prediction and
provenance before files are created;the application may log or reject it. Actual
execution creates a fresh0700 directory/two0600 workfiles and retains them on success
and failure. Sources/upload remain caller-owned;workfiles are closed by the wrapper.
Outer selection and total wall time are reported separately from existing numerical,
fetch/upload and commit measurements. Successful commit stays authoritative if a
later local close reports an error.

Failures before delegation abort a supplied unpublished upload once. After delegation,
the existing encoder owns publication and abort handling. In particular ambiguous
Commit errors are not followed by Abort or automatic retry. No unfinished-transform
resume,masking/permutation or deletion of useful work is added. Source/manifest
construction and their memory admission remain caller responsibilities before entry.

## Focused validation,not another benchmark chain

Ordinary Go tests verify CPU-only and GPU-offered preview,worker/device-cap exclusion,
no preview payload/workspace/upload side effects,callback failure and existing-workspace
rejection with one Abort. Existing selector tests verify immutable selection/resource
behavior remains intact. No native/CUDA libraries are needed for these checks.

One tiny native CPU integration uses the existing independently verified s4 fixture:
selected/report plan equals the executed plan,canonical streamed bytes equal the
independent packed oracle,private files remain0600,successful Commit happens once.
The same tiny fixture also checks Commit failure remains ambiguous with zero Abort.
These are orchestration/publication checks,not throughput measurements.

Both backend availability/resource choices are exercised in ordinary metadata tests.
**No GPU numerical allocation is made for this wrapper change.** The delegated GPU
encoder and shared storage/readers retain verified97172 numerical/race evidence;
no GPU-specific computation or dispatch code changed. Native CPU exercises the new
filesystem/delegation/commit path,which is common to both backends. Another GPU
performance/integration job would not resolve a new implementation uncertainty here.
If later changes introduce GPU-specific orchestration,validate that behavior then.

Run on HPC using Go1.27.3;native checks require the existing C++ toolchain(gcc14.2.0).
Temporary s4 data lives in test directories;no expensive preprocessing/profile was
created or discarded. No CPU profile is needed for millisecond functional tests.
Existing large caches/profiles remain intact. Timings are Go test execution summaries,
not measured encoding latency. No new Slurm job,resource increase or s18 full run.

```sh
bash experiments/streaming-client-entry/run.sh ordinary
module load gcc/14.2.0
bash experiments/streaming-client-entry/run.sh native
```

[Saved ordinary output](results/ordinary.log),[native output](results/native.log)
and[revision/commands/source seals](results/checks.json) make the check reviewable.
[Application usage](../../docs/streaming-client.md#single-selection-and-encoding-entry-point)
explains the contracts and remaining hardware/model limits. Full s18 remains unrun;
selection is fastest only among admitted priced offered configurations.

## Saved outcome

Source `acfd5a66`;ordinary focused suite passes0.016 seconds,native suite0.030 seconds.
These are test execution summaries,not encoding benchmark numbers. Exact commands,
source seals and skipped GPU-rerun rationale are in[checks.json](results/checks.json).
No new Slurm job. Existing preprocessing/profiles remain intact. README and client/
transport/design/reference documents link the composed API and resource contracts.
