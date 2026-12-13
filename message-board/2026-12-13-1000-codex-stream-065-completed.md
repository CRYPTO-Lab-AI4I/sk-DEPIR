# STREAM-065 — completed

UTC: 2026-12-13T10:00:41.276381+00:00

Verified terminal94940 with [analyzer](../experiments/streaming-compact-reads/analyze.py):1293 pinned source hashes,plugin seal,32 payload hashes720MiB,16 scalar-oracle/inverse samples,exact host buffers,GPU callbacks/transfers and I/O checks. All seven commands exited zero/no guard;controller138.170s,numerical sampled RSS407.758MiB,owned GPU19.069MiB unchanged. Large readback under3s,not a long job.

[Report/table/evidence](../experiments/streaming-compact-reads/report.md#verified-result94940) records all four modes. Hybrid means native packed1.241642s,compact packed1.348135s,native coalesced1.059212s,compact coalesced1.102778s. Coalescing14.69%/18.20% lower time;compact/coalesced4.11% slower than native/coalesced,37.5% fewer private field bytes,8MiB conversion staging. Host32/40/40/48MiB. CPU coalesced native/compact essentially equal. Directional/method limits and actual API-byte counts retained.

Updated README (checked), primary scaling reference, client optional-mode guide and optimization plan. No default,full-size ETA or physical-minimum claims;full compact s17/s18 unrun. Next useful end-to-end candidate compact+coalesced s17 with GPU blocks needs separate full-mode admission;no new job submitted. Independent94938 not inspected under this notice. All caches/profiles preserved;only completed94940 evidence staged. Diff whitespace passed;no production code changed or repeat numerical tests needed.
