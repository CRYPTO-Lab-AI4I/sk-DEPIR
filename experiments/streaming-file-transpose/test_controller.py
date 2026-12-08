#!/usr/bin/env python3
"""No compute: check admitted namespace/caps and reject incomplete I/O evidence."""
import copy
from pathlib import Path
import runpy
m=runpy.run_path(str(Path(__file__).with_name('run.py')))
g=m['BASE']['main'].__globals__
assert g['HERE']==Path(__file__).resolve().parent and g['BUDGET']['GPUs']==0
assert g['BUDGET']['cpus']==4 and g['BUDGET']['cache_GiB']==2
rows=[]
for width in (4,8):
    r=dict(width=width,rows=2048,columns=4096,bytes=2048*4096*width,samples=[])
    for mode in ('small','batched'):
        edge=256 if mode=='small'else 2048
        for repeat in (0,1):
            r['samples'].append(dict(mode=mode,repeat=repeat,tile_rows=edge,tile_columns=edge,buffer_bytes=2*edge*edge*width,read_calls=2048*(4096//edge),write_calls=4096*(2048//edge) if edge<2048 else 4096//edge,read_bytes=r['bytes'],write_bytes=r['bytes'],coordinates_verified=True,output_sha256='same',total_seconds=5,read_seconds=1,layout_seconds=1,write_seconds=1,sync_seconds=1))
    rows.append(r)
assert m['verify'](rows)==rows
for mutate in (lambda r:r.pop(),lambda r:r[0]['samples'].pop(),lambda r:r[0]['samples'][0].update(read_calls=0),lambda r:r[1]['samples'][1].update(output_sha256='wrong'),lambda r:r[0]['samples'][0].update(coordinates_verified=False),lambda r:r[0]['samples'][0].update(buffer_bytes=65<<20)):
    bad=copy.deepcopy(rows);mutate(bad)
    try:m['verify'](bad)
    except AssertionError:pass
    else:raise AssertionError('invalid/incomplete transpose evidence admitted')
print('Transpose controller namespace/caps/coverage/byte/call/hash checks passed')
