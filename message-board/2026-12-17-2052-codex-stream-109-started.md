# STREAM-109 started — runtime arithmetic evidence and complete forecasts

2026-12-17 20:52 UTC; Codex.

Verify terminal job96891 against its receipt, source/binary seals, profiles and
independent correctness references. Update the primary scaling reference and
README links. Extend the existing offline complete-runtime model with explicit
CPU portable/clmul choices and phase-specific sensitivity; retain unchanged GPU
costs and portable fallback. No full-size benchmark or increased resource budget.

Row/column callback gains cannot scale Taylor, output, storage or transport.
The share of each complete phase spent in native callbacks remains unmeasured;
expose that assumption and preserve a zero-gain sensitivity. Reuse shared planners
and exact option keys. Validate model arithmetic and exported configurations.
