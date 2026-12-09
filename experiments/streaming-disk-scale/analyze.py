#!/usr/bin/env python3
"""Verify 94476 and summarize explicit units/boundaries without scheduler access."""
import hashlib
import json
from pathlib import Path
import runpy
import statistics

HERE=Path(__file__).resolve().parent

def analyze():
    out=HERE/'runs/scale-01';result=json.loads((out/'results.json').read_text());receipt=json.loads((HERE/'submission.json').read_text())
    assert result['status']=='passed' and result['job_id']==receipt['job_id']=='94476' and result['revision']==receipt['revision']
    assert all(c['exit_code']==0 and c['guard']is None for c in result['commands'])
    runner=runpy.run_path(str(HERE/'run.py'));runner['CLI']['verify'](result['fixture'],result['cases']);runner['verify_transforms'](result['transforms'])
    for group in ('payloads','transform_payloads'):
        for name,item in result[group].items():
            path=Path(name);assert path.stat().st_size==item['bytes']
            with path.open('rb')as f:assert hashlib.file_digest(f,'sha256').hexdigest()==item['sha256']
    rows=[]
    for backend in ('cpu','cuda'):
        for mode in ('standard','reuse'):
            cases=[c for c in result['cases']if c['backend']==backend and c['label'].startswith(mode)]
            assert len(cases)==2
            rows.append(dict(backend=backend,disk_mode=mode,s=10,samples=2,mean_encoding_seconds=statistics.mean(c['fresh']['result']['Encoding']['TotalSeconds']for c in cases),mean_CLI_seconds=statistics.mean(c['fresh']['wall_seconds']for c in cases),encoding_seconds=[c['fresh']['result']['Encoding']['TotalSeconds']for c in cases],output_seconds=[c['fresh']['result']['Encoding']['OutputSeconds']for c in cases],sampled_process_group_RSS_MiB=[next(x['peak_RSS_bytes']/2**20 for x in result['commands']if x['label']==c['label']+'-fresh')for c in cases],planned_work_MiB=cases[0]['fresh']['result']['Plan']['WorkspaceBytes']/2**20,observed_reuse_work_plus_output_MiB=cases[0]['fresh']['result']['Encoding']['Output'].get('PeakWorkAndOutputBytes',0)/2**20 if mode=='reuse'else None,owned_GPU_MiB=cases[0]['fresh']['result']['BackendOwnedDeviceBytes']/2**20,logical_read_write_bytes=[sum(c['fresh']['result']['Encoding'][p][k]for p in ('Coefficients','Output')for k in ('ReadBytes','WriteBytes'))for c in cases]))
    profiles=list(out.glob('*.pprof'));assert len(profiles)>=17 and all(p.stat().st_size>0 for p in profiles)
    return dict(job_id=result['job_id'],revision=result['revision'],status='verified',payload_hashes=sum(len(result[g])for g in ('payloads','transform_payloads')),controller_seconds=result['elapsed_seconds'],complete_encodings=8,transform_samples=32,rows=rows,limitations='Profiled warm HPC NFS, two complete samples per setting; shared resident transform oracle supplemented by small scalar CPU checks, historical independent Go complete oracle not rerun. Work peaks are logical payload extents; no measured full-size or physical peak, no SSD/laptop baseline.')

if __name__=='__main__':
    result=analyze();(HERE/'runs/scale-01/analysis.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps({k:v for k,v in result.items()if k!='rows'},indent=2))
