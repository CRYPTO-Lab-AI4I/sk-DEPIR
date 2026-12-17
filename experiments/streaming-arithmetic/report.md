# Optional portable CPU field shortcuts

STREAM-104,December17,2026. **96880 verified;scalar shortcuts remain optional.**
[Runner](run.py),[scheduler script](run.sbatch),[analyzer](analyze.py),
[controller regression](test_controller.py),[independent wide oracle](check.cpp),
[shared coefficient fixture](../../encoding/liftrs-shared/streaming_coupled_profile_test.go),
[native implementation](../../encoding/liftrs-cpp/transform.hpp).
Recorded resource admission remains unchanged;no new full encoding is requested.

## Why this follows the RAM model

The [existing full CPU native profile](../streaming-native-profile/report.md)
identifies general multiplication28.893% and fixed products19.710% of aggregate
CPU samples. RAM-cache response alone cannot remove those costs. Test the simplest
algebraic shortcuts before larger lookup tables or instruction-specific code.
LIFTRS_FIELD_SHORTCUTS=1 checks zero/one base-field operands and swaps the operands
of delta*bd so the shift loop iterates the public fixed delta. Multiplication is
commutative;the polynomial/tower coordinates and reduction algorithm are unchanged.
Field validation still precedes use. No new tables,buffers,transfers,private I/O,
GPU instructions or setup arrays. Scalar branches/code size are extra;they may
regress dense arithmetic. Runtime/setup measurements below are bounded components;full-size benefit remains unknown.
Neither branch is constant-time;this adds no security claim.

The build option defaults0. Explicit experiment flags are
CGO_CXXFLAGS='-O2 -g -DLIFTRS_FIELD_SHORTCUTS=0' or1. This is a prototype build choice,
not a runtime client flag/default promotion. Existing CPU/CUDA/cache flags retain
their meaning. CUDA device code is unchanged;host metadata/reference and remaining
CPU work may change,so verify/time both backends rather than infer benefit.

## Checks and boundaries

Both modes passed32768 deterministic edge/random wide multiplication cases locally,
using independent carryless convolution/long division and the four-term tower
formula in check.cpp. Fields16/17/18/20,zero/one,pure-base/pure-extension,dense
operands and four delta values are covered. Algebraic identity is checked for any
canonical delta;the Go matrix proofs separately use the actual irreducible tower.
Go pointwise reference now includes those forced edge operands and field17/20.
Allocated mode-specific checks run that regression plus affine Horner wide plans,
then tiny coefficient CPU/GPU references before each larger sample.

Each compiled mode measures eight coefficient cases:fields17/18,CPU/CUDA,
uncached and serialized30%/16% coverage respectively. Same deterministic fixtures,
geometry2^22 full/2^21 prefix,five transforms,source/output hashes,logical I/O,
cache capacity and GPU ownership must agree across modes. Setup is separate;
coefficient clock includes prepare,five transforms,products and final flush/fsync.
Both mode profiles,commands,build flags,binary/library hashes,payloads and counted
native/phase/resource logs are retained. The whole timed component includes private
I/O rather than reporting multiplication throughput alone. Download/upload/output
ordering are not timed. No full-size or synthetic-sparse-generator speedup transfers
automatically to a client. Fixed baseline-then-candidate order,warm HPC NFS and
profiling remain limitations;repeat only if the resulting decision needs it.

## Resources and reproduction

HPC one node/one H200/four CPU cores,16 GiB requested RAM/12 GiB process RSS guard,
8 GiB Go soft cap,512 MiB owned GPU cap(context extra),2 GiB new retained/4 GiB
scratch,450 seconds numerical per mode within1200-second controller/1800-second
scheduler,no requeue. Project under1.3 GiB retained payload/binaries;small bounded
fixtures/tile caches do not request the projected client's tens of GiB. Caches,
profiles and partial phase output remain reusable. Run validated environment,
source/path/free-space/namespace/allowlist and scheduler preflight first.
Based on96878's44 samples/554.6 numerical seconds,this16-sample paired suite plus
two builds projects roughly6–12 minutes overall,not a bound. No job monitoring.

```sh
python3 -B -m unittest discover -s experiments/streaming-arithmetic -p test_controller.py
python3 -B experiments/streaming-arithmetic/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-arithmetic/slurm-%j.log experiments/streaming-arithmetic/run.sbatch arithmetic-01 --revision <full-commit>
python3 -B experiments/streaming-arithmetic/analyze.py
```

For local independent checks compile check.cpp with g++ -std=c++17 -O2 -I . and
-DLIFTRS_FIELD_SHORTCUTS=0/1;run each binary. Mode-specific native/Go and GPU
correctness/timing passed96880 below. Ordinary/default builds remain
unchanged until evidence supports adoption and the documented selection policy.


## Submitted96880

[Receipt](submission.json),frozen source34b9a70dffcd790f1f0c9d2ac8700ed0a32c67d4,
1464 source inputs. Results:runs/arithmetic-01/;log:slurm-96880.log;retained cache:
.cache/liftrs/streaming-arithmetic/arithmetic-01/. Source/tools/paths/fresh namespace/
free space/scheduler preflight passed. Both standalone oracle modes passed locally;
CUDA-free library/CLI0.090s/0.015s and controller/resource/shell/diff checks passed.
Mode-specific Go/native and GPU checks await allocation. Completion notifier
registered locally(excluded from Git);registration valid,delivery/wakeup not tested.
No agent monitoring or full-size/default claim.


## Verified result96880

[Analyzer](analyze.py),[analysis](runs/arithmetic-01/analysis.json),
[raw/controller](runs/arithmetic-01/results.json),[cases](runs/arithmetic-01/cases.json),
[Slurm log](slurm-96880.log). Frozen34b9a70d:1464 source inputs,48 payload files,
both binaries/libraries and16 coefficient cases verified. All24 controller
commands exited0,no guards. Both standalone32768-case arithmetic proofs,Go
pointwise/affine reference checks and tiny CPU/GPU coefficient proofs passed.
Controller421.690 seconds;baseline numerical115.890 s,candidate111.627 s including
fixtures/oracle/profiling. Peak sampled numerical RSS379.500/354.973 MiB;maximum
command RSS619.359 MiB during candidate build. Retained payload601.600 MiB plus
binaries;GPU ownership unchanged(max14.138 MiB,context extra). Numerical RSS
includes fixtures/reference/setup and must not be interpreted as isolated client
memory or a demonstrated saving from branch-only code. HPC four active Xeon6710E
workers/one H200;hardware logs retained. No cache/profile deleted.

| Field / backend / cache | Baseline coefficient time | Optional shortcuts | Change |
|---|---|---|---|
|s17 CPU,uncached |17.013 s |16.131 s |−5.2% |
|s17 CPU,serialized30% |15.327 s |15.280 s |−0.3% |
|s18 CPU,uncached |17.768 s |16.561 s |−6.8% |
|s18 CPU,serialized16% |16.594 s |15.377 s |−7.3% |
|s17 GPU,uncached |10.164 s |11.441 s |+12.6% |
|s17 GPU,serialized30% |8.019 s |7.378 s |−8.0% |
|s18 GPU,uncached |11.217 s |10.154 s |−9.5% |
|s18 GPU,serialized16% |8.618 s |8.692 s |+0.9% |

CPU pointwise multiplication drops53–61%,rows3–14%,columns21–26%,Taylor4–6%.
CPU transpose grows2–34%,masking the arithmetic gain in the s17 cached total.
GPU arithmetic phase changes are mostly small;its uncached s17 slowdown is almost
entirely transpose(+1.256 s out of+1.277 s total),as is most of the s18 uncached
gain(transpose−0.978 s out of−1.064 s total). These separate nonoverlapping phase
clocks support an arithmetic opportunity,but fixed-order storage variation prevents
a robust complete GPU speedup claim. Setup CPU~0.0038–0.0042 s versus~0.0056–
0.0065 s;first CUDA context~1.15/1.27 s is separate from coefficient time.

Decision:retain mode0 default and mode1 explicit;do not apply these percentages
to the full-size forecast table. Next compare four-bit versus eight-bit constant
products with scalar shortcut setting held fixed. This targets another19.710%
of full CPU samples. For34/36-bit values,lookup cells grow144→1280 per nontrivial
constant(1152→10240 bytes),while the multiplication loop needs5 rather than9
lookups. Measure aggregate metadata,setup/cache effects and both backends before
adoption. A faster kernel alone cannot establish complete encoding speedup.
