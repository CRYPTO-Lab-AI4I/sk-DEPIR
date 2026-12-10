# Return only changed GPU Taylor target words

STREAM-042. **Submitted as 94618; numerical/performance validation pending.**
[Configuration](run.py), [Slurm wrapper](run.sbatch), [offline regression](test_controller.py),
[paired controller](../streaming-field-codec/run.py), [analyzer](analyze.py),
[CUDA API](../../encoding/liftrs-cuda/preparation.cu),
[prefix download guard](../../encoding/liftrs-cuda/vector_stage.cuh),
[focused target/suffix check](../../encoding/liftrs-shared/streaming_taylor_return_test.go),
[updated transfer adapter](../../encoding/liftrs-shared/streaming_fft_cuda_test.go).
Pinned source `c3d1f6adf4873258b8a459f593ce14eb4ca24960`.
[Receipt](submission.json), [results destination](runs/return-01/),
[Slurm log destination](slurm-94618.log); destinations may not exist before worker
startup. Host notifier registered outside Git with tools/receipt preflight; no
monitoring or result claim. Public symbols, snapshot layout, recurrence,
host/device allocation and CPU-only dependencies stay unchanged.

## Why this follows the checked field-word improvement

[94610 passed](../streaming-field-words/report.md#verified-result-94610): direct
five-byte field-word transfers reduce bounded packed CPU transform time
4.429→3.781 seconds and hybrid 2.333→1.644 seconds, with unchanged I/O/transfers.
The remaining GPU Taylor path uploads a packed target/source snapshot and returns
all its words, although only the first Count targets can change. Source windows
are already preserved on the host. Remove this unnecessary return traffic before
adding asynchronous buffers or a different GPU kernel.

## Candidate and invariants

Keep ordinary VectorStage download's exact-loaded-size guard. Add a private
prefix downloader that also requires nonzero size ≤loaded words, and call it
only after a successful validated Taylor update. Ordinary vectors/pointwise still
return full results. Upload still validates and sends the complete snapshot.
Kernel arithmetic/source access, target/source order, widths, global coordinates,
error propagation and loaded-tile ownership do not change. Failed validation
returns before any host download. No new ABI argument/symbol, buffer, memory or
storage mode, recomputation or extra host work. Read-only host source suffixes
remain untouched. Compatible old plugins preserve the same observable output
but may still copy all source words back.

For T sparse terms and Count target words, one Taylor call previously returned
(T+1)*Count slots; now it returns Count. Exact saved bytes are T*Count*wordBytes.
Upload volume, vector downloads and file I/O remain unchanged. Runtime benefit
is unmeasured and need not equal byte savings: validation, kernels, launch,
synchronization and surrounding file/layout work remain. CPU-only performance
should stay unchanged except measurement noise and test counter overhead.

## Counter methodology and compatibility

Update shared test callback adapters to keep distinct upload/download ledgers.
Vector calls add their full tile to each; Taylor calls upload the snapshot and
return only Count targets. Add `target_words` to the optional callback profile
and `gpu_taylor_source_return_bytes_saved` to samples. Counts are derived from
the exact synchronous API payloads and pinned native implementation, not GPU bus
hardware counters. Do not retain the old symmetric-copy assumption for current
measurements. Test callback counts/words, file payload/calls and numerical work
remain unchanged. Nested callback clocks must not be added to phase clocks.

Update file-FFT/product/prefix/coefficient fixtures and their evidence verifiers:
pointwise upload-minus-download identities now additionally include Taylor source
return savings. Missing savings/target fields mean the historical full-snapshot
model (zero savings), preserving existing saved evidence and producing revisions.
No old result files are rewritten. The profile verifier checks the new exact
formula when target counts are present, rejecting wrong directions or volumes.

## Paired validation

Use baseline source `5f9edf46040885915c51eaace53d6f314084e2c0` (validated typed-field
transfers) and candidate. **Build a separate CUDA library from each version**;
using the candidate plugin for both Go binaries would invalidate the comparison.
Save both source maps and both plugin size/hash/revision seals. Reuse the same
three 2^22-point CPU/hybrid forward/inverse cases and source/oracle format. Require
identical output, upload, file I/O, callback work and owned-device allocation;
only D2H bytes may decrease by exactly the measured Taylor source-return savings.
CPU native and byte paths remain controls. Preserve completed baseline evidence.

Before candidate numerical work, exercise the real Taylor API at s4/32-bit and
s18/64-bit slots, both quotient/remainder, against native CPU window output. Use
actual full-domain metadata at dimension36 but only a bounded small snapshot;
upper-half target coordinates exceed 2^32. Check the complete host buffer,
including unchanged read-only suffix, and rejected zero-count mutation. This
focused check caps its owner at 64 MiB (inside the existing aggregate cap) and
closes it before the FFT suite. Existing field-codec/I/O/capacity/callback tests
remain selected; applicable tests repeat CGO-disabled. No new kernel/sanitizer
suite or full-database calibration is needed for a bounded copy-length change.

Existing HPC small budget: one H200, four cores, 16 GiB requested RAM /12 GiB
process RSS guard /8 GiB Go soft cap; 512 MiB aggregate owned device cap, context/
driver extra; 2 GiB new retained cache /4 GiB scratch; 600-second numerical suite
per version plus 15-second profile flush grace /1200-second controller /
1800-second scheduler. Raw retained data ≤1280 MiB plus 256 MiB binary/metadata
allowance. Previous paired suite took 182.778 seconds; an extra CUDA compile and
focused checks leave ample headroom. No larger full-s15 budget or s18 admission.

Fixed order baseline→candidate, one forward/inverse per version/backend, profiled
warm HPC NFS, native shared oracle. Not statistical/unprofiled/laptop/SSD latency,
exact physical peak, full global36 FFT/encoding or a direct s18 ETA. Benchmark
timings include complete file transforms. Both CPU/GPU paths remain available.

```sh
python3 -B -m unittest discover -s experiments/streaming-taylor-return -p test_controller.py
python3 -B experiments/streaming-taylor-return/run.py --check
bash -n experiments/streaming-taylor-return/run.sbatch
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-taylor-return/slurm-%j.log \
 experiments/streaming-taylor-return/run.sbatch return-01 --revision <commit>
```

Offline direction/work/source/plugin-selection and existing affected evidence
regressions, Python/shell syntax, Go formatting/parser, report links and diff check
passed. CUDA/Go compilation, focused device and paired numerical performance
checks remain unrun before allocation. Worker performs them under guards.

After terminal notice verify both pinned sources/plugins, raw hashes, targets/
suffix/error checks, outputs, work and precise D2H delta; update the primary
reference. If validated, move to a complete s15 GPU integration comparison using
retained inputs and the already reviewed full-s15 resource envelope, with a
concrete storage/deadline check before submission. Stop component tuning at this
gate; do not infer a full s18 speedup or launch a larger budget without admission.
