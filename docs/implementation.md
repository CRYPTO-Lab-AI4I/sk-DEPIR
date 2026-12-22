# Maintained implementation paths

The library and commands below are the paths for further development and
integration. “Maintained” identifies ownership and supported entry points;the
project remains an academic prototype targeting TRL5. It does not certify
production security,full paper coverage or completed s18 encoding. The
[scaling reference](encoding-status.md) remains authoritative for measured results,
projections and pending jobs. CPU97916/GPU97917 use pinned source and are unaffected
by this source-layout refactor;their results have not been inspected here.

## Directory responsibilities

| Path | Responsibility |
|---|---|
| `encoding/liftrs-shared/` | Public APIs,shared client/preprocessing orchestration,representations,resource planning,verified I/O and independent scalar references |
| `encoding/liftrs-cpp/` | Native CPU kernels and bindings,including wide streaming execution |
| `encoding/liftrs-cuda/` | Optional GPU kernels and dynamic binding |
| `encoding/liftrs-mpi/` | Optional bounded MPI transport for delegated preprocessing;Go/cgo plus system MPI |
| `encoding/liftrs-go/` | Pure-Go transforms and references;retain their distinct admission/performance limits |
| `cmd/pir-preprocess/` | Same-node server preprocessing command |
| `cmd/pir-preprocess-mpi/` | Distributed GPU server preprocessing command and rank launcher |
| `cmd/pir-encode/` | Local-file encoding/plan/recovery command;remote range input is a separate API |
| `cmd/pir-calibrate/` | Short CPU/optional GPU hardware service probes |
| `tools/encoding_config/` | Self-contained Python configuration/profile models and immutable calibration inputs |
| `encoding/cryptoref/`,`encoding/appref/` | Separate permutation/masking and application-layout correctness references |
| `encoding/rme_legacy/` | Historical RM sources;not the maintained Lift-RS workflow |
| `experiments/` | Reproducible measurements,profiles,test inputs,HPC admission/Slurm controllers and trial paths |

Numerical algorithms are shared,not copied into a new “settled” encoder. File
names in the shared package distinguish phases/backends. Moving all helpers into
new packages would require unnecessary API/visibility changes;responsibility and
build boundaries are documented here instead. Optional implementations that fit
a real resource/backend use case remain configurable;not selected in one run does
not imply dead code. Numerical reference/profiling `_test.go` files are excluded
from library builds and remain beside implementations where useful.

## Delegated GPU preprocessing

Use[the same-node command](../cmd/pir-preprocess/README.md) for its explicit s≤17
policy,or[the distributed command](../cmd/pir-preprocess-mpi/README.md) through s18
in source. Both use shared preprocessing algorithms and explicit GPU/native
executors. The distributed transport now lives in `encoding/liftrs-mpi`,not an
experiment package. Resource policy,rank agreement,verification,checkpoint binding,
publication and source trust remain in `liftrs-shared`.

```sh
# Configure the MPI/CUDA compiler environment for your host first.
CGO_ENABLED=1 CC=mpicc CXX=mpicxx go build \
  -tags liftrs_cpp,liftrs_cuda,liftrs_mpi -o pir-preprocess-mpi ./cmd/pir-preprocess-mpi
./pir-preprocess-mpi --config /absolute/reviewed-job.json --check-config
# Execute only within an admitted allocation;the command README specifies rank launch.
```

No experiment directory is needed to compile these runtime packages. Example
policies,flag meanings,resource checks,randomness,profiles and restart restrictions
are in the command READMEs. MPI/GPU software belongs only to that toolchain.
The completed s18 preprocessing measurement used16 H200 GPUs/eight HPC nodes;
capacity or old admission does not authorize another allocation. Historical HPC
controllers remain experiments because node selection,quotas,job IDs,benchmark
fixtures and machine-specific guards are not portable library policy.

## Streaming client encoding

The application entry is `liftrs.RunStreamingEncoding` in
[`streaming_encode.go`](../encoding/liftrs-shared/streaming_encode.go).
Its[usage and ownership contract](streaming-client.md#single-selection-and-encoding-entry-point)
compose already verified code/message readers,trusted configs,RAM/disk/compute
constraints,a fresh private workspace and caller-owned `StreamingUpload`.
Preview selects/reports without workspace creation,backend initialization or
source payload I/O. CPU-only does not compile/load CUDA;GPU remains explicit.

| Stage | Shared source |
|---|---|
| Trusted manifest/chunk verification | `streaming_ranges.go` |
| Code header/field checks | `streaming_range_code.go` |
| HTTP bounded range adapter | `streaming_http.go` |
| Budget/model/config selection | `streaming_range_policy.go`,`streaming_range_model.go`,`streaming_range_selection.go` |
| Backend composition | `streaming_backend_cpp.go`,`streaming_backend_cuda.go` |
| Coefficients and transforms | `streaming_coefficients.go`,`streaming_fft.go` and shared field/storage helpers |
| Canonical packing/output | `streaming_consuming.go`,`streaming_output.go` |
| Provisional upload/commit contract | `streaming_range_client.go` |

The storage service remains a byte/record I/O endpoint. Its upload protocol is
caller-supplied;we have not chosen a provider. The full-s18 benchmark's NFS sink,
seeded plaintext generator and Slurm controller stay experimental test adapters,
not a second encoding implementation or a provider default. Verified input
manifests must come from a trusted producer;checksums are not code validity or
protocol authentication. Input manifest production is accounted separately.

Use the[maintained config generator](../tools/encoding_config/README.md) to export
configurations. It reads a self-contained,integrity-checked model bundle with
historical provenance,never imports experiment code. `cmd/pir-calibrate` measures
short service points;caller profiles and within-range interpolation adjust the
explicit model. Ordinary builds and the Go API can use trusted prebuilt configs
without Python. Full s18 encoding remains pending;the laptop task remains open.

Private intermediate files still require random access and substantial SSD space.
More RAM does not eliminate every transpose/output constraint. Faster fitting
validated alternatives remain available;slower memory modes stay explicit.
Unfinished streaming transforms cannot resume;source-bound completed-output
publication is distinct from recovery of partial work. Never interpret retained
files as automatically resumable checkpoints. Secret permutation/masking is still
deferred from this mathematical streaming path.

## Local-file client and useful alternatives

[`cmd/pir-encode`](../cmd/pir-encode/README.md) wraps the local-file API,including
planning and completed-output recovery. It is not a cloud-upload CLI. Retain the
resident CPU/multi-GPU,compact,streamed and disk choices with their own limits and
validation;they are not interchangeable capabilities. The config tool currently
prices a bounded streaming family,not every resident/native-memory alternative.
The main[capacity/results tables](encoding-status.md) distinguish those modes.

## Compatibility and review

`experiments/distributed-root/mpi` is a thin type/function compatibility shim.
Old config-generator/model/test entry points under `experiments/streaming-local-config`
forward to the maintained modules. There is one runtime implementation of each;
historical source pins continue to reconstruct original files through Git objects.
Do not rewrite measured records or their source paths to claim a post-move run.

Focused checks cover MPI closed-handle/logging policy,ordinary/native command
boundaries,exact configuration controls,Go selection replay and isolated tools
without an experiment tree. A source-import regression rejects any `cmd/` or
`encoding/` runtime import of an experiment package across all build tags.
These are refactoring checks,not another full numeric scaling benchmark. Existing
CPU/GPU evidence is reused because numerical code/options were not changed.

### Focused refactor validation

```sh
python3 -B -m unittest discover -s tools/encoding_config/tests -p 'test_*.py'
CGO_ENABLED=0 go test ./encoding/liftrs-shared \
  -run '^TestImplementationImportBoundary$' -count=1
CGO_ENABLED=1 CC=mpicc CXX=mpicxx go test -tags liftrs_mpi \
  ./encoding/liftrs-mpi ./experiments/distributed-root/mpi
CGO_ENABLED=1 CC=mpicc CXX=mpicxx go test \
  -tags liftrs_cpp,liftrs_cuda,liftrs_mpi \
  ./cmd/pir-preprocess-mpi ./encoding/liftrs-shared \
  -run '^Test(ImplementationImportBoundary|DistributedJobAdmission|CommandResources)$'
```

Eight Python checks pass,including32 exact legacy configuration/ledger controls,
profile rebases,isolated CPU/GPU config export and checksum-failure rejection.
The maintainer snapshot reproduces every installed JSON byte from sourceea56a0d7.
Ordinary Go command/client checks and one profile-backed CPU/GPU metadata selection
replay pass;the latter covers14 RAM/backend selections and six compute-cap previews.
MPI closed-handle/settings/logging tests and the tagged preprocessing build/checks
pass without MPI initialization or GPU allocation. An initial cold tagged-test
compile reached the29-second local cutoff;the warmed focused run passed. OpenMPI
compiler-wrapper socket diagnostics under the sandbox did not fail these checks.
No live multi-rank/GPU numerical rerun was performed:transport/native bodies are
preserved and algorithms/options did not change. Prior evidence is retained with
its original source pin;this is not a new performance measurement.
