# Verified-file cyclic coefficients

STREAM-011. **91041 passed independent source/file/profile/scalar-coefficient review.** [Receipt](submission-coefficients-01.json) pins sourcecf4b33f. This stage
produces polynomial coefficients, not a canonical/tightly packed encoded database.

## Implementation and source trust

[Immutable file reader](../../encoding/liftrs-shared/streaming_code.go),
[file/alias/mutation/error tests](../../encoding/liftrs-shared/streaming_code_test.go),
[coefficient composition](../../encoding/liftrs-shared/streaming_coefficients.go),
[genuine fixture/independent CPU oracle](../../encoding/liftrs-shared/streaming_coefficients_cpp_test.go),
[CPU/CUDA worker](../../encoding/liftrs-shared/streaming_coefficients_cuda_test.go),
[controller](run.py), [runner](run.sbatch), [controller regression](test_controller.py).

The local code reader checks explicit count/payload caps and exact file extent,
then reuses `VerifyScalingCode` to stream all canonical field values and SHA-256
against a supplied trusted digest. It retains only the file, header and identity,
not P/spectrum arrays. Verification uses existing64 KiB buffers and no domain-sized
allocation. P/spectrum are borrowed as bounded read-only sections for a synchronous
operation. File identity/size/mtime are checked before and after that operation;
Close serializes with use. Actual mutable-work aliases are rejected before writes.
The existing legacy CPU file/disk identity helper is reused from ordinary storage
code rather than duplicated; those backends' tests remain relevant.

Digest/range checks establish byte identity, **not polynomial/code validity or
trusted digest provenance**. The backing cache must remain immutable. Identity
checks do not detect an adversary preserving inode/size/mtime while changing
bytes. The reader is not a downloader/chunk authenticator; cold verification
scans the whole artifact before use, and its cost must remain separate from warm
encoding. Large s17/s18 whole-artifact verification/latency remains unmeasured.
No format is loosened to fake a bounded wide-field code file.

The shared coefficient composition consumes actual P/spectrum sections through
previously validated two-file prefix and full FFT/product helpers:
H=(P*M) mod X^K, then Y=G*H. Callbacks explicitly select CPU or hybrid arithmetic
from the same verified parameters; no fallback. Metadata/plans are admitted before
prefix mutation, and the code source is rechecked around all work. Errors leave
private work partial and prohibit publication. The first work file contains Y in
**polynomial coefficient order**. Canonical codeword mapping/parity and s-bit
packing are not performed here; secret permutation/masking stay deferred.

## Fixture and independent correctness

Small genuine preprocessing uses deterministic `DiscoverOrbit` with seed370011+s,
Spec{s,2,4}, then existing cyclic preparation and canonical binary serialization.
This CPU/Go preprocessing is an independent small correctness reference, not a
change to delegated GPU-first server preprocessing. P and G are retained. The
scalar expected result directly convolves P with the streamed message, truncates
at K and directly convolves G with H in base-field Go arithmetic. Neither native
FFT nor canonical scatter generates this expected coefficient result.

Local CPU tests cover genuine s3/s4 codes, checked binary input, complete coefficient
bytes, mutation/closed/corrupt/capped file cases and legacy streamed-file encoder
regressions. A first s3,t2 fixture exceeded the existing2L≤N requirement; the cheap
preflight rejected it before any scheduled run. The fixture now uses t4, whose
prefix operands fit. No capacity rule was relaxed; K≥2/2L≤N remain explicit.

Scheduled cases are true **s4 and s6, t4**, completeN256/N4096 fields, on CPU and
explicit hybrid. Hybrid uses CPU fused local Taylor groups, CUDA high-window/
vector/product arithmetic, and the identical region/file schedule. Prefix/full
GPU executors share one H200; aggregate owned memory is checked against512 MiB.
Unavailable CUDA fails clearly. Output files must match independent scalar Y and
each other exactly. Each source file is checksum/range verified once; sections
remain disk-backed during both backends. Code/message/generator/oracle/working
files and source digests are retained for independent reproduction.

This whole-artifact pipeline is **not yet validated at wide s17/s18**. Separate
prior component experiments cover8-byte arithmetic/storage/subdomains; they do
not replace this gate on full genuine wide preprocessing. Ordinary code-reader/
storage builds need neither CUDA nor C++; CPU coefficient checks need only the
native CPU tag. Both paths remain first-class options for the client goal.

## Resources, memory and timing

Existing admitted subset: HPC one H200/512 MiB aggregate owned-device cap,
4 CPU cores/4 native workers,16 GiB requested RAM/12 GiB process RSS guard,
8 GiB Go soft cap,2 GiB new cache/4 GiB scratch,10-minute worker,
20-minute controller/30-minute scheduler. Go1.27.3/GCC14.2.0/CUDA12.9.1,sm90.
Context/driver device memory is separate from owned payloads. No resource increase.

Prefix tile256 words, full tile512 words (clamped to domain);16×16 transpose tiles,
one fused local level to exercise remaining windows. Four-tile storage peak≤8 KiB,
plus explicit backend scratch/metadata and verifier buffers. Two private N*4 work
files, no added workspace. Test-only genuine discovery/oracle arrays stay small
and are covered by total RSS; they are not production-client allocations. Retained
raw files are well below1 MiB for both cases and remain outside Git under
`.cache/liftrs/streaming-verified-coefficients/coefficients-01/data/`.

No new memory/time trade-off is selected: this composes existing bounded work and
adds required cold checksum/range verification. Identity Stat checks add metadata
operations and serialization of use/Close. No repeated payload copy or digest is
added per encoding; the trusted immutable file contract remains. Runtime I/O/GPU
call reductions remain required before full-size work. This correctness run's
small tiles are not the proposed fast performance schedule.

Report genuine preprocessing/oracle setup, cold code verification and warm
coefficient execution separately. One profiled fixed-order sample/backend/field,
not a stable speedup/latency baseline. Complete coefficient clock includes streamed
P/message preparation, three prefix FFTs/product/inverse, truncation/promotion,
full forward/spectrum/inverse, source identity checks and final first-file fsync.
Report exact logical file calls/bytes, synchronous GPU calls, H2D/D2H payloads
(excluding setup) and aggregate owned memory. Backend setup, fixture generation,
verification, file creation, scalar oracle/readback/hash/profile summary are
outside that clock, inside controller. Source verification emits bytes-read
counters, not a premature validity claim. Native and host stage progress logs
are bounded and identify completed/total work; resource heartbeats are not progress.

Record filesystem type. Source verification/readback warms caches; HPC NFS is not
SSD/laptop performance. Save each case/profile before later work; retain partial
logs/files on error. Exact CPU preflight and previous stage measurements budget
these small cases with headroom; no extra calibration or sanitizer job is needed.

## Reproduction and evidence

```sh
python3 experiments/streaming-verified-coefficients/test_controller.py
python3 experiments/streaming-verified-coefficients/run.py --check
CGO_ENABLED=0 go test ./encoding/liftrs-shared -run '^TestStreamingCodeFile$' -count=1 -timeout=20s
CGO_ENABLED=1 go test -tags liftrs_cpp ./encoding/liftrs-shared \
 -run '^(TestStreamingCodeFile|TestStreamingFileCoefficientsCPU|TestCPPFileEncoding)' -count=1 -timeout=20s
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-verified-coefficients/slurm-%j.log \
 experiments/streaming-verified-coefficients/run.sbatch coefficients-01 --revision COMMITTED_REVISION
```

[Controller](run.py) pins source and checks tools, extents, source SHA, case/oracle/
transfer/I/O coverage and every retained file size/hash. Evidence will be under
`runs/coefficients-01/`: `results.json`, `cases.json`, profile/summary, filesystem,
build/phase/Slurm logs. Regenerate with a fresh namespace and pinned receipt.
Register the existing completion notifier and yield; no monitoring of this or
other jobs. Submission alone is not success.

Next after verified coefficients: canonical coordinate mapping/parity and tight
packed sink, checked against established codeword references. Then reduce dominant
window/transpose/GPU traffic and measure the complete client cost before larger
admission. Packed input/remote cache and resumable upload remain separate work.
Full low-memory s18 encoding and a credible whole-client ETA remain unvalidated.

## Submission91041

[Immutable receipt](submission-coefficients-01.json), sourcecf4b33f, fresh
`runs/coefficients-01/`, [Slurm log](slurm-91041.log). Same one-H200/512 MiB aggregate
owned/4-core16 GiB-host/30-minute validation subset. Exact committed-source
preflight passed1046 inputs. Independent genuine CPU coefficient/convolution,
source mutation/alias/range/digest/cap checks and legacy file regressions,
optional-tag compilation, ordinary tests, combined vet/controller/syntax checks
passed before submission. Source and receipt are separate commits; no agent
monitoring. Submission is not success.

## Verified result91041

[Receipt](submission-coefficients-01.json), [review script](analyze.py),
[analysis](runs/coefficients-01/analysis.json), [raw results](runs/coefficients-01/results.json),
[samples](runs/coefficients-01/cases.json), [profile](runs/coefficients-01/cpu.pprof),
[profile summary](runs/coefficients-01/profile.log), [filesystem](runs/coefficients-01/filesystem.log),
[Slurm log](slurm-91041.log). Review with `python3 experiments/streaming-verified-coefficients/analyze.py`.

Sourcecf4b33f,1046 pinned inputs and124386 bytes retained genuine code/G/message/
oracle/work files independently verify. Code digest/sections, CPU/hybrid scalar
Y coefficient hashes, I/O/transfer/owned-memory/command guards pass. Controller
64.081 s, worker3.495 s, sampled worker RSS139.070 MiB, max aggregate owned GPU
payload0.077 MiB. HPC1H200/4 cores/16 GiB requested RAM, warm shared NFS/profiled.

| Genuine code | K /N | CPU coefficients | Explicit hybrid coefficients |
|---|---|---|---|
| s4,t4 |29 /256 |0.0352 s |0.0699 s |
| s6,t4 |589 /4096 |0.8180 s |0.9332 s |

One fixed-order profiled diagnostic/backend/field; the hybrid is slower in these
small cases. No automatic/default change or large-client speedup follows. Cold
verification/setup/oracles are separate from coefficient clocks and included in
controller. This is genuine small-code full coefficient validation, not canonical
packed output, wide whole-code verification or full s18 encoding.

**Decision:** verified-file coefficient correctness gate passed. Continue
[canonical ordering/parity/tightly packed sink](../streaming-canonical-output/report.md)
and compare explicit disk-radix versus bounded-bucket modes before client default
selection. High-window/source-transfer/runtime optimization remains required.
