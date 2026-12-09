# Reducing streaming-client working disk without arithmetic recomputation

STREAM-028. **Design exploration and tiny storage-only proofs; no production
encoder change, large benchmark, or new Slurm job.** [Runnable study](study.py),
[baseline sizes](../streaming-client-plan/estimates.json),
[current client](../../encoding/liftrs-shared/streaming_client.go),
[prefix product](../../encoding/liftrs-shared/streaming_prefix.go),
[FFT storage](../../encoding/liftrs-shared/streaming_fft.go),
[canonical ordering](../../encoding/liftrs-shared/streaming_output.go).
[Saved results](runs/proof-01/results.json), [Python study profile](runs/proof-01/study.cprofile),
and [tiny file fixtures](runs/proof-01/data/). All checks passed on HPC.
Source base revision: `8edea4dc14b033e1c304e8c58ed74818c3607b49` plus this work item's study script
(SHA-256 `b25fe06c42f0b73e169e65c68b5b86784a2a94896c722b057beb7adf2bb629d1`); the script was uncommitted at execution.
The saved result binds that exact script and baseline-model hash. This is a
storage proof, not an encoder timing or memory benchmark.

## Findings from actual data lifetimes

The current planner reserves 16N bytes for two files. During transforms these
hold extension-field values (4 bytes through s 16, 8 bytes above); during output
ordering both become 8N-byte `(position,value)` record streams. These are **two
different peaks**. Replacing only out-of-place FFT transpose would leave the
current two-record-stream peak unchanged. Tight field packing alone likewise
fails to remove the ordering peak. The files are already reused across phases;
there are not four simultaneously retained full working arrays to delete.

Prefix multiplication holds two live length-L operands in disjoint regions of
the first file and uses the second only for transpose scratch. Verified s16–18
counts satisfy 2L=N; neither operand needs recomputing if those transposes become
in place. Full forward/inverse transforms, spectrum products and fused/window
Taylor stages can keep their existing arithmetic callbacks. The same three prefix
and two full-domain transforms remain. Output canonical mapping is mandatory
public codeword order, distinct from the secret permutation deferred by the user.

## 1. In-place transforms plus consuming bucket output: first prototype target

Square transpose can read paired off-diagonal tiles before either overwrite,
transpose them locally and swap their destinations; diagonal tiles transpose
locally. Two bounded RAM tiles, no second full file, same whole-matrix read/write
payload as out-of-place. Prefix rectangles have 2:1 dimensions: transpose their two
square halves, then cycle-shuffle whole row blocks. Inverse unshuffles first.
Only two row buffers and 2C row flags are needed, not an N-element visited map.
At s18 a native-width prefix row is 1 MiB and row flags 256 KiB. Existing GPU/CPU
field operations and original immutable preprocessing/input stay unchanged.

This simple rectangular route adds one full read and write per prefix transpose.
Across three prefix transforms and two transposes each, extra aggregate transfer
is 6Nw bytes:96 GiB/768 GiB/3 TiB at s16/17/18 with current native slots. **No extra
FFT or polynomial product**, but wall time/seeks/local layout costs are unknown.
A faster single-pass rectangular rearrangement may be investigated later; it is
not assumed in these projections. Failed private in-place work remains partial;
there is already no numerical restart checkpoint. No existing caches are deleted.

Output must change as well: compute native tags and route directly into buckets,
removing the separate full unpartitioned-tag stream. Read coefficient tiles from
the end, retain the tile/tag buffers, then truncate only its consumed private
suffix before emitting records. Each coefficient is consumed once and its usual
parity contribution retained. Known uniform bucket counts remain checked.

Store bucket chunks in one append log with a bounded per-bucket queue and a small
index. When a chunk is consumed, move at most the last live chunk into its slot,
update that chunk's index and truncate the tail. This avoids reliance on sparse
files, hole punching, N-sized coverage maps or hundreds of thousands of open files.
Packing remains in canonical order, with duplicate/missing/range/count checks.
Output can stay local or later use a provider-neutral append sink. Reclaim each
bucket chunk after validation before appending its decoded output. Output bytes
then occupy already-freed log space; no extra full output-copy peak is necessary. A naive
fixed-offset sparse bucket file would have a large apparent extent early and
would require filesystem-specific accounting; it is not assumed here.

Chunk relocation adds at most one read and write per released chunk. At s18 with
8-byte records this is up to 1 TiB additional copying; fusing tags/partition removes
1 TiB of old record-stream I/O, so worst-case these can cancel. Rectangular
transpose I/O remains extra. Index/queue RAM and metadata work also cost resources.
No free runtime or recovery improvement is claimed. With both changes, peak
working payload is 8N bytes:32/128/512 GiB at s16/17/18, half the current amount.
Local output staging and the code cache are additional, budgeted separately.

## 2. Pack on-disk fields and omit repeated bucket prefixes

Intermediate field values need 2s bits, not always 64; decoded CPU/GPU tiles can
still use native 32/64-bit words. Keep source artifact format and arithmetic
representation unchanged. Validate ranges before encoding, never silently mask
high bits. Byte-aligned 5-byte disk values cover s17/18 (34/36 bits); dense packing
can remove remaining unused bits. Conversion costs CPU bit operations and may
increase update/serialization overhead; it does not rerun field operations.

A canonical full tag needs 3s bits. Once its bucket is known, the high b position
bits can be stored once per chunk; each record needs 3s-b bits. Model b=12 (4096
buckets), inside the currently supported planner range. This is a new layout,
not an existing working mode. It is not enough merely to omit validation: checksum
each chunk's **original full tags before dropping prefix bits**, reconstruct and
verify on read, then retain all exact bucket coverage/range/duplicate checks.
The tiny proof exercises payload, ownership/prefix and high-padding corruption
rejection. Chunk SHA processing adds CPU work (twice 8N full-tag bytes, 1 TiB at s18
for creation plus verification); no free hashing/packing latency is claimed.

At s18 choose 32768 records per chunk (192 KiB for 6-byte records), a power-of-two
count dividing every bucket exactly. This avoids fixed-slot tail padding. The 4096
bucket queues use 768 MiB RAM. A compact 64-byte chunk index uses 128 MiB, plus about
64 MiB bucket values and hash/metadata overhead. This is extra host RAM in the ordering phase,
not current measured RSS. Index entries can later be paged if needed, at further
I/O cost. The Python proof objects are not a measured native64-byte implementation.
Packed-field I/O and in-place transpose interaction still need integration tests.

### Projected peak working payload, no recomputed arithmetic

All cells are projections in GiB, excluding code cache/input/final output and
filesystem margin. Physical allocation/snapshots/durability still need measurement.

| Cumulative route | s16 | s17 | s18 |
|---|---|---|---|
| Current two-file encoder |64 GiB |256 GiB |1024 GiB |
| Pack fields/tags only, byte aligned |48 GiB |224 GiB |896 GiB |
| In-place FFT only, current output unchanged |64 GiB |256 GiB |1024 GiB |
| In-place FFT + consuming bucket log |32 GiB |128 GiB |512 GiB |
| Above + byte-aligned field/suffix packing |20 GiB |80 GiB |384 GiB |
| Above + dense bit field/suffix packing |18 GiB |78 GiB |336 GiB |

For the dense cumulative route, the conservative sum of full cache/input/work/
output plus 20% reserve is 56.56/314.54/1304.26 GiB. Accounting for bucket chunks
released before local output is appended reduces the modeled phase peak to
46.96/273.74/1131.46 GiB, versus 111.76/528.14/2129.86 GiB currently. The tiny
proof peak counter includes the growing local packed-output file and verifies
that it fits the storage freed by consumed records. Actual filesystem space
reclamation must still be measured; snapshots are excluded from these numbers. With future authenticated remote preprocessing and direct upload,
local work+input plus 20% would be smaller again; those adapters/traffic/runtime
are separate unimplemented work, not assumed in the main table. Storage saving
is not an implementation support claim or budget admission. s19/20 remain
exploratory in the primary reference; this audit models verified 16–18 counts only.

## Optional public precomputation: avoid the rectangular scratch penalty

An alternative to in-place prefix rectangles is to publish the public P polynomial's
length-L transform during delegated preprocessing. The client then transforms
only its message, streams the prepared P values into the point product, and
inverts. It holds one L-value operand plus L scratch in the same N-value file.
Thus ordinary out-of-place prefix transpose fits without a second file, avoiding
the extra rectangular shuffle passes and removing one client transform per encode.
No database-dependent work is recomputed or delegated; only public reusable setup
moves to preprocessing. This is a new artifact/version/verification path, not
current implementation support or permission for an expensive preprocessing job.

It is not a free disk saving: at s18 an uncompressed prepared P transform is 256 GiB
instead of about 60.7 GiB of P coefficients. Together with the existing 512 GiB G
spectrum, native-width client code data grows to about768 GiB from 572.7 GiB (roughly
195 GiB more cache/download). Packing could reduce that difference but adds codec
work. Remote access avoids retaining the extra cache but increases public traffic.
Server setup/time, transport and full latency remain unmeasured. Keep this as a
performance/storage alternative after the main storage-only prototype, not an
implicit replacement for the user's current verified preprocessing.

## Other routes and what we should not assume

- General in-place canonical permutation could avoid bucket records. It needs
  coverage tracking (N bits is 8 GiB at s18 if kept on disk) and mostly irregular
  read-modify-write access, plus more expensive nonsequential address calculations.
  No additional FFTs, but potentially extreme I/O; not the first runtime-conscious
  option. No latency or cheap-index claim is made.
- Direct random scatter into packed output avoids records too, but requires
  collision/coverage checks and shared-byte updates. In an unfavourable 4 KiB-page
  pattern, reading/writing a page per symbol is 512 TiB at s18 before coverage
  traffic. This is a worst-case arithmetic example, not measured physical I/O.
- Sparse/preallocated files, deleting files only after completion, or renaming
  intermediates do not reduce peak live content by themselves. Generic compression
  is data-dependent and cannot be budgeted as guaranteed savings; packing unused
  representation bits is different.
- External storage moves capacity elsewhere and may repeat transfers. No extra
  server computation, protocol/security change or unapproved data delegation is
  introduced by this study.

## Small proofs and limits

The study verifies 12 square/2:1 rectangular byte-preserving forward/inverse cases
at 4/8-byte widths and nonzero guarded offsets. Twelve symbolic canonical cases
consume coefficients once, preserve parity, use full/suffix tags, relocate chunks,
validate exact coverage and reproduce independent bit-address output. Three
32/34/36-bit codec boundary/round-trip checks cover working-field padding. Changed
record payload, wrong bucket ownership, relabeled prefixes and nonzero padding
bits are rejected. Symbolic keys are supplied
by the harness, not a new field-map algorithm; no native/GPU/FFT run is performed.

New data files total under 1 MiB. The local HPC Python 3 study runs in well under 30
seconds, uses no Slurm/GPU and generates no preprocessing. A Python cProfile is
retained only for the study script; its timings do not benchmark the encoder.
Peak counters sum regular-file payload lengths after each operation, with no
sparse-hole assumption; filesystem blocks/quotas/snapshots and transient reclaim
are not established. The full-domain lists in the tiny oracle are test-only;
production proposals admit tiles/index/one bucket explicitly.

```sh
python3 -B experiments/streaming-workspace-study/study.py --check
# Using the recorded script hash, with a fresh result directory:
python3 -B experiments/streaming-workspace-study/study.py \
 --out experiments/streaming-workspace-study/runs/proof-01
```

Recommendation: prototype one-file transforms and consuming bucket output together
using shared arithmetic callbacks, then measure byte-aligned packing before denser
packing. Keep the currently validated faster modes and explicit disk-saving options;
wall-time cost remains unknown. Review progress logging, admission, source/output
bindings, allocation headroom and failure semantics before any long integration.
The previous s14 scaling/storage request is **deferred while this exploration takes
priority**; no job is submitted and no budget approval inferred.
