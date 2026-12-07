#!/usr/bin/env python3
"""Pure result/resource admission regression; no filesystem benchmark or GPU."""
import copy
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
module=runpy.run_path(str(HERE/'run.py'))
assert module['BASE']['main'].__globals__['HERE']==HERE
budget=module['BASE']['main'].__globals__['BUDGET']
assert budget['GPUs']==1 and budget['cpus']==16 and budget['cache_GiB']==2
rows=[]
for s in (16,18):
    row=dict(s=s,vectors=32,workers=8,vector_length=1<<s,
             tile_bytes=32*(1<<s)*(4 if s==16 else 8),scratch_bytes=8*(1<<s)*8)
    row['samples']=[dict(backend=backend,repeat=repeat,output_sha256='same',
                         owned_device_bytes=128<<20,total_seconds=3,
                         read_decode_seconds=.5,layout_operation_seconds=2,
                         pack_write_sync_seconds=.5)
                    for repeat in (0,1)for backend in ('cpu','cuda')]
    rows.append(row)
assert module['verify'](rows)==rows
for change in [lambda r:r.pop(),lambda r:r[0]['samples'].pop(),
               lambda r:r[1]['samples'][1].update(output_sha256='wrong'),
               lambda r:r[0]['samples'][0].update(owned_device_bytes=513<<20),
               lambda r:r[0].update(scratch_bytes=0)]:
    bad=copy.deepcopy(rows);change(bad)
    try:module['verify'](bad)
    except AssertionError:pass
    else:raise AssertionError('incomplete/invalid dense-tile evidence accepted')
print('Dense file-tile controller namespace/caps/coverage/hash rejection passed')

comparison=copy.deepcopy(rows)
for row in comparison:
    original=row['samples']
    row['samples']=[]
    for layout in ('scalar','blocked'):
        for sample in original:
            row['samples'].append(dict(sample,layout=layout,backend_call_seconds=.4,layout_overhead_seconds=1.6))
assert module['verify'](comparison)==comparison
comparison[0]['samples'][0]['layout']='blocked'
try:module['verify'](comparison)
except AssertionError:pass
else:raise AssertionError('missing scalar/layout sample accepted')
print('Matched scalar/blocked sample coverage rejection passed')
