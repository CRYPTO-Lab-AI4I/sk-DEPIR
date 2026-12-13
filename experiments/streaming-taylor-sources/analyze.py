#!/usr/bin/env python3
"""Verify source/plugin/payload/complete transform evidence for both read modes."""
import hashlib
import json
from pathlib import Path
import runpy
import tempfile

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]


def summarize(rows,labels):
    """Compare each named choice against the first,with equal shape groups."""
    assert len(labels)>=2 and len(rows)%len(labels)==0
    half=len(rows)//len(labels)
    summaries=[]
    for index in range(1,len(labels)):
        for a,b in zip(rows[:half],rows[index*half:(index+1)*half]):
            assert a['label']==b['label']
            for backend in ('cpu','cuda-hybrid'):
                old=sum(x['total_seconds']for x in a['samples']if x['backend']==backend)/2
                new=sum(x['total_seconds']for x in b['samples']if x['backend']==backend)/2
                item=dict(label=a['label'],backend=backend,**{labels[0]+'_seconds':old,labels[index]+'_seconds':new},
                    reduction_percent=100*(1-new/old),extra_host_staging_MiB=(b['storage_host_payload_bytes']-a['storage_host_payload_bytes'])/2**20)
                if len(labels)>2:item['comparison']=labels[index]
                summaries.append(item)
    return summaries


def analyze(*, labels=('packed','coalesced'), limitations=None):
    receipt=json.loads((HERE/'submission.json').read_text())
    out=HERE/'runs'/receipt['name']
    r=json.loads((out/'results.json').read_text())
    assert r['status']=='passed' and r['job_id']==receipt['job_id']
    assert r['revision']==receipt['revision']
    assert all(c['exit_code']==0 and c['guard'] is None for c in r['commands'])
    snapshot=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
    with tempfile.TemporaryDirectory() as temporary:assert snapshot(r['revision'],Path(temporary))==r['source_sha256']
    def digest(path):
        with path.open('rb') as stream:return hashlib.file_digest(stream,'sha256').hexdigest()
    library=r['library'];assert Path(library['path']).stat().st_size==library['bytes']
    assert digest(Path(library['path']))==library['sha256']
    rows=runpy.run_path(str(HERE/'run.py'))['verify'](r['cases'])
    assert rows==json.loads((out/'cases.json').read_text())
    assert (out/'cpu.pprof').stat().st_size>0
    for name,item in r['payloads'].items():
        path=Path(name);assert path.stat().st_size==item['bytes']
        assert digest(path)==item['sha256']
    summaries=summarize(rows,labels)
    result=dict(status='verified',job_id=r['job_id'],revision=r['revision'],source_files=len(r['source_sha256']),
        payloads=len(r['payloads']),controller_seconds=r['elapsed_seconds'],rows=summaries,
        limitations=limitations or 'Fixed-order packed then coalesced, one forward/inverse per case/backend, profiled warm HPC NFS dimension22; no full-size/statistical/SSD/consumer-GPU ETA or physical-memory minimum.')
    (out/'analysis.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(result,indent=2))
    return result


if __name__=='__main__':analyze()
