#!/usr/bin/env python3
"""Independently verify90706 source, receipt, raw files/profile and pass counts."""
import hashlib
import json
from pathlib import Path
import runpy
import tempfile
import subprocess

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
RUN=HERE/'runs/transpose-01'
r=json.loads((RUN/'results.json').read_text())
receipt=json.loads((HERE/'submission-transpose-01.json').read_text())
assert r['status']=='passed' and r['job_id']==receipt['job_id']=='90706'
assert r['revision']==receipt['revision']
snapshot=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
with tempfile.TemporaryDirectory() as temporary:
    assert snapshot(r['revision'],Path(temporary))==r['source_sha256']
assert all(c['exit_code']==0 and c['guard'] is None for c in r['commands'])
# Historical row-call counts belong to the producing implementation.
source=subprocess.check_output(['git','show',r['revision']+':experiments/streaming-file-transpose/run.py'],cwd=ROOT,text=True)
scope={'__file__':str(HERE/'run.py'),'__name__':'review'}
exec(compile(source,'producing-transpose-runner','exec'),scope)
cases=scope['verify'](json.loads((RUN/'cases.json').read_text()))
assert cases==r['cases'] and (RUN/'cpu.pprof').stat().st_size>0
for name,item in r['payloads'].items():
    p=Path(name)
    assert p.stat().st_size==item['bytes']
    assert hashlib.sha256(p.read_bytes()).hexdigest()==item['sha256']
rows=[]
for case in cases:
    small=[v for v in case['samples']if v['mode']=='small']
    batched=[v for v in case['samples']if v['mode']=='batched']
    ratios=[next(p['total_seconds']for p in small if p['repeat']==v['repeat'])/v['total_seconds']for v in batched]
    rows.append(dict(width=case['width'],small_seconds=[v['total_seconds']for v in small],
                     batched_seconds=[v['total_seconds']for v in batched],paired_component_speedups=ratios,
                     small_buffer_bytes=small[0]['buffer_bytes'],batched_buffer_bytes=batched[0]['buffer_bytes'],
                     output_sha256=batched[0]['output_sha256']))
result=dict(status='passed',job_id=r['job_id'],revision=r['revision'],source_files_verified=len(r['source_sha256']),
            controller_seconds=r['elapsed_seconds'],measurements=rows,
            maximum_sampled_worker_RSS_bytes=next(c['peak_RSS_bytes']for c in r['commands']if c['label']=='transpose'),
            retained_payload_bytes=sum(v['bytes']for v in r['payloads'].values()),
            filesystem=(RUN/'filesystem.log').read_text(),
            evidence_sha256={p.name:hashlib.sha256(p.read_bytes()).hexdigest()for p in RUN.iterdir()if p.is_file()and p.name!='analysis.json'},
            scope='Profiled complete file timings on2048x4096 slots, two reversed-order samples. Warm HPC NFS, not full s16/s18 domains/FFT/encoding/laptop/GPU speedup. Slot bytes/coordinates checked independently; allocation/read/layout/write/fsync included, setup/file create/close/hash checks outside samples.')
(RUN/'analysis.json').write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps({k:v for k,v in result.items()if k not in ('evidence_sha256','filesystem')},indent=2))
