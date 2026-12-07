#!/usr/bin/env python3
"""Validate managed CPU/hybrid output publication and verified reuse."""
import hashlib
import json
from pathlib import Path
import runpy
import shutil

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
CLIENT=runpy.run_path(str(ROOT/'experiments/streaming-local-client/run.py'))
BASE=runpy.run_path(str(ROOT/'experiments/streaming-batch-cpu/run.py'))
GLOBALS=BASE['main'].__globals__
GLOBALS['HERE']=HERE
GLOBALS['BUDGET']=dict(BASE['BUDGET'],cpus=4,GPUs=1)


def verify(rows):
    CLIENT['verify'](rows,(6,))
    for r in rows:
        for sample in r['samples']:
            initial,recovered=sample['managed'],sample['recovery']
            assert initial['HostReserveBytes']==recovered['HostReserveBytes']==1<<20
            assert initial['MetadataDiskBytes']==recovered['MetadataDiskBytes']==6*65536
            assert sample['plan']['HostPayloadBytes']+initial['HostReserveBytes']<=sample['plan']['Options']['HostLimit']
            assert sample['encode_calls']==1 and initial['Recovered']is False and recovered['Recovered']is True
            assert not initial['RepairedCommitMetadata'] and not recovered['RepairedCommitMetadata']
            assert initial['Stats']==recovered['Stats']==sample['stats']
            assert initial['Path']==recovered['Path'] and initial['Path'].endswith('/encoded.bin')
            assert initial['TotalSeconds']>=initial['BindingSeconds']+sample['stats']['TotalSeconds']
            assert recovered['TotalSeconds']>=recovered['BindingSeconds']+recovered['RecoverySeconds']>0
            assert initial['PublicationSeconds']>0 and recovered['PublicationSeconds']>0
    return rows


def workload(run,source,cache,out,record,env,go):
    assert shutil.which('nvcc')
    env['GOMAXPROCS']='4'
    library=cache/'libliftrs-cuda.so';binary=cache/'output-recovery.test'
    run('cuda-build',['nvcc','-std=c++17','-O3','-lineinfo','-arch=sm_90','-shared','-Xcompiler=-fPIC,-pthread','encoding/liftrs-cuda/matrix.cu','encoding/liftrs-cuda/preparation.cu','-o',library],source,180)
    run('build',[go,'test','-tags','liftrs_cpp,liftrs_cuda','-c','-o',binary,'./encoding/liftrs-shared'],source,420)
    run('filesystem',['df','-T',cache],source,15)
    data=cache/'data';data.mkdir()
    env['PIR_STREAM_CLIENT_REVISION']=record['revision']
    env.update(PIR_STREAM_OUTPUT_OUT=str(out),PIR_STREAM_OUTPUT_CACHE=str(data),PIR_GPU_PREPARATION_LIBRARY=str(library),LIFTRS_CPU_PROGRESS='1',LIFTRS_GPU_TAYLOR_PROGRESS='bounded')
    run('recovery',[binary,'-test.run=^TestStreamingManagedClientIntegration$','-test.v','-test.timeout=600s','-test.cpuprofile='+str(out/'cpu.pprof')],source,615)
    record['cases']=verify(json.loads((out/'cases.json').read_text()))
    record['payloads']={}
    for r in record['cases']:
        directory=data/('s'+str(r['s']))
        expected={'online.bin','message.bin','message-packed.bin','oracle.bin','G.bin'}|{backend+suffix+'.bin'for backend in ('cpu','cuda-hybrid')for suffix in ('-work','-scratch')}|{backend+'-session'for backend in ('cpu','cuda-hybrid')}
        assert {p.name for p in directory.iterdir()}==expected
        for p in directory.iterdir():
            if p.is_dir():continue
            size=p.stat().st_size;digest=hashlib.sha256(p.read_bytes()).hexdigest()
            if p.name=='online.bin':assert size==r['code_bytes'] and digest==r['code_sha256']
            elif p.name=='message.bin':assert size==4*r['k']
            elif p.name=='message-packed.bin':assert size==r['input_bytes']
            elif p.name=='oracle.bin':assert size==4*r['n']
            elif p.name=='G.bin':assert 0<size<=4*r['n']
            else:assert size==8*r['n']
            record['payloads'][str(p)]=dict(bytes=size,sha256=digest)
        for sample in r['samples']:
            session=directory/(sample['backend']+'-session')
            assert {p.name for p in session.iterdir()}=={'owner.lock','source.json','output-ready.json','commit.json','encoded.bin'}
            binding=json.loads((session/'source.json').read_text())
            ready=json.loads((session/'output-ready.json').read_text())
            commit=json.loads((session/'commit.json').read_text())
            assert binding['Revision']==record['revision'] and binding['CodeSHA256']==r['code_sha256'] and binding['Plan']==sample['plan']
            assert binding['MessageSHA256']==hashlib.sha256((directory/'message-packed.bin').read_bytes()).hexdigest()
            assert ready==commit and commit['Stats']==sample['stats']
            assert commit['SourceSHA256']==hashlib.sha256((session/'source.json').read_bytes()).hexdigest()
            assert commit['Bytes']==r['n']*r['s']//8 and commit['OutputSHA256']==sample['output_sha256']
            for p in session.iterdir():
                size=p.stat().st_size;digest=hashlib.sha256(p.read_bytes()).hexdigest()
                if p.name=='encoded.bin':assert size==commit['Bytes'] and digest==commit['OutputSHA256']
                elif p.name=='owner.lock':assert size==0
                else:assert 0<size<=65536
                record['payloads'][str(p)]=dict(bytes=size,sha256=digest)
    assert (out/'cpu.pprof').stat().st_size>0
    run('profile',[go,'tool','pprof','-top','-nodecount=25',binary,out/'cpu.pprof'],source,60)
    record['scope']='Genuine s6 t4 CPU/hybrid complete pipeline with source/revision/options-bound locked namespace, ready/payload/final commit, verified committed-output reuse with no encoding callback. Independent packed oracle and metadata/raw SHA. Not unfinished numerical restart/public API/remote/full s18 or laptop/SSD baseline.'


if __name__=='__main__':BASE['main'](workload)
