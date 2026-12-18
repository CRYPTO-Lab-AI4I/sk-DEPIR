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
internal work files. Current exported policies use explicit clmul/union/native-codec/
native-layout64-MiB options from the retained forecast,with **serial transpose reads
and no extra application cache**. More supplied RAM does not manufacture a cache
speedup. These configurations provide exact admission and a qualified comparison
among the offered backends,not proof that no better local RAM policy exists.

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

Job97172 was already submitted for production transpose readers and race validation.
Its results have **not** been inspected under this work item. After its completion
notice,verify once and fold useful choices into this same generator/selection flow,
with added admission and uncertainty. Do not add a separate end-to-end job for each
RAM/reader choice. Until then,this tool does not price or enable concurrent readers.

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
s17 endpoints and pending97172,not an exhaustive new benchmark matrix.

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
