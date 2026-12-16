#!/usr/bin/env python3
"""Verify range/local integration evidence and exact frozen provenance."""
import hashlib
import json
from pathlib import Path
import runpy
import tempfile

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
if __name__=='__main__':
    receipt=json.loads((HERE/'submission.json').read_text());out=HERE/'runs'/receipt['name']
    r=json.loads((out/'results.json').read_text())
    assert r['status']=='passed' and r['job_id']==receipt['job_id'] and r['revision']==receipt['revision']
    assert all(c['exit_code']==0 and c['guard']is None for c in r['commands'])
    snapshot=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
    with tempfile.TemporaryDirectory()as d:assert snapshot(r['revision'],Path(d))==r['source_sha256']
    for p,x in {**r['payloads'],r['library']['path']:r['library']}.items():
        assert Path(p).stat().st_size==x['bytes'] and hashlib.sha256(Path(p).read_bytes()).hexdigest()==x['sha256']
    suite=runpy.run_path(str(HERE/'run.py'))
    local=suite['LOCAL']['verify'](r['cases']);ranges=suite['verify_ranges'](r['range_cases'],local)
    assert local==json.loads((out/'cases.json').read_text()) and ranges==json.loads((out/'range-cases.json').read_text())
    for row in local:
        file=Path(row['Initial']['OutputPath']);assert hashlib.sha256(file.read_bytes()).hexdigest()==row['Initial']['SHA256']
    assert (out/'cpu.pprof').stat().st_size>0
    result=dict(status='verified',job_id=r['job_id'],revision=r['revision'],local_cases=len(local),range_cases=len(ranges),controller_seconds=r['elapsed_seconds'],scope=r['scope'])
    (out/'analysis.json').write_text(json.dumps(result,indent=2)+'\n');print(json.dumps(result,indent=2))
