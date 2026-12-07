#!/usr/bin/env python3
"""Bounded canonical packed output for genuine CPU/hybrid and mode comparison."""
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
VERIFY_COEFFICIENTS=runpy.run_path(str(ROOT/'experiments/streaming-verified-coefficients/run.py'))['verify']


def verify_genuine(rows):
    VERIFY_COEFFICIENTS(rows)
    for r in rows:
        samples=r['ordering_samples']
        assert len(samples)==4 and {(s['backend'],s['mode'])for s in samples}=={(b,m)for b in ('cpu','cuda-hybrid')for m in ('radix','bucket')}
        assert len({s['output_sha256']for s in samples})==1
        for s in samples:
            assert s['packed_bytes']==r['n']*r['s']//8 and s['oracle_matches'] and s['total_seconds']>0
            assert s['tag_seconds']>=s['native_tag_seconds']>0
            assert s['total_seconds']>=sum(s[k]for k in ('tag_seconds','partition_seconds','pack_seconds','sync_seconds'))
            assert s['host_payload_bytes']<=1<<20
            assert s['read_calls']>0 and s['write_calls']>0
            passes=(2*r['s']+3)//4 if s['mode']=='radix'else 1
            assert s['partition_passes']==passes
            assert s['read_bytes']==4*(r['n']-1)+(passes+1)*8*r['n']
            assert s['write_bytes']==(passes+1)*8*r['n']+s['packed_bytes']
    return rows


def verify(rows,comparison):
    verify_genuine(rows)
    assert comparison['s']==10 and comparison['n']==1<<20
    samples=comparison['samples']
    assert len(samples)==4 and {(s['mode'],s['repeat'])for s in samples}=={(m,k)for m in ('radix','bucket')for k in (0,1)}
    assert len({s['output_sha256']for s in samples})==1
    for s in samples:
        passes=3 if s['mode']=='radix'else 1;n=comparison['n']
        assert s['oracle_matches'] and s['total_seconds']>0 and s['host_payload_bytes']<=32<<20
        assert s['read_calls']>0 and s['write_calls']>0
        assert s['tag_seconds']>=s['native_tag_seconds']>0
        assert s['total_seconds']>=sum(s[k]for k in ('tag_seconds','partition_seconds','pack_seconds','sync_seconds'))
        assert s['partition_passes']==passes and s['packed_bytes']==n*10//8
        assert s['read_bytes']==4*(n-1)+(passes+1)*8*n
        assert s['write_bytes']==(passes+1)*8*n+s['packed_bytes']
    return rows,comparison


def collect_genuine_payloads(rows,data,record,packed_input=False):
    for r in rows:
        directory=data/('s'+str(r['s']))
        expected={'online.bin','message.bin','oracle.bin','G.bin','packed-oracle.bin'}|{backend+suffix+'.bin'for backend in ('cpu','cuda-hybrid')for suffix in ('-work','-scratch','-radix-packed','-bucket-packed')}
        if packed_input:expected.add('message-packed.bin')
        assert {p.name for p in directory.iterdir()}==expected
        for p in directory.iterdir():
            digest=hashlib.sha256(p.read_bytes()).hexdigest()
            if p.name=='online.bin':assert p.stat().st_size==r['code_bytes'] and digest==r['code_sha256']
            elif p.name=='message.bin':assert p.stat().st_size==4*r['k']
            elif p.name=='G.bin':assert 0<p.stat().st_size<=4*r['n']
            elif p.name=='message-packed.bin':assert p.stat().st_size==r['input_bytes']
            elif 'packed'in p.name:
                assert p.stat().st_size==r['n']*r['s']//8 and digest==r['ordering_samples'][0]['output_sha256']
            elif p.name=='oracle.bin':assert p.stat().st_size==4*r['n'] and digest==r['samples'][0]['output_sha256']
            else:assert p.stat().st_size==8*r['n']
            record['payloads'][str(p)]=dict(bytes=p.stat().st_size,sha256=digest)


def workload(run,source,cache,out,record,env,go):
    assert shutil.which('nvcc')
    env['GOMAXPROCS']='4'
    library=cache/'libliftrs-cuda.so';binary=cache/'canonical.test'
    run('cuda-build',['nvcc','-std=c++17','-O3','-lineinfo','-arch=sm_90','-shared','-Xcompiler=-fPIC,-pthread','encoding/liftrs-cuda/matrix.cu','encoding/liftrs-cuda/preparation.cu','-o',library],source,180)
    run('build',[go,'test','-tags','liftrs_cpp,liftrs_cuda','-c','-o',binary,'./encoding/liftrs-shared'],source,420)
    run('filesystem',['df','-T',cache],source,15)
    data=cache/'data';data.mkdir()
    env.update(PIR_STREAM_OUTPUT_OUT=str(out),PIR_STREAM_OUTPUT_CACHE=str(data),PIR_GPU_PREPARATION_LIBRARY=str(library),LIFTRS_CPU_PROGRESS='1',LIFTRS_GPU_TAYLOR_PROGRESS='bounded')
    run('canonical',[binary,'-test.run=^TestStreamingCanonicalIntegration$','-test.v','-test.timeout=600s','-test.cpuprofile='+str(out/'cpu.pprof')],source,615)
    rows,comparison=verify(json.loads((out/'cases.json').read_text()),json.loads((out/'ordering.json').read_text()))
    record.update(cases=rows,comparison=comparison,payloads={})
    collect_genuine_payloads(rows,data,record)
    directory=data/'synthetic-s10'
    assert {p.name for p in directory.iterdir()}=={'coefficients.bin','packed-oracle.bin'}|{f'{mode}-{repeat}-{kind}.bin'for mode in ('radix','bucket')for repeat in (0,1)for kind in ('work','scratch','packed')}
    for p in directory.iterdir():
        digest=hashlib.sha256(p.read_bytes()).hexdigest()
        size=4*(1<<20)if p.name=='coefficients.bin'else ((1<<20)*10//8 if 'packed'in p.name else 8*(1<<20))
        assert p.stat().st_size==size
        if 'packed'in p.name:assert digest==comparison['samples'][0]['output_sha256']
        record['payloads'][str(p)]=dict(bytes=size,sha256=digest)
    assert (out/'cpu.pprof').stat().st_size>0
    run('profile',[go,'tool','pprof','-top','-nodecount=25',binary,out/'cpu.pprof'],source,60)
    record['scope']='True s4/s6 verified-code CPU/hybrid coefficients then shared CPU canonical tags/parity/radix-or-bucket/s-bit packed sink; scalar codeword/bit-address oracle. Separate synthetic s10 ordering comparison, two reversed repeats. No full s18 runtime/large bucket memory or laptop/SSD baseline/default adoption.'


if __name__=='__main__':BASE['main'](workload)
