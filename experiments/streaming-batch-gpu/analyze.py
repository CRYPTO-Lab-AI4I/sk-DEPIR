#!/usr/bin/env python3
"""Verify90693's source and GPU/CPU-oracle evidence; no CUDA execution or polling."""
import hashlib
import json
from pathlib import Path
import runpy
import tempfile

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
RUN=HERE/'runs/tiles-02'
r=json.loads((RUN/'results.json').read_text())
receipt=json.loads((HERE/'submission-tiles-02.json').read_text())
assert r['status']=='passed' and r['job_id']==receipt['job_id']=='90693'
assert r['revision']==receipt['revision']
snapshot=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
with tempfile.TemporaryDirectory() as temporary:
    assert snapshot(r['revision'],Path(temporary))==r['source_sha256']
assert all(c['exit_code']==0 and c['guard'] is None for c in r['commands'])
verify=runpy.run_path(str(HERE/'run.py'))['verify']
normal=verify(RUN/'normal.log');sanitized=verify(RUN/'memcheck.log')
assert normal==r['normal'] and sanitized==r['sanitized']
assert normal==json.loads((RUN/'normal-results.json').read_text())
summary=(RUN/'memcheck.log').read_text()
assert summary.count('ERROR SUMMARY: 0 errors')==1
assert summary.count('LEAK SUMMARY: 0 bytes leaked in 0 allocations')==1
cache=Path(r['cache'])
assert hashlib.sha256((cache/'gpu-check').read_bytes()).hexdigest()==r['binary_sha256']
assert (RUN/'fixtures.pprof').stat().st_size>0 and (RUN/'native-profile.log').stat().st_size>0
assert len(list(cache.glob('native-profile.*')))>=2
large=[dict(s=v['s'],columns=v['columns'],first=v['first'],vector_length=v['length'],
            vectors=v['vectors'],legacy_complete_seconds=v['legacy_complete_seconds'],
            parallel_complete_seconds=v['parallel_complete_seconds'],
            component_ratio=v['legacy_complete_seconds']/v['parallel_complete_seconds'],
            parallel_owned_bytes=v['parallel_owned_bytes'],roundtrip_bytes=v['roundtrip_bytes'])
       for v in normal if v['dimension']==2*v['s'] and v['s']>=16]
analysis=dict(status='passed',job_id='90693',revision=r['revision'],source_files_verified=len(r['source_sha256']),
              normal_cases=len(normal),small_sanitized_cases=len(sanitized),sanitizer_errors=0,leaked_bytes=0,
              controller_seconds=r['elapsed_seconds'],large_vector_cases=large,
              maximum_owned_device_bytes=max(v['parallel_owned_bytes']for v in normal),
              maximum_sampled_normal_RSS_bytes=next(c['peak_RSS_bytes']for c in r['commands']if c['label']=='normal'),
              cache_sha256={p.name:hashlib.sha256(p.read_bytes()).hexdigest()for p in cache.iterdir()if p.is_file()},
              evidence_sha256={p.name:hashlib.sha256(p.read_bytes()).hexdigest()for p in RUN.iterdir()if p.is_file()and p.name!='analysis.json'},
              scope='Fixed-order component samples on oneH200; complete calls include uploads/downloads. Large-vector inputs degree-three sparse, not dense database encoding. Normal large coverage; sanitizer small only. No SSD/fullclient/laptop timing or new s18 ETA.')
(RUN/'analysis.json').write_text(json.dumps(analysis,indent=2)+'\n')
print(json.dumps({k:v for k,v in analysis.items()if k not in ['cache_sha256','evidence_sha256']},indent=2))
