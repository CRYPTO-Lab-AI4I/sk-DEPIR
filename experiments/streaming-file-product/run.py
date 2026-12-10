#!/usr/bin/env python3
"""Bounded FFT/read-only spectrum product/inverse with independent convolution."""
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


def verify(rows):
    assert [r['s']for r in rows]==[16,18]
    for r in rows:
        width=4 if r['s']==16 else 8
        assert r['dimension']==18 and r['elements']==1<<18 and r['width']==width
        assert r['tile_words']==8192 and r['section_offset']==53
        assert r['storage_host_payload_bytes']==4*8192*width
        assert r['pointwise_host_payload_bytes']==3*8192*width
        samples=r['samples']
        assert len(samples)==2 and {s['backend']for s in samples}=={'cpu','cuda-hybrid'}
        assert len({s['output_sha256']for s in samples})==1
        for s in samples:
            assert s['oracle_matches'] and s['total_seconds']>=s['pointwise_seconds']>0
            assert s['pointwise_read_calls']==64 and s['pointwise_write_calls']==32
            assert s['pointwise_read_bytes']==2*r['elements']*width
            assert s['pointwise_write_bytes']==r['elements']*width
            assert s['fft_read_bytes']>=8*r['elements']*width and s['fft_write_bytes']>=8*r['elements']*width
            assert 0<=s['owned_device_bytes']<=512<<20
            if s['backend']=='cpu':assert s['gpu_H2D_payload_bytes']==s['gpu_D2H_payload_bytes']==s['gpu_tile_calls']==s['owned_device_bytes']==0
            else:
                assert s['owned_device_bytes']>0 and s['gpu_tile_calls']>0
                assert s.get('gpu_taylor_source_return_bytes_saved',0)>=0
                assert s['gpu_H2D_payload_bytes']-s['gpu_D2H_payload_bytes']==r['elements']*width+s.get('gpu_taylor_source_return_bytes_saved',0)
        for k in ('fft_read_bytes','fft_write_bytes'):
            assert samples[0][k]==samples[1][k]
    return rows


def workload(run,source,cache,out,record,env,go):
    assert shutil.which('nvcc')
    env['GOMAXPROCS']='4'
    library=cache/'libliftrs-cuda.so';binary=cache/'file-product.test'
    run('cuda-build',['nvcc','-std=c++17','-O3','-lineinfo','-arch=sm_90','-shared','-Xcompiler=-fPIC,-pthread','encoding/liftrs-cuda/matrix.cu','encoding/liftrs-cuda/preparation.cu','-o',library],source,180)
    run('build',[go,'test','-tags','liftrs_cpp,liftrs_cuda','-c','-o',binary,'./encoding/liftrs-shared'],source,420)
    run('filesystem',['df','-T',cache],source,15)
    data=cache/'data';data.mkdir()
    env.update(PIR_STREAM_PRODUCT_OUT=str(out),PIR_STREAM_PRODUCT_CACHE=str(data),PIR_GPU_PREPARATION_LIBRARY=str(library),LIFTRS_CPU_PROGRESS='1',LIFTRS_GPU_TAYLOR_PROGRESS='bounded')
    run('product',[binary,'-test.run=^TestStreamingFileProductIntegration$','-test.v','-test.timeout=600s','-test.cpuprofile='+str(out/'cpu.pprof')],source,615)
    record['cases']=verify(json.loads((out/'cases.json').read_text()))
    record['payloads']={}
    for r in record['cases']:
        directory=data/('s'+str(r['s'])+'-dim'+str(r['dimension']))
        assert {p.name for p in directory.iterdir()}=={'input.bin','oracle.bin','spectrum-section.bin'}|{backend+suffix+'.bin'for backend in ('cpu','cuda-hybrid')for suffix in ('-work','-scratch')}
        hashes={}
        for p in directory.iterdir():
            digest=hashlib.sha256(p.read_bytes()).hexdigest()
            assert p.stat().st_size==r['elements']*r['width']+(53 if p.name=='spectrum-section.bin'else 0)
            if p.name.endswith('-work.bin'):assert digest==r['samples'][0]['output_sha256']
            record['payloads'][str(p)]=dict(bytes=p.stat().st_size,sha256=digest)
            hashes[p.name]=digest
        assert hashes['oracle.bin']==hashes['cpu-work.bin']==hashes['cuda-hybrid-work.bin']
    assert (out/'cpu.pprof').stat().st_size>0
    run('profile',[go,'tool','pprof','-top','-nodecount=25',binary,out/'cpu.pprof'],source,60)
    record['scope']='2^18-point s16/s18 subdomains: file FFT, read-only unaligned spectrum-section product, inverse; CPU and explicit CPU-local/CUDA-window-vector-product hybrid match independent scalar sparse polynomial convolution. Profiled warm HPC filesystem, no complete PIR encoding, cache authenticity, full s18 runtime or laptop/SSD baseline.'


if __name__=='__main__':BASE['main'](workload)
