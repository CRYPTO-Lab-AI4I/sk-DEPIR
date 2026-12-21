#!/usr/bin/env python3
"""Compare optional CPU carryless multiplication through the shared paired runner."""
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
OLD=runpy.run_path(str(ROOT/'experiments/streaming-arithmetic/run.py'))
BASE=OLD['BASE']
def verify_one(rows,word_counts=(1<<20,1<<23)):
    assert len(rows)==8*len(word_counts)
    expected=[(s,words,columns,first)for words in word_counts for s in(17,18)for columns in(False,True)for first in(0,(1<<s)-words//(1<<s))]
    for r,key in zip(rows,expected):
        assert (r['s'],r['words'],r['columns'],r['first'])==key
        assert r['dimension']==2*r['s']and r['vector_length']==1<<r['s']
        assert r['count']*r['vector_length']==r['words']and r['count']>=4
        assert r['principal_data_bytes']==3*r['words']*8
        assert r['horner_matches']and r['inverse_matches']
        assert r['cpu_setup_seconds']>0 and r['gpu_setup_seconds']>0
        samples=r['samples'];assert [(p['backend'],p['inverse'])for p in samples]==[('cpu',False),('cuda',False),('cpu',True),('cuda',True)]
        assert samples[0]['sha256']==samples[1]['sha256']
        assert samples[2]['sha256']==samples[3]['sha256']==r['input_sha256']
        for p in samples:
            assert p['seconds']>0 and 0<=p['owned_device_bytes']<=512<<20
            assert p['owned_host_metadata_bytes']<=64<<20
            if p['backend']=='cpu':assert p['owned_device_bytes']==0
            else:assert p['owned_device_bytes']>0
    return rows


def verify(rows):
    assert len(rows)==32
    a,b=verify_one(rows[:16]),verify_one(rows[16:])
    for old,new in zip(a,b):
        for key in ('s','words','columns','first','dimension','vector_length','count','principal_data_bytes','input_sha256'):
            assert old[key]==new[key],key
        for x,y in zip(old['samples'],new['samples']):
            for key in ('backend','inverse','sha256','owned_device_bytes'):
                assert x[key]==y[key],key
    return rows


def inventory(run,source,cache,out,record,defines):
    binary=cache/'inventory'
    run('inventory-build',['g++','-std=c++17','-O2','-I',str(source),*defines.split(),'experiments/streaming-product-tables/inventory.cpp','-o',binary],source,45)
    run('inventory',[binary],source,30)
    proof=cache/'clmul-proof'
    run('clmul-proof-build',['g++','-std=c++17','-O2','-I',str(source),*defines.split(),'experiments/streaming-field-clmul/check.cpp','-o',proof],source,30)
    run('clmul-proof',[proof],source,15)


def summarize(rows,labels=None):
    verify(rows)
    results=[]
    for a,b in zip(rows[:16],rows[16:]):
        for x,y in zip(a['samples'],b['samples']):
            results.append(dict(s=a['s'],words=a['words'],vector_length=a['vector_length'],first=a['first'],columns=a['columns'],backend=x['backend'],inverse=x['inverse'],baseline_seconds=x['seconds'],candidate_seconds=y['seconds'],change_percent=100*(y['seconds']/x['seconds']-1)))
    return results


paired=OLD['workload']
OLD['COMMON']['workload'].__globals__.update(verify=verify_one,NUMERICAL='TestStreamingVectorGeometryProfile',LABEL='vector-geometry')
paired.__globals__.update(verify=verify,VARIANTS=(('baseline','-DLIFTRS_FIELD_SHORTCUTS=1 -DLIFTRS_PRODUCT_BITS=4 -DLIFTRS_FIELD_CLMUL=0'),('candidate','-DLIFTRS_FIELD_SHORTCUTS=1 -DLIFTRS_PRODUCT_BITS=4 -DLIFTRS_FIELD_CLMUL=1')),MODE_PREFLIGHT=inventory)
def workload(run,source,cache,out,record,env,go):
    paired(run,source,cache,out,record,env,go)
    record['scope']='Actual fulls17/s18 row/column vector geometry,8/64MiB caller batches,first/end-of-domain origins,CPU/GPU forward/inverse with Go Horner spots and cross-backend/paired full hashes. Same CPU CLMUL0/1/scalar shortcuts1/four-bit table builds,setup/metadata/profiling/dispatch proofs. Bounded vector callbacks only,no complete FFT/database/artifact/I/O.'

BASE['main'].__globals__['HERE']=HERE
if __name__=='__main__':
    OLD['COMMON']['CHECK'](OLD['OLD']['QUICK'],OLD['OLD']['ORDINARY'],'TestStreamingVectorGeometryProfile')
    BASE['main'](workload)
