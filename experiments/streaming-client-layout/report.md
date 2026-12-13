# Complete client validation of optional native vector layout

STREAM-071, December13,2026. **Experimental explicit option;not a default promotion.**
[Runner](run.py), [Slurm wrapper](run.sbatch), [controller regression](test_controller.py),
[analyzer](analyze.py), [shared client harness](../streaming-client-cli/run.py),
[public option](../../encoding/liftrs-shared/streaming_api.go),
[shared native adapter](../../encoding/liftrs-shared/streaming_backend_cpp.go),
[CLI flags](../../cmd/pir-encode/main.go),
[public planner regression](../../encoding/liftrs-shared/streaming_api_test.go),
[CLI regression](../../cmd/pir-encode/main_test.go).
Source/commands/results pinned in receipt on submission. Complete-client result pending.

## Why this gate

Native transpose94948 passed odd/tail/alias/error and complete CPU/GPU bounded
wide-transform checks,with8.79% lower compact wide hybrid mean but tiny/inconclusive
CPU differences. Padding94950 was mixed and read-ahead94952 showed no wide complete
benefit;leave those private/default-false. Validate the strongest surviving route
through the actual client API/CLI,independent output and ordinary recovery before
considering any larger integration run. No multiplication of component factors.

`StreamingClientOptions.VectorLayout` and CLI `-vector-layout scalar|native`
select the same layout on prefix/full paths,independent of CPU/CUDA arithmetic.
Empty/scalar keeps original Go packing;native uses checked C++ transpose on the
same disjoint tiles with configured workers. Both backends share one adapter;
CUDA retains its normal arithmetic/transfer selection. The row/product shortcut
also routes through the same layout helper,avoiding an implementation fork.
The bounded test fixture now reuses the production adapter instead of duplicating
its32/64-bit dispatch. No extra principal array,file traffic or GPU transfer.
Native worker stacks/creation costs remain inside measured process/runtime costs.

The new optional field is omitted when empty,so old JSON recipe/source-binding
identities remain compatible. Invalid selections fail before execution. Explicit
selection is saved in source/options binding;ordinary CGO-disabled planning and
completed-output recovery do not invoke C++/CUDA. Native layout is not automatically
selected for any s/backend,and full94945/94946 keep their submitted scalar layout.

## Complete matched cases

Use existing genuine s10/m2/t5 code (N1048576,K146641),seed71,non-byte-aligned
10-bit canonical output,retained public support/code and independent Go reference
from the shared fixture. No new discovery/preprocessing. One source/build/plugin,
four cases:scalar CPU,scalar GPU,native CPU,native GPU. Explicit disk reuse,byte
fields/records,coalesced reads,small batches,1-MiB tiles,edge512,fused8;GPU blocks
only on CUDA. Per-schedule backend filtering is explicit,not a silent fallback;
shared harness builds CUDA only if a scheduled case needs it. Old schedules with
no backend filter retain their original Cartesian product behavior.

Each case performs header-only ordinary dry plan,fresh profiled encoding,complete
canonical oracle/hash check,commit/source binding checks and ordinary-build completed
output recovery. Save each phase/profile before later phases. The CPU cases do not
initialize GPU buffers or require CUDA execution;the paired job reserves one GPU
for its GPU cases. Both fresh CPU and CUDA implementations share the codeword
representation and client orchestration. Initial reference fixture is an independent
small arithmetic/layout reference,not a large resident self-comparison.

This validates full small-client integration,not full wide-domain performance.
64-bit transpose correctness/bounded s18 arithmetic remain evidenced by94948;
full s17 native-layout encoding and full s18 encoding remain unrun. Candidate
default remains compact/coalesced with scalar layout until stronger complete
performance evidence warrants another explicit choice. Permutation/masking and
remote download/upload remain deferred.

## Resources,commands and checks

Existing admitted bounded envelope unchanged:one H200/one node/4 CPU cores,
16 GiB requested RAM,12 GiB process RSS guard,8 GiB Go soft cap,512 MiB owned GPU
cap (context extra),2 GiB new retained cache,4 GiB scratch,600s worker/1200s controller/
1800s scheduler,no requeue. Go1.27.3/GCC14.2/CUDA12.9.1,sm90,warm HPC shared NFS.
Earlier two-case s10 complete client94838 took88s. Four cases add small encodings,
source-bound readback and recovery,with ample20/30min headroom. New retained data
are well below256 MiB (public small code/support,oracle,input,work/output/binaries,
profiles);2 GiB guard remains conservative. No full-size admission requested.

Ordinary public layout/recovery/backend-admission and CLI configuration tests
passed0.006/0.005s,including empty JSON omission,options propagation,identical
principal host/device/disk plans,invalid layout and CLI override. The initial
planner test incorrectly reused an s16–18-only cardinality helper at s4;it now
uses the existing valid small canonical fixture (preflight-only,no failed job).
Controller test verifies exact four-case pairing,CPU GPUBlocks=false,compact/
coalesced options and unchanged budget. Existing full-candidate controller check
also passes. Native compile/full output/recovery run allocation-side.

```sh
python3 -B -m unittest discover -s experiments/streaming-client-layout -p test_controller.py
python3 -B experiments/streaming-client-layout/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-client-layout/slurm-%j.log experiments/streaming-client-layout/run.sbatch client-01 --revision <commit>
python3 -B experiments/streaming-client-layout/analyze.py
```

Results `runs/client-01/`;cache `.cache/liftrs/streaming-client-layout/client-01/`.
Fresh source snapshot/tools/paths/namespaces/free-space and retained source seals
are checked before encoding. Logs flush timestamped phase/work counters/resources
about30–60s in long work;profiling included. No monitoring while allocations run.
Full code/input/output/commit/recovery and plugin/source/payload checks required.
No speedup/default/full-size ETA claim before measured complete results. Even a
small-client speedup cannot establish full s17/s18 speedup or consumer-GPU/SSD cost.


## Submitted94954

[Receipt](submission.json),source6dba735f,1320 source inputs preflighted.
Results `runs/client-01/`,log `slurm-94954.log`,retained cache as above.
Public option/CLI/controller/budget/shell/source/path/fresh namespace/free-space/
retained small source and exact scheduler test-only passed. Native/CUDA complete
client/oracle/recovery checks run inside allocation. No monitoring or result claim;
full94945/94946 were not inspected and keep their pinned scalar layout.
