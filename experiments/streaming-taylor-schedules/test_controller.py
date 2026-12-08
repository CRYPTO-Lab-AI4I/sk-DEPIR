#!/usr/bin/env python3
"""Check shared schedule coverage, isolated namespaces and fusion evidence."""
import copy
from pathlib import Path
import runpy
m=runpy.run_path(str(Path(__file__).with_name('run.py')));cli=m['CLI'];c=m['CONFIG']
assert cli['BASE']['main'].__globals__['HERE']==Path(__file__).resolve().parent
assert cli['workload'].__globals__['CONFIG']==c
expected=cli['case_schedule']()
assert [(s['fuse_levels'],b,label)for s,b,label in expected]==[(8,'cpu','f8-cpu'),(8,'cuda','f8-cuda'),(10,'cpu','f10-cpu'),(10,'cuda','f10-cuda')]
fixture={k:c[k]for k in ('s','t','k','n','code_sha256','support_sha256')}
fixture.update(input_bytes=183302,packed_output_bytes=1310720,output_sha256='oracle')
cases=[]
for schedule,backend,label in expected:
 assert schedule['tile_bytes']==4<<20 and schedule['transpose_edge']==1024
 assert 1024<<schedule['fuse_levels']<=schedule['tile_bytes']//4
 p=dict(Options=dict(BackendHostReserve=8<<20,HostBufferLimit=32<<20,Prefix=dict(FuseLevels=schedule['fuse_levels']),Full=dict(FuseLevels=schedule['fuse_levels'],TileBytes=4<<20)),EncodingHostBytes=25<<20,ManagedHostReserveBytes=1<<20,WorkspaceBytes=16*c['n'],DeviceBytes=0 if backend=='cpu'else 76<<20)
 a=dict(Recovered=False,SHA256='oracle',OutputPath='/'+label+'/encoded.bin',Encoding=dict(PackedInputReadBytes=183302,Output=dict(PackedBytes=1310720)),BackendSetupSeconds=1,BackendOwnedHostBytes=100,BackendOwnedDeviceBytes=0 if backend=='cpu'else 100,Plan=p,TotalSeconds=2)
 b=dict(a,Recovered=True,BackendSetupSeconds=0,BackendOwnedHostBytes=0,BackendOwnedDeviceBytes=0)
 cases.append(dict(backend=backend,label=label,dry=dict(mode='dry-run',header_only_unverified=True),fresh=dict(mode='encoded',result=a,wall_seconds=3),reuse=dict(mode='recovered',result=b,wall_seconds=3)))
assert cli['verify'](fixture,cases)==cases
for mutate in (lambda r:r.pop(),lambda r:r[2].update(label='f8-cpu'),lambda r:r[2]['fresh']['result']['Plan']['Options']['Full'].update(FuseLevels=8)):
 bad=copy.deepcopy(cases);mutate(bad)
 try:cli['verify'](fixture,bad)
 except AssertionError:pass
 else:raise AssertionError('missing/mixed schedule evidence accepted')
print('Shared schedule coverage, isolated output namespaces and exact fusion checks passed')
