# Historical MPI import

The maintained bounded MPI transport is now in
[`encoding/liftrs-mpi`](../../../encoding/liftrs-mpi/README.md).
This package is a compatibility shim for historical experiment sources;it contains
no MPI implementation. New preprocessing code imports the maintained package.
`World` is a type alias,so communicator ownership/methods remain shared.

The legacy `TestChunkProgressLogging` entry compiles the maintained header/C test;
other transport tests live with the maintained implementation. Original source,
measurements and build pins remain recoverable in Git history. Do not reinterpret
historical source hashes as hashes of the shim. In-flight jobs use their pinned
source snapshots and are unaffected.
