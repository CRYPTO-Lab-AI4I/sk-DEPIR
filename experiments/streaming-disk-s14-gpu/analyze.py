#!/usr/bin/env python3
"""Verify s14 saved source/owned hashes and complete encoding/recovery evidence."""
import hashlib
import json
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent

def analyze():
    out=HERE/'runs/disk-01';result=json.loads((out/'results.json').read_text());receipt=json.loads((HERE/'submission.json').read_text())
    assert result['status']=='passed' and result['job_id']==receipt['job_id']=='94483' and result['revision']==receipt['revision']
    assert all(c['exit_code']==0 and c['guard']is None for c in result['commands'])
    runpy.run_path(str(HERE/'run.py'))['CLI']['verify'](result['fixture'],result['cases'])
    for name,item in result['payloads'].items():
        path=Path(name);assert path.stat().st_size==item['bytes']
        with path.open('rb')as f:assert hashlib.file_digest(f,'sha256').hexdigest()==item['sha256']
    original=result['borrowed_code'];path=Path(original['path']);assert path.stat().st_size==original['bytes']
    with path.open('rb')as f:assert hashlib.file_digest(f,'sha256').hexdigest()==original['sha256']
    assert 'PASS: TestStreamingBorrowedPackedFixture' in (out/'fixture-checks.log').read_text()
    c=result['cases'][0];a=c['fresh']['result'];e=a['Encoding'];o=e['Output']
    assert len(result['cases'])==1 and o['PeakWorkAndOutputBytes']==1<<30
    return dict(job_id=result['job_id'],revision=result['revision'],status='verified',owned_payload_hashes=len(result['payloads']),borrowed_code_verified=original,controller_seconds=result['elapsed_seconds'],s=14,backend='cuda',CLI_seconds=c['fresh']['wall_seconds'],encoding_seconds=e['TotalSeconds'],coefficients_seconds=e['CoefficientSeconds'],output_seconds=e['OutputSeconds'],sampled_process_group_RSS_MiB=next(x['peak_RSS_bytes']/2**20 for x in result['commands']if x['label']=='disk-cuda-fresh'),planned_encoding_host_MiB=a['Plan']['EncodingHostBytes']/2**20,owned_GPU_MiB=a['BackendOwnedDeviceBytes']/2**20,observed_work_plus_output_GiB=o['PeakWorkAndOutputBytes']/2**30,serialized_read_write_bytes=sum(e[p][k]for p in ('Coefficients','Output')for k in ('ReadBytes','WriteBytes')),output_file_calls=o['ReadCalls']+o['WriteCalls'],output_sha256=a['SHA256'],limitations='Single profiled warm HPC NFS run; historical native output shares arithmetic and was not recomputed. Borrowed source remains existing storage, not newly allocated. No full-size/laptop/SSD/physical-peak result.')

if __name__=='__main__':
    result=analyze();(HERE/'runs/disk-01/analysis.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps({k:v for k,v in result.items()if k not in ('borrowed_code_verified',)},indent=2))
