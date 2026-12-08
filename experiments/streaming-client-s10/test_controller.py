#!/usr/bin/env python3
"""Check shared runner binding, packed extents and wide historical support."""
import copy
from pathlib import Path
import runpy
m=runpy.run_path(str(Path(__file__).with_name('run.py')))
c=m['CONFIG'];cli=m['CLI'];g=cli['BASE']['main'].__globals__
assert g['HERE']==Path(__file__).resolve().parent
assert g['BUDGET']['GPUs']==1 and g['BUDGET']['cpus']==4
assert cli['workload'].__globals__ is cli['verify'].__globals__
assert cli['verify'].__globals__['CONFIG']==c
assert c['support_width']==8 and (c['k']*c['s']+7)//8==183302
assert c['n']*c['s']//8==1310720
# Full transform needs 1024*2^8 words; it fits exactly in the 1 MiB tile.
assert 1024<<c['fuse_levels']==c['tile_bytes']//4
fixture={k:c[k]for k in ('s','t','k','n','code_sha256','support_sha256')}
fixture.update(input_bytes=183302,packed_output_bytes=1310720,output_sha256='oracle')
cases=[]
for backend in ('cpu','cuda'):
 p=dict(Options=dict(BackendHostReserve=8<<20,HostBufferLimit=32<<20,Prefix=dict(FuseLevels=8),Full=dict(FuseLevels=8,TileBytes=1<<20)),EncodingHostBytes=14<<20,ManagedHostReserveBytes=1<<20,WorkspaceBytes=16*c['n'],DeviceBytes=0 if backend=='cpu'else 68<<20)
 a=dict(Recovered=False,SHA256='oracle',OutputPath='/'+backend+'/encoded.bin',Encoding=dict(PackedInputReadBytes=183302,Output=dict(PackedBytes=1310720)),BackendSetupSeconds=1,BackendOwnedHostBytes=100,BackendOwnedDeviceBytes=0 if backend=='cpu'else 100,Plan=p,TotalSeconds=2)
 b=dict(a,Recovered=True,BackendSetupSeconds=0,BackendOwnedHostBytes=0,BackendOwnedDeviceBytes=0)
 cases.append(dict(backend=backend,dry=dict(mode='dry-run',header_only_unverified=True),fresh=dict(mode='encoded',result=a,wall_seconds=3),reuse=dict(mode='recovered',result=b,wall_seconds=3)))
assert cli['verify'](fixture,cases)==cases
bad=copy.deepcopy(cases);bad[0]['fresh']['result']['Encoding']['PackedInputReadBytes']=c['k']
try:cli['verify'](fixture,bad)
except AssertionError:pass
else:raise AssertionError('unpacked byte count accepted')
print('Shared s10 runner, support width, fused tile and non-byte-aligned evidence checks passed')
