# Bounded coefficient-phase diagnostics at s15 and s18 field widths

STREAM-039. **Passed and verified from saved evidence for job 94581.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [offline evidence checks](test_controller.py),
[test-only callback clocks and worker](../../encoding/liftrs-shared/streaming_coefficient_profile_test.go),
[reused file FFT/oracle fixture](../../encoding/liftrs-shared/streaming_fft_cuda_test.go),
[shared guarded controller](../streaming-batch-cpu/run.py).
Producing source `a0c0e213fd3c43d21f02a1ceb37f5ff42100ca97`.
[Receipt](submission.json), [results destination](runs/profile-01/),
[Slurm log destination](slurm-94581.log). Destinations may not exist before the
worker starts. Ignored local notifier registered; no agent monitoring.
No new production arithmetic,
GPU ABI, default, storage algorithm or protocol behavior is introduced.

## Evidence motivating the measurement

[Complete s15 job 94536 passed](../streaming-disk-s15-gpu/report.md#verified-result-94536):
1040.193 seconds encoding, including 865.929 seconds coefficient construction,
174.264 seconds output. Its overlapping Taylor phase took 571.722 seconds.
The profile also shows file I/O, vector rearrangement and native work, but aggregate
CPU samples and unresolved native symbols do not establish wall-time shares.
In the current hybrid executor, fused local Taylor blocks run on CPU; high
Taylor windows and vectors use CUDA. Measure these separately before selecting
a GPU-fused implementation, copy optimization or pass-schedule change.

The user approved this representative-width follow-up. Stay within the existing
small-validation allocation rather than reuse the larger full-s15 disk/deadline
allowance: HPC one H200, four cores, 16 GiB requested host RAM, 12 GiB process RSS
guard, 8 GiB Go soft cap, 512 MiB aggregate owned-device cap (context/driver extra),
2 GiB new retained cache, 4 GiB scratch, 10-minute worker, 20-minute controller and
30-minute scheduler. Shared NFS, Go 1.27.3/GCC 14.2/CUDA 12.9.1, sm90. No full-size
s18 allocation or additional node is authorized by this bounded measurement.

## Workload and resource preflight

Three 2^22-point subdomains, CPU then explicit CPU-fused/CUDA-window-vector hybrid,
forward and inverse. Same deterministic bounded input/resident native CPU oracle,
full-byte forward comparison and inverse round trip. Field widths are genuine
30/36-bit extension arithmetic. This is not a full s15 or s18 transform: global
geometry, stage counts and source dependencies differ from dimensions 30/36.

| Case | Native/stored value bytes | Tile | Fused levels | Planned file-executor host buffers |
|---|---|---|---|---|
| s15 native |4 / 4 |4 MiB |9 |16 MiB |
| s18 native |8 / 8 |8 MiB |5 |32 MiB |
| s18 byte fields |8 / 5 |8 MiB |5 |40 MiB |

All use in-place transforms, packed Taylor source reads and transpose edge 512.
The explicit fixture host cap is 64 MiB, not the process-RAM allocation; oracle,
input/output arrays, native scratch/metadata, heap and CUDA context are extra.
The packed case adds one 8 MiB conversion tile and encoding/decoding work while
reducing field-file payload by 37.5%; its latency penalty is measured, not assumed
free. It is an optional representation needed to reduce larger work-file capacity.
Native arithmetic/immutable artifact representation stay unchanged.

The tile matches neither the full s15 64 MiB tile nor the future global s18
geometry. s15/s18 fusion differs intentionally to reflect the candidate schedules;
this is not an isolated field-width comparison or a direct throughput-based s18
ETA. The matched s18 native/byte pair isolates storage representation within this
bounded schedule. Fixed-order warm profiled NFS results are diagnostic, not
statistical latency estimates or laptop/SSD measurements.

Conservative raw retention is at most 640 MiB: eight native-sized files for each
case, though in-place scratch files can be empty and packed work files smaller.
With a 256 MiB binary/metadata allowance it stays below the existing 2 GiB cap.
Oracle/fixture arrays are hundreds of MiB, comfortably below the 12 GiB guard.
Existing 2^20 wide tests and complete s15 measurements support a 10-minute suite
budget with build/controller headroom. There is no sanitizer rerun or redundant
small arithmetic suite; unchanged kernels already have independent small/Horner
and wide references. Any failed case remains a failure, with earlier cases saved.

## Timing and checks

Test-only wrappers measure each synchronous vectors/window/CPU-fused-block call:
call count, passed words and elapsed wall time. GPU callback clocks include
binding, transfers, synchronization and device execution, not just kernels. CPU
block clocks include existing native dispatch/validation. They exclude caller
file I/O and vector-layout packing. These times are nested within existing FFT
phase clocks and must not be added to them. Difference from a surrounding phase
is not pure disk time; allocation, packing and other orchestration also contribute.
Wrappers add two clock reads and constant-sized accounting per callback; overhead
is uncalibrated and included. Only this diagnostic opts in; historical samples
and the production path have no callback instrumentation change.

A focused fake-callback regression runs first in the allocation, checking mutation,
error/argument preservation, counts and independent/resettable snapshots. It uses
no GPU. Each completed numerical case is immediately saved before later cases.
The controller verifies sample coverage/hashes, callback counts, matched CPU/GPU
file traffic and device-transfer identities, independently hashes retained files,
and keeps profiles plus timestamped bounded phase/native work/resource logs.
No source code preprocessing or database reference encoding is rerun.

Reproduction:

```sh
python3 -B -m unittest discover -s experiments/streaming-coefficient-profile -p test_controller.py
python3 -B experiments/streaming-coefficient-profile/run.py --check
bash -n experiments/streaming-coefficient-profile/run.sbatch
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-coefficient-profile/slurm-%j.log \
 experiments/streaming-coefficient-profile/run.sbatch profile-01 --revision <commit>
```

Offline budget/evidence regressions reject missing samples/callbacks, wrong hashes,
wrong transfer/call counts and device-cap breaches. Python syntax, shell syntax,
Go formatting/parser and diff checks pass. Go compilation, focused wrapper check
and numerical execution are deliberately first in the admitted allocation and
remain unrun before submission; no source-level check is claimed as a GPU pass.

After terminal notice verify receipt/source/hashes/guards/profiles/cases, update
the primary reference, then optimize the dominant measured coefficient operation.
Disclose any host/device/transfer/disk/setup/runtime trade-off. Keep faster fitting
defaults and optional slower storage modes; full s18 runtime remains unknown.


## Verified result 94581

[Analyzer](analyze.py), [saved analysis](runs/profile-01/analysis.json),
[results](runs/profile-01/results.json), [samples](runs/profile-01/cases.json),
[profile](runs/profile-01/profile.log), [receipt](submission.json).
Pinned source `a0c0e213fd3c43d21f02a1ceb37f5ff42100ca97`.
Command: `python3 -B experiments/streaming-coefficient-profile/analyze.py`.
All 1194 source-file hashes, 24 retained payload hashes, callback/transfer/file
identities, full-byte oracles/inverse checks, instrumentation regression, profiles
and command guards passed. Controller 124.510 seconds; numerical suite 48.100
seconds; sampled worker RSS 375.805 MiB. No guard triggered. Profiles/raw files
retained; no original cache deleted. Completion notification delivered after the
sandbox launch was corrected, not an experiment failure.

The following means pool one forward and one inverse; they are descriptive
summaries, not repeated-trial latency estimates. All use 2^22 values on warm HPC NFS.

| Case | CPU complete transform | Hybrid complete transform | Hybrid CPU fused blocks | Hybrid GPU windows | Hybrid GPU vectors | Serialized I/O per direction |
|---|---|---|---|---|---|---|
| s15 native |2.846 seconds |0.948 seconds |0.406 seconds |0.105 seconds |0.019 seconds |402636800 bytes |
| s18 native |4.117 seconds |1.853 seconds |0.214 seconds |0.430 seconds |0.027 seconds |1744732160 bytes |
| s18 five-byte fields |5.562 seconds |3.509 seconds |0.231 seconds |0.517 seconds |0.028 seconds |1090457600 bytes |

s18 byte views reduce serialized file volume 37.5%, with identical file calls,
callback counts/words and GPU transfer bytes (1878458368 bytes each direction).
CPU complete time grows 35.1%, hybrid 89.3%. These packed/native comparisons use
matched geometry/fusion; s15/s18 use different fusion and are not an isolated width
comparison. Owned device buffers 8.410 MiB at s15 /19.069 MiB at s18, driver/context
extra. Packed file-executor buffers grow 32→40 MiB; field files shrink 8→5 bytes/value.

In the native s18 hybrid, CPU fused blocks occupy about 11.6% of measured complete
time; even removing them entirely could only improve this sample about 13%.
They are more significant in s15 (42.8%), so do not generalize one geometry to
all sizes. Wide GPU windows and surrounding file/conversion work remain material.
The profile directly identifies fieldByteLayout encode/decode CPU work. Choose
[shared five-byte conversion optimization](../streaming-field-codec/report.md)
first: preserve format, allocations, validations and kernels; compare old/current
complete CPU/hybrid transforms in one allocation. No promise of a full-size
speedup or narrowed s18 ETA. Full database encodings s16–18 remain unrun.


The shared diagnostic verifier now accepts explicit`read_mode='coalesced'` for
the [current-batch source comparison](../streaming-taylor-sources/report.md). It
checks exact extra staging and read-mode metadata; default packed/missing-zero
legacy metadata remain compatible. This changes validation coverage, not saved
measurements or arithmetic. Current/legacy and malformed-extra-buffer tests pass.


For the [GPU fused-block comparison](../streaming-gpu-blocks/report.md),the shared
verifier accepts explicit`gpu_blocks=True`. Only hybrid samples then use the
`GPU_fused_blocks` callback label and include its complete upload/download words
and API calls. CPU controls retain their original label/work. Historical default
CPU profiling/counters remain compatible; saved data are unchanged. Extra-transfer
and wrong-label/malformed-evidence regressions pass.
