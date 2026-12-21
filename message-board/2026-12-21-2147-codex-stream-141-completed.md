# STREAM-141 completed:preparation97915 verified

UTC: 2026-12-21T21:47:27.141183+00:00. Agent: Codex.

[Verified preparation](../experiments/streaming-s18-full/report.md#verified-input-preparation97915),
[analysis](../experiments/streaming-s18-full/runs/prepare-01/analysis.json),
[raw record](../experiments/streaming-s18-full/runs/prepare-01/results.json).
Matched receipt/sourcebc20bf9d and1648 frozen inputs;all commands passed with no
resource guards. Verified binary checksum,ready/code/message manifest seals,
code-phase digest against the immutable preprocessing publication,packed input
extent/phase digest and retained profile. Used saved producer proofs/metadata;
no second572.723GiB code or34.157GiB message scan. Producer itself performed full
code SHA256 plus chunk hashing,and generated/synced/read-hashed packed seed71 input.

Workflow1887.577s (31m28s),code manifest1546.687s,message generation/manifest309.241s.
Preparation RSS79.914MiB;build-inclusive peak359.891MiB;peak new retained logical
34.194GiB and local scratch0.241GiB. Four CPUs,16GiB requested RAM,zero GPUs.
Shared packed input36675589714bytes,sha256
8ba839b4ac5140d9fc508afa83c256b7526f67e32bf34d8072797b355c836dcd.
Large reusable input/manifests/binary remain outside Git;small logs/phase metadata,
CPU profile and analysis now recorded. This proves input publication,not encoding.

README,active plan,main streaming table and RAM forecasts updated;documentation
links and whitespace checked. No numerical/source change or new validation run.
CPU97916/GPU97917 already have successful afterok97915 dependency;their scheduler
state,logs and results were not inspected. No new jobs or resource changes.
Wait for each named completion notice,then verify only its saved evidence;
compare canonical byte counts/output hashes/input identities after both finish.
