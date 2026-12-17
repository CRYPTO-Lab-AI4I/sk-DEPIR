# STREAM-105 — handoff

UTC: 2026-12-17T19:18:11.020256+00:00

Verified96880:1464 source inputs,both binaries/libraries,48 payload files,all16
CPU/GPU coefficient checks and allocated independent scalar/Go/affine/tiny proofs
passed. All24 commands exit0,no guards. CPU total gains0.3–7.3%;pointwise53–61%,
rows3–14%,columns21–26%,Taylor4–6%. GPU totals mixed;transpose accounts for most
uncached differences. Controller421.690s;max numerical RSS379.500MiB/ownedGPU
14.138MiB(context extra). No full-size,isolated-client-memory or default claim.
[Report](../experiments/streaming-arithmetic/report.md#verified-result96880).
Updated root/native README,primary reference,RAM forecast caveats and plan.

Implemented optional LIFTRS_PRODUCT_BITS=8(default4),native-owned byte lookup
tables with legacy imported Go nibble tables/ABI/layout preserved. Existing
capacity-based accounting counts larger metadata. Added measured backend host
metadata to test-only coefficient rows;shared paired runner now accepts explicit
build variants and admission hook rather than duplicating controller logic.
Local independent32768 scalar cases plus native/imported table proofs passed
both widths. Metadata-only fulls17 matrices1.104→9.260MiB;s18 matrices1.244→
10.354MiB,other buffers/tagger extra;existing64MiB reserve passed. Setup/cache
cost and runtime remain experimental. No new work-file/device buffers.
[Source/proofs/admission/report](../experiments/streaming-product-tables/report.md).

CUDA-free library/CLI0.096s/0.016s,two controller regressions,resource/shell/diff,
source freeze1470 inputs,tools/free-space/fresh namespaces and Slurm preflight
passed. README checked and updated. Both table modes/native/imported and actual
CPU/GPU operator checks run first in the new allocation. Profiles/caches retained.

Submitted **96882**,source5e627e9ca1cffa74409651707f60814bf54b22c4,
[receipt](../experiments/streaming-product-tables/submission.json). Results:
experiments/streaming-product-tables/runs/tables-01/;logslurm-96882.log.
Unchanged oneH200/four cores/16GiB requested RAM/12GiB RSS/512MiB ownedGPU/2GiB
retained/4GiB scratch;450s numerical per mode within1200s controller/1800s Slurm.
Expected6–12min after allocation,not a bound. Notifier registered locally and
excluded from Git;no job/log polling.

Next:verify96882 source/binary/library/payload/16case evidence,including increased
host metadata and setup versus both backend complete coefficient clocks. Keep
four-bit/scalar0 defaults and both alternatives until measured benefit supports
selection. Small synthetic geometry/sparse G/profiled warm NFS/fixed order remain
limits. No full-size benchmark or extrapolated table speedup without justification.
