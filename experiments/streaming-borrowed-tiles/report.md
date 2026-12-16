# Borrowed native coefficient tiles

STREAM-090, December16,2026. **95611 passed CPU/GPU correctness, race, integrity and matched-resource checks.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller tests](test_controller.py),
[shared native update helper](../../encoding/liftrs-shared/streaming_native_workspace.go),
[ordinary tests](../../encoding/liftrs-shared/streaming_borrow_test.go),
[shared fused blocks](../../encoding/liftrs-shared/streaming_fft.go),
[vector batches](../../encoding/liftrs-shared/streaming_vector_reads.go),
[CPU/GPU coefficient and independent prefix fixture](../../encoding/liftrs-shared/streaming_workspace_cuda_test.go).
Source revision/commands/environment and result paths will be pinned in the
submission receipt and worker records. Uses the [verified native95609 baseline](../streaming-native-workspace/report.md#verified-result95609)
and [retained independent s10 source/oracle95580](../streaming-runtime-model/report.md#verified-result95580).

## Execution change, ownership and costs

Optional `ResidentBorrow: true` / CLI `-resident-borrow` requires native pipeline
storage. A shared word-store update helper passes a **whole cached tile** directly
to the existing synchronous fused Taylor/vector callback, avoiding the copies from
RAM to the word staging tile and back. Partially cached tiles use the existing
checked read/callback/write sequence. Read-ahead retains its joined staging path;
pointwise products, unfused Taylor windows and transpose keep their existing paths.
No alternate encoder, arithmetic duplication or new unsafe cast.

One mutex owns the tile until the callback has completed, including CPU workers
and synchronous GPU transfers/kernels. Callbacks may mutate the borrowed slice
but must not retain pointers or reenter the store. Same locks protect concurrent
cache readers. Validate callback results before accepting a successful update.
Mark dirty before calling the backend: failed callbacks may leave diagnostic
partial values, but errors propagate and no successful publication follows.
Final serialization/flush invariants remain unchanged. Actual staging arrays remain
allocated/admitted for fallback, so no claimed RAM reduction from skipped copies.

Cache coverage/RAM budget, disk extents, device buffers, arithmetic and logical
I/O remain unchanged. No extra storage/transfer/compute mode is introduced; expected
benefit is less host copying, with lock/dispatch overhead measured rather than
assumed free. `BorrowedCalls`/`BorrowedValues` count successful in-place callbacks;
one borrowed value avoids two word-staging copies. Existing cached byte counters
still count serialized bytes, preserving normalized private I/O comparisons.
Defaults and explicit native-copy/serialized/transform alternatives remain.
CLI false overrides a true recipe; ordinary Go builds remain CUDA-free.
[Public flags/limits](../../docs/streaming-client.md#borrowing-cached-native-tiles).

## Component comparison and validation

Genuine retained s10 code/input; four CPU workers, one H200 for GPU-assisted
samples, reuse storage, byte backing/output, coalesced Taylor reads, fusion8,
edge512,1-MiB storage tiles, small default Taylor batches, GPU blocks for CUDA.
Eight samples: partial1-MiB native cache and full4-MiB native cache, each with copy
or borrow on CPU-only and GPU-assisted. Pairwise host plans, owned device memory,
cache capacity, logical/private file counts/bytes and coefficient/output hashes
must match. Borrowed calls/values must be positive only when explicitly selected.
Full-domain cases must have zero private backing reads and3 MiB final flush.

Coefficient timer includes preparation, five FFTs, two products, promotion,
final flush and fsync. Backend setup is timed separately. Canonical output oracle
verification and retained coefficient copies are outside the timer. Results persist
per sample before later work; CPU profile is retained. Fixed-order warm HPC NFS
screening, not a statistical bound, consumer benchmark or full-client speedup.
No new full-size encoding, s18 ETA or general RAM runtime curve.

Independent quadratic prefix convolution tests s4/s18 fields, both backends,
32/64-bit arithmetic, native/packed backing and cache boundaries across operand
views, now with serialized/copy-native/borrow-native modes. Ordinary tests verify
untouched staging on borrowed access, cache-crossing fallback, offset views, exact
flushed values, error/dirty propagation, invalid kernel output, bounds, admission
and public recovery. Concurrent cached reader/borrowed writer is race checked.
Existing prefix and native failure tests remain; no external reference is replaced.

## Resources, preflight and reproduction

Unchanged HPC admission: one node/one H200/four CPU cores/16 GiB requested RAM,
12 GiB process RSS guard/8 GiB Go soft cap/512 MiB owned GPU cap (context extra),
2 GiB new retained cache/4 GiB scratch,600-second numerical test plus15-second
shutdown,1200-second controller/1800-second scheduler, no requeue.
Go1.27.3/GCC14.2.0/CUDA12.9.1(sm90). Previous95609's twelve coefficient samples,
five host cases, references and race checks took176.278 s controller. Eight
samples plus expanded small prefix references are expected to fit3–10 minutes;
this is an estimate, not a bound. No expensive setup/reference generation.
Cache/source/inputs/output remain outside Git; small evidence is committed after
verification. Job-side counted phase progress and periodic resources stay active;
no agent monitoring after submission.

CUDA-free focused library/CLI tests passed0.086/0.015 s. Two controller tests
passed, including workload selection and accounting-corruption rejection. Check
frozen source paths/API callbacks, input seals, tools, fresh output/cache paths,
free space, shell syntax and exact scheduler request before submission. Native
compilation, both backend references, races and timed samples run in the admitted
allocation. Keep incomplete phases separate from successful evidence if it fails.

```sh
python3 -B -m unittest discover -s experiments/streaming-borrowed-tiles -p test_controller.py
python3 -B experiments/streaming-borrowed-tiles/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-borrowed-tiles/slurm-%j.log experiments/streaming-borrowed-tiles/run.sbatch borrow-01 --revision <full-commit>
python3 -B experiments/streaming-borrowed-tiles/analyze.py
```

Expected results `runs/borrow-01/`; log `slurm-<job>.log`; retained cache
`.cache/liftrs/streaming-borrowed-tiles/borrow-01/`. Verify source/library/reference/
payload seals and all saved checks after completion notice, then use measured
component confidence to continue bounded scratch reuse and streamed adapter
composition. No default promotion or end-to-end rerun for every memory point.


## Submitted95611

[Receipt](submission.json) pins literal source
`dc7f11033f67c4df702e41ce86a3335ffefb0421`;1400 frozen build inputs checked.
Tools, input seals, source paths, fresh namespaces, free space, local checks,
wrapper syntax and exact scheduler preflight passed. Latest ordinary Go checks:
library0.072 s/CLI0.014 s. Initial explicit-false CLI assertion reused a decoded
JSON report whose omitted false field retained the earlier true value; resetting
the test destination corrected that test-only issue before final checks/submission.

Results `runs/borrow-01/`; log `slurm-95611.log`; retained cache
`.cache/liftrs/streaming-borrowed-tiles/borrow-01/`. Unchanged admitted resources;
notifier registered outside Git. No agent polling or post-submission result
inspection. Verify saved evidence after terminal notice, then continue bounded
scratch reuse and stream composition using reasonable component confidence.


## Verified result95611

[Raw results](runs/borrow-01/results.json), [cases](runs/borrow-01/cases.json),
[analysis](runs/borrow-01/analysis.json), [profile](runs/borrow-01/profile.log),
[Slurm log](slurm-95611.log). Frozen source, library/reference/payload seals and
all command exits/guards passed. CPU/GPU coefficient and canonical output hashes
matched independent retained oracles; s4/s18 independent prefix arithmetic and
focused race/error checks passed. Controller runtime143.247 seconds.

HPC/four CPU workers/one H200 for GPU-assisted samples, s10 coefficient-stage times:

| Native RAM cache | CPU copy | CPU borrow | GPU copy | GPU borrow |
|---|---:|---:|---:|---:|
|Partial1 MiB|3.965 s|4.001 s (0.9% slower)|2.787 s|2.981 s (6.9% slower)|
|Full4 MiB|1.227 s|1.211 s (1.3% lower)|0.1900 s|0.1890 s (0.6% lower)|

Borrowing made12 successful calls/3,145,728 values at partial coverage and42 calls/
11,010,048 values at full coverage (same counts on both backends). Each avoided two
word-staging copies. Capacity, principal RAM, device allocations, backing counts/
bytes, logical I/O and hashes matched exactly within each pair. Partial private
traffic:75.511 MiB reads+58.875 MiB writes; full:zero reads+3 MiB final flush.
These are file requests, not measured physical storage. Setup/output-oracle work
is outside coefficient timers; final flush/fsync is inside.

Full-cache changes are modest fixed-order screening differences, not statistical
proof of a general speedup. Partial coverage regressed. Retain the explicit flag
and native-copy default; no new s16–s20 complete result, ETA or RAM curve.
[Next shared execution change](../streaming-vector-scratch/report.md) reuses the
already admitted vector packing buffer across batches. Independent allocation
checks can establish reduced churn without a full-size benchmark or stronger
runtime claim than the measured component evidence supports.
