#!/usr/bin/env python3
"""No allocation: regress namespace, admitted caps, pass and hash validation."""
import copy
from pathlib import Path
import runpy
m=runpy.run_path(str(Path(__file__).with_name('run.py')))
g=m['BASE']['main'].__globals__
assert g['HERE']==Path(__file__).resolve().parent
assert g['BUDGET']['GPUs']==0 and g['BUDGET']['cache_GiB']==2
rows=[]
for s in (16,18):
    tile=32*(1<<s)*(4 if s==16 else 8)
    row=dict(s=s,levels=4,workers=8,words=32*(1<<s),tile_bytes=tile,host_payload_bytes=2*tile,samples=[])
    for mode in ('per-level','fused'):
        passes=4 if mode=='per-level'else 1
        for repeat in (0,1):
            row['samples'].append(dict(mode=mode,repeat=repeat,passes=passes,inverse_matches=True,logical_read_bytes=passes*tile,logical_write_bytes=passes*tile,output_sha256='same',total_seconds=3,read_decode_seconds=1,backend_call_seconds=1,pack_write_sync_seconds=1))
    rows.append(row)
assert m['verify'](rows)==rows
for mutate in (lambda r:r.pop(),lambda r:r[0]['samples'].pop(),lambda r:r[1]['samples'][0].update(output_sha256='wrong'),lambda r:r[0]['samples'][0].update(logical_read_bytes=1),lambda r:r[0]['samples'][0].update(inverse_matches=False)):
    bad=copy.deepcopy(rows);mutate(bad)
    try:m['verify'](bad)
    except AssertionError:pass
    else:raise AssertionError('invalid/incomplete evidence admitted')
print('Taylor controller namespace/caps/coverage/hash/pass validation passed')
