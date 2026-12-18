#!/usr/bin/env python3
"""Native worker-count response of the selected coefficient path, CPU and GPU.

Reuse numerical/oracle/cache/profile/launcher machinery. Only the fixture's
explicit native Workers option varies; Go GOMAXPROCS and allocation stay four.
"""
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
OLD = runpy.run_path(str(ROOT / 'experiments/streaming-union-codec/run.py'))
PAIRED, COMMON, BASE = OLD['PAIRED'], OLD['COMMON'], OLD['BASE']
NUMERICAL = 'TestStreamingArithmeticProfile'
MODES = (('serial', 1), ('candidate', 4), ('dual', 2))


def verify_one(rows):
    OLD['verify_one'](rows)
    assert len({r['workers'] for r in rows}) == 1
    assert all(r['workers'] in (1, 2, 4) and r['cpu_arithmetic'] == 'clmul'
               and r['taylor_snapshot'] == 'union' and r['field_codec'] == 'native' for r in rows)
    assert all(r['codec_decode_calls'] > 0 and r['codec_encode_calls'] > 0 for r in rows)
    return rows


def verify(rows):
    assert len(rows) == 24
    for index, (_, workers) in enumerate(MODES):
        group = verify_one(rows[index*8:(index+1)*8])
        assert all(r['workers'] == workers for r in group)
        for a, b in zip(rows[:8], group):
            for key in ('s', 'backend', 'format', 'coverage_percent', 'cache_bytes',
                        'coefficient_sha256', 'owned_device_bytes'):
                assert a[key] == b[key], key
            for key in ('ReadCalls', 'WriteCalls', 'ReadBytes', 'WriteBytes'):
                assert a['stats'][key] == b['stats'][key], key
    return rows


def summarize(rows, labels=None):
    verify(rows)
    result = []
    for r in rows:
        result.append(dict(s=r['s'], backend=r['backend'], workers=r['workers'],
            coverage_percent=r['coverage_percent'], seconds=r['seconds'], setup_seconds=r['setup_seconds'],
            phases_seconds={k: r['stats'][k]/1e9 for k in ('Taylor', 'Rows', 'Columns', 'Transpose', 'Pointwise')},
            cache_bytes=r['cache_bytes'], owned_device_bytes=r['owned_device_bytes'],
            scope='Fixed4-core allocation/GOMAXPROCS,1/4/2 native workers;bounded coefficient geometry,not complete encoding.'))
    return result


def mode_environment(mode):
    return dict(PIR_VECTOR_CPU_ARITHMETIC='clmul', PIR_COUPLED_CPU_ARITHMETIC='clmul',
                PIR_COUPLED_TAYLOR_SNAPSHOT='union', PIR_COUPLED_FIELD_CODEC='native',
                PIR_COUPLED_WORKERS=str(dict(MODES)[mode]))


actual = COMMON['workload'].__globals__
quick = actual['QUICK'].replace('^TestStreaming(', '^TestStreaming(CoupledWorkers(CPU|Policy)|')
actual.update(QUICK=quick, verify=verify_one, NUMERICAL=NUMERICAL,
              NUMERICAL_SECONDS=450, LABEL='coefficient-workers')
defines = PAIRED.__globals__['VARIANTS'][0][1]
PAIRED.__globals__.update(verify=verify, MODE_ENV=mode_environment, MODE_PREFLIGHT=None,
    VARIANTS=tuple((name, defines) for name, _ in MODES))
BASE['main'].__globals__['HERE'] = HERE


def workload(run, source, cache, out, record, env, go):
    PAIRED(run, source, cache, out, record, env, go)
    record['scope'] = ('Fixed4-core/GOMAXPROCS4 comparison of1/4/2 native workers on selected '
        'clmul/union/native-codec scalar small-batch path. Fields17/18,full2^22/prefix2^21,'
        'zero and30%/16% serialized cache,CPU/GPU,all five transforms and final flush/fsync. '
        'Independent Go convolution,full hashes/traffic/device/cache proofs,profiles/setup retained. '
        'No new numerical kernel,full database,actual full-domain vector geometry,consumer claim '
        'or change to forecast worker prices/defaults.')


if __name__ == '__main__':
    COMMON['CHECK'](quick, actual['ORDINARY'], NUMERICAL)
    BASE['main'](workload)
