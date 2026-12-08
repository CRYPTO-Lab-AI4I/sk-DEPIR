#!/usr/bin/env python3
"""Check CPU-only s13 admission, phase-specific fusion and exact packed storage."""
import copy
from pathlib import Path
import runpy
m=runpy.run_path(str(Path(__file__).with_name('run.py')));cli=m['CLI'];c=m['CONFIG'];g=cli['BASE']['main'].__globals__
assert g['HERE']==Path(__file__).resolve().parent and g['BUDGET']['GPUs']==0
assert cli['case_schedule']()[0][1:] == ('cpu','cpu') and len(cli['case_schedule']())==1
assert c['reference']=='resident-cpp' and not c['support_sha256']
assert 4096<<c['prefix_fuse_levels']<=c['tile_bytes']//4
assert 8192<<c['fuse_levels']<=c['tile_bytes']//4
input_bytes=(c['k']*13+7)//8;output_bytes=c['n']*13//8
assert input_bytes==19380457 and output_bytes==109051904
assert 316141225+input_bytes+2*output_bytes+16*c['n']<1800<<20
fixture={k:c[k]for k in ('s','t','k','n','code_sha256','support_sha256')}
fixture.update(input_bytes=input_bytes,packed_output_bytes=output_bytes,output_sha256='oracle',reference='resident-cpp',reference_workspace_bytes=2<<30)
p=dict(Options=dict(BackendHostReserve=8<<20,HostBufferLimit=32<<20,Prefix=dict(FuseLevels=8),Full=dict(FuseLevels=7,TileBytes=4<<20)),EncodingHostBytes=26<<20,ManagedHostReserveBytes=1<<20,WorkspaceBytes=16*c['n'],DeviceBytes=0)
a=dict(Recovered=False,SHA256='oracle',OutputPath='/cpu/encoded.bin',Encoding=dict(PackedInputReadBytes=input_bytes,Output=dict(PackedBytes=output_bytes)),BackendSetupSeconds=1,BackendOwnedHostBytes=100,BackendOwnedDeviceBytes=0,Plan=p,TotalSeconds=2)
b=dict(a,Recovered=True,BackendSetupSeconds=0,BackendOwnedHostBytes=0,BackendOwnedDeviceBytes=0)
cases=[dict(backend='cpu',label='cpu',dry=dict(mode='dry-run',header_only_unverified=True),fresh=dict(mode='encoded',result=a,wall_seconds=3),reuse=dict(mode='recovered',result=b,wall_seconds=3))]
assert cli['verify'](fixture,cases)==cases
bad=copy.deepcopy(cases);bad[0]['fresh']['result']['Plan']['Options']['Full']['FuseLevels']=8
try:cli['verify'](fixture,bad)
except AssertionError:pass
else:raise AssertionError('oversized full fusion accepted')
print('CPU-only retained s13, phase-specific fusion and packed storage checks passed')
