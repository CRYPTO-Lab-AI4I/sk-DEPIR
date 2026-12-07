#!/usr/bin/env python3
"""Public managed client API, CPU/CUDA fresh runs plus CGO-disabled recovery."""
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


def verify(rows):
    assert [r['Backend']for r in rows]==['cpu','cuda']
    assert len({r['Initial']['SHA256']for r in rows})==1
    for r in rows:
        a,b=r['Initial'],r['Recovery'];p=a['Plan'];h=p['Header']
        assert r['OracleMatches'] and h['Spec']['FieldDegree']==6 and h['K']==589 and h['N']==4096
        assert not a['Recovered'] and b['Recovered']
        assert a['OutputPath']==b['OutputPath'] and a['SHA256']==b['SHA256']==a['Encoding']['SHA256']
        assert a['BackendSetupSeconds']>0 and b['BackendSetupSeconds']==b['BackendOwnedHostBytes']==b['BackendOwnedDeviceBytes']==0
        assert 0<a['BackendOwnedHostBytes']<=p['Options']['BackendHostReserve']
        assert p['EncodingHostBytes']+p['ManagedHostReserveBytes']<=p['Options']['HostBufferLimit']
        assert p['ManagedHostReserveBytes']==1<<20 and p['MetadataDiskBytes']==6*65536
        assert p['WorkspaceBytes']==16*h['N'] and p['PackedInputBytes']==442 and p['PackedOutputBytes']==3072
        assert p['LocalFileBytes']==sum(p[k]for k in ('WorkspaceBytes','ArtifactBytes','PackedInputBytes','PackedOutputBytes','MetadataDiskBytes'))
        assert a['Encoding']['PackedInputReadBytes']==442 and a['Encoding']['PackedInputReadCalls']==3
        assert a['Encoding']==b['Encoding'] and a['Encoding']['Output']['PackedBytes']==3072
        assert a['TotalSeconds']>=a['CodeVerificationSeconds']+a['BackendSetupSeconds']+a['Encoding']['TotalSeconds']
        if r['Backend']=='cpu':assert a['BackendOwnedDeviceBytes']==p['DeviceBytes']==0
        else:assert 0<a['BackendOwnedDeviceBytes']<=p['DeviceBytes']<=512<<20
    return rows


def verify_ordinary(cases,rows):
    assert len(rows)==len(cases)==2
    for expected,actual in zip(cases,rows):
        assert actual['Recovered'] and actual['SHA256']==expected['Initial']['SHA256']
        assert actual['OutputPath']==expected['Initial']['OutputPath']
        assert actual['BackendSetupSeconds']==actual['BackendOwnedHostBytes']==actual['BackendOwnedDeviceBytes']==0
        assert actual['Encoding']==expected['Initial']['Encoding']
    return rows


def payloads(cases,data,record):
    assert {p.name for p in data.iterdir()}=={'online.bin','message-packed.bin','cpu-session','cuda-session'}
    for r in cases:
        a=r['Initial'];session=data/(r['Backend']+'-session')
        assert {p.name for p in session.iterdir()}=={'source.json','output-ready.json','commit.json','owner.lock','encoded.bin','work-first.bin','work-second.bin'}
        source=json.loads((session/'source.json').read_text());ready=json.loads((session/'output-ready.json').read_text());commit=json.loads((session/'commit.json').read_text())
        assert ready==commit and commit['Stats']==a['Encoding']
        assert source['Revision']==record['revision'] and source['CodeSHA256']==r['Files']['CodeSHA256']
        assert source['MessageSHA256']==hashlib.sha256((data/'message-packed.bin').read_bytes()).hexdigest()
        assert source['Plan']['Options']['Backend']==r['Backend'] and source['Plan']['Header']==a['Plan']['Header']
        assert commit['SourceSHA256']==hashlib.sha256((session/'source.json').read_bytes()).hexdigest()
        assert commit['OutputSHA256']==a['SHA256'] and commit['Bytes']==3072
    for p in data.rglob('*'):
        if not p.is_file():continue
        size=p.stat().st_size;digest=hashlib.sha256(p.read_bytes()).hexdigest()
        if p.name=='online.bin':assert size==cases[0]['Initial']['Plan']['ArtifactBytes'] and digest==cases[0]['Files']['CodeSHA256']
        elif p.name=='message-packed.bin':assert size==442
        elif p.name=='encoded.bin':assert size==3072 and digest==cases[0]['Initial']['SHA256']
        elif p.name.startswith('work-'):assert size==8*4096
        elif p.name=='owner.lock':assert size==0
        else:assert 0<size<=65536
        record['payloads'][str(p)]=dict(bytes=size,sha256=digest)


def workload(run,source,cache,out,record,env,go):
    assert shutil.which('nvcc')
    env['GOMAXPROCS']='4'
    library=cache/'libliftrs-cuda.so';binary=cache/'client-api.test';plain=cache/'ordinary-client.test'
    run('cuda-build',['nvcc','-std=c++17','-O3','-lineinfo','-arch=sm_90','-shared','-Xcompiler=-fPIC,-pthread','encoding/liftrs-cuda/matrix.cu','encoding/liftrs-cuda/preparation.cu','-o',library],source,180)
    run('build',[go,'test','-tags','liftrs_cpp,liftrs_cuda','-c','-o',binary,'./encoding/liftrs-shared'],source,420)
    run('filesystem',['df','-T',cache],source,15)
    data=cache/'data';data.mkdir()
    env.update(PIR_STREAM_CLIENT_REVISION=record['revision'],PIR_STREAM_OUTPUT_OUT=str(out),PIR_STREAM_OUTPUT_CACHE=str(data),PIR_GPU_PREPARATION_LIBRARY=str(library),LIFTRS_CPU_PROGRESS='1',LIFTRS_GPU_TAYLOR_PROGRESS='bounded')
    run('client-api',[binary,'-test.run=^TestStreamingPublicClientIntegration$','-test.v','-test.timeout=600s','-test.cpuprofile='+str(out/'cpu.pprof')],source,615)
    record['cases']=verify(json.loads((out/'cases.json').read_text()));record['payloads']={}
    payloads(record['cases'],data,record)
    env['CGO_ENABLED']='0'
    run('ordinary-build',[go,'test','-c','-o',plain,'./encoding/liftrs-shared'],source,420)
    env['PIR_STREAM_PUBLIC_CASES']=str(out/'cases.json')
    run('ordinary-recovery',[plain,'-test.run=^TestStreamingPublicOrdinaryRecovery$','-test.v','-test.timeout=60s','-test.cpuprofile='+str(out/'ordinary.pprof')],source,75)
    record['ordinary']=verify_ordinary(record['cases'],json.loads((out/'ordinary-recovery.json').read_text()))
    assert (out/'cpu.pprof').stat().st_size>0 and (out/'ordinary.pprof').stat().st_size>0
    run('profile',[go,'tool','pprof','-top','-nodecount=25',binary,out/'cpu.pprof'],source,60)
    payloads(record['cases'],data,record)
    record['scope']='Public API true s6 CPU/CUDA fresh encoding, retained managed workspace and completed-output recovery; independent scalar coordinate/packed oracle, reported backend ownership/caps and metadata/raw SHA. Separate CGO-disabled binary recovers both outputs without backend construction. Not numerical restart/remote/full s18 or laptop/SSD baseline.'


if __name__=='__main__':BASE['main'](workload)
