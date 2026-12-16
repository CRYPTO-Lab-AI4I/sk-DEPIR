#!/usr/bin/env python3
"""Verify submitted budget execution or the preserved pre-numerical failure."""
import argparse
import hashlib
import json
from pathlib import Path
import runpy
import tempfile
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]


def verify_preflight_failure(receipt_name):
    receipt=json.loads((HERE/receipt_name).read_text());out=HERE/'runs'/receipt['name']
    r=json.loads((out/'results.json').read_text())
    assert (r['job_id'],r['revision'],r['status'])==(receipt['job_id'],receipt['revision'],'failed')
    snapshot=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
    with tempfile.TemporaryDirectory()as d:assert snapshot(r['revision'],Path(d))==r['source_sha256']
    library=r['library'];path=Path(library['path'])
    assert path.stat().st_size==library['bytes'] and hashlib.sha256(path.read_bytes()).hexdigest()==library['sha256']
    commands=r['commands'];assert [c['label']for c in commands]==['cuda-build','build','ordinary-checks']
    assert all(c['exit_code']==0 and c['guard']is None for c in commands[:-1])
    assert commands[-1]['exit_code']==1 and commands[-1]['guard']is None
    log=(out/'ordinary-checks.log').read_text()
    failures=[line.split()[2]for line in log.splitlines()if line.startswith('--- FAIL: ')]
    assert failures==['TestStreamingRuntimeSavedSelection','TestStreamingRuntimeHistoricalAnchors','TestStreamingRuntimeMeasuredAnchors']
    assert log.count('no such file or directory')==3
    for name in ('TestStreamingRangeMemoryRanking','TestStreamingRangePolicyErrors','TestStreamingPipelineNativeMemoryExtent','TestStreamingHTTPRanges'):
        assert '--- PASS: '+name+' 'in log
    assert 'local_status'not in r and 'range_cases'not in r
    return r,out


if __name__=='__main__':
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument('--receipt',default='submission-policy-02.json')
    p.add_argument('--preflight-failure',action='store_true')
    args=p.parse_args()
    if args.preflight_failure:
        r,out=verify_preflight_failure(args.receipt)
        result=dict(status='verified-launcher-failure;encoding-unrun',job_id=r['job_id'],revision=r['revision'],controller_seconds=r['elapsed_seconds'],cause='Three selected historical replay tests required JSON absent from the frozen build snapshot. Builds and self-contained planning/HTTP tests passed;local/policy encoding,race and profiles not reached.')
        name='failure-analysis.json'
    else:
        shared=runpy.run_path(str(ROOT/'experiments/streaming-range-client/analyze.py'))
        r,local,rows,out,seals,status=shared['verify_evidence'](HERE,args.receipt)
        result=dict(status=status,job_id=r['job_id'],revision=r['revision'],controller_seconds=r['elapsed_seconds'],budget_cases=rows,scope=r['scope'])
        name='analysis.json'
    suite=runpy.run_path(str(HERE/'run.py'))
    assert hashlib.sha256(Path(r['cost_anchors']['path']).read_bytes()).hexdigest()==suite['ANCHOR_SHA']==r['cost_anchors']['sha256']
    (out/name).write_text(json.dumps(result,indent=2)+'\n');print(json.dumps(result,indent=2))
