#!/usr/bin/env python3
"""Pure namespace/admission/hash/phase/call coverage preflight; no GPU or Slurm."""
import copy
from pathlib import Path
import runpy
m=runpy.run_path(str(Path(__file__).with_name('run.py')))
g=m['BASE']['main'].__globals__
assert g['HERE']==Path(__file__).resolve().parent and g['BUDGET']['GPUs']==1 and g['BUDGET']['cpus']==4
rows=[]
for s,dim in ((4,8),(6,12),(16,20),(18,20)):
    width=4 if s<=16 else 8;tile=256 if dim<=12 else 8192
    r=dict(s=s,dimension=dim,elements=1<<dim,width=width,tile_words=tile,fused_levels=2 if dim<=12 else 3,storage_host_payload_bytes=4*tile*width,input_sha256='input',forward_sha256='forward',samples=[])
    for backend in ('cpu','cuda-hybrid'):
        for inverse in (False,True):
            r['samples'].append(dict(backend=backend,inverse=inverse,oracle_matches=True,output_sha256='input'if inverse else 'forward',owned_device_bytes=0 if backend=='cpu'else 1<<20,gpu_tile_calls=0 if backend=='cpu'else 10,gpu_H2D_payload_bytes=0 if backend=='cpu'else 100,gpu_D2H_payload_bytes=0 if backend=='cpu'else 100,total_seconds=5,taylor_seconds=1,rows_seconds=1,columns_seconds=1,transpose_seconds=1,read_calls=1,write_calls=1,read_bytes=4*(1<<dim)*width,write_bytes=4*(1<<dim)*width))
    rows.append(r)
assert m['verify'](rows)==rows
for mutate in (lambda r:r.pop(),lambda r:r[0]['samples'].pop(),lambda r:r[0]['samples'][0].update(output_sha256='wrong'),lambda r:r[1]['samples'][0].update(read_calls=0),lambda r:r[2]['samples'][0].update(read_bytes=0),lambda r:r[3]['samples'][0].update(owned_device_bytes=513<<20),lambda r:r[3]['samples'][2].update(write_calls=2)):
    bad=copy.deepcopy(rows);mutate(bad)
    try:m['verify'](bad)
    except AssertionError:pass
    else:raise AssertionError('incomplete/invalid integration evidence accepted')
print('File FFT namespace/resource/coverage/byte/call/hash checks passed')
