# STREAM-115 started — residual byte-field conversion under union/clmul

2026-12-17 22:59:50 UTC; Codex.

Continue the recorded residual-host-work step after verified96922/forecast08.
Retained full CPU/GPU profiles identify byte-field reads/host conversion as a
remaining cost. Existing native codec kernels,error tests and directional full
transform comparisons are already verified94975/94979. Do not repeat their
kernel sweep or launch full database benchmarks.

Use the existing synthetic five-transform coupled operator with current explicit
union snapshots/clmul policy and zero/representative pipeline caches. Compare
Go conversion with existing native both-direction conversion on CPU/GPU. Fixture-
only selection/call counters prove the codec is exercised;no new public option
or default before complete component benefit. Reuse shared codecs/operator/
reference/launch guards,retain profiles and input caches. No extra principal
buffers,device memory,private I/O/disk layout or experiment budget;extra native
validation/cgo calls may improve or worsen runtime and must be measured.

Document experiment/resources,preflight tiny wide unfused byte-I/O/cache cases,
submit within existing one-H200/four-core/16-GiB request/12-GiB RSS/512-MiB owned
GPU/2-GiB retained/4-GiB scratch/450s-per-mode/1200s controller/1800s Slurm budget,
then yield without polling. Updated primary RAM forecasts remain unchanged until
applicable evidence;no automatic integration/promotion is implied.
