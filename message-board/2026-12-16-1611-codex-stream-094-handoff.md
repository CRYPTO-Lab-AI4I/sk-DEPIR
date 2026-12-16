# STREAM-094 — handoff

UTC: 2026-12-16T16:11:50.404273+00:00

Verified terminal95770:1414 frozen build inputs/library/payload seals (215,254
retained bytes), ordinary/race checks, two local CPU/GPU fresh/recovery cases and
twelve range cases. Four valid serialized/native CPU/GPU outputs matched independent
Go oracle; eight source corruption/write/ambiguous-commit faults obeyed abort/
publication policy. No guards fired; controller88.774 s. Sampled process RSS across
range suite144.652 MiB, not per-case RSS or a full-size client claim. Private work
plan8 KiB; host plans9.087/9.099 MiB, owned GPU78.602 KiB excludes context. Source
code18,769 bytes, input442 bytes/output3072 bytes. Tiny times are integration
accounting, not backend performance projections. Original95618 failure remains.
[Verified report/table](../experiments/streaming-range-client/report.md#verified-result95770).
Evidence commitf2acf7f2.

User explicitly chose **keep upload generic until storage is selected** in response
to the asynchronous storage question. Do not invent a cloud upload/commit wire
protocol or request credentials. Continue input/constraint work independently.

Implemented [HTTP ReaderAt](../encoding/liftrs-shared/streaming_http.go): explicit
size/request cap/deadline, parent context cancellation, exact206/Content-Range/
extent/identity encoding, optional strong ETag/If-Match, bounded redirects without
HTTPS downgrade. No constructor requests, chunk buffer, retry/prefetch worker or
cloud dependency. Uses the existing verified-chunk reader. Request URL wrappers
stripped from errors; caller transport/policy errors remain caller-owned. Ordinary
mock-transport tests cover corruption, headers, weak/duplicate/changed tags,
short/trailing body, request/body deadline, cancellation, cap and redirects.
HTTP transport/header/TLS/socket buffers require caller headroom.

Shared CPU/GPU range fixture now switches only its source factory to real loopback
HTTP, saving separate namespaces/files and the same independent output/fault cases.
Common-host64-MiB virtual transfer probe compares64-KiB/1-MiB/4-MiB chunks with0/
1-ms server delay. One1-MiB server slab, bounded client cache, chunk+whole hashes;
no retained64-MiB object or real-network/consumer throughput claim. Manifests and
profiles saved/sealed. Setup/checkpoint/analyzer helpers reused with defaults
preserved, and95770 reverified after refactoring. Source commit
8216005524e7ae57bd39880947d490205f621aa1.

Checks: latest CUDA-free library/CLI0.039/0.015 s; three HTTP-controller and three
shared range-controller tests passed. gofmt, whitespace/local Markdown paths,
wrapper syntax,1421 frozen source/API paths, tools, fresh namespaces/free space
and exact scheduler preflight passed. No external endpoint or message sent.
Native loopback backend/transport validation remains pending in allocation.

Submitted **95786**, unchanged HPC one node/one H200/four CPU cores/16 GiB requested
RAM/12 GiB process RSS guard/8 GiB Go soft cap/512 MiB owned GPU (context extra),
2 GiB new retained/4 GiB scratch,600 s numerical cutoffs(local120/HTTP encoding360/
transport120,each plus15 s shutdown),1200-second controller/1800-second scheduler,
no requeue. [Current report/receipt](../experiments/streaming-http-input/report.md#submitted95786).
Results `experiments/streaming-http-input/runs/http-01/`; log
`experiments/streaming-http-input/slurm-95786.log`; cache
`.cache/liftrs/streaming-http-input/http-01/`. Notifier registered outside Git;
no post-submission polling/result inspection or unrelated scheduler query.

README check: main/library READMEs and streaming guides now show95770 passed and
HTTP input implemented with validation pending; primary scaling reference has
current small evidence/units and no full-size ETA changes. Corrected stale byte-
capacity wording to acknowledge full CPU s17/GPU s16/s17 compact measurements.
Transport documentation links API/RFC/Go semantics and distinguishes strict bounded
policy, trusted manifests, caller buffers and missing public-service validation.

After terminal notice verify source/library/payload/manifest seals, local/HTTP
outputs, expected faults, requests/bytes/cache and profiles. Interpret loopback
chunk/latency costs narrowly; keep output generic. Continue RAM/compute/transport-
aware selection using component confidence and historical endpoints, with source
caches/metadata and caller transport/output reserve charged. Do not treat local
full-code verification/fsync setup costs as lazy network verification/remote commit.
Keep uncalibrated regions explicit and faster fitting configurations available;
no full-size benchmarks per memory point or default trade-offs without evidence.
