#!/usr/bin/env python3
"""Validate packed-message input through genuine CPU/hybrid packed output."""
import json
from pathlib import Path
import runpy
import shutil

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
BASE=runpy.run_path(str(ROOT/'experiments/streaming-batch-cpu/run.py'))
CANONICAL=runpy.run_path(str(ROOT/'experiments/streaming-canonical-output/run.py'))
GLOBALS=BASE['main'].__globals__
GLOBALS['HERE']=HERE
GLOBALS['BUDGET']=dict(BASE['BUDGET'],cpus=4,GPUs=1)


def verify(rows):
    CANONICAL['verify_genuine'](rows)
    for r in rows:
        assert r['packed_input'] is True
        assert r['input_bytes']==(r['k']*r['s']+7)//8
        assert r['input_staging_bytes']==(min(r['k'],256)*r['s']+7)//8+1
        for s in r['samples']:
            assert s['packed_input_read_calls']==(r['k']+255)//256
            assert s['packed_input_read_bytes']==r['input_bytes']
    return rows


def workload(run,source,cache,out,record,env,go):
    assert shutil.which('nvcc')
    env['GOMAXPROCS']='4'
    library=cache/'libliftrs-cuda.so';binary=cache/'packed-input.test'
    run('cuda-build',['nvcc','-std=c++17','-O3','-lineinfo','-arch=sm_90','-shared','-Xcompiler=-fPIC,-pthread','encoding/liftrs-cuda/matrix.cu','encoding/liftrs-cuda/preparation.cu','-o',library],source,180)
    run('build',[go,'test','-tags','liftrs_cpp,liftrs_cuda','-c','-o',binary,'./encoding/liftrs-shared'],source,420)
    run('filesystem',['df','-T',cache],source,15)
    data=cache/'data';data.mkdir()
    env.update(PIR_STREAM_OUTPUT_OUT=str(out),PIR_STREAM_OUTPUT_CACHE=str(data),PIR_GPU_PREPARATION_LIBRARY=str(library),LIFTRS_CPU_PROGRESS='1',LIFTRS_GPU_TAYLOR_PROGRESS='bounded')
    run('packed',[binary,'-test.run=^TestStreamingPackedInputIntegration$','-test.v','-test.timeout=600s','-test.cpuprofile='+str(out/'cpu.pprof')],source,615)
    record['cases']=verify(json.loads((out/'cases.json').read_text()))
    record['payloads']={}
    CANONICAL['collect_genuine_payloads'](record['cases'],data,record,packed_input=True)
    assert (out/'cpu.pprof').stat().st_size>0
    run('profile',[go,'tool','pprof','-top','-nodecount=25',binary,out/'cpu.pprof'],source,60)
    record['scope']='True s4/s6 t4 verified local code and packed-message input through shared CPU/hybrid coefficient pipeline and both canonical s-bit output modes. Independent scalar codeword/bit oracle, bounded decoder; no expanded production input. Test raw fixtures retained separately. Not full s18/remote/restart/default or laptop/SSD performance.'


if __name__=='__main__':BASE['main'](workload)
