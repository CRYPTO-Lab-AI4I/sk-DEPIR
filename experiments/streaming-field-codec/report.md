# Shared five-byte field conversion: paired validation

STREAM-040. **Submitted as 94603; measured speedup unknown.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [offline paired-evidence regression](test_controller.py),
[shared field codec](../../encoding/liftrs-shared/streaming_fields.go),
[scalar-format regression](../../encoding/liftrs-shared/streaming_field_codec_test.go),
[existing region/atomic-backing checks](../../encoding/liftrs-shared/streaming_fields_test.go),
[unchanged FFT diagnostic fixture](../../encoding/liftrs-shared/streaming_coefficient_profile_test.go).
Pinned source `549e57272cee2025af5a199a89e90df0e867208e`.
[Receipt](submission.json), [results destination](runs/codec-01/),
[Slurm log destination](slurm-94603.log); destinations may not exist before worker
startup. Host-environment completion notifier registered outside Git, tool/receipt
preflight passed. No monitoring or result claim. No new public mode or API.

## Why this optimization

[94581 verified](../streaming-coefficient-profile/report.md#verified-result-94581)
shows s18 five-byte temporary-field storage reduces logical file bytes by 37.5%,
but mean CPU transform 4.117→5.562 seconds and hybrid 1.853→3.509 seconds. Means
pool one forward and one inverse, not repeated latency trials. Fused CPU block
calls take only 0.214 seconds of the native hybrid 1.853-second sample mean.
Accelerating those calls alone cannot remove the larger conversion/file cost.
The profile attributes substantial CPU time directly to field encode/decode.

Prioritize this small shared bottleneck before introducing GPU fused-Taylor
kernels. Keep the existing five-byte representation and range/padding checks;
load/store its low four bytes with standard little-endian word operations plus
the fifth byte, instead of five per-byte iterations. Apply to temporary field
slots with 34/36/38/40 significant bits. Other widths retain existing code.
Both CPU and optional GPU file views share this codec. s15's native four-byte
control should remain unchanged. Output-tag encoding and immutable preprocessing
formats are untouched; this is not yet a full s15/s18 encoding speedup.

Memory, serialized bytes, file calls, arithmetic and GPU transfers are unchanged.
There is no new tile or buffer, no recomputation, no source/cache growth. The
existing byte mode remains explicitly selected; native defaults are unchanged.
The candidate seeks lower runtime at the same admitted memory/disk cost. It is
not a claim of a measured benefit before results. All invalid padding/overflow
continues to fail; file writes still validate the complete conversion before
mutating backing storage. No unsafe/native-endian loads or added dependency.

## Matched measurement

In one allocation build baseline source `a0c0e213fd3c43d21f02a1ceb37f5ff42100ca97`
and current source, saving both source hash maps. Use one unchanged CUDA library;
only Go field encode/decode differs in production. Reuse the exact three 2^22
point cases from 94581: s15/native/f9 and s18/native-or-byte/f5, CPU and explicit
hybrid, forward/inverse. Same in-place FFT, tile/transpose/layout, native oracle,
callback instrumentation and output-byte verification. Profile each version.
Save completed baseline evidence before running candidate, preserving partial
case JSON/profiles on failure. Independent size/SHA readback seals all retained
raw files. Compared I/O calls/bytes, callback calls/words, owned device bytes,
transfer payloads and output hashes must be identical across versions.

Run the scalar byte oracle for all four five-byte field widths at lengths
0/1/17/8193, maximum/zero/random values, malformed extents, overflow and padding.
Run existing field view/capacity/invalid-write-backing checks and callback counter
regression before candidate numerical work. Then repeat applicable codec/view/
capacity tests with CGO disabled to protect ordinary CPU-only builds. Existing
small arithmetic/GPU kernels are unchanged; no redundant sanitizer/broad suite.

Report full transforms including allocation/layout conversion/file work/fsync,
not codec clocks alone. Callback clocks are nested and include synchronous GPU
transfers; do not add them to phase clocks. Baseline then candidate is fixed order,
with one sample per direction, on warm HPC NFS. Native controls help expose drift,
but this is not a statistical, unprofiled, SSD/laptop or full-size result. Resident
native oracle shares arithmetic. s18 here refers to field width on a subdomain,
not the complete 36-dimensional transform or full preprocessing payload.

## Existing admitted resource envelope

HPC one H200 / four CPU cores / 16 GiB requested host RAM / 12 GiB process RSS
guard / 8 GiB Go soft cap; 512 MiB aggregate owned-device cap (context/driver extra);
2 GiB new retained cache / 4 GiB scratch; 10-minute worker per numerical suite
plus 15-second profile flush grace / 20-minute controller / 30-minute scheduler.
No larger full-s15 disk/time limits or new node/GPU allocation assumed.

Raw retained files are at most 1280 MiB for two versions, plus 256 MiB allowed
for binaries/metadata, below 2 GiB. Source/compiler cache stays in guarded scratch.
94581's complete suite took 48.1 seconds and sampled 375.805 MiB RSS, builds about
49 seconds; two versions, one shared CUDA build and focused checks have substantial
headroom within these limits. File-executor buffers stay 16/32/40 MiB across the
three cases; owned device buffers previously measured 8.410/19.069/19.069 MiB.
No large data download or preprocessing/reference database encoding is performed.

```sh
python3 -B -m unittest discover -s experiments/streaming-field-codec -p test_controller.py
python3 -B experiments/streaming-field-codec/run.py --check
bash -n experiments/streaming-field-codec/run.sbatch
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-field-codec/slurm-%j.log \
 experiments/streaming-field-codec/run.sbatch codec-01 --revision <commit>
```

Offline budget/evidence rejection tests, Python/shell syntax, Go formatting/parser
and diff checks passed. Go compilation, scalar/view checks and paired numerical
execution remain unrun before allocation; worker runs them under guards. After
terminal notice verify both pinned sources, raw hashes, guards, profiles and
identical work, update the main reference, then retain/revise the candidate using
complete costs. More complex transfer/pass/GPU work should follow measured benefit.
