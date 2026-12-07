#!/usr/bin/env python3
"""Bounded CPU complete-block Taylor fusion; reuse admitted guard/source runner."""
import hashlib
import json
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
BASE=runpy.run_path(str(ROOT/'experiments/streaming-batch-cpu/run.py'))
BASE['main'].__globals__['HERE']=HERE


def verify(rows):
    assert len(rows)==2 and [r['s']for r in rows]==[16,18]
    for row in rows:
        assert row['levels']==4 and row['workers']==8
        assert row['words']==32*(1<<row['s'])
        assert row['tile_bytes']==row['words']*(4 if row['s']==16 else 8)
        assert row['host_payload_bytes']==2*row['tile_bytes']
        samples=row['samples']
        assert len(samples)==4 and {(s['mode'],s['repeat'])for s in samples}=={(m,r)for m in ('per-level','fused')for r in (0,1)}
        assert len({s['output_sha256']for s in samples})==1
        for s in samples:
            assert s['passes']==(4 if s['mode']=='per-level'else 1) and s['inverse_matches']
            assert s['logical_read_bytes']==s['logical_write_bytes']==s['passes']*row['tile_bytes']
            assert s['total_seconds']>0 and s['backend_call_seconds']>0
            assert abs(s['total_seconds']-sum(s[k]for k in ('read_decode_seconds','backend_call_seconds','pack_write_sync_seconds')))<.1
    return rows


def workload(run,source,cache,out,record,env,go):
    binary=cache/'taylor-blocks'
    run('build',[go,'build','-tags','liftrs_cpp','-o',binary,'./experiments/streaming-taylor-blocks'],source,420)
    run('filesystem',['df','-T',cache],source,15)
    data=cache/'data';data.mkdir()
    env['LIFTRS_CPU_PROGRESS']='1'
    run('blocks',[binary,'-cache',data,'-out',out],source,BASE['BUDGET']['worker_seconds'])
    record['cases']=verify(json.loads((out/'cases.json').read_text()))
    record['payloads']={}
    for row in record['cases']:
        directory=data/('s'+str(row['s']))
        assert {p.name for p in directory.iterdir()}=={'input.bin'}|{s['mode']+'-'+str(s['repeat'])+'.bin'for s in row['samples']}
        for p in directory.iterdir():
            digest=hashlib.sha256(p.read_bytes()).hexdigest()
            assert digest==(row['input_sha256']if p.name=='input.bin'else row['samples'][0]['output_sha256'])
            assert p.stat().st_size==row['tile_bytes']
            record['payloads'][str(p)]=dict(bytes=p.stat().st_size,sha256=digest)
    assert (out/'cpu.pprof').stat().st_size>0
    run('profile',[go,'tool','pprof','-top','-nodecount=20',binary,out/'cpu.pprof'],source,60)
    record['scope']='Four lowest Taylor levels only; identical two-buffer complete-block CPU arithmetic, one read/write/fsync per level versus fused. Warm HPC filesystem, no high levels/transposes/FFT/encoding/upload or GPU/laptop extrapolation.'


if __name__=='__main__':BASE['main'](workload)
