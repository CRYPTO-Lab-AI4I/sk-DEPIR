#!/usr/bin/env python3
"""Pure resource/mode/coverage/byte/packing rejection checks, no compute job."""
import copy
from pathlib import Path
import runpy
m=runpy.run_path(str(Path(__file__).with_name('run.py')))
g=m['BASE']['main'].__globals__
assert g['HERE']==Path(__file__).resolve().parent and g['BUDGET']['GPUs']==1 and g['BUDGET']['cpus']==4
rows=[]
for s,k in ((4,29),(6,589)):
    n=1<<(2*s);l=1<<((2*k-2).bit_length())
    r=dict(s=s,t=4,k=k,n=n,prefix_elements=l,code_bytes=25+4*(k+1)+4*n,code_sha256='0'*64,code_verification_seconds=1,samples=[],ordering_samples=[])
    for backend in ('cpu','cuda-hybrid'):
        gpu=backend!='cpu';difference=4*(l+n)
        r['samples'].append(dict(backend=backend,output_sha256='coefficients',oracle_matches=True,total_seconds=5,read_calls=1,write_calls=1,read_bytes=4*n,write_bytes=4*n,owned_device_bytes=100 if gpu else 0,gpu_tile_calls=100 if gpu else 0,gpu_H2D_payload_bytes=2*difference if gpu else 0,gpu_D2H_payload_bytes=difference if gpu else 0))
        for mode in ('radix','bucket'):
            passes=(2*s+3)//4 if mode=='radix'else 1
            r['ordering_samples'].append(dict(backend=backend,mode=mode,output_sha256='packed',oracle_matches=True,total_seconds=1,tag_seconds=.2,native_tag_seconds=.1,partition_seconds=.2,pack_seconds=.2,sync_seconds=.1,packed_bytes=n*s//8,host_payload_bytes=65536,read_calls=1,write_calls=1,partition_passes=passes,read_bytes=4*(n-1)+(passes+1)*8*n,write_bytes=(passes+1)*8*n+n*s//8))
    rows.append(r)
comparison=dict(s=10,n=1<<20,samples=[]);n=comparison['n']
for mode in ('radix','bucket'):
    for repeat in (0,1):
        passes=3 if mode=='radix'else 1
        comparison['samples'].append(dict(mode=mode,repeat=repeat,output_sha256='synthetic',oracle_matches=True,total_seconds=1,tag_seconds=.2,native_tag_seconds=.1,partition_seconds=.2,pack_seconds=.2,sync_seconds=.1,packed_bytes=n*10//8,host_payload_bytes=6<<20,read_calls=1,write_calls=1,partition_passes=passes,read_bytes=4*(n-1)+(passes+1)*8*n,write_bytes=(passes+1)*8*n+n*10//8))
assert m['verify'](rows,comparison)==(rows,comparison)
for mutate in (lambda r,c:r[0]['ordering_samples'].pop(),lambda r,c:r[1]['ordering_samples'][0].update(output_sha256='bad'),lambda r,c:c['samples'].pop(),lambda r,c:c['samples'][0].update(read_bytes=0),lambda r,c:r[0]['ordering_samples'][0].update(packed_bytes=0),lambda r,c:r[1]['samples'][1].update(gpu_H2D_payload_bytes=0)):
    a,b=copy.deepcopy(rows),copy.deepcopy(comparison);mutate(a,b)
    try:m['verify'](a,b)
    except AssertionError:pass
    else:raise AssertionError('invalid canonical evidence accepted')
print('Canonical output resources/mode/hash/packing/I/O coverage checks passed')
