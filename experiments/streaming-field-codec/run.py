#!/usr/bin/env python3
"""Paired old/current five-byte field conversion with unchanged FFT arithmetic."""
import hashlib
import json
from pathlib import Path
import re
import runpy
import shutil

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
PREVIOUS = runpy.run_path(str(ROOT / 'experiments/streaming-coefficient-profile/run.py'))
BASE = PREVIOUS['BASE']
BASE['main'].__globals__['HERE'] = HERE
BASELINE = 'a0c0e213fd3c43d21f02a1ceb37f5ff42100ca97'
VERIFY = PREVIOUS['verify']
PER_VERSION_LIBRARY = False
PROFILE_TEST = "TestStreamingCoefficientProfile"
SHARED_FIXTURE = None
CHECKS = '^TestStreaming(FieldCodecFiveBytes|ByteFieldsView|ByteFieldsCapacity|CallbackProfile)$'
ORDINARY_CHECKS = '^TestStreaming(FieldCodecFiveBytes|ByteFieldsView|ByteFieldsCapacity)$'
SCOPE = 'Paired fixed-order profiled warm HPC NFS old/current field codec. Same CPU/hybrid 2^22-point subdomains, callbacks, serialized format, I/O and transfers. No full-size encoding, physical peak, statistical/unprofiled/SSD/laptop speedup. Production change only five-byte temporary-field encode/decode.'


def compare(versions):
    assert set(versions) == {'baseline', 'candidate'}
    old, new = (VERIFY(versions[name]) for name in ('baseline', 'candidate'))
    # File representation, kernel work, coverage and transfers must stay identical.
    for a, b in zip(old, new):
        for key in ('label', 's', 'dimension', 'elements', 'width', 'stored_width', 'field_storage_bits', 'storage_host_payload_bytes', 'input_sha256', 'forward_sha256'):
            assert a[key] == b[key]
        for x, y in zip(a['samples'], b['samples']):
            for key in ('backend', 'inverse', 'output_sha256', 'owned_device_bytes', 'read_calls', 'write_calls', 'read_bytes', 'write_bytes', 'gpu_tile_calls', 'gpu_H2D_payload_bytes', 'gpu_D2H_payload_bytes'):
                assert x[key] == y[key]
            for name in x['callbacks']:
                assert x['callbacks'][name]['calls'] == y['callbacks'][name]['calls']
                assert x['callbacks'][name]['words'] == y['callbacks'][name]['words']
    return versions


def check_test_selection(checks, ordinary_checks, profile_test):
    """Quick checks must never select the stateful numerical benchmark."""
    for pattern in (checks, ordinary_checks):
        if re.search(pattern, profile_test):
            raise ValueError('quick checks select benchmark: ' + profile_test)


def workload(run, source, cache, out, record, env, go):
    check_test_selection(CHECKS, ORDINARY_CHECKS, PROFILE_TEST)
    assert shutil.which('nvcc')
    env['GOMAXPROCS'] = '4'
    old_source = source.parent / 'baseline-source'; old_source.mkdir()
    snapshot = runpy.run_path(str(ROOT / 'experiments/gpu-staged-transport/run.py'))['snapshot']
    record['baseline_revision'] = BASELINE
    record['baseline_source_sha256'] = snapshot(BASELINE, old_source)
    if SHARED_FIXTURE:
        # A new benchmark must be byte-identical in both numerical revisions.
        fixture = source / SHARED_FIXTURE
        assert not (old_source / SHARED_FIXTURE).exists()
        shutil.copyfile(fixture, old_source / SHARED_FIXTURE)
        record['baseline_fixture'] = dict(path=SHARED_FIXTURE,
            sha256=hashlib.sha256(fixture.read_bytes()).hexdigest(), source_revision=record['revision'])

    library = cache / 'libliftrs-cuda.so'
    if not PER_VERSION_LIBRARY:run('cuda-build', ['nvcc', '-std=c++17', '-O3', '-lineinfo', '-arch=sm_90', '-shared', '-Xcompiler=-fPIC,-pthread', 'encoding/liftrs-cuda/matrix.cu', 'encoding/liftrs-cuda/preparation.cu', '-o', library], source, 180)
    if not PER_VERSION_LIBRARY:
        record['shared_library']=dict(path=str(library),bytes=library.stat().st_size,sha256=hashlib.sha256(library.read_bytes()).hexdigest(),source_revision=record['revision'])
    run('filesystem', ['df', '-T', cache], source, 15)
    env.update(PIR_GPU_PREPARATION_LIBRARY=str(library), LIFTRS_CPU_PROGRESS='1', LIFTRS_GPU_TAYLOR_PROGRESS='bounded')
    versions = {}
    for name, tree in (('baseline', old_source), ('candidate', source)):
        binary = cache / (name + '.test')
        if PER_VERSION_LIBRARY:
            library = cache / (name + '-cuda.so')
            run(name + '-cuda-build', ['nvcc', '-std=c++17', '-O3', '-lineinfo', '-arch=sm_90', '-shared', '-Xcompiler=-fPIC,-pthread', 'encoding/liftrs-cuda/matrix.cu', 'encoding/liftrs-cuda/preparation.cu', '-o', library], tree, 180)
            env['PIR_GPU_PREPARATION_LIBRARY'] = str(library)
            with library.open('rb') as stream: digest = hashlib.file_digest(stream, 'sha256').hexdigest()
            record.setdefault('libraries', {})[name] = dict(path=str(library), bytes=library.stat().st_size, sha256=digest, source_revision=BASELINE if name=='baseline' else record['revision'])
        run(name + '-build', [go, 'test', '-tags', 'liftrs_cpp,liftrs_cuda', '-c', '-o', binary, './encoding/liftrs-shared'], tree, 420)
        if name == 'candidate':
            # A quick check must not inherit the previous benchmark's files.
            env.pop('PIR_STREAM_FFT_OUT', None)
            env.pop('PIR_STREAM_FFT_CACHE', None)
            run('codec-checks', [binary, '-test.run=' + CHECKS, '-test.v', '-test.timeout=30s'], tree, 45)
        data, destination = cache / name, out / name
        data.mkdir(); destination.mkdir()
        env.update(PIR_STREAM_FFT_OUT=str(destination), PIR_STREAM_FFT_CACHE=str(data))
        run(name, [binary, '-test.run=^'+PROFILE_TEST+'$', '-test.v', '-test.timeout=600s', '-test.cpuprofile=' + str(destination / 'cpu.pprof')], tree, 615)
        versions[name] = VERIFY(json.loads((destination / 'cases.json').read_text()))
        run(name + '-profile', [go, 'tool', 'pprof', '-top', '-nodecount=30', binary, destination / 'cpu.pprof'], tree, 60)
    record['cases'] = compare(versions)
    env['CGO_ENABLED'] = '0'
    env.pop('PIR_STREAM_FFT_OUT'); env.pop('PIR_STREAM_FFT_CACHE')
    run('ordinary-checks', [go, 'test', './encoding/liftrs-shared', '-run', ORDINARY_CHECKS, '-count=1', '-timeout=30s'], source, 180)
    record['payloads'] = {}
    for name in versions:
        for path in (cache / name).rglob('*'):
            if path.is_file():
                with path.open('rb') as stream: digest = hashlib.file_digest(stream, 'sha256').hexdigest()
                record['payloads'][str(path)] = dict(bytes=path.stat().st_size, sha256=digest)
    record['scope'] = SCOPE


if __name__ == '__main__':
    BASE['main'](workload)
