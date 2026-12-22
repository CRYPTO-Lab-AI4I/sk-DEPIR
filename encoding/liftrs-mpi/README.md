# Bounded MPI transport for preprocessing

Go/cgo bindings to system MPI,used by the distributed preprocessing runtime in
[`liftrs-shared`](../liftrs-shared/README.md) and its independent experiments.
This package owns communicators,bounded host transfers and transport diagnostics;
polynomial algorithms and job/resource policy stay in the shared runtime.
Ordinary client builds require neither MPI nor CUDA.

Build explicitly with `liftrs_mpi,cgo` and `CC=mpicc CXX=mpicxx`. `Open` initializes
2..64 ranks and locks the calling OS thread. Calls on its `World` and child
communicators stay on that thread;close children collectively before parents.
The root `Close` finalizes MPI and releases the thread. GPU pointers never enter
MPI;optional bounded host staging is explicit. Check all errors and use the
preprocessing command's fail-fast launcher/resource policy for complete jobs.

Native `mpi-chunk` diagnostics report progress every30seconds in long transfers;
fast tiled calls stay silent. The caller emits aggregate counted phase progress.
[Logging policy](progress.h),[C regression](testdata/progress.c) and
[Go driver](progress_test.go) check timing boundaries and a million fast calls
without initializing MPI or allocating a GPU:

```sh
CGO_ENABLED=1 CC=mpicc CXX=mpicxx go test -tags liftrs_mpi ./encoding/liftrs-mpi
```

This code was relocated from `experiments/distributed-root/mpi` without numerical
or transport changes. The old import is a thin compatibility alias;new code uses
`github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-mpi` (package name `mpi`).
Historical build pins and source hashes refer to their original Git trees.
The retained [distributed preprocessing evidence](../../experiments/distributed-s18-full-preprocessing/report.md)
is not a new post-move multi-node run. See the [maintained workflow map](../../docs/implementation.md).
