#!/usr/bin/env python3
"""Verify coefficient integration and provenance; label cross-job timings."""
import copy
import hashlib
import json
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]



def comparable_plan(plan):
    """Only a sealed, per-run library pathname is non-semantic across runs."""
    plan=copy.deepcopy(plan)
    if plan['Options']['Backend']=='cuda':plan['Options']['CUDAPath']='<per-run sealed library>'
    return plan


if __name__=='__main__':
    shared=runpy.run_path(str(ROOT/'experiments/streaming-workspace/analyze.py'))
    r,rows,out=shared['verify_evidence'](HERE)
    prior=r['prior_comparison'];assert hashlib.sha256(Path(prior['path']).read_bytes()).hexdigest()==prior['sha256']
    old=json.loads(Path(prior['path']).read_text());assert old['status']=='passed' and old['job_id']=='95611'
    oldrows=runpy.run_path(str(ROOT/'experiments/streaming-borrowed-tiles/run.py'))['verify'](old['cases'])
    comparisons=[]
    for a,b in zip(oldrows,rows):
        assert (a['case'],a['backend'],comparable_plan(a['plan']))==(b['case'],b['backend'],comparable_plan(b['plan']))
        for k in ('coefficient_sha256','output_sha256','owned_device_bytes'):assert a[k]==b[k],k
        for k in ('ReadCalls','WriteCalls','ReadBytes','WriteBytes'):assert a['stats'][k]==b['stats'][k],k
        assert shared['coefficient_backing_io'](a)==shared['coefficient_backing_io'](b)
        comparisons.append(dict(case=b['case'],backend=b['backend'],prior_seconds=a['seconds'],current_seconds=b['seconds'],screening_reduction_percent=100*(1-b['seconds']/a['seconds']),scope='cross-job profiled screening;not isolated causal speedup'))
    result=dict(status='verified',job_id=r['job_id'],revision=r['revision'],controller_seconds=r['elapsed_seconds'],comparisons=comparisons,scope=r['scope'])
    (out/'analysis.json').write_text(json.dumps(result,indent=2)+'\n');print(json.dumps(result,indent=2))
