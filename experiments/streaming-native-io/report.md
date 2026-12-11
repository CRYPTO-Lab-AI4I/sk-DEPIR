# Bulk native streaming file I/O

STREAM-053. **Bounded comparison94775 passed and verified.** Earlier94774 failed at test
selection; its partial evidence is preserved below. Full database integration and
s18 runtime remain unmeasured.

[Runner](run.py), [Slurm wrapper](run.sbatch), [offline controller tests](test_controller.py),
[post-run analyzer](analyze.py), [shared paired controller](../streaming-field-codec/run.py),
[native adapter](../../encoding/liftrs-shared/streaming_native_io.go),
[file-store callers](../../encoding/liftrs-shared/streaming_fft.go),
[focused tests](../../encoding/liftrs-shared/streaming_native_io_test.go),
[identical baseline/candidate fixture](../../encoding/liftrs-shared/streaming_native_io_profile_test.go),
[optimization plan](../../docs/streaming-optimization.md).
Baseline revision: `d09f3734fb2998d1a4c45de8551587b6238cb5a2`. The candidate
revision is pinned by the submission receipt when submitted. No preprocessing,
full database, full s17 admission or new storage layout is part of this test.

## Motivation and first implementation

The verified [full s16 baseline94755/audit94768](../streaming-s16-batches/report.md#verified-result-94755-audit-94768)
encoded in 4710.514 seconds. Coefficient Taylor took 2572.308 seconds, output
782.967 seconds; coefficient serialized file traffic was 2177832317372 bytes read
and 685044531200 bytes written (1.981 and 0.623 TiB). These are logical counters,
not physical disk traffic. Large Taylor batches reduced calls without reducing
bytes and were 15.3% slower in the full pair. The first new change removes work
inside existing native transfers, without another batch-size sweep.

`fileWordStore` previously decoded/encoded native words individually through
little-endian integer operations. On little-endian hosts, decode now bulk-copies
from successful read staging into words, and encode borrows the pointer-free
word slice as bytes for the synchronous WriterAt call. The unsafe byte view is
isolated and bounded to the live word slice; it may not be retained or used for
asynchronous work. Empty slices are handled without taking element zero.
No pointer-bearing value is reinterpreted. Tests force the scalar portable
fallback and compare against independent encoding/binary bytes.

Reads deliberately **retain byte staging**: direct reads into words would alter
the destination on a partial/error read. All previous file extent, staging-cap,
short-I/O and counter behavior is retained. The generic type is only uint32 or
uint64; private callers derive the matching width from validated plans. Native
code-file sections can start at unaligned byte offsets; no aligned mmap or file
reinterpretation is introduced. Five-byte packed fields retain their validated
direct codec and padding rejection. The compact case is a control for this
native optimization, though remaining native artifact reads may also benefit.

Memory/time/storage trade-off: no new planned buffers, arithmetic, file calls,
file/GPU bytes, storage or GPU setup. One write-side memory copy and per-word
conversion are removed on little-endian hosts. Read staging is not reclaimed.
Complete speedup remains unknown. Ordinary CPU builds remain CUDA-independent;
public options, immutable representation, recipe/recovery binding and canonical
output do not change. Historical validated source remains the baseline.

## Exact bounded comparison and resources

Reuse the admitted small-validation budget: HPC one H200, four CPU cores,
16 GiB requested RAM, 12 GiB process RSS guard, 8 GiB Go soft cap, 512 MiB owned
GPU cap (driver/context extra), 2 GiB new retained cache, 4 GiB scratch,
600-second numerical test per version with 15-second profile flush grace,
1200-second controller and 1800-second scheduler. No resource increase requested.
Go1.27.3/GCC14.2/CUDA12.9.1, sm90, shared HPC NFS. Allocation guards and bounded
native/Go progress logs are inherited from validated runners. Initial environment,
filesystem, sources and executable paths are checked in the allocation.

For each source revision, measure complete forward and inverse transforms on
CPU and the explicit CPU-fused/CUDA-window-vector hybrid, dimension22 (2^22
values). Both use the byte-identical injected fixture, shared sealed unchanged
CUDA plugin and deterministic retained oracle. Cases:

| Field / storage | Tile / transpose edge / fusion | File executor buffers |
|---|---|---|
| s16 native, 4 bytes/value | 1M words /512 /8 levels | 16 MiB |
| s18 native, 8 bytes/value | 1M words /512 /5 levels | 32 MiB |
| s18 compact, 5 bytes/value in native8-byte arithmetic | 1M words /512 /5 levels | 40 MiB |

Widths/fusion reflect their different schedules, not an isolated s16/s18
comparison. Same native/compact s18 input and forward hashes are required.
Each case saves all four completed samples, output files, clocks/callback counters
and hashes immediately before the next case. Preserve profiles for both versions.
Worst-case retention using eight native-width files/case/version is 1280 MiB;
with 256 MiB binary/metadata allowance it is 1536 MiB, below the 2-GiB cap. This
reuses the previous diagnostic shape (~125–190 seconds for earlier paired suites)
with ample setup/build/controller headroom, not a new calibration allocation.

Require byte-identical complete forward outputs and inverse recovery, equal
oracle/input identities, callback work/counts, file calls/bytes, upload/download
bytes, owned GPU allocation and planned host buffers. Reject missing controls,
wrong transfer accounting or changed work. Focused native I/O tests run before
candidate transforms, including failing reads without target mutation, short
writes, offsets/sibling regions, empty slices and portable fallback. Existing
compact-field validation repeats as a control; no new arithmetic/GPU kernel or
broad sanitizer suite is warranted. The ordinary CGO-disabled checks repeat.

Fixed-order baseline then candidate, one forward/inverse per backend/case,
profiled warm HPC NFS: this screens an optimization. It is not a statistical
latency study, full global36 FFT/encoding, laptop/SSD/consumer-GPU measurement,
physical peak or a new s18 ETA. Include complete transform and phase times;
callback clocks are nested, not additive. Preserve regressions and investigate
changed unaffected phases rather than dropping them. A mixed result cannot
justify a general speedup or a better s18 projection. A full integration follow-up
is considered only after this comparison, within separately admitted limits.

## Commands, local checks and evidence locations

```sh
python3 -B -m unittest discover -s experiments/streaming-native-io -p test_controller.py
python3 -B experiments/streaming-native-io/run.py --check
bash -n experiments/streaming-native-io/run.sbatch
# Submit only a pinned committed candidate, within the existing small admission.
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-native-io/slurm-%j.log \
 experiments/streaming-native-io/run.sbatch io-02 --revision <candidate-commit>
# After completion notification, verify and reconcile saved evidence.
python3 -B experiments/streaming-native-io/analyze.py --receipt submission-io-02.json
```

[Local check record](checks.txt). Ordinary Go native/compact-field/capacity/Taylor
checks passed; focused unsafe-pointer checking also passed. Python controller,
resource and malformed-evidence checks passed, as did shell syntax. No local
GPU/numerical benchmark has been run. Documentation links and whitespace are
checked before submission. Producing revision/command/resources are saved in
`submission.json`; future results are `runs/io-01/results.json`, samples and
profiles under `runs/io-01/{baseline,candidate}/`, and Slurm log `slurm-<job>.log`.
These paths are planned destinations until submission/worker completion, not
claims of successful results. Large payloads are retained outside Git at
`.cache/liftrs/streaming-native-io/io-01/`; regenerate through the pinned command.
No original caches/profiles are deleted. Host notifier remains ignored outside Git.


## Submission 94774

[Receipt](submission.json), [results destination](runs/io-01/),
[Slurm log destination](slurm-94774.log). Candidate revision
`e679884a632c8b14af0fc7edd179480982d5a2bd`, baseline
`d09f3734fb2998d1a4c45de8551587b6238cb5a2`.
1255 candidate build inputs were source-snapshotted and checked before submission;
fixture paths, fresh result/cache namespace, local toolchain and notifier tools
were checked. Actual source/plugin/full payload checks repeat inside the allocation.
Existing one-H200/four-core/16-GiB-host/2-GiB-cache/30-minute envelope unchanged.
Host completion notifier registered outside Git. No scheduler state, logs or
results inspected; wait for its completion notice before analysis.


## Failed94774, preserved partial evidence and selector correction

[Failed results](runs/io-01/results.json), [quick-check failure](runs/io-01/codec-checks.log),
[baseline samples](runs/io-01/baseline/cases.json), [baseline profile](runs/io-01/baseline/cpu.pprof),
[partial verification](runs/io-01/partial-analysis.json). Overall worker failed after
137.878 seconds; no resource guard tripped. Both builds and all12 baseline
CPU/hybrid forward/inverse cases completed. All candidate focused native I/O,
compact-field and callback checks passed. Candidate numerical timing did not run.

Cause: `NativeIO.*` in quick-check selection also matched the stateful
`TestStreamingNativeIOProfile`. The shared controller still had the baseline
fixture paths in its environment, so that extra test attempted to recreate an
existing baseline directory. This is a preventable test-controller failure, not
a failed arithmetic comparison or evidence of insufficient resources.

The correction uses exact `NativeIO(Errors)?` selection. The shared paired runner
also rejects either quick-check regex when it selects the numerical benchmark,
before source copying/builds/GPU work, and unsets fixture output/cache variables
before quick checks. A focused regression reproduces the old broad pattern,
rejects overlap in either selection, and confirms the wanted tests remain selected.
The retained tagged binary listed exactly7 quick tests and passed all7 with the
new selection; no GPU or benchmark work was performed for that check.

`python3 -B experiments/streaming-native-io/analyze.py --partial` verified receipt,
1255 candidate/1248 baseline source hashes, injected fixture/plugin seals, baseline
sample coverage, full native input/forward files and all24 retained payload hashes
(456 MiB); compact inverse decoding/oracle checks were performed by the worker.
No speedup comparison is available. The first receipt remains immutable at
[submission.json](submission.json). Fresh retry name`io-02`, separate receipt
`submission-io-02.json`, fresh results/cache namespaces, same original numerical
baseline, plugin, workload and resource envelope. Repeat the40-second baseline
in the same allocation as the candidate for a matched pair, preserving old files.
The full-result analyzer now accepts an explicit receipt filename; historical
callers keep their default. No numerical implementation or budget changed.


## Retry94775 submitted

[Retry receipt](submission-io-02.json), [results destination](runs/io-02/),
[Slurm log destination](slurm-94775.log). Source
`5066b01543f20c9253ce212cef5f579f5efb645b`; unchanged numerical baseline
`d09f3734fb2998d1a4c45de8551587b6238cb5a2`.
1255 candidate source inputs and exact test-selection preflight checked before
submission. Existing hardware/memory/storage/deadline limits unchanged; original
receipt, partial output/profile and failure logs retained. Host notifier registered
outside Git. No job monitoring or numerical result claim.

After completion: `python3 -B experiments/streaming-native-io/analyze.py --receipt submission-io-02.json`.
Verify both source maps, fixture/plugin/payload/source-bound output, command/resource
checks and complete timings before deciding any speedup or integration follow-up.


## Verified result94775

[Retry receipt](submission-io-02.json), [results](runs/io-02/results.json),
[verified analysis](runs/io-02/analysis.json), [baseline samples](runs/io-02/baseline/cases.json),
[candidate samples](runs/io-02/candidate/cases.json),
[baseline profile](runs/io-02/baseline/cpu.pprof),
[candidate profile](runs/io-02/candidate/cpu.pprof), [Slurm log](slurm-94775.log).
Source5066b015, original numerical baseline d09f3734. Full1255/1248 source maps,
shared fixture/plugin seals,48 payload hashes (912 MiB), all24 directional
CPU/hybrid samples, full-byte oracles/inverse checks, exact file/callback/transfer/
allocation identities and ordinary checks passed. All commands zero/no guards.
Controller188.606 seconds; sampled group RSS377.359→380.355 MiB, unchanged
planned host/device buffers and disk payload. Context/driver memory is extra.

Means of one forward plus one inverse transform, fixed baseline→candidate order,
profiled warm HPC NFS,4 CPU workers/one H200; each transform has2^22 values:

| Field / storage | CPU baseline → candidate | Hybrid baseline → candidate | Sample time reduction CPU / hybrid |
|---|---|---|---|
| s16 native |2.978 →2.826 seconds |0.929 →0.822 seconds |5.1% /11.5% |
| s18 native |4.211 →3.759 seconds |1.691 →1.293 seconds |10.7% /23.5% |
| s18 five-byte control |3.956 →3.992 seconds |1.517 →1.511 seconds |−0.9% /0.4% |

Native Taylor phase means also fall, while GPU-window callback and unchanged
transpose times vary. Candidate profile no longer lists scalar native read/write
loops among leading flat samples; unresolved native/cgocall CPU samples include
work and cannot be called wrapper overhead. Do not assign every observed timing
change to serialization or claim statistical/general speedup. Compact control
remains effectively unchanged, including its recorded0.9% CPU regression.

Retain bulk native I/O: correctness and bounded native timings support it without
extra buffers/I/O or a new trade-off. Do not rescale the full s18 model from these
subdomains. Full integration gate follows successful related coefficient changes.
Next assess the existing optional source-read coalescing at the current1M-word
Taylor batch rather than add a new kernel or repeat batch-size tuning. It adds
4/8 MiB host staging at s16/s18, same arithmetic/GPU transfers/storage, complete
latency unknown under this newer schedule. [Next exact comparison](../streaming-taylor-sources/report.md).
