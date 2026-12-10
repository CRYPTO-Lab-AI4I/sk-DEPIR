# Direct temporary-field transfers to integer word tiles

STREAM-041. **Passed and verified from saved evidence for job 94610.**
[Configuration](run.py), [Slurm wrapper](run.sbatch), [offline regression](test_controller.py),
[reused paired runner](../streaming-field-codec/run.py), [analyzer](analyze.py),
[typed field I/O](../../encoding/liftrs-shared/streaming_field_words.go),
[word-store integration](../../encoding/liftrs-shared/streaming_fft.go),
[boundary/corruption regression](../../encoding/liftrs-shared/streaming_field_words_test.go).
Pinned source `5f9edf46040885915c51eaace53d6f314084e2c0`.
[Receipt](submission.json), [results destination](runs/words-01/),
[Slurm log destination](slurm-94610.log). Destinations may not exist before worker
startup. Host notifier registered outside Git with tools/receipt preflight; no
monitoring or result claim. No new public mode, kernel, ABI or layout.

## Why this follows the verified conversion change

[94603 passed](../streaming-field-codec/report.md#verified-result-94603): s18-width
five-byte storage CPU transform 5.355→4.518 seconds and hybrid 3.271→2.424 seconds,
with identical work, serialized format, I/O and transfers. New profile still shows
word-store conversion, field decoding and allocation/zeroing overhead. The private
field view decodes packed slots into native bytes, which fileWordStore decodes
again into integers; writes reverse both stages. An additional packed byte buffer
is allocated per read/write call. Remove that redundant stage before changing
arithmetic or GPU communication.

## Candidate implementation and invariants

For five-byte private field regions and uint64 tiles only, read/write the serialized
slots through the word store's existing raw staging, directly to/from integers.
Share portable little-endian five-byte primitives with the verified byte codec.
No unsafe casts, host-endian assumptions, new backend or duplicated numerical
executor. Native files, public artifact readers, other field widths and generic
ReaderAt/WriterAt implementations retain their existing paths. Both CPU and
optional CUDA backends benefit through shared storage code; ordinary builds still
need neither CUDA nor Cgo.

Keep logical/native offsets and return counts distinct from five-byte physical
extents. Preserve region bounds, relative slot alignment, physical offset overflow
checks, short read/write rejection, and serialized successful-payload counters.
Validate every padding byte before changing a read destination (the old byte-view
path returned before copying words on error). For 34/36/38-bit values, padding can
occur only in the fifth byte; 40-bit values use every stored bit. Writes validate
and encode the complete tile before touching backing storage; invalid final values
must not mutate earlier backing slots. Partial I/O errors retain the old narrow
counter semantics, not an atomic disk-write guarantee.

No new buffer or disk storage is introduced. This path removes a per-call packed
allocation and the native-byte intermediate pass; transpose/other generic byte
consumers still use the existing byte view. Conservative whole-encoder host plans
remain unchanged because other phases still need conversion scratch. Do not claim
an exact RSS reduction or cost-free overall speedup before paired results. Native
default and explicit optional byte-field mode remain unchanged. Output-tag records
and immutable preprocessing formats are untouched.

## Paired validation and resources

Reuse the prior paired experiment with baseline source
`549e57272cee2025af5a199a89e90df0e867208e` (verified codec change) and current source.
Build both in one HPC allocation using unchanged CUDA source; same three 2^22-point
s15/native/f9 and s18/native-or-byte/f5 cases, CPU and explicit hybrid, forward and
inverse. Keep fixed order baseline→candidate, native controls, full oracle/hash/
inverse checks, exact I/O/callback/transfer/owned-device identity, both source hash
maps, profiles and raw readback seals. Completed baseline/case evidence survives
later failure. No large preprocessing, source download or reference database run.

Add the typed-view I/O test to the shared runner's explicit candidate and ordinary
CGO-disabled check selections; old defaults remain unchanged for the codec study.
Test 34/36/38/40-bit slots, nonzero physical offsets/sibling guards, range and final
padding rejection, unchanged read destination on padding/short read, invalid-write
backing preservation, staging/logical bounds, offset overflow, empty transfers and
serialized read/write counters. Existing byte codec/view/capacity and callback
regressions stay active. No redundant GPU sanitizer or broad arithmetic suite.

Existing small allocation: one H200, four cores, 16 GiB requested RAM / 12 GiB
process RSS guard / 8 GiB Go soft cap; 512 MiB owned device cap (driver/context
extra); 2 GiB new retained cache / 4 GiB scratch; 600-second numerical suite per
version plus 15-second profile flush grace / 1200-second controller / 1800-second
scheduler. Raw retention ≤1280 MiB plus 256 MiB binaries/metadata allowance.
Previous paired controller took 198.953 seconds and worker RSS ≤378.344 MiB; same
numerical work leaves headroom. New compile/boundary checks run in the allocation.
No increased budget, larger full-s15 limits or full s18 admission assumed.

Times include complete bounded transforms, not isolated field-codec instructions;
callback clocks are nested. Warm profiled HPC NFS, native shared oracle, one forward
and inverse per version/backend. This is not statistical/unprofiled/SSD/laptop
latency, true physical peak memory, full global36 geometry or an s18 database ETA.

```sh
python3 -B -m unittest discover -s experiments/streaming-field-codec -p test_controller.py
python3 -B -m unittest discover -s experiments/streaming-field-words -p test_controller.py
python3 -B experiments/streaming-field-words/run.py --check
bash -n experiments/streaming-field-words/run.sbatch
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-field-words/slurm-%j.log \
 experiments/streaming-field-words/run.sbatch words-01 --revision <commit>
```

Offline selector/source/budget and paired-evidence regressions, Python/shell syntax,
Go formatting/parser, report links and diff check passed. Go compilation, new I/O
boundary tests, ordinary CPU checks and paired numerical performance remain unrun
before allocation. After terminal notice verify both pinned sources, raw data,
profiles/guards/identical work, update primary reference, then retain/revise using
measured complete costs before another full database or more complex GPU work.


## Verified result 94610

[Analysis](runs/words-01/analysis.json), [results](runs/words-01/results.json),
[baseline profile](runs/words-01/baseline-profile.log),
[candidate profile](runs/words-01/candidate-profile.log), [receipt](submission.json).
Candidate `5f9edf46040885915c51eaace53d6f314084e2c0`, baseline
`549e57272cee2025af5a199a89e90df0e867208e`.
Command: `python3 -B experiments/streaming-field-words/analyze.py`.
Both source maps (1206/1199 files), all 48 raw payload hashes, 24 bounded transforms,
exact outputs/file/callback/transfer/owned-device identities, typed-field boundary/
padding/write-preservation/counter tests, profiles and ordinary CGO-disabled
checks passed; all commands zero/no guards. Controller 182.778 seconds; sampled
worker RSS 401.699 MiB baseline /399.918 MiB candidate. Conservative memory plans
and storage format remain unchanged. Retain the checked direct-transfer path.

Means pool one forward and one inverse, not repeated latency trials:

| Case | CPU baseline→candidate | Hybrid baseline→candidate |
|---|---|---|
| s15 native control |2.751→2.768 seconds |0.912→0.896 seconds |
| s18 native control |3.878→3.913 seconds |1.724→1.761 seconds |
| s18 five-byte fields |4.429→3.781 seconds (14.6% lower) |2.333→1.644 seconds (29.5% lower) |

Native controls differ at most about 2.2%. Packed candidate is near native speed
in this bounded geometry; do not adopt byte packing as a faster global default
from one fixed-order pair. It remains optional, with earlier wider trade-offs.
These are complete 2^22-point transforms on warm profiled HPC NFS, not full s18
encoding/statistical/laptop/SSD/physical-peak evidence; native oracle is shared.
Existing files/profiles/preprocessing remain retained. Do not multiply percentages
across different jobs to claim a measured complete encoding speedup.

Next [GPU Taylor target-only return](../streaming-taylor-return/report.md) removes
unnecessary D2H copies of read-only source windows, preserving upload/kernel/
file/allocation work. Update transfer methodology and pair separate old/new CUDA
plugins. After that bounded gate, return to full s15 integration rather than
continuing small component tuning. Full CPU s15/full streaming s16–18 remain unrun.
