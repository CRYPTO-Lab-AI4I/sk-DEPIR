#!/usr/bin/env python3
"""Pure combined-plan/complete-output/physical-read rejection checks."""
import copy
from pathlib import Path
import runpy
m=runpy.run_path(str(Path(__file__).with_name('run.py')))
g=m['BASE']['main'].__globals__
assert g['HERE']==Path(__file__).resolve().parent and g['BUDGET']['GPUs']==1 and g['BUDGET']['cpus']==4
rows=[]
for s,k in ((4,29),(6,589)):
 n=1<<(2*s);packed=(k*s+7)//8;size=n*s//8;code=25+4*(k+1)+4*n
 r=dict(s=s,t=4,k=k,n=n,packed_input=True,input_bytes=packed,input_staging_bytes=193,code_bytes=code,samples=[])
 for backend in ('cpu','cuda-hybrid'):
  gpu=backend!='cpu'
  p=dict(PackedInputBytes=packed,PackedOutputBytes=size,WorkspaceBytes=16*n,ArtifactBytes=code,InputStagingBytes=193,CPUVectorScratchBytes=1024,HostPayloadBytes=20000,DevicePayloadBytes=2000 if gpu else 0,Options=dict(HostLimit=30000,BackendHostReserve=1000,Backend='cuda'if gpu else 'cpu',DeviceReserve=1000 if gpu else 0),Output=dict(Options=dict(Mode='bucket'),Passes=1,ReadBytes=4*(n-1)+16*n,WriteBytes=16*n+size))
  p['LocalFileBytes']=16*n+size+packed+code
  stats=dict(SHA256='packed',TotalSeconds=3,CoefficientSeconds=1,OutputSeconds=1,PackedInputReadBytes=packed,PackedInputReadCalls=(k+255)//256,Coefficients=dict(ReadBytes=4*n,WriteBytes=4*n),Output=dict(SHA256='packed',PackedBytes=size,ReadBytes=p['Output']['ReadBytes'],WriteBytes=p['Output']['WriteBytes']))
  r['samples'].append(dict(backend=backend,plan=p,stats=stats,oracle_matches=True,output_sha256='packed',owned_device_bytes=100 if gpu else 0))
 rows.append(r)
assert m['verify'](rows)==rows
for mutate in (lambda r:r.pop(),lambda r:r[0]['samples'][0]['stats'].update(SHA256='wrong'),lambda r:r[1]['samples'][0]['plan'].update(HostPayloadBytes=40000),lambda r:r[1]['samples'][1].update(owned_device_bytes=3000),lambda r:r[0]['samples'][0]['stats'].update(PackedInputReadBytes=0),lambda r:r[0]['samples'][1]['plan'].update(LocalFileBytes=1)):
 bad=copy.deepcopy(rows);mutate(bad)
 try:m['verify'](bad)
 except AssertionError:pass
 else:raise AssertionError('invalid complete-client evidence accepted')
print('Complete-client namespace/combined budget/source/output/I/O checks passed')
