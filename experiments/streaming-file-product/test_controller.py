#!/usr/bin/env python3
"""No execution: resource/hash/section/traffic/transfer validation regression."""
import copy
from pathlib import Path
import runpy
m=runpy.run_path(str(Path(__file__).with_name('run.py')))
g=m['BASE']['main'].__globals__
assert g['HERE']==Path(__file__).resolve().parent and g['BUDGET']['GPUs']==1 and g['BUDGET']['cpus']==4
rows=[]
for s in (16,18):
    width=4 if s==16 else 8;n=1<<18
    r=dict(s=s,dimension=18,elements=n,width=width,tile_words=8192,section_offset=53,storage_host_payload_bytes=4*8192*width,pointwise_host_payload_bytes=3*8192*width,samples=[])
    for backend in ('cpu','cuda-hybrid'):
        gpu=backend!='cpu'
        r['samples'].append(dict(backend=backend,output_sha256='same',oracle_matches=True,total_seconds=5,pointwise_seconds=1,pointwise_read_calls=64,pointwise_write_calls=32,pointwise_read_bytes=2*n*width,pointwise_write_bytes=n*width,fft_read_bytes=8*n*width,fft_write_bytes=8*n*width,owned_device_bytes=100 if gpu else 0,gpu_tile_calls=100 if gpu else 0,gpu_H2D_payload_bytes=2*n*width if gpu else 0,gpu_D2H_payload_bytes=n*width if gpu else 0))
    rows.append(r)
assert m['verify'](rows)==rows
for mutate in (lambda r:r.pop(),lambda r:r[0]['samples'].pop(),lambda r:r[0]['samples'][0].update(output_sha256='wrong'),lambda r:r[1].update(section_offset=0),lambda r:r[0]['samples'][1].update(pointwise_read_bytes=0),lambda r:r[0]['samples'][1].update(gpu_H2D_payload_bytes=0),lambda r:r[1]['samples'][1].update(owned_device_bytes=513<<20)):
    bad=copy.deepcopy(rows);mutate(bad)
    try:m['verify'](bad)
    except AssertionError:pass
    else:raise AssertionError('invalid product evidence accepted')
print('Streamed product resource/section/hash/traffic/transfer checks passed')
