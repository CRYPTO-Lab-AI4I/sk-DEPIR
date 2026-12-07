#!/usr/bin/env python3
"""Compare existing bounded tile, transpose and fused-Taylor schedules."""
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
    expected=[(tile,fused,s)for tile,fused in ((8192,3),(65536,6),(262144,8))for s in (16,18)]
    assert [(r['tile_words'],r['fused_levels'],r['s'])for r in rows]==expected
    for tile,fused in ((8192,3),(65536,6),(262144,8)):
        group=[r for r in rows if r['tile_words']==tile]
        FFT['verify'](group,((16,20),(18,20)),{(s,20):(tile,fused)for s in (16,18)})
        for r in group:
            assert r['taylor_read_mode']=='packed' and r['taylor_scratch_bytes']==0
            assert r['transpose_edge']=={8192:64,65536:128,262144:256}[tile]
    for s in (16,18):
        group=[r for r in rows if r['s']==s]
        for old,new in zip(group,group[1:]):
            for k in ('input_sha256','forward_sha256','elements','width'):
                assert old[k]==new[k]
            for a,b in zip(old['samples'],new['samples']):
                assert (a['backend'],a['inverse'],a['output_sha256'])==(b['backend'],b['inverse'],b['output_sha256'])
                assert b['read_calls']<a['read_calls'] and b['write_calls']<a['write_calls']
                assert b['read_bytes']<a['read_bytes'] and b['write_bytes']<a['write_bytes']
                if a['backend']=='cuda-hybrid':
                    assert b['gpu_tile_calls']<a['gpu_tile_calls']
                    assert b['gpu_H2D_payload_bytes']<a['gpu_H2D_payload_bytes']
    return rows


def workload(run,source,cache,out,record,env,go):
    assert shutil.which('nvcc')
    env['GOMAXPROCS']='4'
    library=cache/'libliftrs-cuda.so';binary=cache/'tile-schedule.test'
    run('cuda-build',['nvcc','-std=c++17','-O3','-lineinfo','-arch=sm_90','-shared','-Xcompiler=-fPIC,-pthread','encoding/liftrs-cuda/matrix.cu','encoding/liftrs-cuda/preparation.cu','-o',library],source,180)
    run('build',[go,'test','-tags','liftrs_cpp,liftrs_cuda','-c','-o',binary,'./encoding/liftrs-shared'],source,420)
    run('filesystem',['df','-T',cache],source,15)
    data=cache/'data';data.mkdir()
    env.update(PIR_STREAM_FFT_OUT=str(out),PIR_STREAM_FFT_CACHE=str(data),PIR_GPU_PREPARATION_LIBRARY=str(library),LIFTRS_CPU_PROGRESS='1',LIFTRS_GPU_TAYLOR_PROGRESS='bounded')
    run('schedule',[binary,'-test.run=^TestStreamingTileScheduleComparison$','-test.v','-test.timeout=600s','-test.cpuprofile='+str(out/'cpu.pprof')],source,615)
    record['cases']=verify(json.loads((out/'cases.json').read_text()))
    record['payloads']={}
    for row in record['cases']:
        directory=data/('tile'+str(row['tile_words'])+'-fused'+str(row['fused_levels']))/('s'+str(row['s'])+'-dim'+str(row['dimension']))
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
    record['scope']='Profiled warm HPC NFS coupled tile/transpose/fusion schedule comparison on2^20-point s16/s18 subdomains, CPU and explicit hybrid. Larger bounded memory amortizes file/GPU calls and avoids intermediate Taylor work. Not full encoding/laptop/SSD baseline, isolated knob effect or default selection.'


if __name__=='__main__':BASE['main'](workload)
