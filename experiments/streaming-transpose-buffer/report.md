# Reuse of compact transpose conversion buffers

STREAM-125, December18,2026 UTC. **Verified97098**; correctness and allocation savings pass; runtime remains mixed.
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

## Verified result97098

[Receipt](submission.json), [results](runs/buffer-01/results.json),
[analysis](runs/buffer-01/analysis.json), [all16 cases](runs/buffer-01/cases.json),
[Slurm log](slurm-97098.log). Source `96c71cb9a81315297dba3cd55f9f6e57deb56b53`.
All coefficient/oracle/hash/codec/I/O/device/cache controls and exact factory-policy
substitution proofs pass.1581 frozen source inputs/48 payloads verified;22 commands
exit0, no guards. Controller363.931 seconds. Owned GPU14.138 MiB plus context;
retained raw payload601.600 MiB. HPC4 CPU cores/one H200/16 GiB requested RAM.

| Field / backend / cache | Per-transfer allocation: runtime | Reused buffer: runtime | Cumulative Go allocation before→after |
|---|---|---|---|
|s17 / cpu / 0% |12.429 seconds |12.611 seconds |496.53→90.55 MiB |
|s17 / cuda / 0% |9.677 seconds |9.831 seconds |496.49→90.52 MiB |
|s17 / cpu / 30% |12.011 seconds |12.082 seconds |502.67→96.71 MiB |
|s17 / cuda / 30% |6.842 seconds |6.837 seconds |502.48→96.50 MiB |
|s18 / cpu / 0% |13.222 seconds |12.330 seconds |496.53→90.55 MiB |
|s18 / cuda / 0% |12.153 seconds |9.762 seconds |496.50→90.53 MiB |
|s18 / cpu / 16% |12.167 seconds |12.292 seconds |499.84→93.85 MiB |
|s18 / cuda / 16% |8.263 seconds |8.298 seconds |499.68→93.71 MiB |

Go allocated bytes fall81–82% on both backends, about406 MiB per measured coefficient
operation; allocation counts also fall sharply. **These are cumulative bytes, not
peak RAM savings.** Sampled numerical process-group RSS rises455.012→477.230 MiB;
maximum command RSS662.578 MiB(build). The same admitted principal footprint and
I/O are retained, but this run does not demonstrate lower actual RSS.

CPU complete time changes range6.75% lower to1.46% higher; GPU ranges19.68% lower to
1.59% higher. The largest apparent GPU gain accompanies an unusually slow baseline
transpose; fixed-order NFS/cache variation prevents attributing it to buffer reuse.
Do not price a full-encoding speedup. Retain the source-confirmed allocation reuse
without a larger buffer/admission cap; native storage/workspace paths and field
validation remain unchanged. CPU/GPU correctness is established, not a full-size
runtime or total-memory bound.

Next [same-code shared/local workspace comparison](../streaming-workspace-filesystem/report.md)
checks the storage environment before further loop work. Client work files are
intended to be local; current HPC anchors use shared NFS. Keep97080 complete forecasts
unchanged until applicable phase/geometry/environment evidence supports another
explicit scenario. Reusable caches and all profiles remain retained.
