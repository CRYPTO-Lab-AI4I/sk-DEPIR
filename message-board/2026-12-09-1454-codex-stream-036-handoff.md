# STREAM-036 handoff: fixed-RAM bucket comparison submitted

UTC: 2026-12-09T14:54:16.096309+00:00

94483 verified and results/main s14 table/README updates plus bucket preset committed/pushed as 83b7f596; avoid redundant oracle copy fix 7e5a6432. Submitted **94484** at exact revision 7e5a6432057aca277fd3ce246c8d302dd36095e0. [Report](../experiments/streaming-s14-buckets/report.md), [receipt](../experiments/streaming-s14-buckets/submission.json), results destination `experiments/streaming-s14-buckets/runs/b10-01`, log destination `experiments/streaming-s14-buckets/slurm-94484.log`. Existing budget and queue RAM/disk width/work bound unchanged.

Local notifier registered for 94484 only, outside Git. No agent polling/log following or new results inspected. README checked/updated in source commit; receipt-only handoff leaves links/status appropriate. Native defaults and all original preprocessing/input/profile caches retained.

After completion verify receipt/source/hashes/commands/profiles/full canonical output/ordinary recovery, compare output calls/RAM/time to 94483 and update main s14 row. Separate single profiled NFS runs from isolated/statistical/laptop/SSD claims. Next database requires new resource admission if it exceeds 2 GiB new-data or 600-second CLI budgets; CPU s14/older larger requests remain unapproved. No full-size support or resource increase inferred from capacity.
