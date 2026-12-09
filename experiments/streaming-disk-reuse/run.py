#!/usr/bin/env python3
"""Bounded matched CPU/CUDA storage comparison; reuse the admitted controller."""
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


def verify(data):
    rows=data['transforms']
    assert len(rows)==8
    assert {(r['reuse'],r['s'],r['dimension'])for r in rows}=={(reuse,s,dim)for reuse in (False,True)for s in (16,18)for dim in (10,11)}
    for r in rows:
        assert r['s'] in (16,18) and r['dimension'] in (10,11)
        assert len(r['samples'])==4
        assert {(a['backend'],a['inverse'])for a in r['samples']}=={(b,i)for b in ('cpu','cuda-hybrid')for i in (False,True)}
        for a in r['samples']:
            assert a['oracle_matches'] and 0<=a['owned_device_bytes']<=512<<20
            assert a['output_sha256']==(r['input_sha256']if a['inverse']else r['forward_sha256'])
    enc=data['encodings'];assert len(enc)==4
    for s in (4,6):
        pair=[r for r in enc if r['s']==s];assert len(pair)==2
        assert {r['reuse']for r in pair}=={False,True}
        hashes=set()
        for r in pair:
            assert len(r['samples'])==2
            assert {a['backend']for a in r['samples']}=={'cpu','cuda-hybrid'}
            for a in r['samples']:
                p=a['plan'];h=p['Header'];stats=a['stats'];output=stats['Output']
                assert a['oracle_matches'] and a['output_sha256']==stats['SHA256']==output['SHA256']
                assert 0<=a['owned_device_bytes']<=p['DevicePayloadBytes']<=512<<20
                assert p['WorkspaceBytes']==(8 if r['reuse']else 16)*h['N']
                if r['reuse']:
                    assert 0<output['PeakWorkBytes']<=8*h['N']
                    assert output['PeakWorkAndOutputBytes']<=8*h['N']
                hashes.add(a['output_sha256'])
        assert len(hashes)==1
    return data


def workload(run,source,cache,out,record,env,go):
    assert shutil.which('nvcc')
    env['GOMAXPROCS']='4'
    library=cache/'libliftrs-cuda.so';binary=cache/'disk-reuse.test'
    run('cuda-build',['nvcc','-std=c++17','-O3','-lineinfo','-arch=sm_90','-shared','-Xcompiler=-fPIC,-pthread','encoding/liftrs-cuda/matrix.cu','encoding/liftrs-cuda/preparation.cu','-o',library],source,180)
    run('build',[go,'test','-tags','liftrs_cpp,liftrs_cuda','-c','-o',binary,'./encoding/liftrs-shared'],source,420)
    run('filesystem',['df','-T',cache],source,15)
    data=cache/'data';data.mkdir()
    env.update(PIR_DISK_REUSE_OUT=str(out),PIR_DISK_REUSE_CACHE=str(data),PIR_STREAM_OUTPUT_OUT=str(out),PIR_STREAM_CLIENT_REVISION=record['revision'],PIR_GPU_PREPARATION_LIBRARY=str(library),LIFTRS_CPU_PROGRESS='1',LIFTRS_GPU_TAYLOR_PROGRESS='bounded')
    selected='^TestStreaming(DiskReuse.*|ClientCPU|Canonical.*|PublicCPU|FileFFTCPU|FilePrefixCPU|PublicPlan|PublicRecovery)$'
    run('validation',[binary,'-test.run='+selected,'-test.v','-test.timeout=600s','-test.cpuprofile='+str(out/'cpu.pprof')],source,615)
    record['cases']=verify(json.loads((out/'cases.json').read_text()));record['payloads']={}
    for p in data.rglob('*'):
        if p.is_file():record['payloads'][str(p)]=dict(bytes=p.stat().st_size,sha256=hashlib.sha256(p.read_bytes()).hexdigest())
    assert sum(a['bytes']for a in record['payloads'].values())<256<<20
    assert (out/'cpu.pprof').stat().st_size>0
    record['binary_sha256']=hashlib.sha256(binary.read_bytes()).hexdigest()
    run('profile',[go,'tool','pprof','-top','-nodecount=20',binary,out/'cpu.pprof'],source,60)
    # Ordinary builds and CLI dry-run keep CUDA optional; compilation is shared.
    env['CGO_ENABLED']='0'
    run('ordinary',[go,'test','./encoding/liftrs-shared','./cmd/pir-encode','-run','^Test(Streaming(DiskReuse.*|PublicPlan)|DiskReuseDryRun)$','-count=1','-timeout=90s'],source,180)


if __name__=='__main__':BASE['main'](workload)
