#!/usr/bin/env python3
"""Independently verify90705 source, receipt, raw files/profile and pass counts."""
import hashlib
import json
from pathlib import Path
import runpy
import tempfile

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
RUN=HERE/'runs/blocks-01'
r=json.loads((RUN/'results.json').read_text())
receipt=json.loads((HERE/'submission-blocks-01.json').read_text())
assert r['status']=='passed' and r['job_id']==receipt['job_id']=='90705'
assert r['revision']==receipt['revision']
snapshot=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
with tempfile.TemporaryDirectory() as temporary:
    assert snapshot(r['revision'],Path(temporary))==r['source_sha256']
assert all(c['exit_code']==0 and c['guard'] is None for c in r['commands'])
cases=runpy.run_path(str(HERE/'run.py'))['verify'](json.loads((RUN/'cases.json').read_text()))
assert cases==r['cases'] and (RUN/'cpu.pprof').stat().st_size>0
for name,item in r['payloads'].items():
    p=Path(name)
    assert p.stat().st_size==item['bytes']
    assert hashlib.sha256(p.read_bytes()).hexdigest()==item['sha256']
rows=[]
for case in cases:
    per=[v for v in case['samples']if v['mode']=='per-level']
    fused=[v for v in case['samples']if v['mode']=='fused']
    ratios=[next(p['total_seconds']for p in per if p['repeat']==v['repeat'])/v['total_seconds']for v in fused]
    rows.append(dict(s=case['s'],per_level_seconds=[v['total_seconds']for v in per],
                     fused_seconds=[v['total_seconds']for v in fused],paired_component_speedups=ratios,
                     fused_backend_call_seconds=[v['backend_call_seconds']for v in fused],
                     explicit_host_payload_bytes=case['host_payload_bytes'],
                     output_sha256=fused[0]['output_sha256']))
result=dict(status='passed',job_id=r['job_id'],revision=r['revision'],source_files_verified=len(r['source_sha256']),
            controller_seconds=r['elapsed_seconds'],measurements=rows,
            maximum_sampled_worker_RSS_bytes=next(c['peak_RSS_bytes']for c in r['commands']if c['label']=='blocks'),
            retained_payload_bytes=sum(v['bytes']for v in r['payloads'].values()),
            filesystem=(RUN/'filesystem.log').read_text(),
            evidence_sha256={p.name:hashlib.sha256(p.read_bytes()).hexdigest()for p in RUN.iterdir()if p.is_file()and p.name!='analysis.json'},
            scope='Profiled complete file timings for four local Taylor levels with identical CPU buffers. Two reversed-order repeats, warm HPC NFS; not high levels/transpose/full FFT/encoding/laptop/GPU speedup. Setup/hash/inverse checks outside sample clocks, inside controller.')
(RUN/'analysis.json').write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps({k:v for k,v in result.items()if k not in ('evidence_sha256','filesystem')},indent=2))
