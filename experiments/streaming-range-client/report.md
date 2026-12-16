# Range-input and streamed-output client integration

STREAM-092, December16,2026. **Submitted95618; CPU/GPU integration pending.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller tests](test_controller.py),
[manifest/cache](../../encoding/liftrs-shared/streaming_ranges.go),
[checked code sections](../../encoding/liftrs-shared/streaming_range_code.go),
[range client/upload contract](../../encoding/liftrs-shared/streaming_range_client.go),
[ordinary checks](../../encoding/liftrs-shared/streaming_ranges_test.go),
[CPU/GPU/fault fixture](../../encoding/liftrs-shared/streaming_range_client_cuda_test.go),
[public usage and limitations](../../docs/streaming-transport.md).
Submission/worker records pin literal source, commands, environment and evidence.

## Shared execution and admitted costs

Verified chunk readers replace full local code/input copies; a provisional upload
receives canonical packed bytes without a local output copy. Existing packed
message decoding and coefficient/output stages are shared with the local API.
Local inode/position/fsync/commit/recovery checks stay in its wrapper. Arithmetic,
backend choice, layouts, tile/cache flags and private random-access workspace
remain. CPU-only keeps no CUDA dependency. No full-size transport claim or new
network service is introduced.

One cached chunk plus32-byte digest per chunk for each reader is charged in the
new host ledger. Manifest builder uses strings (up to80 bytes per chunk plus data
buffer) and runs separately; caller manifest/transport buffers and runtime headroom
are extra. Range construction checks trusted metadata caps; full chunk SHA passes
before releasing bytes. Canonical code header/resource caps/P constant and used
field slots/padding are checked. Producer trust remains required for complete
artifact validity and consistency of whole digest/chunks. Underlying ReaderAt
payload counters include verification/re-fetches, not physical network traffic.

Only private workspace is counted in `StreamingRangePlan.LocalFileBytes`; its
nested local-reference numerical ledger is not actual range-path storage. Work
remains necessary for FFT/order operations and must be disjoint/empty/regular.
Transport implementations own remote deadlines/versioning/authentication and
bounded queues. No HTTP/cloud adapter, CLI transport, masking or numerical restart.
Commit binds exact output length/digest, manifests, parameters/options and revision;
pre-commit failures abort, ambiguous commit failures preserve reconciliation state.
These are explicit deployment/integrity contracts, not production security claims.

## Necessary validation, not a performance benchmark

Use genuine s6 discovery/preprocessing and independent scalar Go convolution/
coordinate packing. Two ordinary local CPU/GPU fresh+completed-output recovery
cases guard the refactored shared stages. Twelve range cases: each CPU/GPU with
serialized/native cache choices and deliberate code/input corruption, upload
write failure and ambiguous commit failure. Successful output must match local
output and the independent oracle; corruption/write errors must not commit;
commit-attempt errors must not abort potentially published state. Native mode
also exercises explicit tile borrowing; CUDA enables GPU blocks. Producer/test
arrays and an in-memory upload buffer are fixture conveniences, not client-memory
measurements. Test output is3072 bytes; no full-size database or network endpoint.

Ordinary tests check digest metadata isolation, chunk boundaries/uneven tails,
corrupt/short/trailing data, host admission and packed range decoding. The source
reader has a mutex; focused race tests cover common source/packed input paths.
Source/manifest construction happens before invocation; result encoding times
include fetched-chunk verification, all numerical stages and provisional writes,
backend setup/commit are separate. Preserve CPU profile, exact requests and all
completed case records. Tiny timers verify accounting, not an extrapolation.

## Resources, preflight and reproduction

Unchanged HPC admission: one node/one H200/four CPU cores/16 GiB requested RAM,
12 GiB process RSS guard/8 GiB Go soft cap/512 MiB owned GPU cap (context extra),
2 GiB new retained cache/4 GiB scratch,600-second numerical test plus15-second
shutdown,1200-second controller/1800-second scheduler, no requeue.
Go1.27.3/GCC14.2.0/CUDA12.9.1(sm90). Existing95616 controller took143.162 seconds;
this much smaller numerical workload plus native build/races is estimated at2–8
minutes, not a bound. No large discovery/cache generation. s6 scalar reference is
small and previously validated by the local API experiments.

Focused CUDA-free library/CLI checks passed0.053/0.014 s; controller checks passed.
Current integration remains pending. Check source/API/tool paths, fresh namespaces,
free space, shell syntax and exact scheduler request before submission. Worker's
source snapshot/build checks all participating paths. Counted phase/completion/
expected-error events and periodic resources are saved; no agent monitoring.
Source/data/profiles remain outside Git when large; small evidence is committed
after verification. Deliberate fault cases are expected assertions, not job failures.

```sh
python3 -B -m unittest discover -s experiments/streaming-range-client -p test_controller.py
python3 -B experiments/streaming-range-client/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-range-client/slurm-%j.log experiments/streaming-range-client/run.sbatch ranges-01 --revision <full-commit>
python3 -B experiments/streaming-range-client/analyze.py
```

Expected results `runs/ranges-01/`; log `slurm-<job>.log`; retained cache
`.cache/liftrs/streaming-range-client/ranges-01/`. Verify frozen source/library/
payload seals, local/range hashes, faults and capacity accounting after notice,
then implement actual bounded transport adapters and component measurements.


## Submitted95618

[Receipt](submission.json) pins literal source
`7716bbde0f359f754980e1c907c82db29f2de49c`;1414 frozen build inputs checked.
Tools/source paths, fresh namespaces, free space, local checks, shell syntax and
exact scheduler preflight passed. No transferred input needed: small genuine s6
producer and independent scalar oracle are pinned in the frozen source, with raw
artifacts retained by the worker. Latest ordinary library/CLI0.049/0.014 s.

Results `runs/ranges-01/`; log `slurm-95618.log`; retained cache
`.cache/liftrs/streaming-range-client/ranges-01/`. Unchanged admitted resources;
notifier registered outside Git. No agent polling or post-submission result
inspection. Verify local/range hashes, deliberate-fault policy, resources,
source/library/payload seals and profiles on terminal notice; continue bounded
HTTP/upload adapters and transport cost measurements after that integration gate.
