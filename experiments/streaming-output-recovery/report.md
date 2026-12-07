# Managed output publication and verified recovery

STREAM-017. **Verified91281: genuine CPU/hybrid publication and verified reuse passed.** Internal layer; public runner/API and numerical restart are
not implemented. [Manager](../../encoding/liftrs-shared/streaming_commit.go),
[code digest owner](../../encoding/liftrs-shared/streaming_code.go),
[Linux/macOS lock](../../encoding/liftrs-shared/streaming_lock_unix.go),
[unsupported-platform error](../../encoding/liftrs-shared/streaming_lock_other.go),
[CPU boundary tests](../../encoding/liftrs-shared/streaming_commit_cpp_test.go),
[shared fixture/worker](../../encoding/liftrs-shared/streaming_coefficients_cuda_test.go),
[runner](run.sbatch), [controller](run.py), [controller regression](test_controller.py).
Exact source/results are pinned in receipt below.

## Commit and recovery rules

A fresh private directory contains a kernel-locked `owner.lock`, source binding,
staged output, output-ready metadata and final commit. Reuse existing bounded
metadata writer and directory-sync helpers. Source binding contains verified code
SHA256, complete packed-input SHA256, exact resource/encoding options and explicit
implementation revision. File identity is still rechecked; checksums/locks do not
authenticate malicious metadata or defend against adversarial inode/mtime reuse.
Code/message caches stay immutable. Backend/metadata callbacks remain trusted.

The manager runs the existing complete client once, syncs its staged output,
writes durable `output-ready.json`, renames to `encoded.bin`, syncs the directory
and writes `commit.json` last. The new directory's parent is also synced. Consumers
must require a matching commit, never infer success from a payload filename alone.
No existing namespace/output is overwritten by a fresh invocation. Workfiles are
still caller-owned, separate from the managed output directory. Neither source
path names nor process/thread identity substitute for input content checksums.

Explicit recovery checks revision/code/options before reading large input, then
rehashes the entire packed input and complete saved output with64 KiB buffers.
It accepts an intact ready record (including a fully written ready temporary),
completes payload rename/commit as needed, or verifies an already committed output.
**No encoding callback is invoked on recovery.** Backend creation can therefore
be delayed by a future public runner; this fixture retains its original owners.
A truncated final `commit.json.partial` is discarded only after ready metadata and
payload checksum verify, then regenerated from that exact record; useful payload,
work/cache/profile data are retained. Locks release on process exit; an empty lock
file is not a stale ownership flag. Linux is tested; macOS uses the same standard
flock API but is not executed here. Other platforms return an explicit error.

There is **no checkpoint for unfinished numerical encoding**. Missing/truncated
ready data, wrong inputs/options/revision, corrupted output or malformed records
fail and preserve partial work. A fresh separately admitted namespace is needed
if encoding did not reach a complete ready record. Do not silently recompute,
copy a full workspace or claim this is transform-level restart. Public path/input
validation, managed workfile lifecycle, numerical checkpoints and remote transport
remain next work. Explicit format/revision binding has no automatic migration.

## Explicit costs and measurement

Managed selection adds one full packed-input checksum pass per invocation and
small metadata/fsync operations; normal completion reuses SHA accumulated during
output writes and **does not reread output**. Recovery adds one full output read,
no transforms/GPU calls or payload copies. A1 MiB checksum/metadata host reserve is checked in addition to the parent
payload before work; it includes the64 KiB checksum buffer. Allocator/heap/cache
headroom is extra. Three metadata records and their temporaries are capped64 KiB
each (at most384 KiB plus empty lock), additional to principal local-file bytes.
Actual records are much smaller. No extra full workfile or retained preprocessing.
Runtime/input checksum and filesystem-sync costs are unmeasured until this job;
managed mode stays explicit, existing resident/direct execution defaults unchanged.

Record original encoding stats, initial managed total/binding/final-publication
seconds, and separate recovery total/binding/output-validation seconds. Original
encoding times inside recovered stats describe saved work, not work repeated.
PublicationSeconds covers final ready promotion/payload rename/commit; source and
initial-ready metadata operations also lie in TotalSeconds. These clocks are not
a disjoint partition of the total. Code scan/backend setup/fixture creation are
separately recorded outside encoding/manager clocks, inside controller. This is
profiled fixed-order warm HPC NFS, not a cold download/upload or laptop/SSD baseline.

CPU tests cover normal genuine output, fresh-namespace refusal, completed reuse,
both payload rename boundaries, complete ready temporary/torn final commit repair,
revision/options mismatch, concurrent lock, corrupt payload, malformed metadata,
and retained unfinished output. Scheduled test reuses one genuine s6,t4 CPU/hybrid
pipeline, explicit bucket output, publishes then verifies reuse with exactly one
encoding call. No extra synthetic/kernel/sanitizer suite for unchanged arithmetic.
Verify independent packed oracle, source/commit bindings and all raw file hashes;
save initial publication evidence before later recovery. Progress logs retain
counted checksum/encoding phases; resource observations are not forward progress.

Existing approval subset: HPC1H200/512 MiB owned-device cap,4 CPU cores,
16 GiB requested RAM/12 GiB process RSS/8 GiB Go soft cap,2 GiB new retained cache/
4 GiB scratch,10-minute worker/20-minute controller/30-minute Slurm limit.
Go1.27.3/GCC14.2.0/CUDA12.9.1 sm90. Under256 KiB actual raw fixtures/metadata plus
binary/plugin expected. Metadata worst-case ceiling is distinct from measured use.
No resource increase, previous caches/profiles intact.

```sh
python3 experiments/streaming-output-recovery/test_controller.py
python3 experiments/streaming-output-recovery/run.py --check
CGO_ENABLED=0 go test ./encoding/liftrs-shared -run '^TestStreaming' -count=1 -timeout=20s
CGO_ENABLED=1 go test -tags liftrs_cpp,liftrs_cuda ./encoding/liftrs-shared \
 -run '^TestStreaming' -count=1 -timeout=20s
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-output-recovery/slurm-%j.log \
 experiments/streaming-output-recovery/run.sbatch recovery-01 --revision COMMITTED_REVISION
```

On completion verify source/receipt/oracles/files/metadata/locks/callback counts/
profiles/guards, update primary reference; then expose a checked public runner/API
and managed work lifecycle. Numerical checkpoint trade-offs must be presented
before adoption; do not add full-sized copies silently. Larger complete client
runs/runtime modeling follow explicit admission. Full s16–18 streaming unrun.


## Submission91281

[Immutable receipt](submission-recovery-01.json) pinsc1b1259b;1089 committed inputs
passed source preflight. Fresh results `runs/recovery-01/`, [Slurm log](slurm-91281.log),
raw files `.cache/liftrs/streaming-output-recovery/recovery-01/data/` outside Git.
Existing one-H200/512 MiB-owned/4core16 GiB-host/30-minute validation subset.
Ordinary/combined-tag streaming tests, genuine CPU recovery/error/headroom tests,
combined vet/controller/resource/syntax checks passed before submission. Actual
CPU/hybrid publication/reuse timings/results pending. Source and receipt are
separate commits; register ignored notifier and yield without polling. Submission
is not success, numerical restart support or full-client acceptance.


## Verified result91281

[Receipt](submission-recovery-01.json), [review script](analyze.py),
[analysis](runs/recovery-01/analysis.json), [results](runs/recovery-01/results.json),
[samples](runs/recovery-01/cases.json), [profile](runs/recovery-01/cpu.pprof),
[profile summary](runs/recovery-01/profile.log), [filesystem](runs/recovery-01/filesystem.log),
[Slurm log](slurm-91281.log). Recheck with `python3 experiments/streaming-output-recovery/analyze.py`.

Sourcec1b1259b,1089 inputs,198040 retained bytes, full genuine s6/t4 packed oracle,
source/input/revision/options/ready/final metadata, every raw SHA/profile/guard and
exactly one encoding callback/backend independently verify. Both3072-byte outputs
match previous genuine cases. HPC1H200/4 CPU cores/16 GiB requested RAM; worker
RSS143.156 MiB, controller68.543 seconds. Original owners were retained by this
fixture; recovery invoked neither encoder nor new owner construction.

| Backend, genuine s6 | Original complete encoding | Managed publish invocation | Verified reuse invocation |
|---|---|---|---|
| CPU |0.90758 seconds |0.93038 seconds |0.00672 seconds |
| CPU/CUDA hybrid |1.01158 seconds |1.03379 seconds |0.00566 seconds |

Publish/reuse clocks exclude initial code verification/backend setup in this
internal fixture. They include input binding and metadata/payload sync/verification
as described above. Recovered stats retain original encoding time; it was not
repeated. Small profiled warm NFS diagnostics; not full-s18 or laptop/SSD ETA.
Each backend's managed plan adds1 MiB host reserve/384 KiB metadata ceiling, actual
records much smaller. Recovery checked one442-byte input and3072-byte output.

Next [public library API and managed workspace](../streaming-client-api/report.md):
keep one allocation-free complete plan, move maintained callback adapters from
fixtures into build-tagged factories, check reported metadata/device ownership,
create/retain private workfiles only during fresh encoding and defer backend
creation during completed-output recovery. Public CLI/numerical restart/remote
and larger complete-run validation follow separately.
