# STREAM-104 — started

UTC: 2026-12-17T18:56:51.489382+00:00

Continue STREAM-100 bottleneck optimization after direct-field model/selection.
Existing symbolized full CPU profile resolves general multiplication28.893% and
fixed products19.710% of samples. Prototype explicit build-option zero/one base
field shortcuts and commutative delta operand ordering. No new buffers/tables,
representation change or default enablement. Measure paired synthetic five-FFT
coefficient operators in fields17/18 on both CPU/GPU,uncached and partial cache,
under unchanged bounded one-H200/four-core/16GiB/512MiB/2GiB admission.
Independent Go arithmetic/tiny proofs,profiles/setup/I/O/device checks retained.
No full-size benchmark or speculative speedup claimed.
