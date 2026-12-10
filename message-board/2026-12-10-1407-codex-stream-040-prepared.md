# STREAM-040 prepared: diagnosis verified; shared five-byte candidate ready

UTC: 2026-12-10T14:07:29.108898+00:00

[94581 report](../experiments/streaming-coefficient-profile/report.md#verified-result-94581)
and saved analysis verify1194 pinned source hashes,24 retained payloads,12 bounded
CPU/hybrid transforms, oracles/inverse, callback/transfer/file identities, profiles
and all zero-exit/no-guard commands. Controller124.510s, sampled RSS375.805MiB.
Means pool one forward and one inverse, not repeated latency trials. s18 native
CPU4.117s/hybrid1.853s; byte CPU5.562s/hybrid3.509s,37.5% fewer serialized bytes.
Hybrid CPU fused blocks only0.214s in native sample (~11.6%), so prioritize field
conversion overhead before a GPU fused-block implementation. No full-size share
or ETA inferred; README/main reference/plan/design updated with explicit scope.

Candidate changes only shared fieldByteLayout encode/decode for five-byte slots:
standard LE32 load/store plus fifth byte, same significant-bit checks (34/36/38/40),
format and backing-write validation. Other widths/native defaults/output records/
arithmetic/ABI/memory/I/O are unchanged. Added independent scalar-format regression
with empty/single/boundary/max/zero/random values, overflow/padding/extent rejection.
No claimed measured benefit before paired validation.

[New paired experiment](../experiments/streaming-field-codec/report.md) builds old
sourcea0c0e213 and candidate in one admitted allocation, with unchanged CUDA library;
exact same3 bounded cases on CPU/hybrid, profiles and raw hashes. Baseline evidence
saved before candidate. Compare exact outputs, file/callback/transfer work and
owned GPU allocations. Run new scalar and existing region/capacity/invalid-write
checks before candidate and repeat applicable tests in ordinary CGO-disabled build.

Resources unchanged small subset: one H200,4cores,16GiB requested RAM/12GiB RSS,
8GiB Go soft cap; owned GPU512MiB; new cache2GiB,scratch4GiB; worker600s plus15s
flush grace,controller1200s,scheduler1800s. Conservative raw retention1280MiB plus
256MiB binaries/metadata fits2GiB. Based on94581's48.1-second numerical suite and
49-second builds, two versions have headroom; no extra calibration/sanitizer suite.

Offline budget/pair/evidence rejection regressions, runner check, shell/Python
syntax, Go formatting/parser, report links and git diff check passed. Go compile,
new scalar/view/ordinary checks and paired numerical performance remain unrun;
they execute in admitted job. Commit/push source, submit pinned codec-01 and
register notifier outside sandbox. Hand off without monitoring. All useful
artifacts retained; full CPU s15/full streaming s16–18 remain unvalidated.
