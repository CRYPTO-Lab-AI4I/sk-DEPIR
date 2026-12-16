# STREAM-097 — completed

UTC: 2026-12-16T16:56:19.209691+00:00

95805 verified:1428 frozen source hashes,library/payload/anchor/profile seals,
local CPU/GPU fresh/recovery,race checks,and four actual RAM-selected outputs
against independent scalar reference. Controller99.986 s,no resource violation.
[Verified timing/resource table](../experiments/streaming-range-policy/report.md#verified-result95805).
Old95799 failure retained. No other jobs inspected.

Added [range component model](../encoding/liftrs-shared/streaming_range_model.go):
exact header/options/chunks and explicit environment,nontransport residual plus
serial code/input fetch/verification,upload Write and commit. Invalid/overflowing
costs/ledgers/traffic rejected;zero required throughput and unknown configurations
stay uncalibrated. No local checksum/fsync model imported. Numerical encoding and
CPU/GPU defaults unchanged;generic upload decision preserved.

Added [constant-space input planner](../encoding/liftrs-shared/streaming_range_traffic.go):
current sequential P/spectrum/packed-input passes,padding and whole-chunk/cache
boundary rounding. Cold-cache forecast excludes construction and may overcount
warm first chunk. Retries/failures/concurrent source use excluded. Header-only
s16–s20 arithmetic allocates no domain data and is not an encoding feasibility run.
Initial large-header unit parameters were too small for existing vector/output
metadata;corrected planning-only tiles/buckets/cap to admit the shape. No physical
4-GiB allocation or experiment resource increase.

Changed public model/traffic/replay/tests under encoding/liftrs-shared;added
experiments/streaming-range-model runner/report/results/profiles/seals;archived
95805 raw/log/profile/analysis;updated README.md,library README,docs/encoding-status,
streaming-optimization,streaming-transport and board. README checked/updated for
verified selected execution and component-model usage. [Public API and units](../docs/streaming-transport.md#explicit-component-forecasts).

[Offline replays](../experiments/streaming-range-model/report.md#offline-result)
source46e2f165 then c90b4a1b;original first replay retained after analytical-demand
methodology changed. Eight hypothetical CPU/GPU low/high scenarios pass and retain
known modes.535 tiny source calls add2.675 s under assumed5-ms/call;not measured
network or full-size runtime. Six updated model/traffic/replay tests0.055 s,
focused library/CLI0.084/0.013 s,and three launcher regressions passed. CPU and CUDA
plans both covered without native/CUDA dependency;actual backends validated95805.
New code affects forecasts only,so no additional encoding job is required.
Profiles/binary retained;source/evidence separate commits;gofmt/diff checks passed.

The range API now selects and executes the best admitted calibrated configuration
from RAM/transport/headroom/disk and explicit compute/layout variants. It does not
provide a universal hardware calibration or claim global optimality. Continue
importing existing numerical profiles/endpoints as appropriately limited cases
and expose configuration through caller integration. Numerical forecasts for
uncalibrated RAM points,consumer network service,cold/warm state and generic-upload
durability remain explicit gaps. Full-size results/ETAs/defaults unchanged. No
new jobs submitted,resource increase,storage-specific upload or full end-to-end
benchmark. All useful prior caches/profiles preserved.
