#!/usr/bin/env python3
"""Typed RAM against serialized RAM at equal budgets and equal cached coverage."""
import json
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-workspace/run.py'))
BASE=PREVIOUS['BASE']
CHOICES=(('serialized-partial','serialized',3<<18),('native-partial-budget','native',3<<18),('native-partial-coverage','native',1<<20),('serialized-full','serialized',3<<20),('native-full-budget','native',3<<20),('native-full-coverage','native',4<<20))


def verify(rows):
    assert len(rows)==12
    refs={}
    for row,(choice,backend)in zip(rows,[(c,b)for c in CHOICES for b in ('cpu','cuda')]):
        name,fmt,capacity=choice;p,stats=row['plan'],row['stats'];r=stats['Resident']
        assert (row['case'],row['backend'])==(name,backend)
        assert p['Options']['ResidentScope']=='pipeline' and p['Options']['ResidentFormat']==fmt
        assert p['ResidentPoolBytes']==r['ResidentBytes']==capacity and r['LoadBytes']==0
        assert p['EncodingHostBytes']+p['ManagedHostReserveBytes']<=32<<20
        assert row['seconds']>0 and row['setup_seconds']>0
        assert len(stats['Transforms'])==5
        assert r['FlushBytes']==(capacity//4*3 if fmt=='native' else capacity)
        assert row['owned_device_bytes']<=512<<20
        if backend=='cpu':assert row['owned_device_bytes']==0
        if backend not in refs:refs[backend]=row
        ref=refs[backend]
        for k in ('coefficient_sha256','output_sha256','owned_device_bytes'):assert row[k]==ref[k],k
        for k in ('ReadCalls','WriteCalls','ReadBytes','WriteBytes'):assert stats[k]==ref['stats'][k],k
        if name in ('serialized-full','native-full-coverage'):assert r['ReadBytes']==0 and r['WriteBytes']==3<<20
    assert len({r['coefficient_sha256']for r in rows})==len({r['output_sha256']for r in rows})==1
    return rows


def verify_host(rows):
    assert [(r['s'],r['case'])for r in rows]==[(16,'serialized-full'),(16,'native-budget'),(18,'serialized-full'),(18,'native-budget'),(18,'native-coverage')]
    for r in rows:
        assert r['elements']==1<<20 and r['passes']==32 and r['total_seconds']>=r['passes_seconds']>0
        assert r['native_width']==(4 if r['s']==16 else 8) and r['stored_width']==(4 if r['s']==16 else 5)
        assert r['resident']['ResidentBytes']==r['RAM_bytes'] and r['resident']['LoadBytes']==0
        expected=r['RAM_bytes'] if r['case']=='serialized-full' else r['RAM_bytes']//r['native_width']*r['stored_width']
        assert r['resident']['FlushBytes']==expected
    return rows


PREVIOUS['workload'].__globals__.update(verify=verify,NUMERICAL='TestStreamingNativeWorkspaceCoefficientProfile',QUICK='^TestStreaming(NativeWorkspace(|Admission|Race|FlushFailure)|Workspace(Views|Admission|FlushFailure|PrefixReference)|PublicRecovery)$',RACE='^TestStreamingNativeWorkspace(|Race|FlushFailure)$')
BASE['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    PREVIOUS['workload'](run,source,cache,out,record,env,go)
    record['host_cases']=verify_host(json.loads((out/'host-cases.json').read_text()))
    record['scope']='Typed native/serialized persistent RAM storage at equal budgets and equal cached coverage.12 CPU/GPU coefficient-stage samples,genuine retained s10 independent oracle,plus s16/s18 host storage primitives and independent s4/s18 prefix arithmetic. Coefficient timers include final flush/fsync;setup/oracle output outside. No full-size encoding,general RAM curve or default promotion.'


if __name__=='__main__':BASE['main'](workload)
