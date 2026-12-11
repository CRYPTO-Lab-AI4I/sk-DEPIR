#!/usr/bin/env python3
"""Pure CLI boundary/resource/oracle/recovery evidence checks; no scheduler/GPU."""
import copy
from pathlib import Path
import runpy
import subprocess
import sys
import tempfile
import json
m=runpy.run_path(str(Path(__file__).with_name('run.py')))
g=m['BASE']['main'].__globals__
assert g['HERE']==Path(__file__).resolve().parent and g['BUDGET']['GPUs']==1 and g['BUDGET']['cpus']==4
fixture=dict(s=8,t=5,k=7381,n=65536,code_sha256=m['CODE_SHA'],support_sha256=m['SUPPORT_SHA'],input_bytes=7381,packed_output_bytes=65536,output_sha256='oracle')
cases=[]
for backend in ('cpu','cuda'):
 p=dict(Header=dict(ExtensionBytes=4),Options=dict(Output=dict(BucketBits=8,BucketBytes=4096,TagBytes=65536),BackendHostReserve=8<<20,HostBufferLimit=32<<20,Prefix=dict(FuseLevels=6),Full=dict(FuseLevels=6,TileBytes=65536)),EncodingHostBytes=10<<20,ManagedHostReserveBytes=1<<20,WorkspaceBytes=16*65536,DeviceBytes=0 if backend=='cpu'else 64<<20)
 a=dict(Recovered=False,SHA256='oracle',OutputPath='/'+backend+'/encoded.bin',Encoding=dict(PackedInputReadBytes=7381,Output=dict(PackedBytes=65536)),BackendSetupSeconds=1,BackendOwnedHostBytes=4096,BackendOwnedDeviceBytes=0 if backend=='cpu'else 100,Plan=p,TotalSeconds=2)
 b=dict(a,Recovered=True,BackendSetupSeconds=0,BackendOwnedHostBytes=0,BackendOwnedDeviceBytes=0)
 cases.append(dict(backend=backend,dry=dict(mode='dry-run',header_only_unverified=True),fresh=dict(mode='encoded',result=a,wall_seconds=3),reuse=dict(mode='recovered',result=b,wall_seconds=3)))
assert m['verify'](fixture,cases)==cases
for mutate in (lambda r:r.pop(),lambda r:r[0]['dry'].update(cpu_profile='created'),lambda r:r[1]['fresh']['result'].update(SHA256='wrong'),lambda r:r[1]['reuse']['result'].update(BackendSetupSeconds=1),lambda r:r[0]['fresh']['result']['Encoding'].update(PackedInputReadBytes=0)):
 bad=copy.deepcopy(cases);mutate(bad)
 try:m['verify'](fixture,bad)
 except AssertionError:pass
 else:raise AssertionError('invalid CLI/scaling evidence accepted')
print('CLI header-only/resource/retained-s8 oracle/ordinary reuse checks passed')

with tempfile.TemporaryDirectory()as temporary:
 path=Path(temporary)/'report.json'
 child=subprocess.run([sys.executable,str(Path(__file__).with_name('invoke.py')),str(path),sys.executable,'-c','import sys,json;print(json.dumps(dict(ok=1)));print("progress",file=sys.stderr)'],capture_output=True,text=True)
 assert child.returncode==0 and json.loads(path.read_text())=={'ok':1} and 'progress'in child.stderr
 failed=Path(temporary)/'failed.json'
 child=subprocess.run([sys.executable,str(Path(__file__).with_name('invoke.py')),str(failed),sys.executable,'-c','raise SystemExit(7)'],capture_output=True,text=True)
 assert child.returncode==7 and failed.exists()
print('CLI stdout/stderr separation and wrapper exit-code propagation passed')
