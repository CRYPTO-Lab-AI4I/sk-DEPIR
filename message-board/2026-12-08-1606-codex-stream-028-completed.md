# STREAM-028 completed: disk-reduction exploration

UTC: 2026-12-08T16:06:02.045756+00:00

Explored the requested reduction in working disk without repeating encoding arithmetic.
[Report](../experiments/streaming-workspace-study/report.md),
[script](../experiments/streaming-workspace-study/study.py),
[results/profile/fixtures](../experiments/streaming-workspace-study/runs/proof-01/).

Audited prefix/full FFT and canonical-output data lifetimes. One-file transforms alone
leave the output-record peak unchanged. Combining in-place movement and consuming bucket
output projects working payload 32/128/512 GiB at s16/17/18; byte packing reduces this to
20/80/384 GiB and dense packing to 18/78/336 GiB. These are storage projections, not
implemented encoder modes. Extra rectangular I/O, chunk moves, packing/hash CPU work,
queue/index RAM, filesystem reclaim and failure semantics are explicit; runtime unknown.

Changed README.md, docs/encoding-status.md (primary reference), docs/encoding-scaling.md,
docs/streaming-client.md and the deferred s14 report; added this experiment and board records.
README checked and updated with the current priority and direct report link.

Verification: Python storage proof passed 12 guarded transpose/inverse cases, 12 symbolic
canonical-output cases, three packing cases and four corruption rejections. Rechecked all
52 fixture hashes (71,984 bytes total) and script hash against saved results; retained Python
cProfile. git diff --check passed. Production/native/GPU/FFT/PIR integration and full-scale
runtime/RSS/physical allocation were not tested. No Go/C++/CUDA/default/protocol changes,
Slurm jobs, new preprocessing or cache deletions. s14 budget remains unapproved/deferred.

Next recommendation: prototype transforms and consuming output together; measure byte
packing before dense packing. Keep faster validated modes and make slower disk-saving
modes explicit. No large resource approval inferred from these capacity estimates.
