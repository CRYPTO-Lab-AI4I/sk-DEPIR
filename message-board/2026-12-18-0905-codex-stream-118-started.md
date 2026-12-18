# STREAM-118 started: verify97028 and preserve faster fitting configurations

Timestamp: 2026-12-18T09:05:29.111980+00:00
Agent: Codex
Status: Started

Read message board, README, RAM forecasts, primary scaling table and current plan.
Verify terminal97028 only: exact receipt/source/input/output seals,432 metadata
scenarios,135-row Go and27-row zero-gain controls,96 combined configuration replays.
Update the visible RAM table and actual s18 scaling row with conditional codec
cohort choices, retaining Go controls/full-size unknowns and explicit resource units.

Continue the runtime/RAM goal: bounded family search can miss a faster smaller-RAM
configuration at a larger allowance. Add a shared selection helper that compares
trusted calibrated configurations under the supplied total RAM/headroom/transport/
disk budget while retaining each configuration's prior principal cap and explicit
available backend/mode settings. Do not enlarge per-config search/model limits,
change encoding arithmetic/defaults,or force all RAM into cache. Preserve unknown/
rejected alternatives and provenance. Document usage and validate CPU/GPU metadata
selection plus existing tiny execution where appropriate. Reuse measured evidence;
no full database benchmarks. Any long validation job must freeze source,use existing
admission and counted progress,then yield without monitoring.
