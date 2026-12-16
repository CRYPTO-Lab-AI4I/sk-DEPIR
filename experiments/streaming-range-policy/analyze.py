#!/usr/bin/env python3
"""Verify submitted budget execution and all shared evidence seals."""
import json
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
if __name__=='__main__':
    shared=runpy.run_path(str(HERE.parents[1]/'experiments/streaming-range-client/analyze.py'))
    r,local,rows,out,seals,status=shared['verify_evidence'](HERE)
    suite=runpy.run_path(str(HERE/'run.py'))
    assert suite['hashlib'].sha256(Path(r['cost_anchors']['path']).read_bytes()).hexdigest()==suite['ANCHOR_SHA']==r['cost_anchors']['sha256']
    result=dict(status=status,job_id=r['job_id'],revision=r['revision'],controller_seconds=r['elapsed_seconds'],budget_cases=rows,scope=r['scope'])
    (out/'analysis.json').write_text(json.dumps(result,indent=2)+'\n');print(json.dumps(result,indent=2))
