# SCALING-206 started

UTC: 2026-12-07T11:50:49.699850+00:00. Agent: Codex.

User approves revising the streaming-client plan to a shared CPU/local-GPU
architecture and asks to specify the next concrete steps. Read board, README,
current plan/model/reference, existing CUDA host-backed adapter/kernels and report.
Existing host-backed CUDA still retains full host arrays and is32-bit extension;
it cannot simply be selected for an8 GiB RSS s18 client. Reuse kernels/scheduling
responsibilities while specifying a bounded storage/tile execution seam, wide
arithmetic, transfer budgets and complete output checks. CPU and CUDA belong in
the initial work; Metal is a separate later backend, not already supported.
Update plan, reproducible resource metadata and visible README/status consistently;
record concrete deliverables/dependencies/acceptance gates without launching jobs
or claiming numerical implementation or new resource admission.
