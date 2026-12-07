#!/usr/bin/env python3
"""Matched dense file-fed CPU/CUDA tiles through the shared guarded controller."""
import hashlib
import json
from pathlib import Path
import runpy
import shutil

ROOT=Path(__file__).resolve().parents[2]
HERE=Path(__file__).resolve().parent
BASE=runpy.run_path(str(ROOT/'experiments/streaming-batch-cpu/run.py'))
GLOBALS=BASE['main'].__globals__
GLOBALS['HERE']=HERE
GLOBALS['BUDGET']=dict(BASE['BUDGET'],GPUs=1)


def verify(rows):
    assert len(rows)==2 and [r['s']for r in rows]==[16,18]
    for r in rows:
        assert r['vectors']==32 and r['workers']==8 and r['vector_length']==1<<r['s']
        width=4 if r['s']==16 else 8
        assert r['tile_bytes']==32*(1<<r['s'])*width
        assert r['scratch_bytes']==8*(1<<r['s'])*8
        samples=r['samples']
        if len(samples)==8:
            assert {(s['backend'],s['repeat'],s['layout'])for s in samples}=={(backend,repeat,layout)for backend in ('cpu','cuda')for repeat in (0,1)for layout in ('scalar','blocked')}
            assert all(s['backend_call_seconds']>0 and s['layout_overhead_seconds']>=0 for s in samples)
        else:
            assert len(samples)==4
            assert {(s['backend'],s['repeat'])for s in samples}=={('cpu',0),('cpu',1),('cuda',0),('cuda',1)}
        assert len({s['output_sha256']for s in samples})==1
        for s in samples:
            assert s['owned_device_bytes']<=512<<20
            assert s['total_seconds']>0 and s['layout_operation_seconds']>0
            assert abs(s['total_seconds']-sum(s[k]for k in ('read_decode_seconds','layout_operation_seconds','pack_write_sync_seconds')))<.1
    return rows


def workload(run,source,cache,out,record,env,go):
    assert shutil.which('nvcc')
    library=cache/'libliftrs-cuda.so';binary=cache/'file-tiles.test'
    run('cuda-build',['nvcc','-std=c++17','-O3','-lineinfo','-arch=sm_90','-shared','-Xcompiler=-fPIC,-pthread','encoding/liftrs-cuda/matrix.cu','encoding/liftrs-cuda/preparation.cu','-o',library],source,180)
    run('build',[go,'test','-tags','liftrs_cpp,liftrs_cuda','-c','-o',binary,'./encoding/liftrs-shared'],source,180)
    run('filesystem',['df','-T',cache],source,15)
    data=cache/'data';data.mkdir()
    env.update(PIR_STREAM_TILE_COMPARE_LAYOUT='1',PIR_STREAM_TILE_OUT=str(out),PIR_STREAM_TILE_CACHE=str(data),PIR_GPU_PREPARATION_LIBRARY=str(library),LIFTRS_CPU_PROGRESS='1')
    run('tiles',[binary,'-test.run=^TestStreamingDenseFileTiles$','-test.v','-test.timeout=600s','-test.cpuprofile='+str(out/'cpu.pprof')],source,615)
    record['cases']=verify(json.loads((out/'dense-tiles.json').read_text()))
    assert (out/'cpu.pprof').stat().st_size>0
    record['payloads']={}
    for row in record['cases']:
        directory=data/('s'+str(row['s']))
        expected_names={'input.bin'}
        for sample in row['samples']:
            prefix=(sample['layout']+'-')if 'layout'in sample else ''
            expected_names.add(prefix+sample['backend']+'-'+str(sample['repeat'])+'.bin')
        assert {p.name for p in directory.glob('*.bin')}==expected_names
        for p in directory.glob('*.bin'):
            digest=hashlib.sha256(p.read_bytes()).hexdigest()
            expected=row['input_sha256']if p.name=='input.bin'else row['samples'][0]['output_sha256']
            assert digest==expected
            record['payloads'][str(p)]=dict(bytes=p.stat().st_size,sha256=digest)
    run('profile',[go,'tool','pprof','-top','-nodecount=20',binary,out/'cpu.pprof'],source,60)
    record['scope']='Matched scalar/blocked layout, same kernels; dense single file-fed row batch with read/decode/layout/CPU-or-CUDA/pack/write/fsync. Warm-source shared HPC filesystem; setup/hashes separate. No full FFT/SSD encoder or consumer-GPU estimate.'


if __name__=='__main__':BASE['main'](workload)
