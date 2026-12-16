#!/usr/bin/env python3
"""Verify complete or explicitly partial range/local integration evidence."""
import argparse
import hashlib
import json
from pathlib import Path
import runpy
import tempfile

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]

def digest(path):
    with Path(path).open('rb')as f:return hashlib.file_digest(f,'sha256').hexdigest()

def verify_evidence(here,receipt_name='submission.json',partial=False):
    receipt=json.loads((here/receipt_name).read_text());out=here/'runs'/receipt['name']
    r=json.loads((out/'results.json').read_text())
    assert r['job_id']==receipt['job_id'] and r['revision']==receipt['revision']
    assert r['status']==('failed'if partial else'passed')
    snapshot=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
    with tempfile.TemporaryDirectory()as d:assert snapshot(r['revision'],Path(d))==r['source_sha256']
    for path,x in {**r.get('payloads',{}),r['library']['path']:r['library']}.items():
        assert Path(path).stat().st_size==x['bytes'] and digest(path)==x['sha256']
    suite=runpy.run_path(str(here/'run.py'))
    local=suite['LOCAL']['verify'](json.loads((out/'cases.json').read_text()))
    seals={}
    for row in local:
        file=Path(row['Initial']['OutputPath']);assert digest(file)==row['Initial']['SHA256']
        assert digest(row['Files']['CodePath'])==row['Files']['CodeSHA256']
        for path in (file,Path(row['Files']['CodePath']),Path(row['Files']['MessagePath'])):
            seals[str(path)]=dict(bytes=path.stat().st_size,sha256=digest(path))
    if partial:
        assert all(c['exit_code']==0 and c['guard']is None for c in r['commands'][:-1])
        assert r['commands'][-1]['exit_code']!=0 and r['commands'][-1]['guard']is None
        log=(out/(r['commands'][-1]['label']+'.log')).read_text()
        assert '--- PASS: TestStreamingPublicClientIntegration'in log
        assert '--- FAIL: TestStreamingRangeClientIntegration'in log and 'packed message differs from code'in log
        ranges=[];status='partial-local-verified;overall-failed'
    else:
        assert all(c['exit_code']==0 and c['guard']is None for c in r['commands'])
        assert local==r['cases']
        ranges=suite['verify_ranges'](r['range_cases'],local)
        assert ranges==json.loads((out/r.get('range_case_file','range-cases.json')).read_text())
        assert (out/'local.pprof').stat().st_size>0
        status='verified'
    assert (out/'cpu.pprof').stat().st_size>0
    return r,local,ranges,out,seals,status

if __name__=='__main__':
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument('--receipt',default='submission.json')
    p.add_argument('--partial',action='store_true',help='verify saved local passes while retaining overall failure')
    args=p.parse_args()
    r,local,ranges,out,seals,status=verify_evidence(HERE,args.receipt,args.partial)
    result=dict(status=status,job_id=r['job_id'],revision=r['revision'],local_cases=len(local),range_cases=len(ranges),local_payloads=seals,controller_seconds=r['elapsed_seconds'],scope=r.get('scope','Local CPU/GPU fresh/recovery passed;first range rejected at source admission before arithmetic;not overall success.'))
    (out/('partial-analysis.json'if args.partial else'analysis.json')).write_text(json.dumps(result,indent=2)+'\n');print(json.dumps(result,indent=2))
