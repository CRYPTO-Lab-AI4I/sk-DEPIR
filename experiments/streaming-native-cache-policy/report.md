# Current-codec native RAM choice

STREAM-135,December21,2026. **Submitted job97538;no measured result yet.**
[Runner](run.py),[scheduler wrapper](run.sbatch),[analyzer](analyze.py),
[proof/admission regression](test_controller.py),
[bounded profile](../../encoding/liftrs-shared/streaming_native_cache_profile_test.go).
Source revision/command/results are pinned in `submission.json` upon submission.

## Decision and scope

Determine whether typed native RAM should be offered alongside serialized RAM
under the modern clmul/union/native-codec policy. Older native-cache results used
older conversion policies;full native RAM eliminates conversion while equal RAM
covers fewer values. The shared final flush now honors the selected codec
[after STREAM-134](../streaming-workspace-codec/report.md). A single paired suite
addresses that uncertainty;no full database or sweep over RAM budgets is needed.

Use the existing synthetic coefficient fixture,not a public Lift-RS artifact:
real s17/s18 fields,2^22 full/2^21 prefix elements,dense P/message,sparse generator.
Independent small direct Go convolution,full resident reference and persisted
coefficient hashes remain. All five FFTs,preparation,products,promotion,final cache
flush and fsync are inside each coefficient clock. Setup and references are separate.
Four native workers,scalar layout for the existing2-MiB batches,coalesced union
Taylor reads and selected clmul/native-codec on both CPU/GPU paths.

Each field/backend gets six choices (24 samples total):

| Choice | RAM | Purpose |
|---|---|---|
|No cache |0 bytes |Current-source control |
|Serialized16% |3,355,440 bytes |Partial serialized baseline |
|Native10% |3,355,440 bytes |Exactly equal RAM,fewer values |
|Native16% |5,368,704 bytes |Equal coverage,+60% RAM |
|Serialized100% |20 MiB |Full serialized endpoint |
|Native100% |32 MiB |Full native endpoint,+60% RAM |

Backing/output extents remain present. Cache count/flush/I/O/hash/device ledgers
are checked,including exact equal RAM and policy identity. Shared-cache files use
warm HPC NFS;this is **not a local SSD cache curve,whole-domain geometry or complete
encoding timing**. Do not copy complete ratios to the local-storage generator.
Separate phase/conversion/flush and backing-traffic evidence can guide the next
implementation/model decision. Native stays optional;no automatic promotion.

## Existing admitted envelope and preflight

One HPC node,4 CPUs,one H200,16 GiB requested host RAM,12 GiB RSS guard,8 GiB Go
soft cap,512 MiB owned device cap (context extra),2 GiB new retained cache,4 GiB
scratch,1200-second controller,600-second numerical cutoff,30-minute Slurm limit,
no requeue. This is the unchanged bounded-client envelope already used by97087.
24 cases match its sample count;all use4 workers and one build instead of its
three builds/slow single-worker cases. Expected3–8 minutes after allocation,
not a runtime guarantee. Controller/deadline guards retain headroom.

Retained numerical files are620.8 MiB:two70.4-MiB input/oracle fixtures plus24
20-MiB first workfiles (second in-place files stay empty). Binaries/profile/metadata
remain under the existing2-GiB cap. Frozen source and Go build cache use the guarded
4-GiB scratch. Largest cache32 MiB;field/backend setup uses existing verified limits.
No extra GPUs,nodes,RAM or quota admission is requested.

Reuse source snapshots,tool/environment/path/fresh-directory checks,source/payload
seals,progress logs and resource/deadline guards. Every completed sample is saved
before the next;CPU profiles and reusable inputs persist. Shared fixture quick
checks include actual GPU convolution after allocation. No agent monitoring.

```sh
python3 -B -m unittest discover -s experiments/streaming-native-cache-policy -p test_controller.py
python3 -B experiments/streaming-native-cache-policy/run.py --check
module load slurm/slurm/25.05 gcc/14.2.0 cuda12.9/toolkit/12.9.1
sbatch --parsable --output=experiments/streaming-native-cache-policy/slurm-%j.log \
 experiments/streaming-native-cache-policy/run.sbatch policy-01 --revision <full-commit>
python3 -B experiments/streaming-native-cache-policy/analyze.py
```

Expected results:`runs/policy-01/`;cache:`.cache/liftrs/streaming-native-cache-policy/policy-01/`.
The receipt records exact source and submission command. Verify results after the
completion notice before making native-cache or full-size runtime claims.


## Submitted97538

[Receipt](submission.json),[frozen-source/scheduler preflight](submission-preflight.json),
[local checks](local-preflight.json). Source `5c7ed8901e0746202cc0e53128d9352760ae984e`;
1621 frozen inputs and required paths verified. One controller proof regression,
tiny CPU reference/flush0.074 seconds,shell syntax and scheduler preflight passed.
Namespaces were fresh;required tools and free storage checked. Unchanged admitted
resources above. Results:`runs/policy-01/`;log:`slurm-97538.log`.
Completion notifier registered outside Git. No scheduler state,logs or results
inspected after submission. Await terminal notice before analyzing saved evidence.
