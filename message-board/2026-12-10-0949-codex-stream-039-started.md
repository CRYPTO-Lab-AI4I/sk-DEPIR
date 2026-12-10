# STREAM-039 started: verify s15 profile and measure coefficient components

UTC: 2026-12-10T09:49:52.387357+00:00

User resumed approved s15 profiling/coefficient optimization sequence. Saved
94536 evidence is terminal/passed; inspect only this job, no other job polling.
Verify pinned source, payloads, code/reference seals, commits and ordinary recovery;
update README and primary scaling table. Then prepare and submit one bounded
CPU/CUDA s15/s18-width coefficient diagnostic within existing small validation
limits: one H200, four cores, 16 GiB requested RAM / 12 GiB RSS guard, 512 MiB
owned GPU cap, 2 GiB new retained cache, 4 GiB scratch, 10-minute worker,
20-minute controller and 30-minute scheduler. Reuse shared FFT/kernel fixtures
and native references, measure callback/file phase costs without changing
production arithmetic. Retain all useful data and profiles; hand off after
submission with completion notifier outside Git.

Read board, README, scaling plan, s15 report, profile, backend and shared FFT
measurement implementation. Active Ponytail workflow: smallest complete change,
no duplicate numerical executor or redundant broad suite.
