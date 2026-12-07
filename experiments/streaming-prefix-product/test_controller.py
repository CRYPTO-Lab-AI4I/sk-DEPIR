#!/usr/bin/env python3
"""No allocation: regress budget namespace, sibling/traffic/hash coverage."""
import copy
from pathlib import Path
import runpy
m=runpy.run_path(str(Path(__file__).with_name('run.py')))
g=m['BASE']['main'].__globals__
assert g['HERE']==Path(__file__).resolve().parent and g['BUDGET']['GPUs']==1 and g['BUDGET']['cpus']==4
rows=[]
for s in (16,18):
    width=4 if s==16 else 8;n=262144;l=32768
    r=dict(s=s,k=8193,prefix_elements=l,full_elements=n,width=width,tile_words=4096,host_storage_peak_bytes=4*4096*width,samples=[])
    for backend in ('cpu','cuda-hybrid'):
        gpu=backend!='cpu'
        r['samples'].append(dict(backend=backend,output_sha256='same',oracle_matches=True,total_seconds=5,pointwise_seconds=1,work_bytes=n*width,scratch_bytes=n*width,read_calls=1,write_calls=1,read_bytes=2*l*width,write_bytes=n*width,owned_device_bytes=100 if gpu else 0,gpu_tile_calls=100 if gpu else 0,gpu_H2D_payload_bytes=2*l*width if gpu else 0,gpu_D2H_payload_bytes=l*width if gpu else 0))
    rows.append(r)
assert m['verify'](rows)==rows
for mutate in (lambda r:r.pop(),lambda r:r[0]['samples'].pop(),lambda r:r[0]['samples'][0].update(output_sha256='wrong'),lambda r:r[1].update(k=8192),lambda r:r[1]['samples'][1].update(scratch_bytes=1),lambda r:r[0]['samples'][1].update(read_calls=2),lambda r:r[0]['samples'][1].update(gpu_H2D_payload_bytes=0)):
    bad=copy.deepcopy(rows);mutate(bad)
    try:m['verify'](bad)
    except AssertionError:pass
    else:raise AssertionError('invalid prefix evidence accepted')
print('Prefix resources/regions/hash/traffic/transfer validation passed')
