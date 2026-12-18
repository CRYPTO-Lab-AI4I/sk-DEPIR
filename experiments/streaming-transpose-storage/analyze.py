#!/usr/bin/env python3
"""Verify source/binary/payload/coordinate/clock evidence and summarize phases."""
import hashlib
import json
from pathlib import Path
import runpy
import tempfile

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]


def main():
    receipt=json.loads((HERE/'submission.json').read_text())
    out=ROOT/receipt['results'];r=json.loads((out/'results.json').read_text())
    assert r['job_id']==receipt['job_id'] and r['revision']==receipt['revision'] and r['status']=='passed'
    assert all(c['exit_code']==0 and c['guard'] is None for c in r['commands'])
    snapshot=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
    with tempfile.TemporaryDirectory()as d:assert snapshot(r['revision'],Path(d))==r['source_sha256']
    assert hashlib.sha256(Path(r['binary']['path']).read_bytes()).hexdigest()==r['binary']['sha256']
    for name,p in r['payloads'].items():
        with Path(name).open('rb') as f:digest=hashlib.file_digest(f,'sha256').hexdigest()
        assert Path(name).stat().st_size==p['bytes'] and digest==p['sha256']
    assert (out/'cpu.pprof').stat().st_size>0
    rows=runpy.run_path(str(HERE/'run.py'))['verify'](r['cases'])
    assert rows==json.loads((out/'cases.json').read_text())
    result=dict(status='verified',job_id=r['job_id'],revision=r['revision'],
        controller_seconds=r['elapsed_seconds'],source_files=len(r['source_sha256']),payloads=len(r['payloads']),
        rows=[dict(shape=[v['rows'],v['columns']],edge=v['edge'],field_bits=v['field_bits'],cache_percent=v['cache_percent'],
            samples=[dict(observed=s['observed'],inverse=s['inverse'],seconds=s['seconds'],flush_seconds=s['flush_seconds'],
                read_seconds=s['stats']['Read']/1e9,layout_seconds=s['stats']['Layout']/1e9,
                write_seconds=s['stats']['Write']/1e9,allocation_bytes=s['allocation_bytes'],
                allocation_count=s['allocation_count'])for s in v['samples']])for v in rows],
        scope='Shared host-only diagnostic;warm HPC storage/file-cache and timing perturbation,not physical disk/consumer/full-encoding calibration.')
    (out/'analysis.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(result,indent=2))


if __name__=='__main__':main()
