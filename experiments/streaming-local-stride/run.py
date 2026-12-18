#!/usr/bin/env python3
"""Bounded local sparse row band at actual s17/s18 compact matrix spacing."""
import hashlib
import json
from pathlib import Path
import runpy
import shutil
import subprocess

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
BASE=runpy.run_path(str(ROOT/'experiments/streaming-batch-cpu/run.py'))
BASE['main'].__globals__.update(HERE=HERE,BUDGET=dict(BASE['BUDGET'],cpus=4))
NUMERICAL='TestStreamingStridedLocalProfile'
CHECKS='^TestStreamingStridedLocalCPU$'
BINARY='local-stride.test'


def verify(rows):
    assert len(rows)==4
    for r,(s,mode)in zip(rows,((s,m)for s in (17,18)for m in ('warm','advised-eviction'))):
        assert r['s']==s and r['mode']==mode and r['edge']==2048
        assert r['stride_slots']==1<<s and r['stride_bytes']==(1<<s)*5
        assert r['sparse_extent_bytes']==2048*(1<<s)*5<=int(2.5*(1<<30))
        assert r['active_bytes']==2*2048*2048*5 and r['tile_bytes']==2*2048*2048*8 and r['staging_bytes']==2048*5
        assert [x['inverse']for x in r['samples']]==[False,True]
        for x in r['samples']:
            assert all(x[k]>0 for k in ('read_seconds','layout_seconds','write_seconds','flush_seconds'))
            assert x['coordinates_match'] and x['read_calls']==x['write_calls']==4096
            assert x['read_bytes']==x['write_bytes']==r['active_bytes']
            assert x['advice_errno']>=0
    return rows


def workload(run,source,cache,out,record,env,go):
    env.update(CGO_ENABLED='0',GOMAXPROCS='4')
    record['filesystem']=subprocess.check_output(['stat','-f','-c','%T',env['TMPDIR']],text=True,timeout=10).strip()
    run('mounts',['df','-T',cache,env['TMPDIR']],source,15)
    if record['filesystem']in ('nfs','nfs4'):
        record['skipped']='No local scratch filesystem';record['cases']=[];return
    assert shutil.disk_usage(env['TMPDIR']).free>int(3.5*(1<<30))
    binary=cache/BINARY
    run('build',[go,'test','-c','-o',binary,'./encoding/liftrs-shared'],source,180)
    run('ordinary-checks',[binary,'-test.run='+CHECKS,'-test.timeout=20s'],source,30)
    run('cpu-hardware',['lscpu'],source,15)
    data=Path(env['TMPDIR'])/'strided-data';data.mkdir()
    active=cache/'active';active.mkdir()
    env.update(PIR_STREAM_FFT_OUT=str(out),PIR_STREAM_FFT_CACHE=str(data),PIR_STREAM_ACTIVE_CACHE=str(active))
    run('stride',[binary,'-test.run=^'+NUMERICAL+'$','-test.timeout=300s',
        '-test.cpuprofile='+str(out/'cpu.pprof')],source,315)
    record['cases']=verify(json.loads((out/'cases.json').read_text()))
    record['binary']=dict(path=str(binary),sha256=hashlib.sha256(binary.read_bytes()).hexdigest())
    record['payloads']={}
    for p in active.iterdir():
        with p.open('rb') as f:digest=hashlib.file_digest(f,'sha256').hexdigest()
        record['payloads'][str(p)]=dict(bytes=p.stat().st_size,sha256=digest)
    run('profile',[go,'tool','pprof','-top','-nodecount=30',binary,out/'cpu.pprof'],source,60)
    record['scope']=('Shared host-only compact tile-pair transfer at true s17/s18 row spacing. '
        'Same-band side-by-side synthetic layout,not two full-domain row bands. Warm and own-file '
        'DONTNEED advice;no cold-device guarantee. Full active-coordinate/inverse checks,read/layout/'
        'write/fsync clocks. One2.5GiB maximum sparse scratch band reused only after active '
        'payload capture;160MiB active payloads and regeneration recipes retained. No full matrix,'
        'GPU arithmetic/consumer/full-encoding calibration or production algorithm change.')


if __name__=='__main__':BASE['main'](workload)
