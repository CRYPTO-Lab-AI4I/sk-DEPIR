#!/usr/bin/env python3
"""Independently verify91041 source, receipt, raw files/profile and pass counts."""
import hashlib
import json
from pathlib import Path
import runpy
import tempfile

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
RUN=HERE/'runs/coefficients-01'
r=json.loads((RUN/'results.json').read_text())
receipt=json.loads((HERE/'submission-coefficients-01.json').read_text())
assert r['status']=='passed' and r['job_id']==receipt['job_id']=='91041'
assert r['revision']==receipt['revision']
snapshot=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
with tempfile.TemporaryDirectory() as temporary:
    assert snapshot(r['revision'],Path(temporary))==r['source_sha256']
assert all(c['exit_code']==0 and c['guard'] is None for c in r['commands'])
cases=runpy.run_path(str(HERE/'run.py'))['verify'](json.loads((RUN/'cases.json').read_text()))
assert cases==r['cases'] and (RUN/'cpu.pprof').stat().st_size>0
for name,item in r['payloads'].items():
    p=Path(name)
    assert p.stat().st_size==item['bytes']
    assert hashlib.sha256(p.read_bytes()).hexdigest()==item['sha256']
rows=[]
for case in cases:
    rows.append(dict(s=case['s'],k=case['k'],n=case['n'],samples=case['samples']))
result=dict(status='passed',job_id=r['job_id'],revision=r['revision'],source_files_verified=len(r['source_sha256']),
            controller_seconds=r['elapsed_seconds'],measurements=rows,
            maximum_sampled_worker_RSS_bytes=next(c['peak_RSS_bytes']for c in r['commands']if c['label']=='coefficients'),
            retained_payload_bytes=sum(v['bytes']for v in r['payloads'].values()),
            filesystem=(RUN/'filesystem.log').read_text(),
            evidence_sha256={p.name:hashlib.sha256(p.read_bytes()).hexdigest()for p in RUN.iterdir()if p.is_file()and p.name!='analysis.json'},
            scope='Genuine small s4/s6 t4 verified-code coefficient composition on CPU and explicit hybrid, independent scalar P*M truncation/G*H oracle. Fixed-order profiled warm HPC NFS diagnostics; not canonical packed output, wide whole-code pipeline/full s18 or laptop/SSD ETA.')
(RUN/'analysis.json').write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps({k:v for k,v in result.items()if k not in ('evidence_sha256','filesystem','measurements')},indent=2))
