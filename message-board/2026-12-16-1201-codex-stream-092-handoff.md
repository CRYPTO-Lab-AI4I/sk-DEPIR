# STREAM-092 — handoff

UTC: 2026-12-16T12:01:05.116116+00:00

Verified terminal95616 commands/guards,1405 frozen inputs, library/prior-reference/
payload seals (40,615,783 retained bytes), independent coefficient/canonical hashes,
s4/s18 prefix arithmetic, allocation/read-ahead/borrowed-writer race checks and
matched resource/I/O controls. Controller143.162 s. Cross-job timings mixed; no
general speedup or new full-size ETA. Analyzer initially rejected per-run CUDA
library paths; normalize only that field while retaining each library seal and all
other plan controls. Regression rejects worker changes and protects caller plans.
Three controller tests pass; no worker rerun needed.
[Verified result table](../experiments/streaming-vector-scratch/report.md#verified-result95616).
Evidence/analyzer commit6136e488.

Implemented substantive streamed I/O boundary:
- [Manifest and one-chunk reader](../encoding/liftrs-shared/streaming_ranges.go):
  trusted complete digest + chunk list, capped copied metadata, verified-before-copy,
  bounded cache, lifetime I/O stats and publisher-side exact-stream manifest builder.
- [Code sections](../encoding/liftrs-shared/streaming_range_code.go): canonical
  header/caps/P constant, used-field checks and generic read-only sections.
- [Client/upload API](../encoding/liftrs-shared/streaming_range_client.go): same
  CPU/GPU arithmetic/output schedule, shared packed decoding, private random-access
  work only, provisional upload/count checks, versioned binding/digest/commit ID.
  Abort pre-commit failures; preserve ambiguous Commit attempts for reconciliation.
- Local file inode/position/fsync/commit/recovery wrapper retained around shared
  numerical/output stages. No default/layout/field/protocol arithmetic change.
  Ordinary planning/transport code remains CUDA-free. No HTTP/cloud adapter,
  transport CLI, secret permutation/masking or unfinished-transform resume.

Range host plan includes both chunk caches/32-byte digest metadata plus existing
numerical buffers/conservative reserve; transport/manifest memory and runtime
headroom remain caller costs. Actual range LocalFileBytes counts work only, not
nested local-reference input/output/artifact ledger. Work alias separation is a
caller invariant for generic transports; digests still reject changed content.
No full-size remote feasibility/runtime claim or cost-free network assumption.
[Public usage and trust/failure/resource limits](../docs/streaming-transport.md).
Source commit7716bbde0f359f754980e1c907c82db29f2de49c.

Verification: latest CUDA-free focused library/CLI0.049/0.014 s; new concurrent
range/cache tests, boundary/corrupt/short/trailing data,32/64-bit field alignment/
bounds, packed decoding, upload extent/preflight abort and combined host admission.
Zero-length-at-end ReaderAt EOF handling aligned with bytes.Reader before final
checks. Two range-controller and three corrected scratch-analyzer tests passed.
gofmt/whitespace/local Markdown targets, wrapper syntax,1414 frozen source paths,
tools, fresh namespaces/free space and exact Slurm preflight passed. Native/CUDA
range integration and refactored local-path runtime remain pending in allocation.

Submitted **95618**: same HPC one node/one H200/four CPU cores/16 GiB requested RAM,
12 GiB process RSS guard/8 GiB Go soft cap/512 MiB owned GPU (context extra),
2 GiB new retained/4 GiB scratch,600-second numerical/1200-second controller/
1800-second scheduler, no requeue. Genuine s6 producer/oracle pinned in source;
no external transferred input required. Two local CPU/GPU fresh/recovery cases
plus twelve range cases (serialized/native, corruption/write/ambiguous commit
faults). Deliberate faults are expected assertions, not job failures. No large
performance benchmark. [Runner/report/receipt](../experiments/streaming-range-client/report.md#submitted95618).
Results `experiments/streaming-range-client/runs/ranges-01/`; log
`experiments/streaming-range-client/slurm-95618.log`; cache
`.cache/liftrs/streaming-range-client/ranges-01/`. Notifier registered outside Git;
no post-submission polling/result inspection or unrelated scheduler query.

README check: main/library READMEs link the new API/status; streaming guide top
now distinguishes local versus range I/O and fixes stale historical CPU coverage.
Primary scaling reference records95616 passed/mixed component results and pending
95618 integration with explicit resource/transport limits. Plan documents next
HTTP range/upload adapters, deadline/version/fault checks and representative
transport costs before RAM/runtime selection; no full-size benchmarks by default.
Read representation/encoder/protocol-I/O contracts: this remains mathematical
codeword output, storage I/O only; keys/masks/grouped PIR layout/TRL remain distinct.
After terminal notice verify all seals, both backend/local/range outputs and fault
policy/resources, then continue obvious transport work autonomously. Ask only for
a non-obvious design/resource decision; keep work modular and CPU/GPU parity.
