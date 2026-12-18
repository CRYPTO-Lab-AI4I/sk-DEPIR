#!/usr/bin/env python3
"""Verify true-stride samples and reconstruct the captured active pattern."""
import hashlib
import json
from pathlib import Path
import runpy
import tempfile

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]


def expected_hash(edge):
    h=hashlib.sha256()
    for role in (0,1):
        for first in range(0,edge*edge,8192):
            h.update(b''.join(((role<<30)^(j*13)^7).to_bytes(5,'little')for j in range(first,min(first+8192,edge*edge))))
    return h.hexdigest()


def main():
    receipt=json.loads((HERE/'submission.json').read_text());out=ROOT/receipt['results']
    r=json.loads((out/'results.json').read_text())
    assert r['status']=='passed' and r['job_id']==receipt['job_id'] and r['revision']==receipt['revision']
    assert all(c['exit_code']==0 and c['guard']is None for c in r['commands'])
    snapshot=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
    with tempfile.TemporaryDirectory()as d:assert snapshot(r['revision'],Path(d))==r['source_sha256']
    if r.get('skipped'):
        a=dict(status='skipped',reason=r['skipped'])
    else:
        assert hashlib.sha256(Path(r['binary']['path']).read_bytes()).hexdigest()==r['binary']['sha256']
        assert (out/'cpu.pprof').stat().st_size>0
        rows=runpy.run_path(str(HERE/'run.py'))['verify'](r['cases'])
        expected=expected_hash(2048)
        for row in rows:
            p=Path(row['active_path']);seal=r['payloads'][str(p)]
            with p.open('rb')as f:digest=hashlib.file_digest(f,'sha256').hexdigest()
            assert p.stat().st_size==seal['bytes']==row['active_bytes'] and digest==seal['sha256']==expected
        a=dict(status='verified',job_id=r['job_id'],revision=r['revision'],filesystem=r['filesystem'],
            controller_seconds=r['elapsed_seconds'],rows=rows,
            scope='Sparse-band actual-stride host I/O only;eviction advice is not proof of cold device caches or full-size/consumer performance.')
    (out/'analysis.json').write_text(json.dumps(a,indent=2)+'\n');print(json.dumps(a,indent=2))


if __name__=='__main__':main()
