# Byte-packed temporary field storage with shared native arithmetic

STREAM-032. **94478 passed; saved evidence verified.**
[Runner](run.py), [Slurm wrapper](run.sbatch),
[field codec/view](../../encoding/liftrs-shared/streaming_fields.go),
[region contract](../../encoding/liftrs-shared/streaming_regions.go),
[tests](../../encoding/liftrs-shared/streaming_fields_test.go),
[preceding record-only measurement](../streaming-byte-records/report.md#verified-result-94477).
Pinned source `7cd4cfcf27014364ae7aadca97bcbec6634c32ab`.
[Receipt](submission.json), [results destination](runs/fields-01/),
[Slurm log destination](slurm-94478.log). Destinations may not exist before the
worker starts. Local completion notifier registered outside Git; no agent polling.

## Implementation and selection

Use `pir-encode -config recipe.json -disk-mode reuse -record-packing byte
-field-packing byte` on one command line, or library
`StreamingClientOptions.FieldPacking="byte"`. Native/empty remains the default;
byte fields require explicit reuse and can be combined with either record layout.
Record byte packing is needed as well to reduce the complete output peak.

A shared file-region view presents native byte addresses and 32/64-bit slots to
the existing Taylor/vector/product/transposition schedule, while serializing each
extension value in ceil(2s/8) bytes. Arithmetic callbacks, immutable online.bin
layout and tight final output do not change. Both CPU and CUDA use this view;
no second arithmetic implementation is added. Native mode bypasses conversion.

The region offset is physical but its accessible length and API offsets are
logical native bytes. Admit physical extents and check sibling aliases using
serialized lengths; require slot alignment at the view boundary. Validate every
value and all padding bits. Encode a whole bounded tile before writing its backing,
so a range error cannot partially serialize that tile. Private computation failures
remain partial work, never numerical checkpoints or publishable output.

Prefix siblings are laid out with compact physical offsets. Promotion, full
transforms, pointwise products, unaligned native spectrum sections and consuming
output all share the adapter. Spectrum/preprocessed P and packed plaintext keep
original formats and immutable checks. Default zero options are omitted from
JSON to preserve old source-binding bytes; explicit modes remain bound to recovery.

## Costs and projected capacity

| s | Native reuse work | Byte records only | Byte fields + byte records |
|---|---|---|---|
|16 |32 GiB |20 GiB projected |20 GiB projected |
|17 |128 GiB |128 GiB projected |80 GiB projected |
|18 |512 GiB |512 GiB projected |384 GiB projected |

With b=12, full work is max(field slot, record slot) × N; field slots are 4/5/5
bytes at s16/17/18 and record slots 5/5/6. These are models, not measured large
encoding support. At s10, byte records/native fields measured4 MiB in94477;
packing its 20-bit temporary fields projects3 MiB. Source cache, original packed
input, final output and metadata remain conservatively additive in public plans.

Conversion costs are explicit: pack/unpack, validation and allocations on each
bounded view I/O, plus the existing native-byte/word decoding. This first adapter
prioritizes shared logic and correctness; it is not assumed to be the fastest
codec. One extra native tile is reserved for conversion (FFT 5 tiles instead of 4),
with row flags/Taylor staging and backend/runtime overhead accounted separately.
A 4 MiB tile increases the complete s10 principal host ledger by 4 MiB, from about
24.237 to 28.237 MiB; RSS/driver/heap are additional and measured per process group.
Native queues and decoded arithmetic arrays are not compacted in RAM. Device
payload and transfer representation remain native and unchanged.

Logical calls still count API I/O; successful byte counters now count serialized
payload at the private-view boundary, plus unchanged source bytes, not native
bytes returned by decoding. NFS metadata/truncation/snapshot/physical block costs
are not included in payload counters. Partial-error byte counts are diagnostic,
not an exact physical traffic trace. Profile and total latency must include codec
work, allocations, setup, source verification and sink fsync at their stated scopes.

## Existing-budget validation

Unchanged HPC: 1 H200, 4 CPU cores, 16 GiB requested RAM / 12 GiB process RSS guard /
8 GiB Go soft cap; 512 MiB aggregate owned-device cap; 2 GiB new retained cache /
4 GiB scratch; 20-minute controller / 30-minute scheduler. No resource increase.
Preflight paths, immutable inputs, working directory and builds in the allocation.
Reuse established runner/guard/module/snapshot patterns and timestamped bounded
progress. Preserve every completed case/profile before subsequent phases.

Complete s10 CPU/CUDA native-field/byte-field/byte-field/native-field ordering at
unchanged native tile/fusion, byte records and records per chunk. Reuse retained
94084 independent-Go input/oracle/profile with pinned hashes; no preprocessing or
reference recomputation. Fresh and CGO-disabled recovery must match canonical hash.
Compare full CLI, setup/verification/encoding/output time, sampled process RSS,
owned GPU/host ledger, logical serialized I/O and peak file extents. Two profiled
warm NFS trials per setting are diagnostic, not an unprofiled/SSD baseline.

Additional checks: pure codecs 4–40 bits, overflow/padding/alignment and physical
region adjacency/overlap/guards; small scalar-Horner FFTs and scalar prefix/product
oracles at native32/64-bit widths; unaligned native spectrum with compact work;
genuine s4/s6 complete CPU/CUDA and managed recovery; wide s18-field square and
rectangular forward/inverse transforms on 16384/32768 values; ordinary builds,
CLI dry-run and allocation-free s16–18 capacity. These are not full s18 encodings.
No sanitizer/dense mode/physical peak/secret permutation/remote adapter added.

```sh
python3 -B experiments/streaming-byte-fields/run.py --check
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-byte-fields/slurm-%j.log \
 experiments/streaming-byte-fields/run.sbatch fields-01 --revision <commit>
```

Shared historical/new-disk CLI schedule regressions and budget preflight passed;
Go formatting, wrapper syntax and `git diff --check` passed. The new field-view integration/runtime subsequently passed94478, recorded below. After completion verify receipt/source/hashes,
case oracles, profiles, guards and counters, update primary reference before any
larger workload or dense-mode decision. Defaults and prior caches remain intact.

## Verified result 94478

[Raw results](runs/fields-01/results.json), [CLI cases](runs/fields-01/cases.json),
[genuine/wide cases](runs/fields-01/field-cases.json),
[analysis](runs/fields-01/analysis.json), [analysis script](analyze.py),
[validation log](runs/fields-01/validation.log), [ordinary builds](runs/fields-01/ordinary.log),
[profile](runs/fields-01/fields.pprof), [profile summary](runs/fields-01/fields-profile.log).
Per-case recipes, native progress logs and fresh/recovery JSON/profiles are retained.

Receipt/source/commands/guards match. All136 payload hashes independently verified.
Eight complete s10 CPU/CUDA encodings and ordinary recoveries, eight genuine s4/s6
samples and sixteen wide s18-field forward/inverse CPU/CUDA transform samples match
their oracles. Scalar Horner/prefix/product, unaligned native spectrum, serialized
product-byte counters, physical region guards/overlap, invalid padding/overflow,
legacy JSON, public CPU and managed recovery checks passed. No sanitizer requested.

| s10 setting (byte records throughout) | Mean encoding (2 trials) | Mean CLI | Sampled process-group RSS (two trials) | Principal host plan | Owned GPU | Work + growing output |
|---|---|---|---|---|---|---|
| Native fields CPU |5.408 seconds |5.476 seconds |54.707 /53.086 MiB |24.237 MiB |0 MiB |4 MiB |
| Byte fields CPU |6.265 seconds |6.306 seconds |55.227 /69.309 MiB |28.237 MiB |0 MiB |3 MiB |
| Native fields GPU |4.366 seconds |5.731 seconds |180.848 /180.289 MiB |24.237 MiB |12.093 MiB |4 MiB |
| Byte fields GPU |5.305 seconds |6.665 seconds |189.727 /182.500 MiB |28.237 MiB |12.093 MiB |3 MiB |

Byte fields reduce work another 25% and serialized aggregate traffic
219052488→169098488 bytes (22.80%), but profiled mean encoding grows 15.85% CPU /
21.52% GPU. Principal host reserve grows 4 MiB as planned; sampled RSS is not a
strict peak and includes runtime/heap/context. Coefficient stages grow CPU about
1.364→2.114 seconds / GPU 0.434→1.180 seconds. This is measured conversion cost on
this HPC NFS workload, not a full-size or laptop/SSD penalty estimate. No new mode
is automatically selected. Controller elapsed 167.943 seconds.

Output still costs roughly4 seconds, so next test the existing explicit chunk
setting before investing in denser bits. At s10, native bucket queues 4→32 KiB
reduce full output chunks 2048→256 with 1→8 MiB total queues. The FFT still dominates
the admitted phase maximum; retained heap/RSS may increase and must be measured.
No arithmetic/storage-kernel rewrite or resource-budget increase is needed.
Full s16–18 streaming/runtime/physical allocation remain unmeasured; byte-mode
capacity 20/80/384 GiB remains a projection, dense18/78/336 GiB remains a design.
