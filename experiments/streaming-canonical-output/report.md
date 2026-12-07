# Canonical ordering and tightly packed output

STREAM-012. **Submitted91135; focused CPU correctness checks pass, scheduled full small
CPU/hybrid output and ordering comparison are unmeasured.** [Receipt](submission-output-01.json)
pins sourcecaeb4e3. No large-client default or full s18 runtime is adopted here.

## Implementation and representation

[Bounded output plan/executor](../../encoding/liftrs-shared/streaming_output.go),
[ordinary ordering/error/capacity tests](../../encoding/liftrs-shared/streaming_output_test.go),
[genuine CPU output/oracle tests](../../encoding/liftrs-shared/streaming_output_cpp_test.go),
[combined integration/comparison worker](../../encoding/liftrs-shared/streaming_output_cuda_test.go),
[native tags](../../encoding/liftrs-cpp/canonical.go),
[native tests](../../encoding/liftrs-cpp/canonical_test.go),
[controller](run.py), [runner](run.sbatch), [controller regression](test_controller.py).

Read polynomial Y coefficients0..N-2 in bounded tiles. Native tagging reuses the
existing resident coordinate/range/parity loop (now exposed with the local index,
with the old resident wrapper retained). A checked primitive generator maps each
coefficient to its canonical nonzero coordinate. Records are64-bit
`(position << s) | value`, independent of coefficient slot width. Append one
coordinate-zero record whose value is XOR parity of those coefficients. This
matches existing mathematical cyclic assembly, including excluding coefficientN-1.
Constructor validates primitive generator once, retains only field/constant-product
metadata and requires64-bit host coordinates. No full orbit map or payload scratch.

After the final FFT, transform scratch receives records; the coefficient file is
then dead and resized for ordering. Both files become8N bytes and alternate as
source/destination. **These coordinate tags are temporary workspace, not encoded
record overhead.** Final output has exactly N*s bits in canonical coordinate order,
least-significant bits first, with bounded sink writes. No secret permutation or
masking is included. Code/field/digest provenance remains upstream.

Two explicit experimental modes share the same partition helper:

- `radix`: stable least-significant position digits, configurable digit bits;
  read/write the two record files once per digit, then check exact0..N-1 key order
  while emitting packed values. No full-domain coverage bitmap.
- `bucket`: one partition by the highest position bits, then read one bucket into
  a bounded uint32 value block indexed by its remaining coordinate bits. A value
  outside the field marks unused positions; duplicates/missing/out-of-bucket keys
  fail. Pack buckets in canonical order. This removes file passes using more RAM.

Every coordinate occurs once in a primitive orbit plus zero. Therefore each digit
bucket has exactly N/B records: known counts avoid a histogram reread. Overflow,
underfill and final exact coverage checks remain essential; tests include duplicate
keys with balanced per-digit histograms, which counts alone cannot reject.
Alias/extent/width/resource/sink-short-write errors preserve partial-output failure.
Sink chunks are **provisional** until the call succeeds; malformed late data or a
write failure can leave staged prefixes/private work. This is not a restart or
remote upload/publication implementation. The caller owns final fsync/commit.

## Explicit memory–I/O trade-off (projections)

These are logical ordering read/write byte projections, including optional packed
staging writes, **excluding FFT, artifact verification/download and upload**.
64 MiB tag/read tiles,64 KiB buffers per bucket,64 KiB packed chunks. Both modes
use the same two8N work files; bucket mode adds no disk file/pass. Host figures are
stage payload peaks; native metadata/runtime/heap retention/sink queues/OS cache
are additional. Current source/resource planner rejects insufficient explicit caps.

| s | Radix8-bit digit host peak | Bucket host peak | Radix traffic | Bucket traffic | Bucket bits |
|---|---|---|---|---|---|
|16 |256 MiB |256 MiB |344 GiB |152 GiB |8 |
|17 |256 MiB |320.063 MiB |1698 GiB |674 GiB |8 |
|18 |256 MiB |1088.063 MiB (1.063 GiB) |6.641 TiB |2.641 TiB |8 |
|19 |256 MiB |1088.063 MiB |26.594 TiB |10.594 TiB |10 |
|20 |256 MiB |1088.063 MiB |106.500 TiB |42.500 TiB |12 |

s19/20 require more buckets to keep one value block bounded; more partition
queues/calls may affect runtime. At8 bucket bits their peaks4160/16448 MiB exceed
the proposed4 GiB client buffer cap, so those plans reject. All values are capacity/
traffic **projections, not measured large support or a resource approval**.

At s18, bucket mode removes4 TiB of logical I/O for about832 MiB extra stage RAM,
within the proposed4 GiB client payload target. Runtime, cache behavior and large
bucket initialization/scatter cost are unknown. No choice is silently adopted:
both modes require explicit options, and any future public client CLI must expose
that choice/cap. A slower mode remains optional when faster admitted storage fits.
This bounded comparison gathers evidence before recommending a client default.
Final packed database remains144 GiB at s18 in either mode, with no type padding.
Streaming directly to remote staged chunks would remove144 GiB local staging
writes from both projections; that transport is not implemented here.

## Correctness and admitted comparison

Independent native tag tests cover32/64-bit coefficient slots, scalar Go coordinate
powers/steps, XOR parity, origin above2^32, serial/joined parallel parity, invalid primitive roots, extents/values/
aliases before writes and closed owners. Existing resident scatter wrappers and
wide/narrow complete-encoding regressions remain. No CUDA kernel changes.
Ordinary ordering tests use a non-field bijection to isolate sorting/packing,
include balanced duplicate keys, odd sink chunk boundaries, cap/alias and sink
failures. Genuine s3/s4 CPU tests compare both modes against direct scalar cyclic
encoding and a separate bit-addressed packing oracle (not the streaming accumulator).

The scheduled suite reuses the complete genuine s4/s6,t4 verified coefficient worker
on CPU and explicit hybrid. Its independent scalar coefficient oracle then feeds
an independent Go coordinate/parity/bit-address packed oracle. Both modes must
produce byte-identical packed files for both backends. Ordering/tagging is shared
CPU work after either coefficient backend, and does not make CUDA a CPU dependency.
Full codeword coordinate mapping here is mathematical encoding, distinct from
secret permutation (still deferred). Small cases establish correctness only.

The same allocation also compares modes on a separate **synthetic s10,N2^20**
coefficient workload, not genuine preprocessing or a PIR benchmark. Dense public
masked coefficients and independent scalar coordinate/packed oracle; two reversed
mode-order repeats. Tag/read tile1 MiB,16 KiB per bucket,64 KiB packed chunks,
8 digit/bucket bits,32 MiB stage payload cap. Both modes have about5.006 MiB planned
peak at this small size; it does not exercise the1 GiB s18 bucket allocation.
Radix3 versus bucket1 partitions reduce modeled69.25→37.25 MiB total ordering I/O
(minus4 ignored coefficient bytes). Measured complete time, not pass counts alone,
decides the local outcome. Large cost and client-mode choice remain unmeasured.

Existing approval subset: HPC one H200/512 MiB aggregate owned-device cap during
coefficient stages,4 CPU cores/4 native tag workers,16 GiB requested host RAM/
12 GiB process RSS guard/8 GiB Go soft cap,2 GiB new cache/4 GiB scratch,
10-minute worker/20-minute controller/30-minute scheduler. Go1.27.3/GCC14.2.0/
CUDA12.9.1,sm90 plugin. No additional resource admission. Coefficient GPU owners
are closed before ordering; context/driver memory remains separate.

## Timing, persistence and limitations

Each output sample includes tag buffers, coefficient reads, native mapping/parity,
all partition/scatter/coverage/packing work, bounded sink writes and final sink
fsync. Report exact planned/measured logical byte traffic, mode/partition count,
stage host payload, packed byte count and hash. Separate tag/native-tag, partition,
pack and final sync times; native-tag time is nested inside tag time. These calls are not physical disk
requests. Heap retention, source verification, native setup, test oracle/file
creation/reset, output readback/hash and profile summary are outside output clocks,
inside controller. Test-only full small oracle arrays are admitted in total RSS,
not hidden production-client allocations.

Ordering consumes coefficients. Test fixtures restore them from the already
retained small oracle to compare modes; that reset is outside sample timing and
not a third production workspace. Retain the two8N work files per synthetic sample,
all packed files and immutable reference inputs outside Git under
`.cache/liftrs/streaming-canonical-output/output-01/data/` (~75 MiB total). Nothing
from unrelated preprocessing/profiles is deleted. Small genuine coefficient source
verification remains separately timed. Do not sum unrelated profiled component
samples into a full s18 or laptop ETA.

Retain source manifest, cases/ordering JSON, profile/summary, filesystem and command/
Slurm logs. Timestamped native/phase progress reports completed/total records and
updates within large bucket read/pack loops; job resource observations are not
forward progress. Filesystem/cache effects are explicit: warm HPC NFS is not local
SSD/laptop/consumer GPU performance. Save completed coefficient JSON and ordering samples after each phase; save completed genuine cases before the later
synthetic comparison; a later failure cannot erase those partial passes.

```sh
python3 experiments/streaming-canonical-output/test_controller.py
python3 experiments/streaming-canonical-output/run.py --check
CGO_ENABLED=0 go test ./encoding/liftrs-shared \
 -run '^(TestStreamingCanonical|TestStreamingOutputCapacity)' -count=1 -timeout=20s
CGO_ENABLED=1 go test -tags liftrs_cpp ./encoding/liftrs-cpp ./encoding/liftrs-shared \
 -run '^(TestCanonicalTagger|TestWideOnline|TestStreamingCanonical|TestStreamingOutputCapacity|TestCPPMatrixEncoding)' -count=1 -timeout=20s
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-canonical-output/slurm-%j.log \
 experiments/streaming-canonical-output/run.sbatch output-01 --revision COMMITTED_REVISION
```

[Controller](run.py) pins source, checks build/environment and resource guards,
verifies genuine coefficient/code hashes plus all canonical/oracle/mode/repeat/
traffic/packed-byte invariants, rereads every retained file size/SHA and preserves
CPU profiles. Results under `runs/output-01/`; regenerate with a fresh name and
pinned receipt. No separate calibration job is needed after focused regressions
and established stage evidence. Register the existing notifier and yield without
monitoring; submission is not success.

Next after verified packed output: choose a measured ordering candidate while
presenting large memory/time uncertainty, reduce high-window/transpose/transfer
costs in the complete file pipeline, add packed message/transport/recovery adapters,
and make a credible complete-runtime projection before larger admission. Full
low-memory s18 encoding and TRL5/security acceptance remain unachieved.

## Submission91135

[Immutable receipt](submission-output-01.json), sourcecaeb4e3, fresh `runs/output-01/`,
[Slurm log](slurm-91135.log). Same one-H200/512 MiB aggregate-owned/4-core16 GiB-host/
30-minute subset. Actual synthetic payload peak~5.006 MiB, no1 GiB bucket run.
Committed-source preflight passed1058 inputs. Native high-origin/parallel tags,
old resident/narrow/file regressions, ordinary sorting/wide-bit/sink/capacity and
genuine CPU output tests, optional-tag checks, combined vet/controller/syntax
checks passed before submission. Source and receipt are separate commits; no
monitoring. Submission is not success or a client-mode default decision.
