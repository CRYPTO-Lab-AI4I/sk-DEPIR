# Byte-packed temporary records, independent of arithmetic width

STREAM-031. **94477 passed; saved evidence verified.**
[Runner](run.py), [Slurm wrapper](run.sbatch),
[record codec](../../encoding/liftrs-shared/streaming_records.go),
[consuming output](../../encoding/liftrs-shared/streaming_consuming.go),
[codec/capacity tests](../../encoding/liftrs-shared/streaming_records_test.go),
[preceding measurement](../streaming-disk-scale/report.md#verified-result-94476).
Pinned source `85ef650aec8f6ed3b2f8b152dcb8cded0d629e17`.
[Receipt](submission.json), [results destination](runs/records-01/),
[Slurm log destination](slurm-94477.log). Destinations may not exist before the
worker starts. Local completion notifier registered outside Git; no agent polling.

## Choice and invariant

Select `pir-encode -config recipe.json -disk-mode reuse -record-packing byte`,
or set `StreamingClientOptions.Output.RecordPacking="byte"` with `DiskMode="reuse"`.
Empty/native retains 8-byte temporary tags; standard disk mode stays the default.
Byte packing requires consuming bucket output; it does not change arithmetic,
verified preprocessing, native/CUDA callback selection or final tightly packed output.

A full temporary tag has s value bits and 2s position bits. Its high b coordinate
bits are common to its bucket. Store that prefix once in the chunk index and
serialize only the remaining 3s-b bits, rounded up to bytes. Hash the original
full 64-bit tags **before** encoding; reconstruct the prefix and reject nonzero
padding before verifying the full-tag digest. Tail relocations verify the same
original digest, preserve encoded payload and stable owner/bucket identity.
Range/count/duplicate/missing/parity/source/sink checks remain; no numerical
restart or external source delegation is introduced.

Use the existing uncompressed per-bucket queues in RAM. `BucketBytes` therefore
keeps the same number of records/chunks as native mode, avoiding an accidental
comparison of packing plus fewer truncates. The node including bucket ID occupies
56 bytes, plus 8 bytes per slot owner (within the existing 64-byte index allowance).
One encoded chunk during tagging and two native-size chunk buffers during decoding
fit the conservative phase ledger; allocator/heap/context headroom remains extra.
No domain-sized bitmap or extra transforms/products are added.

## What capacity can improve, and what cannot yet

Only temporary canonical records are packed in this step. Extension-field files
stay in native 4/8-byte slots. With b=12, disk records use 5/5/6 bytes at s16/17/18.
Overall working peak is the maximum of the field file and record log:

| s | Native reuse work | Byte suffixes only, native fields | Later byte fields + suffixes |
|---|---|---|---|
| 16 | 32 GiB | 20 GiB projected | 20 GiB projected |
| 17 | 128 GiB | 128 GiB projected | 80 GiB projected |
| 18 | 512 GiB | 512 GiB projected | 384 GiB projected |

At s10/b=8, the record log projects 8→3 MiB and whole work 8→4 MiB; field storage
becomes the peak. Local final-output/cache/input headroom is conservatively added
by the public planner. None of these full-size figures is measured support.

Runtime trade-off: encode/decode/masking and reconstructed full-tag SHA cost CPU;
fewer stored bytes reduce payload I/O but do not reduce chunk/truncate counts.
RAM queues stay native, so no queue-RAM saving is claimed. At the proposed s18
4096-bucket/32768-record setting that means 1 GiB queues, 128 MiB index and 64 MiB
bucket values, plus phase tiles/metadata/runtime; the earlier 768 MiB packed-RAM
queue projection is not implemented by this isolated codec. 94476 showed output
ordering dominating reuse mode; packing might not fix that latency. Measure it,
keep explicit selection and native defaults, then address chunk I/O separately
if needed. Byte-aligned field storage is a subsequent codec/integration step;
dense bits remain later and cannot be adopted using unmeasured runtime assumptions.

## Admitted measurement

Unchanged HPC validation allocation: 1 H200, 4 CPU cores, 16 GiB requested RAM /
12 GiB process RSS guard / 8 GiB Go soft cap; 512 MiB aggregate owned-device cap;
2 GiB new retained cache / 4 GiB scratch; 20-minute controller / 30-minute scheduler.
Reuse established module/guard/build/snapshot/logging patterns. No s14 or larger run.

Complete s10 CPU/CUDA native-a/byte-a/byte-b/native-b schedule at unchanged tile,
fusion, bucket count and 512 records/chunk, using retained 94084 independent-Go
input/oracle/profile with pinned hashes. No preprocessing/reference recomputation.
Fresh and ordinary-build recovery paths must match canonical hash/source bindings.
Compare full CLI, setup/verification/encoding/output time, sampled process RSS,
owned GPU/host ledgers, logical I/O and peak file extents. Profile every run; two
samples are a warm profiled NFS diagnostic, not an unprofiled/SSD baseline.

Additionally run s4/s6 genuine native/byte CPU/CUDA cases, pure codec edge cases
through s20, wrong prefix/nonzero padding, duplicate/checksum/short-sink failures,
allocation-free s16–18 plans, ordinary builds and CLI dry-run. Small scalar/native
and managed completed-output recovery references stay available. Save completed
cases before later phases, retain all input/output/profile data outside Git with
hashes. No CUDA sanitizer, full-size encoding, physical peak or secret permutation.

```sh
python3 -B experiments/streaming-byte-records/run.py --check
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-byte-records/slurm-%j.log \
 experiments/streaming-byte-records/run.sbatch records-01 --revision <commit>
```

The shared historical/new-disk CLI schedule regressions and budget preflight pass.
Go formatting, wrapper syntax and `git diff --check` pass. Native/byte codec integration and matched small runtime subsequently passed
94477, recorded below. Capacity estimates authorize no larger job.

## Verified result 94477

[Raw results](runs/records-01/results.json), [CLI cases](runs/records-01/cases.json),
[genuine small cases](runs/records-01/record-cases.json),
[analysis](runs/records-01/analysis.json), [analysis script](analyze.py),
[validation log](runs/records-01/validation.log), [ordinary builds](runs/records-01/ordinary.log),
[profile](runs/records-01/records.pprof), [profile summary](runs/records-01/records-profile.log).
Per-case recipes, native progress logs and fresh/recovery profiles/JSON are retained.

Receipt and source revision match; all commands passed without guards. Independently
verified all 104 retained payload hashes. Eight complete s10 encodings and ordinary
recoveries plus eight genuine s4/s6 native/byte CPU/CUDA samples match their oracles.
Codec boundary/padding/prefix binding, coverage/checksum/failing sink, capacity,
legacy JSON, public CPU and managed recovery checks passed. No sanitizer requested.

| s10 setting | Mean encoding (2 trials) | Mean CLI | Sampled process-group RSS (two trials) | Owned GPU | Measured work + growing output |
|---|---|---|---|---|---|
| Reuse/native CPU | 5.385 seconds | 5.449 seconds | 54.422 / 55.520 MiB | 0 MiB | 8 MiB |
| Reuse/byte records CPU | 5.473 seconds | 5.513 seconds | 54.953 / 53.875 MiB | 0 MiB | 4 MiB |
| Reuse/native GPU | 4.366 seconds | 5.726 seconds | 174.711 / 179.715 MiB | 12.093 MiB | 8 MiB |
| Reuse/byte records GPU | 4.284 seconds | 5.706 seconds | 178.145 / 177.977 MiB | 12.093 MiB | 4 MiB |

Same 24.237 MiB principal encoding host ledger and chunk counts. Byte records
reduce logical aggregate traffic 239983048→219052488 bytes (8.72%). CPU timing
increased 1.64%, GPU decreased 1.88%; two warm profiled NFS trials do not establish
a runtime gain. Output remains about four seconds, consistent with packing not
removing metadata/truncation call costs. Total controller elapsed 151.307 seconds,
small validation 10.931 seconds. Sampled memory is not a strict peak or isolated
allocator measurement; physical allocation/reclaim and SSD/laptop remain unknown.

Record-only byte mode is now small-case validated, explicitly optional. s16–18
full workloads remain unrun. Next optional byte field storage must preserve native
CPU/CUDA arithmetic and immutable artifacts while converting only private file
payload. It needs extra bounded conversion scratch and padding/range/region checks;
its runtime and full-size support remain unmeasured. Dense packing stays later.
