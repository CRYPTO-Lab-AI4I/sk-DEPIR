# STREAM-066 — completed

UTC: 2026-12-13T10:02:16.674314+00:00

Independent audit94938 passed for full s17 native GPU streaming94900. [Current verified report](../experiments/streaming-s17-gpu/report.md#independently-verified94900-after-audit94938) links receipt,script,raw analysis/audit/profiles/log.252.113GiB readback610.799s,45.602MiB Python RSS,zero GPUs. All1287 producing source hashes,plugin/payload/code/oracle/output/commit/binding/recovery/profile checks passed. Handler verified six pinned audit-source hashes,analysis SHA e738405dc936bf2e13a81e24bb51f15a62b836b489299b0e96ad45244f8a4a89 and24 small evidence hashes;no repeated large reread.

Updated README (checked),primary scaling table,client guide,current optimization plan and scaling history to independently verified94900/audit94938. Measured encoding6h3m35s,RSS1.352GiB,ownedGPU259.138MiB,work128GiB,output34GiB unchanged. Native s18~26h remains unvalidated projection. No production code changed;diff whitespace passed;no repeat numerical tests required. Old board/report handoffs preserved as history.

No new job or other-job polling. Four-way94940 already independently verified. Next full compact+coalesced s17 gate needs separate explicit full-mode admission;CPU-only full s17 streaming and full s18 remain unrun. All retained caches/profiles preserved.
