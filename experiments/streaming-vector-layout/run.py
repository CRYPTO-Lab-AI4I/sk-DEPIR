#!/usr/bin/env python3
"""Existing scalar/native host layout at actual s17/s18 vector lengths."""
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
PHASE = runpy.run_path(str(ROOT / 'experiments/streaming-vector-phase/run.py'))
COMMON, BASE = PHASE['COMMON'], PHASE['BASE']
NUMERICAL = 'TestStreamingVectorLayoutPhaseProfile'


def verify(rows):
    assert len(rows) == 32
    groups = []
    for layout in ('scalar', 'native'):
        group = [r for r in rows if r['vector_layout'] == layout]
        assert all(r['cpu_arithmetic'] == 'clmul' for r in group)
        groups.append(PHASE['verify_group'](group, 'native', layout))
    PHASE['verify_pair'](*groups)
    return rows


def summarize(rows, labels=None):
    verify(rows)
    return PHASE['aggregate'](rows, 'vector_layout', ('scalar', 'native'))


COMMON['workload'].__globals__.update(verify=verify, NUMERICAL=NUMERICAL, LABEL='vector-layout')
BASE['main'].__globals__['HERE'] = HERE


def workload(run, source, cache, out, record, env, go):
    PHASE['workload'](run, source, cache, out, record, env, go)
    record['scope'] = ('Actual-width scalar/native host-layout comparison on the same clmul/native-codec '
        'policy. Existing production layout callback and byte file/vector wrapper,one ordinary build,'
        's17/s18,8/64MiB,first/end origins,rows/columns,CPU/GPU and forward/inverse. '
        'Native layout/codec call proofs,Go Horner/persisted readback and full hashes/traffic/staging/'
        'GPU ownership controls. No new kernel,principal buffer,full-size run or default promotion.')


if __name__ == '__main__':
    COMMON['CHECK'](PHASE['QUICK'], PHASE['ORDINARY'], NUMERICAL)
    BASE['main'](workload)
