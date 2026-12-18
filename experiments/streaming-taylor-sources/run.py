#!/usr/bin/env python3
"""Current-batch packed/coalesced Taylor reads, native and compact CPU/CUDA."""
import hashlib
import json
from pathlib import Path
import runpy
import shutil

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
PROFILE = runpy.run_path(str(ROOT / 'experiments/streaming-coefficient-profile/run.py'))
BASE = PROFILE['BASE']
CHECK = runpy.run_path(str(ROOT / 'experiments/streaming-field-codec/run.py'))['check_test_selection']
EXPECTED = (('s16-native',16,8,0), ('s18-native',18,5,0), ('s18-byte',18,5,36))
QUICK = '^TestStreaming(CoalescedTaylor|CoalescedAdmission|NativeIO(Errors)?|CallbackProfile)$'
ORDINARY = '^TestStreaming(CoalescedTaylor|CoalescedAdmission|NativeIO(Errors)?)$'
NUMERICAL = 'TestStreamingTaylorSourceProfile'
NUMERICAL_SECONDS = 600 # New admitted suites may use more of the unchanged controller deadline.
LABEL = 'sources'
BEFORE_NUMERICAL = None


def verify(rows):
    assert len(rows) == 6
    packed = PROFILE['verify'](rows[:3], expected=EXPECTED)
    merged = PROFILE['verify'](rows[3:], expected=EXPECTED, read_mode='coalesced')
    for a,b in zip(packed,merged):
        for key in ('label','s','dimension','elements','width','stored_width','field_storage_bits','tile_words','fused_levels','transpose_edge','input_sha256','forward_sha256'):
            assert a[key] == b[key], key
        assert b['storage_host_payload_bytes'] - a['storage_host_payload_bytes'] == (1<<20)*a['width']
        for x,y in zip(a['samples'],b['samples']):
            for key in ('backend','inverse','output_sha256','owned_device_bytes','write_calls','write_bytes','gpu_tile_calls','gpu_H2D_payload_bytes','gpu_D2H_payload_bytes'):
                assert x[key] == y[key], key
            assert y['read_calls'] <= x['read_calls'] and y['read_bytes'] <= x['read_bytes']
            for name in x['callbacks']:
                for key in ('calls','words','target_words'):
                    assert x['callbacks'][name][key] == y['callbacks'][name][key]
    return rows


def private_data_directory(cache, env):
    value = env.get('PIR_STREAM_PRIVATE_DATA', '')
    if not value:
        return cache / 'data'
    data, scratch = Path(value).resolve(), Path(env['TMPDIR']).resolve()
    if data == scratch or not data.is_relative_to(scratch):
        raise ValueError('private payload override must be below guarded node scratch')
    return data


def workload(run, source, cache, out, record, env, go):
    CHECK(QUICK, ORDINARY, NUMERICAL)
    assert shutil.which('nvcc')
    env['GOMAXPROCS'] = '4'
    library, binary = cache/'libliftrs-cuda.so', cache/(LABEL+'.test')
    run('cuda-build', ['nvcc','-std=c++17','-O3','-lineinfo','-arch=sm_90','-shared','-Xcompiler=-fPIC,-pthread','encoding/liftrs-cuda/matrix.cu','encoding/liftrs-cuda/preparation.cu','-o',library], source, 180)
    run('build', [go,'test','-tags','liftrs_cpp,liftrs_cuda','-c','-o',binary,'./encoding/liftrs-shared'], source, 420)
    record['library'] = dict(path=str(library), bytes=library.stat().st_size, sha256=hashlib.sha256(library.read_bytes()).hexdigest())
    env.update(PIR_GPU_PREPARATION_LIBRARY=str(library),LIFTRS_CPU_PROGRESS='1',LIFTRS_GPU_TAYLOR_PROGRESS='bounded')
    run('quick-checks', [binary,'-test.run='+QUICK,'-test.v','-test.timeout=30s'], source, 45)
    run('filesystem', ['df','-T',cache], source, 15)
    if BEFORE_NUMERICAL is not None:
        BEFORE_NUMERICAL(run,source,cache,out,record,env,go,binary)
    # An admitted filesystem comparison may place private payloads on node-local
    # scratch. Keep the override inside the controller's guarded scratch tree;
    # ordinary experiments retain their historical shared-cache location.
    data = private_data_directory(cache, env)
    data.mkdir()
    env.update(PIR_STREAM_FFT_OUT=str(out),PIR_STREAM_FFT_CACHE=str(data),PIR_GPU_PREPARATION_LIBRARY=str(library),LIFTRS_CPU_PROGRESS='1',LIFTRS_GPU_TAYLOR_PROGRESS='bounded')
    run(LABEL, [binary,'-test.run=^'+NUMERICAL+'$','-test.v','-test.timeout='+str(NUMERICAL_SECONDS)+'s','-test.cpuprofile='+str(out/'cpu.pprof')], source, NUMERICAL_SECONDS+15)
    record['cases'] = verify(json.loads((out/'cases.json').read_text()))
    run('profile', [go,'tool','pprof','-top','-nodecount=30',binary,out/'cpu.pprof'], source, 60)
    env['CGO_ENABLED'] = '0'
    env.pop('PIR_STREAM_FFT_OUT'); env.pop('PIR_STREAM_FFT_CACHE')
    run('ordinary-checks', [go,'test','./encoding/liftrs-shared','-run',ORDINARY,'-count=1','-timeout=30s'], source, 180)
    record['payloads'] = {}
    for path in data.rglob('*'):
        if path.is_file():
            with path.open('rb') as stream: sha = hashlib.file_digest(stream,'sha256').hexdigest()
            record['payloads'][str(path)] = dict(bytes=path.stat().st_size,sha256=sha)
    record['scope'] = 'Current-source fixed-order packed/coalesced profiled warm HPC NFS dimension22 CPU/hybrid forward/inverse transforms, s16/native and s18/native-or-five-byte,1M-word Taylor batches. Coalescing adds4/8MiB bounded host staging and saves redundant reads; same arithmetic/GPU transfers/storage. Optional mode, no full encoding, consumer GPU/SSD/statistical/physical-memory-minimum claim.'

BASE['main'].__globals__['HERE'] = HERE

if __name__ == '__main__':
    CHECK(QUICK, ORDINARY, NUMERICAL)
    BASE['main'](workload)
