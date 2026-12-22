# Local-storage configuration delivery

STREAM-130, December18,2026 UTC. This bundles existing evidence into a usable
configuration flow; **no new scheduler or numerical benchmark job**.
[Generator](build.py),[focused policy checks](test_build.py),
[public config/selection replay](../../encoding/liftrs-shared/streaming_local_config_test.go),
[existing phase-cost calculation](../streaming-local-reads/sensitivity.py).

## Usage and scope

Generate a fresh directory of trusted `StreamingRangeClientConfig` files:

```sh
python3 -B experiments/streaming-local-config/build.py \
  --s 18 --ram-gib 32 --disk-gib 384 --backend cpu \
  --storage-state advised-eviction --output /tmp/my-local-config
```

To offer CPU and GPU to the shared selector,use `--backend both --cuda-path` with
the client's explicit trusted plugin path. This path is not opened during config
generation/planning. CPU-only uses no CUDA. Reference compute is four HPC Xeon6710E
workers and one H200 for GPU,not an arbitrary laptop/consumer-GPU measurement.
Both configs share one model environment and differ in actual backend options;
only offer backends available on the client.

Caller inputs are field17/18,total RAM16–128 GiB,private work/output cap,and assumed
input/output throughput (`--input-mib-per-second`, `--output-mib-per-second`).
The cap is checked by the existing Go planner during ranking,not by Python byte
arithmetic. RAM reserves20% headroom(minimum2 GiB) plus256 MiB transport. Private
compact work/output remains80 GiB at s17/384 GiB at s18,including34/144 GiB output.
A smaller cap can therefore yield no admitted choice;the generator never silently
enlarges it. Zero disk cap means unconstrained by this caller,not zero disk use.

Read each JSON through `ReadStreamingRangeClient`;applications can decode the
trusted configs and pass them to `SelectStreamingRangeClient` with the manifest's
exact `environment` and current budget. The returned client uses the same admitted
options for `Rank` and `Encode`. See[existing range API](../../docs/streaming-transport.md).
`pir-encode` remains a local-file CLI and does not directly consume this range-client
config format. Input/output adapters and generic provisional upload remain unchanged.

Use a local random-access workspace. Streaming remote input/output does not remove
internal work files. Current exported policies use explicit clmul/union/native-codec/native-layout64-MiB
options from the retained forecast,with serial/4/16 transpose readers. STREAM-133
now adds optional serialized pipeline caches alongside no-cache;the explicit
read/preparation/flush hypothesis is documented below. Admission is exact;latency
and cache savings are projections,not proof of the fastest local RAM policy.

## Evidence and assumptions

The generator reuses the verified97080 no-cache configuration and the serial97103
transpose-only sensitivity. Only historical transpose phase cost is replaced with
local row-stride rates. Other compute/setup/private I/O/output costs remain full
historical anchors with previously stated component-transfer hypotheses. Prefix
shuffle uses a declared large-row proxy;no NFS cache-response curve is imported.
Warm/advised-eviction states are **different caller-selected scenarios**,not selectable
implementations or confidence bounds. The default uses advised-eviction rates;
accepted cache advice does not prove cold OS/device caches.

Transfer throughput is explicitly assumed;fetch/commit overhead retains5 ms/50 ms,
without overlap. Changing transport rates updates the shared model service costs,
not local numerical clocks. The manifest seals source configs,phase evidence,
generator and cost code,records current Git revision and all exact exported paths.
Library numerical defaults are unchanged. No production security/TRL5 completion
or measured full s18 runtime is implied.

[97172 is now verified](../streaming-transpose-readers/report.md#verified-result97172),
including the focused race check. Reader integration is bundled into this same
configuration flow below;no new benchmark chain was launched.

## Verification and resource cost

One focused Python policy check covers CPU/GPU environment compatibility,exact
options/case binding,disk/RAM inputs,no fictional local-cache response,scenario
separation and invalid rates/plugin settings. One ordinary Go metadata replay
strictly reads both exported configs,uses public planning/selection for CPU-only
and CPU/GPU availability,checks current RAM/disk limits and selected-client replay,
and rejects incompatible environment assumptions. No source/domain arrays are read
or allocated;test readers are header-only stubs and must never reach Encode.
This is sufficient for the generator change;existing numerical CPU/GPU evidence
remains linked above. No new kernel/integration benchmark is needed.

```sh
python3 -B -m unittest discover -s experiments/streaming-local-config -p test_build.py
PIR_LOCAL_CONFIG_TEST_DIR=/tmp/my-paired-config CGO_ENABLED=0 \
  go test ./encoding/liftrs-shared -run '^TestStreamingLocalConfig$' -count=1
```

[Saved readiness files](readiness/) retain the paired s18/32-GiB/384-GiB-cap generation,
manifest,commands and checks. Hardware assumptions are projections;the local metadata
check is not another encoding timing. Full pipeline validation remains the existing
s17 endpoints;97172 also passed. This is not an exhaustive new benchmark matrix.

## Saved configuration verification

Source `3eb500e9`;[command record](readiness/checks.json),[generation log](readiness/generation.log),
[selection check](readiness/selection.log),[paired configs and manifest](readiness/configs/).
The single focused public replay passes in0.019 seconds. CPU-only and GPU-offered
selection both admit/replay their exact plans and reject mixed environments.
No numerical job launched. `/trusted/plugin.so` is a planning-only example path;
execution requires the caller's real trusted plugin. Generation initially caught
an invalid zero model-case host cap;export now carries the positive budget-derived
cap in both variant and case,verified by strict loading. This is a fixed generator
bug,not a reason to run another numerical experiment.

## Reader integration completed (STREAM-131)

[97172 passed](../streaming-transpose-readers/report.md#verified-result97172) all24
CPU/GPU coefficient cases,native cached-view checks,exact I/O/options/reserves and
the race check. The same generator now offers **serial,4,16** readers per backend
by default. This is an explicit projection-generator policy;library/CLI encoder
defaults remain serial. `--transpose-readers 0`, `4` or `16` pins a choice;
`--transpose-readers auto` offers all three to the existing shared selector.

The cost cases use97113's field/storage-state-matched read ratio,with an explicit
`--reader-gain-transfer` (default0.5). Only tile reads inherit that fractional gain.
Write/layout costs stay unchanged,and rectangular prefix shuffle uses the original
serial rate because its production reader policy is still serial. At transfer0,
all three cases have identical predicted latency;serial stays the first offered
alternative. Serial cost exactly reproduces the earlier generator.

Planner admission counts the additional232/544 KiB reader reserve for compact2048
edges,already included in EncodingHostBytes. RAM,disk,backend and model identity
are checked through existing public APIs. The selector can retain serial if larger
counts do not fit. No new cache curves,resource increases or numerical jobs.

Example with both backends:

```sh
python3 -B experiments/streaming-local-config/build.py --s 18 --ram-gib 32 \
  --disk-gib 384 --backend both --cuda-path /trusted/libliftrs-cuda.so \
  --transpose-readers auto --reader-gain-transfer 0.5 \
  --output /tmp/my-local-reader-config
```

The generator consumes only existing verified evidence. A single focused metadata
replay verifies strict config loading,all three option/cost bindings,current RAM/
disk admission,CPU-only and GPU-offered selection,and exact selected-client replay.
Different warm/advised or gain-transfer assumptions have different environment keys;
never rank optimistic assumptions against one another as implementation choices.

The 32-GiB reference below has **no extra application cache**. More RAM is accepted
but does not invent an unmeasured local cache benefit. Times include the prior
hypothetical100-MiB/s input/output service,not a measured internet/storage provider.

| Field / local scenario | Offered reader counts | Predicted selected count | CPU complete cost | GPU-assisted complete cost |
|---|---|---|---|---|
|s17 / warm |0,4,16 |4 |14.08 hours |5.69 hours |
|s17 / advised-read rate |0,4,16 |16 |15.66 hours |7.27 hours |
|s18 / warm |0,4,16 |4 |59.57 hours |24.20 hours |
|s18 / advised-read rate |0,4,16 |16 |65.77 hours |30.40 hours |

These are **conditional phase replacements**,not measured full encoding,confidence
bounds or universally fastest RAM policies. Nontranspose full-anchor costs remain
historical NFS timings;large-row shuffle/prefix/locality transfer stays a proxy.
This historical no-cache export left local caches unpriced;STREAM-133 below adds
an explicit hypothesis. Other worker counts and consumer hardware remain unpriced. Existing measured s17 outputs and
main NFS forecast table are not replaced with these predictions.

Historical readiness/configs retains the serial-only STREAM-130 sample. Updated
paired configurations,manifest and selection evidence are under
[readiness/readers](readiness/readers/). No additional scheduler job was submitted.


Updated selection evidence: source`fb98bc6b`,[commands/checks](readiness/readers/checks.json),
[paired options/model configs](readiness/readers/configs/),
[actual selected plans](readiness/readers/selection.json). Focused public metadata
replay passes0.045 seconds;CPU-only and GPU-offered advised-rate cases select16
readers with544 KiB dedicated reserve included in complete host admission.
The sample plugin path is planning-only and not loaded. This closes the bundled
configuration delivery without additional numerical jobs.


## RAM selection (STREAM-133)

[Model implementation](../../encoding/liftrs-shared/streaming_range_cache_cost.go),
[range-model composition](../../encoding/liftrs-shared/streaming_range_model.go),
[focused cost checks](../../encoding/liftrs-shared/streaming_range_cache_cost_test.go),
[runnable metadata check](check.sh),[saved evidence](readiness/ram/).
The wider goal continues beyond entry-point delivery. This change uses the already
validated serialized pipeline cache;it changes pricing/configuration,not numerical
kernels,cache implementation,canonical output or transport behavior.

Each no-cache reader case can carry `SerializedCache`,an explicit cost hypothesis.
The generator offers that base and a serialized pipeline variant. The existing
memory planner proposes quarter/half/maximum fitting extents and retains no-cache;
RAM admission includes the same numerical/source buffers,transport and headroom.
Exact measured runtime cases take priority over derived cache prices. Unsupported
native/borrowed/separate-prefix caches or changed schedules remain uncalibrated.
Model compilation copies optional costs so caller edits cannot change selection.

Let C be cached values, N full-domain values and L=next-power-of-two(2K-1).
The left prefix covers min(C,L) values and the right covers min(max(C-L,0),L).
Three prefix transforms read the left twice and the right once;two full transforms
read C values. Each transform transposes twice. Thus cached tile reads are
`4*left + 2*right + 4*C`;odd-log2(L) rectangular prefix shuffle adds
`4*left + 2*right` reads. Byte representation is five bytes/value at s17/18.
Only these reads receive a fractional file-minus-cache saving. Negative savings
are retained. Allocation/zeroing and one final flush of retained bytes are always
charged;the write-before-read invariant needs no initial file preload. Other
arithmetic,write and source-read benefits receive zero credit. No NFS cache curve
is transferred. This limited model intentionally cannot explain every possible
benefit of more RAM or the32-worker resident endpoint.

Default rate assumptions use field/state-matched97103 and97113/97172 reader costs,
with0.5 gain transfer. Warm serialized read is only a proxy for cached copy/lock/
conversion and allocation;warm write+fsync is only a final-flush proxy. Those rates
are **not cache-kernel measurements or runtime bounds**. Override using
`--cache-gain-transfer`, `--cache-prepare-mib-per-second` and
`--cache-flush-mib-per-second`. `--cache-policy off` retains prior no-cache behavior;
`auto` offers both. Library numerical defaults are unchanged. Cache assumptions
are bound into environment identity;optimistic scenarios never win as alternative
algorithms within a pessimistic scenario.

Predicted admitted choices at16/24/32/48/64/96/128 GiB are in the
[maintained RAM tables](../../docs/encoding-budget-forecasts.md#local-ram-selection-with-explicit-cache-costs).
Advised-read scenarios select cache and16 readers;warm scenarios select no-cache
and4 readers. Private work/output extents remain80 GiB at s17/384 GiB at s18.
Cache consumes extra host RAM and adds preparation/flush latency;it is retained
only when the explicit hypothesis predicts a faster fitting plan.

### Focused verification and reproduction

```sh
experiments/streaming-local-config/check.sh /tmp/local-ram-check
```

This performs ordinary Go metadata selection only (no domain data allocations,
GPU plugin loads,Slurm allocations or numerical encoding). Four paired config
scenarios,s17/s18 with warm/advised rates,cover56 CPU-only/GPU-offered selections
at seven RAM points. Strict decode,option/cost binding,cache-model immutability,
unknown-schedule refusal,RAM/disk admission and selected-client replay pass.
Each Go group takes0.316–0.354 seconds on HPC;these times are **test duration,not
encoding latency**. The unchanged native tiny CPU output/publication check also
passes in0.016 seconds with `gcc/14.2.0` and `-tags liftrs_cpp` (command in checks).
No new numerical GPU run: existing97172 and full s17 CPU/GPU output evidence are
applicable because this change touches only pricing/config generation.

[checks.json](readiness/ram/checks.json) records commands,base revision and source
seals. Each generated manifest records exact source hashes. The base revision is
27c27956;the sealed source includes this work item,not just that parent commit.
Saved selections are estimates with the above assumptions,not a full local encoding
or arbitrary-client calibration. No source data,profiles or preprocessing caches
were deleted or replaced. README and main scaling/RAM references are updated.

## Worker-aware selection (STREAM-137)

[Worker-cost composition](worker_cost.py),[verified response97677](../streaming-worker-scaling/report.md#verified-result97677),
[response publication](../streaming-worker-scaling/publish.py),
[public selection/compute-cap checks](../../encoding/liftrs-shared/streaming_local_config_test.go),
[saved configurations,choices and checks](readiness/workers/).
No numerical kernel,library API or runtime default changes. Current experiment
configuration can offer CPU4/8/16 workers;GPU retains4 host workers because its
callback clocks stayed flat. Do not select more GPU host workers from noisy
transpose changes in complete coefficient timers.

```sh
python3 -B experiments/streaming-local-config/build.py --s 18 --ram-gib 32 \
  --disk-gib 384 --backend both --cuda-path /trusted/plugin.so \
  --cpu-workers 16 --worker-policy auto --worker-gain-transfer 0.5 \
  --output /tmp/my-worker-configs
```

`--cpu-workers` is the maximum admitted native CPU count (4/8/16;default4).
`auto` offers all known counts up to it,retaining smaller fitting alternatives;
`--worker-policy fixed` offers only that CPU count. GPU stays4. Each worker policy
gets a separate trusted config so the existing per-config variant limit is kept.
Historical four-worker filenames stay;suffixes `-w8`/`-w16` identify added files.
Manifest entries give the worker count and exact phase budget/response/delta ledger.
These are implementation alternatives within one hardware/storage/transfer scenario;
changing an optimistic assumption changes environment identity,not an algorithm.

Use `RunStreamingEncoding` with `Compute.MaxCPUWorkers` set to the caller's actual
native-worker allowance and CUDA availability/budget. Preview and execution use
the same constraint;with4/8/16 allowed,CPU-only checks select4/8/16 respectively.
GPU-available selects4 host workers in these scenarios. Direct callers of
`SelectStreamingRangeClient` must offer only their admitted compute configs.
Unknown counts/CPUs remain unpriced;these are not automatic hardware calibration.

### Cost composition and memory trade-off

Four-worker prices are unchanged. Extra workers affect only:

- Row/column **native callback floors** already reserved in97080:existing native
 share times `(phase eligible seconds - arithmetic savings seconds)`. Apply the
 field-matched actual-width CPU callback ratios,not the whole row/column phase.
- Taylor's remaining phase budget **after** the existing union/native-codec gains.
 Apply97677's separate Taylor phase ratio,which sums both zero/partial observations.
 This is an inclusive Taylor-phase response,not an isolated native-kernel ratio.

`--worker-gain-transfer` applies a caller-visible fraction of each response
(default0.5;zero retains four-worker prices). Negative responses remain penalties.
No worker gains go to transpose,layout,setup,output or transport;their baseline
costs remain. Budget/native-share,cache/fusion/prefix geometry and fixed16-core
allocation to target-client transfer are still hypotheses. Taylor uses2-MiB
coefficient tiles versus the client's64-MiB schedule. Existing scalar/native
layout costs are not re-scaled. Full-size worker-dependent setup/OS effects remain
unmeasured. Published complete coefficient ratios are never copied wholesale.

All scratch and cache admission stays in the Go planner. CPU4→8→16 vector scratch
is8/16/32 MiB at s17 and16/32/64 MiB at s18. Thus4→16 consumes an extra24/48 MiB;
at fixed total RAM,this can reduce the serialized cache by that amount. Native
thread/runtime headroom is additional. More CPU capacity is explicitly required;
wall-time ranking does not minimize allocated core-hours. Private work/output
remains80/384 GiB and final representation stays tight. Slower or larger choices
remain configurable;no library default is promoted.

### Focused checks and conditional costs

```sh
experiments/streaming-local-config/check.sh /tmp/local-worker-check 16
```

The second argument is the admitted CPU maximum;omitting it retains4. Ordinary
Go metadata checks perform56 RAM selections and24 explicit4/8/16 compute-cap
previews across s17/s18 and warm/advised read states. No payload,backend,GPU context
or workspace is opened. Both CPU-only/GPU-available admission/replay pass. Eight
four-worker32-GiB price controls exactly match retained STREAM-133 selections.
Two Python checks cover source/policy binding,zero-transfer controls,unsupported
counts,unchanged reader/transport costs and finite inputs. Saved metadata groups
pass0.857–0.876 seconds;these are test durations,not encoding times.
Existing97677 supplies the paired CPU/GPU numerical correctness and resource data;
no additional complete encoding or numerical benchmark was needed.

[Maintained worker/RAM tables](../../docs/encoding-budget-forecasts.md#worker-aware-local-projections)
show the conditional estimates. At32 GiB,s18 CPU4/8/16 warm predicts59.57/52.30/49.44
hours;advised-read predicts65.51/58.23/55.38 hours. GPU remains24.20/30.14 hours
for those respective scenarios. These include the prior hypothetical100-MiB/s
transport and inherited nontranspose anchors,not measured full client results.
Full s18 encoding and commodity hardware costs remain unmeasured.


## Portable profile normalization (STREAM-138)

[Design,collector,validation and laptop task](../streaming-hardware-calibration/report.md).
Supply complete matching source-HPC/target profiles to create a separate scenario:

```sh
python3 -B experiments/streaming-local-config/build.py --s 18 --ram-gib 24 \
  --cpu-workers 8 --backend cpu --storage-state warm \
  --reference-profile experiments/streaming-hardware-calibration/runs/calibration-01/profile.json \
  --hardware-profile /path/to/client-profile.json --output /fresh/configs
```

This path supports RAM4..1024 GiB,CPU1..16 and within-profile worker interpolation;
ordinary generation keeps its earlier ranges. CPU auto offers measured points,
common powers of two and admitted maximum within coverage. For fewer than four
workers,auto readers stay serial;explicit reader overrides remain available.
Optional GPU requires its own points/plugin and admitted host-worker count.
Profiles set the target portable/clmul arithmetic and cap owned-device admission;
missing coverage errors rather than guessing. New source CPU profiles must be
clmul because existing anchors use clmul. Matching digest/shape/version checks
prevent mixing incompatible probes. The profile hashes and a component ledger
are retained in `manifest.json`;network prices remain explicit caller inputs.
`--hardware-gain-transfer` is0.5 by default;0/1 expose sensitivity,not runtime
bounds. Assumed residual/Taylor service weights are documented in the linked
report. This covers the offered streaming family,not every resident alternative.

Four focused Python checks cover inverse-worker interpolation/extrapolation
rejection,source identity on both backends,independent GPU effects,unchanged
transport,RAM overrides,and incomplete/mismatched profiles. Existing two generator
checks still pass. No numerical encoding change or default promotion occurs.


The[97901 reference and replay](../streaming-hardware-calibration/report.md#verified-result97901)
now pass actual CPU/GPU collector checks. The HPC profile is tracked with its source
revision and SHA256;the laptop task can use it after pulling Git. The paired s18
RAM/backend replay produced14 selections and six compute-cap previews with ordinary
CUDA-free Go tests. No new full encoding was performed. The warm32-GiB profile
scenario projects46.24 hours CPU16 and24.20 hours GPU4;the earlier STREAM-137
49.44-hour CPU16 scenario remains a distinct response model,not a before/after
measurement. Unpriced variants still appear in the selector's coverage count.


## Maintained implementation extraction (STREAM-142)

Configuration/worker/hardware model code now lives in
[`tools/encoding_config`](../../tools/encoding_config/README.md).
The old script paths forward to those modules;historical source hashes still
refer to original Git revisions. The maintained tool uses a sealed byte-identical
input bundle and no experiment runtime imports/reads. Exact32-case numeric controls,
profile rebases,isolated export and Go config/selection replay pass. Algorithms,
options,cost assumptions and measured results were not changed. See the
[implementation map](../../docs/implementation.md);the Python tool is optional
when applications supply trusted configs or their own Go estimator.
