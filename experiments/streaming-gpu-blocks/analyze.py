#!/usr/bin/env python3
"""Verify source/plugin/payload/complete transform evidence for both read modes."""
import hashlib
import json
from pathlib import Path
import runpy
import tempfile

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]


def analyze():
    receipt=json.loads((HERE/'submission.json').read_text())
    out=HERE/'runs'/receipt['name']
    r=json.loads((out/'results.json').read_text())
    assert r['status']=='passed' and r['job_id']==receipt['job_id']
    assert r['revision']==receipt['revision']
    assert all(c['exit_code']==0 and c['guard'] is None for c in r['commands'])
    snapshot=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
    with tempfile.TemporaryDirectory() as temporary:assert snapshot(r['revision'],Path(temporary))==r['source_sha256']
    def digest(path):
        with path.open('rb') as stream:return hashlib.file_digest(stream,'sha256').hexdigest()
    library=r['library'];assert Path(library['path']).stat().st_size==library['bytes']
    assert digest(Path(library['path']))==library['sha256']
    rows=runpy.run_path(str(HERE/'run.py'))['verify'](r['cases'])
    assert rows==json.loads((out/'cases.json').read_text())
    assert (out/'cpu.pprof').stat().st_size>0
    for name,item in r['payloads'].items():
        path=Path(name);assert path.stat().st_size==item['bytes']
        assert digest(path)==item['sha256']
    assert 'ERROR SUMMARY: 0 errors' in (out/'gpu-block-memcheck.log').read_text()
    assert 'PASS: TestStreamingGPUBlocks/s18-dim36' in (out/'gpu-block-checks.log').read_text()
    summaries=[]
    for a,b in zip(rows[:3],rows[3:]):
        for backend in ('cpu','cuda-hybrid'):
            old=sum(x['total_seconds'] for x in a['samples'] if x['backend']==backend)/2
            new=sum(x['total_seconds'] for x in b['samples'] if x['backend']==backend)/2
            added=[y['gpu_H2D_payload_bytes']-x['gpu_H2D_payload_bytes'] for x,y in zip(a['samples'],b['samples']) if x['backend']==backend]
            summaries.append(dict(label=a['label'],backend=backend,cpu_blocks_seconds=old,gpu_blocks_seconds=new,
                reduction_percent=100*(1-new/old),extra_H2D_MiB_per_transform=added[0]/2**20,extra_D2H_MiB_per_transform=added[0]/2**20))
    result=dict(status='verified',job_id=r['job_id'],revision=r['revision'],source_files=len(r['source_sha256']),
        payloads=len(r['payloads']),controller_seconds=r['elapsed_seconds'],rows=summaries,
        limitations='Fixed-order CPU-blocks then GPU-blocks, one forward/inverse per case/backend, profiled warm HPC NFS dimension22; no full-size/statistical/SSD/consumer-GPU ETA or physical-memory minimum.')
    (out/'analysis.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(result,indent=2))
    return result


if __name__=='__main__':analyze()
