# Full s17 candidate validation on CPU and GPU

STREAM-067/073/077, updated December 14, 2026. **GPU94946 independently verified by audit94972. CPU94945 independently verified by audit95009.**

[Current verified CPU status](#independently-verified-cpu94945-after-audit95009).

**Current candidate default:** disk reuse,byte temporary
fields and output records,coalesced Taylor reads,small default Taylor batches.
GPU-assisted candidate selects GPU blocks;CPU-only uses the same representation
and schedule without CUDA. Candidate status does not change library option defaults.

[Shared preset/runner](run.py), [CPU wrapper](cpu.sbatch), [GPU wrapper](gpu.sbatch),
[header-only preflight](preflight.py), [saved plans](preflight.json),
[controller regression](test_controller.py), [analyzer](analyze.py),
[shared client harness](../streaming-client-cli/run.py),
[verified native baseline](../streaming-s17-gpu/report.md#independently-verified94900-after-audit94938),
[bounded four-way evidence](../streaming-compact-reads/report.md#verified-result94940).
Exact source/commands/results pinned in separate CPU/GPU receipts on submission.

## Matched full-size methodology

s17/m2/t5,N17179869184,K3876566203,seed71,shared verified75832 public code and
76706 packed canonical oracle. No preprocessing or resident reference encoding.
Each backend borrows142.441 GiB immutable code,checks its full digest,copies the
34-GiB oracle once,generates7.672-GiB packed input with bounded buffers,builds its
own pinned CLI,encodes,verifies complete output/commit/binding,and performs ordinary
CGO-disabled completed-output recovery. CPU build has liftrs_cpp only;no CUDA
build/plugin/allocation. GPU build uses liftrs_cpp,liftrs_cuda and one H200.
Both preserve profiles,timestamped actual phase/tile/byte progress and resource
observations. Raw results/logs persist each phase;failures retain partial evidence.
The existing streaming client supports completed-output recovery,not restart of
unfinished transforms. A longer scheduler limit does not add unfinished restart.

Native baseline94900 encoded6 h3 min35 s. Bounded94940 suggests compact/coalesced
can trade a modest mean GPU penalty for field-file savings;that ratio is not a
full-size runtime estimate. Full CPU-only s17 streaming has never run. Coarse
planning CPU~30–60 hours from full s15 depth/size/wide-slot extrapolation,not bounds;
GPU~6–18 hours retains conservative prior uncertainty. Source verification,fixture,
setup,output/recovery and profiling are recorded separately from encoding.
Hardware is HPC shared NFS,4 CPU workers,16 GiB requested RAM per job;no consumer
GPU/laptop/SSD/network forecast. Independent small arithmetic references retained;
full historical oracle shares arithmetic and provides narrower layout evidence.

| Per-job resource | CPU-only | GPU-assisted |
|---|---:|---:|
| Nodes/CPU cores/requested RAM |1 /4 /16 GiB |1 /4 /16 GiB |
| RSS guard/Go soft cap/library host cap |12 /8 /2 GiB |12 /8 /2 GiB |
| GPU count/owned allocation cap |0 /0 |1 H200 /512 MiB incl64 MiB reserve,context extra |
| New retained cache/scratch cap |192 /4 GiB |192 /4 GiB |
| CLI/controller/scheduler deadline |84 /88 /96 hours |36 /40 /48 hours |

User explicitly requested launch of both full candidate validations and parallel
optimization on December13. These budgets implement that instruction with generous
CPU deadline headroom;no extra GPU,cores,RAM or larger per-job storage than native
94900. Concurrent maxima are8 cores/32 GiB requested RAM/one H200/384 GiB new retained
cache plus8 GiB scratch,across up to two allocations. Deadline is a cutoff,not an
expected allocation runtime. Scheduler test-only must admit each exact wrapper
before submission;no agent polling after launch. No full s18 admission.

Header-only retained ordinary CLI plans both candidates with1146.688 MiB principal
host+managed reserve,80 GiB work and0/320 MiB reserve-inclusive device plans. These
are capacity plans,not measured RSS/VRAM minima. New retained payload projects about
121.672 GiB including copied oracle/input and peak work with growing output;
192 GiB guard leaves headroom. Final34-GiB tight output is included in80-GiB peak,
not added twice. Whole client storage additionally includes borrowed142.441-GiB
public code;private field packing does not shrink that public artifact.

## Configuration and reproduction

Public CLI alternatives remain explicit: `-field-packing native|byte`,
`-record-packing native|byte`, `-disk-mode standard|reuse`,
`-taylor-reads packed|coalesced`, `-backend cpu|cuda`, `-gpu-blocks=true|false`.
JSON recipe options remain supported. Omitting flags preserves recipe identity;
explicit `-gpu-blocks=false` overrides true. Native/library defaults are not
silently changed. Backend-specific plugin/device budgets must remain compatible.

```sh
python3 -B -m unittest discover -s experiments/streaming-s17-candidate -p test_controller.py
python3 -B experiments/streaming-s17-candidate/preflight.py
python3 -B experiments/streaming-s17-candidate/run.py --backend cpu --check
python3 -B experiments/streaming-s17-candidate/run.py --backend cuda --check
sbatch --parsable --output=experiments/streaming-s17-candidate/slurm-cpu-%j.log experiments/streaming-s17-candidate/cpu.sbatch cpu-01 --revision <commit>
sbatch --parsable --output=experiments/streaming-s17-candidate/slurm-gpu-%j.log experiments/streaming-s17-candidate/gpu.sbatch cuda-01 --revision <commit>
python3 -B experiments/streaming-s17-candidate/analyze.py cpu
python3 -B experiments/streaming-s17-candidate/analyze.py cuda
```

Results `runs/cpu-01/` and `runs/cuda-01/`;cache
`.cache/liftrs/streaming-s17-candidate/cpu-01/` and `cuda-01/`. Retain profiles,
output hashes and memory/I/O/timing evidence. Analyze full large-file readback in
a handed-off CPU audit if it exceeds30 seconds. No monitoring while jobs run.
One controller regression,header preflight,CLI configuration tests (including
explicit false,omitted recipe preservation and invalid reads),budget/syntax checks
passed. Initial local Go-cache write was blocked by sandbox;rerun used the existing
writable `/tmp/sk-depir-go-cache` and passed in under2 seconds. Numerical/native
compilation is performed in the admitted allocations before expensive encoding.

## Parallel optimization work

While full jobs run,investigate cache-friendly vector packing/unpacking (the
profiled rankVectorRows loops),then eliminate unnecessary snapshot clearing and
consider bounded I/O/transfer overlap only with an explicit lifetime/buffer ledger.
No code change may alter running jobs' pinned snapshots. Keep independent CPU/GPU
correctness and matched complete-runtime/resource measurements for every candidate;
backend-specific benefits cannot be extrapolated to CPU-only. No speedup claimed
before measurement,no asynchronous queues or enlarged memory silently introduced.


## Submitted paired jobs94945 and94946

CPU-only **94945**, [receipt](submission-cpu-01.json), results `runs/cpu-01/`,
log `slurm-cpu-94945.log`;GPU-assisted **94946**, [receipt](submission-cuda-01.json),
results `runs/cuda-01/`,log `slurm-gpu-94946.log`. Source589bfa19,1299 build inputs.
Both exact scheduler test-only checks passed,header plans and free384-GiB storage
headroom verified. Candidate presets/configuration tests passed. No monitoring.
Subsequent optimization commits cannot change the pinned allocation source.


## GPU worker result94946 and independent audit plan

[GPU receipt](submission-cuda-01.json), [results](runs/cuda-01/results.json),
[cases](runs/cuda-01/cases.json), [profile summary](runs/cuda-01/profile.log),
[profile](runs/cuda-01/candidate-cuda-fresh.pprof), [Slurm log](slurm-gpu-94946.log).
Source589bfa19;HPC one H200/four CPU workers/16 GiB requested RAM,profiled warm NFS.
Explicit byte fields/records,reuse,coalesced reads,small batches,GPU blocks,scalar
vector layout/full clearing/synchronous I/O. No later prototype changed this run.

| Worker measurement | Result |
|---|---|
| Encoding |25207.179 seconds (**7 h0 min7 s**) |
| Coefficients / output ordering+packing |22212.162 /2995.017 seconds (6 h10 min12 s /49 min55 s) |
| Fresh CLI incl verification/setup/flush |25426.272 seconds (7 h3 min46 s) |
| Entire controller incl builds,fixture,recovery,profile |26515.973 seconds (7 h21 min56 s) |
| Sampled peak process-group RSS |2376.027 MiB (**2.320 GiB**),not whole-node/page-cache memory |
| Owned GPU allocations |259.138 MiB,context/driver extra |
| Peak work plus growing output |**80 GiB**,including final34-GiB tight output |
| Ordinary-build completed recovery |335.944 seconds (5 min36 s),no backend allocation |
| Canonical output SHA256 |90bbdca5a34ca09b13bf44d274e7a9ec93b859d94b6778061ce62c2ebadb42f1 |

All11 commands exited zero,no guards. Full source/oracle/output checks and ordinary
recovery passed in worker. Offline review checked receipt/revision,1299 build-input
hashes,exact fixture/config,producing verifier cases,command guards and file extents.
**Independent post-run checksum audit pending.** No result asserted for CPU94945.

Compared with [native-field/packed-read94900](../streaming-s17-gpu/report.md#independently-verified94900-after-audit94938):
work128→80 GiB (37.5% lower),encoding21814.999→25207.179 seconds (**15.55% higher**),
sampled RSS1.352→2.320 GiB,owned GPU unchanged259.138 MiB. This compares two complete
configurations at different times/source revisions,not an isolated conversion
factor or statistical paired test. Both explicit paths remain available;candidate
is provisional,no automatic API default or slower-mode promotion. CPU trade-off
must use its own completed evidence. Narrow bounded4.1% penalty was not a full-size
prediction and is superseded for this observed configuration comparison.

Coefficient file reads24354344356784→12933280278431 bytes (46.90% lower),writes
6356535869440→3972834918400 (37.5% lower). These are API totals,not retained disk or
physical network traffic. Taylor13842.111 seconds (54.9% of encoding),transpose
3809.503,rows1946.883,columns2004.333,pointwise369.468;output2995.017 (11.9%).

CPU flat samples now include readFieldWords18.42% (inclusive24.95% includes callees/
I/O),writeFieldWords4.08%,scalar vector packing10.87%,cgo22.46%,syscalls13.36%,
clearing6.81%. Do not treat cgo as GPU arithmetic alone or inclusive read time as
pure conversion. Next concrete optimization:measure checked native five-byte
conversion using exactly the existing raw/word buffers,with CPU/GPU complete
oracles and unchanged I/O. Prefer this profile-guided target to another generic
layout/padding/overlap sweep;do not multiply prior component gains.

A same-depth scaling model now distinguishes routes at s18:native baseline~26h,
compact/coalesced candidate `25207.179*4*(18/17)/3600 = 29.656h` (~30h). Keep the
prior coarse24–80h uncertainty band,not bounds. Full s18 remains unrun;CPU4–12d
forecast unchanged pending its own full result. s18 work512 GiB native/384 GiB
compact remains projection. No full-size codec/native-layout/s18 job authorized.

### Independent GPU result audit

[Shared CPU-only adapter](verify.py), [Slurm wrapper](verify.sbatch),
[common verifier](../streaming-s16-gpu/verify.py), [analyzer](analyze.py).
Run `sbatch --output=experiments/streaming-s17-candidate/slurm-audit-cuda-%j.log
experiments/streaming-s17-candidate/verify.sbatch --backend cuda --revision <commit>`.
Named receipt/output isolation allows later CPU audit without reading CPU evidence
now. Analyzer argv is isolated from audit flags and restored after errors;three
focused resolver/argv regressions passed. Existing callers retain old defaults.

Reread270704593297 bytes (252.113 GiB),including code,original/copied oracle,input,
output and metadata;no new large data/numerical encoding. Prior same-size audit94938
took610.799s,so retain generous1800s worker+15s kill grace/2400s scheduler,4 cores,
16 GiB requested RAM/4 GiB address-space cap,zero GPUs,one node. This is a smaller
follow-up within the admitted full candidate envelope. Progress emits actual byte
counts and resources;partial evidence retained. No agent monitoring after launch.


Independent GPU-result audit **94972 submitted**,[receipt](verification-submission-cuda.json),
results `verification-cuda/results.json`,log `slurm-audit-cuda-94972.log`.
The command used symbolic HEAD rather than a literal SHA. Receipt preserves that
command and seals all seven audit files against immutable reviewed commitc33bb4fd;
verify those exact hashes on completion instead of resolving a later HEAD. Those
files stay unchanged during independent kernel work. This provenance limitation
does not change worker source589bfa19 or its full output checks. No monitoring.


## Independently verified GPU94946 after audit94972

STREAM-074, December13,2026. [Audit receipt](verification-submission-cuda.json),
[audit result](verification-cuda/results.json), [sealed analysis](runs/cuda-01/analysis.json),
[audit log](slurm-audit-cuda-94972.log), [audit adapter](verify.py),
[shared verifier](../streaming-s16-gpu/verify.py). Earlier pending-audit statements
above describe the earlier handoff;this is the current verified GPU status.

Audit passed in**499.936 seconds (8 min20 s)**,peak Python RSS**44.863 MiB**,
zero GPUs. It reread**270704593297 bytes (252.113 GiB)** including public code,
original/copied oracle,input,canonical output and metadata. All1299 producing
source hashes,plugin/payload seals,code/input identity,complete output SHA,
source/options/commit binding,profiles,ordinary recovery and guard evidence passed.
Handler independently checked all seven audit-source seals against the receipt's
immutable reviewed commitc33bb4fd498819bc460d1a25e7ea92e29d7b26fb,then analysis SHA
and all24 small evidence hashes. No second large reread. Analysis SHA256:
`e0f68021ffb553a64903037260319c8851b47462dbab42266cf2c83b1c80b3df`.

The original symbolicHEAD command is preserved;every resulting source hash exactly
matches the immutable reviewed source. Do not reinterpret it using current HEAD.
Future shared audits now resolve the requested revision once before source checks,
record both requested token and full immutable ID,and use that ID throughout.
Four focused target/argv/resolution regressions passed;resource --check unchanged.
Future submission commands should still use literal full commit IDs. No rerun or
loss of this audit's source identity is needed because all exact seals matched.

Verified GPU candidate remains7 h0 min7 s encoding,7 h3 min46 s fresh CLI,2.320 GiB
sampled process RSS,259.138 MiB owned GPU,80 GiB peak work including final34 GiB
output. Correctness is now independently verified;this does not promote a universal
default or remove the observed15.55% time versus37.5% disk trade-off. Native/packed
baseline and compact/coalesced flags remain available. No new timing/model change
from checksum verification;CPU candidate94945 needs its own completion evidence.
The profile-guided native codec94975 is already submitted;do not poll it or launch
duplicate work. Neither other job was inspected under this notice.


## CPU worker result94945 and independent audit plan

STREAM-077, December 14, 2026. [Submission receipt](submission-cpu-01.json),
[raw results](runs/cpu-01/results.json), [saved cases](runs/cpu-01/cases.json),
[CPU profile summary](runs/cpu-01/profile.log), [progress log](runs/cpu-01/progress.jsonl),
[scheduler log](slurm-cpu-94945.log), [runner](run.py), [CPU wrapper](cpu.sbatch).
Source `589bfa195d82112011516f118911dc530ff3fd23`; HPC four CPU cores, zero GPUs,
16 GiB requested host RAM. Byte fields/records, disk reuse, coalesced reads,
small Taylor batches, scalar layout, full clearing and synchronous I/O. CPU build
uses C++ arithmetic but does not build/load CUDA. No later prototype changed it.

| Worker measurement | Result |
|---|---|
| Encoding | **74281.285 seconds (20 h 38 min 1 s)** |
| Coefficients / output ordering and packing | 71209.083 / 3072.202 seconds (19 h 46 min 49 s / 51 min 12 s) |
| Fresh CLI including verification/setup/profile flush | **74505.792 seconds (20 h 41 min 46 s)** |
| Entire controller including builds, fixture and recovery | 75657.472 seconds (21 h 0 min 57 s) |
| Sampled peak process-group RSS | **2257.453 MiB (2.205 GiB)**; whole-node/page-cache peak unmeasured |
| Owned GPU memory | **0 bytes** |
| Peak work plus growing output | **80 GiB**, including final **34 GiB** tightly packed output |
| Ordinary-build completed recovery | 360.657 seconds (6 min 1 s); zero backend host/device allocation |
| Output SHA-256 | `90bbdca5a34ca09b13bf44d274e7a9ec93b859d94b6778061ce62c2ebadb42f1` |

All ten commands exited zero without guards. Offline review checked receipt/job/
revision, all 1299 source hashes, exact CPU-only fixture/configuration, the producing
revision's case verifier, saved fresh/recovery reports, profile presence and retained
file extents. Worker full output checks and ordinary recovery match the same oracle
and independently verified GPU94946. **Independent post-run CPU checksum readback
is still pending.** This is a successful worker result, not a completed independent
audit or final default promotion. No native-field CPU s17 comparison was run, so a
CPU compact-versus-native memory/time trade-off is still unknown.

At the same source/input/layout, GPU94946 took 25207.179 seconds versus CPU
74281.285 seconds: observed GPU time is 66.07% lower (2.95x ratio). This is a
backend comparison on HPC at different times, not a statistical repeat or a
consumer-GPU projection. GPU RSS was 2.320 GiB and owned GPU memory 259.138 MiB;
work/output and logical coefficient I/O match. CPU coefficient reads were
12933280278431 bytes and writes 3972834918400 bytes; these are logical API totals,
not physical storage traffic or retained capacity.

| CPU phase | Wall time | Share of encoding |
|---|---:|---:|
| Taylor | 21388.303 seconds (5 h 56 min 28 s) | 28.79% |
| Rows | 24197.991 seconds (6 h 43 min 18 s) | 32.58% |
| Columns | 19319.461 seconds (5 h 21 min 59 s) | 26.01% |
| Transpose | 4803.632 seconds (1 h 20 min 4 s) | 6.47% |
| Pointwise | 1234.860 seconds (20 min 35 s) | 1.66% |
| Output | 3072.202 seconds (51 min 12 s) | 4.14% |

The native portion is unresolved in the saved Go summary: 67.39% of aggregate CPU
samples are labelled `[pir-encode]`, with another 22.91% in `runtime.cgocall`.
Do not add those nested/profile sample percentages to wall-time phase shares or
interpret them as identified arithmetic kernels. Flat read/write conversion samples
are only 2.11%/0.45%, versus 18.42%/4.08% in the GPU run. A codec-only change is
therefore not the main CPU optimization priority. Rows plus columns account for
58.58% of CPU encoding time; GPU Taylor remains 54.9% of its encoding time.

### Updated CPU projection and next optimization gate

A same-depth size model gives `74281.285195673 * 4 * (18/17) / 3600 = 87.390 hours`
(**about 3.6 days**) for compact/coalesced CPU s18 on four HPC workers. It replaces
the older s15-based central forecast; it is not a bound or full s18 measurement.
No extra wide-slot factor is applied because this is already a wide s17 run.
Full s18 minimum RAM, physical cache usage and commodity SSD/laptop performance
remain unmeasured. Planned s18 work/output is 384 GiB compact (including 144 GiB
output), versus 512 GiB native. GPU models remain about 26 hours native/packed
and 30 hours compact/coalesced; no bounded codec gain is multiplied into them.

First complete the independent CPU audit using the existing adapter and source
binding, without numerical reruns. Then use the retained binary/profile to resolve
native CPU samples where possible before choosing a row/column arithmetic or
parallelism change. Add native-aware profiling only if existing symbols cannot
answer that question. Keep the GPU Taylor priority separate; retain the bounded
codec results without automatically adding another public tuning option or full
codec run. Future changes require correctness and complete cost measurements on
both backends, explicit flags for material trade-offs, and unchanged independent
references. No full s18 encoding allocation is authorized by this result.

### CPU audit resources and reproduction

[Existing shared audit adapter](verify.py), [wrapper](verify.sbatch),
[shared verifier](../streaming-s16-gpu/verify.py). Reread 270704593167 bytes
(252.113 GiB), including public code, original/copied oracle, packed input, output
and metadata. No numerical encoding or new large cache. Same-size GPU-result audit
94972 took 499.936 seconds; retain 1800-second worker plus 15-second kill grace,
2400-second scheduler, four CPU cores, 16 GiB requested RAM, 4 GiB address-space
cap, zero GPUs and one node. This smaller follow-up is within the admitted full
candidate envelope. Progress logs report actual checksum bytes; no agent monitoring.

Seven audit sources match literal immutable revision
`a51c17a91e7f66d57610c62632617c05367674bf`; fresh CPU output namespace and exact
scheduler test-only admission passed. The sandbox denied Slurm sockets during the
first test-only attempt; retry with scheduler network access passed. No workload
was submitted by either test-only command. No source or numerical code changed,
so prior focused audit regressions are reused rather than rerun.

```sh
sbatch --parsable --output=experiments/streaming-s17-candidate/slurm-audit-cpu-%j.log experiments/streaming-s17-candidate/verify.sbatch --backend cpu --revision a51c17a91e7f66d57610c62632617c05367674bf
```

Expected results: `verification-cpu/results.json` and sealed `runs/cpu-01/analysis.json`.


Independent CPU readback **95009 submitted**, [audit receipt](verification-submission-cpu.json),
results `verification-cpu/results.json`, sealed analysis `runs/cpu-01/analysis.json`,
log `slurm-audit-cpu-95009.log`. Literal audit source revision and seven source seals
are recorded in the receipt. Completion notifier registered outside Git; no monitoring.


## Independently verified CPU94945 after audit95009

STREAM-078, December 14, 2026. [Audit receipt](verification-submission-cpu.json),
[audit result](verification-cpu/results.json), [sealed analysis](runs/cpu-01/analysis.json),
[audit log](slurm-audit-cpu-95009.log), [adapter](verify.py),
[shared verifier](../streaming-s16-gpu/verify.py). Earlier pending statements above
are historical; this is the current verified CPU status.

Audit passed in **232.305 seconds (3 min 52 s)**, peak Python RSS **42.816 MiB**,
zero GPUs. It reread **270704593167 bytes (252.113 GiB)** including public code,
original/copied oracle, input, output and metadata. All1299 producing source hashes,
full output/reference SHA, source/options/commit binding, profiles, ordinary recovery
and guard evidence passed. Handler independently checked all seven audit-source
seals against literal immutable `a51c17a91e7f66d57610c62632617c05367674bf`, the sealed
analysis hash and all24 small evidence hashes. No second large reread. Analysis SHA:
`7f72faf74b8260fa5703a62d2a9b1c51bc119ce543ee3f9e690a9c129f4ad5ee`.

Both compact/coalesced backends are now independently verified at s17: CPU encoding
20 h38 min1 s,2.205 GiB sampled RSS,zero GPU; GPU encoding7 h0 min7 s,2.320 GiB
sampled RSS,259.138 MiB owned GPU. Both used80 GiB work including34 GiB final output.
This verifies correctness, not a universal faster default or the unmeasured CPU
native-field trade-off. Full s18 remains unrun;~3.6-day compact CPU/~30h compact GPU
projections unchanged by audit.

The [offline native-profile analysis](../streaming-native-profile/report.md) resolves
28.893% of aggregate CPU samples to general multiplication and19.710% to fixed-
coefficient multiplication. Native metadata/symbols are sufficient: no additional
profiling job is needed to identify these targets. Same analysis was checked on
GPU94946's retained profile, whose recovered executable samples are mostly tagging;
do not infer the CPU arithmetic benefit on GPU. Next compare algebraically identical
arithmetic shortcuts and fixed-product lookup choices before a new full encoding.
Additional RAM/tile/fusion remains independently configurable, with no automatic
budget increase or guaranteed speedup. See that report for the exact table-byte
trade-off and test/resource gates. No new numerical job has been submitted.
