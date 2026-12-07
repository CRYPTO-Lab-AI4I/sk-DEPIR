#!/usr/bin/env python3
"""Verify saved dense tile evidence/source/files; no compute rerun or Slurm calls."""
import argparse
import hashlib
import json
from pathlib import Path
import runpy
import tempfile

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
parser=argparse.ArgumentParser(description=__doc__)
parser.add_argument('run',choices=('dense-01','layout-01'),nargs='?',default='dense-01')
name=parser.parse_args().run
RUN=HERE/'runs'/name
r=json.loads((RUN/'results.json').read_text())
receipt=json.loads((HERE/f'submission-{name}.json').read_text())
assert r['status']=='passed' and r['job_id']==receipt['job_id']
assert r['revision']==receipt['revision']
snapshot=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
with tempfile.TemporaryDirectory() as temporary:
    assert snapshot(r['revision'],Path(temporary))==r['source_sha256']
assert all(c['exit_code']==0 and c['guard'] is None for c in r['commands'])
cases=runpy.run_path(str(HERE/'run.py'))['verify'](json.loads((RUN/'dense-tiles.json').read_text()))
assert cases==r['cases'] and (RUN/'cpu.pprof').stat().st_size>0
for name,item in r['payloads'].items():
    p=Path(name);assert p.stat().st_size==item['bytes']
    assert hashlib.sha256(p.read_bytes()).hexdigest()==item['sha256']
rows=[]
for case in cases:
    layouts=sorted({v.get('layout','original') for v in case['samples']})
    for layout in layouts:
        for backend in ('cpu','cuda'):
            samples=[v for v in case['samples']if v['backend']==backend and v.get('layout','original')==layout]
            row=dict(s=case['s'],backend=backend,
                     total_seconds=[v['total_seconds']for v in samples],
                     layout_operation_seconds=[v['layout_operation_seconds']for v in samples],
                     output_sha256=samples[0]['output_sha256'])
            if layout!='original':
                row.update(layout=layout,
                           backend_call_seconds=[v['backend_call_seconds']for v in samples],
                           layout_overhead_seconds=[v['layout_overhead_seconds']for v in samples])
            rows.append(row)
result=dict(status='passed',job_id=r['job_id'],revision=r['revision'],source_files_verified=len(r['source_sha256']),
            controller_seconds=r['elapsed_seconds'],measurements=rows,
            maximum_sampled_worker_RSS_bytes=next(c['peak_RSS_bytes']for c in r['commands']if c['label']=='tiles'),
            maximum_retained_owned_GPU_bytes=max(v['owned_device_bytes']for c in cases for v in c['samples']),
            retained_payload_bytes=sum(v['bytes']for v in r['payloads'].values()),
            filesystem=(RUN/'filesystem.log').read_text(),
            evidence_sha256={p.name:hashlib.sha256(p.read_bytes()).hexdigest()for p in RUN.iterdir()if p.is_file()and p.name!='analysis.json'},
            scope='Two reversed-order samples/backend for dense32-row tiles, complete read/decode/layout/CPU-or-CUDA/pack/write/fsync. Warm NFS, initial allocation effects, separate setup/hash costs; not full FFT/client/SSD or consumer GPU baseline. CPU samples keep the initialized GPU object alive; device ownership field is retained process state, not CPU requirement.')
(RUN/'analysis.json').write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps({k:v for k,v in result.items()if k not in ('evidence_sha256','filesystem')},indent=2))
