#!/usr/bin/env python3
"""Bounded CPU/GPU range-input/provisional-upload and local API regression."""
import hashlib
import json
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
BASE=runpy.run_path(str(ROOT/'experiments/streaming-workspace/run.py'))['BASE']
BASE['main'].__globals__['HERE']=HERE
LOCAL=runpy.run_path(str(ROOT/'experiments/streaming-client-api/run.py'))
# Loading LOCAL creates its own guard globals; restore this runner's namespace.
BASE['main'].__globals__['HERE']=HERE
MODES=('serialized','native','code-corrupt','input-corrupt','write-failure','commit-failure')

# Shared launch controls; HTTP experiments reuse setup/checkpointing, not an encoder.
QUICK='^TestStreaming(RangeReader|RangePlan|RangePrefixAdmission|RangeFieldAndUpload|PackedMessage(|Mutation)|PublicRecovery)$'
RACE='^TestStreaming(RangeReader|RangePlan|RangePrefixAdmission|RangeFieldAndUpload|PackedMessage(|Mutation))$'
RANGE_TEST='TestStreamingRangeClientIntegration'
RANGE_CASE_FILE='range-cases.json'
RANGE_SECONDS=480


def verify_ranges(rows,local):
    assert len(rows)==12
    digest=local[0]['Initial']['SHA256']
    for r,(backend,mode)in zip(rows,[(b,m)for b in ('cpu','cuda')for m in MODES]):
        assert (r['backend'],r['mode'])==(backend,mode)
        result=r['result'];p=result['Plan'];n=p['Numerical']
        success=mode in ('serialized','native')
        assert r['expected_success']==result['Committed']==success
        assert n['Header']['Spec']['FieldDegree']==6 and n['Header']['N']==4096
        assert p['LocalFileBytes']==n['WorkspaceBytes']
        assert p['HostBytes']==n['EncodingHostBytes']+n['ManagedHostReserveBytes']+p['CodeRangeBytes']+p['MessageRangeBytes']<=n['Options']['HostBufferLimit']
        assert p['LocalFileBytes']<n['LocalFileBytes']
        assert result['BackendOwnedDeviceBytes']<=n['DeviceBytes']<=512<<20
        if backend=='cpu':assert result['BackendOwnedDeviceBytes']==0
        if success or mode=='commit-failure':
            c=result['Commit'];e=result['Encoding']
            assert r['commits']==1 and r['aborts']==0 and r['upload_bytes']==c['Bytes']==3072
            assert c['OutputSHA256']==e['SHA256']==digest and len(c['ID'])==64
            assert c['CodeManifestSHA256']!=c['MessageManifestSHA256']
            assert len(e['Coefficients']['Transforms'])==5
        else:assert r['commits']==0 and r['aborts']==1 and r['upload_bytes']==0
        assert (r['error']=='<nil>')==success
        assert r['code_range_fetches']>0 and r['code_range_bytes']>0
    return rows



def checkpoint_local(out,data,record):
    """Seal completed local evidence before a later range-phase failure."""
    record['cases']=LOCAL['verify'](json.loads((out/'cases.json').read_text()))
    record['local_status']='passed'
    record['payloads']={str(p):dict(bytes=p.stat().st_size,sha256=hashlib.sha256(p.read_bytes()).hexdigest())for p in data.rglob('*')if p.is_file()}
    (out/'results.json').write_text(json.dumps(record,indent=2)+'\n')

def workload(run,source,cache,out,record,env,go):
    env['GOMAXPROCS']='4'
    library=cache/'libliftrs-cuda.so';binary=cache/'range-client.test'
    run('cuda-build',['nvcc','-std=c++17','-O3','-lineinfo','-arch=sm_90','-shared','-Xcompiler=-fPIC,-pthread','encoding/liftrs-cuda/matrix.cu','encoding/liftrs-cuda/preparation.cu','-o',library],source,180)
    run('build',[go,'test','-tags','liftrs_cpp,liftrs_cuda','-c','-o',binary,'./encoding/liftrs-shared'],source,420)
    record['library']=dict(path=str(library),bytes=library.stat().st_size,sha256=hashlib.sha256(library.read_bytes()).hexdigest())
    run('ordinary-checks',[binary,'-test.run='+QUICK,'-test.v','-test.timeout=60s'],source,75)
    run('race-checks',[go,'test','-race','./encoding/liftrs-shared','-run',RACE,'-count=1','-timeout=60s'],source,240)
    data=cache/'data';data.mkdir()
    env.update(PIR_STREAM_CLIENT_REVISION=record['revision'],PIR_STREAM_OUTPUT_OUT=str(out),PIR_STREAM_OUTPUT_CACHE=str(data),PIR_GPU_PREPARATION_LIBRARY=str(library),LIFTRS_CPU_PROGRESS='1',LIFTRS_GPU_TAYLOR_PROGRESS='bounded')
    run('local-integration',[binary,'-test.run=^TestStreamingPublicClientIntegration$','-test.v','-test.timeout=120s','-test.cpuprofile='+str(out/'local.pprof')],source,135)
    checkpoint_local(out,data,record)
    record['range_case_file']=RANGE_CASE_FILE
    run('range-integration',[binary,'-test.run=^'+RANGE_TEST+'$','-test.v','-test.timeout='+str(RANGE_SECONDS)+'s','-test.cpuprofile='+str(out/'cpu.pprof')],source,RANGE_SECONDS+15)
    record['range_cases']=verify_ranges(json.loads((out/RANGE_CASE_FILE).read_text()),record['cases'])
    record['payloads']={}
    for p in data.rglob('*'):
        if p.is_file():record['payloads'][str(p)]=dict(bytes=p.stat().st_size,sha256=hashlib.sha256(p.read_bytes()).hexdigest())
    run('profile',[go,'tool','pprof','-top','-nodecount=25',binary,out/'cpu.pprof'],source,60)
    record['scope']='Small genuine s6 CPU/GPU integration:unchanged local fresh/recovery plus verified range inputs and provisional streamed canonical upload;independent scalar oracle. Serialized/native storage and code/input corruption,write failure and ambiguous commit faults. No HTTP/object-store adapter,no full-size resource/runtime claim,no unfinished restart or masking. Profiles/transport payload counts include stated source checks;producer manifest generation separate.'


if __name__=='__main__':BASE['main'](workload)
