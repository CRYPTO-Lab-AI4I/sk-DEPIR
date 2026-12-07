# Streamed file spectrum product

STREAM-009. **90832 passed independent source/file/profile/scalar-convolution review.** [Receipt](submission-product-01.json) pins sourceb4a236f. This
is polynomial-product integration, not the complete PIR database encoder.

## Implementation and evidence boundaries

[File product](../../encoding/liftrs-shared/streaming_product.go),
[shared file word I/O/FFT](../../encoding/liftrs-shared/streaming_fft.go),
[ordinary storage/error tests](../../encoding/liftrs-shared/streaming_product_test.go),
[CPU native binding](../../encoding/liftrs-cpp/pointwise.go),
[independent native tests](../../encoding/liftrs-cpp/pointwise_test.go),
[integration worker](../../encoding/liftrs-shared/streaming_product_cuda_test.go),
[independent scalar fixture/CPU preflight](../../encoding/liftrs-shared/streaming_product_cpp_test.go),
[shared explicit hybrid test adapter](../../encoding/liftrs-shared/streaming_fft_cuda_test.go),
[controller](run.py), [runner](run.sbatch), [controller regression](test_controller.py).

The shared file stage consumes one mutable private work file and a read-only
ReaderAt source section, replacing work by its slotwise field product. It streams
arbitrary byte-aligned section starts, checks signed64-bit extents and explicit
three-tile RAM, handles final partial tiles/short reads/kernel failures and
rejects real-file aliases/truncation before writes. Other ReaderAt adapters must
enforce disjoint immutable backing. Source field identifiers/provenance/checksums
must already be verified upstream; **this stage does not authenticate code data**.
No whole spectrum, output array, new persistent file or source pointer is retained
by execution. Caller handles final fsync and private-output publication/recovery.
Errors can leave work partial; no full-result or resumable checkpoint claim.

CPU `WideMatrix.Pointwise32/64` reuses the established native parallel product
helper with trusted matrix field metadata; disjoint equal tiles, canonical values
and workers1..64 are checked before mutation. The helper accepts storage-word
width independently of field metadata width, preserving old32/64-bit arithmetic
and allowing narrow storage without conversion scratch. Right is unchanged.
CUDA reuses existing `VectorPreparation.Pointwise32/64`: two device operand tiles,
one result copy back, no kernel changes or implicit fallback. Both use the same
file stage and representation. Ordinary Go builds import neither CUDA nor C++.

## Validation and fixture

Two cases: s16 and s18 extension fields, each on a **2^18-point subdomain**, not
full2^32/2^36 domains. Dense left polynomial lengthN/4+1, right polynomial with
three nonzero terms at degrees0,1,N/8 and coefficients3,(2^(2s)-1),7.
Expected product coefficients are computed directly with scalar Go convolution
(O(3K)); the read-only spectrum is independently evaluated with scalar Go field
arithmetic at all binary-grid points. No FFT creates the expected result or the
spectrum. Product degree is belowN, so aliasing modulo the evaluation polynomial
is excluded. Fixture values are deterministic benchmark data, not secret randomness.

Run shared file forward FFT →read-only spectrum multiplication →file inverse FFT
on CPU and explicit hybrid. CPU handles fused local Taylor groups; CUDA handles
high windows, vector transforms and spectrum products. Both result files must
exactly match scalar product coefficients and each other's SHA-256. A complete
small CPU file-product preflight uses exactly this fixture/schedule and an
unaligned53-byte section start without initializing CUDA. Independent native
product tests cover both widths, extension-field values, unchanged right operand,
shape/alias/value failures before mutation and closed owners. Storage tests add
odd tails, byte offsets, cap/overflow/alias/source truncation/kernel failures.
Existing file FFT/Taylor/matrix/online regressions remain relevant and are run.
No unchanged GPU arithmetic sanitizer suite is repeated just for orchestration.

## Resources and explicit trade-offs

HPC one H200/512 MiB owned-device cap,4 CPU cores/4 native workers,
16 GiB requested RAM/12 GiB process RSS guard/8 GiB Go soft cap,
2 GiB new cache/4 GiB scratch,10-minute worker/20-minute controller/
30-minute scheduler. Subset of existing one-H200/16-core approval, no increase.
Go1.27.3/GCC14.2.0/CUDA12.9.1,sm90 plugin. Driver/context memory is separate.

8192-word tiles,64×64 file-transpose tiles,three fused local Taylor levels.
Storage FFT peak128 KiB(s16)/256 KiB(s18), plus backend scratch/metadata/runtime;
pointwise peak96 KiB/192 KiB (left/right/serialization), all within existing ledger.
No extra work file or added full-file pass beyond the required two operand reads
and one result write. At s18 the product stage reads4 MiB total (2 MiB operands
each) and writes2 MiB,32 batches,64 reads/32 writes. CUDA product transfer cost:
4 MiB H2D +2 MiB D2H plus FFT transfers, setup additional. CPU product requires no
new payload scratch. Runtime may differ by backend; no faster/slower default is
chosen from this diagnostic. Explicit CPU and hybrid options are retained.

The deliberately small FFT tiles force high-level-window coverage, not an optimal
performance layout.90709 exposed7743 GPU stage calls and477.70 MiB each-way payload
for its8 MiB s18 subdomain; these need batching/source-reuse optimization before
full-scale admission. This product step completes another missing operation but
does not excuse that remaining traffic or establish feasible full encoding.

Test-only fixture/oracle arrays are bounded (2^18 words, a few MiB each) and are
inside complete process RSS guards, separate from claimed storage-executor RAM.
Retain input, scalar coefficient oracle, spectrum section with53-byte prefix,
and CPU/hybrid work/scratch files:21 MiB plus106 header bytes, outside Git under
`.cache/liftrs/streaming-file-product/product-01/data/`. No reusable code cache is
deleted/modified. This is a section-I/O fixture, not a canonical verified code file.

## Timing, logging and reproduction

One profiled CPU/hybrid diagnostic per case, fixed order; no robust speedup or
cold/laptop baseline claim. Total includes forward/file product/inverse, callback
transfers/synchronization and final work fsync. Report product interval, exact
product and FFT byte/call totals, owned device memory and H2D/D2H/tile calls.
Fixture scalar construction, source/output file creation, backend setup, hash
readback, profile summary are outside sample clocks, inside controller. Record
filesystem type; source is warm. Phase counters and native bounded progress remain
active, including scalar-spectrum setup progress for long cases. CPU profiling
is retained; phase clocks are nested within total, never additive to profile CPU.
Save completed first-case JSON before later phases, and partial files/logs on
failure. Existing guarded launcher and small exact-worker CPU preflight provide
adequate admission evidence; no extra calibration job is needed.

```sh
python3 experiments/streaming-file-product/test_controller.py
python3 experiments/streaming-file-product/run.py --check
CGO_ENABLED=1 go test -tags liftrs_cpp ./encoding/liftrs-shared \
  -run '^(TestStreamingFileProductCPU|TestStreamingFilePointwise|TestStreamingFileFFTCPU)' -count=1 -timeout=20s
CGO_ENABLED=1 go test -tags liftrs_cpp ./encoding/liftrs-cpp \
  -run '^(TestBoundedCPUPointwise|TestWideOnline)' -count=1 -timeout=20s
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-file-product/slurm-%j.log \
  experiments/streaming-file-product/run.sbatch product-01 --revision COMMITTED_REVISION
```

[Controller](run.py) pins source, checks tools/paths/resources, validates complete
case/oracle/transfer/phase/I/O coverage and rereads all retained file sizes/SHA.
Results will be in `runs/product-01/`: immutable source record, `cases.json`,
`results.json`, CPU profile, profile summary, filesystem and command/progress logs.
Regenerate via a fresh namespace and the pinned receipt. Submit then hand off;
no agent monitoring or other-job inspection.

Next after verified product: compose streamed prefix operands/product truncation
and verified artifact section loading into the cyclic encoding schedule; reduce
high-window passes/transfer/call cost, then canonical tightly packed output.
Permutation/masking remain deferred. Full s18 streaming encoding and updated
whole-client runtime estimates remain unvalidated.

## Submission90832

[Immutable receipt](submission-product-01.json), sourceb4a236f, fresh
`runs/product-01/`, [Slurm log](slurm-90832.log). Same one-H200/512 MiB-owned/
4-core16 GiB-host/30-minute validation subset. Exact committed source preflight
passed1028 inputs. Native scalar product/online regressions, CPU-only convolution
pipeline/matrix encoding checks, ordinary/optional-tag tests, combined vet,
controller and syntax checks passed before submission. Source and receipt are
committed separately. No agent monitoring; submission is not success.

## Verified result90832

[Receipt](submission-product-01.json), [review script](analyze.py),
[analysis](runs/product-01/analysis.json), [raw results](runs/product-01/results.json),
[samples](runs/product-01/cases.json), [profile](runs/product-01/cpu.pprof),
[profile summary](runs/product-01/profile.log), [filesystem](runs/product-01/filesystem.log),
[Slurm log](slurm-90832.log). Review with `python3 experiments/streaming-file-product/analyze.py`.

Sourceb4a236f,1028 build inputs and21 MiB+106 bytes retained files independently
verify. Both backends' output matches scalar convolution at s16/s18; source,
file/section extents, I/O/transfer counts, profiles and guard/command checks pass.
Controller99.753 s, worker33.945 s, sampled worker RSS155.809 MiB, largest owned
device3.194 MiB. HPC1H200/4 cores/16 GiB requested RAM, warm shared NFS/profiled.

| Field /2^18 points | CPU complete FFT/product/inverse | Explicit hybrid complete | CPU product stage | CUDA product stage |
|---|---|---|---|---|
| s16 |14.632 s |14.382 s |0.0684 s |0.0040 s |
| s18 |0.733 s |0.474 s |0.0767 s |0.0053 s |

These are one fixed-order profiled diagnostic/backend/field with intentionally
small integration tiles. The s16 case is dominated by tiny-transpose file I/O;
its14-second total must not be used to predict larger-s latency or interpreted
as s18 being inherently faster. Warm NFS, allocation/writeback and scheduler/I/O
variation require separate performance baselines. Product intervals include
operand file reads/decode/arithmetic/transfers/write, while final fsync lies in
total. Setup, fixtures, scalar oracle and hash checks are outside sample clocks,
inside controller. No full-size/laptop/SSD speedup follows.

At s18, the slotwise product reads4 MiB/writes2 MiB (64 reads/32 writes); the
surrounding two FFTs read145.977 MiB/write37.977 MiB. Hybrid makes3134 synchronous
calls,191.766 MiB H2D/189.766 MiB D2H excluding setup. Existing high-window source
reuse/batching remains necessary before a complete client runtime projection.

**Decision:** streamed read-only spectrum multiplication correctness gate passed;
continue [two-file prefix product/truncation/promotion](../streaming-prefix-product/report.md),
verified artifact loading and canonical packed sink. No extra full workspace or
CPU/GPU default is adopted; full streaming encoding remains unrun.
