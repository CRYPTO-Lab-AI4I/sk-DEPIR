# Reuse of compact transpose conversion buffers

STREAM-125, December18,2026 UTC. Implemented; paired CPU/GPU job **97098 submitted**.
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller checks](test_controller.py),
[shared field transfers](../../encoding/liftrs-shared/streaming_fields.go),
[transpose lifetimes](../../encoding/liftrs-shared/streaming_inplace.go),
[field/error tests](../../encoding/liftrs-shared/streaming_fields_buffer_test.go).

## Evidence and implementation

[Storage diagnostic97094](../streaming-transpose-storage/report.md#verified-result97094)
passes all16 cases/64 passes and persisted coordinate/I/O/clock proofs. Compact
five-byte storage allocates roughly320 MiB more temporary data per forward/inverse
pair than native storage in the measured shapes. Source inspection confirms one
serialized conversion buffer allocated per row read/write. Read/write costs dominate
many compact cases; larger tiles change I/O behavior but would add tile RAM.

Reuse **one serialized conversion buffer within each tile phase or row-shuffle
phase** instead. The buffer is exactly the largest existing transfer in that phase:
a tile row, a complete square when the contiguous shortcut applies, or one shuffle
row. It has the same maximum size as a previous single transfer's temporary buffer.
Tile conversion storage is not retained through the row-shuffle lifetime. Existing
FFT admission already reserves conversion storage; no host/device/disk cap increases.
Actual sampled RSS and cumulative allocated bytes remain separate measurements.

The field view now offers private buffered transfer helpers. Nil retains the
allocating behavior, so ordinary callers remain supported. Buffered and allocating
paths share the **same padding/range/alignment/short-I/O and field checks** and
physical offset calculation. A supplied buffer is synchronous, disjoint from the
native data and never retained. The whole source is encoded/validated before a
backing write; invalid values cannot partially update the file. Native storage and
native-word workspaces bypass compact conversion as before.

Both CPU-only and GPU-assisted encoding use this shared transpose. No new public
flag, numerical algorithm, field representation, output padding, I/O call, transform,
file extent, GPU transfer or vendor dependency is introduced. This is allocation
reuse within the existing maximum-transfer footprint, not a slower memory-saving
mode. Fewer allocations are expected; complete runtime benefit is **unknown** until
measured. Keep current complete forecasts unchanged. No larger tile is selected.

## Paired validation

Use the existing same-allocation four-worker clmul/union/native-codec scalar path,
real fields17/18, full2^22/prefix2^21 bounded coefficient operator, zero and30%/16%
serialized cache. CPU and GPU give eight cases per implementation. All five FFTs
and final flush/fsync are timed; setup, oracle and hashes are outside. Profiles
include fixture/reference work. Check all coefficients against independent Go
convolution and the other implementation; preserve exact logical I/O, cache/device
ownership, actual codec call and ordinary canonical output/recovery checks.

The baseline changes exactly the scratch factory's allocation statement to return
nil in a frozen source snapshot. It therefore allocates per transfer as before,
using identical buffered-helper validation and the same blocked local transpose.
The candidate restores the frozen factory. Save full source bytes and hashes and
reconstruct the substitution from Git in the analyzer. No runtime global hook or
new legacy production implementation is introduced. Record total Go allocated
bytes/counts around each complete coefficient operation, outside its timing clock.
These include bounded logging but exclude fixture setup/oracle/hash and native C++
allocations. Do not equate cumulative allocation with peak RSS or reserved memory.

Local regressions cover narrow/full-width/five-byte storage, reused dirty buffers,
undersized staging, extent/alignment errors, padding rejection and invalid-value
rejection **without backing mutation**. Whole-square and row-tile transposes include
rectangular shuffle/inverse and serialized cache. Both ordinary Go and native CPU
checks run; admitted allocation supplies GPU validation. The inherited launcher
saves cases/profiles and progress before later phases, with all resource guards.

## Resources and reproduction

HPC: **four CPU cores, one H200,16 GiB requested RAM**,12 GiB process RSS guard,
8 GiB Go soft cap,512 MiB owned GPU cap(context extra),2 GiB new retained/4 GiB
scratch,1200-second controller/1800-second scheduler,no requeue. This is within
existing admission. Matched two-mode97090 took369 seconds including build/check/
profile work and retained601.600 MiB payload. Expect6–10 minutes after allocation,
not a bound;450-second numerical deadlines per mode remain active. Keep source,
binary/plugin seals, profiles and reusable data outside Git with checksums.

Fixed-order warm HPC NFS and bounded geometry remain limitations. Retain all
regressions; neither allocated-byte savings nor a component speedup establishes
full s18/consumer performance. Future cost-model credit needs applicable phase
and cache geometry; no complete database run is needed for this immediate decision.

```sh
python3 -B -m unittest discover -s experiments/streaming-transpose-buffer -p test_controller.py
python3 -B experiments/streaming-transpose-buffer/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-transpose-buffer/slurm-%j.log experiments/streaming-transpose-buffer/run.sbatch buffer-01 --revision <full-commit>
python3 -B experiments/streaming-transpose-buffer/analyze.py
```

Expected results: `runs/buffer-01/`; reusable binary/payload cache:
`.cache/liftrs/streaming-transpose-buffer/buffer-01/`.
[Local preflight](local-preflight.json) records exact CPU/ordinary commands and
source hashes. Submit then yield with ignored notifier; no job monitoring.

## Submission97098

[Receipt](submission.json), [frozen-source preflight](submission-preflight.json).
Source `96c71cb9a81315297dba3cd55f9f6e57deb56b53`.
Results: `runs/buffer-01/`; log: `slurm-97098.log`.
Frozen ordinary Go field/padding/buffer/inverse/file tests passed before submission.
Resources remain the admitted four cores/one H200/16 GiB host and guards above.
Ignored completion notifier registered; no scheduler/log monitoring or result claim.
