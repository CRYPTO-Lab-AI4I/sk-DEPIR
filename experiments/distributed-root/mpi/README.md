# Bounded MPI transport

This optional `liftrs_mpi,cgo` package is used by distributed preprocessing and
its independent experiments. Calls stay on the initializing OS thread; staging
buffers and message lengths remain bounded. Ordinary client builds require no MPI.

Native `mpi-chunk` diagnostics report progress every30seconds within a long
transport call, plus completion only when that call lasts at least30seconds.
Fast tiled calls are deliberately silent: the caller logs aggregate phase/pass
progress. This avoids a completion line per4096-word tile split into1024-word
MPI chunks. MPI error returns, exact counts, descriptor/payload validation and
ordered proof summaries are unchanged.

[Native policy](progress.h), [exact C regression](testdata/progress.c) and
[Go test driver](progress_test.go). Run `go test -tags liftrs_mpi
./experiments/distributed-root/mpi` with cgo and an MPI compiler configured. Tests
compile the real policy and exercise a million fast calls and long-call timing
boundaries without initializing MPI or allocating a GPU.
