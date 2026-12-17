# Per-client native CPU arithmetic

STREAM-108,December17,2026. **Submitted96891;allocated integration validation pending.**
[Runner](run.py),[scheduler script](run.sbatch),[analyzer](analyze.py),
[controller regression](test_controller.py),[local ABI/proof runner](local_preflight.py),
[local results](local-preflight.json),[mixed C ABI proof](check_api.cpp),
[native API](../../encoding/liftrs-cpp/arithmetic.go),
[shared client options](../../encoding/liftrs-shared/streaming_api.go),
[actual-geometry evidence96887](../streaming-vector-geometry/report.md#verified-result96887).
No full database job or automatic default promotion.

## Runtime integration

96884/96887 establish a leading CPU arithmetic candidate with independently checked
outputs and substantial vector gains at true s17/s18 lengths/origins. The initial
prototype required compiler flags. The client now accepts CPUArithmetic="portable"
or"clmul" independently of RAM,code parameters,CPU/GPU backend and cache format.
The ordinary native build contains guarded CPU acceleration;no special CXX flag
or global instruction-set option is required. Four-bit tables remain default.
Empty preserves existing constructor/build-policy semantics;standard builds remain
portable. Experimental forced-build flags stay reproducible separately.

Each new private matrix/tagger owner is configured before publication. The C ABI
construction-only setters reuse FieldT.configure_arithmetic;workers never mutate
policy and different owners can coexist. Constructors prepare tables through the
ordinary path before selecting arithmetic,so prototype setup savings are not
assumed. Explicit clmul requires local hardware/compiler support and errors when
unavailable,rather than price a fallback as accelerated work. portable is retained;
StreamingCPUArithmeticAvailable queries without plan/source/GPU allocation. Go-only
planning remains independent of hardware and execution availability.

The runtime model's exact option key includes CPUArithmetic. A portable cost cannot
silently price a clmul case;focused regression checks this. Applications supply
only available variants and matching models. Existing cost tables remain unchanged
until phase-based estimates can name the new mode and uncertainty. CLI flag:
-cpu-arithmetic portable|clmul. Ordinary native builds use -tags liftrs_cpp;GPU
execution additionally keeps its existing optional tag/plugin requirements.

Native Reduction metadata now exists in ordinary owners too(80 bytes per streaming
CPU owner versus the original portable build in these shapes). Both runtime modes
have the same principal inventory;dispatch adds conditional checks whose cost is
part of this validation,not assumed free. Canonical field/tower/source/output and
old imported product tables remain unchanged. No workfile/cache/device growth.
CUDA host metadata deliberately uses the portable sparse builder;target-specific
CPU instructions are excluded from CUDA translation. Device kernels are unchanged.
Neither path is a constant-time primitive or a new security claim.

## Local checks and allocated study

[Local results](local-preflight.json) retain GCC14.2.0,commands,source hashes,UTC and
ordinary-build proofs:coexisting portable/clmul matrices,invalid-mode rejection,
independence after closing fast owners,and high-origin canonical tags at s17/s18.
Both runtime modes pass87376 exhaustive base-field pairs,32768 sampled wide cases,
legacy/native constant products and fallback checks. All build prototypes are0.
A local CUDA shared-library compilation passed with the updated shared headers.
CUDA-free library/CLI plans,flag/error handling and arithmetic cost-key tests pass.
Initial local plan-test tile/output budgets were corrected before allocation;
no Slurm work was spent on those fixture errors.

Allocated checks first add mixed Go owner tests and tiny complete canonical-output
correctness on CPU/GPU with clmul. These are unit cases,not full-size benchmarks.
Then reuse the verified actual-vector geometry fixture:8/64-MiB batches,fields17/18,
rows/columns,first/end origins,both CPU/GPU directions and independent Go Horner
spots plus complete hashes.32 paired cases/128 timed calls. Both runs compile
with identical ordinary flags;PIR_VECTOR_CPU_ARITHMETIC selects portable/clmul per
client. Hardware proof/inventory commands select the corresponding runtime mode.
Save requested mode in rows/results. No process-global policy is changed.

Callback clocks include validation/gather/scatter or GPU transfers and kernels,
exclude setup/generation/copy/hash/Go oracle/persistence. Setup/metadata and all
profile boundaries are retained. Profiles cover the whole fixture,including Go
oracles. Results are profiled fixed-order HPC component evidence,not full FFT,
database,I/O/network latency or universal consumer performance. The source/digest/
binary/library/reference seals use the existing shared analyzer.

Unchanged HPC admission:one node/one H200/four CPU cores,16 GiB requested RAM/
12 GiB process RSS guard/8 GiB Go soft cap,512 MiB owned GPU(context extra),
2 GiB new retained/4 GiB scratch,450s numerical per mode within1200s controller/
1800s Slurm,no requeue. Principal data24/192 MiB plus native scratch/metadata/
heap/context;64 MiB reusable references retained,larger cases use deterministic
regeneration/full hashes. Total retained projects under256 MiB. Prior caches and
profiles remain intact. Logs count callback/native work;cases flush incrementally.
96887 took4 min57 s;allow~5–10 minutes after allocation here,not a bound. No monitoring.

```sh
python3 -B -m unittest discover -s experiments/streaming-runtime-arithmetic -p test_controller.py
python3 -B experiments/streaming-runtime-arithmetic/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-runtime-arithmetic/slurm-%j.log experiments/streaming-runtime-arithmetic/run.sbatch runtime-01 --revision <full-commit>
python3 -B experiments/streaming-runtime-arithmetic/analyze.py
```

local_preflight.py refuses to overwrite results;use fresh output/checkout when
reproducing and fresh temporary binaries for its saved commands. Adopt through
explicit supported variants only after integration checks;derive complete-time
forecasts from existing phase clocks rather than a uniform kernel speed factor.


## Submitted96891

[Receipt](submission.json),frozen source76be1ef529eed1ee0c1c5dbc33afef44df284e48,
1492 build inputs. Results:runs/runtime-01/;log:slurm-96891.log;cache:
.cache/liftrs/streaming-runtime-arithmetic/runtime-01/. Source/tool paths,shared/fresh
namespaces,free space and scheduler preflight passed. CUDA-free library/CLI0.104s/
0.015s(including new option/cost-key checks),four controller suites,local native
ABI/mixed-owner/high-origin tag proofs,exhaustive/wide/runtime/table proofs and
local CUDA library compilation passed. Native Go bindings,mixed owners,tiny
canonical CPU/GPU output and timed ordinary-build policy checks run in allocation.
A local submission-helper typo was corrected before execution;no job was submitted
by that failed parse. Completion notifier registered locally(excluded from Git);
registration valid,delivery/wakeup not tested. No agent monitoring/default promotion.
