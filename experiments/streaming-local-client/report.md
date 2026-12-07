# Complete local-file client composition

STREAM-016. **Verified91225: genuine complete CPU/hybrid composition passed.** This is a borrowed-file
prototype, not a public path-managed client or restart implementation.
[Plan/executor](../../encoding/liftrs-shared/streaming_client.go),
[allocation-free s16–18 admission tests](../../encoding/liftrs-shared/streaming_client_test.go),
[genuine CPU composition/error tests](../../encoding/liftrs-shared/streaming_client_cpp_test.go),
[shared fixture/coefficient worker](../../encoding/liftrs-shared/streaming_coefficients_cuda_test.go),
[integration entry](../../encoding/liftrs-shared/streaming_output_cuda_test.go),
[runner](run.sbatch), [controller](run.py), [controller regression](test_controller.py).
Exact source/results/resource subset are pinned in the receipt below.

## Shared execution and admission

One call composes the existing verified-code prefix product, full FFT/spectrum
product/inverse, coordinate/parity tags, explicit canonical ordering and packed
sink. CPU and optional CUDA callbacks share that call; backend names must match
the plan and unavailable GPU never silently falls back. No coefficient restoration
or test-oracle work occurs between stages. Source K/s, exact subplans, private
work/sink aliases and empty sink position are checked before mutation. Two work
files become64-bit ordering records after coefficients are dead; no third work
file. Final source identity, sink extent and fsync must succeed before the top-level
output digest is valid. Partial files/statistics remain provisional after failure.

The allocation-free combined plan reuses existing transform/output planners and
counts persistent packed-input staging, **both** prefix/full native vector scratch
buffers, explicit backend host metadata reserve, plus the maximum of prefix/full/
ordering/verification phase payload. It reports two8N workfiles, packed input,
packed output and complete artifact extents, summed as local required bytes.
This total excludes optional extra test fixtures, old caches and storage margin.
For the explicit synchronous hybrid, both GPU owners coexist, each with two lazy
capacity-sized tiles plus a caller-selected device metadata reserve. No owned
pinned staging is used here. Aggregate reported owned-device bytes must fit that
plan before and after coefficient work. Host metadata reserve is an **admitted
estimate**, not measured native ownership; runtime/allocator/Go heap retention,
OS cache and CUDA context/driver use remain outside principal payload and need
RSS/job headroom. There is no claim of a hard process-memory allocator cap.

No new arithmetic, transforms, output bytes or disk passes. Compared with prior
separate fixtures, this composition omits their coefficient reset/readback between
stages and provides one complete encoding clock. It does not silently select
larger tiles, fusion or bucket mode. All are explicit and resource checked.
Existing resident defaults and public transform-only planning API stay unchanged;
this internal complete plan does not retroactively broaden that API's contract.

## What completion means

The caller owns immutable code/message handles, private work files and a private
empty regular output file at position0. Success includes output fsync; it does
**not** rename/publish paths, fsync a directory, authenticate an untrusted source,
or establish a resumable checkpoint. File identity checks assume immutability
and do not prevent adversarial inode/mtime reuse. The next layer must bind input,
code, options and checksums to managed paths/commit records, implement coherent
restart and expose a usable public API/CLI. Do not retry destructive ordering
against old coefficients without a valid recovery source. Remote transports,
secret permutation/masking and full protocol/TRL acceptance remain separate.

## Correctness, timing and approved integration

Allocation-free tests cover s16/17/18 CPU/CUDA resource shapes, simultaneous
owners/scratch, disk sums, combined cap including persistent input, overflows via
huge reserves and mismatched parameters. Genuine s4 CPU test checks the whole
composition against scalar coefficient/Go coordinate/bit-address packed oracle,
rejects sink/work aliases and displaced sink before writes, rejects backend
mismatch. Existing width/Horner/source/canonical tests remain; no GPU kernel change.

Scheduled suite reuses genuine s4/s6,t4 code and packed input, CPU and explicit
hybrid, one explicit bucket output. All other output modes and width kernels
already have independent validation. No synthetic ordering rerun. Code verify,
backend setup, fixtures and oracle are outside complete encoding clock, inside
controller; code-verification/fixture timings and complete coefficient/output/
total timings are retained. The complete clock includes admission/source identity
checks, all pipeline buffer allocations/I/O/decode/compute/transfers, ordering,
final source checks and sink fsync. Metadata setup and initial code verification
are separately visible; this is not cold download/setup/upload latency.

Coefficient file counters include logical decoded4K input bytes. Physical packed
payload counters replace those bytes, not add to them; output counters include
packed staging writes. Metadata checks are not payload traffic. Retain profiles,
source manifest, all raw files with independent size/SHA readback, command/
filesystem/native/progress logs and completed per-backend/case samples. Test-only
raw message/coefficients/G files are retained for independent reproduction, never
restored into the running pipeline. Profiler and warm HPC NFS/fixed-order effects
prevent treating timings as an unprofiled laptop/local-SSD baseline.

Reuse existing approval subset: HPC1H200/512 MiB aggregate owned-device cap,
4 CPU cores,16 GiB requested host RAM,12 GiB process RSS/8 GiB Go soft cap,
2 GiB new retained cache/4 GiB scratch,10-minute worker/20-minute controller/
30-minute Slurm limit. Go1.27.3/GCC14.2.0/CUDA12.9.1 sm90. Each small sample admits
8 MiB host metadata reserve; hybrid64 MiB device reserve. Runtime/context extra.
Under256 KiB raw fixture retention plus binary/plugin. No resource increase.
Timestamped phase/native completed-work counters and bounded controller resource
observations remain; observations do not imply forward progress.

```sh
python3 experiments/streaming-local-client/test_controller.py
python3 experiments/streaming-local-client/run.py --check
CGO_ENABLED=0 go test ./encoding/liftrs-shared -run '^TestStreaming' -count=1 -timeout=20s
CGO_ENABLED=1 go test -tags liftrs_cpp,liftrs_cuda ./encoding/liftrs-shared \
 -run '^TestStreaming' -count=1 -timeout=20s
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-local-client/slurm-%j.log \
 experiments/streaming-local-client/run.sbatch client-01 --revision COMMITTED_REVISION
```

After source/receipt/raw/oracle/profile/counter/guard review, update primary
reference, then add managed path publication, input/code/option binding and
restart/public API. Larger representative complete runs and runtime modeling
follow within explicit admission. Full low-memory s16–18 encoding remains unrun.


## Submission91225

[Immutable receipt](submission-client-01.json) pinsa4c598bd;1081 committed inputs
passed source preflight. Fresh results `runs/client-01/`, [Slurm log](slurm-91225.log),
raw files `.cache/liftrs/streaming-local-client/client-01/data/` outside Git.
Existing one-H200/512 MiB-owned/4core16 GiB-host/30-minute validation subset.
Ordinary/combined-tag streaming tests, allocation-free s16–18 combined admission,
genuine CPU whole-output/error tests, combined vet/controller/resource/syntax
checks passed before submission. Actual CPU/hybrid integration timings/results
pending. Source and receipt are separate commits; register ignored notifier and
yield without polling. Submission is not success, a public client or restart proof.


## Verified result91225

[Receipt](submission-client-01.json), [review script](analyze.py),
[analysis](runs/client-01/analysis.json), [results](runs/client-01/results.json),
[samples](runs/client-01/cases.json), [profile](runs/client-01/cpu.pprof),
[profile summary](runs/client-01/profile.log), [filesystem](runs/client-01/filesystem.log),
[Slurm log](slurm-91225.log). Recheck with `python3 experiments/streaming-local-client/analyze.py`.

Sourcea4c598bd,1081 committed inputs,200875 retained bytes, genuine scalar/Go
coordinate/bit packed oracles, exact source/logical/physical I/O, combined payload/
disk/owned-device plans, all commands/guards/profile/files independently verify.
HPC1H200/4 CPU cores/16 GiB requested RAM; worker RSS144.965 MiB, controller67.793 s.

| Genuine case | CPU complete encoding | Hybrid complete encoding | Planned host payload incl. reserve | Packed input/output |
|---|---|---|---|---|
| s4,t4,K29,N256 |0.03857 seconds |0.08288 seconds |8.063 MiB |15 /128 bytes |
| s6,t4,K589,N4096 |0.95978 seconds |0.91791 seconds |8.067 MiB |442 /3072 bytes |

Host figures include8 MiB estimated metadata reserve and both CPU scratch owners;
measured process RSS and runtime/cache remain distinct. Max reported aggregate
owned GPU memory0.077 MiB;64 MiB reserve plus tile capacities were admitted. Both
backends match previous canonical packed hashes without restoring coefficients.
These are small fixed-order profiled warm NFS diagnostics, not large-mode/default
speedup or full-s18/laptop/SSD estimates. Code verification/setup remain separate.

Next [managed output publication/recovery](../streaming-output-recovery/report.md):
source/input/options/revision binding, namespace lock, durable ready/payload/final
commit and verified reuse without an encoding callback. One bounded full input
checksum pass; output reread only recovery. Unfinished numerical restart and
public managed runner/workfile lifecycle remain subsequent work.
