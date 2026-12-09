#!/usr/bin/env python3
"""Verify 94478 and summarize optional field packing with explicit boundaries."""
import hashlib
import json
from pathlib import Path
import runpy
import statistics

HERE=Path(__file__).resolve().parent

def analyze():
    out=HERE/'runs/fields-01';result=json.loads((out/'results.json').read_text());receipt=json.loads((HERE/'submission.json').read_text())
    assert result['status']=='passed' and result['job_id']==receipt['job_id']=='94478' and result['revision']==receipt['revision']
    assert all(c['exit_code']==0 and c['guard']is None for c in result['commands'])
    runner=runpy.run_path(str(HERE/'run.py'));runner['CLI']['verify'](result['fixture'],result['cases']);runner['verify_fields'](result['field_cases'])
    for group in ('payloads','field_payloads'):
        for name,item in result[group].items():
            path=Path(name);assert path.stat().st_size==item['bytes']
            with path.open('rb')as f:assert hashlib.file_digest(f,'sha256').hexdigest()==item['sha256']
    rows=[]
    for backend in ('cpu','cuda'):
        for packing in ('native','byte'):
            cases=[c for c in result['cases']if c['backend']==backend and c['label'].startswith(packing)]
            assert len(cases)==2
            rows.append(dict(backend=backend,field_packing=packing,record_packing='byte',s=10,samples=2,mean_encoding_seconds=statistics.mean(c['fresh']['result']['Encoding']['TotalSeconds']for c in cases),mean_CLI_seconds=statistics.mean(c['fresh']['wall_seconds']for c in cases),sampled_process_group_RSS_MiB=[next(x['peak_RSS_bytes']/2**20 for x in result['commands']if x['label']==c['label']+'-fresh')for c in cases],observed_work_plus_output_MiB=cases[0]['fresh']['result']['Encoding']['Output']['PeakWorkAndOutputBytes']/2**20,planned_encoding_host_MiB=cases[0]['fresh']['result']['Plan']['EncodingHostBytes']/2**20,owned_GPU_MiB=cases[0]['fresh']['result']['BackendOwnedDeviceBytes']/2**20,logical_read_write_bytes=[sum(c['fresh']['result']['Encoding'][p][k]for p in ('Coefficients','Output')for k in ('ReadBytes','WriteBytes'))for c in cases]))
    assert len(result['field_cases']['encodings'])==4 and len(result['field_cases']['transforms'])==4
    profiles=list(out.glob('*.pprof'));assert len(profiles)>=18 and all(p.stat().st_size>0 for p in profiles)
    return dict(job_id=result['job_id'],revision=result['revision'],status='verified',payload_hashes=sum(len(result[g])for g in ('payloads','field_payloads')),controller_seconds=result['elapsed_seconds'],rows=rows,limitations='Two profiled warm HPC NFS trials per mode/backend. Same native arithmetic/queues/tile, byte records throughout. Native-byte views add per-call conversion/allocations. Successful serialized-byte counters do not count filesystem metadata or exact error-path traffic. No full-size/laptop/SSD/physical-peak result.')

if __name__=='__main__':
    result=analyze();(HERE/'runs/fields-01/analysis.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps({k:v for k,v in result.items()if k!='rows'},indent=2))
