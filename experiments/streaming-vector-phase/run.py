#!/usr/bin/env python3
"""True-width private-file/layout/vector callback phase costs, CPU and GPU."""
from pathlib import Path
import math
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
COMMON = runpy.run_path(str(ROOT / 'experiments/streaming-taylor-sources/run.py'))
BASE = COMMON['BASE']
GEOMETRY = runpy.run_path(str(ROOT / 'experiments/streaming-runtime-arithmetic/run.py'))
QUICK = '^TestStreaming(VectorPhaseCPU|FieldCodec(FiveBytes|Callbacks)|CodecPlan)$'
ORDINARY = '^TestStreaming(FieldCodecCallbacks|CodecPlan|RangeConfigSelection(Errors)?)$'
NUMERICAL = 'TestStreamingVectorPhaseProfile'


def verify_group(group, codec, layout=None):
    """Shared geometry/clock/traffic proofs; historical records lack layout counts."""
    GEOMETRY['verify_one'](group)
    for r in group:
        assert r['file_phase'] is True and r['field_codec'] == codec
        assert r['phase_staging_bytes'] == r['words'] * 21
        if layout is not None:
            assert r['vector_layout'] == layout
        for sample in r['samples']:
            phase = sample['file_phase']
            for name in ('read_decode_seconds', 'layout_kernel_seconds', 'callback_seconds',
                         'encode_write_seconds', 'flush_seconds', 'phase_seconds'):
                assert math.isfinite(phase[name]) and phase[name] > 0, name
            assert 0 < phase['callback_seconds'] <= phase['layout_kernel_seconds']
            expected = sum(phase[k] for k in ('read_decode_seconds', 'layout_kernel_seconds', 'encode_write_seconds'))
            assert abs(expected-phase['phase_seconds']) < 1e-10
            assert abs(sample['seconds']-phase['phase_seconds']) < 1e-10
            assert abs(expected+phase['flush_seconds']-phase['phase_with_flush_seconds']) < 1e-10
            assert phase['callback_calls'] == phase['read_calls'] == phase['write_calls'] == 1
            assert phase['read_bytes'] == phase['write_bytes'] == r['words'] * 5
            assert phase['native_decode_calls'] == phase['native_encode_calls'] == (1 if codec == 'native' else 0)
            if layout is not None:
                assert phase['native_layout_calls'] == (2 if layout == 'native' else 0)
            assert phase['go_readback_matches']
    return group


def verify_pair(baseline, candidate):
    for old, new in zip(baseline, candidate):
        for key in ('s', 'words', 'columns', 'first', 'input_sha256', 'principal_data_bytes', 'phase_staging_bytes'):
            assert old[key] == new[key], key
        for a, b in zip(old['samples'], new['samples']):
            for key in ('backend', 'inverse', 'sha256', 'owned_device_bytes'):
                assert a[key] == b[key], key


def verify(rows):
    assert len(rows) == 32
    groups = []
    for arithmetic, codec in (('portable', 'go'), ('clmul', 'native')):
        group = [r for r in rows if r['cpu_arithmetic'] == arithmetic]
        groups.append(verify_group(group, codec))
    verify_pair(*groups)
    return rows


def aggregate(rows, policy_key, labels):
    """Keep policy-specific callback/layout/I/O clocks separate from full speedups."""
    result = []
    for s in (17, 18):
        for backend in ('cpu', 'cuda'):
            for columns in (False, True):
                item = dict(s=s, backend=backend, columns=columns)
                for label in labels:
                    samples = [v['file_phase'] for r in rows if r['s'] == s and
                               r[policy_key] == label and r['columns'] == columns
                               for v in r['samples'] if v['backend'] == backend]
                    clocks = {k: sum(p[k] for p in samples) for k in
                              ('phase_seconds', 'callback_seconds', 'read_decode_seconds',
                               'layout_seconds', 'encode_write_seconds', 'flush_seconds')}
                    clocks['callback_fraction'] = clocks['callback_seconds'] / clocks['phase_seconds']
                    item[label] = clocks
                item['phase_change_percent'] = 100*(item[labels[1]]['phase_seconds']/item[labels[0]]['phase_seconds']-1)
                item['scope'] = 'Matched true-width warm file/layout/vector batches;flush separate,no full-size or cache-response claim.'
                result.append(item)
    return result


def summarize(rows, labels=None):
    verify(rows)
    return aggregate(rows, 'cpu_arithmetic', ('portable', 'clmul'))


def before(run, source, cache, out, record, env, go, binary):
    run('cpu-hardware', ['lscpu'], source, 15)


COMMON['workload'].__globals__.update(QUICK=QUICK, ORDINARY=ORDINARY, verify=verify,
    NUMERICAL=NUMERICAL, NUMERICAL_SECONDS=600, LABEL='vector-phase', BEFORE_NUMERICAL=before)
BASE['main'].__globals__['HERE'] = HERE


def workload(run, source, cache, out, record, env, go):
    env.pop('PIR_VECTOR_CPU_ARITHMETIC', None)
    env['CGO_CXXFLAGS'] = '-O2 -g -DLIFTRS_FIELD_SHORTCUTS=0 -DLIFTRS_PRODUCT_BITS=4 -DLIFTRS_FIELD_CLMUL=0'
    record['CGO_CXXFLAGS'] = env['CGO_CXXFLAGS']
    COMMON['workload'](run, source, cache, out, record, env, go)
    record['scope'] = ('One ordinary build,32 cases/128 true-width file/vector phases. '
        'Portable+Go-codec versus clmul+native-codec selected policy,CPU/GPU,s17/s18,'
        '8/64MiB word batches,first/end row origins,both directions. Existing production '
        'byte readers/layout/callback/writers;independent Go Horner,full forward/inverse '
        'hashes and Go-decoded persisted output. Separate callback,layout,read/decode,'
        'encode/write,setup and flush clocks. Actual-width native-work fraction check,'
        'not a new kernel,full FFT/database,consumer storage,statistical bound or default.')


if __name__ == '__main__':
    COMMON['CHECK'](QUICK, ORDINARY, NUMERICAL)
    BASE['main'](workload)
