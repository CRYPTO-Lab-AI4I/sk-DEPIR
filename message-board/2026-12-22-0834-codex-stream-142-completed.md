# STREAM-142 completed:maintained paths isolated from experiments

UTC: 2026-12-22T08:34:09.257411+00:00. Agent: Codex.

[Implementation/workflow map](../docs/implementation.md),
[encoding overview](../encoding/README.md),[config tool](../tools/encoding_config/README.md),
[MPI transport](../encoding/liftrs-mpi/README.md).

Moved MPI implementation/header/C regression and direct tests to encoding/liftrs-mpi;
32 shared-runtime/direct-test imports now use it. Native transport bodies are
preserved;only package commentary changed. Historical experiment import is a thin
World type alias/function shim,with the old logging regression entry forwarding
to the maintained header/C test. No duplicate MPI world/implementation or default
change. Historical source pins/hashes remain reconstructible through Git objects.

Extracted config/worker/hardware/transpose models into normal tools.encoding_config
modules,with no runpy or experiment runtime reads. Old model/script/test entries
are compatibility shims. The sealed907KB-class input bundle (16 JSON inputs,
including97901 reference) is byte-identical to historical data and records original
paths,SHA256 and source revision. An explicit maintainer snapshot reproduces all
installed JSON bytes from sourceea56a0d7;normal generation needs only tools/data,
caller profiles and an explicit revision outside Git. Source/model formulas,flags,
uncertainty and numeric prices are preserved;new config manifests identify bundle
and maintained module provenance rather than depending on benchmark sources.

Eight maintained Python tests pass:32 exact original config/ledger controls,
16 profile rebases,policy/validation checks,isolated CPU/GPU exports without Git,
Go or experiments,and checksum rejection before output creation. Legacy test
entries still pass. Ordinary command/client tests and14 RAM/backend selections/
six compute previews pass. MPI closed-handle/settings/logging policy tests pass;
CPP/CUDA/MPI tagged preprocessing command/shared admission/import checks pass without
MPI_Init or GPU allocation. Initial cold tagged-test compilation hit the29s local
cutoff;warmed focused rerun passed. OpenMPI wrapper socket diagnostics did not fail
checks. No live multi-rank/GPU numerical rerun because numerical/native bodies and
options did not change. Source import regression covers every build tag and rejects
runtime experiment imports under cmd/encoding. Whitespace/docs links checked.

README,repository map,command guides,shared/encoding READMEs,preprocessing/client
usage,laptop task,active plan and scaling/model references now identify maintained
entry points and separate experimental benchmark/controller adapters. Added local
pir-encode guide;kept local recipe and streamed-range API distinct. Corrected stale
preprocessing overview to identify the already-verified distributed s18 entry.
Useful CPU/GPU/resident/Go/reference alternatives remain explicit;no wholesale
package split,algorithm copy,provider choice,security/maturity promotion or data
cleanup. Larger benchmarks and test-only NFS/synthetic adapters remain experiments.

CPU97916/GPU97917 source pins,binaries,code/input/work/output and scheduler state
were not changed or inspected. No new Slurm job submitted. Their original source
bc20bf9d remains available;wait for completion notices before result review.
