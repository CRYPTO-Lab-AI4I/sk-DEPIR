#!/usr/bin/env python3
"""Verify native workspace sources,payloads and memory/time comparisons."""
import json
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]

if __name__=='__main__':
    shared=runpy.run_path(str(ROOT/'experiments/streaming-workspace/analyze.py'))
    verify_evidence=shared['verify_evidence']
    r,rows,out=verify_evidence(HERE)
    study=runpy.run_path(str(HERE/'run.py'))
    host=study['verify_host'](r['host_cases'])
    assert host==json.loads((out/'host-cases.json').read_text())
    comparisons=[]
    for backend in ('cpu','cuda'):
        by={x['case']:x for x in rows if x['backend']==backend}
        for size in ('partial','full'):
            for tradeoff in ('budget','coverage'):
                a,b=by['serialized-'+size],by['native-'+size+'-'+tradeoff]
                comparisons.append(dict(serialized_private_io=shared['coefficient_backing_io'](a),native_private_io=shared['coefficient_backing_io'](b),backend=backend,size=size,comparison='equal-'+tradeoff,serialized_seconds=a['seconds'],native_seconds=b['seconds'],reduction_percent=100*(1-b['seconds']/a['seconds']),serialized_RAM_bytes=a['plan']['ResidentPoolBytes'],native_RAM_bytes=b['plan']['ResidentPoolBytes']))
    result=dict(status='verified',job_id=r['job_id'],revision=r['revision'],comparisons=comparisons,host_cases=host,controller_seconds=r['elapsed_seconds'],scope=r['scope'])
    (out/'analysis.json').write_text(json.dumps(result,indent=2)+'\n');print(json.dumps(result,indent=2))
