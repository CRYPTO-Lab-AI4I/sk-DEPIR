#!/usr/bin/env python3
"""Verify the completed small-case receipt, payloads and shared assertions."""
import hashlib
import json
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]

def analyze():
    out=HERE/'runs/reuse-01'
    receipt=json.loads((HERE/'submission.json').read_text())
    result=json.loads((out/'results.json').read_text())
    assert result['status']=='passed' and result['job_id']==receipt['job_id']=='94467'
    assert result['revision']==receipt['revision']
    assert all(c['exit_code']==0 and c['guard']is None for c in result['commands'])
    runpy.run_path(str(HERE/'run.py'))['verify'](result['cases'])
    for name,item in result['payloads'].items():
        path=Path(name)
        assert path.stat().st_size==item['bytes']
        with path.open('rb')as f:assert hashlib.file_digest(f,'sha256').hexdigest()==item['sha256']
    binary=Path(result['cache'])/'disk-reuse.test'
    with binary.open('rb')as f:assert hashlib.file_digest(f,'sha256').hexdigest()==result['binary_sha256']
    rows=[]
    for r in result['cases']['encodings']:
        for a in r['samples']:
            stats=a['stats'];output=stats['Output']
            rows.append(dict(s=r['s'],reuse=r['reuse'],backend=a['backend'],encoding_seconds=stats['TotalSeconds'],coefficient_seconds=stats['CoefficientSeconds'],output_seconds=stats['OutputSeconds'],logical_read_write_bytes=sum(stats[p][k]for p in ('Coefficients','Output')for k in ('ReadBytes','WriteBytes')),logical_file_calls=sum(stats[p][k]for p in ('Coefficients','Output')for k in ('ReadCalls','WriteCalls')),planned_work_bytes=a['plan']['WorkspaceBytes'],measured_consuming_work_bytes=output.get('PeakWorkBytes'),measured_consuming_work_and_output_bytes=output.get('PeakWorkAndOutputBytes'),output_sha256=a['output_sha256'],owned_device_bytes=a['owned_device_bytes']))
    assert (out/'cpu.pprof').stat().st_size>0
    return dict(job_id=result['job_id'],revision=result['revision'],status='verified',payload_hashes=len(result['payloads']),controller_seconds=result['elapsed_seconds'],validation_seconds=next(c['seconds']for c in result['commands']if c['label']=='validation'),sampled_validation_group_RSS_MiB=next(c['peak_RSS_bytes']for c in result['commands']if c['label']=='validation')/(1<<20),encodings=rows,limitations='Tiny profiled HPC NFS cases; memory is suite process-group sampling, not isolated per-mode peaks; standard work is planned extent, consuming extent is measured logical file length. No full-size runtime or physical allocation result.')

if __name__=='__main__':
    summary=analyze()
    (HERE/'runs/reuse-01/analysis.json').write_text(json.dumps(summary,indent=2)+'\n')
    print(json.dumps({k:v for k,v in summary.items()if k!='encodings'},indent=2))
