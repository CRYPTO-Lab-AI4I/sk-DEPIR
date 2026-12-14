#!/usr/bin/env python3
"""Bounded CPU/hybrid FFT diagnostics; dimension22 defaults and explicit odd-domain flags."""
import hashlib
import json
from pathlib import Path
import runpy
import shutil

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
BASE = runpy.run_path(str(ROOT / 'experiments/streaming-file-fft/run.py'))['BASE']
BASE['main'].__globals__['HERE'] = HERE
BASE['main'].__globals__['BUDGET'] = dict(BASE['main'].__globals__['BUDGET'], cpus=4, GPUs=1)


def verify(rows, expected=(('s15-native', 15, 9, 0), ('s18-native', 18, 5, 0), ('s18-byte', 18, 5, 36)), tile_words=1<<20, read_mode='packed', gpu_blocks=False, vector_read_ahead=False, dimension=22, resident_bytes=0):
    assert read_mode in ('packed', 'coalesced')
    expected = list(expected)
    assert [(r['label'], r['s'], r['fused_levels'], r['field_storage_bits']) for r in rows] == expected
    for r in rows:
        assert r.get('gpu_blocks',False)==gpu_blocks
        assert r.get('vector_read_ahead',False)==vector_read_ahead
        width = 4 if r['s'] <= 16 else 8
        assert (r['dimension'], r['elements'], r['width'], r['tile_words']) == (dimension, 1 << dimension, width, tile_words)
        assert r['stored_width'] == ((r['field_storage_bits']+7)//8 if r['field_storage_bits'] else width)
        scratch = min(tile_words, 1<<20)*width if read_mode == 'coalesced' else 0
        assert r.get('taylor_read_mode', 'packed') == read_mode
        assert r.get('taylor_scratch_bytes', 0) == scratch
        # Odd in-place domains retain the existing rectangular-transpose row flags.
        flags = 2 * (1 << (dimension // 2)) if dimension % 2 and r.get('in_place',False) else 0
        resident=min(resident_bytes,(1<<dimension)*r['stored_width'])
        assert r.get('resident_bytes',0)==resident
        assert r['storage_host_payload_bytes'] == (4 + bool(r['field_storage_bits'])) * tile_words * width + scratch + flags + (2*tile_words*width if vector_read_ahead else 0) + resident
        samples = r['samples']
        assert len(samples) == 4 and {(a['backend'], a['inverse']) for a in samples} == {(b, i) for b in ('cpu', 'cuda-hybrid') for i in (False, True)}
        for a in samples:
            assert a['oracle_matches'] and a['output_sha256'] == (r['input_sha256'] if a['inverse'] else r['forward_sha256'])
            c = a['callbacks']
            block_name='GPU_fused_blocks' if gpu_blocks and a['backend']=='cuda-hybrid' else 'CPU_fused_blocks'
            assert set(c) == {'vectors', 'windows', block_name}
            assert all(v['calls'] > 0 and v['words'] > 0 and v['seconds'] >= 0 for v in c.values())
            assert sum(v['seconds'] for v in c.values()) <= a['total_seconds']
            assert a['total_seconds'] >= sum(a[k] for k in ('taylor_seconds', 'rows_seconds', 'columns_seconds', 'transpose_seconds'))
            assert a['read_calls'] > 0 and a['write_calls'] > 0
            saved = a.get('gpu_taylor_source_return_bytes_saved', 0)
            assert saved >= 0 and a['gpu_H2D_payload_bytes'] - a['gpu_D2H_payload_bytes'] == saved
            if a['backend'] == 'cpu':
                assert a['owned_device_bytes'] == a['gpu_tile_calls'] == a['gpu_H2D_payload_bytes'] == 0
            else:
                assert 0 < a['owned_device_bytes'] <= 512 << 20
                blocks=c[block_name] if block_name=='GPU_fused_blocks' else dict(calls=0,words=0)
                assert a['gpu_tile_calls'] == c['vectors']['calls'] + c['windows']['calls'] + blocks['calls']
                assert a['gpu_H2D_payload_bytes'] == width * (c['vectors']['words'] + c['windows']['words'] + blocks['words'])
                targets = c['windows'].get('target_words', c['windows']['words'])
                assert a['gpu_D2H_payload_bytes'] == width * (c['vectors']['words'] + targets + blocks['words'])
        for inverse in (False, True):
            pair = [a for a in samples if a['inverse'] == inverse]
            for k in ('read_calls', 'write_calls', 'read_bytes', 'write_bytes'):
                assert pair[0][k] == pair[1][k]
    return rows


def workload(run, source, cache, out, record, env, go):
    assert shutil.which('nvcc')
    env['GOMAXPROCS'] = '4'
    library, binary = cache / 'libliftrs-cuda.so', cache / 'coefficients.test'
    run('cuda-build', ['nvcc', '-std=c++17', '-O3', '-lineinfo', '-arch=sm_90', '-shared', '-Xcompiler=-fPIC,-pthread', 'encoding/liftrs-cuda/matrix.cu', 'encoding/liftrs-cuda/preparation.cu', '-o', library], source, 180)
    run('build', [go, 'test', '-tags', 'liftrs_cpp,liftrs_cuda', '-c', '-o', binary, './encoding/liftrs-shared'], source, 420)
    run('instrumentation-check', [binary, '-test.run=^TestStreamingCallbackProfile$', '-test.v', '-test.timeout=20s'], source, 30)
    run('filesystem', ['df', '-T', cache], source, 15)
    data = cache / 'data'; data.mkdir()
    env.update(PIR_STREAM_FFT_OUT=str(out), PIR_STREAM_FFT_CACHE=str(data), PIR_GPU_PREPARATION_LIBRARY=str(library), LIFTRS_CPU_PROGRESS='1', LIFTRS_GPU_TAYLOR_PROGRESS='bounded')
    run('coefficients', [binary, '-test.run=^TestStreamingCoefficientProfile$', '-test.v', '-test.timeout=600s', '-test.cpuprofile=' + str(out / 'cpu.pprof')], source, 615)
    record['cases'] = verify(json.loads((out / 'cases.json').read_text()))
    record['payloads'] = {}
    for p in data.rglob('*'):
        if p.is_file():
            with p.open('rb') as stream: digest = hashlib.file_digest(stream, 'sha256').hexdigest()
            record['payloads'][str(p)] = dict(bytes=p.stat().st_size, sha256=digest)
    assert (out / 'cpu.pprof').stat().st_size > 0
    run('profile', [go, 'tool', 'pprof', '-top', '-nodecount=30', binary, out / 'cpu.pprof'], source, 60)
    record['scope'] = 'Instrumented profiled warm HPC NFS 2^22-point subdomains: s15/native/f9 and s18/native-or-byte/f5, CPU and explicit CPU-fused/CUDA-window-vector hybrid. Native resident oracle, inverse and serialized output checks; no complete s18 encoding, global36 geometry, laptop/SSD or kernel-only speedup.'


if __name__ == '__main__':
    BASE['main'](workload)
