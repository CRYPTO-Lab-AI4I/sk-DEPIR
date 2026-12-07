# Public local-file client API

STREAM-018. **Verified91327: public CPU/CUDA API and separate ordinary-binary recovery passed.**
[Usage/API guide](../../docs/streaming-client.md),
[public API](../../encoding/liftrs-shared/streaming_api.go),
[CPU factory](../../encoding/liftrs-shared/streaming_backend_cpp.go),
[CUDA factory](../../encoding/liftrs-shared/streaming_backend_cuda.go),
[ordinary tests](../../encoding/liftrs-shared/streaming_api_test.go),
[genuine CPU tests](../../encoding/liftrs-shared/streaming_api_cpp_test.go),
[scheduled native worker](../../encoding/liftrs-shared/streaming_api_cuda_test.go),
[ordinary recovery worker](../../encoding/liftrs-shared/streaming_api_evidence_test.go),
[runner](run.sbatch), [controller](run.py), [controller regression](test_controller.py).
Exact source/results/resource subset pinned in receipt below.

## Implementation and costs

Expose complete `PlanStreamingClient` / `EncodeStreamingClient` with explicit
backend, scheduling, output and resource options. Reuse shared file execution,
source verification and commit/recovery modules. Move existing CPU callback
adapters into production and make tests thin wrappers; CUDA tests wrap the same
production callbacks with counters. Pure Go fixture/oracle/progress helpers now
compile in ordinary builds. No duplicate arithmetic or CUDA kernel change.

Create/retain two exclusive private workfiles only during fresh encoding; delay
all backend construction until the manager invokes encoding. Completed-output
recovery works without native/CUDA builds, does not require the plugin to exist,
and preserves the original exact source/options/revision binding. Fresh CPU needs
liftrs_cpp+cgo; fresh hybrid needs both tags/cgo and explicit trusted plugin/device.
Public CUDA constructor admission is through s18, CPU arithmetic through s20;
this is not full-size low-memory validation. Public CLI remains pending.

Native matrices and canonical tags report owned metadata (new small tag ownership
query). Constructor checks that sum against the host metadata reserve before work
buffers/files. CUDA setup adds bounded Go log/power tables, verifies sparse degrees
against CPU, and splits aggregate device budget across both two-tile owners.
Reported host bytes include CUDA table setup peak, exclude scratch/RSS/runtime;
all owners close before return. Setup allocation can precede its reported-byte
check: the reserve is not a hard allocator/RSS limit. Caller/process headroom
remains necessary. Plan principal payload/disk math and managed1 MiB host/384 KiB
metadata additions remain unchanged. Existing resident/default paths unaffected.

No new transforms, full payload copies, encoded padding or code cache. Public
source verification/setup are included in complete invocation timings and exposed
separately; encoding clocks retain their original scope. Managed input checksum/
output-on-recovery costs remain explicit. Plugin path is normalized and bound;
source file locations may move with identical contents. Revision provenance and
trusted plugin correctness remain caller responsibilities. Mathematical encoding
has no masking/permutation/production-security or constant-time claim.

## Validation and timing

Ordinary tests check complete s16–18 dry plans and pure-Go fixture recovery with
no backend creation. Genuine s4 native CPU tests compare complete packed output
against scalar/Go coordinate/bit oracle, retain exact work extents, reuse completed
output and reject underestimated actual metadata reserve before workspace creation.
Existing source/commit/FFT/Horner/width tests remain; tag ownership checks positive
while live/zero after close. Optional unavailable backends fail, never fall back.

Scheduled suite uses one genuine s6,t4 code/input fixture and independent packed
oracle. Public CPU/CUDA fresh run, retained workfiles, normal recovery; then build
and run a **separate CGO_ENABLED=0 binary** to recover both outputs. No numerical
rerun is expected on either recovery. Verify all result ownership/caps, source/
revision/options/ready/final records and independent SHA readback of every retained
file. Save each backend before subsequent work; retain both profiles, including a
possibly sparse ordinary-recovery profile. No synthetic/sanitizer rerun because
arithmetic/kernels are unchanged. Existing CPU scalar tests remain independent.

Timings: public total includes code scan, source admission, backend setup,
input binding, encoding/recovery and publication. Encoding stats exclude setup/
source scan, original stats remain in recovered results. Fixtures/oracles,
build/source snapshots, output readback/hash and profile summary are outside
public clocks, inside controller. This is fixed-order profiled warm HPC NFS,
not local SSD/laptop/consumer-GPU or unprofiled cold download/upload latency.
Timestamped phase/native completed-work logs and bounded resource observations
remain; observations are not forward progress.

Unchanged approval subset: HPC1H200/512 MiB aggregate owned device,4 CPU cores,
16 GiB requested RAM/12 GiB process RSS/8 GiB Go soft cap,2 GiB new retained cache/
4 GiB scratch,10-minute native worker/20-minute controller/30-minute scheduler.
Go1.27.3/GCC14.2.0/CUDA12.9.1 sm90. Under256 KiB actual retained data/metadata plus
plugin/two test binaries.8 MiB host backend reserve/64 MiB GPU reserve in small
cases; runtime/context extra. No resource increase. Preserve old caches/profiles.
Linux executed; macOS not executed. Ordinary builds keep no CUDA dependency.

```sh
python3 experiments/streaming-client-api/test_controller.py
python3 experiments/streaming-client-api/run.py --check
CGO_ENABLED=0 go test ./encoding/liftrs-shared -run '^TestStreaming' -count=1 -timeout=20s
CGO_ENABLED=1 go test -tags liftrs_cpp,liftrs_cuda ./encoding/liftrs-shared ./encoding/liftrs-cpp \
 -run '^(TestStreaming|TestCanonicalTagger)' -count=1 -timeout=20s
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-client-api/slurm-%j.log \
 experiments/streaming-client-api/run.sbatch api-01 --revision COMMITTED_REVISION
```

After source/receipt/oracle/file/metadata/profile/ordinary-recovery/guard review,
update primary reference; add the public CLI and scale complete runs using retained
verified fixtures. Keep remaining runtime optimization tied to whole invocation.
Present numerical checkpoint memory/I/O/runtime trade-offs before adoption; remote
adapters and full-size s16–18 client validation remain unfinished.


## Submission91327

[Immutable receipt](submission-api-01.json) pins87b83814;1104 committed inputs
passed source preflight. Fresh results `runs/api-01/`, [Slurm log](slurm-91327.log),
raw files `.cache/liftrs/streaming-client-api/api-01/data/` outside Git.
Existing one-H200/512 MiB-owned/4core16 GiB-host/30-minute validation subset.
Ordinary/combined-tag streaming/public CPU/recovery/native ownership tests,
ordinary/combined vet/controller/resource/syntax checks passed before submission.
Actual public CPU/CUDA and separate ordinary-binary integration timings/results
pending. Source and receipt are separate commits; register ignored notifier and
yield without polling. Submission is not success or full-size client acceptance.


## Verified result91327

[Receipt](submission-api-01.json), [review script](analyze.py),
[analysis](runs/api-01/analysis.json), [results](runs/api-01/results.json),
[samples](runs/api-01/cases.json), [ordinary recovery](runs/api-01/ordinary-recovery.json),
[profile](runs/api-01/cpu.pprof), [ordinary profile](runs/api-01/ordinary.pprof),
[profile summary](runs/api-01/profile.log), [Slurm log](slurm-91327.log).
Recheck with `python3 experiments/streaming-client-api/analyze.py`.

Source87b83814,1104 committed inputs/165485 raw bytes, independent scalar/Go
coordinate/packed oracle, all metadata/commit/source/file hashes, actual reported
ownership/capacity, both profiles and command/guard checks independently verify.
Genuine s6,t4,K589,N4096; each output3072 bytes. HPC1H200/4 CPU cores/16 GiB requested
RAM; native worker RSS143.816 MiB, controller72.519 seconds. Short ordinary worker
RSS was not caught by the1-second sampler; zero sample is **not zero process RAM**.

| Backend | Public initial total | Encoding only | Backend setup | Same-build recovery | Separate CGO-disabled recovery |
|---|---|---|---|---|---|
| CPU |1.07695 seconds |1.04158 seconds |0.00371 seconds |0.00599 seconds |0.00349 seconds |
| CUDA hybrid |2.31012 seconds |1.13958 seconds |1.14491 seconds |0.00599 seconds |0.00339 seconds |

Backend host capacities reported39.883 KiB(CPU),40.625 KiB(hybrid including Go
setup-table peak); native scratch/runtime/RSS extra. GPU owned0.077 MiB maximum,
context/driver extra. All owners closed before return. Separate ordinary binary
recovered **both** outputs with zero backend setup/ownership. These are small
profiled warm NFS diagnostics; cold CUDA context dominates setup here, no full-size
or laptop/SSD speedup follows. Public initial clock includes source scan/setup,
unlike old internal clocks; do not compare their totals without boundaries.

Next [CLI and retained genuine s8 case](../streaming-client-cli/report.md): strict
explicit disk-stream recipe, header-only no-write dry run, retained profiles and
bounded stderr progress; reuse published code/support read-only and compare full
CPU/CUDA CLI output against independent Go orbit/array reference. No new preprocessing.
