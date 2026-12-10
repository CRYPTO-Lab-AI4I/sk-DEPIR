#!/usr/bin/env python3
"""Bounded shared file FFT integration, CPU and explicit CPU/CUDA hybrid."""
import hashlib
import json
from pathlib import Path
import runpy
import shutil

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
BASE=runpy.run_path(str(ROOT/'experiments/streaming-batch-cpu/run.py'))
GLOBALS=BASE['main'].__globals__
GLOBALS['HERE']=HERE
GLOBALS['BUDGET']=dict(BASE['BUDGET'],cpus=4,GPUs=1)


def verify(rows, shapes=((4,8),(6,12),(16,20),(18,20)), schedules=None):
    assert [(r['s'],r['dimension'])for r in rows]==list(shapes)
    for r in rows:
        assert r['elements']==1<<r['dimension'] and r['width']==(4 if r['s']<=16 else 8)
        expected=(256,2)if r['dimension']<=12 else (8192,3)
        if schedules is not None:expected=schedules[(r['s'],r['dimension'])]
        assert (r['tile_words'],r['fused_levels'])==expected
        extra=min(r['tile_words'],1<<20)*r['width'] if r.get('taylor_read_mode')=='coalesced' else 0
        assert r['storage_host_payload_bytes']==4*r['tile_words']*r['width']+extra
        samples=r['samples']
        assert len(samples)==4 and {(s['backend'],s['inverse'])for s in samples}=={(b,i)for b in ('cpu','cuda-hybrid')for i in (False,True)}
        for s in samples:
            assert s['oracle_matches'] and s['output_sha256']==(r['input_sha256']if s['inverse']else r['forward_sha256'])
            assert 0<=s['owned_device_bytes']<=512<<20
            saved=s.get('gpu_taylor_source_return_bytes_saved',0)
            assert saved>=0 and s['gpu_H2D_payload_bytes']-s['gpu_D2H_payload_bytes']==saved
            if s['backend']=='cpu':assert s['owned_device_bytes']==s['gpu_tile_calls']==s['gpu_H2D_payload_bytes']==0
            else:assert s['owned_device_bytes']>0 and s['gpu_tile_calls']>0 and s['gpu_H2D_payload_bytes']>0
            assert s['total_seconds']>0 and s['total_seconds']>=sum(s[k]for k in ('taylor_seconds','rows_seconds','columns_seconds','transpose_seconds'))
            assert s['read_calls']>0 and s['write_calls']>0
            assert s['read_bytes']>=4*r['elements']*r['width'] and s['write_bytes']>=4*r['elements']*r['width']
        for inverse in (False,True):
            pair=[s for s in samples if s['inverse']==inverse]
            for k in ('read_calls','write_calls','read_bytes','write_bytes'):
                assert pair[0][k]==pair[1][k]
    return rows


def workload(run,source,cache,out,record,env,go):
    assert shutil.which('nvcc')
    env['GOMAXPROCS']='4'
    library=cache/'libliftrs-cuda.so';binary=cache/'file-fft.test'
    run('cuda-build',['nvcc','-std=c++17','-O3','-lineinfo','-arch=sm_90','-shared','-Xcompiler=-fPIC,-pthread','encoding/liftrs-cuda/matrix.cu','encoding/liftrs-cuda/preparation.cu','-o',library],source,180)
    run('build',[go,'test','-tags','liftrs_cpp,liftrs_cuda','-c','-o',binary,'./encoding/liftrs-shared'],source,420)
    run('filesystem',['df','-T',cache],source,15)
    data=cache/'data';data.mkdir()
    env.update(PIR_STREAM_FFT_OUT=str(out),PIR_STREAM_FFT_CACHE=str(data),PIR_GPU_PREPARATION_LIBRARY=str(library),LIFTRS_CPU_PROGRESS='1',LIFTRS_GPU_TAYLOR_PROGRESS='bounded')
    run('fft',[binary,'-test.run=^TestStreamingFileFFTIntegration$','-test.v','-test.timeout=600s','-test.cpuprofile='+str(out/'cpu.pprof')],source,615)
    record['cases']=verify(json.loads((out/'cases.json').read_text()))
    record['payloads']={}
    for row in record['cases']:
        directory=data/('s'+str(row['s'])+'-dim'+str(row['dimension']))
        expected={'input.bin','oracle.bin'}|{backend+suffix+'.bin'for backend in ('cpu','cuda-hybrid')for suffix in ('-work','-scratch','-forward')}
        assert {p.name for p in directory.iterdir()}==expected
        for p in directory.iterdir():
            digest=hashlib.sha256(p.read_bytes()).hexdigest()
            assert p.stat().st_size==row['elements']*row['width']
            if p.name=='input.bin' or p.name.endswith('-work.bin'):assert digest==row['input_sha256']
            if p.name=='oracle.bin' or p.name.endswith('-forward.bin'):assert digest==row['forward_sha256']
            record['payloads'][str(p)]=dict(bytes=p.stat().st_size,sha256=digest)
    assert (out/'cpu.pprof').stat().st_size>0
    run('profile',[go,'tool','pprof','-top','-nodecount=25',binary,out/'cpu.pprof'],source,60)
    record['scope']='Complete bounded file FFT and inverse on true s4/s6 domains plus2^20-point s16/s18 subdomains, CPU versus explicit CPU-fused-Taylor/CUDA-window-vector hybrid. Same file schedule; resident CPU oracle, independent small Horner tests; not full s16/s18 encoding or laptop/SSD ETA.'


if __name__=='__main__':BASE['main'](workload)
