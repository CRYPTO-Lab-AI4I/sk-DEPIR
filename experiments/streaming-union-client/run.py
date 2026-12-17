#!/usr/bin/env python3
"""Paired configurable packed/union client coefficient operators with actual I/O."""
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
OLD = runpy.run_path(str(ROOT / 'experiments/streaming-coupled-arithmetic/run.py'))
PAIRED, COMMON, BASE = OLD['PAIRED'], OLD['COMMON'], OLD['BASE']
REFERENCE = OLD['REFERENCE']
NUMERICAL = 'TestStreamingArithmeticProfile'


def verify_one(rows):
    return REFERENCE['verify_one'](rows)


def verify(rows):
    REFERENCE['verify'](rows)
    assert all(r['cpu_arithmetic'] == 'clmul' for r in rows)
    assert all(r['taylor_snapshot'] == 'packed' for r in rows[:8])
    assert all(r['taylor_snapshot'] == 'union' for r in rows[8:])
    return rows


def summarize(rows, labels=None):
    verify(rows)
    result = REFERENCE['summarize'](rows)
    for item, old, new in zip(result, rows[:8], rows[8:]):
        item['phase_seconds'] = {
            name: dict(packed=old['stats'][name] / 1e9,
                       union=new['stats'][name] / 1e9)
            for name in ('Taylor', 'Rows', 'Columns', 'Transpose', 'Pointwise')
        }
        item['scope'] = 'Complete five-transform coefficient operator including byte I/O/cache flush/fsync;fixed-order small geometry,not full database encoding.'
    return result


def mode_environment(mode):
    return dict(PIR_VECTOR_CPU_ARITHMETIC='clmul', PIR_COUPLED_CPU_ARITHMETIC='clmul',
                PIR_COUPLED_TAYLOR_SNAPSHOT='packed' if mode == 'baseline' else 'union')


# Same immutable arithmetic policy/ordinary build in both modes. Only the public
# per-transform snapshot option changes. The tiny canonical CPU/GPU checks cover
# independent prefix/full choices before the complete component measurement.
actual = COMMON['workload'].__globals__
quick = actual['QUICK'].replace('ArithmeticBackends|', 'UnionCoefficients(CPU|GPU)|TaylorSnapshot(CPU|GPU|Plan|MissingBackend|OneUse)|TransformTaylorSnapshotCostKey|RangeTaylorSnapshotCostKey|TaylorUnionSnapshot|TaylorUnionCPU|ArithmeticBackends|')
ordinary = actual['ORDINARY'].replace('^TestStreaming(', '^TestStreaming(TaylorSnapshot(Plan|MissingBackend|OneUse)|TransformTaylorSnapshotCostKey|RangeTaylorSnapshotCostKey|TaylorUnionSnapshot|')
actual.update(QUICK=quick, ORDINARY=ordinary, verify=verify_one,
              NUMERICAL=NUMERICAL, NUMERICAL_SECONDS=450, LABEL='union-client')
PAIRED.__globals__.update(verify=verify, MODE_ENV=mode_environment, MODE_PREFLIGHT=None)
BASE['main'].__globals__['HERE'] = HERE


def workload(run, source, cache, out, record, env, go):
    PAIRED(run, source, cache, out, record, env, go)
    record['scope'] = ('Explicit client TaylorSnapshot packed/union,ordinary build and identical '
        'per-owner clmul arithmetic;real fields17/18,bounded full2^22/prefix2^21 coefficient '
        'operator,byte fields,in-place five FFTs,zero andserialized30%/16% pipeline cache. '
        'CPU/GPU portable full oracle/paired hashes/logical I/O/device/cache checks, '
        'tiny canonical output for independent prefix/full choices,source/padding/error '
        'tests,CLI/admission and distinct model keys. Final flush/fsync included; '
        'setup/reference/hash outside,numerical profiles include all fixture work. '
        'No true-domain full encoding/consumer/default promotion. Existing staging '
        'admission retained;no new RAM/disk reduction is claimed.')


if __name__ == '__main__':
    COMMON['CHECK'](quick, ordinary, NUMERICAL)
    BASE['main'](workload)
