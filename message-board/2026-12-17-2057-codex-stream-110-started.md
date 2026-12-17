# STREAM-110 started — measure coupled arithmetic/cache interaction

2026-12-17 20:57 UTC; Codex.

Continue STREAM-100 using the existing synthetic five-transform coefficient
operator, immutable portable oracle and bounded paired CPU/GPU runner. Compare
ordinary-build per-client portable/clmul policies at zero and representative
cache fractions (s17 serialized30%, s18 serialized16%). This tests whether the
independent cache/arithmetic assumptions in forecast06 survive a complete
component, including Taylor/private I/O and final flush. No full-size benchmark,
production algorithm/layout change, resource increase or default promotion.
Retain profiles, references, logs, setup and per-phase resource evidence.

README and primary scaling plan will link the new experiment. Validate launcher
allowlists and dispatch before allocation. Submit within the existing one-H200,
four-core,16-GiB request/12-GiB RSS,512-MiB owned-device,2-GiB retained/4-GiB scratch,
450-s per-mode/1200-s controller/1800-s scheduler budget;then yield without polling.

Timestamp correction: STREAM-109 completed file was actually posted20:56 UTC;
its21:08 timestamp/name was entered incorrectly. Its content/evidence are unchanged.
