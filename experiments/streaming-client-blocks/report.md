# Explicit GPU fused blocks in the streaming client

STREAM-058. Integration implemented; complete client validation job94838 submitted. CPU blocks
remain default. [Runner](run.py), [Slurm wrapper](run.sbatch), [regression](test_controller.py),
[analyzer](analyze.py), [public options/admission](../../encoding/liftrs-shared/streaming_api.go),
[shared CUDA adapter](../../encoding/liftrs-shared/streaming_backend_cuda.go),
[plan/recipe tests](../../encoding/liftrs-shared/streaming_api_test.go),
[reused complete CLI controller](../streaming-client-cli/run.py),
[verified GPU blocks94797](../streaming-gpu-blocks/report.md#verified-result94797).
Producing source is pinned by the submission receipt when submitted.

## Implementation and measured reason

94797 passed native block parity,global36 metadata and small zero-error memcheck.
Bounded complete hybrid transforms improved43.4% at s16,15.8% at s18/native,
13.1% at s18/five-byte,including one added upload/download per block call.
No device tile,file traffic or storage change. Component timings do not establish
full client gain. Integrate and validate before a larger performance run.

`StreamingClientOptions.GPUBlocks: true` explicitly switches both prefix and full
CUDA owners' fused Taylor block callback to the shared adapter. CPU false/default
and prior CUDA hybrid keep CPU fused blocks. True with CPU backend is rejected.
No changes to code parameters,arithmetic,canonical tight output,mask/permutation
scope,CUDA optional build boundaries or resource principal plan. The same helper
is used by the measured fixture and client,to avoid a second implementation.
Default false uses JSON omitempty so existing recipe/source-binding identities
remain unchanged. Explicit selection is recorded in plan/options and thus the
existing managed output binding/recovery;different options never silently reuse
an output. No automatic mode choice or hidden fallback. Old plugins still support
old defaults;explicit new mode without its optional symbol returns an error.

Memory/time/transfer trade-off:unchanged planned RAM/owned VRAM/workspace;extra one
upload/download of each complete block buffer instead of CPU arithmetic. Full
s18 transform would transfer an extra512 GiB each way,not a measured bus/time
estimate. CPU metadata/scratch remains conservatively budgeted. No planned-memory
saving is claimed. Faster default promotion waits for complete measured evidence;
consumer GPUs and remote storage remain unvalidated.

## Exact integration gate

Reuse genuine verified s10/t5 preprocessing from
`.cache/liftrs/distributed-discovery-restart/recovery-01/cold/`:
N1048576,K146641;code SHA
`3ab552f2ea40fe7b8ee39e2aabde2852f8fc536e9945fb7237fee188f357877e`,
support SHA`21571d985385cf06cab68d9089c74879048b3f9a00592a5880798a5899cd4693`.
[Original full s10 evidence](../streaming-client-s10/report.md). No preprocessing
rerun. The existing bounded Go reference creates seed-matched packed input and
independent coefficient/canonical10-bit oracle;its profile is retained.

One current CLI/plugin,CUDA backend,CPU-block then explicit GPU-block recipe.
Both retain full1-MiB tiles,edge512,fused8 levels;standard work,packed reads and
bucket output. Ordinary binary performs header-only dry runs and completed-output
recovery for both recipes;no CUDA library is needed for either operation. Fresh
encoding uses the tagged binary. Source/options/output/commit checks and full
byte hashes must match the independent oracle;explicit selected block mode is
checked in dry/fresh/recovery plan as part of the shared evidence verifier.
No speedup threshold for correctness success. This gate establishes composition,
not full s16–18 latency or a statistical small-case speedup.

Focused ordinary fixture checks run PublicGPUBlocks (JSON false omitted/true round
trip,unchanged principal plan,CPU rejection),PublicRecovery and backend admission.
No new kernel or numerical shape relative to94797;do not repeat memcheck here.
CPU output oracle and CUDA/default baselines remain distinct. All numerical
coefficients,codeword/output publication and ordinary recovery now traverse the
public client/CLI;the previous isolated transform was insufficient for this gate.

## Resources and reproduction

Existing admitted small envelope unchanged:HPC1 H200,4 cores,16 GiB requested RAM
/12 GiB process RSS guard/8 GiB Go soft cap,512 MiB owned GPU cap(context extra),
2 GiB new retained cache/4 GiB scratch,600-second worker/1200-second controller/
1800-second scheduler. Go1.27.3/GCC14.2/CUDA12.9.1,sm90,shared HPC NFS. Default
CLI300-second step limits remain inside controller;previous complete s10 run
passed within this budget. Input183302 bytes,each tight output1310720 bytes,
standard work16 MiB per recipe;even retaining two sessions and bounded reference
plus256 MiB builds fits2 GiB. Keep all profiles,code source provenance and caches.

Use validated library/tool/path/source/preflight/resource/progress guards. Added
per-schedule gpu_blocks is emitted only when true,and evidence verifier expects
false for all historical schedules. Same source build/fixture,one shared plugin,
separate fresh namespaces;no case changes already completed results.

```sh
python3 -B -m unittest discover -s experiments/streaming-client-blocks -p test_controller.py
python3 -B experiments/streaming-client-blocks/run.py --check
bash -n experiments/streaming-client-blocks/run.sbatch
module load slurm/slurm/25.05
sbatch --parsable --output=experiments/streaming-client-blocks/slurm-%j.log \
 experiments/streaming-client-blocks/run.sbatch client-01 --revision <commit>
# After completion notice only:
python3 -B experiments/streaming-client-blocks/analyze.py
```

[Local checks](checks.txt):ordinary public plan/JSON/recovery/backend tests passed,
no fresh CLI run before submission. Python preset/budget and existing GPU/full-s16
controller regressions pass;tagged build and complete fresh GPU/ordinary recovery
run in allocation. Future receipt`submission.json`,results`runs/client-01/results.json`,
per-case recipes/output/recovery/profile under`runs/client-01/`,Slurm log
`slurm-<job>.log`;not success claims before execution. Retained payloads outside
Git`.cache/liftrs/streaming-client-blocks/client-01/data/`;regenerate with pinned
command. No existing caches/profiles deleted;notifier remains ignored outside Git.
After completion,verify then consider full s16 integration inside its existing
admission;full s17 choice remains pending separately.


## Submission94838

[Receipt](submission.json), [results destination](runs/client-01/),
[Slurm log destination](slurm-94838.log). Source
`f56b69a83e80e054c1d99356eea6b1ffcadf4b4b`;1279 build inputs checked.
Both explicit recipes,fresh paths,tools,actual retained s10-code.bin/support
paths and free storage passed preflight. An initial submit-side preflight checked
the wrong online.bin name and stopped before submission;using the shared runner's
actual s10-code.bin naming corrected it without changing the workload. No failed
allocation resulted. Existing bounded resources unchanged. Host notifier
registered outside Git;no scheduler/log/results inspection.
