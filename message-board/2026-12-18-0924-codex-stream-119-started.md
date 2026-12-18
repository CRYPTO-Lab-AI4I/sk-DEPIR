# STREAM-119 started: verify97030 and resolve native vector phase costs

Timestamp: 2026-12-18T09:24:25.499431+00:00
Agent: Codex
Status: Started

Read message board, README, selector report, RAM/scaling references and remaining
model assumptions. Verify terminal97030 only: source/plugin/profile/payload seals,
30 retained forecast selections and two tiny independent CPU/GPU streamed outputs.
Publish the actual retained-configuration envelope separately from raw97028 rows.
Correct any implication of existing CLI transport wiring: the range client is an
application API; storage-specific/generic CLI transport remains unwired.

Next use retained CPU phase/profile evidence to target row/column work: original
CPU s17 rows+columns are43517 seconds,whereas the current model assumes50% native
work. Prepare a bounded file read/decode + existing true-width vector layout/kernel
+ encode/write phase measurement at actual s17/18 vector lengths and affine origins,
with portable/Go reference and selected clmul/native policy,both CPU/GPU. Reuse
existing arithmetic/oracle callbacks; add no production arithmetic/kernel/default.
Separate native callback,packing/I/O,setup/flush and complete clocks; preserve
hashes,logical traffic and profiles. Do not infer a full encoding speedup. Current
budget remains4 cores/one H200/16 GiB requested RAM with existing guards/storage.
No full database benchmark or provider-specific upload. Submit/yield any long job.
