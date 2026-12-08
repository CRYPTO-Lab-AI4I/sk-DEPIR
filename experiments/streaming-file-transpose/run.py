#!/usr/bin/env python3
"""Bounded byte-preserving file transpose; reuse existing CPU guard runner."""
import hashlib
import json
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
BASE=runpy.run_path(str(ROOT/'experiments/streaming-batch-cpu/run.py'))
GLOBALS=BASE['main'].__globals__
GLOBALS['HERE']=HERE
GLOBALS['BUDGET']=dict(BASE['BUDGET'],cpus=4)


def verify(rows):
    assert len(rows)==2 and [r['width']for r in rows]==[4,8]
    for r in rows:
        assert (r['rows'],r['columns'])==(2048,4096)
        assert r['bytes']==r['rows']*r['columns']*r['width']
        samples=r['samples']
        assert len(samples)==4 and {(s['mode'],s['repeat'])for s in samples}=={(m,k)for m in ('small','batched')for k in (0,1)}
        assert len({s['output_sha256']for s in samples})==1
        for s in samples:
            edge=256 if s['mode']=='small'else 2048
            assert s['tile_rows']==s['tile_columns']==edge
            assert s['buffer_bytes']==2*edge*edge*r['width']<=64<<20
            assert s['read_calls']==(r['rows']*((r['columns']+edge-1)//edge) if edge<r['columns']else (r['rows']+edge-1)//edge)
            assert s['write_calls']==(r['columns']*((r['rows']+edge-1)//edge) if edge<r['rows']else (r['columns']+edge-1)//edge)
            assert s['read_bytes']==s['write_bytes']==r['bytes'] and s['coordinates_verified']
            assert s['total_seconds']>0 and s['layout_seconds']>0
            assert s['total_seconds']>=sum(s[k]for k in ('read_seconds','layout_seconds','write_seconds','sync_seconds'))
    return rows


def workload(run,source,cache,out,record,env,go):
    env.update(CGO_ENABLED='0',GOMAXPROCS='4')
    binary=cache/'file-transpose.test'
    run('build',[go,'test','-c','-o',binary,'./encoding/liftrs-shared'],source,420)
    run('filesystem',['df','-T',cache],source,15)
    data=cache/'data';data.mkdir()
    env.update(PIR_STREAM_TRANSPOSE_OUT=str(out),PIR_STREAM_TRANSPOSE_CACHE=str(data))
    run('transpose',[binary,'-test.run=^TestStreamingTransposeFiles$','-test.v','-test.timeout=600s','-test.cpuprofile='+str(out/'cpu.pprof')],source,615)
    record['cases']=verify(json.loads((out/'cases.json').read_text()))
    record['payloads']={}
    for row in record['cases']:
        directory=data/('width'+str(row['width']))
        assert {p.name for p in directory.iterdir()}=={'input.bin'}|{s['mode']+'-'+str(s['repeat'])+'.bin'for s in row['samples']}
        for p in directory.iterdir():
            digest=hashlib.sha256(p.read_bytes()).hexdigest()
            assert p.stat().st_size==row['bytes']
            assert digest==(row['input_sha256']if p.name=='input.bin'else row['samples'][0]['output_sha256'])
            record['payloads'][str(p)]=dict(bytes=p.stat().st_size,sha256=digest)
    assert (out/'cpu.pprof').stat().st_size>0
    run('profile',[go,'tool','pprof','-top','-nodecount=20',binary,out/'cpu.pprof'],source,60)
    record['scope']='Byte-preserving out-of-place transpose on2048x4096 slots at4/8-byte widths. Two reversed-order repeats, full file I/O/layout/fsync, direct independent coordinate readback. Warm HPC filesystem, no full s16/s18 transform/encoding/GPU or local SSD/laptop projection.'


if __name__=='__main__':BASE['main'](workload)
