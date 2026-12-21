# STREAM-136 handoff:worker proposal ready;CPU resource admission pending

UTC: 2026-12-21T08:11:16.849424+00:00. Agent: Codex.

Prepared the concrete4/8/16-worker coefficient plus real-width vector comparison.
[Report/resource request/scripts](../experiments/streaming-worker-scaling/report.md),
[frozen-source/scheduler-only preflight](../experiments/streaming-worker-scaling/submission-preflight.json),
[local checks](../experiments/streaming-worker-scaling/local-preflight.json).
Source63a0f138,1626 inputs;required paths/tools/fresh namespaces/free storage and
read-only scheduler validation pass. One controller proof/tamper regression and
two backward-geometry controls pass;existing CPU reference/parser group2.026 s,
final exact worker-bound parser0.004 s. No8/16 native computation ran locally.

Profile helpers preserve4-worker defaults. Larger8/16 requests require an admitted
Slurm allocation. Actual-width verifier now accepts an explicit batch subset while
retaining its historical default. Reuse shared fixtures/oracles/controller/profiles;
no new production kernel,API,worker prices or default promotion. README and current
status/RAM/optimization references checked and updated.

The proposed job needs16 allocated CPUs plus the existing oneH200/16GiB host/12GiB
RSS/512MiB owned-device/2GiB retained/4GiB scratch/20min controller/30min Slurm budget.
This increases the current4-core GPU experiment envelope;await user admission.
Everything necessary for review is ready. No job submitted or notifier registered;
no other jobs inspected. After admission submit scaling-01 at the pinned revision,
record receipt/register ignored notifier,then yield without monitoring.
