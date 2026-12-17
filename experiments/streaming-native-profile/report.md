# Native CPU samples from the full s17 streaming profiles

STREAM-078, December 14, 2026. **Offline analysis passed on both backends.**
[Runnable analysis](run.py), [focused regression](test_profile.py),
[exact results and input hashes](results.json),
[producing source and full methodology](../streaming-s17-candidate/report.md),
[CPU audit95009](../streaming-s17-candidate/verification-cpu/results.json),
[GPU audit94972](../streaming-s17-candidate/verification-cuda/results.json).
No new encoding, allocation, numerical profile or scheduler job was performed.

## Method and reproducibility

Use existing profiled HPC runs94945 (CPU-only) and94946 (CPU/GPU hybrid), each
four CPU cores/16 GiB requested RAM; GPU run used one H200. Both used source
`589bfa195d82112011516f118911dc530ff3fd23`, identical s17 code/input, compact work
fields/records, disk reuse, coalesced reads, scalar layout and small Taylor batches.
GPU blocks were enabled only on CUDA. Original wall-time/profile boundaries and
limitations remain unchanged. The analysis script and regression are committed
with this report; exact executable/profile/audit SHA-256 values are in results.

Validate the existing audit status and sealed analysis/profile hash; use the
original cached executable, not a rebuild. Its ELF build ID must match the profile
mapping and its type must be non-PIE EXEC. Current binaries are unstripped and
retain symbols. `go tool pprof -symbolize=none -raw` emits the raw leaf PCs without
slow native symbolization. GNU `nm -S -n -C --defined-only` supplies exact function
address ranges. Classify only unnamed leaf PCs belonging to this executable and
inside a sized executable symbol; leave padding gaps, unmapped PCs and external
libraries unassigned. Existing Go/cgo symbols are not relabelled. The synthetic
regression checks leaf weights, exact/end-exclusive ranges, gap rejection, another
mapping and absent mappings, existing Go symbols, and unexpected sampling periods.

```sh
python3 -B -m unittest discover -s experiments/streaming-native-profile -p test_profile.py
python3 -B experiments/streaming-native-profile/run.py
```

Python3.12, retained Go1.27.3 `pprof`, GNU `nm`/`readelf` on HPC. Two-profile
analysis took under two seconds in this session; it is not an encoding benchmark.
Only small profiles/binaries/metadata are read. No large artifact or output reread,
new numerical work, principal buffer, worker, GPU allocation or workfile growth.
No code-preprocessing data were regenerated or deleted. The initial local probe
exposed directory-versus-JSON audit receipt paths and missing GPU PC mappings;
those are handled before accepting results. No Slurm job failed during this work.

## Results

Values are **flat aggregate CPU samples**, not elapsed encoding time. CPU profile
totals212577.38 CPU-seconds across workers over about20.7 wall-hours; GPU profile
totals23391.24 CPU-seconds and does not measure GPU-kernel execution time.

| Native function in CPU-only94945 | Sampled CPU time | Share of all CPU samples |
|---|---:|---:|
| `FieldT<uint64_t>::mul` — general extension-field multiplication |61419.95 CPU-seconds|28.893%|
| `ProductT<uint64_t>::mul` — fixed-coefficient multiplication/lookup |41898.36 CPU-seconds|19.710%|
| Taylor-window worker body |15230.40 CPU-seconds|7.165%|
| Recursive transform body |13338.80 CPU-seconds|6.275%|

142920.81 CPU-seconds (67.232% of all CPU samples) were recovered from previously
unnamed executable samples. Another335.86 CPU-seconds (0.158%) land outside exact
symbol ranges and stay unknown. Thus the original143256.67 unnamed CPU-seconds
are accounted for without guessing nearest functions. Worker-body samples include
computation; their C++ thread-wrapper names do not prove thread-management overhead.

The GPU-assisted profile has just75.44 CPU-seconds resolved in this executable,
principally output tagging (0.323% of its CPU samples); gap0.01 CPU-seconds and
unmapped1.20 CPU-seconds remain unassigned. The two multiplication routines above
have no recovered flat leaf samples in that profile. This does not mean they are
never called, and it does not identify GPU kernel costs. Existing GPU Taylor and
host conversion measurements remain the basis for that backend's priorities.

## Concrete next decisions

[Current multiplication code](../../encoding/liftrs-cpp/transform.hpp) uses portable
bit-by-bit base-field multiplication. Fixed products use four-bit lookup chunks,
constructed in [arithmetic.hpp](../../encoding/liftrs-cpp/arithmetic.hpp). This
supports investigating arithmetic before assuming gigabytes of additional buffers
will solve the CPU cost:

1. Check algebraically identical zero/one and extension-constant shortcuts, then
   compare portable multiplication against an explicitly dispatched hardware path
   or additional lookup tables. Preserve field polynomials/representation and the
   generic CPU fallback. A sampled function is a target, not proof of a faster
   replacement or its security properties.
2. For fixed coefficients, compare existing four-bit with wider lookup chunks.
   For 34-/36-bit values, eight-bit chunks would use5 rather than9 lookups, but
   tables grow144 to1280 uint64 entries per coefficient:1152 to10240 bytes
   (about8.89x). Aggregate metadata, table construction and cache effects require
   measurement; fewer lookups alone does not establish a win. No new table mode
   has been implemented or selected.
3. Keep larger tile/fusion exploration separate from arithmetic and CPU worker
   scaling. Existing options admit explicit larger budgets, but the latest user
   question is not approval for larger allocations. Use planned resource ledgers
   before a 4–8 GiB-buffer comparison and preserve the small-memory alternative.

Prioritize a bounded arithmetic/complete-transform comparison at s17/s18 widths,
with independent arithmetic checks and CPU-only plus GPU-assisted behavior/timings,
before another full database job. Include setup/table bytes and complete I/O,
not just multiplication throughput. No speedup, new default, RAM-time trade-off
or new s18 ETA is established by symbolization. No additional job submitted.


Follow-up(current December17):[scalar shortcuts96880](../streaming-arithmetic/report.md#verified-result96880)
and [wider tables96882](../streaming-product-tables/report.md#verified-result96882)
are implemented as explicit build prototypes and passed both backend checks;
mixed complete timings leave defaults unchanged. The next [carryless CPU study](../streaming-field-clmul/report.md)
keeps portable fallback. Earlier statements above describe the original STREAM-078
snapshot and do not supersede these measured follow-ups.
