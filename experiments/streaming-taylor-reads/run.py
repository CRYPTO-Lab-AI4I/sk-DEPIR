#!/usr/bin/env python3
"""Compare unchanged packed snapshots with coalesced active-source file reads."""
import hashlib
import json
from pathlib import Path
import runpy
import shutil

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
BASE=runpy.run_path(str(ROOT/'experiments/streaming-batch-cpu/run.py'))
FFT=runpy.run_path(str(ROOT/'experiments/streaming-file-fft/run.py'))
GLOBALS=BASE['main'].__globals__
GLOBALS['HERE']=HERE
GLOBALS['BUDGET']=dict(BASE['BUDGET'],cpus=4,GPUs=1)


def verify(rows):
    assert [(r['taylor_read_mode'],r['s'])for r in rows]==[(m,s)for m in ('packed','coalesced')for s in (16,18)]
    for mode in ('packed','coalesced'):
        group=[r for r in rows if r['taylor_read_mode']==mode]
        FFT['verify'](group,((16,20),(18,20)))
        for r in group:
            assert r['taylor_scratch_bytes']==(r['tile_words']*r['width']if mode=='coalesced'else 0)
    for s in (16,18):
        a,b=[r for r in rows if r['s']==s]
        for key in ('input_sha256','forward_sha256','elements','width','tile_words','fused_levels'):
            assert a[key]==b[key]
        for old,new in zip(a['samples'],b['samples']):
            for key in ('backend','inverse','output_sha256','write_calls','write_bytes','owned_device_bytes','gpu_tile_calls','gpu_H2D_payload_bytes','gpu_D2H_payload_bytes'):
                assert old[key]==new[key]
            assert new['read_calls']<old['read_calls'] and new['read_bytes']<old['read_bytes']
    return rows


def workload(run,source,cache,out,record,env,go):
    assert shutil.which('nvcc')
    env['GOMAXPROCS']='4'
    library=cache/'libliftrs-cuda.so';binary=cache/'taylor-reads.test'
    run('cuda-build',['nvcc','-std=c++17','-O3','-lineinfo','-arch=sm_90','-shared','-Xcompiler=-fPIC,-pthread','encoding/liftrs-cuda/matrix.cu','encoding/liftrs-cuda/preparation.cu','-o',library],source,180)
    run('build',[go,'test','-tags','liftrs_cpp,liftrs_cuda','-c','-o',binary,'./encoding/liftrs-shared'],source,420)
    run('filesystem',['df','-T',cache],source,15)
    data=cache/'data';data.mkdir()
    env.update(PIR_STREAM_FFT_OUT=str(out),PIR_STREAM_FFT_CACHE=str(data),PIR_GPU_PREPARATION_LIBRARY=str(library),LIFTRS_CPU_PROGRESS='1',LIFTRS_GPU_TAYLOR_PROGRESS='bounded')
    run('reads',[binary,'-test.run=^TestStreamingTaylorReadsComparison$','-test.v','-test.timeout=600s','-test.cpuprofile='+str(out/'cpu.pprof')],source,615)
    record['cases']=verify(json.loads((out/'cases.json').read_text()))
    record['payloads']={}
    for row in record['cases']:
        directory=data/row['taylor_read_mode']/('s'+str(row['s'])+'-dim'+str(row['dimension']))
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
    record['scope']='Profiled warm HPC NFS matched packed/coalesced Taylor source reads on2^20-point s16/s18 subdomains, CPU and explicit hybrid. Same snapshots/arithmetic/GPU transfers; extra staging/copy. Not full encoding, laptop/SSD baseline or default selection.'


if __name__=='__main__':BASE['main'](workload)
