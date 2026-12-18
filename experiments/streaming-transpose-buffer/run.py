#!/usr/bin/env python3
"""Paired allocating/reused compact transpose buffers, identical numerical operators."""
import hashlib
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
OLD = runpy.run_path(str(ROOT / 'experiments/streaming-coefficient-workers/run.py'))
PAIRED, COMMON, BASE = OLD['PAIRED'], OLD['COMMON'], OLD['BASE']
SOURCE_FILE = 'encoding/liftrs-shared/streaming_inplace.go'
ALLOCATION = 'return make([]byte, region.storedBytes(nativeBytes))'
CONTROL = 'return nil // experiment control:allocate each conversion transfer'


def patched(original, mode):
    assert mode in ('baseline', 'candidate') and original.count(ALLOCATION) == 1
    assert CONTROL not in original
    return original.replace(ALLOCATION, CONTROL) if mode == 'baseline' else original


def verify_one(rows):
    OLD['verify_one'](rows)
    assert all(r['workers'] == 4 for r in rows)
    return rows


def verify(rows):
    assert len(rows) == 16
    for part in (rows[:8], rows[8:]):
        verify_one(part)
    for a, b in zip(rows[:8], rows[8:]):
        for key in ('s', 'backend', 'format', 'coverage_percent', 'cache_bytes',
                    'coefficient_sha256', 'owned_device_bytes', 'workers'):
            assert a[key] == b[key], key
        for key in ('ReadCalls', 'WriteCalls', 'ReadBytes', 'WriteBytes'):
            assert a['stats'][key] == b['stats'][key], key
    return rows


def summarize(rows, labels=None):
    verify(rows)
    return [dict(s=a['s'], backend=a['backend'], coverage_percent=a['coverage_percent'],
        baseline_seconds=a['seconds'], candidate_seconds=b['seconds'],
        change_percent=100*(b['seconds']/a['seconds']-1),
        baseline_allocation_bytes=a['allocation_bytes'], candidate_allocation_bytes=b['allocation_bytes'],
        baseline_allocation_count=a['allocation_count'], candidate_allocation_count=b['allocation_count'],
        transpose_baseline_seconds=a['stats']['Transpose']/1e9,
        transpose_candidate_seconds=b['stats']['Transpose']/1e9,
        setup_baseline_seconds=a['setup_seconds'], setup_candidate_seconds=b['setup_seconds'],
        scope='Matched bounded five-FFT coefficient operation;only conversion buffer reuse changes,same peak staging/I/O.')
        for a,b in zip(rows[:8], rows[8:])]


def mode_environment(mode):
    return dict(PIR_VECTOR_CPU_ARITHMETIC='clmul', PIR_COUPLED_CPU_ARITHMETIC='clmul',
                PIR_COUPLED_TAYLOR_SNAPSHOT='union', PIR_COUPLED_FIELD_CODEC='native',
                PIR_COUPLED_WORKERS='4')


def patch_source(run, source, cache, out, record, defines):
    """One audited experiment-only buffer-policy substitution, no runtime global switch.

    Both algorithms are frozen inputs. The baseline returns no retained buffer, so transfers allocate as before;
    the candidate restores the frozen factory.
    Save original/build seals and source bytes for independent reconstruction.
    """
    path = source / SOURCE_FILE
    before = path.read_text()
    original = before.replace(CONTROL, ALLOCATION)
    mode = cache.name
    built = patched(original, mode)
    path.write_text(built)
    (out / 'buffer-build.go.txt').write_text(built)
    record['buffer_source'] = dict(path=SOURCE_FILE, mode=mode,
        original_sha256=hashlib.sha256(original.encode()).hexdigest(),
        built_sha256=hashlib.sha256(built.encode()).hexdigest(),
        replaced_statement=CONTROL if mode == 'baseline' else ALLOCATION)


actual = COMMON['workload'].__globals__
quick = actual['QUICK'].replace('^TestStreaming(', '^TestStreaming(FieldConversionBuffer|BufferedTranspose|ByteFields.*|')
ordinary = actual['ORDINARY'].replace('^TestStreaming(', '^TestStreaming(FieldConversionBuffer|BufferedTranspose|ByteFields.*|')
actual.update(QUICK=quick, ORDINARY=ordinary, verify=verify_one,
              NUMERICAL_SECONDS=450, LABEL='transpose-buffer')
defines = PAIRED.__globals__['VARIANTS'][0][1]
PAIRED.__globals__.update(verify=verify, MODE_ENV=mode_environment, MODE_PREFLIGHT=patch_source,
    VARIANTS=(('baseline', defines), ('candidate', defines)))
BASE['main'].__globals__['HERE'] = HERE


def workload(run, source, cache, out, record, env, go):
    original = (source / SOURCE_FILE).read_bytes()
    PAIRED(run, source, cache, out, record, env, go)
    assert (source / SOURCE_FILE).read_bytes() == original
    record['scope'] = ('Compact transpose phase-owned conversion buffer versus per-transfer allocation. '
        'Same four workers/clmul/union/native-codec scalar path and blocked slot helper,'
        'fields17/18,bounded full2^22/prefix2^21,zero/partial serialized cache,both CPU/GPU. '
        'Independent oracle,hash/I/O/device/cache proofs,Go allocation totals,profiles/setup/fsync. '
        'Reference changes exactly the scratch factory allocation to nil;candidate restores source. '
        'No added I/O,transforms,largest transfer buffer or full database/consumer claim.')


if __name__ == '__main__':
    COMMON['CHECK'](quick, ordinary, actual['NUMERICAL'])
    BASE['main'](workload)
