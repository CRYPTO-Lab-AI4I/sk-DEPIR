#!/usr/bin/env python3
"""Existing Go/native private-field codecs on the selected union coefficient path."""
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
OLD = runpy.run_path(str(ROOT / 'experiments/streaming-union-client/run.py'))
PAIRED, COMMON, BASE = OLD['PAIRED'], OLD['COMMON'], OLD['BASE']
REFERENCE = OLD['REFERENCE']
NUMERICAL = 'TestStreamingArithmeticProfile'


def verify_one(rows):
    return REFERENCE['verify_one'](rows)


def verify(rows):
    assert len(rows) == 24
    for index, codec in enumerate(('go', 'native', 'native-decode')):
        group = verify_one(rows[index*8:(index+1)*8])
        for base, row in zip(rows[:8], group):
            assert row['cpu_arithmetic'] == 'clmul' and row['taylor_snapshot'] == 'union'
            assert row['field_codec'] == codec
            for key in ('s', 'backend', 'format', 'coverage_percent', 'cache_bytes',
                        'coefficient_sha256', 'owned_device_bytes'):
                assert base[key] == row[key], key
            for key in ('ReadCalls', 'WriteCalls', 'ReadBytes', 'WriteBytes'):
                assert base['stats'][key] == row['stats'][key], key
            assert (row['codec_decode_calls'] > 0) == (codec != 'go')
            assert (row['codec_encode_calls'] > 0) == (codec == 'native')
    return rows


def summarize(rows, labels=None):
    verify(rows)
    results = []
    for index, codec in ((1, 'native'), (2, 'native-decode')):
        group = rows[index*8:(index+1)*8]
        items = [dict(s=base['s'], backend=base['backend'],
                      coverage_percent=base['coverage_percent'],
                      baseline_seconds=base['seconds'], candidate_seconds=candidate['seconds'],
                      change_percent=100*(candidate['seconds']/base['seconds']-1),
                      baseline_setup_seconds=base['setup_seconds'],
                      candidate_setup_seconds=candidate['setup_seconds'],
                      extra_cache_bytes=candidate['cache_bytes']-base['cache_bytes'])
                 for base, candidate in zip(rows[:8], group)]
        for item, go, native in zip(items, rows[:8], group):
            item['codec'] = codec
            item['phase_seconds'] = {
                name: dict(go=go['stats'][name] / 1e9, native=native['stats'][name] / 1e9)
                for name in ('Taylor', 'Rows', 'Columns', 'Transpose', 'Pointwise')}
            item['native_decode_calls'] = native['codec_decode_calls']
            item['native_encode_calls'] = native['codec_encode_calls']
            item['scope'] = 'Matched complete coefficient operator with actual byte I/O/cache;fixed-order component,not full database encoding.'
        results.extend(items)
    return results


def mode_environment(mode):
    codec = {'baseline': 'go', 'candidate': 'native', 'decode': 'native-decode'}[mode]
    return dict(PIR_VECTOR_CPU_ARITHMETIC='clmul', PIR_COUPLED_CPU_ARITHMETIC='clmul',
                PIR_COUPLED_TAYLOR_SNAPSHOT='union', PIR_COUPLED_FIELD_CODEC=codec)


actual = COMMON['workload'].__globals__
quick = actual['QUICK'].replace('UnionCoefficients(', 'FieldCodec(FiveBytes|Callbacks)|UnionCoefficients(')
ordinary = actual['ORDINARY'].replace('^TestStreaming(', '^TestStreaming(FieldCodecCallbacks|')
actual.update(QUICK=quick, ORDINARY=ordinary, verify=verify_one,
              NUMERICAL=NUMERICAL, NUMERICAL_SECONDS=450, LABEL='union-codec')
defines=PAIRED.__globals__['VARIANTS'][0][1]
PAIRED.__globals__.update(verify=verify, MODE_ENV=mode_environment, MODE_PREFLIGHT=None,
    VARIANTS=tuple((name,defines) for name in ('baseline','candidate','decode')))
BASE['main'].__globals__['HERE'] = HERE


def workload(run, source, cache, out, record, env, go):
    PAIRED(run, source, cache, out, record, env, go)
    record['scope'] = ('Reuse existing Go/native-both/native-decode private five-byte codecs on matched '
        'union/clmul coefficient operators;real fields17/18,bounded full2^22/prefix2^21 '
        'five FFTs,zero andserialized30%/16% pipeline cache,both CPU/GPU. Actual decode/encode '
        'call counts prove native use;logical I/O/device/cache/full oracle/paired hash controls, '
        'tiny unfused wide byte-I/O/canonical/source/error tests and profiles retained;24 cases. '
        'Final flush/fsync included;setup/reference/hash outside,numerical profiles include all '
        'fixture work. No new public mode/default,buffer,private layout or full-size forecast.')


if __name__ == '__main__':
    COMMON['CHECK'](quick, ordinary, NUMERICAL)
    BASE['main'](workload)
