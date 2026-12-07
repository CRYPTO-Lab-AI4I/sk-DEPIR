# Bounded packed message input

STREAM-015. **Verified91185: genuine CPU/hybrid packed input/output integration passed.** No public client API/default change.
[Reader](../../encoding/liftrs-shared/streaming_message.go),
[ordinary width/offset/padding/extent/mutation tests](../../encoding/liftrs-shared/streaming_message_test.go),
[prefix source admission](../../encoding/liftrs-shared/streaming_prefix.go),
[genuine CPU coefficient/alias tests](../../encoding/liftrs-shared/streaming_coefficients_cpp_test.go),
[shared coefficient worker](../../encoding/liftrs-shared/streaming_coefficients_cuda_test.go),
[packed-output worker](../../encoding/liftrs-shared/streaming_output_cuda_test.go),
[runner](run.sbatch), [controller](run.py), [controller regression](test_controller.py).
Exact source revision, result namespace and resource subset are pinned in receipt.

## Interface and representation

Borrow one immutable regular local file containing K base-field values, each s
bits, least-significant bits first. Exactly `ceil(K*s/8)` bytes, trailing unused
bits zero. Read-only decode uses one bounded byte buffer and exposes aligned
uint32 slots to the existing prefix product. It never writes an expanded message
file or retains K values. All s2..20 widths and unaligned bit origins use the same
rolling decoder. Calls serialize around shared scratch; input ownership/close
remain with the caller. No CUDA, cgo or MPI dependency for the reader itself.

Constructor checks shape, exact file extent, padding and source identity around
admission. Reads check bounds/alignment/capacity and ordinary file identity before/
after physical reads. Prefix source admission unwraps the file to reject aliases
with either work file **before truncating work**, and checks message K/s against
the code. Identity checks are not authentication or protection against adversarial
inode/mtime reuse; client-owned source must stay immutable. Partial work remains
provisional after failure. The verified preprocessing source remains separate,
consumes the same code format and retains its trusted SHA/range checks.

This is a local seekable-cache adapter, not an HTTP/HuggingFace downloader or
one-pass network stream. Packed data may later be downloaded into a verified
cache; remote transport, retries and final publication/restart remain unfinished.
Secret permutation/masking are deferred. The output remains exactly N*s bits.

## Explicit memory, I/O and timing costs

Extra input staging `ceil(min(tileWords,K)*s/8)+1` bytes bounds an arbitrary bit
origin. It remains alive while the adapter is retained, in addition to the file
FFT/native/source/output buffers. Prefix preparation still uses its bounded
uint32 input tile; no change to field arithmetic or workfile layout. At64 MiB
transform tiles, maximum added staging is32 MiB+1 byte at s16,17 MiB+1 at s17,
18 MiB+1 at s18 (extension slots4/8 bytes). Small scheduled s4/s6 cases use16/193
bytes. Public whole-client resource planning must include this persistent staging;
that final client resource ledger/API is not implemented by this adapter.

Input storage/reads fall from4K bytes to `ceil(K*s/8)` (s18 about43.75% less),
plus at most one reread boundary byte per unaligned request. Adds bit decoding,
locking, file metadata checks and one bounded allocation; no transforms/GPU
transfers or extra workfile. Constructor reads a last byte for padding when needed;
metadata/padding admission lies outside per-encoding clocks. Physical counters
track packed payload bytes/calls during reads separately. Existing file FFT stats
count **logical decoded uint32 input bytes**, not physical packed I/O: do not sum
both counters. Convert logical read totals by subtracting4K then adding the
measured packed reads, if physical file-call traffic is needed. This still does
not measure physical block-device/cache traffic.

Runtime/decode benefit is unknown until measured. Packed input is an explicit
adapter choice, not a memory-mode default. Existing raw-slot inputs still work;
no silent switch or latency claim. No new retained preprocessing cache is required.

## Validation and admitted integration

Ordinary tests check all s2..20, arbitrary bit offsets and lengths, independent
bit-address packing oracle, bounds/capacity, padding, source truncation/mutation.
Genuine s3/s4 CPU coefficient tests compare packed versus raw input against direct
scalar convolution and check rejected alias leaves source intact. No new GPU
kernel: integration reuses genuine s4/s6,t4 verified code, existing CPU/explicit
hybrid coefficients, and both radix/bucket canonical packed-output modes with
scalar codeword/bit-address oracle. Save each completed coefficient/mode/case
before later work. Small cases cover non-byte-aligned K*s. The raw message and
oracle arrays/files are **test fixtures outside sample clocks**, retained for
independent reproduction, not required production input. No repeat of the large
synthetic ordering comparison; only the new source boundary needs integration.

Reuse admitted HPC1H200/512 MiB aggregate owned-device cap during coefficient
work (context/driver extra),4 CPU cores,16 GiB requested host RAM,12 GiB process
RSS/8 GiB Go soft cap,2 GiB new retained cache/4 GiB scratch,10-minute worker,
20-minute controller/30-minute Slurm limit. Go1.27.3/GCC14.2.0/CUDA12.9.1 sm90.
Raw fixture retention under256 KiB plus binary/plugin. No resource increase.

Coefficient times include packed I/O/decode/metadata checks and transform/product
work plus result fsync. Output times include tagging/ordering/packing/write/fsync.
Constructor/input-fixture/oracle setup, verified-code scan, backend metadata setup,
output readback/hash, build/source snapshot and profile summary remain separately
recorded/outside sample clocks, inside controller. This is profiled fixed-order
warm HPC NFS evidence, not an unprofiled complete-client/laptop/SSD baseline.
Keep all old caches/profiles. Bounded timestamped phase/native work counters and
resource observations retained; observations do not imply forward progress.

```sh
python3 experiments/streaming-packed-input/test_controller.py
python3 experiments/streaming-packed-input/run.py --check
CGO_ENABLED=0 go test ./encoding/liftrs-shared -run '^TestStreaming' -count=1 -timeout=20s
CGO_ENABLED=1 go test -tags liftrs_cpp,liftrs_cuda ./encoding/liftrs-shared \
 -run '^TestStreaming' -count=1 -timeout=20s
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-packed-input/slurm-%j.log \
 experiments/streaming-packed-input/run.sbatch packed-01 --revision COMMITTED_REVISION
```

On completion independently verify receipt/source/oracles/physical/logical counters/
files/profile/guards, update primary reference. Then compose a reusable complete
local client runner with explicit backend/tile/fusion/output/cap settings, dry-run
resource inventory and commit/restart semantics, before remote adapters and larger
scaling. New source support does not establish full-size s16–18 encoding or runtime.


## Submission91185

[Immutable receipt](submission-packed-01.json) pinsf756064;1074 committed inputs
passed source preflight. Fresh results `runs/packed-01/`, [Slurm log](slurm-91185.log),
raw files `.cache/liftrs/streaming-packed-input/packed-01/data/` outside Git.
Existing one-H200/512 MiB-owned/4core16 GiB-host/30-minute validation subset.
Ordinary/all-width/source checks, genuine CPU coefficients/alias preservation,
combined-tag streaming compile/tests, combined vet/controller/resource/syntax
checks passed before submission. Actual CPU/hybrid integration timings/results
pending. Source and receipt are separate commits; register ignored notifier and
yield without polling. Submission is not success or full-client acceptance.


## Verified result91185

[Receipt](submission-packed-01.json), [review script](analyze.py),
[analysis](runs/packed-01/analysis.json), [results](runs/packed-01/results.json),
[samples](runs/packed-01/cases.json), [profile](runs/packed-01/cpu.pprof),
[profile summary](runs/packed-01/profile.log), [filesystem](runs/packed-01/filesystem.log),
[Slurm log](slurm-91185.log). Recheck with `python3 experiments/streaming-packed-input/analyze.py`.

Sourcef756064,1074 committed inputs,210475 retained bytes, trusted code digests,
CPU/hybrid scalar codeword/packed-byte oracles, exact physical/logical read counts,
all files/profile/commands/guards independently verify. HPC1H200/4 CPU cores/
16 GiB requested RAM; worker RSS145.305 MiB, controller71.797 seconds.

| Genuine case | Packed input / physical reads | Extra source staging | CPU coefficient time | Hybrid coefficient time | Packed output |
|---|---|---|---|---|---|
| s4,t4,K29,N256 |15 bytes /1 call |16 bytes |0.03405 seconds |0.11330 seconds |128 bytes |
| s6,t4,K589,N4096 |442 bytes /3 calls |193 bytes |0.89945 seconds |1.03774 seconds |3072 bytes |

Both output modes and coefficient backends reproduce the previous genuine packed
hashes. s6 output times CPU radix/bucket0.17658/0.09826 seconds, hybrid-label
radix/bucket0.18606/0.10383 seconds; output itself is shared CPU work. Small
fixed-order profiled warm NFS timings are correctness diagnostics, not a speedup
or whole-client/laptop/full-s18 ETA. Prefix counters remain logical decoded input;
the separate physical packed byte counts above replace those bytes. The reader
adds metadata/locking/decode work and remains an explicit input adapter.

Next [combined local-file composition and resource inventory](../streaming-local-client/report.md):
run coefficients directly into canonical output without fixture resets, count
both backend owners/scratch plus input/order buffers and explicit reserves, verify
final sources/sink extent/fsync before returning the valid digest. Managed path
publication/restart/public API and remote/full-size work follow separately.
