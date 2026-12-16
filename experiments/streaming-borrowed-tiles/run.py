#!/usr/bin/env python3
"""Shared CPU/GPU coefficient comparison: native copy versus bounded borrowing."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-workspace/run.py'))
BASE=PREVIOUS['BASE']
CHOICES=(('partial-copy',1<<20,False),('partial-borrow',1<<20,True),('full-copy',4<<20,False),('full-borrow',4<<20,True))


def verify(rows):
    assert len(rows)==8
    refs={}
    for row,(choice,backend)in zip(rows,[(c,b)for c in CHOICES for b in ('cpu','cuda')]):
        name,capacity,borrow=choice;p,stats=row['plan'],row['stats'];r=stats['Resident']
        assert (row['case'],row['backend'])==(name,backend)
        assert p['Options']['ResidentScope']=='pipeline' and p['Options']['ResidentFormat']=='native'
        assert p['Options'].get('ResidentBorrow',False)==borrow
        assert p['ResidentPoolBytes']==r['ResidentBytes']==capacity and r['LoadBytes']==0 and r['FlushBytes']==capacity//4*3
        assert row['seconds']>0 and row['setup_seconds']>0 and len(stats['Transforms'])==5
        assert p['EncodingHostBytes']+p['ManagedHostReserveBytes']<=32<<20
        assert 0<=row['owned_device_bytes']<=512<<20
        if backend=='cpu':assert row['owned_device_bytes']==0
        assert (r.get('BorrowedCalls',0)>0)==(r.get('BorrowedValues',0)>0)==borrow
        if name.startswith('full'):assert r['ReadBytes']==0 and r['WriteBytes']==3<<20
        if name.endswith('copy'):refs[backend,name.split('-')[0]]=row
        else:
            ref=refs[backend,name.split('-')[0]]
            for k in ('coefficient_sha256','output_sha256','owned_device_bytes'):assert row[k]==ref[k],k
            for k in ('ReadCalls','WriteCalls','ReadBytes','WriteBytes'):assert stats[k]==ref['stats'][k],k
            for k in ('ReadCalls','WriteCalls','ReadBytes','WriteBytes','CachedReadBytes','CachedWriteBytes','LoadBytes','FlushBytes','ResidentBytes'):assert r[k]==ref['stats']['Resident'][k],k
            for k in ('EncodingHostBytes','ManagedHostReserveBytes','ResidentPoolBytes','LocalFileBytes'):assert p[k]==ref['plan'][k],k
    assert len({r['coefficient_sha256']for r in rows})==len({r['output_sha256']for r in rows})==1
    return rows


PREVIOUS['workload'].__globals__.update(verify=verify,NUMERICAL='TestStreamingBorrowWorkspaceCoefficientProfile',QUICK='^TestStreaming(NativeBorrow(|Admission)|NativeWorkspace(|Admission|Race|FlushFailure)|WorkspacePrefixReference|PublicRecovery)$',RACE='^TestStreaming(NativeBorrow(|Admission)|NativeWorkspace(Race|FlushFailure))$')
BASE['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    PREVIOUS['workload'](run,source,cache,out,record,env,go)
    record['scope']='8 CPU/GPU native coefficient-stage samples,partial/full cache,copy versus synchronous whole-tile borrowing. Same RAM,device buffers and logical/private I/O. Genuine retained s10 independent oracle;s4/s18 prefix arithmetic and focused race/errors. Timers include coefficient preparation/five FFTs/products/promotion/final flush/fsync;setup/oracle output outside. No full-size encoding,universal default or general RAM curve.'


if __name__=='__main__':BASE['main'](workload)
