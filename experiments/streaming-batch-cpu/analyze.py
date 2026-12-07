#!/usr/bin/env python3
"""Verify90560's pinned source and retained batch evidence without a rerun."""
import hashlib
import json
from pathlib import Path
import runpy
import tempfile

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
RUN=HERE/'runs/batch-01'
r=json.loads((RUN/'results.json').read_text())
receipt=json.loads((HERE/'submission-batch-01.json').read_text())
assert r['status']=='passed' and r['job_id']==receipt['job_id']=='90560'
assert r['revision']==receipt['revision']
snapshot=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
with tempfile.TemporaryDirectory() as temporary:
    assert snapshot(r['revision'],Path(temporary))==r['source_sha256']
assert all(c['exit_code']==0 and c['guard'] is None for c in r['commands'])
binary=Path(r['cache'])/'batch-cpu'
assert hashlib.sha256(binary.read_bytes()).hexdigest()==r['binary_sha256']
assert (RUN/'cpu.pprof').stat().st_size>0
rows=[json.loads(line) for line in (RUN/'batch.log').read_text().splitlines()]
assert rows[-1]['event']=='passed' and rows[-1]['cases']==2
cases=[v for v in rows if v['event']=='verified']
assert cases==r['cases'] and [v['s'] for v in cases]==[16,18]
for v in cases:
    assert v['inverse_matches'] and v['vector_length']==1<<v['s'] and v['vectors']==16
    assert abs(v['component_speedup']-v['one_vector_seconds']/v['batched_seconds'])<1e-10
    for stage in ('one-vector','batched','inverse'):
        complete,=[x for x in rows if x['stage']==f"s{v['s']}-{stage}" and x['event']=='completed']
        assert complete['completed_vectors']==complete['total_vectors']==16
analysis=dict(status='passed',job_id='90560',revision=r['revision'],source_files_verified=len(r['source_sha256']),
              elapsed_seconds=r['elapsed_seconds'],cases=cases,
              maximum_sampled_worker_RSS_bytes=next(c['peak_RSS_bytes']for c in r['commands']if c['label']=='batch'),
              evidence_sha256={p.name:hashlib.sha256(p.read_bytes()).hexdigest()for p in RUN.iterdir()if p.is_file()and p.name!='analysis.json'},
              scope='Native64-bit row-vector batch dispatch only; fixed-order component samples, no SSD/full encoding/GPU timing or whole-client speedup')
(RUN/'analysis.json').write_text(json.dumps(analysis,indent=2)+'\n')
print('Verified90560:',len(r['source_sha256']),'source inputs, matched hashes/inverses, CPU profile and limits; no rerun')
