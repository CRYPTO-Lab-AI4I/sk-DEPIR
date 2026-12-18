# STREAM-119 handoff:97030 passed; actual-vector phase job97032 submitted

Timestamp: 2026-12-18T09:41:00.166103+00:00
Agent: Codex
Status: Handoff

[97030 passed](../experiments/streaming-config-selection/report.md#verified-result97030):
1548 source inputs,plugin/test/profile seals,four workfiles and98 forecast-input
hashes pass. All nine commands exit0,no guards. Both tiny selected CPU/GPU outputs
match independent canonical bytes/one commit/exact preview and execution plans.
All30 retained forecast selections pass current resource admission and preserve
faster known fitting choices. Controller94.672 seconds,numerical RSS149.762 MiB,
maximum compilation RSS663.008 MiB;GPU owned75752 bytes(context extra),CPU zero.
No large-size speedup inferred from tiny clocks. Results/profiles/logs tracked.

Updated actual visible RAM table and main s18 scaling row to retained choices:
s17 CPU retains32-GiB recipe at48 GiB;s18 CPU retains16-GiB recipe at24/32 GiB.
Conditional s18 CPU69.14–72.59 hours/GPU23.56–26.62 hours across16–64 GiB,unchanged
private disk/device and explicit transfer/transport assumptions. Raw97028 rows and
all Go controls retained. No defaults/full-size measurements changed. README and
current plan updated;corrected transport docs: range/config selection is an
application API,not existing CLI transport wiring. Generic upload remains unchanged.

Next decision-changing CPU uncertainty: original s17 Rows+Columns43517.452 seconds,
58.6% of encoding;model assumes50% native share. Added a test-only private-file
wrapper around existing reader/codec,rank vector layout/scratch,backend callback
and writer. Shared geometry/oracle metadata avoids duplicate FFT coordinate logic;
legacy callback-only invocation retains its behavior. New phases separate fixture
setup,read/decode,layout+kernel,callback,layout-only,encode/write,fsync and independent
Go persisted readback. Callback counts prove native codec execution. No production
kernel,API/arithmetic/default changed. Both policies use one ordinary0/4/0 build.

[Probe/report](../experiments/streaming-vector-phase/report.md),
[runner](../experiments/streaming-vector-phase/run.py),
[file wrapper/CPU check](../encoding/liftrs-shared/streaming_vector_phase_test.go),
[shared geometry/oracles](../encoding/liftrs-shared/streaming_vector_geometry_test.go),
[local checks](../experiments/streaming-vector-phase/local-preflight.json).
CPU actual-width rows/columns,portable/Go and clmul/native,full forward/direct and
inverse equality,native call proofs/Go readback pass1.504 s. Ordinary no-CUDA
metadata/codec tests0.011 s. Two controller/schema/traffic/storage tests and wrapper/
diff checks pass. Local CPU code compiled CUDA bindings without device initialization.
GPU comparison awaits allocation. README/design/status links and scope documented.

Submitted [97032](../experiments/streaming-vector-phase/submission.json) at
2e56b17f06b600191ac151b97454e8ff48fc5707,1553 frozen inputs.32 cases/128 phases:
s17/s18 actual131072/262144 vector lengths,8/64-MiB batches,first/end origins,
rows/columns,CPU/GPU and both directions,paired policy hashes/Go Horner/inverse.
Uncached private-region path,warm HPC filesystem;not consumer/cold-I/O or arbitrary
private-cache coverage. Callback GPU clocks include transfers/device waits.

Unchanged4 CPUs/one H200/16 GiB requested RAM,12 GiB RSS guard,8 GiB Go soft cap,
512 MiB owned device(context extra),2 GiB new retained/4 GiB scratch,1200-second
controller/1800-second scheduler,no requeue. Numerical600 seconds within existing
worker/controller envelope. Largest validation arrays192 MiB+168 MiB file staging,
backend/runtime additional. Projected retained payload1504 MiB plus binaries/
profiles/source leaves over400 MiB headroom. New file names/fresh namespace protect
old caches;large forward states keep seeds/full hashes,small references retained.
Expected3–7 minutes after allocation,not a bound. Ignored notifier registered;
no scheduler/log monitoring after submission.

Next after notice: verify receipt,source/plugin/payload/profile/hardware/guards,
all32 cases/128 paired phases,readback/native counters and clock boundaries.
Assess actual CPU callback fraction and surrounding costs at each shape before
changing native-share/cache-transfer assumptions or proposing another optimization.
Do not apply full component ratio to full encoding or infer GPU arithmetic gains.
