# Local-client CLI and retained s8 complete encoding

STREAM-019. CLI parsing/dry-run/wrapper tests pass; scheduled CPU/CUDA encoding
and ordinary CLI recovery pending. [Command](../../cmd/pir-encode/main.go),
[command tests](../../cmd/pir-encode/main_test.go), [usage](../../docs/streaming-client.md#command-line-wrapper),
[independent Go reference fixture](../../encoding/liftrs-shared/streaming_cli_fixture_test.go),
[runner](run.sbatch), [controller](run.py), [stdout wrapper](invoke.py),
[controller/wrapper regressions](test_controller.py). Source/results pinned below.

## Boundary and source reuse

The command calls the existing public API without encoding duplication. Strict
<=64 KiB version1 JSON explicitly selects disk-stream/backend/resources. Relative
paths resolve beside the recipe. A header-only dry run checks extent/resource
limits but not payload SHA/input/backend and creates no files/profile. Normal
commands retain CPU profiles, bounded timestamped/native stderr work logs and JSON
stdout. Injected implementation revision must match the recipe (or supplies its
omitted revision). Ordinary builds can dry-run/recover without native/CUDA.
Profiles are exclusive, default unique files beside the destination; failures
retain partial work/profile. Source checks/normal commit semantics are unchanged.

Reuse **genuine s8,t5,N65536,K7381** code/support from
[distributed-command](../distributed-command/report.md),
[verified saved provenance](../distributed-command/runs/command-01/results.json),
source84df606 (exact producer revision is copied into results). Read-only originals:
`.cache/liftrs/distributed-command/command-01/cold/s8-code.bin` and
`s8-support.bin`. Check both against saved cache hashes and fixed expected digests,
then copy their small291697/29524-byte contents into the fresh experiment cache.
No discovery/root/Newton/preprocessing is repeated or changed.

The reference loads verified code and canonical32-bit support into the existing
Go orbit basis, checks field coordinates, and uses independent Go prefix product/
array transforms/canonical mapping plus bit-address packing. Deterministic dense
message seed530019,7381 packed bytes, expected65536 output bytes. Array/orbit
reference memory/setup is test-only outside CLI clocks and included in job RSS/
fixture profile. Do not describe those arrays as bounded production-client memory.

## Workload, costs and limits

One CPU then CUDA fresh command; ordinary binary dry-run before each and ordinary
completed-output recovery after each. Tile64 KiB, transpose128,6 fused levels,
packed Taylor reads; bucket8 bits,64 KiB tag/chunks and4 KiB per-bucket queues,
4 CPU workers,32 MiB principal host cap/8 MiB metadata reserve. CUDA aggregate
cap512 MiB/64 MiB metadata reserve. All explicit choices and library resource/
ownership checks remain. Two8N workfiles total1 MiB, packed output64 KiB; metadata
worst-case384 KiB plus managed1 MiB host reserve. Actual results report complete
plan/owned capacities and process RSS separately. Under4 MiB raw retention plus
plugin/two command binaries/fixture binary expected; no resource increase.

This is a16-fold larger domain than the previous s6 integration, but curve degree,
input distribution and tiling also change. **Do not infer an isolated s-scaling
ratio or speedup.** CLI wall includes config/header preflight, API work and profile
flush; API total includes source scan/setup/managed work; encoding excludes setup.
Go reference, compile, output readback/hash and profile summary lie outside CLI
clocks, inside controller. Fixed-order profiled warm HPC NFS, not unprofiled
laptop/SSD/consumer-GPU timing or full-s18 estimate. GPU process/context startup is
included in fresh CLI/API total; recovery initializes neither backend.

Existing approval subset: HPC1H200/4 CPU cores/16 GiB requested RAM,512 MiB owned
device cap,12 GiB process RSS/8 GiB Go soft cap,2 GiB new retained cache/4 GiB scratch,
20-minute controller/30-minute scheduler. Go1.27.3/GCC14.2.0/CUDA12.9.1 sm90.
Reference timeout120s, each CLI arm300s; known small-domain work and unchanged
kernels need no separate calibration/sanitizer suite. Resource guards/native work
logs and phase checksum counts retained; observations are not forward progress.
Native progress is stderr, command JSON stdout kept in separate fresh fsynced
reports by the tested wrapper. Completed arm JSON/profiles survive later failure.

```sh
python3 experiments/streaming-client-cli/test_controller.py
python3 experiments/streaming-client-cli/run.py --check
CGO_ENABLED=0 go test ./cmd/pir-encode ./encoding/liftrs-shared \
 -run '^(TestDryRun|TestRecipe|TestStreaming)' -count=1 -timeout=20s
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-client-cli/slurm-%j.log \
 experiments/streaming-client-cli/run.sbatch cli-01 --revision COMMITTED_REVISION
```

Independently verify source/receipt/retained preprocessing hashes/reference/codeword,
CLI reports/commit/input/revision bindings/profiles/guards/all files; update primary
reference. Then increase representative complete size from retained verified data,
profiling invocation costs and remaining runtime bottlenecks before larger budget
admission. Remote adapters, numerical checkpoints and full s16–18 clients unrun.


## Submission91430

[Immutable receipt](submission-cli-01.json) pinsddbaf387;1112 committed inputs and
both retained preprocessing hashes passed preflight. Fresh results `runs/cli-01/`,
[Slurm log](slurm-91430.log), raw files `.cache/liftrs/streaming-client-cli/cli-01/data/`.
Same one-H200/512 MiB-owned/4core16 GiB-host/30-minute validation subset. Ordinary/
combined CLI+streaming tests, strict/dry-no-write/path/resource/wrapper regressions,
combined vet/syntax checks passed before submission. Actual Go reference/CLI CPU/
CUDA/recovery timings/results pending. Source and receipt are separate commits;
register ignored notifier and yield without polling. Submission is not success.
