# Current-codec native RAM choice

STREAM-135,December21,2026. **97538 passed all24 paired CPU/GPU cases.**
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


## Verified result97538

[Receipt](submission.json),[raw results](runs/policy-01/results.json),
[verified analysis](runs/policy-01/analysis.json),[all24 cases](runs/policy-01/cases.json),
[CPU profile](runs/policy-01/profile.log),[Slurm log](slurm-97538.log).
1621 frozen source inputs,library and56 retained payloads passed independent checks.
All commands exited0 without guards. CPU/GPU coefficient hashes,independent
convolution,cache/flush/logical-I/O/device ledgers and modern policy identity passed.
Controller time307.309 seconds (5 min7 s);numerical command205.924 seconds.
HPC Xeon6710E,4 allocated CPU cores,one H200,16 GiB requested RAM;maximum sampled
numerical RSS453.26 MiB,maximum build RSS648.88 MiB,owned GPU14.138 MiB (context extra).
Retained numerical data620.8 MiB outside Git. Setup and references are outside the
coefficient clocks below;final flush/fsync is inside. Fixed order,one sample each;
small differences are observations,not statistical speedup guarantees.

| Field / backend | No cache | Serialized partial,3.2 MiB | Native partial,same3.2 MiB | Native partial,same coverage,5.12 MiB | Full serialized,20 MiB | Full native,32 MiB |
|---|---|---|---|---|---|---|
|s17 / CPU |12.820 seconds |11.529 seconds |11.664 seconds |11.738 seconds |6.168 seconds |5.702 seconds |
|s17 / GPU-assisted |9.804 seconds |7.880 seconds |9.178 seconds |7.983 seconds |1.686 seconds |1.266 seconds |
|s18 / CPU |12.876 seconds |11.606 seconds |11.676 seconds |11.768 seconds |6.189 seconds |5.741 seconds |
|s18 / GPU-assisted |9.254 seconds |7.971 seconds |9.206 seconds |8.075 seconds |1.716 seconds |1.299 seconds |

**Decision:** retain serialized RAM for partial coverage. At equal RAM,native was
0.6–1.2% slower CPU and15.5–16.5% slower GPU. Even with60% extra RAM for equal
partial coverage,native was1.4–1.8% slower CPU and1.3% slower GPU. This provides
no reason to promote partial native RAM;the small differences alone are not a
reason to launch repeats.

At full coverage,native was7.2–7.6% faster CPU and24.3–24.9% faster GPU,using60%
more cache RAM. Retain the explicit native full-coverage path when admitted and
priced;do not invent its full-size latency or silently choose it at smaller RAM.
At actual s17,full serialized/native cache payloads are80/128 GiB;at s18 they are
320/512 GiB,plus live buffers,source/runtime/OS headroom.128 GiB total therefore
cannot hold a128-GiB native cache safely. Work/output disk extents remain unchanged.

Do not transplant these warm-NFS,small-domain ratios into the local SSD generator.
Its modest-RAM partial serialized policy remains appropriate;unknown native prices
stay unknown. Full-coverage gains do not change the main full-encoding tables.
The next useful compute question is native CPU worker scaling beyond four. It
should use both complete bounded coefficient phases and actual-width vector
callbacks,not another full database or an exhaustive RAM benchmark grid.
