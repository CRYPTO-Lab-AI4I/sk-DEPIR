# Profile-guided native five-byte field conversion

STREAM-073, December13,2026. **Experimental,not promoted.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [regressions](test_controller.py),
[analyzer](analyze.py), [complete/kernel fixture](../../encoding/liftrs-shared/streaming_field_codec_profile_test.go),
[C++ converter](../../encoding/liftrs-cpp/field_codec.hpp),
[binding](../../encoding/liftrs-cpp/field_codec.go),
[binding tests](../../encoding/liftrs-cpp/field_codec_test.go),
[shared Go reference/I/O adapter](../../encoding/liftrs-shared/streaming_field_words.go).
Source/commands/results pinned in receipt on submission;no speedup claimed yet.

## Why this follows full GPU94946

[Full compact/coalesced GPU worker94946](../streaming-s17-candidate/report.md#gpu-worker-result94946-and-independent-audit-plan)
encoded in7 h0 min7 s with80 GiB work. Native-field/packed-read baseline94900 took
6 h3 min35 s/128 GiB. Candidate observed15.55% more encoding time for37.5% less
working disk;not an isolated conversion factor. New flat CPU profile puts
readFieldWords at18.42%/writeFieldWords4.08%;inclusive reader24.95% includes callees
and I/O,not pure decode. CPU94945 has not been inspected. This concrete profile
justifies checking conversion rather than another generic layout/overlap sweep.

The native codec is single-threaded portable C++17 -O3,with explicit little-endian
byte shifts and whole-input validation before destination writes. No vendor ISA,
SIMD or parallel speedup is assumed. The implementation removes Go per-word slice
bounds work;compiler vectorization is not promised. One Cgo call per existing I/O
conversion,including boundary/error handling overhead,not per field value.

## Ownership,validation and unchanged representation

Five bytes encode33..40 meaningful bits in a native uint64 slot,not a different
field or output format. C++ and Go bindings reject wrong extents,overlap,alignment,
invalid bits,padding and values outside the admitted range before changing decode
output or encode bytes. Successful conversion allocates no data buffer or thread
and retains no pointer. Go buffers are pointer-free,synchronously borrowed and
kept alive across Cgo. Errors may allocate diagnostic objects;no free-overhead claim.

An optional per-executor codec pointer uses existing raw/word tiles. Nil callbacks
retain the shared Go reference. Reader still completes its physical read before
conversion;short reads never invoke the codec or mutate destination. Encode failure
cannot reach backing-file WriteAt. Per-executor callbacks are immutable/thread-safe
for independent buffers;read-ahead clones the pointer for correctness,but that
combination is not selected or performance-validated here.

Only direct five-byte fileWordStore conversion inside FFTs selects the candidate.
Prefix/product setup and output's separate byte-view conversions remain Go;this
is not an all-native pipeline or full-client integration. Public client defaults,
field packing,encoded s-bit output and94945/94946 pinned sources are unchanged.
No CLI selection/default is added before measured benefit. Public low-level
DecodeField40/EncodeField40 APIs require liftrs_cpp/cgo,not CUDA.

## Matched measurement

Two separate evidence boundaries:

1. Real64-MiB word tiles (8388608 uint64 values,40 MiB stored bytes),bits34/36,
   Go/C++ decode/encode,three alternating-order trials:24 samples. Both paths include
   validation and conversion;allocation/input construction and output verification
   are outside the timed interval. Full decoded-word equality/encoded SHA checked
   after each sample. Kernels do not predict end-to-end speedup.
2. Go then C++ codec in complete dimension22 s17/five-byte and s18/five-byte
   transforms,CPU-only and GPU-block hybrid,forward/inverse (16 samples). Same
   deterministic input,coalesced reads,1M-native-word tiles/batches,edge512,fused5,
   full clearing,scalar vector layout,synchronous I/O. Independent resident native
   arithmetic oracle and inverse recovery;byte representation checked independently
   by scalar Go codec. Profiled complete time includes file work,validation,Cgo,
   arithmetic,transfers and serialization,not setup/reference generation.

Principal file buffers48 MiB,metadata descriptor fixed-size;no additional data
array,thread pool,GPU memory,transfer,file bytes/calls or recomputation. Error/message
stack/runtime costs are measured,not principal-memory savings. Exact source/input/
output/host/file/GPU/callback equality required. No full-size/native-codec/default
promotion or remote/client architecture change inferred from these bounds.

## Resources,preflight and reproducibility

Unchanged admitted bounded envelope:one H200/one node/4 CPU cores/16 GiB requested
RAM,12 GiB process RSS guard,8 GiB Go soft cap,512 MiB owned GPU cap (context extra),
2 GiB new retained cache,4 GiB scratch,600s numerical+15s profile flush,1200s controller,
1800s scheduler,no requeue. Go1.27.3/GCC14.2/CUDA12.9.1,sm90,warm HPC shared NFS.
Previous matched suites127–151s;native binding tests have180s step allowance and
large codec kernels add a few seconds,with20/30min headroom. Kernel buffers168 MiB,
not retained;two wide-field cases under2 GiB new retained cap (conservative1.5 GiB
including binaries/metadata). Fixture file cap64 MiB admits unchanged48 MiB buffers;
resident oracle/input/heap/context separately constrained by RSS guard.

Ordinary field I/O,codec callback/short-read/error,no-mutation,native I/O and prior
read-ahead checks passed0.013s. New C++ syntax check passed. Native binding unit
checks all33..40-bit widths,257-value odd/tail/boundaries,scalar bytes,inverse,
padding at final slot,range failure,no mutation,nil/empty,extent/bits and alias;
compiled/run inside allocation before numerical work. Two new controller and two
prior padding controller checks passed,including wrong flags/extra host memory/
changed GPU payload. Stateful selector,budget,script syntax,source/path/fresh
namespaces/free-space and exact scheduler admission must pass before submission.

```sh
python3 -B -m unittest discover -s experiments/streaming-native-field-codec -p test_controller.py
python3 -B experiments/streaming-native-field-codec/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-native-field-codec/slurm-%j.log experiments/streaming-native-field-codec/run.sbatch codec-01 --revision <commit>
python3 -B experiments/streaming-native-field-codec/analyze.py
```

Results `runs/codec-01/`;cache `.cache/liftrs/streaming-native-field-codec/codec-01/`.
Raw codec kernels persist in codec-tiles.json before later phases;per-case output,
profiles and useful native/phase logs retained. Bounded actual tile/progress/resource
updates about30–60s in long work. No agent monitoring while jobs run. Independent
source/plugin/payload audit checks complete evidence on completion.

## Decision gate

Require all padding/range/error and complete CPU/GPU output/resource checks first.
Compare full transform times separately from64-MiB kernels;native encode's stronger
whole-input validation may cost an extra pass. Keep Go control and all negative
results if benefits are mixed. A useful gain needs complete integration evidence,
not just moving CPU samples into cgo. Fixed-order full-transform samples and warm
HPC I/O are not statistical/full-size/laptop/SSD/consumer-GPU runtime evidence.
The current native~26h/compact~30h s18 projections remain unchanged until relevant
full measurements;no full-size native-codec or s18 job is authorized here.


## Submitted94975

[Receipt](submission.json),literal source951bd0b754595227be60a9bf5700a7a7049b2466,
1330 build inputs preflighted. Results `runs/codec-01/`,log `slurm-94975.log`,cache
as above. Ordinary I/O/callback/error tests,offline regressions,budget/syntax/C++
syntax/source/path/fresh namespaces/free-space and exact scheduler test-only passed.
Native binding and numerical parity checks delegated to allocation. No monitoring.
Independent GPU-result audit94972 is separate and was not inspected;CPU94945 untouched.
