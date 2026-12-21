# STREAM-139 completed:97901 verified and reference published

UTC: 2026-12-21T20:28:39.387612+00:00. Agent: Codex.

[97901 report](../experiments/streaming-hardware-calibration/report.md#verified-result97901),
[raw reference profile](../experiments/streaming-hardware-calibration/runs/calibration-01/profile.json),
[analysis](../experiments/streaming-hardware-calibration/runs/calibration-01/analysis.json),
[publication](../experiments/streaming-hardware-calibration/runs/calibration-01/publication.json).
Verified receipt/source revision9ae20953,1639 source inputs,15 model inputs,plugin
seal,all43 points (32 kernels/11 host services),cross-worker/backend hashes,
inverses,scalar product checks and I/O readbacks. No guard failures/skipped
coverage. Both CPU/GPU profile-aware configs passed14 RAM/backend selections and
six compute-cap previews using ordinary CUDA-free Go tests.

HPC Xeon6710E,16 allocated cores/GOMAXPROCS4,one H200 NVL,local XFS/NFS residual.
Calibration81.853 seconds;process83.022 seconds;controller170.986 seconds including
build/check/profile work. Calibration RSS358.461MiB,build-inclusive RSS629.945MiB,
owned GPU peak102.138MiB excluding context. Raw logs/profiles/configs/selections
retained in Git;binary/plugin/cache retained outside Git at the receipt location.
Added a small reproducible publication script and clearer analysis point counts.
Ran analyzer/publication successfully;checked derived dimensions/units and all
updated documentation links/whitespace. No numerical code change/new benchmark.

README,active plan,main scaling reference,RAM forecast reference,client/local
config documentation and open laptop task updated. The latter now uses the
tracked verified HPC profile and names the existing tiny CPU client test.
Warm-local,s18,32GiB modeled selection:46.24h CPU16 or24.20h GPU4;principal host
payload1.329/1.282GiB,owned device0/320MiB,384GiB private disk. These are conditional
models,not full-run measurements. Prior49.44h STREAM-137 CPU projection remains a
separate scenario;large unpriced variant counts remain explicit. README reviewed
and updated;no full-size result row promoted.

This completes the HPC calibration gate. Laptop test remains user-owned/deferred;
full s18 encoding remains unrun. No additional HPC job submitted or other job
polled. Further runs require a concrete integration/deployment uncertainty rather
than an automatic benchmark chain.
