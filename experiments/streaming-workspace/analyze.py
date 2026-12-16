#!/usr/bin/env python3
"""Verify sources,library,payloads and persistent coefficient workspace evidence."""
import hashlib
import json
from pathlib import Path
import runpy
import tempfile

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]


def verify_evidence(here):
    receipt=json.loads((here/'submission.json').read_text());out=here/'runs'/receipt['name']
    r=json.loads((out/'results.json').read_text())
    assert r['status']=='passed' and r['job_id']==receipt['job_id'] and r['revision']==receipt['revision']
    assert all(c['exit_code']==0 and c['guard']is None for c in r['commands'])
    snapshot=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
    with tempfile.TemporaryDirectory() as d:assert snapshot(r['revision'],Path(d))==r['source_sha256']
    def digest(p):
        with Path(p).open('rb') as f:return hashlib.file_digest(f,'sha256').hexdigest()
    library=r['library'];assert Path(library['path']).stat().st_size==library['bytes'] and digest(library['path'])==library['sha256']
    ref=r['reference_source'];assert digest(ref['results'])==ref['sha256']
    for p,item in r['payloads'].items():assert Path(p).stat().st_size==item['bytes'] and digest(p)==item['sha256']
    rows=runpy.run_path(str(here/'run.py'))['verify'](r['cases'])
    assert rows==json.loads((out/'cases.json').read_text())
    assert (out/'cpu.pprof').stat().st_size>0
    return r,rows,out


def coefficient_backing_io(row):
    """Normalize scopes: transform counters omit non-FFT private workspace I/O."""
    h,stats=row['plan']['Header'],row['stats']
    resident=stats.get('Resident',{})
    immutable_reads=8*h['K']+h['N']*h['ExtensionBytes']
    reads=stats['ReadBytes']-immutable_reads-resident.get('CachedReadBytes',0)+resident.get('LoadBytes',0)
    writes=stats['WriteBytes']-resident.get('CachedWriteBytes',0)+resident.get('FlushBytes',0)
    assert reads>=0 and writes>=0
    if row['plan']['Options'].get('ResidentScope')=='pipeline':
        assert (reads,writes)==(resident['ReadBytes'],resident['WriteBytes'])
    return dict(ReadBytes=reads,WriteBytes=writes)


def analyze():
    r,rows,out=verify_evidence(HERE)
    comparisons=[]
    for backend in ('cpu','cuda'):
        by={x['case']:x for x in rows if x['backend']==backend}
        for size in ('partial','full'):
            old,new=by['transform-'+size],by['pipeline-'+size]
            comparisons.append(dict(transform_private_io=coefficient_backing_io(old),pipeline_private_io=coefficient_backing_io(new),backend=backend,size=size,transform_seconds=old['seconds'],pipeline_seconds=new['seconds'],reduction_percent=100*(1-new['seconds']/old['seconds']),transform_resident_io=old['stats']['Resident'],pipeline_resident_io=new['stats']['Resident'],transform_host_bytes=old['plan']['EncodingHostBytes']+old['plan']['ManagedHostReserveBytes'],pipeline_host_bytes=new['plan']['EncodingHostBytes']+new['plan']['ManagedHostReserveBytes']))
    result=dict(status='verified',job_id=r['job_id'],revision=r['revision'],source_files=len(r['source_sha256']),payload_bytes=sum(x['bytes']for x in r['payloads'].values()),controller_seconds=r['elapsed_seconds'],comparisons=comparisons,scope=r['scope'])
    (out/'analysis.json').write_text(json.dumps(result,indent=2)+'\n');print(json.dumps(result,indent=2))


if __name__=='__main__':analyze()
