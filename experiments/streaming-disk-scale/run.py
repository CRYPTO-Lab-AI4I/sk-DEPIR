#!/usr/bin/env python3
"""Matched s10 client and larger file transforms under the existing budget."""
import hashlib
import json
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
IO=runpy.run_path(str(ROOT/'experiments/streaming-contiguous-io/run.py'))
CLI=IO['CLI']
CONFIG=dict(IO['CONFIG'],fuse_levels=10,
    reference_results='streaming-taylor-schedules/runs/fusion-01/results.json',
    reference_results_sha256='0ad4f7724d8272ae7329b92f1a6f02a3ce62dc0748d770485f8dc243a3c0788d',
    reference_job_id='94084',reference_profile_sha256='7f34621c74c30ec606c50f46e135e3523c2e3402a6534551e924968bba1a6e00',
    schedules=[dict(prefix=label+'-',disk_mode=mode,fuse_levels=10)for label,mode in
        [('standard-a','standard'),('reuse-a','reuse'),('reuse-b','reuse'),('standard-b','standard')]])
CLI['workload'].__globals__['CONFIG']=CONFIG
CLI['BASE']['main'].__globals__['HERE']=HERE


def verify_transforms(rows):
    assert len(rows)==8
    assert {(r['reuse'],r['s'],r['dimension'])for r in rows}=={(reuse,s,dim)for reuse in (False,True)for s in (16,18)for dim in (20,21)}
    for r in rows:
        assert r['elements']==1<<r['dimension'] and len(r['samples'])==4
        assert {(a['backend'],a['inverse'])for a in r['samples']}=={(b,i)for b in ('cpu','cuda-hybrid')for i in (False,True)}
        for a in r['samples']:
            assert a['oracle_matches'] and 0<=a['owned_device_bytes']<=512<<20
            assert a['output_sha256']==(r['input_sha256']if a['inverse']else r['forward_sha256'])
    return rows


def workload(run,source,cache,out,record,env,go):
    # The complete client harness verifies sources, oracle, profiles and recovery.
    CLI['workload'](run,source,cache,out,record,env,go)
    env['CGO_ENABLED']='1'
    binary=cache/'disk-scale.test'
    run('scale-build',[go,'test','-tags','liftrs_cpp,liftrs_cuda','-c','-o',binary,'./encoding/liftrs-shared'],source,420)
    data=cache/'transforms';data.mkdir()
    env.update(PIR_DISK_SCALE_OUT=str(out),PIR_DISK_SCALE_CACHE=str(data),PIR_GPU_PREPARATION_LIBRARY=str(cache/'libliftrs-cuda.so'),LIFTRS_GPU_TAYLOR_PROGRESS='bounded')
    run('transforms',[binary,'-test.run=^TestStreamingDiskReuse(Scale|Transpose|FFTCPU|PrefixCPU)$','-test.v','-test.timeout=600s','-test.cpuprofile='+str(out/'transforms.pprof')],source,615)
    record['transforms']=verify_transforms(json.loads((out/'fft-cases.json').read_text()))
    record['transform_payloads']={}
    for p in data.rglob('*'):
        if p.is_file():
            with p.open('rb')as f:digest=hashlib.file_digest(f,'sha256').hexdigest()
            info=p.stat();record['transform_payloads'][str(p)]=dict(bytes=info.st_size,sha256=digest,retained_allocated_bytes=info.st_blocks*512)
    assert sum(a['bytes']for a in record['transform_payloads'].values())<768<<20
    run('transform-profile',[go,'tool','pprof','-top','-nodecount=25',binary,out/'transforms.pprof'],source,60)
    record['scope']='Profiled warm HPC NFS; complete s10 paired standard/reuse CPU/CUDA with historical independent Go oracle, ordinary recovery, plus dimension20/21 s16/s18 field transforms. No complete large encoding or laptop/SSD baseline; stat blocks are retained endpoint observations, not peak physical use.'


if __name__=='__main__':CLI['BASE']['main'](workload)
