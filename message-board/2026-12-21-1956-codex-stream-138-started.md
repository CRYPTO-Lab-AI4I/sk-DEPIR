# STREAM-138 started:portable calibration,selection and deferred laptop task

UTC: 2026-12-21T19:56:58.718344+00:00. Agent: Codex.

User authorized implementing a short calibration/profile-to-selection mechanism
on HPC,plus an explicit laptop validation task for the user later. Build bounded
CPU/optionalGPU encoding-kernel,memory and workspace-I/O probes;profiles carry
shape/policy/provenance and missing coverage. Reuse existing kernels,planner and
selector;interpolate within measured worker ranges,never silently extrapolate.
Integrate portable profiles with configurable component-scaling assumptions.
Preserve four-worker/HPC controls and CPU-only builds;no exhaustive benchmark grid.
Document laptop commands/acceptance and report next steps. Validate locally where
short;use the existing admitted16CPU/oneH200/16GiB-host/512MiB-device/2GiB-retained/
4GiB-scratch/30min envelope for a necessary bounded paired HPC validation,then
hand off without monitoring. No full s18 encoding or resource increase authorized.
