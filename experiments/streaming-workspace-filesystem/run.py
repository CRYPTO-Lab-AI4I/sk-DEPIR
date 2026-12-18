#!/usr/bin/env python3
"""Same CPU/GPU coefficients on shared and node-local private workspace files."""
import hashlib
import json
import os
from pathlib import Path
import runpy
import shutil
import subprocess
import time

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
OLD=runpy.run_path(str(ROOT/'experiments/streaming-transpose-buffer/run.py'))
PAIRED,COMMON,BASE=OLD['PAIRED'],OLD['COMMON'],OLD['BASE']
ORIGINAL_COMMON=COMMON['workload']
NUMERICAL='TestStreamingArithmeticProfile'
LABEL='workspace-filesystem'


def verify_one(rows):
    return OLD['verify_one'](rows)


def verify(rows):
    return OLD['verify'](rows)


def summarize(rows,labels=None):
    verify(rows)
    return [dict(s=a['s'],backend=a['backend'],coverage_percent=a['coverage_percent'],
        shared_seconds=a['seconds'],local_seconds=b['seconds'],change_percent=100*(b['seconds']/a['seconds']-1),
        shared_allocation_bytes=a['allocation_bytes'],local_allocation_bytes=b['allocation_bytes'],
        phases_seconds={k:dict(shared=a['stats'][k]/1e9,local=b['stats'][k]/1e9)
                        for k in ('Taylor','Rows','Columns','Transpose','Pointwise')},
        scope='Same implementation,CPU/GPU,profiled warm shared/local storage. Not consumer/cold-I/O or full encoding calibration.')
        for a,b in zip(rows[:8],rows[8:])]


def mode_environment(mode):
    local=Path('/tmp')/('sk-depir-stream-batch-'+os.environ['SLURM_JOB_ID'])/'private-local'
    return dict(PIR_VECTOR_CPU_ARITHMETIC='clmul',PIR_COUPLED_CPU_ARITHMETIC='clmul',
        PIR_COUPLED_TAYLOR_SNAPSHOT='union',PIR_COUPLED_FIELD_CODEC='native',PIR_COUPLED_WORKERS='4',
        PIR_STREAM_PRIVATE_DATA=str(local)if mode=='candidate'else'')


def durable_payloads(payloads,measured,destination):
    """Copy node-local data after timing; verify before replacing durable seals.

    This is persistence overhead, not part of the measured coefficient operation.
    Retain the original path as provenance but never require it after allocation.
    """
    destination.mkdir()
    result={}
    for name,item in payloads.items():
        source=Path(name)
        target=destination/source.relative_to(measured)
        target.parent.mkdir(parents=True,exist_ok=True)
        shutil.copy2(source,target)
        with target.open('rb') as f:digest=hashlib.file_digest(f,'sha256').hexdigest()
        assert target.stat().st_size==item['bytes'] and digest==item['sha256']
        result[str(target)]=dict(item)
    return result


def storage_workload(run,source,cache,out,record,env,go):
    ORIGINAL_COMMON(run,source,cache,out,record,env,go)
    measured=COMMON['private_data_directory'](cache,env)
    record['measured_private_data']=str(measured)
    if env.get('PIR_STREAM_PRIVATE_DATA'):
        record['measured_payloads']=record['payloads']
        began=time.monotonic()
        record['payloads']=durable_payloads(record['payloads'],measured,cache/'retained-data')
        record['persistence_seconds']=time.monotonic()-began
        (out/'persistence.json').write_text(json.dumps(dict(measured_path=str(measured),
            durable_payloads=record['payloads'],seconds=record['persistence_seconds'],scope='Post-measurement copy/hash;not coefficient latency.'),indent=2)+'\n')


def filesystem(path):
    return subprocess.check_output(['stat','-f','-c','%T',str(path)],text=True,timeout=10).strip()


# Same build/options and current buffer reuse in both modes. Only private data
# placement changes; source/plugin/profile/output verification stays shared.
actual=ORIGINAL_COMMON.__globals__
actual.update(verify=verify_one,LABEL='workspace-filesystem',NUMERICAL_SECONDS=450)
defines=PAIRED.__globals__['VARIANTS'][0][1]
PAIRED.__globals__.update(verify=verify,MODE_ENV=mode_environment,MODE_PREFLIGHT=None,
    COMMON=dict(COMMON,workload=storage_workload),VARIANTS=(('baseline',defines),('candidate',defines)))
BASE['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    shared,local=filesystem(cache),filesystem(Path(env['TMPDIR']))
    record['node']=os.environ.get('SLURMD_NODENAME','unknown')
    record['filesystems']=dict(shared=shared,local=local,
        scope='Actual allocated-node filesystem types;XFS/ext4 does not prove SSD model/cold throughput.')
    run('mounts',['df','-T',cache,env['TMPDIR']],source,15)
    if shared==local or local in ('nfs','nfs4'):
        record['skipped']='No distinct node-local filesystem;do not spend numerical budget on same-location comparison.'
        record['cases']=[]
        return
    assert shutil.disk_usage(env['TMPDIR']).free>2*(1<<30)
    PAIRED(run,source,cache,out,record,env,go)
    record['scope']=('Identical current clmul/union/native-codec/shared buffer reuse CPU/GPU '
        'coefficient operation on shared and node-local files. No source-policy substitution. '
        'Real fields17/18,bounded full2^22/prefix2^21,zero/partial serialized cache. '
        'Independent oracle/hash/logical-I/O/device/cache proofs,profiles/setup/fsync retained. '
        'Node-local payloads copied and rehashed to shared retained storage after measurement. '
        'Warm local filesystem result,not consumer SSD/cold-I/O/full encoding or tight physical RAM proof.')


if __name__=='__main__':
    COMMON['CHECK'](actual['QUICK'],actual['ORDINARY'],actual['NUMERICAL'])
    BASE['main'](workload)
