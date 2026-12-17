#!/usr/bin/env python3
"""Per-client arithmetic/cache interaction through the existing coupled operator."""
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
RUNTIME = runpy.run_path(str(ROOT / 'experiments/streaming-runtime-arithmetic/run.py'))
PAIRED = RUNTIME['paired']
COMMON = RUNTIME['OLD']['COMMON']
BASE = RUNTIME['BASE']
REFERENCE = RUNTIME['OLD']
NUMERICAL = 'TestStreamingArithmeticProfile'


def verify_one(rows):
    return REFERENCE['verify_one'](rows)


def verify(rows):
    REFERENCE['verify'](rows)
    assert all(r['cpu_arithmetic'] == 'portable' for r in rows[:8])
    assert all(r['cpu_arithmetic'] == 'clmul' for r in rows[8:])
    return rows


def summarize(rows, labels=None):
    verify(rows)
    result = REFERENCE['summarize'](rows)
    for item, old, new in zip(result, rows[:8], rows[8:]):
        item['phase_seconds'] = {
            name: dict(portable=old['stats'][name] / 1e9,
                       clmul=new['stats'][name] / 1e9)
            for name in ('Taylor', 'Rows', 'Columns', 'Transpose', 'Pointwise')
        }
        item['scope'] = 'Complete bounded coefficient operation including cache flush/fsync;not full encoding or actual full-domain vector geometry.'
    return result


def mode_environment(mode):
    policy = 'portable' if mode == 'baseline' else 'clmul'
    return dict(PIR_VECTOR_CPU_ARITHMETIC=policy,
                PIR_COUPLED_CPU_ARITHMETIC=policy)


# Shared runtime preflight proves ordinary-build dispatch, owner independence and
# tiny canonical CPU/GPU output before the existing coupled numerical fixture.
COMMON['workload'].__globals__.update(
    verify=verify_one, NUMERICAL=NUMERICAL, NUMERICAL_SECONDS=450,
    LABEL='coupled-runtime')
PAIRED.__globals__.update(verify=verify, MODE_ENV=mode_environment)
BASE['main'].__globals__['HERE'] = HERE


def workload(run, source, cache, out, record, env, go):
    PAIRED(run, source, cache, out, record, env, go)
    record['scope'] = ('Ordinary native build, per-client portable/clmul; real fields17/18, '
        'synthetic dense P/message and sparse degree-one G, full2^22/prefix2^21 domain. '
        'Matched five-FFT coefficient operator at zero and serialized30%/16% cache, '
        'CPU/GPU full portable-oracle/paired hashes and identical logical I/O. '
        'Setup/oracle outside, final flush/fsync inside; profiled fixed-order warm HPC NFS. '
        'Tests cache/arithmetic interaction,not full encoding/consumer performance or '
        'actual s17/s18 whole-domain vector geometry. All profiles/payloads retained.')


if __name__ == '__main__':
    actual = COMMON['workload'].__globals__
    COMMON['CHECK'](actual['QUICK'], actual['ORDINARY'], NUMERICAL)
    BASE['main'](workload)
