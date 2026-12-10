# STREAM-043 prepared: GPU return verified; full s15 pair fits reviewed envelope

UTC: 2026-12-10T15:02:56.959244+00:00

[94618 verified](../experiments/streaming-taylor-return/report.md#verified-result-94618):
1211/1206 source hashes,both separately built plugin seals,48 raw payloads,24 bounded
transforms,target/suffix/invalidCount/global-coordinate and ordinary CPU checks,
exact work and D2H delta passed. All commands zero/no guards. s18 native hybrid
1.834→1.576s (14.1%),packed1.663→1.531s (8.0%); upload1,878,458,368 bytes unchanged,
return1,878,458,368→218,054,656 bytes (88.4% less,44.2% less combined payload).
Means pool forward/inverse,fixed-order profiled warm HPC NFS,not full-size benefit.
Sampled RSS376.637→460.305MiB despite same owned buffer ledger; cause not isolated,
tracked explicitly in full run. Retain checked GPU prefix return. Updated README/
primary reference/plan/design and kept all profiles/data.

[Full integration pair](../experiments/streaming-s15-integration/report.md) reuses
sealed94536 input/oracle/profile and original code borrowed, no input regeneration,
preprocessing or reference encoding. Same current Go/C++ CLI with separately
built baseline5f9edf46/full-return versus current/target-return CUDA libraries;
identical64MiB tiles,prefix/full fusion10/9,b12/256KiB queues,reuse/native fields/
byte records. Per-case explicit cache-local library selection is validated and
plugin seals recorded before numerical work. Each full encoding checks complete
canonical output/binding and ordinary recovery with no backend/encoding. Both
outputs/profiles retained; partial completed case evidence saved.

Reviewed full-s15 caps unchanged: one H200,4cores,16GiB requested RAM/12GiB RSS,
8GiB Go soft cap;2GiB library/512MiB owned GPU;12GiB new cache/4GiB scratch;
CLI3600s/controller4500s/scheduler5400s. Payload peak9.129GiB (candidate5GiB working/
growing output +retained baseline1.875GiB +oracle1.875GiB +input0.379GiB),plus
512MiB allowance still below12GiB. Borrowed4.808GiB code remains existing storage,
not a copy exemption for new files. Runtime projected35–45min total from previous
17.3min full run,not a bound;75/90min headroom,maximum1.5GPU-hours cutoff.

Offline budget/source/schedule/routing/path-escape regressions plus existing s14/
s15 runner checks,retained header capacity-only plan,Python/shell syntax,report
links and diff check passed. Old planner sourceb22471b7 is explicitly a resource
reference,not current implementation proof; worker repeats current dry plan before
each fresh run. Fresh paths/toolchain checked; source/library/input/free-cache
checks run in admitted allocation. Current full numerical/CLI/recovery checks
pending. Commit/push source then submit pinned paired-01 and register verified
host notifier. Yield without monitoring. No more component sweep before full
integration; CPU s15/full streaming s16–18 remain unvalidated.
