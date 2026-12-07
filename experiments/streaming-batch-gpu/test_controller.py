#!/usr/bin/env python3
"""Pure preflight: controller namespace/caps/parser rejection; no CUDA or Slurm."""
import contextlib
import copy
import io
import json
from pathlib import Path
import runpy
import sys
import tempfile

HERE=Path(__file__).resolve().parent
cpu=runpy.run_path(str(HERE.parent/'streaming-batch-cpu/run.py'))
gpu=runpy.run_path(str(HERE/'run.py'))
assert cpu['main'].__globals__['HERE']==HERE.parent/'streaming-batch-cpu'
assert cpu['main'].__globals__['BUDGET']['GPUs']==0
globals_=gpu['BASE']['main'].__globals__
assert globals_['HERE']==HERE and globals_['BUDGET']['GPUs']==1
assert globals_['BUDGET']['rss_GiB']==12 and globals_['BUDGET']['scheduler_seconds']==1800
old=sys.argv
try:
    sys.argv=['run.py','--check']
    with contextlib.redirect_stdout(io.StringIO()) as output:
        gpu['BASE']['main'](gpu['workload'])
    assert json.loads(output.getvalue())['GPUs']==1
finally:sys.argv=old
rows=[]
for s in (4,16,18):
    for dimension in ((4,5,8)if s==4 else (12,2*s)):
        for columns in (False,True):
            split=dimension//2
            length=1<<((dimension-split)if columns else split)
            count=min(4,(1<<dimension)//length);width=4 if s<=16 else 8
            rows.append(dict(event='verified',s=s,dimension=dimension,columns=columns,
                             full_oracle_match=True,inverse_matches=True,vectors=count,
                             length=length,word_bytes=width,original_owned_bytes=4096,
                             parallel_owned_bytes=4096+count*length*width,
                             roundtrip_bytes=2*count*length*width,
                             first=(1<<dimension)//length-count))
with tempfile.TemporaryDirectory() as temporary:
    p=Path(temporary)/'log'
    def write(values):p.write_text('\n'.join(json.dumps(v)for v in values)+'\n')
    write(rows+[dict(event='passed',cases=14)])
    assert len(gpu['verify'](p))==14
    for bad in [rows,rows+[dict(event='passed',cases=13)],rows[:-1]+[dict(event='passed',cases=14)]]:
        write(bad)
        try:gpu['verify'](p)
        except AssertionError:pass
        else:raise AssertionError('missing/incomplete evidence accepted')
    rows[0]['parallel_owned_bytes']+=1
    write(rows+[dict(event='passed',cases=14)])
    try:gpu['verify'](p)
    except AssertionError:pass
    else:raise AssertionError('allocation mismatch accepted')
print('CPU/GPU shared-controller namespaces, budgets and incomplete-result rejection passed')
