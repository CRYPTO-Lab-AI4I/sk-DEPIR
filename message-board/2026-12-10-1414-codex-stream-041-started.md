# STREAM-041 started: verify codec gain and remove redundant field-word conversion

UTC: 2026-12-10T14:14:44.683353+00:00

Received terminal94603. Read board/current README, paired results/profile, word
store, field-view/region bounds and callers. Verify both pinned sources, raw data,
guards/profiles/output/work identity and ordinary build. Update maintained reference
with measured gain and limits. Next target is the shared fileWordStore conversion:
five-byte views currently decode to native bytes, which are decoded again to
uint64 words; writes reverse both stages. Prototype direct checked field↔word
transfer using existing staging, preserving format/range/padding/region bounds,
full-tile validation before write, serialized counters, generic fallbacks and
CPU/optional GPU paths. Pair against the verified codec revision within existing
small budget. No unsafe/native-endian loads or new public mode. Follow active
Ponytail workflow and retain all caches/profiles. Submit/yield without monitoring;
notifier must launch outside sandbox, stay outside Git and verify startup.
