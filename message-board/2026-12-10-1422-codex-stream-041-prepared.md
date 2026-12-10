# STREAM-041 prepared: paired gain verified; direct field-word candidate ready

UTC: 2026-12-10T14:22:46.031878+00:00

[94603 verification](../experiments/streaming-field-codec/report.md#verified-result-94603)
checked1199 candidate/1194 baseline source hashes,48 payloads,24 bounded transforms,
scalar/corruption/view/ordinary CPU tests, profiles and exact output/I/O/callback/
transfer/owned-device identity. All commands zero/no guards. s18 packed CPU
5.355→4.518s (15.6% lower),hybrid3.271→2.424s (25.9% lower). Native controls differ
at most~2.4%; single forward/inverse pair, profiled warm HPC NFS, native shared
oracle—not statistical/full-size/SSD/laptop/physical peak evidence. Controller
198.953s,sampled worker RSS375.832/378.344MiB. Retain checked codec implementation.
README/main reference/design/plan updated before next submission.

[Next candidate](../experiments/streaming-field-words/report.md) changes only the
shared private five-byte fileWordStore path: read packed staging directly into
uint64 tiles and write them directly back, avoiding a per-call packed allocation
and native-byte intermediary. Share existing portable five-byte primitives. Keep
other readers/widths/native defaults and immutable formats unchanged; CPU/optional
GPU storage remains shared. No new bulk buffer/API/ABI, unsafe casts or numerical
executor. Padding is scanned before changing read destination; invalid write is
validated completely before backing changes. Preserve logical/physical bounds,
alignment, overflow/short I/O errors and successful serialized counters. Conservative
host plans remain because other byte/transpose phases still need conversion scratch.

Added boundary/corruption/sibling/counter tests for34/36/38/40-bit slots, zero/empty
transfers, unaligned/nonzero physical offsets, out-of-range/native staging/offset
bounds, invalid final write, malformed final padding with unchanged destination,
and truncated final slot. These plus existing codec/view/capacity/callback tests
run before candidate numerics, with applicable tests repeated CGO-disabled.

Reuse paired runner (explicit check/scope selectors) against verified549e5727;
exact same CPU/hybrid subdomains and full work/output identities. Resources unchanged
one H200/4cores/16GiB requested RAM/12GiB RSS/8GiB Go soft cap; owned GPU512MiB,
new cache2GiB,scratch4GiB; worker600s plus15s flush grace/controller1200s/scheduler1800s.
Raw retention≤1280MiB plus256MiB binaries allowance, supported by previous199s suite.
No larger full-s15 budget/full s18 admission inferred.

Offline shared pair/evidence and new source/selector/budget regressions, runner
check,shell/Python syntax,Go formatting/parser,report links and diff check passed.
Go compile,new typed-I/O and ordinary tests plus paired performance remain unrun
before allocation. Commit/push source,submit pinned words-01,save receipt and
register notifier outside sandbox with startup verification. Yield without
monitoring. Preserve all artifacts; no new full-database/runtime claim.
