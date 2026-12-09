#!/usr/bin/env python3
"""Verify 94479 and retain matched chunk/runtime/RAM/call measurements."""
import hashlib
import json
from pathlib import Path
import runpy
import statistics

HERE=Path(__file__).resolve().parent

def analyze():
    out=HERE/'runs/chunks-01';result=json.loads((out/'results.json').read_text());receipt=json.loads((HERE/'submission.json').read_text())
    assert result['status']=='passed' and result['job_id']==receipt['job_id']=='94479' and result['revision']==receipt['revision']
    assert all(c['exit_code']==0 and c['guard']is None for c in result['commands'])
    runpy.run_path(str(HERE/'run.py'))['CLI']['verify'](result['fixture'],result['cases'])
    for name,item in result['payloads'].items():
        path=Path(name);assert path.stat().st_size==item['bytes']
        with path.open('rb')as f:assert hashlib.file_digest(f,'sha256').hexdigest()==item['sha256']
    rows=[]
    for backend in ('cpu','cuda'):
        for choice in ('small','large'):
            cases=[c for c in result['cases']if c['backend']==backend and c['label'].startswith(choice)];assert len(cases)==2
            rows.append(dict(backend=backend,queue_choice=choice,samples=2,s=10,mean_encoding_seconds=statistics.mean(c['fresh']['result']['Encoding']['TotalSeconds']for c in cases),mean_output_seconds=statistics.mean(c['fresh']['result']['Encoding']['OutputSeconds']for c in cases),mean_CLI_seconds=statistics.mean(c['fresh']['wall_seconds']for c in cases),sampled_process_group_RSS_MiB=[next(x['peak_RSS_bytes']/2**20 for x in result['commands']if x['label']==c['label']+'-fresh')for c in cases],observed_work_plus_output_MiB=cases[0]['fresh']['result']['Encoding']['Output']['PeakWorkAndOutputBytes']/2**20,planned_encoding_host_MiB=cases[0]['fresh']['result']['Plan']['EncodingHostBytes']/2**20,owned_GPU_MiB=cases[0]['fresh']['result']['BackendOwnedDeviceBytes']/2**20,output_file_calls=[sum(c['fresh']['result']['Encoding']['Output'][k]for k in ('ReadCalls','WriteCalls'))for c in cases],logical_read_write_bytes=[sum(c['fresh']['result']['Encoding'][p][k]for p in ('Coefficients','Output')for k in ('ReadBytes','WriteBytes'))for c in cases]))
    profiles=list(out.glob('*.pprof'));assert len(profiles)>=17 and all(p.stat().st_size>0 for p in profiles)
    return dict(job_id=result['job_id'],revision=result['revision'],status='verified',payload_hashes=len(result['payloads']),controller_seconds=result['elapsed_seconds'],rows=rows,limitations='Two profiled warm HPC NFS trials per setting/backend. Queues grow 1→8 MiB but FFT dominates planned peak; sampling is not an exact RSS peak. Successful serialized bytes/calls omit filesystem metadata, snapshots and physical peak. No full-size/laptop/SSD extrapolation.')

if __name__=='__main__':
    result=analyze();(HERE/'runs/chunks-01/analysis.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps({k:v for k,v in result.items()if k!='rows'},indent=2))
