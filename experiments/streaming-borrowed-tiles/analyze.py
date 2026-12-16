#!/usr/bin/env python3
"""Verify borrowed-tile correctness/provenance and same-resource comparisons."""
import json
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]

if __name__=='__main__':
    shared=runpy.run_path(str(ROOT/'experiments/streaming-workspace/analyze.py'))
    r,rows,out=shared['verify_evidence'](HERE)
    comparisons=[]
    for backend in ('cpu','cuda'):
        by={x['case']:x for x in rows if x['backend']==backend}
        for size in ('partial','full'):
            a,b=by[size+'-copy'],by[size+'-borrow']
            assert shared['coefficient_backing_io'](a)==shared['coefficient_backing_io'](b)
            comparisons.append(dict(backend=backend,size=size,copy_seconds=a['seconds'],borrow_seconds=b['seconds'],reduction_percent=100*(1-b['seconds']/a['seconds']),RAM_bytes=b['plan']['ResidentPoolBytes'],private_io=shared['coefficient_backing_io'](b),borrowed_calls=b['stats']['Resident']['BorrowedCalls'],borrowed_values=b['stats']['Resident']['BorrowedValues']))
    result=dict(status='verified',job_id=r['job_id'],revision=r['revision'],comparisons=comparisons,controller_seconds=r['elapsed_seconds'],scope=r['scope'])
    (out/'analysis.json').write_text(json.dumps(result,indent=2)+'\n');print(json.dumps(result,indent=2))
