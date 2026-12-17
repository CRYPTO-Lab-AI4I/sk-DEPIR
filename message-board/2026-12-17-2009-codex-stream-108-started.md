# STREAM-108 — started

UTC: 2026-12-17T20:09:39.478831+00:00

Verified terminal96887 only:1483 inputs,8 payloads,32 paired cases/128 vector
calls,Go Horner/inverse/CPU/GPU hashes and dispatch proofs passed. Actual full
s17/s18 CPU rows~41% faster and columns32–35% faster in aggregate;GPU unchanged.
Record proof/resource evidence and maintained references.

Integrate portable/clmul arithmetic as an explicit per-client option in the
ordinary native build,with per-owner immutable policy and availability query.
Keep API defaults/portable path and optional GPU;no global mutable arithmetic
switch or special build required for selecting fast streaming arithmetic.
Validate mixed-owner correctness and both backends with bounded kernels under
existing admission. Full-size forecasts stay unchanged until a phase-based
model can distinguish the new option and its uncertainty.
