# Coupled coefficient cache fractions at client field widths

STREAM-101,December17,2026. **Submitted96875; paired CPU/GPU validation pending.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller check](test_controller.py),
[fixture and direct-Go checks](../../encoding/liftrs-shared/streaming_coupled_profile_test.go),
[forecast motivating this measurement](../streaming-complete-forecast/report.md).
Source,commands,parameters,hardware allocation,profiles and retained input hashes
are pinned by submission/worker records.

## Decision this removes uncertainty from

The135-case forecast grid uses a coupled-cache coverage response transferred from
s10. At s18/48–64 GiB,compact GPU predictions approach/cross the faster native-file
baseline,while native versus serialized partial caches have a small modeled gap.
At s16/24 GiB the plan crosses full native coverage and predicts a much larger
benefit. These rankings depend on unmeasured field-width/cache behavior. Measure
that behavior before recommending a different path. This is a targeted component
experiment,not complete encoding at every RAM point or full s18 admission.

Use real s16/s18 arithmetic with2^22 full/2^21 prefix elements,K=floor(N/5),four
workers,and both CPU/GPU backends. Serialized caches at0/3/10/16/100% element
coverage;native caches at3/10/100%. Compare equal coverage and interpolate equal
RAM only with uncertainty reported. s18 native uses8 versus5 RAM bytes per value;
s16 uses4 either way. Pipeline caches retain one shared array across the five
FFTs/two products and flush once. Each sample includes preparation,all numerical
work and final dirty flush/fsync;backend/oracle setup outside. Tile/vector batch
2^18 values,coalesced reads,in-place byte fields,five fused levels,edge256.

## Experimental shortcut and references

This fixture is **not valid Lift-RS preprocessing**. It uses bounded N rather
than2^(2s),deterministic pseudorandom dense base-field P/message,and degree-one
extension-field G=1+lambda*X. Its private header is never serialized or passed to
the public client. The unchanged coefficient executor computes the same operator
H=(P*M) mod X^K,Y=G*H. Field representation is canonical and includes high extension
bits. No protocol/security/canonical-output or full-size feasibility claim.
Sparse G changes data distribution from a real generator;the smaller domain and
tile geometry remain extrapolation limits even after field/cache behavior is known.
The input message is decoded base-field words,so packed-input decoding is outside
this component. Do not equate its clocks with complete client time.

Small256-point fixtures use independent direct Go convolution and Go field
arithmetic. Large references use resident whole-matrix forward/inverse FFTs with
Go pointwise field products for prefix H,then direct Go multiplication by sparse G.
The native FFT arithmetic is shared with production;the independent choreography
checks file/cache scheduling,while the tiny Go convolution protects that oracle.
All coefficient values are compared after uncached readback,with field-specific
SHA shared across modes/backends. No output ordering/upload stage is benchmarked.
CPU tiny zero/partial/full native/serialized checks passed locally0.047 seconds;
GPU tiny equivalents run first inside the admitted allocation before larger work.
No GPU was allocated during development checks.

## Resources, logging and reproduction

Unchanged HPC admission:one node/one H200/four CPU cores/16 GiB requested RAM,
12 GiB process RSS guard/8 GiB Go soft cap/512 MiB owned GPU cap(context extra),
2 GiB new retained cache/4 GiB scratch,1200-second controller/1800-second scheduler,
no requeue. Phase cap256 MiB;maximum cache32 MiB native(s18),20 MiB serialized(s18),
16 MiB either(s16). References/native metadata/Go heap/context are additional;
planning peak a few GiB with headroom,not measured. Retained work/source/oracle
files project under1 GiB plus binaries,well below2-GiB cap. Existing expensive
preprocessing/profiles untouched. No new discovery or huge code artifact required.

32 timed samples. Prior FFT and s10 coefficient evidence projects about4–10 minutes
numerical/6–13 minutes overall,not a bound. Numerical cutoff900 s within existing
1200-s controller;30-minute Slurm limit unchanged. Save each completed sample and
flush timestamped native/per-phase counted progress every30–60 s in long work;
resource observations are labeled separately. CPU profiling remains active;allocated-node CPU topology/model is retained in
`cpu-hardware.log` (four active workers remains the comparison axis). Guard
and oracle failures preserve completed rows and logs rather than claim full pass.

Preflight:tiny native CPU oracle,all forecast/model/configuration tests,controller
allowlist(no historical JSON-dependent or opt-in benchmarks),new profile source/
wrapper paths,tools,fresh namespaces/free storage,shell syntax and scheduler check.
Inside allocation build native/CUDA toolchains,run CPU/GPU tiny tests,then larger
profile. Validate exact dimensions/cache widths/five clocks,independent coefficients,
logical I/O and owned-device invariance with final source/payload/profile seals.
No agent monitoring after submission.

```sh
python3 -B -m unittest discover -s experiments/streaming-coupled-cache -p test_controller.py
python3 -B experiments/streaming-coupled-cache/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-coupled-cache/slurm-%j.log experiments/streaming-coupled-cache/run.sbatch coupled-01 --revision <full-commit>
python3 -B experiments/streaming-coupled-cache/analyze.py
```

Expected results runs/coupled-01/;cache
.cache/liftrs/streaming-coupled-cache/coupled-01/. On completion reverify evidence,
update response projections only within stated scope,recompute24–64-GiB choices,
and retain the known fitting alternative if geometry/storage uncertainty still
changes the winner. No slower default or full-size encoding is authorized here.


## Submitted96875

[Receipt](submission.json) pins source
`289cca7caf2c2ade0e227a2bd27461b046674ce3`;1455 frozen build inputs checked.
Native CPU tiny s16/s18 zero/partial/full proofs passed0.047 s;GPU tiny proof is
first inside allocation. CUDA-free library/CLI0.096/0.015 s,two forecast arithmetic
checks,controller/syntax/shell/resource checks passed. Source/tool paths(including
lscpu),fresh namespaces/free storage and exact scheduler request preflighted.
No increase to existing one-H200/4-core/16-GiB-host/2-GiB-retained resources.

Results runs/coupled-01/;log slurm-96875.log;cache
.cache/liftrs/streaming-coupled-cache/coupled-01/. Notifier registered outside Git;
no scheduler polling or post-submission result inspection. After terminal notice,
verify receipt/source/library/input/oracle/work/profile seals,all32 timed results,
small GPU preflights,logical-I/O and owned-device invariants. Update coupled
response projections and the visible budget table within their stated limits.
Do not treat synthetic generator/geometry as full Lift-RS encoding or promote a
slower/unvalidated default from nominal forecasts.
