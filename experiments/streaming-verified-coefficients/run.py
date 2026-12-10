#!/usr/bin/env python3
"""Genuine verified-code prefix/full coefficient pipeline on CPU/explicit hybrid."""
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
    assert [r['s']for r in rows]==[4,6]
    for r in rows:
        assert r['t']==4 and r['n']==1<<(2*r['s']) and 2<=r['k']<=r['n']//4
        assert r['prefix_elements']==1<<((2*r['k']-2).bit_length())
        assert r['code_bytes']==25+4*(r['k']+1)+4*r['n']
        assert len(r['code_sha256'])==64 and r['code_verification_seconds']>0
        samples=r['samples']
        assert len(samples)==2 and {s['backend']for s in samples}=={'cpu','cuda-hybrid'}
        assert len({s['output_sha256']for s in samples})==1
        for s in samples:
            assert s['oracle_matches'] and s['total_seconds']>0
            assert s['read_calls']>0 and s['write_calls']>0
            assert s['read_bytes']>=4*r['n'] and s['write_bytes']>=4*r['n']
            assert 0<=s['owned_device_bytes']<=512<<20
            if s['backend']=='cpu':assert s['gpu_H2D_payload_bytes']==s['gpu_D2H_payload_bytes']==s['gpu_tile_calls']==s['owned_device_bytes']==0
            else:
                assert s['owned_device_bytes']>0 and s['gpu_tile_calls']>0
                assert s.get('gpu_taylor_source_return_bytes_saved',0)>=0
                assert s['gpu_H2D_payload_bytes']-s['gpu_D2H_payload_bytes']==4*(r['prefix_elements']+r['n'])+s.get('gpu_taylor_source_return_bytes_saved',0)
        for k in ('read_calls','write_calls','read_bytes','write_bytes'):
            assert samples[0][k]==samples[1][k]
    return rows


def workload(run,source,cache,out,record,env,go):
    assert shutil.which('nvcc')
    env['GOMAXPROCS']='4'
    library=cache/'libliftrs-cuda.so';binary=cache/'coefficients.test'
    run('cuda-build',['nvcc','-std=c++17','-O3','-lineinfo','-arch=sm_90','-shared','-Xcompiler=-fPIC,-pthread','encoding/liftrs-cuda/matrix.cu','encoding/liftrs-cuda/preparation.cu','-o',library],source,180)
    run('build',[go,'test','-tags','liftrs_cpp,liftrs_cuda','-c','-o',binary,'./encoding/liftrs-shared'],source,420)
    run('filesystem',['df','-T',cache],source,15)
    data=cache/'data';data.mkdir()
    env.update(PIR_STREAM_COEFFICIENTS_OUT=str(out),PIR_STREAM_COEFFICIENTS_CACHE=str(data),PIR_GPU_PREPARATION_LIBRARY=str(library),LIFTRS_CPU_PROGRESS='1',LIFTRS_GPU_TAYLOR_PROGRESS='bounded')
    run('coefficients',[binary,'-test.run=^TestStreamingVerifiedCoefficientsIntegration$','-test.v','-test.timeout=600s','-test.cpuprofile='+str(out/'cpu.pprof')],source,615)
    record['cases']=verify(json.loads((out/'cases.json').read_text()))
    record['payloads']={}
    for r in record['cases']:
        directory=data/('s'+str(r['s']))
        assert {p.name for p in directory.iterdir()}=={'online.bin','message.bin','oracle.bin','G.bin'}|{backend+suffix+'.bin'for backend in ('cpu','cuda-hybrid')for suffix in ('-work','-scratch')}
        hashes={}
        for p in directory.iterdir():
            digest=hashlib.sha256(p.read_bytes()).hexdigest()
            if p.name=='online.bin':assert p.stat().st_size==r['code_bytes'] and digest==r['code_sha256']
            elif p.name=='message.bin':assert p.stat().st_size==4*r['k']
            elif p.name=='G.bin':assert 0<p.stat().st_size<=4*r['n']
            else:assert p.stat().st_size==4*r['n']
            if p.name.endswith('-work.bin'):assert digest==r['samples'][0]['output_sha256']
            hashes[p.name]=digest;record['payloads'][str(p)]=dict(bytes=p.stat().st_size,sha256=digest)
        assert hashes['oracle.bin']==hashes['cpu-work.bin']==hashes['cuda-hybrid-work.bin']
    assert (out/'cpu.pprof').stat().st_size>0
    run('profile',[go,'tool','pprof','-top','-nodecount=25',binary,out/'cpu.pprof'],source,60)
    record['scope']='Genuine s4/s6 t4 preprocessing, trusted-digest bounded file verification, streamed P/message/prefix/full coefficient composition. CPU and explicit hybrid versus direct scalar P*M truncation/G*H oracle. Polynomial coefficients only, no canonical codeword/packing/security or full s18 encoding claim; profiled warm HPC filesystem.'


if __name__=='__main__':BASE['main'](workload)
