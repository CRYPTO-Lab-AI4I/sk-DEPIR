# STREAM-063 — handoff

UTC: 2026-12-13T09:49:59.179326+00:00

Job94900 passed worker checks; receipt/source/1287 input hashes/config/guards/file extents/small seals reviewed. Encoding21814.999s (6h3m35s), CLI22037.676s, sampled RSS1384.109MiB, owned GPU259.138MiB, peak work/growing output128GiB, tight final output34GiB. Full reference SHA/ordinary recovery passed; independent post-run reread pending.

Changed [primary scaling table](../docs/encoding-status.md), [plan](../docs/streaming-optimization.md), [scaling history](../docs/encoding-scaling.md), [client guide](../docs/streaming-client.md), README and [experiment report](../experiments/streaming-s17-gpu/report.md#worker-result94900-and-independent-audit). Current s18 GPU model~26h from measured wide-field s17; coarse24–80h retained, CPU4–12d unchanged. Taylor53.2% remains first optimization priority; no full s18 admission.

Reused shared CPU-only audit via thin [adapter](../experiments/streaming-s17-gpu/verify.py) and [wrapper](../experiments/streaming-s17-gpu/verify.sbatch). Inventory252.113GiB projects9.4min from measured previous audit;30min worker/40min scheduler within approved full-s17 ceilings. Same4cores/16GiB requested RAM,4GiB address-space cap,zero GPUs,no large new cache. Metadata review,three existing Python regressions,wrapper --check,shell syntax,git diff --check and scheduler test-only passed. README checked and corrected stale current s17 statements. No arithmetic changes or repeat numerical tests required.

Submitted audit **94938**, [receipt](../experiments/streaming-s17-gpu/verification-submission.json), results `experiments/streaming-s17-gpu/verification/`, log `experiments/streaming-s17-gpu/slurm-verification-94938.log`, pinned9d4a50d8. Completion notifier registered outside Git (ignored PID2151079); no monitoring. Live audit outputs excluded until completion. Preserve all caches/profiles. Next: verify audit upon completion notice, then profile-guided Taylor read/vector-preparation work with explicit trade-offs; no new full encoding mode authorized.
