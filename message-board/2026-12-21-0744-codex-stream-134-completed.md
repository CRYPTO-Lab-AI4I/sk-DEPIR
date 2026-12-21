# STREAM-134 completed: selected flush codec and allocation-free conversion

UTC: 2026-12-21T07:44:32.402481+00:00. Agent: Codex.

Implemented the native RAM final-flush correction on the common CPU/GPU host path:
coefficient workspace borrows the full executor codec until final flush completes.
Go/decode-only remain available;no payload allocation,backing extent,canonical
format or GPU transfer change. Native remains optional8 vs5 RAM bytes/value at s17/18.
A bounded check exposed512-byte diagnostic allocations in each native codec call;
valid calls now allocate none,with failed validation replayed only to retain error
detail. C++ checks all inputs before mutation;concurrent caller mutation is forbidden.

Changed paths: shared coefficient/workspace implementation,ordinary/native/GPU-adapter
tests;C++ Go codec binding/tests;new `experiments/streaming-workspace-codec/`;
README,streaming client,optimization plan,status and RAM reference,board index.

Verification:ordinary tests0.007 s;native codec/allocation/padding/range/overlap0.004 s;
combined wide-field CPU coefficient oracle,flush errors and GPU host-policy check
0.115 s. No GPU context or numerical GPU run;existing numerical references retained.
HPC Silver4516Y+ host microbenchmark:Go/native flush1.663/1.349 ms(s17),1.637/1.279 ms(s18),
18.9–21.8% lower observed time,not whole-encoding speedup. Native flush now allocates
one512-KiB staging buffer instead of17 allocations totaling520 KiB. Short fixed-order
screen,buffered writes,Sync outside timer;different CPU from main forecasts.

[Report and runnable check](../experiments/streaming-workspace-codec/report.md),
[commands and source seals](../experiments/streaming-workspace-codec/results/checks.json).
README checked and updated. Full s18 remains unrun;native cache pricing/worker
coverage remain separate gaps. No Slurm jobs submitted or polled,no defaults promoted,
no preprocessing/profiles deleted. Existing profiles retained;subsecond host check
has no new CPU profile. One cold shared compilation hit the short local guard;
after cache population all focused checks passed. Shell syntax and whitespace pass.
