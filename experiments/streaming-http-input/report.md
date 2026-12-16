# Bounded HTTP input and chunk costs

STREAM-094, December16,2026. **95786 verified: local/HTTP CPU/GPU integration and six chunk probes passed.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller tests](test_controller.py),
[HTTP ReaderAt](../../encoding/liftrs-shared/streaming_http.go),
[ordinary protocol tests](../../encoding/liftrs-shared/streaming_http_test.go),
[shared CPU/GPU range fixture](../../encoding/liftrs-shared/streaming_range_client_cuda_test.go),
[loopback server and transport probe](../../encoding/liftrs-shared/streaming_http_profile_test.go),
[API usage and limits](../../docs/streaming-transport.md#http-range-input).
Submission/worker records pin literal source, commands, environment and evidence.
The [underlying range client95770 passed](../streaming-range-client/report.md#verified-result95770).
User chose to keep upload generic until storage is selected; no cloud commit
protocol, external write or credentials are introduced.

## Adapter and resource contract

Synchronous single-range GET with a positive request deadline and parent context.
No request in constructor. Caller specifies trusted object size, request cap and
optional strong ETag. Require exact206/Content-Range/start/end/object extent,
identity encoding and optional matching ETag/If-Match. Reject full-object fallback,
duplicate/bad headers, wrong length, short/trailing bodies and cancellation.
Read into the existing caller chunk buffer, with one-byte trailing-body detection;
trusted chunk digest checks precede exposing data. Request error wrappers omit
the requested signed URL. Caller transport errors/policies remain caller-owned.

Client redirect policy is retained with a ten-hop limit and no HTTPS downgrade.
Transport pools/header/TLS/socket buffers, authentication and proxy policy remain
caller costs outside the existing cache/metadata plan. No automatic retry/prefetch
worker or whole-payload buffer. CPU/GPU numerical code and generic upload contract
remain shared. Reuse local validation/checkpoint setup rather than another encoder.
[HTTP semantics](https://www.rfc-editor.org/rfc/rfc9110.html#section-14) and
[Go client behavior](https://pkg.go.dev/net/http#Client) inform the checks; refusing
legal200 range fallback is this client's bounded-resource policy.

## Necessary integration and controlled transport probe

Two local CPU/GPU fresh/recovery cases precede twelve real loopback-HTTP range
cases. Shared genuine s6/N4096/K589 discovery/preprocessing and independent scalar
Go oracle; serialized/native choices, code/input corruption, failed write and
ambiguous commit policies. Successful HTTP output must match local output and the
independent oracle. Native uses explicit borrowing; GPU uses GPU blocks. Record
per-case results/profiles and preserve local passes before HTTP phases.

Ordinary in-memory RoundTripper tests cover boundaries, headers, weak/duplicate/
changed ETags, encoding, full responses, short/trailing body, request/body deadlines,
parent cancellation, downgrade redirects, request cap and verified-chunk corruption.
They make no network requests. Separate real loopback integration exercises the
actual HTTP stack and both encoding backends; do not infer one backend from another.
No public/Hugging Face endpoint validation, consumer network or full-size encoding.

The common-host transport probe transfers64 MiB from a deterministic virtual
object at64-KiB/1-MiB/4-MiB chunks, with0/1-ms server delay per request. Six samples
include HTTP delivery, per-chunk SHA and a complete output SHA; manifest generation
is outside timers and separately recorded. Source bytes/requests/cache+metadata
are exact and all output hashes must match. A1-MiB repeated server slab avoids
retaining a64-MiB artifact; its generator and all manifests/regeneration parameters
are retained in source/results. No useful expensive preprocessing is discarded.

These are loopback/combined-server-client profiled measurements, not real network
bandwidth or encoding runtime. A1-ms server delay is controlled fixture delay,
not measured internet RTT. Sampled process RSS includes server, client, both
backends/context and fixture arrays. Source `ResidentBytes` counts only its cache/
digests; transport memory is additional. Do not extrapolate a full-size ETA or
promote a chunk policy solely from synthetic throughput. Use the data to assess
request latency versus extra source memory with those limits visible.

## Budget, checks and reproduction

Unchanged HPC admission: one node/one H200/four CPU cores/16 GiB requested RAM,
12 GiB process RSS guard/8 GiB Go soft cap/512 MiB owned GPU cap (context extra),
2 GiB new retained cache/4 GiB scratch,1200-second controller/1800-second scheduler,
no requeue. Numerical test cutoffs total600 seconds: local120/HTTP encoding360/
transport120, each with15-second shutdown allowance; ordinary/race tests60 seconds.
Go1.27.3/GCC14.2.0/CUDA12.9.1(sm90). Prior95770 controller took88.774 seconds.
Additional HTTP compilation, loopback requests and six small probes are estimated
at3–8 minutes overall, not a bound. No expensive discovery or large database run.

CUDA-free HTTP/range/local API tests passed0.039 s library/0.015 s CLI. Shared
controller checks pass. Header/deadline/corruption tests precede numerical work;
race checks use in-memory transport. Check frozen source/API/tool paths, fresh
namespaces/free space, shell syntax and scheduler request before submission.
Job-side native phase/request-byte progress, resource observations, automatic
limits and profiles remain active. No agent monitoring after submission.

```sh
python3 -B -m unittest discover -s experiments/streaming-http-input -p test_controller.py
python3 -B experiments/streaming-http-input/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-http-input/slurm-%j.log experiments/streaming-http-input/run.sbatch http-01 --revision <full-commit>
python3 -B experiments/streaming-http-input/analyze.py
```

Expected results `runs/http-01/`; log `slurm-<job>.log`; retained cache
`.cache/liftrs/streaming-http-input/http-01/`. Local and HTTP successes are sealed
before the transport probe. Verify frozen source/library/payload seals, both
backend outputs/fault policies, exact requests/bytes, manifests/profiles and
resource ledgers after notice. Then continue RAM/compute/transport-aware policy,
keeping upload generic and unsupported calibration regions explicit.


## Submitted95786

[Receipt](submission.json) pins literal source
`8216005524e7ae57bd39880947d490205f621aa1`;1421 frozen build inputs checked.
Tools/source paths, local tests, three HTTP and three shared controller tests,
fresh namespaces/free space, shell syntax and exact scheduler preflight passed.
Genuine bounded s6 oracle and deterministic virtual transport object are pinned;
no external source or cloud credentials required. Same admitted resources above.

Results `runs/http-01/`; log `slurm-95786.log`; retained cache
`.cache/liftrs/streaming-http-input/http-01/`. Local and HTTP successes are
checkpointed before transport probes; profiles/manifests retained. Notifier
registered outside Git; no post-submission monitoring/result inspection. After
terminal notice verify all seals, both backend/fault cases, manifests and exact
transport counts before interpreting chunk costs. Upload remains generic.


## Verified result95786

[Analysis](runs/http-01/analysis.json), [raw results](runs/http-01/results.json),
[HTTP cases](runs/http-01/http-cases.json), [transport cases](runs/http-01/transport-cases.json),
[submission](submission.json), [Slurm log](slurm-95786.log).
Source `8216005524e7ae57bd39880947d490205f621aa1`; all1421 frozen input seals,
CUDA library,215,238 retained payload bytes, manifests and profiles verified.
Two local CPU/GPU fresh/recovery cases, four successful HTTP encodings and eight
expected source/write/ambiguous-commit faults passed. Controller119.024 s.
Largest sampled command RSS was622.359 MiB during build; HTTP integration151.688
MiB (combined fixture/server/client/backend process, not isolated client memory).
Every command exited0 with no guard violation. Retained reusable fixtures/library
remain in `.cache/liftrs/streaming-http-input/http-01/`; profiles alongside results.

| HPC s6 HTTP mode | CPU API total | GPU API total | Planned host buffers/reserve incl readers | Private work |
|---|---|---|---|---|
| Serialized shared cache |1.396 s |2.092 s |9,528,247 bytes (9.087 MiB) |8 KiB |
| Native full cache with explicit borrowing |0.372 s |0.386 s |9,540,535 bytes (9.099 MiB) |8 KiB |

Four workers; GPU one H200,80,488 owned device bytes (context extra).
These profiled, fixed-order, tiny correctness samples differ in RAM coverage and
borrowing; they do not establish an isolated representation speedup. Input/code/
output were442/18,769/3072 bytes. Independent scalar polynomial and coordinate
oracle matches; no full-size or public endpoint result.

| Verification chunk | Added server delay/request |64 MiB delivery + chunk/whole hashing | Throughput | GETs | Reader cache + digests |
|---|---|---|---|---|---|
|64 KiB |0 ms |0.162861 s |392.973 MiB/s |1024 |96 KiB |
|64 KiB |1 ms |1.249513 s |51.220 MiB/s |1024 |96 KiB |
|1 MiB |0 ms |0.093876 s |681.752 MiB/s |64 |1 MiB +2 KiB |
|1 MiB |1 ms |0.161085 s |397.305 MiB/s |64 |1 MiB +2 KiB |
|4 MiB |0 ms |0.091979 s |695.813 MiB/s |16 |4 MiB +512 bytes |
|4 MiB |1 ms |0.109568 s |584.114 MiB/s |16 |4 MiB +512 bytes |

Each delivered67,108,864 bytes with the same verified complete digest. Manifest
generation0.102–0.106 s is outside transfer timers. This shows request latency
sensitivity on loopback, not internet bandwidth or full encoding speedup. At
large object sizes larger chunks may reduce digest RAM:1 TiB needs about33 MiB
at1 MiB chunks versus12 MiB at4 MiB. Trusted manifests fix chunk boundaries;
clients cannot silently rechunk their existing digests. Source memory excludes
caller transport/manifest copies and runtime headroom.

Next: execute the best admitted calibrated range configuration, debiting source
and transport memory before search and separating fetch/write/commit timings.
Keep upload generic and unknown calibration regions explicit. Full s18 forecasts
and existing full-size tables retain their local-file scope.
