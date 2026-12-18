# True-width vector phase costs

STREAM-119, December18,2026 UTC. **Verified97032; all CPU/GPU phase/reference/resource checks passed.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller checks](test_controller.py),
[shared geometry/oracles](../../encoding/liftrs-shared/streaming_vector_geometry_test.go),
[file-phase wrapper and CPU check](../../encoding/liftrs-shared/streaming_vector_phase_test.go).
Revision, commands, hardware, immutable source/plugin/payload/profile seals and
resource observations are saved with results. This is a measurement of existing
production functions; no production arithmetic, API/default or kernel changes.

## Why this measurement

The original independently verified s17 CPU run94945/audit95009 spends
24,197.991 seconds in Rows and19,319.461 seconds in Columns:12 h5 min17 s,58.6%
of encoding time. [Original phase record](../streaming-s17-candidate/runs/cpu-01/candidate-cpu-fresh.json).
Existing [actual-vector callbacks96891](../streaming-runtime-arithmetic/report.md#verified-result96891)
improve46–49% with explicit clmul, but exclude private-file reads/packing/writes.
The complete model therefore assumes50% native share of row/column phase time.
That remains a decision-changing CPU uncertainty, not a measured fraction.

[97030](../streaming-config-selection/report.md#verified-result97030) now validates
retention of faster fitting configurations across RAM budgets. Current prices,
including explicit codecs, remain conditional. Rather than another full encoding,
measure the missing surrounding work at true vector lengths. This can check the
phase-share assumption and identify whether CPU packing, arithmetic or private I/O
merits the next optimization. No arbitrary-hardware or complete-run gain follows
from a callback ratio alone.

## Workload, correctness and clocks

One ordinary native/CUDA build executes both immutable policies: portable CPU
arithmetic plus Go private-field codec, and selected clmul plus native codec.
Both use explicit ordinary flags:shortcuts0,product bits4,compile-time clmul0;
per-owner portable/clmul dispatch remains runtime. No duplicate compile-time variants
or new kernel proof suite. Existing96891/96928
arithmetic/codec correctness is retained; new local CPU wrapper checks precede
numerical work in the allocation.

Reuse the established geometry/oracle fixture: s17/s18, vector lengths131072/
262144,8/64 MiB arithmetic-word batches,rows and columns,first/end affine origins,
forward and inverse.32 cases/128 backend-direction phases cover CPU and GPU.
Ordered random seeds,field polynomials and source are reproducible from the frozen
fixture; input/full-forward/inverse hashes and independent Go Horner spots remain.
Both policies and CPU/GPU outputs must match. No whole-domain arrays or full FFT.

For each call prepare a bounded row-major five-byte private workfile outside the
phase clocks. Then use the production fileRegion reader/decoder,
rankVectorRowsLayoutScratch packing/callback/unpacking,and writer/encoder. The
owner comes from the same shared backend factory and explicit policy. Callback
counters prove one native decode/encode in the selected mode and Go fallback in
the baseline. GPU still uses the host codec; GPU arithmetic is unchanged.

Save separate read+decode,layout+kernel,callback,layout-only,encode+write clocks.
Phase =read+decode +layout+kernel +encode+write. CPU callback includes native
validation/cgo; GPU callback includes transfers/device waits,not just kernel time.
Use wall-phase ratios;CPU samples across threads are diagnostics and are not added
to wall phases.
Fsync is measured separately: real Rows/Columns do not fsync after every tile.
Also retain phase+flush,fixture file/allocation setup,and independent Go readback
clocks. Allocation,fixture serialization,hashing/oracles and conversion back to
the oracle's interleaved layout stay outside phase clocks; profiling/controller
costs include them. Check the actual persisted output using Go decoding and full
readback equality. One physical5-byte read and write per word are phase traffic;
fixture setup/readback traffic is additional and excluded from those counters.

These are uncached private-region code paths with **warm HPC filesystem/page
cache**,fixed execution order and profiled clocks. No cold SSD,network,consumer
or physically constrained client RAM result is claimed. Private application-cache
interaction remains a separate assumption; native work fraction here does not
establish that fraction for every cache coverage/whole-database phase. Preserve
all observations,including regressions; do not silently replace complete prices.

The original callback-only test keeps its empty-policy behavior,inputs,callbacks
and timing boundary. Geometry plan construction is shared to avoid duplicate
coordinate/backend logic. Only the new explicit phase test adds I/O and stages.
Existing source/profiles/preprocessing and callback evidence are retained.

## Resources, persistence and reproduction

Same admitted HPC envelope: four CPU cores,one H200,16 GiB requested RAM,12 GiB
process RSS guard,8 GiB Go soft cap,512 MiB owned device cap(context extra),
2 GiB new retained/4 GiB scratch,1200-second controller/1800-second scheduler,
no requeue. Numerical deadline600 seconds; controller preserves completed cases
before later work. Expect3–7 minutes after allocation,not a bound;96891 used
105.651 seconds for both callback fixtures plus repeated builds. New single-build
suite adds bounded file/layout/flush/readback work and keeps generous deadline
headroom. No resource increase or full-size arrays.

At the largest batch,oracle/input/output arrays total192 MiB,plus168 MiB of
file/vector staging;backend metadata/Go runtime are additional. These are fixture
resources,not a proposed larger client buffer or memory-saving mode. GPU payload
geometry remains the verified198.138-MiB maximum in96891;measurement must check
the512-MiB cap,with context separate. New CPU file staging adds no GPU allocation.

Projected retained data is1504 MiB:64 last-inverse private files plus eight small
input/forward references across two policies,plus binary/plugin/source/profiles
and metadata. This is within2 GiB with over400 MiB headroom. Large forward states
retain deterministic seeds/full hashes instead of extra copies; same fresh
workfile is reused for forward/inverse. Never truncate prior experiment files.
Go build/source scratch stays under4 GiB. Keep previous caches intact.

Future expected results `runs/phases-01/`;cache
`.cache/liftrs/streaming-vector-phase/phases-01/`. Timestamped policy/shape/backend/
direction phase start/completion events report elements,and counted32-case
progress flushes after every verified case. Native logs stay bounded;30-second
controller resource observations are not forward progress. Save CPU profiles,
setup,fsync and partial evidence. Submit then yield; no scheduler/log monitoring.

```sh
python3 -B -m unittest discover -s experiments/streaming-vector-phase -p test_controller.py
python3 -B experiments/streaming-vector-phase/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-vector-phase/slurm-%j.log experiments/streaming-vector-phase/run.sbatch phases-01 --revision <full-commit>
python3 -B experiments/streaming-vector-phase/analyze.py
```

## Local preflight

CPU wrapper checks at s17 actual vector length passed both policies,rows/columns,
independent direct-callback equality,actual native codec execution,Go readback
and inverse identity in1.504 seconds. No GPU initialization was needed; CUDA-tagged
bindings compiled. Two controller regressions verify clock boundaries/physical
traffic/case schema and1504-MiB retention headroom. GPU and full32-case clocks
await the admitted allocation. These checks do not establish full-size speedup.

## Submission97032

[Receipt](submission.json), [preflight](submission-preflight.json), expected
[results](runs/phases-01/) and [Slurm log](slurm-97032.log).
Source2e56b17f06b600191ac151b97454e8ff48fc5707 freezes1553 inputs.
Source/tool/namespace/free-space and scheduler admission checks passed. CPU preflight
and controller/schema/physical-traffic/storage proofs pass; actual GPU and full
phase timing/source/profile evidence remain pending. One H200/four CPU cores/
16 GiB requested RAM and all bounds above are unchanged. No post-submission job
monitoring;ignored local completion notifier registered. No table gain is assigned
before inspecting saved evidence after completion notice.

## Verified result97032

[Analysis](runs/phases-01/analysis.json), [raw cases](runs/phases-01/cases.json),
[controller](runs/phases-01/results.json), [hardware](runs/phases-01/cpu-hardware.log).
All1553 source inputs,72 retained payloads,plugin/profile seals and all32 cases/
128 phases pass. Independent Go Horner,full CPU/GPU/policy hashes,inverse identity,
persisted Go readback,native codec-call and physical-traffic proofs pass. All nine
commands exit0,no guards. Exactly1504 MiB payloads retained; no old caches removed.

Controller241.774 seconds,numerical144.503 seconds. Sampled numerical RSS962.035 MiB
includes fixtures/references/staging/runtime;maximum owned GPU198.138 MiB,context
extra. HPC four Xeon6710E workers,one H200,16 GiB requested RAM. CPU-only keeps
zero device ownership. Setup/profiles/flush and excluded fixture costs remain saved.

| Field / phase | Baseline CPU callback share | Selected CPU callback share | Complete file/vector phase change |
|---|---|---|---|
|s17 rows |93.30% |88.59% |47.13% lower |
|s17 columns |92.69% |87.68% |44.04% lower |
|s18 rows |93.95% |90.50% |45.87% lower |
|s18 columns |94.45% |88.41% |44.07% lower |

Shares use summed phase wall clocks across both batch sizes/origins/directions;
they are not whole-encoding shares. Native callback gain agrees with earlier96891
measurements. The current model's50% full-workload native-share transfer remains
an explicit lower scenario; these warm uncached-code-path batches now support a
separate component-informed scenario near93%,not a measured full-size fraction.
Keep cache/storage-transfer uncertainty and the old50% control when composing it.
Do not apply44–47% to the complete encoder or add unrelated codec/layout changes.

Selected GPU callbacks account for17–19% of aggregate phase time;host layout is
62–66%. Individual layout shares range21–70%,so the aggregate is not every batch.
Total GPU phase changes2–13% mix codec benefit with layout variation;device callback
clocks are nearly unchanged. No GPU arithmetic speedup is inferred.

Next [existing native-layout comparison](../streaming-vector-layout/report.md)
holds clmul/native codec fixed at these actual vector lengths. Earlier94948/94954
screens had much shorter vectors;this closes a geometry gap,not a repeated full
benchmark. Scalar remains default;both backend outcomes and complete phase costs
must be considered before pricing/adoption. Shared validation/aggregation helpers
retain historical97032 behavior;layout-call proofs are required only by the new
layout study. After it completes,compose qualified CPU native-share and any
supported layout scenarios together,retaining old assumptions/controls.
