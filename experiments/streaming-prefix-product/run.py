#!/usr/bin/env python3
"""Two-file streamed prefix product and promotion, CPU and explicit hybrid."""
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
        assert (r['k'],r['prefix_elements'],r['full_elements'])==(8193,32768,262144)
        assert r['width']==width and r['tile_words']==4096
        assert r['host_storage_peak_bytes']==4*4096*width
        samples=r['samples']
        assert len(samples)==2 and {s['backend']for s in samples}=={'cpu','cuda-hybrid'}
        assert len({s['output_sha256']for s in samples})==1
        for s in samples:
            assert s['oracle_matches'] and s['total_seconds']>=s['pointwise_seconds']>0
            assert s['work_bytes']==s['scratch_bytes']==r['full_elements']*width
            assert s['read_calls']>0 and s['write_calls']>0
            assert s['read_bytes']>=2*r['prefix_elements']*width and s['write_bytes']>=r['full_elements']*width
            assert 0<=s['owned_device_bytes']<=512<<20
            if s['backend']=='cpu':assert s['gpu_H2D_payload_bytes']==s['gpu_D2H_payload_bytes']==s['gpu_tile_calls']==s['owned_device_bytes']==0
            else:
                assert s['owned_device_bytes']>0 and s['gpu_tile_calls']>0
                assert s.get('gpu_taylor_source_return_bytes_saved',0)>=0
                assert s['gpu_H2D_payload_bytes']-s['gpu_D2H_payload_bytes']==r['prefix_elements']*width+s.get('gpu_taylor_source_return_bytes_saved',0)
        for k in ('read_calls','write_calls','read_bytes','write_bytes'):
            assert samples[0][k]==samples[1][k]
    return rows


def workload(run,source,cache,out,record,env,go):
    assert shutil.which('nvcc')
    env['GOMAXPROCS']='4'
    library=cache/'libliftrs-cuda.so';binary=cache/'prefix.test'
    run('cuda-build',['nvcc','-std=c++17','-O3','-lineinfo','-arch=sm_90','-shared','-Xcompiler=-fPIC,-pthread','encoding/liftrs-cuda/matrix.cu','encoding/liftrs-cuda/preparation.cu','-o',library],source,180)
    run('build',[go,'test','-tags','liftrs_cpp,liftrs_cuda','-c','-o',binary,'./encoding/liftrs-shared'],source,420)
    run('filesystem',['df','-T',cache],source,15)
    data=cache/'data';data.mkdir()
    env.update(PIR_STREAM_PREFIX_OUT=str(out),PIR_STREAM_PREFIX_CACHE=str(data),PIR_GPU_PREPARATION_LIBRARY=str(library),LIFTRS_CPU_PROGRESS='1',LIFTRS_GPU_TAYLOR_PROGRESS='bounded')
    run('prefix',[binary,'-test.run=^TestStreamingPrefixIntegration$','-test.v','-test.timeout=600s','-test.cpuprofile='+str(out/'cpu.pprof')],source,615)
    record['cases']=verify(json.loads((out/'cases.json').read_text()))
    record['payloads']={}
    for r in record['cases']:
        directory=data/('s'+str(r['s']))
        assert {p.name for p in directory.iterdir()}=={'P.bin','message.bin','oracle.bin'}|{backend+suffix+'.bin'for backend in ('cpu','cuda-hybrid')for suffix in ('-work','-scratch')}
        hashes={}
        for p in directory.iterdir():
            digest=hashlib.sha256(p.read_bytes()).hexdigest()
            expected=r['k']*4 if p.name in ('P.bin','message.bin')else r['full_elements']*r['width']
            assert p.stat().st_size==expected
            if p.name.endswith('-work.bin'):assert digest==r['samples'][0]['output_sha256']
            hashes[p.name]=digest;record['payloads'][str(p)]=dict(bytes=p.stat().st_size,sha256=digest)
        assert hashes['oracle.bin']==hashes['cpu-work.bin']==hashes['cuda-hybrid-work.bin']
    assert (out/'cpu.pprof').stat().st_size>0
    run('profile',[go,'tool','pprof','-top','-nodecount=25',binary,out/'cpu.pprof'],source,60)
    record['scope']='Streamed base uint32 P/message, two sibling prefix file regions, odd-dimension2^15 FFTs/product/inverse, first8193 coefficients promoted to zero-padded2^18 work file. CPU and explicit hybrid, independent scalar truncated convolution; not packed input, authenticated code loader, full encoding or laptop/SSD ETA.'


if __name__=='__main__':BASE['main'](workload)
