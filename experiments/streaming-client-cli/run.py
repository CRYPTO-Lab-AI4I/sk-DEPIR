#!/usr/bin/env python3
"""Command wrapper plus retained genuine s8 complete CPU/CUDA encoding."""
import hashlib
import json
from pathlib import Path
import runpy
import shutil
import sys

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
BASE=runpy.run_path(str(ROOT/'experiments/streaming-batch-cpu/run.py'))
GLOBALS=BASE['main'].__globals__
GLOBALS['HERE']=HERE
GLOBALS['BUDGET']=dict(BASE['BUDGET'],cpus=4,GPUs=1)
CODE_SHA='703fc47eb7cb3d085334b8c3cf48abb0bfbf700ca031aea087dcc4b293b78526'
SUPPORT_SHA='4649f219d7fc33861e425fc33e399a780fe12ddb09a11c92144c242410277d32'


def verify(fixture,cases):
    assert (fixture['s'],fixture['t'],fixture['k'],fixture['n'])==(8,5,7381,65536)
    assert fixture['code_sha256']==CODE_SHA and fixture['support_sha256']==SUPPORT_SHA
    assert fixture['input_bytes']==7381 and fixture['packed_output_bytes']==65536
    assert [r['backend']for r in cases]==['cpu','cuda']
    for row in cases:
        dry,fresh,reuse=row['dry'],row['fresh'],row['reuse']
        assert dry['mode']=='dry-run' and dry['header_only_unverified'] and 'cpu_profile'not in dry and 'result'not in dry
        a,b=fresh['result'],reuse['result'];p=a['Plan']
        assert fresh['mode']=='encoded' and reuse['mode']=='recovered'
        assert not a['Recovered'] and b['Recovered']
        assert a['SHA256']==b['SHA256']==fixture['output_sha256']
        assert a['Encoding']==b['Encoding'] and a['OutputPath']==b['OutputPath']
        assert a['Encoding']['PackedInputReadBytes']==7381 and a['Encoding']['Output']['PackedBytes']==65536
        assert a['BackendSetupSeconds']>0 and b['BackendSetupSeconds']==b['BackendOwnedHostBytes']==b['BackendOwnedDeviceBytes']==0
        assert 0<a['BackendOwnedHostBytes']<=p['Options']['BackendHostReserve']
        assert p['EncodingHostBytes']+p['ManagedHostReserveBytes']<=p['Options']['HostBufferLimit']
        assert p['Options']['Prefix']['FuseLevels']==6 and p['Options']['Full']['FuseLevels']==6
        assert p['Options']['Full']['TileBytes']==65536 and p['WorkspaceBytes']==16*65536
        assert 0<=a['BackendOwnedDeviceBytes']<=p['DeviceBytes']<=512<<20
        if row['backend']=='cpu':assert a['BackendOwnedDeviceBytes']==0
        else:assert a['BackendOwnedDeviceBytes']>0
        assert fresh['wall_seconds']>=a['TotalSeconds'] and reuse['wall_seconds']>=b['TotalSeconds']
    return cases


def workload(run,source,cache,out,record,env,go):
    assert shutil.which('nvcc')
    data=cache/'data';data.mkdir()
    provenance=ROOT/'experiments/distributed-command/runs/command-01/results.json'
    previous=json.loads(provenance.read_text());assert previous['status']=='passed'
    origin=ROOT/'.cache/liftrs/distributed-command/command-01/cold'
    record['preprocessing_source']=dict(report='experiments/distributed-command/report.md',results=str(provenance),revision=previous['revision'],files={})
    for original,target,expected in (('s8-code.bin','online.bin',CODE_SHA),('s8-support.bin','support.bin',SUPPORT_SHA)):
        path=origin/original;digest=hashlib.sha256(path.read_bytes()).hexdigest()
        assert digest==previous['cache_sha256']['cold/'+original]==expected
        shutil.copyfile(path,data/target)
        record['preprocessing_source']['files'][str(path)]=dict(bytes=path.stat().st_size,sha256=digest)
    library=cache/'libliftrs-cuda.so';binary=cache/'pir-encode';plain=cache/'pir-encode-ordinary';fixture=cache/'fixture.test'
    env['GOMAXPROCS']='4'
    run('cuda-build',['nvcc','-std=c++17','-O3','-lineinfo','-arch=sm_90','-shared','-Xcompiler=-fPIC,-pthread','encoding/liftrs-cuda/matrix.cu','encoding/liftrs-cuda/preparation.cu','-o',library],source,180)
    linked='-X main.sourceRevision='+record['revision']
    run('build',[go,'build','-tags','liftrs_cpp,liftrs_cuda','-ldflags',linked,'-o',binary,'./cmd/pir-encode'],source,420)
    env['CGO_ENABLED']='0'
    run('ordinary-build',[go,'build','-ldflags',linked,'-o',plain,'./cmd/pir-encode'],source,420)
    run('fixture-build',[go,'test','-c','-o',fixture,'./encoding/liftrs-shared'],source,180)
    run('filesystem',['df','-T',cache],source,15)
    env.update(PIR_STREAM_CLI_DATA=str(data),PIR_STREAM_OUTPUT_OUT=str(out))
    run('fixture',[fixture,'-test.run=^TestStreamingCLIReferenceFixture$','-test.v','-test.timeout=120s','-test.cpuprofile='+str(out/'fixture.pprof')],source,135)
    record['fixture']=json.loads((out/'fixture.json').read_text());record['cases']=[]
    invoke=source/'experiments/streaming-client-cli/invoke.py'
    for backend in ('cpu','cuda'):
        options=dict(Backend=backend,Workers=4,Prefix=dict(TileBytes=65536,TransposeEdge=128,FuseLevels=6,TaylorReads='packed'),Full=dict(TileBytes=65536,TransposeEdge=128,FuseLevels=6,TaylorReads='packed'),Output=dict(Mode='bucket',BucketBits=8,TagBytes=65536,BucketBytes=4096,ChunkBytes=65536),HostBufferLimit=32<<20,BackendHostReserve=8<<20,DeviceMemoryLimit=512<<20 if backend=='cuda'else 0,DeviceReserve=64<<20 if backend=='cuda'else 0,CUDAPath=str(library)if backend=='cuda'else '',CUDADevice=0)
        recipe=dict(version=1,memory_mode='disk-stream',files=dict(CodePath=str(data/'online.bin'),CodeSHA256=CODE_SHA,MessagePath=str(data/'message-packed.bin'),Directory=str(data/(backend+'-session')),Revision=record['revision'],CodeLimits=dict(MaxElements=65536,MaxPayloadBytes=1<<20)),options=options)
        config=out/(backend+'-recipe.json');config.write_text(json.dumps(recipe,indent=2)+'\n')
        outputs={}
        for mode,executable,args in (('dry',plain,['-dry-run']),('fresh',binary,[]),('reuse',plain,['-resume'])):
            path=out/(backend+'-'+mode+'.json')
            profile=[] if mode=='dry'else ['-profile',str(out/(backend+'-'+mode+'.pprof'))]
            run(backend+'-'+mode,[sys.executable,invoke,path,executable,'-config',config,*args,*profile],source,300)
            outputs[mode]=json.loads(path.read_text())
            assert outputs[mode]['implementation_revision']==record['revision'] and outputs[mode]['memory_mode']=='disk-stream'
            if mode=='dry':assert not (data/(backend+'-session')).exists()
            else:assert Path(outputs[mode]['cpu_profile']).stat().st_size>0
        record['cases'].append(dict(backend=backend,**outputs))
        (out/'cases.json').write_text(json.dumps(record['cases'],indent=2)+'\n')
    record['cases']=verify(record['fixture'],record['cases'])
    record['payloads']={}
    for p in data.rglob('*'):
        if not p.is_file():continue
        digest=hashlib.sha256(p.read_bytes()).hexdigest();size=p.stat().st_size
        if p.name=='online.bin':assert digest==CODE_SHA
        elif p.name=='support.bin':assert digest==SUPPORT_SHA
        elif p.name in ('encoded.bin','oracle-packed.bin'):assert digest==record['fixture']['output_sha256']and size==65536
        elif p.name=='message-packed.bin':assert size==7381
        elif p.name.startswith('work-'):assert size==8*65536
        elif p.name=='owner.lock':assert size==0
        else:assert p.name in ('source.json','output-ready.json','commit.json')and size<=65536
        record['payloads'][str(p)]=dict(bytes=size,sha256=digest)
    for backend in ('cpu','cuda'):
        session=data/(backend+'-session');binding=json.loads((session/'source.json').read_text());commit=json.loads((session/'commit.json').read_text())
        assert commit==json.loads((session/'output-ready.json').read_text())
        assert binding['Revision']==record['revision']and binding['CodeSHA256']==CODE_SHA
        assert binding['MessageSHA256']==record['payloads'][str(data/'message-packed.bin')]['sha256']
        assert commit['SourceSHA256']==record['payloads'][str(session/'source.json')]['sha256']
        assert commit['OutputSHA256']==record['fixture']['output_sha256']
    run('profile',[go,'tool','pprof','-top','-nodecount=25',binary,out/'cuda-fresh.pprof'],source,60)
    record['scope']='Public CLI, strict explicit recipe/header-only plan, retained genuine s8/t5 preprocessing reused read-only, independent Go orbit/array oracle, CPU/CUDA fresh then CGO-disabled CLI recovery. Profiled warm HPC NFS; changed size/curve/tiling/message versus s6, no isolated speedup/full s18 or laptop/SSD baseline.'


if __name__=='__main__':BASE['main'](workload)
