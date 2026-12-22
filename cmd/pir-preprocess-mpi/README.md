# Distributed GPU preprocessing command

`pir-preprocess-mpi` is an experimental Linux server entry around the shared
MPI/GPU preprocessing runtime. Bounded transport is maintained in
[`encoding/liftrs-mpi`](../../encoding/liftrs-mpi/README.md);runtime imports do not
depend on experiment packages. [Workflow/ownership map](../../docs/implementation.md). It accepts m=2,s=2..18 in source. **Full s18
preprocessing passed85695** on16 H200 GPUs across8 HPC nodes, recovering completed
discovery from84805; [verified result and limits](../../experiments/distributed-s18-full-preprocessing/report.md#verified-full-s18-result85695-scaling-203).
That admitted run does not grant resources for new runs or validate s18 database encoding. CPU client encoding and the earlier
single-node `pir-preprocess` command are unchanged. No CUDA/MPI dependency is added
to ordinary builds; requesting distributed execution without the explicit build
fails rather than falling back.

```sh
module load gcc/14.2.0 openmpi/gcc/64/4.1.8 cuda12.9/toolkit/12.9.1
CGO_ENABLED=1 CC=mpicc CXX=mpicxx go build \
 -tags liftrs_cpp,liftrs_cuda,liftrs_mpi -o pir-preprocess-mpi ./cmd/pir-preprocess-mpi
./pir-preprocess-mpi --config /absolute/job.json --check-config
# Inside an admitted allocation, create a fresh shared output directory and use
# a fail-fast MPI launcher. rank.sh supplies separate logs and fresh CPU profiles.
srun --mpi=pmix_v3 --kill-on-bad-exit=1 bash cmd/pir-preprocess-mpi/rank.sh \
 /absolute/log-prefix /absolute/pir-preprocess-mpi --config /absolute/job.json
```

The launcher must allocate the agreed cores/host RAM/GPUs and consistent visible
CUDA ordinals. The shared directory and library must exist on every rank; each
process checks them before MPI work. The command is not a scheduler/resource
approval mechanism. Never turn a small example into a full run just by increasing
limits. [Bounded validation](../../experiments/distributed-command/report.md).

Example policy for the admitted **s8,4workers/two H200s** validation (JSON byte
values are bytes, `max_*_words` are element counts):

```json
{
  "spec": {"FieldDegree": 8, "Dimension": 2, "CurveDegree": 5},
  "ranks": 4,
  "directory": "/absolute/fresh-shared-output",
  "library": "/absolute/libliftrs-cuda.so",
  "device": 0,
  "device_bytes": 67108864,
  "max_local_words": 16384,
  "max_good_words": 65536,
  "max_root_words": 65536,
  "max_archive_words": 0,
  "rss_bytes": 1073741824,
  "host_reserve_bytes": 805306368,
  "storage_bytes": 33554432,
  "file_bytes": 33554432,
  "deadline_seconds": 220,
  "newton_input": "prefix",
  "spectrum": "stream",
  "discovery_result": "stream",
  "proof_log": "trace"
}
```

All memory/log modes are explicit. `dense` Newton inputs, `resident` spectrum and
`resident` discovery results remain selectable; resident discovery also needs a
nonzero archive-element cap. Streaming/prefix policies are not silently selected
when a faster resident path fits. `trace` retains full proof rows and summaries;
`summary` retains bounded ordered hashes/counts, preserving runtime checks;
`full` keeps historical full rows without summary hash work. Logging costs are
not assumed free. Native progress defaults to bounded Taylor logs and enabled CPU
progress; explicit existing environment settings are retained.

Cold discovery uses `crypto/rand.Reader`. `--test-seed=N` explicitly selects
reproducible validation sampling and must not be mistaken for secure randomness.
Experiment receipts retain the exact command/seed; direct users must retain their
launch configuration/source/library provenance too.

Restart in a **different fresh output directory**, adding `resume_directory`,
`source_sha256` and `known_prefix` to the same code/rank/mode policy. The source
hash is that of the trusted original `sN-checkpoint-source.json`, not a digest
accepted from an untrusted producer. Root and selected Newton manifests bind it;
rank0 hashes support once, all ranks agree metadata and validate their own shards.
The shared numerical tail finishes Newton, verifies the full identity, and publishes
code/generator with a reused immutable archive. Same-filesystem hard links are
required. Keep the old cache immutable while aliases exist. No resharding or
recovery from unfinished discovery/root construction is implemented.

The command owns MPI on its calling thread and aborts peers on runtime failure.
Profiles are mandatory, fresh and per rank. Its one-second watchdog checks peak
RSS, elapsed time and logical output storage; SIGTERM/resource failure flushes the
profile, exits nonzero and leaves completed commits. Use a fail-fast launcher so
peers terminate too. This sampler can overshoot briefly and is additional to Slurm
hard limits; it is not a complete memory model. Filesystem walks tolerate names
renamed during atomic commits; symlinks in owned output are rejected. File-size
rlimits cover profiles as well as payloads. Profiles/logs are outside the output
storage budget and must have their own admitted controller storage.

Once exact K is known, before GPU discovery allocations, admission accounts for
all canonical payloads, compact root/Newton checkpoints, logical archive aliases
and bounded metadata. It repeats before later root/Newton phases. Existing list,
local-shard, rounded root-stage and actual CUDA owned-byte guards remain. Admission
checks named allocations and runtime RSS. The full s18 run measured maximum
worker RSS129.573 GiB under a400 GiB guard, with864 GiB requested RAM/node.
Whole-node/page-cache and device high-water usage remain unmeasured; alternate
packing needs its own review. This measurement does not establish TRL5 acceptance.


Host phase admission also requires `host_reserve_bytes`: an explicit allowance for
native/MPI/CUDA-context/runtime state, retained predecessor arrays and GC/allocator
slack. It is not a memory allocation or measured bound. The command emits named
inventories using actual capacities/counts/rounded root domains and rejects phases
whose named bytes plus this allowance exceed `rss_bytes`. [Model and proposed
validation](../../experiments/distributed-host-admission/report.md). Earlier frozen
configurations need this field added to run against the new experimental schema.
No forced GC or automatic switch to a slower mode is introduced. The full s18
run used192 GiB reserve/worker; this is a configured allowance, not measured memory.
Aggregate/cgroup headroom for alternate packing remains unvalidated.


Recovery selectors now cover existing durable boundaries: `known_prefix=0` loads
completed discovery from its sealed archive, `1` restores only the normalized
root (initial inverse constant1), and `>=2` loads the corresponding committed
Newton prefix. All use the trusted source hash and unchanged code/rank count.
Cached discovery reads/hashes once on rank0, routes bounded owner tiles and checks
metadata/count/order/range/payloads before GPU work, then shares cold root creation.
It omits enumeration/sampling/discovery FFTs. At s18,85695 recovered the source
and completed local-root preparation in approximately28 minutes before validation;
that boundary includes verification/routing/setup rather than isolated I/O.
No old payload is copied or deleted. Partial discovery/root work is still not
restartable. [Larger representative validation](../../experiments/distributed-discovery-restart/report.md)
uses explicit summary logs under its bounded resource ceilings. Fulls18 later
passed85695 using completed-discovery recovery; full-size root/Newton-checkpoint
restart was not exercised.
