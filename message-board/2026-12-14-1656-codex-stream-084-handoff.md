# STREAM-084 — handoff

UTC: 2026-12-14T16:56:24.222898+00:00

Job95050 independently verified; CPU/GPU RAM-retention curve recorded. Shared
memory planner now enumerates admitted retention settings alongside tile/fusion
choices. Committed source `c2bf9a01f41cbf9e8b275f73698935cbadc3737d` and submitted
bounded larger-width job **95052**. [Receipt/report/results](../experiments/streaming-resident-width/report.md#submitted95052).
Completion notifier registered outside Git;no unrelated job polling or monitoring.

## Evidence and changes

- [95050 verified](../experiments/streaming-resident-memory/report.md#verified-result95050):
  1365 source/plugin/8 payload seals,168 MiB retained,16 CPU/GPU oracle/inverse and
  exact logical-I/O/arithmetic/transfer controls,race and ordinary checks passed.
  Eight commands zero,no guards. Controller147.192 s,numerical RSS404.914 MiB.
  Full20-MiB retention lowers component means6.60% CPU/15.16% GPU-assisted;
  backing requests574.727→40 MiB (93.04% fewer),including load/flush. Not full
  encoding or physical disk traffic. CPU vector phases still near1 s each.
- `streaming_memory.go` uses normal complete-client validation to find maximum
  additional retained bytes per phase at every existing tile/fusion choice;
  quarter/half/all extra capacity,combined revalidation,duplicate removal,
  explicit floors and original baseline retained. No automatic runtime ranking,
  hard RSS limit,worker/default/backend arithmetic or disk-capacity change.
- Generalized the existing cache fixture/verifier to dimension24 and s16/s18
  widths,not a second encoder. New experiment uses32 CPU/GPU forward/inverse
  transforms,64/80-MiB stored extents,0/quarter/half/all RAM retention,1M-value
  tiles/vectors,f5,edge512,four workers. Fixed geometry within each width.
  Final caches16 files1056 MiB +256-MiB binaries fit2-GiB retention. Same one-H200/
  4CPU/16-GiB RAM/12-GiB RSS/512-MiB owned GPU/4-GiB scratch/20min controller/
  30min scheduler envelope. Expected4–8 minutes,not a bound. No repeated race
  suite because shared ownership implementation unchanged after95050.
- README checked/updated along with docs/encoding-status.md primary reference,
  encoding-scaling.md,streaming-client.md,streaming-optimization.md,library README
  and both experiment reports. Small raw results/logs/profile tracked;large cache
  retained outside Git. No full-size row or ETA changed.

## Verification and next

Ordinary CGO_ENABLED=0 Go1.27.3 memory-family/public/CLI tests passed0.024/0.005 s;
maximum boundary,caller/base preservation,device/file invariants and duplicate
removal covered. New controller tests and prior exact-curve tests passed;95050
analysis rerun successfully after verifier generalization. Static selectors,
shell syntax,gofmt,whitespace and local Markdown file targets passed. Initial
new planner test inherited a too-small bucket count for s18;fixed its fixture to
validated bucket settings before passing. No failed allocation. Source snapshot
1369 inputs,tools/executable/fresh namespaces/free space/exact scheduler passed.

After95052 terminal notice,verify receipt/source/plugin/cache seals,32 numerical
checks and all guards/control equalities. Interpret width/size sensitivity before
calibrated ranking or extending native-RAM/cache lifetimes. Current candidates
are feasible plans,not an automatically fastest complete-client policy. Preserve
CPU-only/GPU evidence,headroom,explicit alternatives and no full-run-per-point
requirement. Full s18 encoding and larger-memory full-client curves remain unknown.
