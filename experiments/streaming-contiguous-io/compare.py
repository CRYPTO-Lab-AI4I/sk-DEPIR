#!/usr/bin/env python3
"""Reconcile exact I/O counts and equal byte/output traffic against93924."""
import json
from pathlib import Path
HERE=Path(__file__).resolve().parent
new=json.loads((HERE/'runs/io-01/results.json').read_text())
old=json.loads((HERE.parent/'streaming-client-s10/runs/s10-01/results.json').read_text())
assert new['job_id']=='93930' and old['job_id']=='93924' and new['status']==old['status']=='passed'
rows=[]
for a,b in zip(old['cases'],new['cases']):
    assert a['backend']==b['backend']
    x,y=a['fresh']['result'],b['fresh']['result'];u,v=x['Encoding']['Coefficients'],y['Encoding']['Coefficients']
    assert x['SHA256']==y['SHA256'] and x['Encoding']['PackedInputReadBytes']==y['Encoding']['PackedInputReadBytes']
    assert u['ReadBytes']==v['ReadBytes'] and u['WriteBytes']==v['WriteBytes']
    rows.append(dict(backend=a['backend'],before=dict(read_calls=u['ReadCalls'],write_calls=u['WriteCalls'],encoding_seconds=x['Encoding']['TotalSeconds'],transpose_seconds=u['Transpose']/1e9),after=dict(read_calls=v['ReadCalls'],write_calls=v['WriteCalls'],encoding_seconds=y['Encoding']['TotalSeconds'],transpose_seconds=v['Transpose']/1e9),read_bytes=v['ReadBytes'],write_bytes=v['WriteBytes'],scope='Prior baseline, new tile and storage coalescing change together; one warm profiled NFS sample per case, no isolated/general speedup.'))
assert len(rows)==len(old['cases'])==len(new['cases'])==2
(HERE/'runs/io-01/comparison.json').write_text(json.dumps(rows,indent=2)+'\n')
print('93924/93930 exact counters and equal output/byte traffic verified')
