# Laptop calibration task

**Open;owner:user.** Added December21,2026,STREAM-138. Run later from a laptop.
Purpose:check that short measurements produce a useful CPU/optional GPU selection,
without benchmarking full s18 or every RAM point. [Design/evidence](../../experiments/streaming-hardware-calibration/report.md),
[active plan](../streaming-optimization.md#portable-hardware-calibration-stream-138).
HPC evidence does not close this task.

## Prepare and collect

Use a supported Go toolchain and C++ compiler (see [build instructions](../../README.md)).
Record laptop model,CPU/cores,RAM,OS/compiler,workspace filesystem/free space,
GPU/driver if used,and plugged-in/battery/power settings. Use a fresh results
folder and the actual intended local workspace;do not run a full encoding yet.
The probe needs256 MiB principal host payload plus runtime/native/OS headroom;
16 MiB temporary I/O fixtures are created and removed in the workspace.

```sh
mkdir -p .cache/liftrs/laptop-calibration
mkdir .cache/liftrs/laptop-calibration/work
# Replace8 with the CPU-worker maximum you actually permit (1..16).
go build -tags liftrs_cpp -ldflags="-X main.sourceRevision=$(git rev-parse HEAD)" \
  -o .cache/liftrs/laptop-calibration/pir-calibrate ./cmd/pir-calibrate
.cache/liftrs/laptop-calibration/pir-calibrate -label 'laptop:MODEL/CPU/OS/SSD/power-mode' \
  -cpu-workers 8 -work-dir .cache/liftrs/laptop-calibration/work \
  -output .cache/liftrs/laptop-calibration/profile-cpu.json \
  -cpuprofile .cache/liftrs/laptop-calibration/cpu.pprof \
  2> .cache/liftrs/laptop-calibration/progress.jsonl
```

Defaults measure real s17/s18 widths,16-vector batches,three samples and16 MiB
file service. Keep that shape when comparing to the published HPC reference.
CPU arithmetic selects clmul when available,otherwise portable. A successful JSON
profile has `Complete:true`;preserve partial failures for diagnosis. Linux advised
reads are advisory;on platforms without this helper,select the warm storage state
and retain the explicit skipped-coverage note. ARM/macOS support requires actual
compilation/testing here;it has not been validated by HPC measurements.

An optional NVIDIA laptop test requires a locally built compatible CUDA plugin
and `-tags liftrs_cpp,liftrs_cuda`;follow the[CUDA setup](../../README.md) for its
compiler/architecture selection. Pass `-cuda-library /trusted/local/plugin.so`
and `-gpu-host-workers 4` (or a smaller admitted count),with at least512 MiB owned
GPU payload allowance plus context/display headroom. It collects CPU/GPU together
and checks hashes. Do not copy the HPC sm_90 binary to an incompatible GPU.
Metal/other GPU APIs are not implemented;the CPU task is independently useful.

## Generate and inspect a selection

The **verified97901 HPC reference** is included in the maintained tool bundle:
[`reference.json`](../../tools/encoding_config/data/hpc/reference.json),byte-identical to the historical
[`profile.json`](../../experiments/streaming-hardware-calibration/runs/calibration-01/profile.json).
[Measured resources and limits](../../experiments/streaming-hardware-calibration/report.md#verified-result97901)
are separate from laptop validation;do not relabel this as a laptop measurement.

```sh
python3 -B -m tools.encoding_config --s 18 \
  --ram-gib 24 --cpu-workers 8 --backend cpu --storage-state warm \
  --hardware-profile .cache/liftrs/laptop-calibration/profile-cpu.json \
  --reference-profile tools/encoding_config/data/hpc/reference.json \
  --output .cache/liftrs/laptop-calibration/configs
```

Replace24 with your actual allowed RAM (profile route supports4..1024 GiB),and8
with the admitted worker cap **within the measured range**. For GPU use a combined
profile,`--backend both --cuda-path /trusted/local/plugin.so`. Input/output rates
are caller assumptions:pass measured service rates via `--input-mib-per-second`
and `--output-mib-per-second`;defaults100 MiB/s are hypothetical.

Use the[shared API preview](../streaming-client.md#single-selection-and-encoding-entry-point)
with these configs and the same RAM/compute admission. Preview creates no workfiles.
Read the manifest component ledger,uncertainty and selected private disk budget;
s18 still needs up to384 GiB random-access workspace/output in these architectures.
Streaming upload alone does not remove that workspace. Lacking this disk does not
prevent calibration/preview,but it prevents claiming a feasible full run.

## Acceptance and follow-up

1. Save profile,environment,commands/progress and selected config/preview with
 explicit laptop provenance. Check all measured points are complete and positive;
 GPU results must match CPU seals. Do not compare warmer/cooler assumptions as
 competing algorithms.
2. Check one omitted intermediate worker point only if interpolation could change
 the selected configuration materially. Compare component predictions;no full
 end-to-end run is required to establish every point of the spectrum.
3. Run the existing tiny CPU client/reference case (it builds its own test
 fixture): `go test -tags liftrs_cpp ./encoding/liftrs-shared -run '^TestStreamingEncodingCPU$' -count=1 -timeout=30s`.
 It checks streaming selection,workspace/output bytes and publication behavior,
 rather than timing a database. For optional GPU client validation,follow the
 existing small CUDA coefficient/reference checks with the local trusted plugin;
 calibration already checks CPU/GPU kernel hashes. Label absent GPU/skipped
 checks explicitly. Use actual verified preprocessing for any real database;
 component fixtures do not establish full encoding feasibility.
4. Return the small results to the repository,with an experiment report and
 hardware details. Adjust model transfer/coverage if a material mismatch appears;
 then decide whether a larger run removes enough uncertainty to justify its cost.

Done means the calibration-to-selection workflow works on that laptop with its
limitations documented,not universal optimality or demonstrated full s18 encoding.
