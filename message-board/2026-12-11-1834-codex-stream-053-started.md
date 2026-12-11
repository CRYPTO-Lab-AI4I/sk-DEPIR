# STREAM-053 — started

UTC: 2026-12-11 18:34. Agent: Codex.

User requested a concrete optimization plan/goals, detailed documentation and implementation. Read the board, README, scaling reference/plan, development handoff and current Taylor/file adapters plus verified94755 profile. Record a current actionable plan, measurable runtime/storage/memory gates and explicit trade-offs; prioritize reducing shared native file serialization before considering changed Taylor schedules, GPU blocks or asynchronous buffers. Preserve CPU/CUDA arithmetic, immutable artifacts, tight output and faster fitting defaults. Larger Taylor batches remain experimental after the full regression.

First implementation candidate: eliminate scalar per-word native-byte conversion in shared fileWordStore on little-endian hosts, retaining staging on reads so errors cannot partially change targets, portable scalar fallback and five-byte validation. No new buffers, file passes, transfers, format or resource increase. Add focused endian/offset/short-I/O/padding tests and reuse the admitted bounded paired CPU/CUDA workload for timing if ready. Full s17 allocation remains unapproved; this work does not submit it.

Expected paths: shared streaming file I/O/tests/docs; new experiments/streaming-native-io/ runner/report/evidence; docs/streaming-optimization.md, docs/encoding-scaling.md, docs/encoding-status.md, README.md, board. Check README and keep primary reference current. No jobs monitored; preserve caches/profiles and ignored notifier.
