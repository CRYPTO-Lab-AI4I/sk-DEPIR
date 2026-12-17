# Optional wider native constant-product tables

STREAM-105,December17,2026. **Submitted96882;paired allocated validation pending.**
[Runner](run.py),[scheduler script](run.sbatch),[analyzer](analyze.py),
[controller regression](test_controller.py),[local admission/oracle runner](local_inventory.py),
[local results](local-inventory.json),[full-geometry metadata construction](inventory.cpp),
[shared coefficient fixture](../../encoding/liftrs-shared/streaming_coupled_profile_test.go).
No full database job or automatic default change.

## Target and implementation

Existing full CPU profile assigns19.710% of samples to fixed-coefficient products.
The preceding [scalar-shortcut comparison96880](../streaming-arithmetic/report.md#verified-result96880)
passed both backends and improved CPU multiplication phases,but complete timings
remain variable. Hold LIFTRS_FIELD_SHORTCUTS=1 fixed here to compare table width.
LIFTRS_PRODUCT_BITS=4 is the existing/default native constant table;8 is optional.
Native-owned tables grow from16 cells per four-bit chunk to256 per eight-bit
chunk. For34/36-bit values this is144→1280 uint64 cells per nontrivial constant,
1152→10240 bytes,and9→5 lookups per multiplication. More table construction,
metadata RAM and cache pressure may outweigh the shorter lookup loop.

[constant_product](../../encoding/liftrs-cpp/arithmetic.hpp) owns table construction;
[ProductT](../../encoding/liftrs-cpp/transform.hpp) shares multiplication across
native/prepared and legacy imported products. Fields are limited to40 bits:
four-bit tables have at most160 cells,eight-bit tables at least256. These disjoint
sizes permit the experimental byte-table branch without changing ProductT layout
or the existing imported Go nibble table representation. The default4 build has
no new lookup dispatch branch. C ABI,field coordinates,verified source files,
private fields,output packing and CUDA device code are unchanged. Existing
capacity-based native ownership accounting includes larger tables automatically.
Both paths remain variable-time;no security or constant-time improvement claimed.

## Local admission and correctness evidence

[local-inventory.json](local-inventory.json) records source hashes,base revision,
commands/compiler(GCC14.2.0),UTC and raw results. The working-tree source hashes
identify these prototypes before their first commit. This is metadata-only HPC
admission and independent arithmetic,not a database encoding benchmark.

| Full-geometry prefix/full CPU matrix metadata | Four-bit tables | Eight-bit tables | Extra principal metadata |
|---|---|---|---|
|s17,dimensions33/34 |1.104 MiB |9.260 MiB |8.156 MiB |
|s18,dimensions35/36 |1.244 MiB |10.354 MiB |9.109 MiB |

Tagger/step/runtime and source/transform/output buffers are extra. The admission
probe adds a conservative64-KiB tagger allowance and enforces the existing64-MiB
backend metadata reserve. It also constructs dimensions21/22 used by the numerical
suite. No full-domain allocation or device allocation. Advisory matrix construction
microtimes are in raw results;actual component backend setup is measured in the
allocation. No RSS reduction is inferred from sampled fixture/reference memory.

Both table widths passed32768 independent wide arithmetic cases plus native and
legacy-import constant-table checks against carryless convolution/long division
at fields16/17/18/20. Scalars include zero/one,pure-base/pure-extension,dense and
four delta choices;actual tower choice is separately checked by Go matrix tests.
Eight-bit tables are not serialized into the old imported-table format.

## Paired allocated comparison

Reuse the scalar comparison controller,source freezing,deadlines,guards and
proof/phase/profile/sealing implementation. Only its explicit build variants and
metadata preflight differ. Flags:CGO_CXXFLAGS='-O2 -g -DLIFTRS_FIELD_SHORTCUTS=1
-DLIFTRS_PRODUCT_BITS=4' or8. These are prototype build options,not runtime client
flags or validated deployment defaults. Save actual flags and binary/library SHA.

Per mode:eight five-FFT coefficient cases at fields17/18,CPU/GPU,uncached and
serialized30%/16% cache coverage. Independent proof precedes numerical work.
CPU/GPU coefficient hashes,logical I/O,cache bytes and device ownership must match;
measure owned host metadata and backend setup independently from coefficient time.
The latter includes prepare,five transforms,products and final workfile flush/fsync.
All completed samples,profiles and caches retained. No source download/output
ordering/upload timing here. Dense P/message,sparse generator,smaller2^22 full/
2^21 prefix geometry,fixed baseline-first order and profiled warm HPC NFS remain
limits;no direct full-size or laptop speedup follows. GPU device arithmetic is
unchanged;time/check its host path separately instead of assuming CPU benefit.

Unchanged HPC admission:one node/one H200/four CPU cores,16 GiB requested RAM,
12 GiB process RSS guard/8 GiB Go soft cap,512 MiB owned GPU(context extra),
2 GiB new retained/4 GiB scratch,450s numerical per mode within1200s controller/
1800s scheduler,no requeue. Payload projects~602 MiB plus binaries,under1.3 GiB.
Based on96880(421.7s controller),expect~6–12 minutes after allocation,not a bound.
Timestamped counted native/phase logs and profiles active;no agent monitoring.

```sh
python3 -B -m unittest discover -s experiments/streaming-product-tables -p test_controller.py
python3 -B experiments/streaming-product-tables/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-product-tables/slurm-%j.log experiments/streaming-product-tables/run.sbatch tables-01 --revision <full-commit>
python3 -B experiments/streaming-product-tables/analyze.py
```

local_inventory.py deliberately refuses to overwrite its saved result;use a fresh
checkout/output when reproducing. Compare saved raw commands and hashes. All
preprocessing and earlier profiles remain intact. Allocation proofs/timings are
pending;retain four-bit defaults and the scalar mode0 reference until evidence
supports a deployment choice with metadata/setup costs accounted for.


## Submitted96882

[Receipt](submission.json),frozen source5e627e9ca1cffa74409651707f60814bf54b22c4,
1470 source inputs. Results:runs/tables-01/;log:slurm-96882.log;retained cache:
.cache/liftrs/streaming-product-tables/tables-01/. Source/tools/paths/free space/
fresh namespace/scheduler preflight passed. CUDA-free library/CLI0.096s/0.016s,
two controller regressions,independent scalar/table proofs and metadata admission
passed. Mode-specific Go/native and GPU checks precede numerical work inside the
allocation. Completion notifier registered locally(excluded from Git);registration
valid,delivery/wakeup not tested. No agent monitoring or default promotion.
