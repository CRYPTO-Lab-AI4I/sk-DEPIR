#!/usr/bin/env python3
"""Decision-changing coupled coefficient cache profiles at actual field widths."""
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
COMMON=runpy.run_path(str(ROOT/'experiments/streaming-taylor-sources/run.py'))
BASE=COMMON['BASE']
QUICK='^TestStreaming(Coupled(Fixture|GPU)Reference|CompleteForecast(Response|Schedule)|Range(Configuration|ConfigurationJSON|ModelComposition|ModelUnknown|ModelValidation)|NativeWorkspace(Admission|FlushFailure)|Workspace(PrefixReference|Admission))$'
ORDINARY='^TestStreaming(CompleteForecast(Response|Schedule)|Range(Configuration|ConfigurationJSON)|NativeWorkspace(Admission|FlushFailure)|Workspace(PrefixReference|Admission))$'
NUMERICAL='TestStreamingCoupledMemoryProfile'
CHOICES=(('serialized',0),('serialized',3),('native',3),('serialized',10),('native',10),('serialized',16),('serialized',100),('native',100))


def verify_rows(rows,fields=(16,18),choices=CHOICES):
    assert len(rows)==len(fields)*len(choices)*2
    references={}
    for r,(s,(fmt,percent),backend)in zip(rows,[(s,c,b)for s in fields for c in choices for b in('cpu','cuda')]):
        assert (r['s'],r['format'],r['coverage_percent'],r['backend'])==(s,fmt,percent,backend)
        n=1<<22;width=4 if s==16 else 8;stored=(2*s+7)//8
        assert (r['dimension'],r['elements'],r['K'],r['native_width'],r['stored_width'])==(22,n,n//5,width,stored)
        assert r['cache_bytes']==(n*percent//100)*(width if fmt=='native'else stored)
        assert r['seconds']>0 and r['setup_seconds']>0 and r['owned_device_bytes']<=512<<20
        if backend=='cpu':assert r['owned_device_bytes']==0
        stats=r['stats'];assert len(stats['Transforms'])==5
        if percent==0:
            references[(s,backend)]=r
            assert 'Resident'not in stats
        else:
            a=stats['Resident'];assert a['ResidentBytes']==r['cache_bytes'] and a['LoadBytes']==0
            assert a['FlushBytes']==(n*percent//100)*stored
            if percent==100:assert a['ReadBytes']==0 and a['WriteBytes']==n*stored
        ref=references[(s,backend)]
        assert r['coefficient_sha256']==ref['coefficient_sha256']
        for k in('ReadCalls','WriteCalls','ReadBytes','WriteBytes'):assert stats[k]==ref['stats'][k],k
        assert r['owned_device_bytes']==ref['owned_device_bytes']
    return rows


def verify(rows):
    return verify_rows(rows)


def summarize(rows,labels=None):
    refs={(r['s'],r['backend']):r for r in rows if r['coverage_percent']==0}
    return [dict(s=r['s'],backend=r['backend'],format=r['format'],coverage_percent=r['coverage_percent'],cache_bytes=r['cache_bytes'],seconds=r['seconds'],change_percent=100*(r['seconds']/refs[(r['s'],r['backend'])]['seconds']-1))for r in rows]


def hardware(run,source,cache,out,record,env,go,binary):
    run('cpu-hardware',['lscpu'],source,15)


COMMON['workload'].__globals__.update(verify=verify,QUICK=QUICK,ORDINARY=ORDINARY,NUMERICAL=NUMERICAL,NUMERICAL_SECONDS=900,LABEL='coupled-cache',BEFORE_NUMERICAL=hardware)
BASE['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    COMMON['workload'](run,source,cache,out,record,env,go)
    record['scope']='Synthetic coupled five-FFT coefficient sequence in real s16/s18 fields,2^22 full/2^21 prefix elements,deterministic dense P/message and sparse degree-one extension G. Independent Go field products/resident-matrix oracle and small direct-Go convolution;not valid preprocessing or complete Lift-RS encoding. CPU/GPU cache fractions0/3/10/16/100%,native versus serialized at equal cached coverage;setup/oracle outside,final flush/fsync inside. No full-size or consumer throughput claim.'


if __name__=='__main__':
    COMMON['CHECK'](QUICK,ORDINARY,NUMERICAL)
    BASE['main'](workload)
