# Complete streaming cost forecasts across host RAM

STREAM-101,December17,2026. **Prepared offline study; predictions pending.**
[Runner](run.py), [projection assumptions](model.py), [arithmetic checks](test_model.py),
[shared planner/configuration replay](../../encoding/liftrs-shared/streaming_complete_forecast_test.go),
[active plan](../../docs/streaming-optimization.md#complete-client-models-and-modest-ram-budgets-stream-100).
This study executes planning and model arithmetic only,no numerical encoding,
GPU allocation,network transfer or scheduler inspection. Literal revision,commands,
input JSON seals and header-only artifact source are recorded with results.

## Evidence and comparisons

Four-worker complete anchors:CPU94713(s15),CPU94945(s17),GPU94839(s16 native/packed),
GPU94946(s17 compact/coalesced),GPU94900(s17 native/packed). All retain independent
verification/audit reports;use measured encoding coefficient/output clocks,not
nested callback sums. CPU s16 has no matching complete measurement;its reference
is projected from CPU s15. GPU compact s16 backcasts compact s17,including explicit
wide/narrow coefficient factor. GPU native s16/s17 and compact CPU/GPU s17 are
measured zero-cache-path anchors. s18 is entirely projected from s17.

Coupled coefficient responses come from verified95592 and95609 s10 profiles,
not independent FFT clocks. Serialized curve uses zero/one-third/full coverage
from95592. Native curve joins95592 zero-cache to95609 native coverage points;
this cross-job join is explicitly a hypothesis. Setup/output are outside these
coefficient clocks. Fraction of elements cached,not absolute cache bytes,transfers
to the target native/serialized extent. Recorded partial regressions stay in the
curve;no forced monotonic speedup. Dimensions,field width,GPU block scheduling,
implementation and storage state differ from target anchors. These ratios are
not measured large-RAM speedups or confidence bounds.

Reference coefficient/output scaling is4^(target_s-source_s)*target_s/source_s;
coefficient cost additionally changes by2 across the s16/s17 slot-width boundary.
This is a crude N-log-N/width hypothesis,not a fitted field-arithmetic law.
Backend setup/input admission are held at their measured reference. Reusable
preprocessing and full local-code checksum/publication are excluded;fresh range
fetch/verification,upload and commit are modeled separately. The coefficient
reference retains unseparated warm source-read service,so additive transport can
slightly overcount that old local service;it is not a disjoint measured clock
partition. Fields/packing,locality and OS cache remain uncertainty sources.

## Exact resource plans versus predicted latency

Plan s16–s18 ×CPU compact/GPU compact/GPU native ×16/24/32/48/64 GiB. Headroom
scenarios10/20/30% with2-GiB minimum;transport buffer reserve256 MiB. Both source
readers use4-MiB verified chunks;shared rangeShape accounts for cache/digest RAM.
The Go test constructs metadata-only reader ledgers,no hashes/domain buffers.
These stubs never reach an encoder. s18 reads only its canonical header and file
extent from the verified85695 artifact;whole-file integrity is not rescanned.

Use the existing complete resource planner and bounded candidate family/ranker,
not a duplicate allocation formula. Hold measured tile/fusion/vector/output
settings fixed for cost coverage;changed schedules remain unknown. Compact
families compare no explicit cache,persistent serialized and persistent native
cache. Native-file GPU family retains its zero-cache reference because no matching
coupled memory response is calibrated. CPU native-file costs remain unknown and
are not filled from GPU timings. RAM and VRAM are separate;fixed four workers,
one H200 for GPU,512-MiB owned cap/context extra. Host budgets are planning
allowances,not proof that old warm HPC storage performance fits little physical
RAM or a laptop. Private work/output extents come from the selected exact plan.

Complete scenario =setup + coefficient reference*projected response + output
reference +cold planned verified-source traffic and output service. Assumed100
MiB/s input/output service,5-ms synchronous fetch overhead,50-ms commit,no overlap.
These network parameters are hypothetical and configurable in code,not bandwidth
measurements. Retain no-response and half-response scenarios as sensitivity to
cache extrapolation. They are alternative assumptions,not statistical intervals
or conservative bounds for a colder/slower client. Complete timing excludes
source construction/manifest generation and queue/profile shutdown.

Historical GPU s16→s17 and CPU s15→s17 reference predictions are checked against
saved complete encodings,with schedule/revision/field differences labeled. Do not
count an exact anchor matching itself as independent validation. No target RAM
speedup is validated merely because projection math or admission succeeds.

## Selection policy and reproduction

```sh
python3 -B -m unittest discover -s experiments/streaming-complete-forecast -p test_model.py
python3 -B experiments/streaming-complete-forecast/run.py forecast-01 --allow-projection-configs
```

`--allow-projection-configs` explicitly exports hypothesis-based client JSON for
primary20% headroom scenarios;it never runs them. Ordinary API/CLI defaults remain
unchanged. Exported models name their environment `projected-HPC-four-workers-warmNFS`
and state all assumptions/provenance/uncertainty. The shared public client loads
and reranks each exported model to verify identical admission and estimated winner.
Do not treat these as measured calibration or automatically deploy a nominal
winner when uncertain alternatives overlap;retain the known fitting path.

HPC development CPU,two Go workers,CUDA-free Go1.27.3. Evidence checks have20-s
cutoffs;Go suite20-s test/25-s command cutoffs. Metadata-only study expected under
30 seconds with warm compiler cache;no expensive discovery/encoding is started.
Original95592/95609 source/library/payload/profile seals reverified. Input/output
JSONs,models,summary and check logs retained under runs/forecast-01/. All existing
profiles/preprocessing remain intact;arithmetic replay needs no new numerical CPU
profile (documented exception). No resource budget or runtime/default changes.

Next:identify material changes in admission/winner across24–64 GiB. If only a
cross-field/coupled-response assumption determines the winner,prepare a bounded
paired CPU/GPU component measurement for that assumption. Do not launch full
encoding at every RAM point. Keep unranked schedules,uncalibrated CPU native-file
costs,source cache state and consumer hardware limitations visible.


## Static s18 schedule discovery

Initial forecast-01 failed metadata admission before any numerical work:the s17
prefix/full fused levels7/6 require blocks larger than64-MiB tiles at s18.
[Original preflight](runs/forecast-01/results.json), [log](runs/forecast-01/tests.log).
Preserve the partial export as incomplete evidence. The revised forecaster asks
the shared validator to reduce fused levels while retaining64-MiB tiles;s18 needs
6/5. This target tuning is explicitly projected,not an unchanged measured recipe.
CPU/GPU metadata regressions prove fit and stable adjustment,and reject unrelated
bad options. No production encoder/default or physical allocation changes.
Use fresh forecast-02 for the complete grid;initial Python scalar syntax and
omitted-zero-field summary accesses were also corrected in bounded local checks.
