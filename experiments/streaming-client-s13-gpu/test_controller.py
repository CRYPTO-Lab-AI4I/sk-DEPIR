#!/usr/bin/env python3
"""Check GPU-only binding and reject corrupt completed reference reuse."""
import hashlib
import json
from pathlib import Path
import runpy
import tempfile
m=runpy.run_path(str(Path(__file__).with_name('run.py')));cli=m['CLI'];c=m['CONFIG'];g=cli['BASE']['main'].__globals__
assert g['HERE']==Path(__file__).resolve().parent and g['BUDGET']['GPUs']==1
assert len(cli['case_schedule']())==1 and cli['case_schedule']()[0][1:]==('cuda','cuda')
assert c['reference_job_id']=='94092' and c['reference']=='resident-cpp'
reuse=cli['reuse_reference'];scope=reuse.__globals__;original_root,original_config=scope['ROOT'],scope['CONFIG']
try:
 with tempfile.TemporaryDirectory()as temporary:
  root=Path(temporary);prior=root/'source';prior.mkdir();data=prior/'data';data.mkdir()
  profile=root/'experiments/ref/fixture.pprof';profile.parent.mkdir(parents=True);profile.write_bytes(b'old-profile')
  payloads={}
  for name,raw in (('message-packed.bin',b'\x01'),('oracle-packed.bin',b'word')):
   p=data/name;p.write_bytes(raw);payloads[str(p)]=dict(bytes=len(raw),sha256=hashlib.sha256(raw).hexdigest())
  fixture=dict(s=2,t=1,k=2,n=16,reference='resident-cpp',code_sha256='code',output_sha256=payloads[str(data/'oracle-packed.bin')]['sha256'])
  record=dict(status='passed',job_id='94092',revision='a'*40,cache=str(prior),fixture=fixture,payloads=payloads)
  path=profile.parent/'results.json';path.write_text(json.dumps(record))
  cfg=dict(c,s=2,t=1,k=2,n=16,code_sha256='code',reference_results='ref/results.json',reference_results_sha256=hashlib.sha256(path.read_bytes()).hexdigest(),reference_profile_sha256=hashlib.sha256(profile.read_bytes()).hexdigest())
  scope['ROOT']=root;scope['CONFIG']=cfg
  fresh=root/'fresh';fresh.mkdir();out=root/'out';out.mkdir();saved={}
  reuse(fresh,out,saved)
  assert (fresh/'oracle-packed.bin').read_bytes()==b'word' and saved['reference_source']['job_id']=='94092'
  assert (out/'fixture.pprof').read_bytes()==b'old-profile' and json.loads((out/'fixture.json').read_text())==fixture
  for target in (path,data/'message-packed.bin',data/'oracle-packed.bin',profile):
   previous=target.read_bytes();target.write_bytes(previous+b'corrupt')
   try:reuse(fresh,out,{})
   except AssertionError:pass
   else:raise AssertionError('corrupt reference provenance/payload/profile accepted')
   target.write_bytes(previous)
finally:
 scope['ROOT']=original_root;scope['CONFIG']=original_config
print('GPU-only namespace and reused-reference results/input/oracle/profile checks passed')
