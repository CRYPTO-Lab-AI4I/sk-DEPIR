# Larger bounded Taylor batches

STREAM-049. **94754 passed correctness; performance is mixed. Larger batches remain explicit tuning.**
[Paired runner](run.py), [Slurm wrapper](run.sbatch), [offline regression](test_controller.py),
[analyzer](analyze.py), [shared paired controller](../streaming-field-codec/run.py),
[common numerical verifier](../streaming-coefficient-profile/run.py),
[benchmark fixture](../../encoding/liftrs-shared/streaming_taylor_batch_profile_test.go),
[admission/dataflow regression](../../encoding/liftrs-shared/streaming_taylor_batch_test.go),
[shared scheduler](../../encoding/liftrs-shared/distributed_taylor.go),
[file executor](../../encoding/liftrs-shared/streaming_fft.go).
Pinned source `477a245b7fed87d94773e86859b12f8b490cc098`; [receipt](submission.json).
Results destination `runs/batches-01/`,
raw files `.cache/liftrs/streaming-taylor-batches/batches-01/`; no numerical result
claimed before completion.

## Motivation and candidate

[Full s16 encoding94747 independently passed](../streaming-s16-gpu/report.md#verified-result-94747-audit-94753).
Taylor work took 2552.831 of 4751.869 encoding seconds (53.7%). The file executor
allocates a tile for vector/fused work, but previously capped packed Taylor
snapshots at 2^20 values, using only 4 MiB at s16 even when a 64 MiB tile was admitted.
Larger snapshots can reduce read/write calls and CPU/GPU callback/launch overhead.

The candidate shares the same CPU/GPU ticket scheduler and arithmetic. Packed
single-client execution uses `min(admitted tile words, 2^24)` capacity. No new
buffers: source/target values, file codec bytes and GPU/pinned storage were already
admitted and allocated for the tile. Single-client plan validation permits the
larger bounded workspace; multi-rank validation and existing additive-transform
admission retain their 2^20-word ceiling. Coalesced-read capacity remains limited
by its existing planned staging buffer, so it receives no unbudgeted RAM increase.
Metadata validation and execution use the same capacity helper. No source trimming,
term/phase order, target coverage, file format, CUDA ABI or backend-selection change.
Small tiles retain their previous schedule.

This is a runtime candidate, not an adopted measured speedup. Planned host/device/
file peaks and total arithmetic/transfer/serialized bytes are expected unchanged;
call counts should fall. Sampled RSS/cache behavior and wall time remain unknown
until measurement. No memory-for-time exchange is claimed as free. Preserve the
verified baseline revision if results regress; full integration is a later gate.

## Comparison and correctness

Baseline `b6472ab3ca18f3aa99f0727b45d63c26ecf95cab` has the verified s16 numerical
implementation with the previous cap. Candidate is the submission revision. Use
one current source-built, checksum-sealed CUDA plugin for both; GPU arithmetic and
plugin source are unchanged. Inject the exact committed new benchmark-only test
file into the baseline snapshot, record its SHA/source revision, and verify it was
absent in the pristine baseline. All other baseline files stay as originally
sealed. This fixture addition is explicit provenance, not a numerical baseline edit.
Historical paired experiments keep their original fixture and verifier defaults.

Three 2^22-point cases: s16/native32-bit, s17/native64-bit, s17/five-byte temporary
fields. Each has 2^22-word tiles, eight fused levels, 512-edge transpose, packed
Taylor reads and in-place file transforms; plan host cap 256 MiB. The snapshot
ceiling therefore changes 2^20→2^22 for this study. Each source version runs a full
forward/inverse transform on both CPU and explicit CPU-fused/CUDA-window-vector
backends, compared with the resident native oracle. Total 24 timed transforms plus
six oracle preparations. Save each completed case, profiles, native phase/pass/
work counters and controller guards. Host observations alone are not progress.

Verify exact input/output/representation/host-plan/device ownership/total callback
words/targets/file bytes/transfer bytes across revisions. Require nonincreasing
read/write/GPU call counts and at least one reduced window-call count; vector and
fused-call counts remain equal. Do not require faster time as a correctness check:
measure it. Baseline/candidate profiles, complete transform phases and callback
costs stay separate. Ordinary CPU-only admission/dataflow/distributed tests run
without CUDA. Small independent direct-polynomial tests remain; the large oracle
shares native arithmetic, so large agreement is narrower pipeline evidence.

## Resource plan and reproducibility

Existing admitted small-test subset: HPC one H200, 4 CPU cores, 16 GiB requested
host RAM/12 GiB process RSS guard/8 GiB Go soft cap, 512 MiB owned device cap,
2 GiB new retained cache/4 GiB scratch, 600-second numerical test per version with
15-second profile flush grace, 1200-second controller/1800-second scheduler limits.
No resource increase. Single GPU owner per case uses at most about 64 MiB tile
payload plus metadata; driver/context extra. Host storage buffers 64/128/160 MiB
for s16-native/s17-native/s17-byte, plus fixture/oracle/GPU staging/native setup and
runtime. Peak RSS unmeasured; the existing 12-GiB guard remains.

Retained numerical files 96+192+168 MiB per revision = **912 MiB** total, plus two
binaries/plugin/profiles/metadata; a 512 MiB allowance remains below 2 GiB. Separate
baseline/candidate snapshots and Go build cache stay in 4 GiB scratch. Keep data and
profiles for follow-up. Expected suite a few minutes using prior 2^22-point/baseline
build measurements, not a bound; no full database or preprocessing copy. Preflight
checks source/fixture paths, exact injection, CUDA/compiler environment, reusable
snapshot/workload patterns and budgets before expensive phases.

```sh
python3 -B -m unittest discover -s experiments/streaming-taylor-batches -p test_controller.py
python3 -B experiments/streaming-taylor-batches/run.py --check
bash -n experiments/streaming-taylor-batches/run.sbatch
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-taylor-batches/slurm-%j.log \
 experiments/streaming-taylor-batches/run.sbatch batches-01 --revision <commit>
python3 -B experiments/streaming-taylor-batches/analyze.py
```

Focused ordinary Go local/distributed admission, large snapshot dataflow,
coalesced storage and file plan regressions passed. Python paired-counter/budget/
corruption checks and existing controller regressions passed. Device correctness,
CPU/GPU wall time and physical memory behavior pending. Fixed-order profiled warm
HPC NFS subdomains, not statistical/full s17–18/laptop/SSD timings. Field width is
representative; full global geometry and whole-encoding costs remain distinct.
After this gate, keep or revert the candidate using measured whole-transform
costs and prepare a complete s16 integration follow-up under its existing limits.
No full s17 budget is admitted by this study.


Submitted94754 after1235 candidate/1229 pristine-baseline source inputs and exact
runner/wrapper/shared-fixture paths passed preflight. The fixture was absent in
baseline and its byte-identical injection was checked before submission. Existing
small-test resource envelope unchanged. Host completion notifier registered
outside Git; no monitoring/results or other-job inspection after submission.
Result/log destinations remain pending worker completion; submission is not a
performance result. Full s16 integration follow-up waits for this gate.


## Verified result 94754

[Analysis](runs/batches-01/analysis.json), [results](runs/batches-01/results.json),
[baseline cases](runs/batches-01/baseline/cases.json),
[candidate cases](runs/batches-01/candidate/cases.json), [Slurm log](slurm-94754.log).
Source477a245b/baselineb6472ab3: all1235/1229 pristine source hashes, injected
fixture and shared CUDA plugin seals,48 retained payloads (912 MiB),24 complete
CPU/GPU forward/inverse outputs, transfer/serialized-byte/allocation/callback-work
invariants passed. Window calls115→32 per transform (72.2% fewer), file read
calls17382→16717 and writes16502→16419; data bytes unchanged. No guard fired.
Controller187.432 seconds; sampled baseline/candidate group RSS527.797/500.664 MiB.

| Case / backend | Mean complete transform, baseline → candidate | Taylor phase, baseline → candidate |
|---|---|---|
| s16 native CPU |3.013 →4.497 seconds (49.3% slower) |0.853 →0.783 seconds |
| s16 native GPU hybrid |0.972 →0.897 seconds (7.7% faster) |0.699 →0.629 seconds |
| s17 native CPU |3.568 →3.598 seconds (0.8% slower) |1.238 →1.121 seconds |
| s17 native GPU hybrid |1.373 →2.137 seconds (55.6% slower) |0.949 →0.950 seconds |
| s17 byte CPU |3.402 →3.364 seconds (1.1% faster) |1.053 →1.011 seconds |
| s17 byte GPU hybrid |1.251 →1.303 seconds (4.1% slower) |0.853 →0.909 seconds |

Each mean pools one forward and one inverse, not statistical replicates. The two
largest complete regressions coincide with spikes in the unchanged transpose:
s16 CPU forward0.092→3.241 seconds and s17 native GPU forward0.156→1.657 seconds.
These spikes are measured and retained, not subtracted. Source of that variance
is not isolated. Taylor itself improves for s16 CPU/GPU and s17 CPU, is flat for
s17 native GPU and slower for s17 byte GPU. Fewer calls do not establish a general
speedup; neither is there evidence to attribute all regression to batching.

Decision: restore the validated default limit (min(tile,2^20)). Add optional,
backend-independent `StreamingTileOptions.TaylorWords`; explicit larger values
must fit the admitted tile and coalesced staging and never exceed2^24. Zero is
omitted from metadata JSON and preserves existing defaults. Same shared scheduler,
no extra buffers/representation/arithmetic change. Full s16 integration selects
2^20 and2^24 explicitly in one allocation; do not silently enable large windows
for all CPU/wide GPU clients based on this study.

[Full s16 integration pair](../streaming-s16-batches/report.md) follows the recorded
integration gate under unchanged full-s16 limits, reusing sealed input/oracle/profile.
Two complete encodings compare whole CLI/phase/IO/resource/output/recovery costs.
Replay94754 using its pinned477a245b source: it measured the provisional automatic
batch candidate before the validated default was restored. Subsequent source
requires explicit TaylorWords tuning; the historical result is not relabelled.
