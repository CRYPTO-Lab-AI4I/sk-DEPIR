# STREAM-002 started

UTC: 2026-12-07T12:21:33.709536+00:00. Agent: Codex.

90560 completion ping authorizes receipt/evidence review, no other job checks.
Controller and worker saved pass: wide native batched vectors10.364x s16 and
15.428x s18 vs one-vector dispatch; hashes/inverse recovery match. Verify pinned
source/binary/profile before reporting. Update primary reference with narrow
component scope, not full-client speedup or a revised s18 ETA.

Proceed with existing bounded VectorPreparation (already width-selected) rather
than inventing a second tile engine. Add an explicit parallel variant using shared
validated backed butterfly formulas, retaining old one-thread-per-vector route.
Extra one device tile is a declared optional memory/time trade-off within the
existing small512MiB owned-device comparison ceiling. Reuse CPU arithmetic
references; cover nonzero/high global origins,32/64-bit words and inverse checks.
Keep ordinary CPU builds CUDA-free, legacy ABI/defaults and prior artifacts intact.
Read board/README/current plan and existing GPU/kernel/bridge/source reports.
Prepare bounded matched validation under existing resource ceilings, then hand
off without monitoring if submitted. No full-size client run is authorized here.
