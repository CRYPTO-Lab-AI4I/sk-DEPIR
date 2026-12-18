#!/usr/bin/env python3
"""Explicit serial/4/16 transpose readers in actual CPU/GPU coefficient paths."""
from pathlib import Path
import os
import runpy
import shutil

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
OLD=runpy.run_path(str(ROOT/'experiments/streaming-workspace-filesystem/run.py'))
PAIRED,COMMON,BASE=OLD['PAIRED'],OLD['COMMON'],OLD['BASE']
NUMERICAL='TestStreamingArithmeticProfile'
LABEL='transpose-readers'
MODES=(('baseline',0),('candidate',4),('wide',16))


def verify_one(rows):
    return OLD['verify_one'](rows)


def verify(rows):
    assert len(rows)==24
    for index,(_,n)in enumerate(MODES):
        part=verify_one(rows[index*8:(index+1)*8])
        for a,b in zip(rows[:8],part):
            assert b['transpose_readers']==n
            assert (b['transpose_read_bytes']>0)==(n>1)
            for k in ('s','backend','format','coverage_percent','cache_bytes','coefficient_sha256','owned_device_bytes'):
                assert a[k]==b[k],k
            for k in ('ReadCalls','WriteCalls','ReadBytes','WriteBytes'):assert a['stats'][k]==b['stats'][k],k
    return rows


def summarize(rows,labels=None):
    verify(rows)
    return [dict(s=r['s'],backend=r['backend'],coverage_percent=r['coverage_percent'],readers=r['transpose_readers'],
        seconds=r['seconds'],transpose_seconds=r['stats']['Transpose']/1e9,
        admitted_reader_bytes=r['transpose_read_bytes'],allocation_bytes=r['allocation_bytes'],
        scope='Actual shared CPU/GPU executor on warm local files,bounded coefficient geometry;not full-size/cold I/O benefit.')for r in rows]


def mode_environment(mode):
    local=Path('/tmp')/('sk-depir-stream-batch-'+os.environ['SLURM_JOB_ID'])/('reader-data-'+mode)
    return dict(PIR_VECTOR_CPU_ARITHMETIC='clmul',PIR_COUPLED_CPU_ARITHMETIC='clmul',
        PIR_COUPLED_TAYLOR_SNAPSHOT='union',PIR_COUPLED_FIELD_CODEC='native',PIR_COUPLED_WORKERS='4',
        PIR_COUPLED_TRANSPOSE_READERS=str(dict(MODES)[mode]),PIR_STREAM_PRIVATE_DATA=str(local))


actual=OLD['ORIGINAL_COMMON'].__globals__
quick=actual['QUICK'].replace('^TestStreaming(','^TestStreaming(TransposeReader.*|')
ordinary=actual['ORDINARY'].replace('^TestStreaming(','^TestStreaming(TransposeReader.*|')
actual.update(verify=verify_one,QUICK=quick,ORDINARY=ordinary,LABEL=LABEL)
OLD['storage_workload'].__globals__.update(NUMERICAL=NUMERICAL,LABEL=LABEL)
defines=PAIRED.__globals__['VARIANTS'][0][1]
PAIRED.__globals__.update(verify=verify,MODE_ENV=mode_environment,MODE_PREFLIGHT=None,
    COMMON=dict(COMMON,workload=OLD['storage_workload']),VARIANTS=tuple((name,defines)for name,_ in MODES))
BASE['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    local=OLD['filesystem'](Path(env['TMPDIR']))
    record['filesystem']=local
    run('mounts',['df','-T',cache,env['TMPDIR']],source,15)
    if local in ('nfs','nfs4'):
        record['skipped']='No node-local filesystem';record['cases']=[];return
    assert shutil.disk_usage(env['TMPDIR']).free>2*(1<<30)
    PAIRED(run,source,cache,out,record,env,go)
    # Concurrent storage is new: use a focused race check in the admitted job.
    # It needs no GPU operations and does not repeat numerical benchmarks.
    env.update(CGO_ENABLED='1',GOMAXPROCS='4')
    run('reader-race',[go,'test','-race','./encoding/liftrs-shared','-run',
        '^TestStreamingTranspose(Readers|ReaderErrorJoin)$','-count=1','-timeout=60s'],source,180)

    record['scope']=('Explicit0/4/16 shared production transpose readers with admitted staging/queues/'
        'runtime reserve. Same4 CPU cores/oneH200,local private files in all modes. Fields17/18,'
        'full2^22/prefix2^21 five-FFT coefficient operation,zero/partial serialized cache. '
        'CPU/GPU full oracle/hash/I/O/device/cache proofs,native-cache smoke,profiles/resource/setup/'
        'fsync and durable local payload copy retained. No serial-default promotion or full encoding.')


if __name__=='__main__':
    COMMON['CHECK'](quick,ordinary,NUMERICAL)
    BASE['main'](workload)
