# RAM-selected streaming range client

STREAM-095, December16,2026. **95805 verified: all four RAM-selected CPU/GPU outputs passed. Earlier95799 selector failure retained.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [analyzer](analyze.py),
[controller checks](test_controller.py),
[policy implementation](../../encoding/liftrs-shared/streaming_range_policy.go),
[ordinary tests](../../encoding/liftrs-shared/streaming_range_policy_test.go),
[CPU/GPU execution fixture](../../encoding/liftrs-shared/streaming_range_policy_cuda_test.go),
[API/units/limits](../../docs/streaming-transport.md#ram-and-runtime-selection).
Submission and worker results pin the literal source revision and build inputs.

## Purpose and methodology

Connect shared bounded tile/fusion/cache ranking to actual range execution, with
explicit available backend/layout variants and caller cost forecasts. Debit both
reader caches/digest metadata and transport buffers before numerical search; retain
runtime headroom and an optional private disk cap. Fix pipeline native cache
coverage to use arithmetic RAM width rather than packed file extent. Local APIs
and defaults remain; neither CUDA nor native code is required for ordinary planning.

New fetch/chunk-hash, provisional Write and commit counters partition synchronous
API time. They allocate no extra chunk buffer or domain arrays. Shared caller-owned
uploads remain generic; no external service or cloud credentials are used.

Reuse exact two successful profiled95786 s6 loopback configurations per backend
as explicitly limited cost anchors. Pin the [anchor JSON](../streaming-http-input/runs/http-01/http-cases.json)
SHA in the runner, compare original versus frozen C++/CUDA numerical sources,
and require identical code header/options (only admission cap and per-run plugin
path differ). Readers use the same37/17-byte code/input chunks. Changed admission
and timing counters do not establish updated timing. Other schedules return
uncalibrated rather than being assigned guessed/free costs.

Execute two choices per backend on genuine s6/N4096/K589 code with an independent
scalar polynomial/coordinate oracle. Low RAM sets numerical admission exactly to
serialized-cache requirements; larger native anchor must be excluded. High RAM
admits both and must select the lower retained native cost. Both reserve192 MiB
runtime headroom and4 MiB caller transport buffers; high total is256 MiB. Low
uses exact planned host bytes plus those reserves (about205 MiB total); these are
small fixture admission tests, not consumer deployment RSS recommendations.
CPU uses no GPU; GPU uses one H200 and explicit GPU blocks. Both modes use reuse,
byte fields/records and shared cache; native explicitly borrows full16 KiB versus
serialized4 KiB. Private work8 KiB. Source/transport/runtime accounting stays
separate. Replaying a measured cost is not an assertion that new elapsed time
matches it; no timing threshold or speedup claim is tested.

Also run existing local CPU/GPU fresh/recovery cases before policy execution and
seal them separately. Run CUDA-free ordinary/race policy, HTTP and range checks.
Ordinary tests cover source reservation before search, zero-I/O planning, duplicate
elimination, disk rejection, unknown/invalid models, failure abort and native
shared-cache extent/floor/alignment. This is necessary new API integration, not
end-to-end scaling benchmarks across the runtime/memory spectrum.

## Resources, evidence and reproduction

Unchanged HPC admission: one node/one H200/four CPU cores/16 GiB requested RAM,
12 GiB process RSS guard/8 GiB Go soft cap/512 MiB owned GPU cap (context extra),
2 GiB new retained cache/4 GiB scratch,1200-second controller/1800-second scheduler,
no requeue. Go1.27.3/GCC14.2.0/CUDA12.9.1(sm90). Prior95786 controller119 s;
this smaller execution suite is estimated2–6 minutes with compilation/race checks,
not a runtime bound. Ordinary/race cutoffs60 s, local120 s and policy240 s, with
shutdown allowance and controller deadline. Bounded timestamped native progress,
profiles and resource observations remain active. No agent monitoring.

CUDA-free focused library/CLI tests passed0.071/0.014 s; tagged native/CUDA build
and planning regression passed0.005 s (no GPU execution). Two controller checks
passed. Before submission verify frozen source, anchors, tools, fresh namespaces,
free space, shell syntax and scheduler preflight. No full-size job or resource
increase. Keep all earlier evidence/caches; no complete-output storage protocol.

```sh
python3 -B -m unittest discover -s experiments/streaming-range-policy -p test_controller.py
python3 -B experiments/streaming-range-policy/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-range-policy/slurm-%j.log experiments/streaming-range-policy/run.sbatch policy-01 --revision <full-commit>
python3 -B experiments/streaming-range-policy/analyze.py
```

Expected results `runs/policy-01/`; retained reusable fixtures/library under
`.cache/liftrs/streaming-range-policy/policy-01/`. Source, library, payload, profiles,
anchor provenance, chosen options and resource ledgers are retained. The next step
is transport-aware component forecasts using existing numerical measurements,
explicit request/chunk amplification and upload/commit costs, not a full-size run.
No universal cost model, CLI wiring, real network estimate, s18 default/ETA change,
unfinished restart or masking is established by this gate.


## Submitted95799

[Receipt](submission.json) pins source
`d2b1910d98126c9f201611f4bc370f21b3db16e9`;1428 frozen build inputs checked.
All40 C++/CUDA numerical sources match95786; anchor SHA, source paths, available
tools, fresh namespaces, free space and scheduler preflight passed. No change to
the admitted resources above. Results `runs/policy-01/`; log `slurm-95799.log`;
retained cache `.cache/liftrs/streaming-range-policy/policy-01/`.

Completion notifier registered outside Git after loading its Slurm module; no
scheduler polling or result inspection after submission. After terminal notice,
verify receipt/source/library/payload/profile seals, local independent hashes,
all four selected executions, exclusion counts, budgets and timing boundaries.
Then proceed to component forecasting, retaining the generic upload interface.


## Failure95799 and correction

[Failure analysis](runs/policy-01/failure-analysis.json),
[raw record](runs/policy-01/results.json),
[ordinary log](runs/policy-01/ordinary-checks.log), [Slurm log](slurm-95799.log).
Source/library/anchor seals and all1428 frozen build inputs verified. CUDA and
Go builds passed. New range ranking, native extent, failure-abort and HTTP checks
passed, but three historical runtime replay tests failed because their result JSON
is deliberately absent from source snapshots. Controller70.234 s; no resource
guard violation. Race, local CPU/GPU recovery and policy encoding were not reached;
there are no numerical output/profile results to claim from this job. Preserve the
original receipt and reusable binary/library under `policy-01/`.

This was an avoidable broad-selector error. Replace `Memory.*`/`Runtime.*` with an
explicit self-contained test allowlist; historical replay remains available in the
repository with its data. A controller regression excludes all three historical
tests, opt-in benchmarks and integrations, and requires intended policy checks.
[Corrected-selector preflight](frozen-selector-preflight.log) ran the actual95799
binary against a freshly reconstructed1428-input snapshot without historical JSON:
22 top-level tests passed. Node-local scratch is not shared with the development
node; reconstructing the pinned snapshot avoids assuming its `/tmp` is accessible.

Three controller tests pass; CUDA-free library/CLI focused checks0.071/0.014 s,
including historical replays in the complete repository. No numerical code,
RAM/device/storage request, cost anchors or measurement boundary changes. Retry
in a fresh `policy-02/` namespace with the same four tiny CPU/GPU selections and
original independent oracle. The analyzer accepts an explicit receipt and separately
verifies this pre-numerical failure:

```sh
python3 -B experiments/streaming-range-policy/analyze.py --receipt submission.json --preflight-failure
# After corrective retry completion:
python3 -B experiments/streaming-range-policy/analyze.py --receipt submission-policy-02.json
```

README checked: its HTTP pass, range policy API and full-size limitations remain
accurate; no public API/default change requires another main README edit. Primary
reference and current plan explicitly retain this failed gate and unrun status.


## Corrective retry95805 submitted

[New receipt](submission-policy-02.json) pins
`2ff81af1214ca37c5d06fbaa97c73e767db5ebc0`;1428 frozen inputs and40 unchanged
numerical sources checked. Original95799 receipt/failure/cache remain intact.
Corrected-selector reconstructed-snapshot test,three controller regressions,
source/anchor/tool paths,fresh namespaces/free storage,shell syntax,resource plan
and exact scheduler preflight passed. No numerical or resource-budget change.

Results `runs/policy-02/`; log `slurm-95805.log`; retained reusable fixtures/library
`.cache/liftrs/streaming-range-policy/policy-02/`. Completion watcher registered
outside Git with Slurm loaded. No post-submission scheduler/result inspection.
After completion run analyzer with `--receipt submission-policy-02.json`; verify
local and four selected outputs,source/library/payload/profile seals,resource
ledgers and timing boundaries before continuing component forecasts. Upload stays
generic; no full-size cost,default promotion or successful encoding is claimed yet.


## Verified result95805

[Analysis](runs/policy-02/analysis.json), [raw results](runs/policy-02/results.json),
[selected cases](runs/policy-02/budget-cases.json), [receipt](submission-policy-02.json),
[Slurm log](slurm-95805.log). Source2ff81af1;1428 frozen source inputs,library,
anchor,payload and profiles verified. Local CPU/GPU fresh/recovery and all four
selected range outputs match the independent scalar oracle. Ordinary/race checks
passed; all commands exited0 without a guard violation. Controller99.986 seconds.
Peak sampled build RSS607.750 MiB; policy integration150.840 MiB includes fixture,
loopback server,client and backend/context. This is not isolated client RSS.

| Backend and budget | Selected mode | API execution | Selection time | Fetch + chunk hash | Principal host buffers/reserve incl readers | Private work | Owned GPU |
|---|---|---|---|---|---|---|---|
| CPU low | Serialized shared cache |1.202790 s |0.137 ms |0.031212 s |9,528,247 bytes (9.087 MiB) |8 KiB |0 bytes |
| CPU high | Native full cache,explicit borrowing |0.302277 s |0.486 ms |0.030976 s |9,540,535 bytes (9.099 MiB) |8 KiB |0 bytes |
| GPU low | Serialized shared cache |1.771482 s |0.102 ms |0.030310 s |9,528,247 bytes (9.087 MiB) |8 KiB |80,488 bytes (78.602 KiB) |
| GPU high | Native full cache,explicit borrowing |0.336983 s |0.488 ms |0.029956 s |9,540,535 bytes (9.099 MiB) |8 KiB |80,488 bytes (78.602 KiB) |

HPC four CPU workers; GPU one H200,context extra. Low budgets admitted one anchor,
high two;2/33 feasible schedules respectively remain explicitly uncalibrated. Low
rejects the larger native floor; high selects its faster retained95786 anchor.
Each reserves192 MiB runtime headroom and4 MiB caller transport buffers; high
RAM allowance256 MiB. This is fixture admission,not a consumer RSS recommendation.
API times exclude selection and source construction. Sink Write8.189–11.279
microseconds; Commit2.378–2.719 microseconds. The in-memory generic sink is not a
remote upload or durability measurement. These tiny profiled ordered samples
validate execution and accounting,not a general speedup or a fitted full-size model.

Both readers' lifetime counters report508 code fetches/18,769 bytes and27 input
fetches/459 bytes. They include constructor header access; per-call fetch timings
exclude that access. Do not equate these counters to per-call transfer demand
without subtracting the pre-encoding snapshot. Model demonstrations may deliberately
use them as conservative demands,with that overcount stated. No full-size forecast
or default changes. Reusable cache/library and profiles retained at prior locations.

Next step: explicit numerical/private-I/O residual plus serial source,upload and
commit forecasts with exact option/chunk/environment applicability. Unknown
throughput/capacity shapes remain uncalibrated; use existing component evidence
and hypothetical transport scenarios rather than another encoding benchmark.
