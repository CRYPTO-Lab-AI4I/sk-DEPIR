# Optional CPU carryless base-field products

STREAM-106,December17,2026. **Submitted96884;paired allocated validation pending.**
[Runner](run.py),[scheduler script](run.sbatch),[analyzer](analyze.py),
[controller regression](test_controller.py),[exhaustive/fallback proof](check.cpp),
[local preflight](local_preflight.py),[saved local results](local-preflight-init.json),
[CPU helper](../../encoding/liftrs-cpp/binary_clmul.hpp),
[field integration](../../encoding/liftrs-cpp/transform.hpp).
No full database run or default promotion.

## Opportunity and implementation

Existing full CPU profile assigns28.893% of aggregate samples to general field
multiplication. Scalar shortcuts reduced CPU arithmetic phases96880;wider fixed
product tables96882 did not reliably improve complete time despite extra metadata.
Keep scalar shortcuts1 and four-bit tables fixed in this comparison. LIFTRS_FIELD_CLMUL=1
optionally computes base-field carryless products with x86 PCLMUL and polynomial
Barrett reduction in the same canonical coordinates. Quadratic-extension formula,
polynomial/tower identifiers,external field/source/output representation and
four-bit constant tables stay unchanged. No polynomial catalogue is duplicated.

The helper caches the polynomial reciprocal floor(X^(2s)/p) once per immutable
field during validated native field construction. Base-field products contain at
most40 bits;64-bit intermediate products suffice for2≤s≤20. Three carryless
products plus a final degree correction implement the reduction. Comments give
the quotient formula;independent convolution/long-division checks test the result.
The cache includes degree/polynomial signatures;mutated legacy fixtures fall back
instead of using stale constants. Workers read prepared metadata without mutation.

The default option0 retains the portable bit loop and its existing internal field
layout. Requested mode1 uses a target-specific function only after runtime CPU
feature detection during field construction. A thread-safe process-local check
explicitly initializes compiler CPU detection for C++ and Go/cgo hosts. No global -march/-mpclmul flag is
used. Unsupported CPUs,non-x86 targets or unsupported compilers use the portable
path;legacy direct fields that omit prepare_fast also remain portable. Ordinary
CPU builds require neither CUDA nor this instruction. CUDA device code is unchanged;
its host-side metadata/remaining CPU arithmetic may use the helper. Neither mode
claims constant-time execution or a security improvement.

## Local proofs and metadata admission

[Local preflight](local-preflight-init.json):GCC14.2.0,HPC login,exact flags/source hashes,
UTC,commands and outputs retained. Both modes passed87376 exhaustive base-field
pairs over degrees2–8,stale-polynomial and forced-dispatch-fallback checks. Mode1
actually activated the hardware function for all seven tested degrees on this CPU;
mode0 activated none. Both passed32768 sampled/edge wide-field cases and native/
imported constant-table proofs at16/17/18/20 against an independent four-term tower
formula and carryless convolution/long division. No Go/native or GPU timing is
claimed from these local proofs;those run first inside allocation.

Metadata-only full-geometry matrices(dimensions33/34 and35/36) passed the existing
64-MiB backend reserve with conservative64-KiB tagger allowance. Each matrix gains
32 bytes(two prepared fields) in this x86 build;scalar buffers/tables/workfiles and
GPU allocations do not grow. Backend ownership accounting includes the struct
size automatically. Actual backend setup/host inventory is measured in the suite;
local setup microtimes are advisory,not client latency. No field grid allocated.
The preflight caught/fixed a compiler target-attribute issue in a local lambda
before admission;the target-specific helper is explicit. No Slurm allocation failed.

## Paired allocated comparison and limits

Reuse the shared arithmetic controller and fixed test geometry2^22 full/2^21 prefix.
Two build variants differ only in -DLIFTRS_FIELD_CLMUL=0/1;both include
-DLIFTRS_FIELD_SHORTCUTS=1 -DLIFTRS_PRODUCT_BITS=4 in CGO_CXXFLAGS='-O2 -g ...'.
These are prototype build options,not runtime client CLI flags or changed defaults.

Per mode:eight five-FFT coefficient cases at fields17/18,CPU/GPU,uncached and
serialized30%/16% cache coverage. Independent proof,full-geometry metadata and
Go pointwise/affine plus tiny CPU/GPU coefficient checks precede timed components.
Require matching coefficient hashes,logical I/O,cache bytes and device ownership;
measure host metadata/setup separately. Coefficient time includes prepare,five
transforms,products and final workfile flush/fsync. Profiles/binaries/libraries,
source/payload hashes and counted native/phase/resource progress logs retained.
Analyzer records actual dispatch;unsupported hardware is labeled fallback rather
than an accelerated measurement. No GPU benefit is inferred from CPU timing.

Limits:profiled warm HPC NFS,fixed baseline-first order,small synthetic dense P/
message and sparse generator,large resident-matrix oracle sharing native FFT
arithmetic(tiny Go and separate multiplication proofs are independent). No full
canonical-output ordering,download/upload,consumer hardware or full-size encoding
measurement. A kernel gain is not a uniform complete-client speedup or new s18 ETA.

Unchanged HPC admission:one node/one H200/four CPU cores,16 GiB requested RAM,
12 GiB process RSS guard/8 GiB Go soft cap,512 MiB owned GPU(context extra),
2 GiB new retained/4 GiB scratch,450s numerical per mode within1200s controller/
1800s scheduler,no requeue. Payload~602 MiB plus binaries,under1.3 GiB projected.
Based on96880/96882 expect~6–12 minutes after allocation,not a bound. No monitoring.

```sh
python3 -B -m unittest discover -s experiments/streaming-field-clmul -p test_controller.py
python3 -B experiments/streaming-field-clmul/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-field-clmul/slurm-%j.log experiments/streaming-field-clmul/run.sbatch clmul-01 --revision <full-commit>
python3 -B experiments/streaming-field-clmul/analyze.py
```

local_preflight.py refuses to overwrite saved evidence;use a fresh checkout/output
when reproducing(--output selects another fresh file). Initial preflight before
explicit CPU-detection initialization is retained in local-preflight.json;the
local-preflight-init.json replay covers the final helper. Previous verified sources/profiles/preprocessing caches retained.
Adoption depends on both backend correctness,complete coefficient/setup costs and
remaining extrapolation uncertainty;portable reference stays available.


## Submitted96884

[Receipt](submission.json),frozen source0101cd64a3ed7fa79c9eaea7c6867f6611763907,
1478 source inputs. Results:runs/clmul-01/;log:slurm-96884.log;retained cache:
.cache/liftrs/streaming-field-clmul/clmul-01/. Source/tools/paths/free space/fresh
namespaces/scheduler preflight passed. CUDA-free library/CLI0.099s/0.015s,three
controller regressions,independent exhaustive/wide/fallback/table proofs and
full-geometry metadata admission passed. Additional [default-shortcut proof](local-default-shortcuts.json)
checks explicit CLMUL1 with scalar shortcuts0,including zero/one through the
hardware reduction itself;87376 small and32768 wide cases passed. Exact commands
and source hashes are retained(use fresh temporary binary paths to reproduce).
Mode-specific Go/native/GPU checks precede timed components inside allocation.
Completion notifier registered locally(excluded from Git);registration valid,
delivery/wakeup not tested. No agent monitoring or default promotion.
