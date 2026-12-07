#!/usr/bin/env python3
"""Recheck91183 source/receipt, all raw files, paired counters and saved profile."""
import hashlib
import json
from pathlib import Path
import runpy
import tempfile
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
RUN=HERE/'runs/schedule-01'
r=json.loads((RUN/'results.json').read_text())
receipt=json.loads((HERE/'submission-schedule-01.json').read_text())
assert r['status']=='passed' and r['job_id']==receipt['job_id']=='91183'
assert r['revision']==receipt['revision']
snapshot=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
with tempfile.TemporaryDirectory() as d:
    assert snapshot(r['revision'],Path(d))==r['source_sha256']
assert len(r['source_sha256'])==receipt['source_preflight_inputs']
assert all(c['exit_code']==0 and c['guard']is None for c in r['commands'])
assert runpy.run_path(str(HERE/'run.py'))['verify'](json.loads((RUN/'cases.json').read_text()))==r['cases']
for name,item in r['payloads'].items():
    p=Path(name)
    assert p.stat().st_size==item['bytes']
    assert hashlib.sha256(p.read_bytes()).hexdigest()==item['sha256']
assert (RUN/'cpu.pprof').stat().st_size>0
result=dict(status='passed',job_id=r['job_id'],revision=r['revision'],source_files_verified=len(r['source_sha256']),retained_payload_bytes=sum(x['bytes']for x in r['payloads'].values()),controller_seconds=r['elapsed_seconds'],worker_peak_RSS_bytes=next(x['peak_RSS_bytes']for x in r['commands']if x['label']=='schedule'),cases=r['cases'],evidence_sha256={p.name:hashlib.sha256(p.read_bytes()).hexdigest()for p in RUN.iterdir()if p.is_file()and p.name!='analysis.json'},scope='Fixed-order profiled warm HPC NFS joint tile/transpose/fusion comparison. Identical outputs, sharply lower calls/traffic, larger bounded memory. Medium/larger wide forward ordering differs; no universal default or full s18 ETA.')
(RUN/'analysis.json').write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps({k:v for k,v in result.items()if k not in ('cases','evidence_sha256')},indent=2))
