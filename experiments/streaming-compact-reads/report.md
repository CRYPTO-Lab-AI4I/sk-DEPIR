# Compact fields and coalesced Taylor reads

STREAM-064/065, December13,2026. **Job94940 passed and independently verified.** [Runner](run.py), [Slurm wrapper](run.sbatch),
[offline regressions](test_controller.py), [analyzer](analyze.py),
[shared fixture](../../encoding/liftrs-shared/streaming_taylor_source_profile_test.go),
[shared transform measurement](../../encoding/liftrs-shared/streaming_fft_cuda_test.go),
[shared guarded harness](../streaming-taylor-sources/run.py),
[exact-shape verifier](../streaming-coefficient-profile/run.py).
Receipt pins revision, command and resource admission after submission.

## Question and method

Native full s17 worker94900 encoded in6 h3 min35 s, with128 GiB peak work/output.
Five-byte workfiles project80 GiB at s17 and384 versus512 GiB at s18; these are
working-disk savings, not equivalent RAM/VRAM savings. Earlier coalescing94776
reduced reads but had mixed latency, and used CPU blocks inside its hybrid path.
Measure the options together with explicit GPU blocks as in94900 before choosing
any full compact run. Neither a full compact encoding nor all-size speedup is
established by bounded transforms.

One source/binary/plugin, field degree18 (36-bit extension arithmetic), dimension22
(4194304 values), deterministic unchanged fixture/native oracle. For each of
packed then coalesced reads, run native then five-byte fields. Each configuration
runs CPU forward/inverse then explicit GPU-block hybrid forward/inverse: four
configurations,16 complete transforms. Tile/batch1048576 native words, edge512,
fused levels5, in-place workfiles. Field representation and hashes are identical;
private file width and read strategy vary independently. Use complete transform
seconds (not isolated kernel time), per-phase/callback times, read/write calls and
bytes, principal buffer accounting, owned GPU bytes/transfers and suite RSS.
No database preprocessing or full-database encoding. Profiles retained by default.

The fixture's old source-read entry point retains its exact original three shapes
and CPU-block hybrid behavior. A new named entry point selects the existing shared
helper's wide cases with GPU blocks. No new arithmetic, production option or default.
The shared analyzer now divides its case list into equal read-mode halves instead
of assuming three shapes; historical six-row analyses retain the same behavior.

| Configuration | Principal file-executor host buffers | Stored field bytes/value |
|---|---:|---:|
| Native / packed reads |32 MiB |8 |
| Five-byte / packed reads |40 MiB |5 |
| Native / coalesced reads |40 MiB |8 |
| Five-byte / coalesced reads |48 MiB |5 |

These buffers exclude independent resident oracle/input, heap/native metadata and
CUDA context. Compact adds one8-MiB conversion tile; coalescing one8-MiB staging
tile and scatter copies. Compact changes stored read/write bytes, not native GPU
payload or arithmetic. Coalescing changes reads, not writes, arithmetic or GPU
payload. No recomputation. Public preprocessing/output formats remain unchanged.
Suite peak RSS is not a per-configuration memory minimum. Disk/VRAM/RAM and runtime
must be reported separately. Unknown conversion overhead is not a free saving.

## Resources, guards and preflight

Unchanged admitted bounded envelope: one HPC H200/one node/four CPU cores,
16 GiB requested RAM,12 GiB process-group RSS guard,8 GiB Go soft cap,
512 MiB owned GPU cap (context/driver extra),2 GiB new retained cache,4 GiB scratch,
600-second numerical test plus15-second profile-flush grace,1200-second controller,
1800-second scheduler, no requeue. Go1.27.3/GCC14.2/CUDA12.9.1,sm90,warm HPC shared NFS.
The earlier24-transform source suite took154 seconds; GPU-block suite167 seconds
including additional memcheck. This16-transform suite reuses unchanged validated
kernels and needs no repeated sanitizer run. Conservative retained payload upper
estimate1024 MiB plus256 MiB binaries/metadata fits2 GiB. Maximum planned file
buffers48 MiB fit existing64-MiB fixture admission.

Shared source-snapshot validation, fresh output/cache namespaces, tools/input paths,
selector overlap checks and filesystem observation precede numerical work. Each
finished case persists immediately; timestamped phase/native progress and resource
observations flush about30–60 seconds during long work. All oracle/inverse checks
and profiles retained, partial results survive later failure. The harness stops
on RSS/storage/time/headroom guards. No monitoring after submission.

Commands:

```sh
python3 -B -m unittest discover -s experiments/streaming-compact-reads -p test_controller.py
python3 -B -m unittest discover -s experiments/streaming-taylor-sources -p test_controller.py
python3 -B experiments/streaming-compact-reads/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-compact-reads/slurm-%j.log experiments/streaming-compact-reads/run.sbatch four-way-01 --revision <commit>
python3 -B experiments/streaming-compact-reads/analyze.py
```

Results: `runs/four-way-01/`; profiles/raw data retained under that directory and
`.cache/liftrs/streaming-compact-reads/four-way-01/`, outside Git for large payloads.
Source/plugin/full payload digests, exact four shapes, independent oracle and
inverse hashes, GPU-block transfers, per-mode staging and stored byte reductions
are checked. Offline negative regressions reject missing cases, corrupt hashes,
wrong transfers, missing staging and inconsistent I/O; zero coalescing savings
remain a valid outcome. Two new controller regressions and two existing source
controller regressions pass; numerical/native compilation is handed off inside
the allocation rather than performed on the login node.

## Decision and limits

Compare native versus compact at each read mode and packed versus coalesced at
each storage width, separately for CPU and GPU-assisted forward/inverse. These
fixed-order single-direction samples are screening, not statistical/full-size
s18/laptop/SSD/consumer-GPU/network latency. Kernel instrumentation and CPU
profiling are included. A reduction in file bytes alone does not establish a
runtime improvement. Keep slow/mixed options explicit; a full compact s17
end-to-end comparison remains a later separately reviewed step. This job does
not authorize full s18 or additional full-size encoding modes.


## Submitted94940

[Receipt](submission.json), pinned926c2f72,1293 source inputs preflighted.
Results `runs/four-way-01/`, log `slurm-94940.log`, retained cache as above.
Offline regressions,budget check,shell syntax,source/path/fixture/fresh namespace/
free-space checks and scheduler test-only passed. Numerical compilation and
correctness run inside the admitted allocation. No result or monitoring.


## Verified result94940

[Receipt](submission.json), [raw results](runs/four-way-01/results.json),
[verified analysis](runs/four-way-01/analysis.json), [samples](runs/four-way-01/cases.json),
[profile](runs/four-way-01/cpu.pprof), [profile summary](runs/four-way-01/profile.log),
[progress](runs/four-way-01/progress.jsonl), [Slurm log](slurm-94940.log).
Source926c2f723245ba132df52073ff188c290841c50a,1293 source hashes,plugin seal,
32 payload hashes (720 MiB), all16 scalar-oracle/inverse checks, exact buffers,
GPU-block callbacks/transfers, stored-byte reductions and ordinary tests passed.
All seven commands exited zero;no resource guard fired. Analyzer independently
reread source/plugin/payload evidence in less than3 seconds;no extra audit job.
Controller138.170 seconds;sampled numerical process-group RSS407.758 MiB.
Owned GPU allocations19.069 MiB in all four hybrid configurations,context extra.

Each time is the mean of one complete forward and one complete inverse transform,
profiled warm HPC NFS,4 CPU workers/one H200,dimension22/s18 arithmetic:

| Private fields / Taylor reads | CPU transform time | GPU-assisted transform time | Principal host buffers | Read per transform | Write per transform |
|---|---:|---:|---:|---:|---:|
| Native / packed |3.668646 seconds |1.241642 seconds |32 MiB |1359.953 MiB |303.953 MiB |
| Five-byte / packed |4.080205 seconds |1.348135 seconds |40 MiB |849.971 MiB |189.971 MiB |
| Native / coalesced |3.560431 seconds |1.059212 seconds |40 MiB |615.609 MiB |303.953 MiB |
| Five-byte / coalesced |3.559894 seconds |1.102778 seconds |48 MiB |384.756 MiB |189.971 MiB |

Coalescing reduces mean complete time2.95% CPU/14.69% hybrid with native fields,
and12.75% CPU/18.20% hybrid with five-byte fields. Both hybrid directions improve
when coalescing is selected at either width. Reads fall54.73%;writes/transfers/
GPU allocations stay equal. Additional coalescing staging8 MiB;CPU scatter/copies
included in latency. These apply to the current GPU-block hybrid,unlike earlier94776.

Compact fields with packed reads take11.22% more CPU time and8.58% more hybrid time.
With coalesced reads,compact CPU is effectively equal (0.015% lower),hybrid4.11%
slower on the directional mean. That hybrid mean combines a slower compact
forward1.1951 versus1.0694 seconds and a faster inverse1.0104 versus1.0490;
there is no uniform per-direction penalty. Native code/transfers remain unchanged.
Field-file traffic/payload shrinks37.5%;joint full work/output peak still only
projects128→80 GiB at s17 and512→384 GiB at s18,not measured here. Compact adds8 MiB
conversion buffer. Do not equate private field reduction to full-cache/RAM saving.

### Decision and next gate

Native+coalesced is the fastest hybrid screening candidate;compact+coalesced is
the disk-saving candidate with a modest measured mean penalty relative to it.
Retain both as explicit options and preserve native/packed baseline;do not promote
a default or lower full-s18 ETA based on this fixed-order single pair. Full-size
phase weights/cache/storage geometry differ;the current~26-hour native GPU model
and CPU4–12-day estimate remain unchanged.

Next useful end-to-end gate is a full s17 compact+coalesced GPU-block run against
the retained seed71 reference,projected80 GiB work rather than128 GiB. Its complete
runtime remains unknown;do not apply4.11% or the bounded speedup to full encoding.
It requires separate explicit full-mode resource admission before submission.
No full encoding launched here. Independent audit94938 is a separate job and was
not inspected under this notice. No repeated broad tests or speculative tuning
suite is justified solely by these results.
