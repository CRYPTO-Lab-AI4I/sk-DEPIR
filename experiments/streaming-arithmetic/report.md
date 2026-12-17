# Optional portable CPU field shortcuts

STREAM-104,December17,2026. **Submitted96880;paired allocated validation pending.**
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
regress dense arithmetic. Runtime/setup benefit is unknown until measured.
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
correctness/timing remain pending allocation. Ordinary/default builds remain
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
