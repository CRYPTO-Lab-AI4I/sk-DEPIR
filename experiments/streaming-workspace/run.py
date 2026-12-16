#!/usr/bin/env python3
"""CPU/GPU coefficient-stage comparison of transform and persistent caches."""
import hashlib
import json
from pathlib import Path
import runpy
import shutil

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
BASE=runpy.run_path(str(ROOT/'experiments/streaming-coefficient-profile/run.py'))['BASE']
BASE['main'].__globals__['HERE']=HERE
EXPECTED=('file','transform-partial','pipeline-partial','transform-full','pipeline-full')
SOURCE=ROOT/'experiments/streaming-runtime-model/runs/model-01/results.json'
NUMERICAL='TestStreamingWorkspaceCoefficientProfile'
QUICK='^TestStreaming(Workspace(Views|Admission|FlushFailure|PrefixReference)|Resident(Extent|Failures|FlushError|Admission|PackedRegion)|PublicRecovery)$'
RACE='^TestStreaming(Workspace(Views|FlushFailure)|Resident(Extent|Failures|FlushError|PackedRegion))$'


def verify(rows):
    assert len(rows)==10
    reference={}
    for row,(name,backend) in zip(rows,[(n,b)for n in EXPECTED for b in ('cpu','cuda')]):
        assert (row['case'],row['backend'])==(name,backend)
        assert row['seconds']>0 and row['setup_seconds']>0
        p,stats=row['plan'],row['stats']
        assert p['Options']['Workers']==4 and p['Header']['Spec']['FieldDegree']==10
        assert len(stats['Transforms'])==5
        assert p['EncodingHostBytes']+p['ManagedHostReserveBytes']<=32<<20
        assert row['owned_device_bytes']<=512<<20
        if backend=='cpu':assert row['owned_device_bytes']==0
        if name=='file':reference[backend]=row
        old=reference[backend]
        for key in ('coefficient_sha256','output_sha256','owned_device_bytes'):assert row[key]==old[key],key
        for key in ('ReadCalls','WriteCalls','ReadBytes','WriteBytes'):assert stats[key]==old['stats'][key],key
        if name.startswith('pipeline'):
            r=stats['Resident'];capacity=(1<<20)if name.endswith('partial')else(3<<20)
            assert p['ResidentPoolBytes']==r['ResidentBytes']==r['FlushBytes']==capacity
            assert r['LoadBytes']==0 and r['CachedReadBytes']>0 and r['CachedWriteBytes']>0
            if name.endswith('full'):assert r['ReadBytes']==0 and r['WriteBytes']==3<<20
        elif name.startswith('transform'):
            r=stats['Resident'];assert r['LoadBytes']>0 and r['FlushBytes']>0
        else:assert 'Resident'not in stats
    assert len({x['coefficient_sha256']for x in rows})==1
    assert len({x['output_sha256']for x in rows})==1
    return rows


def workload(run,source,cache,out,record,env,go):
    old=json.loads(SOURCE.read_text());assert old['status']=='passed' and old['job_id']=='95580'
    data=cache/'inputs';data.mkdir()
    paths={}
    for name in ('online.bin','message-packed.bin'):
        original=Path(old['cache'])/'data'/name
        seal=old['payloads'][str(original)]
        with original.open('rb') as stream:assert hashlib.file_digest(stream,'sha256').hexdigest()==seal['sha256']
        target=data/name;shutil.copyfile(original,target)
        paths[name]=str(target)
    record['reference_source']=dict(results=str(SOURCE),sha256=hashlib.sha256(SOURCE.read_bytes()).hexdigest(),output_sha256=old['fixture']['output_sha256'])
    manifest=out/'inputs.json';manifest.write_text(json.dumps(dict(CodePath=paths['online.bin'],MessagePath=paths['message-packed.bin'],CodeSHA256=old['fixture']['code_sha256'],OutputSHA256=old['fixture']['output_sha256']),indent=2)+'\n')
    env['GOMAXPROCS']='4'
    library,binary=cache/'libliftrs-cuda.so',cache/'workspace.test'
    run('cuda-build',['nvcc','-std=c++17','-O3','-lineinfo','-arch=sm_90','-shared','-Xcompiler=-fPIC,-pthread','encoding/liftrs-cuda/matrix.cu','encoding/liftrs-cuda/preparation.cu','-o',library],source,180)
    run('build',[go,'test','-tags','liftrs_cpp,liftrs_cuda','-c','-o',binary,'./encoding/liftrs-shared'],source,420)
    record['library']=dict(path=str(library),bytes=library.stat().st_size,sha256=hashlib.sha256(library.read_bytes()).hexdigest())
    env.update(PIR_GPU_PREPARATION_LIBRARY=str(library),LIFTRS_CPU_PROGRESS='1',LIFTRS_GPU_TAYLOR_PROGRESS='bounded')
    # Neither selector matches the saved-data replay tests or timed profile.
    checks=QUICK
    run('ordinary-and-numeric-checks',[binary,'-test.run='+checks,'-test.v','-test.timeout=120s'],source,135)
    run('race-checks',[go,'test','-race','./encoding/liftrs-shared','-run',RACE,'-count=1','-timeout=60s'],source,240)
    env.update(PIR_WORKSPACE_MANIFEST=str(manifest),PIR_WORKSPACE_OUT=str(out),PIR_WORKSPACE_CACHE=str(cache/'data'))
    (cache/'data').mkdir()
    run('coefficients',[binary,'-test.run=^'+NUMERICAL+'$','-test.v','-test.timeout=600s','-test.cpuprofile='+str(out/'cpu.pprof')],source,615)
    record['cases']=verify(json.loads((out/'cases.json').read_text()))
    run('profile',[go,'tool','pprof','-top','-nodecount=30',binary,out/'cpu.pprof'],source,60)
    record['payloads']={}
    for parent in (data,cache/'data'):
        for p in parent.rglob('*'):
            if p.is_file():
                with p.open('rb') as stream:digest=hashlib.file_digest(stream,'sha256').hexdigest()
                record['payloads'][str(p)]=dict(bytes=p.stat().st_size,sha256=digest)
    record['scope']='Coefficient-stage CPU/GPU microbenchmarks on retained genuine s10 code/input,zero/partial/full transform versus persistent workspace cache. Setup and canonical-oracle validation outside timer;preparation,five FFTs,two products,promotion,final flush/fsync inside. Independent s4/s18 prefix-convolution and focused race checks. No full-size encoding,performance model/default promotion or disk-capacity saving.'


if __name__=='__main__':BASE['main'](workload)
