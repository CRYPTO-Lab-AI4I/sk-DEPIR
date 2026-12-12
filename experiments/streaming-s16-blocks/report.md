# Full s16 streaming GPU fused-block comparison

STREAM-059. Full pair94839 passed independent CPU audit94855. No new
arithmetic/public option/storage scheme. [Runner](run.py), [Slurm wrapper](run.sbatch),
[offline regression](test_controller.py), [header preflight](preflight.py),
[preflight result](preflight.json), [analyzer](analyze.py),
[handed-off CPU evidence audit](verify.py), [audit wrapper](verify.sbatch),
[shared CLI controller](../streaming-client-cli/run.py),
[public option](../../docs/streaming-client.md#explicit-gpu-fused-taylor-blocks),
[client validation94838](../streaming-client-blocks/report.md#verified-result94838).
Producing source is pinned by submission receipt when submitted. No job result
or improved s18 forecast is claimed before full evidence.

## Decision and exact comparison

GPU blocks passed independent native parity/global36 metadata and zero-error
small memcheck in94797,then complete codeword/ordinary recovery in94838. Bounded
hybrid improvements do not establish end-to-end scaling. Compare the full s16
encoding with CPU versus GPU fused blocks in the **same current CLI/plugin**.
Both arms include native bulk I/O;this isolates block-backend selection within
this pair and does not isolate native-I/O gain versus historical94755.

Use N4294967296,K918672421,s16/m2/t5. Retain all current64-MiB tiles,small2^20
Taylor snapshots,prefix/full fusion9/8,edge4096,packed reads,native temporary
fields,reuse disk mode,byte output records,bucket12 bits with256-KiB queues
(1 GiB),4-MiB tag buffer,tight16-bit8-GiB output. One case`cpu-blocks-cuda`
keeps default CPU blocks;`gpu-blocks-cuda` explicitly enables GPUBlocks. No
coalescing or row/product fusion,so mixed earlier options do not confound results.

Both use the exact retained seed71 input,independently verified94747 oracle
and preparation profile;no input/reference/preprocessing regenerated. Source
`.cache/liftrs/gpu-preparation/s16-m2-t5/online.bin` is borrowed read-only,
SHA`f33dc66cb3b616697866a298ad04dd3d4853fb98bf840f3c81976955bc895874`.
[94747 producer](../streaming-s16-gpu/runs/gpu-01/results.json) SHA
`8ac88cc5a38b1c9234ef1235a4fe8e6dc9edd410b0f45c242116ca5130b05dee`
pins exact input/oracle/profile checksums. Oracle
`1c68bfe60f3914b06e31995afc67d5bb3d0a6776c4750af836f8c9794ee18bb9`
was independently verified by94753;94755 small arm also agrees after94768 audit.
Worker rechecks large source SHA,input/oracle hashes and source manifest before
encoding. Copy only shared benchmark input/oracle,borrow original public code.

## Resources,memory/time/transfer trade-off and deadline

**Existing admitted full-s16 envelope unchanged:**HPC1 H200,4 cores,16 GiB
requested host RAM/12 GiB process RSS guard/8 GiB Go soft cap;2 GiB library
host cap including8-MiB backend metadata reserve;512 MiB owned device cap with
64-MiB reserve,context/driver extra;48 GiB new retained payload cap,4 GiB scratch;
4-hour CLI per encoding,5-hour total controller,6-hour scheduler,no requeue.
Go1.27.3/GCC14.2/CUDA12.9.1,sm90,shared HPC NFS. CPU/GPU paths remain available;
this is optional GPU client validation,not delegated preprocessing.

Each arm needs20 GiB work and leaves8 GiB tight output,consuming/reusing work
files as already validated. During the second arm the first output remains,
plus one8-GiB oracle and1.711-GiB packed input:projected peak **37.711 GiB**.
Binaries/profiles/metadata allowance1 GiB still leaves9+ GiB below48-GiB cap.
Preexisting borrowed public code and old retained datasets are not newly
allocated data;their capacity/cost remains in client deployment tables.

Header-only retained current94838 ordinary CLI plans both modes at1097.688 MiB
principal host+managed reserve and320 MiB reserve-inclusive device budget. These
are plans,not physical/RSS peaks. Owned buffers should match;actual RSS can differ
through allocator/runtime/copy behavior (small94838 had higher sampled RSS in
GPU-block mode). Keep12-GiB guard and job headroom,report measured peaks.

GPU blocks reuse the same device tile but add full-buffer upload/download for
each fused-block callback instead of CPU arithmetic. At s16 each full transform
adds16 GiB each way,each prefix transform8 GiB each way (prefix2^31);the three
prefix and two full transforms therefore add **56 GiB each direction,112 GiB
combined**,plus unchanged existing window/vector/product traffic. These exact
API payload projections are not measured PCIe bus traffic/time. No extra file
passes or storage/recomputation;complete CPU/GPU execution cost is measured.

Historical full small-batch encoding4710.514 seconds (78 min31 s) and the paired
full-run controller10471.587 seconds support an estimated **2–3 hours for this
pair**,including baseline,setup/source reads/hash/profile/ordinary recovery.
GPU-block arm latency remains unknown;do not multiply43% component gain into
this ETA. Two baseline-like78-minute encodings plus overhead fit5-hour controller
and6-hour scheduler with substantial headroom. No tighter cutoffs introduced.

## Validation and timing boundaries

Header preflight uses current retained94838 ordinary CLI,actual source/header/
producer manifests,input/oracle/profile extents and checksums from saved evidence.
It does not scan large payloads,load CUDA,allocate work or encode. It checks
GPUBlocks propagation,both transform shapes,shared allocation plans,20-GiB work
and37.711-GiB new-payload bound. Builds/hashes/metadata repeat in allocation.

The shared runner pins source/plugin,checks paths/tools/preprocessing provenance,
records separate source verification/setup/encoding/output/CLI/recovery clocks,
and saves each completed arm before later phases. Complete output must match
full verified8-GiB oracle;ordinary non-CUDA recovery checks source/options/commit
and full file hashes. Profiles retained for both encodings and historical input
reference. Exact public selection and all plans/guards are checked by shared
evidence verifier. No speedup threshold required to preserve a valid negative
result. Fixed-order CPU-block then GPU-block,one profiled warm-HPC-NFS sample
each;not statistical/unprofiled/laptop/SSD/consumer-GPU timing or full s18 result.

After worker completion use the inherited zero-GPU CPU-only saved-evidence
audit;full readback exceeds30 seconds,so submit and hand off rather than run
interactively. Existing audit budget4 cores/16 GiB host/4 GiB address-space cap/
8-minute worker/10-minute scheduler has measured54.845-GiB readbacks in111 seconds.
The analogous pair inventory fits that scope;confirm actual bytes before launch.
Do not mark independently verified until its receipt/source/file evidence passes.
No repeated numerical encoding/sanitizer is needed for evidence-only audit.

```sh
python3 -B -m unittest discover -s experiments/streaming-s16-blocks -p test_controller.py
python3 -B experiments/streaming-s16-blocks/preflight.py
python3 -B experiments/streaming-s16-blocks/run.py --check
bash -n experiments/streaming-s16-blocks/run.sbatch
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-s16-blocks/slurm-%j.log \
 experiments/streaming-s16-blocks/run.sbatch paired-01 --revision <commit>
```

[Local checks](checks.txt). Future receipt`submission.json`,results
`runs/paired-01/results.json`,per-arm output/profile/recipe under`runs/paired-01/`,
Slurm log`slurm-<job>.log`;not success claims before execution. Retained payloads
outside Git`.cache/liftrs/streaming-s16-blocks/paired-01/data/`;regenerate with
pinned command and retained preprocessing. Preserve old caches/profiles;notifier
remains outside Git. Submission is not authorization for full s17/s18.


## Submission94839

[Receipt](submission.json), [results destination](runs/paired-01/),
[Slurm log destination](slurm-94839.log). Source
`2c515fc5237b82f7c6f619c1c57ae9d2f2ae5b3c`;1286 build inputs checked.
Both header plans,exact recipes,retained code/reference paths,fresh namespaces,
tools and48-GiB storage headroom passed preflight. Existing full-s16 envelope
unchanged. Host notifier registered outside Git;no job state/logs/results inspected.
Expected pair2–3hours,not a bound;5/6hour controller/scheduler preserved.
After completion,verify worker evidence then submit CPU-only full-file audit
within its existing reviewed limits.


## Worker result94839; independent audit pending

[Receipt](submission.json), [worker results](runs/paired-01/results.json),
[metadata/source/plugin review](runs/paired-01/worker-review.json),
[CPU-block encoding](runs/paired-01/cpu-blocks-cuda-fresh.json),
[GPU-block encoding](runs/paired-01/gpu-blocks-cuda-fresh.json),
[GPU-block profile](runs/paired-01/gpu-blocks-cuda-fresh.pprof),
[Slurm log](slurm-94839.log). Source2c515fc5,1286 producing source hashes,
plugin seals,precise options/commit/profile/output/recovery metadata checked.
All worker commands zero,no guards. Both output hashes match the verified8-GiB
oracle. **Large payload readback is still pending;this is not independently
verified full-file evidence yet.**

| Full s16 CUDA client | CPU blocks | Explicit GPU blocks |
|---|---|---|
| Encoding |3990.755 seconds (1 h6 min31 s) |3117.731 seconds (51 min58 s) |
| Coefficients |3203.087 seconds |2370.469 seconds |
| Canonical output |787.667 seconds |747.262 seconds |
| CLI wall time |4013.472 seconds |3139.662 seconds |
| Sampled process RSS |1446.766 MiB |1433.102 MiB |
| Owned GPU allocation |257.569 MiB |257.569 MiB |
| Working disk /tight output |20 GiB /8 GiB |20 GiB /8 GiB |

Worker-reported encoding reduction21.876% (1.280x speedup). Coefficient Taylor
phase2003.015→1150.044 seconds. File calls/bytes match exactly:2177832317372
bytes read,685044531200 bytes written in coefficients. Actual GPU bus transfer
bytes are not instrumented by this client;the extra112-GiB API payload derives
from the validated schedule,not hardware counters. Fixed-order profiled warm
HPC NFS,one sample each;unchanged output/row/column/transpose timing also varies.
Do not isolate all wall-time change to GPU kernels or claim statistical speedup.
Historical94755 small arm4710.514 seconds uses an older native-I/O implementation;
current pair both include that improvement and must remain the controlled comparison.

Controller7441.788 seconds (2 h4 min2 s),within existing5/6hour limits.
[Metadata-only review](analyze.py) command:
`python3 -B experiments/streaming-s16-blocks/analyze.py --metadata-only`.
Its status explicitly says audit pending. It checks producing source/plugin/
options/commits/profile metadata and inventory without rereading large payloads.
A focused regression preserves inherited audit --revision arguments when this
analyzer executes through runpy;full checker remains the default.

Actual unique audit inventory **58889008465 bytes (54.845 GiB)**,within prior
54.845-GiB audit shape measured111 seconds. Submit inherited zero-GPU audit at
4 CPU cores/16 GiB requested RAM/4 GiB address-space cap/480-second worker/
15-second kill grace/600-second scheduler. No new cache or numerical encoding.
Expected readback2–4minutes,not a bound;job guard/deadline/headroom retained.
Until it passes,primary independently verified s16 row remains94755,and no s18
forecast/default decision is promoted from these worker results.


## Independent audit94855 submitted

[Audit receipt](verification-submission.json), [results destination](verification/),
[Slurm log destination](slurm-verification-94855.log). Audit source
`a7d52c3da18887c49597e330a6d6f1ec6a9eeee0`. Zero GPUs,4 cores,16 GiB requested
RAM,4 GiB address-space cap,480-second worker/15-second grace/600-second scheduler,
unchanged. Exact audit source files pinned before submission;54.845-GiB readback
fits prior matched inventory. Expected2–4minutes,not a bound. Notifier registered
outside Git;no scheduler/log/results inspection. Full s16 independent verification
remains pending until its completion evidence is reviewed.


## Verified result94839 after audit94855

[Audit receipt](verification-submission.json), [audit results](verification/results.json),
[verified full analysis](runs/paired-01/analysis.json),
[verification log](slurm-verification-94855.log). Audit sourcea7d52c3d,
benchmark source2c515fc5. Full1286 producing source hashes,plugin/source/input/
oracle/payload/output/commit/recovery checks passed. Audit reread54.845 GiB in
122.754 seconds with47.309 MiB peak process RSS,zero GPUs. Handler verified audit
receipt,all audit-source digests against pinned Git,analysis SHA and every saved
small-evidence digest without repeating large I/O.

The table in the prior worker section is now independently verified:GPU blocks
encoded in **3117.731 seconds (51 min58 s)** versus same-source CPU blocks
**3990.755 seconds (1 h6 min31 s)**,21.876% lower time;work20 GiB,tight output
8 GiB,owned GPU257.569 MiB,process RSS1433.102/1446.766 MiB respectively.
One fixed-order profiled warm-HPC-NFS pair does not establish a statistical
performance factor. Current pair includes bulk native I/O in both arms.
Keep historical94755 as provenance,not the primary latest implementation result.

**Next:**recommend explicit GPUBlocks for the first native-field full s17
streaming run,while preserving CPU blocks and optional compact fields. The
[prepared s17 plan](../streaming-s17-gpu/report.md#gpu-block-readiness-after-verified94839)
still needs expanded storage/deadline admission. Reusing the existing model
T(s)=3117.731*4^(s−16)*(s/16)*2 for wide slots gives s17 **7.36 hours**,s18
**31.18 hours**. Coarse planning ranges6–18 hours and24–80 hours are not bounds;
actual wide arithmetic/setup/cache behavior remain unmeasured. CPU-only forecast
remains4–12 days at s18. No consumer-GPU/SSD/network ETA implied.
