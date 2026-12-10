# STREAM-039 prepared: s15 verified; bounded coefficient diagnostic ready

UTC: 2026-12-10T09:56:11.292158+00:00

[94536 report](../experiments/streaming-disk-s15-gpu/report.md#verified-result-94536)
and [analysis](../experiments/streaming-disk-s15-gpu/runs/disk-01/analysis.json):
all 1189 source hashes, nine owned payloads, original code/oracle seals, saved
CLI/commit/profile/recovery evidence verified. Encoding1040.193 seconds,
coefficients865.929 seconds, output174.264 seconds, overlapping Taylor571.722
seconds; sampled RSS1592.770 MiB, owned GPU256.819 MiB, work5 GiB. Ordinary
recovery14.083 seconds, no backend or encoding. All commands zero/no guards,
including degree15 packing regression. Retained all caches/profiles; measured
profiled warm HPC NFS, shared native oracle, not CPU/laptop/SSD/full s18 proof.
README/current main table/design/plan updated before next submission.

[Next diagnostic](../experiments/streaming-coefficient-profile/report.md) reuses the
existing file FFT fixture and executor: 2^22-point s15/native/f9 and s18/native-or-
five-byte/f5, CPU and explicit hybrid, forward and inverse. Test-only callbacks
record vector/window/CPU-fused-block counts/words/seconds. Clocks include binding
and synchronous GPU transfers; exclude outer file/packing work, nest within
phase time and add uncalibrated constant callback overhead. Wrapper regression
checks mutation/error/arguments/count/reset and runs first in the allocation.
No production kernel/ABI/default change. Packed storage adds8 MiB host conversion
scratch (32→40 MiB file-executor buffers), reduces stored slot8→5 bytes, runtime
unknown. Not full30/36-dimensional geometry or an isolated width comparison.

Resources unchanged small-validation subset: one H200/4cores/16GiB requested RAM,
12GiB RSS/8GiB Go soft cap; owned device512MiB; new cache2GiB/scratch4GiB;
worker600s/controller1200s/scheduler1800s. Conservative raw retention640MiB plus
binaries; no larger s15 budget assumed for this job. Independent native resident
oracles and retained known wide/small tests; no redundant sanitizer/broad suite.

Offline evidence/resource regression, runner --check, shell syntax, Python syntax,
Go formatting/parser, relative report links and git diff --check passed. Shared
analyzer now accepts named or single receipt; source reconstruction mandatory in
both cases. Its new single-receipt path executed successfully for94536. New Go
compilation, wrapper regression and numerical diagnostic remain unrun before
allocation; not claimed as passed. Source/hash/cache/launcher checks run on worker.

Commit/push this source then submit pinned profile-01, save receipt/register local
ignored notifier and yield without monitoring. Follow-up optimization depends on
terminal evidence; no additional full database or budget increase authorized.
