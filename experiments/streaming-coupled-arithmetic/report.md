# Coupled coefficient arithmetic and cache interaction

STREAM-110, December 17, 2026. Prepared; allocation result pending.
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller regression](test_controller.py), [local preflight](local_preflight.py),
[shared operator/oracle](../../encoding/liftrs-shared/streaming_coupled_profile_test.go).
Source revision, tool paths, exact commands, resource admission and payload seals
are retained with the submission and worker results.

## Decision and methodology

[96891](../streaming-runtime-arithmetic/report.md#verified-result96891) validates
ordinary-build per-client arithmetic with actual s17/s18 vectors. CPU callbacks
improve46–49%, but those clocks exclude surrounding private I/O/Taylor work.
[Forecast06](../streaming-complete-forecast/report.md#runtime-arithmetic-update-stream-109)
therefore assumes half the complete row/column phase is native work and that
arithmetic/cache savings combine independently. Those assumptions affect CPU
predictions by hours and are worth checking with a small coupled operator.

Reuse the existing synthetic five-transform coefficient fixture unchanged:
real fields17/18, full2^22/prefix2^21 elements, deterministic dense P/message,
sparse degree-one extension G, coalesced Taylor reads, byte temporary fields,
in-place transforms, four workers. Compare zero cache and serialized30% for s17,
zero and serialized16% for s18, both CPU and GPU. Eight cases per runtime mode,
16 total. Both ordinary builds have shortcuts0/product-bits4/clmul0; only the
immutable per-client portable/clmul option changes. The test-only environment
PIR_COUPLED_CPU_ARITHMETIC forwards this existing public option to fixture owners;
empty retains old fixture behavior. Production APIs never read this variable.

Retain setup separately and phase clocks for Taylor, rows, columns, transpose
and pointwise work. Timed complete coefficient clocks include private I/O,
resident flush and final fsync; fixture creation, independent oracle and final
hash/readback are outside. Profiles cover the whole numerical fixture, including
those excluded reference operations. Preserve every sample, not the fastest one.
This is fixed-order profiled warm HPC NFS evidence, not a statistical bound.

Portable resident-matrix FFT plus independent Go multiplication gives the full
large oracle. Tiny direct Go convolution checks that reference on CPU/GPU.
Compare full coefficient hashes and logical I/O/device/cache controls across
policies. Before numerical work prove runtime hardware dispatch, exhaustive/wide
arithmetic, mixed Go owners and tiny complete canonical CPU/GPU output using the
validated96891 preflight. Existing scripts' argumentless/empty-policy behavior is
preserved. Neither layouts nor mathematical/security behavior changes.

The fixture's small dimensions imply shorter vectors than full s17/s18 geometry;
sparse G, warm storage and packing/setup costs also limit extrapolation. Use
96891 for actual-vector callback gain, this study for coupled interaction and
phase sensitivity. Neither alone establishes full-size latency. If interactions
are small, retain a simple explicit combined model; if material, refit only the
supported modes and preserve uncertainty. No full-size RAM-point benchmark is
planned. Taylor remains the major GPU bottleneck to investigate next.

## Resource plan and reproduction

Unchanged HPC admission: one node, one H200, four CPU cores,16 GiB requested RAM,
12 GiB process RSS guard,8 GiB Go soft cap,512 MiB owned device cap (context extra),
2 GiB new retained/4 GiB scratch,450 seconds numerical per mode,1200 seconds
controller/1800 seconds scheduler, no requeue. Cache payload at most6 MiB; shared
reference arrays, backend setup, Go heap and device context are additional and
covered by the same guards. Retained fixture/work data projects below1 GiB plus
binaries/profiles; old caches remain untouched. No GPU/node budget increase.

The comparable compiled-arithmetic predecessor96884 used112.44/102.65 seconds
for numerical modes and417.56 seconds controller. Expect roughly5–10 minutes
after allocation here, not a bound. Reuse shared deadlines/guards, source and
payload seals, incremental case/profile persistence and bounded timestamped
counted phase/native progress. Logging overhead remains in profiled component
times; no per-transfer log stream is introduced. Submit then yield; no polling.

```sh
python3 -B -m unittest discover -s experiments/streaming-coupled-arithmetic -p test_controller.py
python3 -B experiments/streaming-coupled-arithmetic/run.py --check
python3 -B experiments/streaming-coupled-arithmetic/local_preflight.py
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-coupled-arithmetic/slurm-%j.log experiments/streaming-coupled-arithmetic/run.sbatch coupled-01 --revision <full-commit>
python3 -B experiments/streaming-coupled-arithmetic/analyze.py
```

Expected results runs/coupled-01/; retained references/binaries at
.cache/liftrs/streaming-coupled-arithmetic/coupled-01/. Local preflight is exclusive:
use a fresh checkout/output if reproducing. Worker source pins the literal commit.
Verify executable/shared paths, fresh namespaces, free space and scheduler
admission before submission; GPU checks run at the start of the admitted job.


## Submitted96893

[Receipt](submission.json), [submission preflight](submission-preflight.json).
Frozen source a9b9d85fc09b0b84c23888eb09f45845917136e6;1497 build inputs.
Results runs/coupled-01/;log slurm-96893.log; cache as specified above. Source
snapshot, tools/shared paths, fresh namespaces, free space and scheduler test
passed. Two controller regressions passed, including historical-shape replay
and deliberate policy/hash mismatch rejection. Both portable/clmul tiny direct-Go
CPU fixtures passed locally; CUDA-free library/CLI0.026/0.014 seconds. GPU and
ordinary-build dispatch checks run in allocation before timed work.

Completion notifier registered locally and excluded from Git; registration
valid, delivery/wakeup not tested. No agent monitoring and no result claim yet.
When notified, verify this receipt and all saved evidence, then refine only
supported arithmetic/cache interactions in the maintained forecast/selector.
