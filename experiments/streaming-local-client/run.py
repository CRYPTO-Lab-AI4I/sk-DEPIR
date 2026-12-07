#!/usr/bin/env python3
"""Validate the complete borrowed-file CPU/hybrid client and combined inventory."""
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


def verify(rows,fields=(4,6)):
    assert [r['s']for r in rows]==list(fields)
    for r in rows:
        assert r['packed_input']is True and r['t']==4 and r['n']==1<<(2*r['s'])
        assert r['input_bytes']==(r['k']*r['s']+7)//8
        assert len(r['samples'])==2 and {s['backend']for s in r['samples']}=={'cpu','cuda-hybrid'}
        assert len({s['output_sha256']for s in r['samples']})==1
        for sample in r['samples']:
            p,stats=sample['plan'],sample['stats']
            assert sample['oracle_matches'] and stats['SHA256']==sample['output_sha256']
            assert stats['TotalSeconds']>=stats['CoefficientSeconds']+stats['OutputSeconds']>0
            assert stats['PackedInputReadBytes']==r['input_bytes']
            assert stats['PackedInputReadCalls']==(r['k']+255)//256
            assert p['PackedInputBytes']==r['input_bytes'] and p['PackedOutputBytes']==r['n']*r['s']//8
            assert p['WorkspaceBytes']==16*r['n'] and p['ArtifactBytes']==r['code_bytes']
            assert p['InputStagingBytes']==r['input_staging_bytes']
            assert p['LocalFileBytes']==sum(p[k]for k in ('WorkspaceBytes','PackedInputBytes','PackedOutputBytes','ArtifactBytes'))
            assert 0<p['CPUVectorScratchBytes']<p['HostPayloadBytes']<=p['Options']['HostLimit']
            assert p['Options']['BackendHostReserve']>0
            assert stats['Coefficients']['ReadBytes']>=4*r['n'] and stats['Coefficients']['WriteBytes']>=4*r['n']
            output=stats['Output'];assert output['SHA256']==sample['output_sha256']
            assert output['PackedBytes']==p['PackedOutputBytes']
            assert p['Output']['Options']['Mode']=='bucket' and p['Output']['Passes']==1
            assert output['ReadBytes']==p['Output']['ReadBytes']==4*(r['n']-1)+16*r['n']
            assert output['WriteBytes']==p['Output']['WriteBytes']==16*r['n']+p['PackedOutputBytes']
            assert sample['owned_device_bytes']<=p['DevicePayloadBytes']<=512<<20
            assert p['Options']['Backend']==('cpu'if sample['backend']=='cpu'else 'cuda')
            if sample['backend']=='cpu':assert p['DevicePayloadBytes']==sample['owned_device_bytes']==0
            else:assert sample['owned_device_bytes']>0 and p['DevicePayloadBytes']>p['Options']['DeviceReserve']>0
    return rows


def workload(run,source,cache,out,record,env,go):
    assert shutil.which('nvcc')
    env['GOMAXPROCS']='4'
    library=cache/'libliftrs-cuda.so';binary=cache/'local-client.test'
    run('cuda-build',['nvcc','-std=c++17','-O3','-lineinfo','-arch=sm_90','-shared','-Xcompiler=-fPIC,-pthread','encoding/liftrs-cuda/matrix.cu','encoding/liftrs-cuda/preparation.cu','-o',library],source,180)
    run('build',[go,'test','-tags','liftrs_cpp,liftrs_cuda','-c','-o',binary,'./encoding/liftrs-shared'],source,420)
    run('filesystem',['df','-T',cache],source,15)
    data=cache/'data';data.mkdir()
    env.update(PIR_STREAM_OUTPUT_OUT=str(out),PIR_STREAM_OUTPUT_CACHE=str(data),PIR_GPU_PREPARATION_LIBRARY=str(library),LIFTRS_CPU_PROGRESS='1',LIFTRS_GPU_TAYLOR_PROGRESS='bounded')
    run('client',[binary,'-test.run=^TestStreamingCompleteClientIntegration$','-test.v','-test.timeout=600s','-test.cpuprofile='+str(out/'cpu.pprof')],source,615)
    record['cases']=verify(json.loads((out/'cases.json').read_text()))
    record['payloads']={}
    for r in record['cases']:
        directory=data/('s'+str(r['s']))
        expected={'online.bin','message.bin','message-packed.bin','oracle.bin','G.bin'}|{backend+suffix+'.bin'for backend in ('cpu','cuda-hybrid')for suffix in ('-work','-scratch','-packed')}
        assert {p.name for p in directory.iterdir()}==expected
        for p in directory.iterdir():
            size=p.stat().st_size;digest=hashlib.sha256(p.read_bytes()).hexdigest()
            if p.name=='online.bin':assert size==r['code_bytes'] and digest==r['code_sha256']
            elif p.name=='message.bin':assert size==4*r['k']
            elif p.name=='message-packed.bin':assert size==r['input_bytes']
            elif p.name=='oracle.bin':assert size==4*r['n']
            elif p.name=='G.bin':assert 0<size<=4*r['n']
            elif p.name.endswith('-packed.bin'):assert size==r['n']*r['s']//8 and digest==r['samples'][0]['output_sha256']
            else:assert size==8*r['n']
            record['payloads'][str(p)]=dict(bytes=size,sha256=digest)
    assert (out/'cpu.pprof').stat().st_size>0
    run('profile',[go,'tool','pprof','-top','-nodecount=25',binary,out/'cpu.pprof'],source,60)
    record['scope']='Complete borrowed-file composition on true s4/s6 t4 verified local code/packed input, CPU and explicit hybrid, bucket canonical output without fixture resets. Combined payload/disk/reserve admission and full oracle/hash/I/O checks. Not path publication/restart/public API/full s18 or laptop/SSD baseline.'


if __name__=='__main__':BASE['main'](workload)
