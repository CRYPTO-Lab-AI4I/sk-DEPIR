#!/usr/bin/env python3
"""Check prepared8-GiB/40-minute staged s14 budget and historical-oracle binding."""
import copy
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
for filename,backend in (('run.py','cpu'),('run-gpu.py','cuda')):
 m=runpy.run_path(str(HERE/filename));cli=m['CLI'];c=m['CONFIG'];g=cli['BASE']['main'].__globals__
 assert g['HERE']==HERE and g['BUDGET']['cache_GiB']==8
 assert g['BUDGET']['worker_seconds']==1200<g['BUDGET']['controller_seconds']==1800<g['BUDGET']['scheduler_seconds']==2400
 assert g['BUDGET']['GPUs']==(backend=='cuda') and g['BUDGET']['host_GiB']==16
 assert len(cli['case_schedule']())==1 and cli['case_schedule']()[0][1:]==(backend,backend)
 assert c['reference']=='historical-packed' and c['message_seed']==71
 assert c['fixture_test']=='TestStreamingSeededInputFixture' and not c.get('reference_results')
 assert 8192<<c['prefix_fuse_levels']==c['tile_bytes']//4 and 16384<<c['fuse_levels']==c['tile_bytes']//4
 input_bytes=(c['k']*14+7)//8;output_bytes=c['n']*14//8
 assert input_bytes==89208569 and output_bytes==469762048
 assert 1277647153+input_bytes+2*output_bytes+16*c['n']<7<<30
 fixture={k:c[k]for k in ('s','t','k','n','code_sha256','support_sha256')}
 fixture.update(input_bytes=input_bytes,packed_output_bytes=output_bytes,output_sha256=c['oracle_sha256'],reference='historical-packed',reference_workspace_bytes=0,reference_seconds=0)
 p=dict(Header=dict(ExtensionBytes=4),Options=dict(Output=dict(BucketBits=8,TagBytes=65536,BucketBytes=4096),BackendHostReserve=8<<20,HostBufferLimit=512<<20,Prefix=dict(FuseLevels=11),Full=dict(FuseLevels=10,TileBytes=64<<20)),EncodingHostBytes=300<<20,ManagedHostReserveBytes=1<<20,WorkspaceBytes=16*c['n'],DeviceBytes=0 if backend=='cpu'else 320<<20)
 a=dict(Recovered=False,SHA256=c['oracle_sha256'],OutputPath='/'+backend+'/encoded.bin',Encoding=dict(PackedInputReadBytes=input_bytes,Output=dict(PackedBytes=output_bytes)),BackendSetupSeconds=1,BackendOwnedHostBytes=100,BackendOwnedDeviceBytes=0 if backend=='cpu'else 100,Plan=p,TotalSeconds=2)
 b=dict(a,Recovered=True,BackendSetupSeconds=0,BackendOwnedHostBytes=0,BackendOwnedDeviceBytes=0)
 cases=[dict(backend=backend,label=backend,dry=dict(mode='dry-run',header_only_unverified=True),fresh=dict(mode='encoded',result=a,wall_seconds=3),reuse=dict(mode='recovered',result=b,wall_seconds=3))]
 assert cli['verify'](fixture,cases)==cases
 bad=dict(fixture,reference_seconds=100)
 try:cli['verify'](bad,cases)
 except AssertionError:pass
 else:raise AssertionError('historical oracle misreported as new reference allowed')
print('Prepared staged s14 storage/deadline/packing/historical-reference checks passed; no admission inferred')
