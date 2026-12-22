# Lift-RS implementation

The maintained preprocessing/client paths share representations,orchestration
and kernels. Start with the[workflow map](../docs/implementation.md),then the
[client API](../docs/streaming-client.md) or[preprocessing guide](../docs/preprocessing.md).
The project remains an academic prototype targeting TRL5;entry-point ownership
is distinct from validation or production-security claims.

| Directory | Responsibility |
|---|---|
| [liftrs-shared](liftrs-shared/README.md) | Go public APIs,preprocessing/client orchestration,resource plans,verified I/O,field representations and scalar references |
| [liftrs-cpp](liftrs-cpp/README.md) | Native CPU kernels and bindings,including wide streaming execution |
| [liftrs-cuda](liftrs-cuda/README.md) | Optional GPU kernels and dynamic binding |
| [liftrs-mpi](liftrs-mpi/README.md) | Optional bounded MPI transport for delegated preprocessing |
| [liftrs-go](liftrs-go/README.md) | Pure-Go transform kernels and bounded references |
| [cryptoref](cryptoref/README.md),[appref](appref/README.md) | Independent cryptographic/application-layout references |
| [rme_legacy](rme_legacy/README.md) | Historical RM sources;separate from the maintained Lift-RS workflow |

## Client encoding

Import `github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-shared` (package `liftrs`).
`RunStreamingEncoding` composes verified code/message range readers,explicit
configuration/compute/RAM/disk limits,a fresh private workspace and caller-owned
upload. HTTP bounded ranges are implemented;upload remains a generic interface
until a provider is chosen. Intermediate data still needs random-access storage.
CPU-only execution needs no CUDA. Numerical kernels,storage helpers and packing
remain shared across backends.

The[configuration tool](../tools/encoding_config/README.md) is self-contained and
uses sealed,provenance-linked model data. It does not import experiment scripts
or allocate numerical backends. Configurations remain qualified predictions,not
a universal fastest selector. A Go application may supply trusted configs or its
own estimator without Python. `cmd/pir-calibrate` provides short service probes.

For local-file workflows use[`cmd/pir-encode`](../cmd/pir-encode/README.md).
Keep local recipes distinct from range-client configuration portfolios. Resident,
compact,streamed,disk and cached alternatives retain their own memory/parameter
limits and validation;one run's selected schedule does not obsolete other paths.
Completed-output recovery is separate from unfinished transforms,which cannot
resume in the streaming client. Secret permutation/masking remains deferred there.

## Delegated preprocessing

[`cmd/pir-preprocess`](../cmd/pir-preprocess/README.md) runs its same-node session;
[`cmd/pir-preprocess-mpi`](../cmd/pir-preprocess-mpi/README.md) wraps distributed
GPU preprocessing. MPI/CUDA dependencies are explicit server build tags,not
ordinary client requirements. Resource admission and trusted cache/manifest
verification remain mandatory. The MPI transport implementation is outside
`experiments/`;its historical import is a compatibility shim.

## Evidence and retained alternatives

Full s17 CPU/GPU encoding and full s18 distributed preprocessing have verified
results. Full s18 streaming encoding97916/97917 remains pending;do not infer
success from source support or configuration planning. The maintained
[capacity/results reference](../docs/encoding-status.md) distinguishes measurements,
projections,hardware and pending work. Historical laptop results remain separate
from HPC. [Development handoff](../docs/development-handoff.md) preserves the
original laptop-to-HPC transition and cache provenance.

Library `_test.go` scalar/integration/profile helpers do not compile into runtime
binaries. Measurement drivers,test inputs,Slurm scripts and historical experiment
source remain under `experiments/`. They call the library rather than implement
a second encoder. Older JSON/basis APIs,Go transforms and RM references retain
their documented limits;they are not aliases for the current wide streaming path.
Historical `make test`/RM comparison targets may have legacy dependencies;build
and validate maintained commands directly using their documented build tags.
