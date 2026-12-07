#!/usr/bin/env python3
"""No execution: resource/source/field/phase/traffic/transfer validation."""
import copy
from pathlib import Path
import runpy
m=runpy.run_path(str(Path(__file__).with_name('run.py')))
g=m['BASE']['main'].__globals__
assert g['HERE']==Path(__file__).resolve().parent and g['BUDGET']['GPUs']==1 and g['BUDGET']['cpus']==4
rows=[]
for s,k in ((4,17),(6,257)):
    n=1<<(2*s);l=1<<((2*k-2).bit_length())
    r=dict(s=s,t=4,k=k,n=n,prefix_elements=l,code_bytes=25+4*(k+1)+4*n,code_sha256='0'*64,code_verification_seconds=1,samples=[])
    for backend in ('cpu','cuda-hybrid'):
        gpu=backend!='cpu';difference=4*(l+n)
        r['samples'].append(dict(backend=backend,output_sha256='same',oracle_matches=True,total_seconds=5,read_calls=1,write_calls=1,read_bytes=4*n,write_bytes=4*n,owned_device_bytes=100 if gpu else 0,gpu_tile_calls=100 if gpu else 0,gpu_H2D_payload_bytes=2*difference if gpu else 0,gpu_D2H_payload_bytes=difference if gpu else 0))
    rows.append(r)
assert m['verify'](rows)==rows
for mutate in (lambda r:r.pop(),lambda r:r[0]['samples'].pop(),lambda r:r[0]['samples'][0].update(output_sha256='wrong'),lambda r:r[1].update(code_bytes=1),lambda r:r[1]['samples'][1].update(gpu_H2D_payload_bytes=0),lambda r:r[0]['samples'][1].update(read_calls=2),lambda r:r[0]['samples'][1].update(owned_device_bytes=513<<20)):
    bad=copy.deepcopy(rows);mutate(bad)
    try:m['verify'](bad)
    except AssertionError:pass
    else:raise AssertionError('invalid coefficient evidence accepted')
print('Verified coefficient resource/source/oracle/traffic/transfer checks passed')
