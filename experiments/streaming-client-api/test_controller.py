#!/usr/bin/env python3
"""Pure public API resource/recovery/ownership evidence rejection checks."""
import copy
from pathlib import Path
import runpy
m=runpy.run_path(str(Path(__file__).with_name('run.py')))
g=m['BASE']['main'].__globals__
assert g['HERE']==Path(__file__).resolve().parent and g['BUDGET']['GPUs']==1 and g['BUDGET']['cpus']==4
rows=[]
for backend in ('cpu','cuda'):
 plan=dict(Header=dict(Spec=dict(FieldDegree=6),K=589,N=4096),Options=dict(BackendHostReserve=8<<20,HostBufferLimit=32<<20),EncodingHostBytes=9<<20,ManagedHostReserveBytes=1<<20,MetadataDiskBytes=6*65536,WorkspaceBytes=16*4096,PackedInputBytes=442,PackedOutputBytes=3072,ArtifactBytes=18769,DeviceBytes=0 if backend=='cpu'else 64<<20)
 plan['LocalFileBytes']=sum(plan[k]for k in ('WorkspaceBytes','PackedInputBytes','PackedOutputBytes','ArtifactBytes','MetadataDiskBytes'))
 stats=dict(SHA256='packed',TotalSeconds=1,PackedInputReadBytes=442,PackedInputReadCalls=3,Output=dict(PackedBytes=3072))
 initial=dict(Plan=plan,Recovered=False,OutputPath='/'+backend+'/encoded.bin',SHA256='packed',Encoding=stats,BackendSetupSeconds=.1,BackendOwnedHostBytes=100,BackendOwnedDeviceBytes=0 if backend=='cpu'else 100,CodeVerificationSeconds=.1,TotalSeconds=2)
 recovery=dict(initial,Recovered=True,BackendSetupSeconds=0,BackendOwnedHostBytes=0,BackendOwnedDeviceBytes=0)
 rows.append(dict(Backend=backend,OracleMatches=True,Initial=initial,Recovery=recovery))
assert m['verify'](rows)==rows
ordinary=[r['Recovery']for r in rows];assert m['verify_ordinary'](rows,ordinary)==ordinary
for mutate in (lambda r:r.pop(),lambda r:r[0]['Initial'].update(BackendOwnedHostBytes=99<<20),lambda r:r[1]['Recovery'].update(BackendSetupSeconds=1),lambda r:r[1]['Initial'].update(BackendOwnedDeviceBytes=513<<20),lambda r:r[0]['Initial']['Plan'].update(LocalFileBytes=1)):
 bad=copy.deepcopy(rows);mutate(bad)
 try:m['verify'](bad)
 except AssertionError:pass
 else:raise AssertionError('invalid public client evidence accepted')
bad=copy.deepcopy(ordinary);bad[0]['BackendSetupSeconds']=1
try:m['verify_ordinary'](rows,bad)
except AssertionError:pass
else:raise AssertionError('ordinary recovery initialized a backend')
print('Public client resource/ownership/oracle/native-and-ordinary recovery checks passed')
