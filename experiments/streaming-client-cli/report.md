# Local-client CLI and retained s8 complete encoding

STREAM-019. CPU/CUDA CLI encoding and ordinary CLI recovery **passed91430**. [Command](../../cmd/pir-encode/main.go),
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
CUDA/recovery results verified below. Source and receipt are separate commits;
register ignored notifier and yield without polling. Submission is not success.

## Verified result91430

[Independent analyzer](analyze.py), [analysis](runs/cli-01/analysis.json),
[saved results](runs/cli-01/results.json), [reference](runs/cli-01/fixture.json),
[profiles/logs](runs/cli-01/), [receipt](submission-cli-01.json).
Producer ddbaf387; all1112 source inputs,18 retained payload files totaling2631662
bytes, preprocessing/source/input/commit/output SHA, resource guards and CPU
profiles reconcile. Complete s8,t5,N65536,K7381 output65536 bytes matches the
independent Go oracle. Reference runtime0.13928 seconds; excluded from CLI times.
Controller78.757 seconds includes builds/reference/hash/profile processing.

| HPC backend | Initial CLI runtime | API runtime | Encoding runtime | Backend setup runtime | Ordinary CLI recovery runtime | Sampled peak process-group RSS |
|---|---|---|---|---|---|---|
| CPU,4 workers |1.43119 seconds |1.42384 seconds |1.39265 seconds |0.00374 seconds |0.01540 seconds |28.805 MiB |
| CPU/CUDA,1 H200 |2.62281 seconds |2.61714 seconds |1.42559 seconds |1.16317 seconds |0.02006 seconds |154.430 MiB |

Backend-owned host capacities121.570/124.563 KiB; GPU-owned0.325 MiB, with driver/
context extra. Admitted principal plan9.087 MiB plus1 MiB managed host reserve,
not total RSS. Two workfiles total1 MiB per backend; all raw retained payloads
2.510 MiB (includes reference/copied code/support/input, two sessions/metadata).
Short recovery/dry processes had no RSS sample; zero samples are not zero RAM.
The ordinary CGO-disabled command recovers both outputs without backend setup.

Transpose time1.276/1.279 seconds dominates the small encoding clocks. The CPU
profile has only300 ms samples during the2.623-second GPU command and cannot
attribute NFS waiting to a kernel. These are profiled fixed-order warm HPC NFS
measurements, not SSD/laptop/consumer-GPU timings or a full-size speedup claim.
Next: [retained s10 complete CLI measurement](../streaming-client-s10/report.md)
with larger admitted tiles, non-byte-aligned packing and unchanged resource budget.

The shared experiment runner/reference now take a pinned fixture manifest with
shape, trusted code/support hashes and historical support-slot width; s8 uses
4-byte support, s10 uses8-byte support. Only test/oracle ingestion changes; public
code readers and encoding algorithms are unchanged. Historical runs remain pinned
to their producing revision. Reproduce the old s8 command with its original source,
or use the current runner which writes the manifest explicitly.


## Separately retained benchmark oracle (STREAM-046)

The [s16 experiment](../streaming-s16-gpu/report.md) borrows preprocessing from
one verified HPC producer and copies an output oracle from another. Optional
`oracle_source` pins that separate result-manifest SHA, passing status, sealed
file hash and exact output extent; it is mutually exclusive with the older
same-source `oracle_name` and completed-streaming `reference_results` routes.
The shared runner copies/hash-checks in bounded chunks with byte progress, uses
an exclusive destination and records producer revision/job/file evidence.
A mismatch prevents encoding; failed partial files are retained for diagnosis.
The shared analyzer checks the retained source and producer manifest in addition
to the copied payload and canonical output. Existing configurations retain their
original paths. [Focused regression](../streaming-s16-gpu/test_controller.py)
covers copy/no-overwrite and corrupt manifest/source rejection. No public client
API, protocol behavior or encoding arithmetic changes.

The older synthetic CLI-controller fixture lacked the output-option/header fields
now checked by the shared verifier. Its regression failed on the missing field;
the fixture now includes the existing standard layout's output settings and
four-byte extension slot width. No verifier check was removed or relaxed. The
controller/wrapper assertions pass again; this was stale test evidence, not a
failure in the completed94713 encoding.


## Long saved-file audits (STREAM-048)

The analyzer still checks exact file extents and full SHA256 digests, including
source and reference provenance. Its streaming reread now emits actual completed/
total checksum bytes, path, elapsed time and peak process RSS every30 seconds,
with start/completion events. No heartbeat is labelled progress. The
[focused regression](test_analyze.py) covers corrupt/truncated/empty payloads and
progress totals. Large audits run as CPU-only scheduler jobs under the same
long-job handoff rule; see [s16 verification runner](../streaming-s16-gpu/verify.py).
No encoding behavior or existing checks changed.


## Explicit per-transform Taylor tuning (STREAM-050)

The shared recipe builder accepts explicit schedule `taylor_words` and optional
`prefix_taylor_words`, mapping them to public `TaylorWords` in Full/Prefix. Absent
values preserve existing recipes and default batch size. The verifier checks
both selected values in saved plans, along with existing allocation/output/source
invariants. [Usage/default/admission](../../docs/streaming-client.md#explicit-taylor-batch-tuning),
[public API regression](../../encoding/liftrs-shared/streaming_api_test.go),
[full s16 reuse/resource regression](../streaming-s16-batches/test_controller.py).
This setting is backend independent; no alternate encoding algorithm is added.


## Wide-code source admission (STREAM-052)

The [s17 readiness preflight](../streaming-s17-gpu/report.md) found that the old
experiment `8*N` payload cap omits the P section when the spectrum uses eight-byte
slots. Recipe limits now account for the exact four-byte P coefficients plus
width-dependent spectrum, without changing library admission checks. The seeded
Go fixture uses the canonical header's payload extent too. Source SHA selection
supports explicit pinned producer-manifest/phase paths alongside the existing
flat cache inventory; no large-file seal is invented. New manifests are pinned
before source reads, and preprocessing checks reuse bounded checksum progress
rather than an unlogged multi-minute digest. Backend metadata reserve is an
explicit experiment parameter, default8 MiB for prior configurations. Native/
packed s17 presets use32 MiB within the existing2-GiB library host cap.
[Regression](../streaming-s17-gpu/test_controller.py),
[wide-fixture regression](../../encoding/liftrs-shared/streaming_seeded_fixture_test.go).
No public API, encoder arithmetic, representation or default field packing changed.


## Explicit GPU-block recipe selection (STREAM-058)

The shared runner now emits optional `GPUBlocks: true` only for an explicitly
selected schedule and checks its value in resulting plans. Default schedules
expect false/omitted,retaining previous JSON/source-binding identity. This supports
the [complete client-block comparison](../streaming-client-blocks/report.md) with
one shared source/plugin and separate recipe namespaces. Prior result verifiers
still use their pinned producing source;no historical measurements changed.
