#!/usr/bin/env python3
"""Calibrate RAM retention on larger s16/s18 CPU and GPU transforms."""
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
RESIDENT = runpy.run_path(str(ROOT / 'experiments/streaming-resident-memory/run.py'))
COMMON, BASE = RESIDENT['COMMON'], RESIDENT['BASE']
NUMERICAL = 'TestStreamingResidentWidthProfile'
QUICK = RESIDENT['QUICK'].replace('PublicResident|', 'MemoryPlans.*|MemoryRetentionPlans|PublicResident|')
ORDINARY = RESIDENT['ORDINARY'].replace('PublicResident|', 'MemoryPlans.*|MemoryRetentionPlans|PublicResident|')


def verify(rows):
    assert len(rows) == 8
    for s, group in ((16, rows[:4]), (18, rows[4:])):
        RESIDENT['verify_curve'](group, s=s, dimension=24)
    return rows


COMMON['workload'].__globals__.update(
    verify=verify, QUICK=QUICK, ORDINARY=ORDINARY, NUMERICAL=NUMERICAL,
    LABEL='resident-width', BEFORE_NUMERICAL=None,
)
BASE['main'].__globals__['HERE'] = HERE


def workload(run, source, cache, out, record, env, go):
    COMMON['workload'](run, source, cache, out, record, env, go)
    assert len(record['payloads']) == 16
    assert sum(p['bytes'] for p in record['payloads'].values()) == 1056 << 20
    record['scope'] = (
        's16/s18-field dimension24 CPU/GPU retention curves: zero/quarter/half/all '
        'of64/80MiB stored extents. Fixed four workers,1M-value tiles/vectors,f5,'
        'edge512,coalesced,in-place,byte fields. Includes preload/flush,independent '
        'oracle/inverse and shared final cache per width. Not full encoding,'
        'automatic runtime selection,hard RSS admission or consumer storage.'
    )


if __name__ == '__main__':
    RESIDENT['CHECK'](QUICK, ORDINARY, NUMERICAL)
    BASE['main'](workload)
