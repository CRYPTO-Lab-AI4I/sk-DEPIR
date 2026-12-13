# Full s17 low-memory GPU streaming readiness

STREAM-052/061. **Full native GPU-block run94900 independently verified by audit94938.**
[Native runner](run.py), [explicit packed-field preset](run-byte.py),
[Slurm wrapper](run.sbatch), [capacity preflight](preflight.py),
[saved plans](preflight.json), [offline regressions](test_controller.py),
[analyzer](analyze.py), [scheduler test-only check](scheduler-check.txt),
[shared client harness](../streaming-client-cli/run.py),
[bounded seed fixture](../../encoding/liftrs-shared/streaming_seeded_fixture_test.go).
Source is pinned in [the receipt](submission.json). Measured results are in
[runs/native-gpu-blocks-01/results.json](runs/native-gpu-blocks-01/results.json);
retained data are `.cache/liftrs/streaming-s17-gpu/native-gpu-blocks-01/`.
The optional packed-field full run remains unrun.
This is the existing shared CPU/optional-CUDA file encoder, not a new s-specific algorithm.

## Why this follows s16

[Latest full s16 pair94839 passed independent audit94855](../streaming-s16-blocks/report.md#verified-result94839-after-audit94855).
GPU blocks encoded in51 min58 s versus same-source CPU blocks1 h6 min31 s,
21.9% lower time,with equal buffers/work/file traffic. Recommend the explicit
native GPU-block preset for the first full wide-domain run. Keep CPU block
fallback and optional compact fields;GPU transfer cost is part of complete time.

Historical94755 small batches took78 min31 s and larger batches90 min32 s;
retain validated default min(tile,2^20),do not repeat batch-only tuning. Latest
pair also includes bulk native I/O in both arms. CPU streaming through s15 and
GPU streaming through s16 remain measured;resident s17 is a different architecture.

## Retained HPC sources and correctness reference

| Source | Existing path / extent / provenance |
|---|---|
| Preprocessing, borrowed read-only |`.cache/liftrs/gpu-s17-full-preprocessing/s17-m2-t5/code/online.bin`,152945218341 bytes (142.441 GiB); [producer75832](../gpu-s17-full-preprocessing/runs/resume-02/results.json) |
| Historical packed output, copied once as benchmark oracle |`.cache/liftrs/s17-full-encoding/gpu-retry-02/gpu/word-packed.bin`,36507222016 bytes (34 GiB); [resident GPU producer76706](../s17-full-encoding/runs/gpu-retry-02/gpu/results.json) |

Code SHA256 `bf61a05605bb446f633411151ef6da11a736b7d5065a777fde615aa9acc71076`;
output SHA256 `90bbdca5a34ca09b13bf44d274e7a9ec93b859d94b6778061ce62c2ebadb42f1`.
Configuration pins the complete producer-result hashes. The preprocessing seal
is in `stage_manifests.code.files.online.bin.sha256`; the oracle seal is in
`phases.phases.pack-output.sha256`, independently read back in that producer.
These large files were intentionally excluded from older flat `cache_sha256`
inventories. Use their actual explicit seals, not fabricated inventory entries.
The shared selector preserves the old flat-cache path for historical experiments.

Preflight checks source status/hash manifests, file sizes, code identity/counts,
seed71 and matching original code identity for the oracle. The admitted worker
must reread both full source hashes before encoding. Code hashing emits actual
byte progress with bounded memory. Oracle copying also hashes/reports byte progress.
The fixture rechecks code/oracle and generates only packed seed71 input in64-KiB
buffers (8237703182 bytes,7.672 GiB); no expanded message, preprocessing or resident
reference encoding. The resident reference shares arithmetic and provides narrower
pipeline/layout evidence, alongside retained independent small correctness tests.

## Readiness issues fixed before allocating resources

The old experiment-only `8*N` code-payload proxy allowed128 GiB, smaller than the
actual142.441-GiB payload. Both CLI recipe generation and the seed fixture used
that assumption. The harness now admits exactly `4*(K+1) + extensionBytes*N`,
including base-field P and the width-dependent spectrum; the Go fixture derives
its limit from the canonical header layout. Library load checks were not relaxed.
The exact s17 payload is152945218288 bytes, excluding its53-byte header. Focused
Go/Python regressions cover this boundary and old s16 payloads.

Wider eight-byte slots also require reducing transpose edge4096→2048 for64-MiB
tiles. Prefix/full fused levels7/6 fit the actual native word capacity. The first
header-only probe caught the oversized transpose; corrected presets pass. Saved
negative probes prove both the legacy payload cap and oversized edge are rejected
without GPU/context/work allocation. The initial negative-test assertion expected
a lower-layer error message; it now checks the actual CLI header-limit error.
These were preflight findings, not failed HPC allocations.

## Explicit storage/time choice

Same code parameters: s17, dimension2, curve degree5, K3876566203, N17179869184.
Same input, canonical representation, small Taylor batches,64-MiB tiles,
2048 transpose edge, b12/256-KiB bucket queues (1 GiB total),4-MiB tags, explicit
reuse disk mode and byte-aligned output records. Native is the first-run baseline;
optional five-byte fields change private storage only.

| Cost | Native temporary fields (default) | Optional packed fields |
|---|---|---|
| Temporary extension slot |8 bytes |5 bytes for34-bit values |
| Working files plus growing output |128 GiB |80 GiB |
| Packed input / benchmark oracle |7.672 GiB /34 GiB |Same |
| Projected new payload peak |169.672 GiB |121.672 GiB |
| Proposed new retained-file cap |256 GiB |192 GiB |
| Planned host buffers including managed reserve |1146.688 MiB |1146.688 MiB |
| Planned device payload plus reserve |320 MiB |320 MiB |
| Extra arithmetic / GPU transfer work |Reference schedule |Same transforms/transfers; CPU field encode/decode and smaller private-file bytes |
| Complete encoding runtime |Explicit GPU-block model~7.4 hours,coarse6–18 hours;CPU-block model~9.4 hours |Unmeasured;could improve or regress;no reliable full-size penalty estimate |

Private extension-file traffic is37.5% smaller with five-byte packing; source
code, input and tight output sizes do not shrink. Small s17 transform measurements
suggested modest gains in some cases, but were noisy and do not establish a full
runtime advantage. Output ordering dominates planned RAM, so this packing saves
disk without reducing the principal host/device plan. Choose explicitly through
`run-byte.py` or wrapper `--packed-fields`; never enable it automatically when
memory/storage is available. The final output is tight **17 bits/value,34 GiB**
for either preset, not the temporary slot width.

The native preset isolates the first full wide-domain streaming run using the
validated default layout. It is not claimed to be the fastest unmeasured s17 mode.
No recomputation or extra FFT is introduced by either packing choice.

## Proposed allocation and generous cutoffs

| Resource | Both presets unless specified |
|---|---|
| HPC hardware |One H200,4 CPU cores, one node |
| Requested host RAM / process RSS guard |16 GiB /12 GiB |
| Go soft limit / library host-buffer cap |8 GiB /2 GiB |
| Backend metadata reserve within library cap |32 MiB (extra headroom over the previous8-MiB reserve; actual setup unmeasured) |
| Owned GPU cap / allocation reserve |512 MiB /64 MiB; CUDA context/driver extra |
| New retained files |Native256 GiB; explicit packed192 GiB |
| Node-local scratch |4 GiB |
| Input-preparation timeout |30 minutes plus15-second profile flush grace |
| Per-encoding CLI / complete controller / scheduler cutoff |36 /40 /48 hours |
| Maximum allocation charge |48 GPU-hours, excluding queue wait |

Native encoding9–26 hours is a projection from measured s16 with fourfold domain
and wider/deeper arithmetic; not a bound. Source verification/setup/recovery and
final checksums are extra, with many hours of controller/scheduler headroom.
Packed full-size runtime remains unknown; these cutoffs are guards, not guarantees.
Partial profiles, phase data, input/oracle and work files survive failures, but
interrupted in-place arithmetic does not have a numerical restart guarantee.
No capacity estimate authorizes these increased disk/time budgets.

The new-file peaks include the duplicate benchmark oracle. A production client
omits that34 GiB copy. Borrowed142.441-GiB preprocessing is real existing storage,
not free space. With a full local code cache and packed input, current local-client
payload storage is about278.113 GiB native or230.113 GiB packed before headroom;
20% spare space makes about333.736/276.136 GiB. Final output overlaps consumed
work and is not added twice. Remote-source/output adapters could reduce cache
requirements later, but are not implemented/validated by this run.

The header plans fit the proposed host/device limits with substantial headroom;
actual s17 backend allocation, sampled RSS, cgroup/page-cache use and full runtime
remain unmeasured. Requested RAM and principal buffers are not a validated physical
memory minimum. No laptop/consumer-GPU timing or end-to-end remote-client claim.
CPU encoding remains available without CUDA, but full CPU s17 streaming is unrun.

## Commands and validation status

```sh
python3 -B -m unittest discover -s experiments/streaming-s17-gpu -p test_controller.py
python3 -B experiments/streaming-s17-gpu/preflight.py
python3 -B experiments/streaming-s17-gpu/run.py --check
python3 -B experiments/streaming-s17-gpu/run-byte.py --check
bash -n experiments/streaming-s17-gpu/run.sbatch
# Only after resource admission and a pinned source commit; choose ONE:
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-s17-gpu/slurm-%j.log \
 experiments/streaming-s17-gpu/run.sbatch native-01 --revision <commit>
# Explicit alternative:
sbatch --parsable --output=experiments/streaming-s17-gpu/slurm-%j.log \
 experiments/streaming-s17-gpu/run.sbatch --packed-fields byte-01 --revision <commit>
```

Header-only native/packed capacity plans, exact/legacy-limit rejection, source
manifest/extent/seed/code identity, both budget/preset selectors, syntax and focused
ordinary Go/Python regressions passed. The old retained0546df60 ordinary CLI was
used for header planning; current-source builds/full hashes/metadata setup and
full numerical work remain for the admitted allocation. Use existing validated
launch/kernel patterns; no redundant calibration/sanitizer allocation is needed.
The shared runner keeps profiles/native timestamped progress/resource guards and
saves completed phase evidence. The [Slurm test-only check](scheduler-check.txt)
accepted the48-hour resource request without creating a job, reservation or user
admission. **No full s17 job has been submitted.**


## GPU-block readiness after verified94839

[Full s16 pair94839/audit94855 passed](../streaming-s16-blocks/report.md#verified-result94839-after-audit94855).
Use the new explicit [native GPU-block runner](run-gpu-blocks.py),invoked through
`run.sbatch --gpu-blocks native-gpu-blocks-01 --revision <approved-commit>`.
Default run.py/run-byte.py preserve CPU-block native/compact references;no
ordinary client/backend default is changed. Shared configure(packed,gpu_blocks)
only adds explicit schedule selection;no s-specific arithmetic implementation.
Analyzer reads receipt`gpu_blocks` (missing meansfalse for compatibility) and
field_packing to bind the actual recipe. Any real submission must include both
fields. Packed GPU-block configuration is header-checked but not the recommended
first run;full compact runtime remains unknown.

Current retained independently audited94839 ordinary CLI plans all four storage/
block presets. [Regenerated preflight](preflight.json):host1146.688 MiB including
managed reserve,device320 MiB including reserve for all. Native128 GiB work and
169.672 GiB new payload vs optional compact80/121.672 GiB. Producer/source/oracle/
seed71/code identities and legacy cap/oversized-transpose rejections still pass.
No large payload hash rerun,GPU context or future-revision build by preflight.

For the **recommended native GPU-block** preset,keep proposed resources above:
1H200,4 cores,16 GiB requested RAM/12 GiB process RSS guard/8 GiB Go soft cap,
2 GiB library host buffers with32-MiB metadata reserve,512 MiB owned device cap
with64-MiB reserve(context extra),**256 GiB new retained cap**,4 GiB scratch,
36-hour CLI/40-hour controller/48-hour scheduler. No tighter cutoffs follow from
a better estimate. CPU-block native/compact alternatives retain proposed256/
192-GiB caps. These exceed the approved full-s16 storage/deadline envelope,so
**explicit resource admission is still required before submission** under AGENTS.

GPU blocks add exactly one upload/download per fused-block call. Prefix2^33 and
full2^34 domains use8-byte words;three prefixes and two full transforms add
**448 GiB each direction,896 GiB total** compared with CPU blocks. File bytes,
transforms,host/device principal buffers and workspace stay the same. Transfer
latency already included in s16 measurement,but wide full-size throughput is
unknown. Native reference model7.36 hours (coarse6–18 hours);CPU-block same-source
model9.42 hours,packed full runtime unknown. These are models,not runtime bounds
or consumer-GPU predictions. Source verification/input preparation/output/recovery
and resource overhead are additional;retain generous scheduler limits.

The broader same-model s18 reference becomes31.18 hours (coarse24–80 hours),not
yet the24-hour optimization goal. Wide arithmetic and larger-domain behavior
still require this s17 measurement before another full-size claim/admission.
No job,reservation or notifier has been started for s17.


## Approved native GPU-block run94900

User approved the exact resource proposal on December12,2026.
[Immutable receipt](submission.json), [results destination](runs/native-gpu-blocks-01/),
[Slurm log destination](slurm-94900.log). Numerical source
`387812a41fa4e0170130d678162041a92a2c99e9`;1287 build inputs checked.
Submission command:

```sh
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-s17-gpu/slurm-%j.log \
 experiments/streaming-s17-gpu/run.sbatch --gpu-blocks native-gpu-blocks-01 \
 --revision 387812a41fa4e0170130d678162041a92a2c99e9
```

Selected:explicit GPUBlocks,native temporary fields,reuse disk mode,byte output
records,small default Taylor snapshots and packed(per-term) source reads.
Not selected:five-byte fields,coalesced reads,larger snapshots,private row/product
fusion. This tests the current fastest validated full-s16 composition at the
wide-field boundary,without mixing previously regressed experimental choices.
See [mode selection and measured costs](../../docs/streaming-client.md#optional-modes-and-experiment-selection).

Actual resources match approval:1 H200,4 cores,16 GiB requested RAM/12 GiB RSS
guard/8 GiB Go soft cap;2 GiB library host buffers with32-MiB metadata reserve;
512 MiB owned device cap including64-MiB reserve(context extra),256 GiB new
retained-data cap,4 GiB scratch,36-hour CLI/40-hour controller/48-hour scheduler.
128-GiB work,169.672-GiB projected new payload;model7.4h(coarse6–18h,not bound).
No deadline tightened. Source/preset identity,tools,fresh namespaces,actual source/
oracle paths,capacity and256-GiB free storage passed preflight;worker performs
full hashes/current builds/metadata checks before encoding.

Host completion notifier registered outside Git. No scheduler state,live logs
or results inspected. The running job's files are retained in the paths above;
commit completed evidence after its completion notice,not while it is written.
This approval covers this native s17 run,not full s18 or optional extra full modes.


## Worker result94900 and independent audit

STREAM-063, December13,2026. [Receipt](submission.json),
[raw results](runs/native-gpu-blocks-01/results.json),
[phase/profile summary](runs/native-gpu-blocks-01/profile.log),
[progress log](runs/native-gpu-blocks-01/progress.jsonl), [Slurm log](slurm-94900.log).
Source `387812a41fa4e0170130d678162041a92a2c99e9`; HPC one H200/four CPU cores,
16 GiB requested RAM. Exact admission/guards and invocation are above.
Go1.27.3/GCC14.2/CUDA12.9.1; profiled warm shared HPC storage, seed71.
GPU blocks, native fields, reuse, byte records, small Taylor windows were explicit.
No database recomputation, preprocessing or resident reference encoding was run.

| Measurement | Worker result |
|---|---|
| Encoding | **21814.999 seconds (6 h3 min35 s)** |
| Coefficient computation | 18859.874 seconds (5 h14 min20 s) |
| Output ordering and packing | 2955.125 seconds (49 min15 s) |
| Fresh CLI including verification/setup/profile flush | 22037.676 seconds (6 h7 min18 s) |
| Entire controller including builds, fixture, recovery and profiling | 23384.726 seconds (6 h29 min45 s) |
| Sampled peak process-group RSS | **1384.109 MiB (1.352 GiB)**; not whole-node/page-cache memory |
| Owned GPU allocations | **259.138 MiB**; context/driver extra |
| Peak work plus growing output | **128 GiB**; final34 GiB output included, not additional at peak |
| Ordinary-build completed-output recovery | 383.973 seconds (6 min24 s), no CUDA allocations |
| Canonical output | **36507222016 bytes (34 GiB)**,17 bits/value; SHA256 matches retained76706 oracle |

All11 commands exited zero; no resource guard fired. Worker verified full code
and oracle SHA256, canonical output, commit/binding and ordinary recovery. Offline
review verified receipt/revision, all1287 build-input hashes, exact fixture/config,
command guards, file extents, small payload hashes and fresh/recovery agreement.
**Independent post-run reread is pending**; scheduler completion alone is not validation.
The oracle shares arithmetic with this implementation; independent small-case
references remain the separate correctness evidence. No full CPU-only s17
streaming, five-byte-field s17 or full s18 encoding result is implied.

Coefficient file reads were24354344356784 bytes (22.15 TiB), writes6356535869440
bytes (5.78 TiB). These are cumulative API bytes, not retained disk or physical
storage/network traffic. Phase seconds: Taylor11608.204, rows1915.894,
columns1877.231, transpose2764.629, pointwise381.340. Taylor is53.2% of encoding;
output13.5%, transpose12.7%. CPU profile flat samples include syscall28.7%,
cgo27.2%, rankVectorRows12.1%, memory copy7.9% and clear6.8%; cgo time includes
native/GPU waits, not just useful GPU arithmetic. These results prioritize
Taylor source traffic/vector preparation and file-pass overlap investigations.

The s18 reference now uses the measured wide-field s17 baseline:
`21814.999 * 4 * (18/17) / 3600 = 25.665 hours`, approximately26 hours.
There is no second wide-slot penalty. Keep the prior coarse24–80-hour uncertainty
band (not bounds); full-size I/O/cache behavior and consumer hardware remain
unknown. CPU-only4–12-day estimate is unchanged. No full s18 job is authorized.

### Independent audit resources and reproduction

[CPU-only adapter](verify.py), [Slurm wrapper](verify.sbatch),
[shared verifier](../streaming-s16-gpu/verify.py),
[shared payload/source checker](../streaming-client-cli/analyze.py).
Run `sbatch --output=experiments/streaming-s17-gpu/slurm-verification-%j.log
experiments/streaming-s17-gpu/verify.sbatch --revision <audit-commit>`.
The receipt records the exact submitted command and revision.
Readback inventory is270704593197 bytes (252.113 GiB), including borrowed code,
original and copied oracle, output, input and small metadata; no new large cache.
Earlier54.845-GiB audit took122.754 seconds; proportional estimate is564 seconds
(about9.4 minutes), with storage variability. Allow1800 seconds worker plus15-second
kill grace/2400-second scheduler,4 CPU cores/16 GiB requested RAM/4 GiB address-space
cap,zero GPUs,one node. These are below the approved s17 ceilings, replacing the
smaller audit's inadequate480-second cutoff. Shared progress emits actual completed
bytes every30 seconds, retains partial failure evidence and checks pinned sources.
No numerical encoding is repeated. `verify.py --check`, shell syntax and all three
existing controller regressions passed before submission.

Audit **94938 submitted**, pinned source9d4a50d8; [receipt](verification-submission.json),
future results `verification/results.json`, log `slurm-verification-94938.log`.
Independent readback remains pending. No agent monitoring.


## Independently verified94900 after audit94938

STREAM-066, December13,2026. [Audit receipt](verification-submission.json),
[audit result](verification/results.json), [sealed analysis](runs/native-gpu-blocks-01/analysis.json),
[audit log](slurm-verification-94938.log), [audit script](verify.py),
[Slurm wrapper](verify.sbatch). Audit source9d4a50d8; producing source387812a4.
All prior pending-audit statements above describe the earlier handoff; this is
the current verified status. No numerical encoding was repeated.

The CPU-only audit passed in**610.799 seconds (10 min11 s)**,peak Python RSS
**45.602 MiB**,zero GPUs. It reread**270704593197 bytes (252.113 GiB)** including
borrowed preprocessing,original/copied oracle,input,canonical output and metadata.
All1287 producing source hashes,plugin/payload seals,code/input identity,canonical
output SHA256,commit/source binding,profiles,ordinary recovery and guard evidence
passed. On receipt,the handler independently checked all six audit-source hashes
against pinned Git objects,the sealed analysis hash and all24 small evidence hashes;
it did not repeat the large audit readback. Analysis SHA256:
`e738405dc936bf2e13a81e24bb51f15a62b836b489299b0e96ad45244f8a4a89`.

Full s17 native GPU-block streaming is now verified:encoding6 h3 min35 s,
CLI6 h7 min18 s,1384.109 MiB sampled process-group RSS,259.138 MiB owned GPU,
128 GiB peak work including growing output,34 GiB tight final output. Hardware:
HPC one H200/four CPU cores/16 GiB requested RAM. Context/driver and whole-node
page-cache memory are not included in the owned-GPU/process-RSS figures.
The canonical SHA remains90bbdca5a34ca09b13bf44d274e7a9ec93b859d94b6778061ce62c2ebadb42f1.

No new runtime baseline or s18 projection follows from checksum verification.
The~26-hour native GPU s18 model remains unmeasured;CPU-only full s17 streaming,
full compact s17 and full s18 encoding remain unrun. The now-verified94940 bounded
comparison makes compact+coalesced a useful full s17 disk-saving candidate,but
that separate full-mode experiment still requires explicit admission. No new
job submitted;no other scheduler/process state inspected.
