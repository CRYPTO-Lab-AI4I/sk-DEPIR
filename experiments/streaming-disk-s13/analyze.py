#!/usr/bin/env python3
"""Verify complete s13 disk-saving evidence without touching scheduler state."""
import hashlib
import json
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent

def analyze():
    out=HERE/'runs/disk-01';result=json.loads((out/'results.json').read_text());receipt=json.loads((HERE/'submission.json').read_text())
    assert result['status']=='passed' and result['job_id']==receipt['job_id']=='94480' and result['revision']==receipt['revision']
    assert all(c['exit_code']==0 and c['guard']is None for c in result['commands'])
    runpy.run_path(str(HERE/'run.py'))['CLI']['verify'](result['fixture'],result['cases'])
    for name,item in result['payloads'].items():
        path=Path(name);assert path.stat().st_size==item['bytes']
        with path.open('rb')as f:assert hashlib.file_digest(f,'sha256').hexdigest()==item['sha256']
    rows=[]
    for c in result['cases']:
        a=c['fresh']['result'];e=a['Encoding'];o=e['Output']
        rows.append(dict(label=c['label'],backend=c['backend'],CLI_seconds=c['fresh']['wall_seconds'],encoding_seconds=e['TotalSeconds'],coefficients_seconds=e['CoefficientSeconds'],output_seconds=e['OutputSeconds'],sampled_process_group_RSS_MiB=next(x['peak_RSS_bytes']/2**20 for x in result['commands']if x['label']==c['label']+'-fresh'),observed_work_plus_output_MiB=o['PeakWorkAndOutputBytes']/2**20,planned_encoding_host_MiB=a['Plan']['EncodingHostBytes']/2**20,owned_GPU_MiB=a['BackendOwnedDeviceBytes']/2**20,output_file_calls=o['ReadCalls']+o['WriteCalls'],serialized_read_write_bytes=sum(e[p][k]for p in ('Coefficients','Output')for k in ('ReadBytes','WriteBytes')),output_sha256=a['SHA256']))
    profiles=list(out.glob('*.pprof'));assert len(profiles)>=9 and all(p.stat().st_size>0 for p in profiles)
    return dict(job_id=result['job_id'],revision=result['revision'],status='verified',payload_hashes=len(result['payloads']),controller_seconds=result['elapsed_seconds'],rows=rows,limitations='One profiled warm HPC NFS run per two-knob preset/backend; historical resident-C++ oracle shares arithmetic and was not rerun. No isolated/statistical speedup, physical peak or laptop/SSD/full s16–18 inference.')

if __name__=='__main__':
    result=analyze();(HERE/'runs/disk-01/analysis.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps({k:v for k,v in result.items()if k!='rows'},indent=2))
