# Complete CPU streaming client at s13

STREAM-023. Prepared; no new result claimed. [Runner](run.sbatch),
[configuration](run.py), [controller regression](test_controller.py),
[shared controller](../streaming-client-cli/run.py), [analyzer](analyze.py),
[reference fixture/regression](../../encoding/liftrs-shared/streaming_cli_fixture_test.go),
[CLI guide](../../docs/streaming-client.md#command-line-wrapper).

## Retained source and oracle

Reuse genuine s13,t5,N67108864,K11926435 online data, read-only original
`.cache/liftrs/local-resources/7554a29d6de9f793/s13-online.bin`,316141225 bytes,
SHA256 f9992fa0a354d1154e73ccf110899abd96fb3f08b532fc2ae8a8aa1cfb0b7c47.
[Verified laptop export/calibration](../local-calibration/report.md),
[saved source/cache seals](../local-calibration/resources/results.json),
producer e4d693ae8765a12e61c424860b555d57929f0238. Original verified cyclic JSON is
`.cache/liftrs/s13-m2-t5/cyclic.json`, untouched. This **measurement runs on HPC**;
only preprocessing/export provenance is laptop. Reconcile published cache hash
before copying to a new experiment namespace, no discovery/preprocessing rerun.

Use deterministic seed530019 dense values0..8191. Packed13-bit input19380457 bytes
(18.483 MiB), output109051904 bytes (104 MiB). The full larger oracle uses existing
`ScalingCodeData.WithWideCPP(4)` resident64-bit native encoding and independent
bit-address packing. It differs from streaming32-bit work/layout/I/O but shares
native field arithmetic; **not an independent Go arithmetic proof**. Small complete
s10 Go-oracle validation remains established, and the new native-reference fixture
path passes a small genuine scalar/Go encoding check before this run. No support
archive required by the resident code reader. Reference arrays/setup/profile are
outside streaming CLI clocks and counted separately in process/job RSS.

## Explicit plan and admission

CPU-only first: one shared native CLI build and ordinary CGO-disabled build,
reference fixture compiled with liftrs_cpp, one header-only dry run, one fresh
CPU streaming command, one ordinary output-recovery command. Native progress/profile
logs active in the long resident reference too. Save every phase/result/profile;
verify source/code/message/output/commit/revision/resources. No CUDA compile/plugin
or GPU allocation. GPU streaming follows this terminal notice using retained input/
oracle rather than running concurrent jobs or exceeding storage per job.

Same4 MiB tiles/1024 transpose edge, packed Taylor reads,4 CPU workers, bucket8/
64 KiB tags/chunks/4 KiB per-bucket queues. Full fusion selected from dimensions:
prefix columns4096 admits8 levels, full columns8192 admits7 levels in1048576 words.
The s10 fusion10 result is not blindly applied to a larger matrix. All choices
remain explicit with production planner checks; no backend/default change.

Public dry-run capacities: principal host27394049 bytes (26.125 MiB), managed
reserve1048576 bytes (1 MiB), included CPU vector scratch524288 bytes, GPU0 bytes;
32 MiB principal cap/8 MiB metadata reserve. Runtime/heap/file cache extra. Retained
work1073741824 bytes (1 GiB), two512 MiB files; local-file plan1518708626 bytes
(1.414 GiB) includes copied code/input/output/metadata. Plus104 MiB independent
packed oracle and small manifests/profiles/binaries: expected under1.7 GiB new
cache, below2 GiB guard. Retain all files; do not delete CPU work to make GPU fit.
Separate next GPU job uses its own admitted per-job namespace. One combined CPU+
GPU job would exceed this per-job storage ceiling, hence staged execution.

Existing approved HPC subset:0 GPUs,4 CPU cores,16 GiB requested RAM/12 GiB process
RSS/8 GiB Go soft cap,2 GiB new cache/4 GiB scratch,20-minute controller/30-minute
scheduler. Go1.27.3/GCC14.2.0; CUDA not needed. Resident oracle workspace explicitly
capped4 GiB (code/input/output/runtime extra); projected reference process under
6 GiB RSS, **not measured and not the client memory estimate**. Fresh CLI buffer
plan27.125 MiB including managed reserve; actual client RSS unknown. No allocation
or storage budget increase, slower memory mode explicit, resident defaults retained.

## Timing, validation and boundaries

Projection: CPU encoding roughly2–6 minutes, controller3–12 minutes excluding queue;
64-fold more points than s10, larger dimensions and unfused levels make simple
linear extrapolation unreliable. Reference300-second/CLI600-second cutoffs and
20-minute controller guard; prior full-size native/FFT measurements and s10 complete
phase costs provide headroom. Unknown NFS effects/full-size throughput remain.
All setup/communication/native work/phase/progress/ownership counters retained.

CLI wall includes preflight/profile flush; API includes source scan/setup; encoding
excludes setup. Resident reference arrays/output packing/checks/build outside CLI,
inside controller. Warm profiled HPC NFS, not laptop/SSD baseline. Resident reference
is a layout/pipeline agreement check, not independent arithmetic. Output mathematical
only: no secret permutation/masking/remote upload/download/numerical restart. Full
s16–18 low-memory streaming unrun; prior resident results remain separate.

```sh
python3 -B experiments/streaming-client-s13/test_controller.py
python3 -B experiments/streaming-client-s13/run.py --check
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-client-s13/slurm-%j.log \
 experiments/streaming-client-s13/run.sbatch cpu-01 --revision COMMITTED_REVISION
```

After terminal notice, reconcile frozen source/reference/bindings/packed output/
profiles/RSS/guards and update primary reference before submitting corresponding
GPU streaming under the existing one-H200/512 MiB budget (review actual plan first).
No unrelated small validation. Source/receipt/results linked after submission.

## Submission94092

[Immutable receipt](submission-cpu-01.json), source6d2f9d59,
1130 committed inputs and retained s13 code/provenance hash passed preflight.
[Results](runs/cpu-01/), [Slurm log](slurm-94092.log), raw retained data
`.cache/liftrs/streaming-client-s13/cpu-01/`. Existing CPU-only resource subset,
no GPU allocation or CUDA build. Actual reference/encoding/runtime/RSS/results
pending. Estimated controller3–12 minutes after start excluding queue. Completion
notifier registered outside Git; yield without polling. GPU follows evidence review.
