# Two-file streamed prefix product

STREAM-010. **90923 passed independent source/file/profile/scalar-prefix review.** [Receipt](submission-prefix-01.json) pins source847289b.
This is H=(P*M) mod X^K and promotion, not complete database encoding.

## Implementation and invariant

[Prefix stage](../../encoding/liftrs-shared/streaming_prefix.go),
[bounded file regions](../../encoding/liftrs-shared/streaming_regions.go),
[shared FFT](../../encoding/liftrs-shared/streaming_fft.go),
[shared spectrum/product loop](../../encoding/liftrs-shared/streaming_product.go),
[region/error tests](../../encoding/liftrs-shared/streaming_regions_test.go),
[independent CPU prefix/admission tests](../../encoding/liftrs-shared/streaming_prefix_cpp_test.go),
[CPU/CUDA worker](../../encoding/liftrs-shared/streaming_prefix_cuda_test.go),
[controller](run.py), [Slurm runner](run.sbatch), [controller regression](test_controller.py).

Let L be the smallest power of two ≥2K-1. The existing streaming plan admits
2L≤N. First workspace A holds P in [0,L) and message M in [L,2L); workspace B
provides [0,L) FFT scratch. Their offsets are in field slots, not bytes. Two
forward FFTs leave both spectra in the sibling regions of A. Slotwise product
updates A[0,L), then its inverse gives polynomial P*M. Retain the first K
coefficients and overwrite [K,N) with zeros for the full-domain transform.
No extra large file or full host array is introduced. P[K] cannot affect these
K coefficients and is not read. P[0] must equal1; preparation and promotion check
base-field ranges. K=1 is explicitly unsupported by this first prefix adapter;
K≥2 is validated, and does not limit the separate resident path.

Region handles check signed64-bit extents, backing size/regular-file identity and
intersection. ReaderAt/WriterAt offsets are local to the admitted region; access
outside its bounds fails rather than touching a sibling. The existing FFT and
pointwise loops now operate on that same storage interface, with whole-file
wrappers retained. Regions never truncate/close their owner. Work A/B are private
and distinct; any same-file prefix product operands must be disjoint regions.
All sparse metadata is admitted before resizing work. Failed admission tests
verify no metadata error resizes scratch or damages input. Errors during arithmetic
or streamed input validation can leave work partial; no publication/restart claim.

Input P/message interfaces currently consume streamed **uint32 base-field slots**,
with zero padding converted to the canonical4/8-byte extension representation.
These are not tightly packed s-bit message records or authenticated artifacts.
Real source files are checked against work aliases/truncation before writes;
other ReaderAt adapters must guarantee immutable disjoint backing. Upstream code
checksums/field identity, P specification, input packing and source section adapters
remain to integrate. Never pass immutable preprocessing as a mutable work file.

## Correctness and scheduled shapes

Independent scalar Go field convolution establishes H on small CPU tests at
s4/s16/s18, K2/9/17, including even/odd FFT splits, forced high windows and fused
local groups. Every saved full padded output must match H followed by zeros.
Region tests check exact guard/sibling bytes, adjacent versus overlapping regions,
negative/out-of-bounds I/O, overflow and truncated backing. Existing whole-file
FFT/product/convolution checks continue to cover the shared execution body.

Scheduled s16/s18 cases: K8193, L32768 (dimension15, split7), promoted N262144.
P has three nonzero base-field coefficients at degrees0,1,K/4 with values1,
(2^s-1),7. M is dense deterministic masked base-field data. Scalar O(3K) direct
truncated convolution creates expected H, independently of native FFT metadata.
Fixtures are public benchmark data, not cryptographic randomness.

Run CPU and explicit hybrid (CPU fused local groups, CUDA high windows/vector/
pointwise calls); unavailable CUDA fails, no silent fallback. Both stage schedules
and regions are identical. Each result must match scalar H and all zero tail
bytes; A/B stay exactly N*width bytes after every prefix FFT. P/message files are
opened read-only and retained unchanged. This is not a full s16/s18 domain or
full PIR encoding. CUDA arithmetic is unchanged; reuse existing sanitizer evidence
rather than repeat a kernel suite for storage orchestration.

## Resource and I/O costs

HPC one H200/512 MiB owned-device cap,4 CPU cores/4 native workers,
16 GiB requested RAM/12 GiB process RSS guard/8 GiB Go soft cap,
2 GiB new cache/4 GiB scratch,10-minute worker/20-minute controller/
30-minute scheduler. Same approved subset of one-H200/16-core validation budget;
no resource increase. Go1.27.3/GCC14.2.0/CUDA12.9.1,sm90 plugin. Ordinary storage
builds remain CUDA/C++ free; CPU prefix checks need only the native CPU tag.

4096-word stage tiles,32×32 transpose tiles,three fused local Taylor levels.
Storage FFT peak64 KiB(s16)/128 KiB(s18), plus backend scratch/metadata/runtime.
Prepare phase uses values+serialized extension tile+uint32 input tile (≤3 tiles);
promotion uses two tiles, pointwise uses three. Prepare buffers die before FFT
allocation; runtime heap retention is separate and guarded. Test-only input/oracle
arrays are small and part of complete process RSS, not claimed client buffers.

Two workspace extents are2 MiB aggregate(s16)/4 MiB(s18). Four retained work/scratch
outputs plus one oracle and two base input files/field total15 MiB+128 KiB+16 bytes,
outside Git under `.cache/liftrs/streaming-prefix-product/prefix-01/data/`.
No third work file is needed to preserve transformed P. Current full streaming
storage projections reserve larger8-byte ordering records after arithmetic;
these smaller component extents do not reduce that reserve.

Preparation reads8K bytes of source base slots and writes2L extension slots.
Promotion reads K extension slots and writes N slots, including the zero tail.
Three prefix FFTs and one slotwise product add measured file/transfer traffic.
Regions add bounds checks/Stat metadata, with no numerical work or payload copy.
No material memory/time trade-off is silently selected; explicit small tiles here
force correctness coverage and are not an optimized runtime baseline. Keep the
measured larger-tile/low-call path for later admitted performance runs.

## Timing, evidence and reproduction

One profiled CPU/hybrid diagnostic/field, fixed order, not a robust latency or
speedup comparison. Total includes source streaming/zero padding, both forward
FFTs, product, inverse, base-range verification/promotion/zeroing and first-file
fsync. Report all logical read/write calls/bytes, pointwise interval, H2D/D2H/tile
calls and owned-device bytes. Same file counters must match across backends.
Product transfers upload two operands/download one; H2D-D2H difference must be
exactly L*width, excluding setup. Source generation, scalar oracle, file creation,
backend setup, final readback/hash and profile summary are outside sample clocks,
inside controller. Record filesystem type and warm source scope; no SSD/laptop ETA.

Timestamped stage/level/batch progress and bounded native logging are active;
completed/total work identifies forward P versus M and promotion. Resource
observations alone are not progress. Save each completed case/profile before
later work; retain partial files/logs after error. Small exact CPU cases and existing
odd-dimension/vector/window measurements provide preflight; no calibration job.

```sh
python3 experiments/streaming-prefix-product/test_controller.py
python3 experiments/streaming-prefix-product/run.py --check
CGO_ENABLED=1 go test -tags liftrs_cpp ./encoding/liftrs-shared \
 -run '^(TestStreamingFilePrefixCPU|TestStreamingPrefixFailureAdmission|TestStreamingFileRegions|TestStreamingFileFFT|TestStreamingFilePointwise)' -count=1 -timeout=20s
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-prefix-product/slurm-%j.log \
 experiments/streaming-prefix-product/run.sbatch prefix-01 --revision COMMITTED_REVISION
```

[Controller](run.py) pins source, checks tool/input paths and resource caps, verifies
full case/region/oracle/transfer/traffic coverage and rereads all retained file
sizes/SHA. Evidence under `runs/prefix-01/`: `results.json`, `cases.json`, CPU
profile/summary, filesystem and command/progress/Slurm logs. Regenerate with a
fresh namespace and pinned receipt. Submit then hand off without monitoring.

Next after verified prefix: bind prefix/full stages to verified code artifacts,
compose complete mathematical coefficients, then canonical tightly packed output.
Reduce high-window repeated calls/source transfers before full-scale admission.
Secret permutation/masking stay deferred. Full low-memory s18 encoding and a
credible whole-client runtime remain unvalidated.

## Submission90923

[Immutable receipt](submission-prefix-01.json), source847289b, fresh
`runs/prefix-01/`, [Slurm log](slurm-90923.log). Same one-H200/512 MiB-owned/
4-core16 GiB-host/30-minute validation subset. Exact committed source preflight
passed1037 inputs. Independent CPU prefix/region/failure/whole-file regressions,
optional-tag compilation/preflight, ordinary tests, combined vet/controller/syntax
checks passed before submission. Source and receipt are committed separately;
no agent monitoring. Submission is not success.

## Verified result90923

[Receipt](submission-prefix-01.json), [review script](analyze.py),
[analysis](runs/prefix-01/analysis.json), [raw results](runs/prefix-01/results.json),
[samples](runs/prefix-01/cases.json), [profile](runs/prefix-01/cpu.pprof),
[profile summary](runs/prefix-01/profile.log), [filesystem](runs/prefix-01/filesystem.log),
[Slurm log](slurm-90923.log). Review with `python3 experiments/streaming-prefix-product/analyze.py`.

Source847289b,1037 build inputs and15 MiB+128 KiB+16 bytes retained files independently
verify. CPU/hybrid truncated-prefix coefficients/zero tail, code/message hashes,
workspace sizes, matching I/O/transfer counts, all command/guard checks pass.
Controller86.563 s, worker21.248 s, sampled worker RSS152.121 MiB; largest owned
GPU payload3.132 MiB. HPC1H200/4 cores/16 GiB requested RAM, warm shared NFS/profiled.

| Field /K8193,L32768,N262144 | CPU prefix+promotion | Explicit hybrid prefix+promotion |
|---|---|---|
| s16 |4.745 s |3.841 s |
| s18 |4.835 s |5.692 s |

One fixed-order profiled sample/backend/field, using small integration tiles;
these are not speedup/latency baselines. Both backends perform10972 reads/7024
writes. At s18 logical reads20.298 MiB/writes9.298 MiB; hybrid776 synchronous
calls,24.383 MiB H2D/24.133 MiB D2H excluding setup. The slower hybrid s18 result
reinforces preserving explicit backend choice and the runtime optimization gate;
no slower memory mode or automatic GPU/default selection is introduced.

**Decision:** two-file region/prefix/truncation/promotion correctness gate passed;
continue [verified code-file coefficient composition](../streaming-verified-coefficients/report.md).
Both private files retain the expected full extents; no third workspace is needed.
Packed input, canonical codeword/s-bit output, genuine large code verification
and full-client scaling remain unvalidated.
