# STREAM-120 handoff:97032 verified; native-layout comparison97034 submitted

Timestamp: 2026-12-18T09:58:37.666339+00:00
Agent: Codex
Status: Handoff

[97032 passes](../experiments/streaming-vector-phase/report.md#verified-result97032):
1553 source inputs,72 payloads,plugin/profile seals,all32 cases/128 phases pass
CPU/GPU/policy hashes,Go Horner/inverse/persisted readback/native codec calls and
physical traffic. Nine commands exit0,no guards. Controller241.774 s,numerical
144.503 s,sampled numerical RSS962.035 MiB,maximum owned GPU198.138 MiB(context
extra),exactly1504 MiB payloads retained. HPC Xeon6710E,four cores/one H200/16 GiB
requested RAM. No full-size result/default change. Results/logs/profiles tracked;
large cache stays outside Git.

CPU baseline callback shares92.69–94.45% across field/phase aggregates;selected
CPU file/vector phase times44.04–47.13% lower. Warm batch evidence supports a
component-informed native-share scenario near93%,not an established whole-workload
or arbitrary-cache fraction. Current main RAM table deliberately retains50%
full-workload native-share transfer;update with explicit controls after composing
supported phase evidence. No complete encoder44–47% speedup is claimed.

GPU selected callback shares17–19%,host layout62–66% of aggregate phase time.
Correction to the started message's tentative61–75% range:raw individual layout
shares are21–70%,aggregate62–66%. This is not a GPU arithmetic gain;complete phase
changes mix codec benefit and layout variability. README and current RAM/scaling/
optimization references now report verified components and qualified forecast status.

Next [actual-width native-layout probe](../experiments/streaming-vector-layout/report.md)
holds clmul/native codec fixed and compares existing explicit scalar/native host
layout. Earlier94948/94954 screens used shorter vectors;this closes that geometry
gap. No new production kernel,flag,principal buffers,storage layout or default.
Shared file wrapper uses the owner's existing layout callback and proves two
native layout calls per native batch,zero scalar;codec/vector calls and I/O/GPU
ownership remain controlled. New explicit fixture mode/labels preserve default
callback-only and historical97032 behavior. Shared verify_group/verify_pair/
aggregate helpers avoid duplicate schema/clock/oracle logic;historical records
without layout counters remain valid and were reverified.

[Local preflight](../experiments/streaming-vector-layout/local-preflight.json):
CPU actual-width scalar/native row/column forward/inverse/direct callback equality,
Go persisted readback and native layout/codec counts pass2.036 s. CUDA bindings
compile without device initialization. Two new/two old controller regressions,
97032 source/plugin/payload/profile reanalysis,resource/selector/shell/diff checks
pass. GPU phase benefit unmeasured pending allocation. Public option docs and old
native-layout report link the new scope without rewriting old results.

Submitted [97034](../experiments/streaming-vector-layout/submission.json) at
8c72930b7aa32da82a9d9679c4208d6f4df011a2,1557 frozen inputs.
[Runner](../experiments/streaming-vector-layout/run.py),
[analyzer](../experiments/streaming-vector-layout/analyze.py),expected
[results](../experiments/streaming-vector-layout/runs/layout-01/).
Same4 CPUs/one H200/16 GiB requested RAM,12 GiB RSS guard,8 GiB Go soft cap,
512 MiB owned device(context extra),2 GiB new retained/4 GiB scratch,600-second
numerical within1200-second controller/1800-second scheduler,no requeue.32 cases/
128 phases,one ordinary0/4/0 build,8/64-MiB batches,first/end origins,both directions.
192 MiB validation arrays+168 MiB staging+backend/runtime;1504 MiB retained payload
plus binary/profiles/source below2 GiB. No new experiment budget. Expected3–6 min
after allocation,not a bound. Ignored notifier registered;no post-submission job
monitoring. README checked and updated.

Next after notice: verify all source/payload/profile/hardware/guards,actual native
layout calls and complete matched phase/layout/callback/I/O clocks on each backend.
Retain scalar for mixed/slower cases. Compose any supported native-layout prices
and component-informed CPU native-share scenario together;keep50% control and
cache/storage-transfer uncertainty,not conflicting assumptions in one ranking.
No full database benchmark unless it resolves substantial remaining uncertainty.
