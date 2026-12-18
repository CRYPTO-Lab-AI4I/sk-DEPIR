#!/usr/bin/env python3
"""Bounded shared in-place transpose storage/conversion clocks;zero GPU use."""
import hashlib
import json
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
BASE=runpy.run_path(str(ROOT/'experiments/streaming-batch-cpu/run.py'))
BASE['main'].__globals__.update(HERE=HERE,BUDGET=dict(BASE['BUDGET'],cpus=4))
CHECKS='^TestStreaming(TransposeStorageCPU|SquareSlots|DiskReuseTranspose|FileTranspose.*)$'


def verify(rows):
    expected=[(a,b,edge,bits,percent)for a,b in ((4096,4096),(2048,4096))
              for edge in (256,min(a,b)//2)for bits in (0,36)for percent in (0,16)]
    assert len(rows)==len(expected)==16
    for r,key in zip(rows,expected):
        a,b,edge,bits,percent=key
        assert (r['rows'],r['columns'],r['edge'],r['field_bits'],r['cache_percent'])==key
        assert r['stored_bytes']==a*b*(5 if bits else 8)
        assert r['tile_buffer_bytes']==2*edge*edge*8
        samples=r['samples'];assert len(samples)==4
        assert {(s['observed'],s['inverse'])for s in samples}=={(v,i)for v in (False,True)for i in (False,True)}
        for s in samples:
            assert s['seconds']>0 and s['flush_seconds']>0 and s['persisted_coordinates_match']
            stat=s['stats'];passes=1 if a==b else 2
            assert stat['ReadBytes']==stat['WriteBytes']==passes*r['stored_bytes']
            assert stat['ReadCalls']==stat['WriteCalls']==a*b//edge+(2*min(a,b) if a!=b else 0)
            if s['observed']:
                assert all(stat[k]>0 for k in ('Read','Layout','Write'))
                assert sum(stat[k]for k in ('Read','Layout','Write'))/1e9<=s['seconds']+1e-6
            else:
                assert all(stat[k]==0 for k in ('Read','Layout','Write'))
            if percent:
                assert s['resident']['ResidentBytes']==r['stored_bytes']*percent//100
        for inverse in (False,True):
            a0,b0=[s['stats']for s in samples if s['inverse']==inverse]
            for k in ('ReadCalls','WriteCalls','ReadBytes','WriteBytes','Tiles'):assert a0[k]==b0[k]
    return rows


def workload(run,source,cache,out,record,env,go):
    env.update(CGO_ENABLED='0',GOMAXPROCS='4')
    binary=cache/'transpose-storage.test'
    run('build',[go,'test','-c','-o',binary,'./encoding/liftrs-shared'],source,180)
    run('ordinary-checks',[binary,'-test.run='+CHECKS,'-test.timeout=20s'],source,30)
    run('cpu-hardware',['lscpu'],source,15)
    run('filesystem',['df','-T',cache],source,15)
    data=cache/'data';data.mkdir()
    env.update(PIR_STREAM_FFT_OUT=str(out),PIR_STREAM_FFT_CACHE=str(data))
    run('storage',[binary,'-test.run=^TestStreamingTransposeStorageProfile$','-test.timeout=600s',
        '-test.cpuprofile='+str(out/'cpu.pprof')],source,615)
    record['cases']=verify(json.loads((out/'cases.json').read_text()))
    record['binary']=dict(path=str(binary),sha256=hashlib.sha256(binary.read_bytes()).hexdigest())
    record['payloads']={}
    for p in data.iterdir():
        with p.open('rb') as f:digest=hashlib.file_digest(f,'sha256').hexdigest()
        record['payloads'][str(p)]=dict(bytes=p.stat().st_size,sha256=digest)
    run('profile',[go,'tool','pprof','-top','-nodecount=30',binary,out/'cpu.pprof'],source,60)
    record['scope']=('Shared host-only transpose,16 storage/tile/cache shapes and64 forward/inverse '
        'observed/unobserved passes. Exact persisted coordinate and I/O controls;read/write include '
        'conversion/allocation/warm backing I/O,layout isolated,flush/fsync separate. '
        'Zero GPUs;no arithmetic algorithm/production-clock/default change. CPU/GPU integration '
        'already validated97090;no new numerical backend or full encoding speedup.')


if __name__=='__main__':BASE['main'](workload)
