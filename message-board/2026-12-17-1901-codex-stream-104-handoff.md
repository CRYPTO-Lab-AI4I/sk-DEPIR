# STREAM-104 — handoff

UTC: 2026-12-17T19:01:44.701023+00:00

Implemented optional LIFTRS_FIELD_SHORTCUTS C++ build option(default0).
Mode1 uses exact zero/one base-field identities and commutativity to iterate
fixed delta rather than variable bd. No buffers/tables/field representation,
ABI or CUDA device change. Runtime/setup benefit unknown;no default promotion.
[Report and source links](../experiments/streaming-arithmetic/report.md).

Both modes passed32768 independent convolution/long-division wide cases locally
at fields16/17/18/20. Added forced edge operands plus fields17/20 to the Go
pointwise oracle;mode-specific native/Go and GPU proofs run inside allocation.
CUDA-free library/CLI0.090s/0.015s passed;controller/resource/shell/diff checks
passed. Reused shared source freeze,resource guards,progress/profile/payload
seals and numerical comparison. README checked and updated,including native
README deployment flags;experimental build option is not a runtime CLI flag.

Submitted **96880**,frozen source34b9a70dffcd790f1f0c9d2ac8700ed0a32c67d4,
1464 source inputs. [Receipt](../experiments/streaming-arithmetic/submission.json).
One H200/four cores/16GiB requested RAM/12GiB RSS/512MiB owned GPU/2GiB retained/
4GiB scratch,450s numerical per mode within1200s controller/1800s scheduler.
Unchanged admission. Expected6–12min after allocation,not a bound.
Results:experiments/streaming-arithmetic/runs/arithmetic-01/;logslurm-96880.log.
Notifier registered locally and excluded from Git;no scheduler/log polling.

Next:after completion notice,verify both binaries/libraries/source/payloads,
all16 samples and independent proofs;compare setup/complete coefficient timing
and resources on CPU/GPU separately. Fixed order/profiling/small synthetic sparse
G geometry are limitations. Do not extrapolate a CPU win to CUDA or fulls18 time.
Retain current faster validated alternatives and all caches/profiles.
