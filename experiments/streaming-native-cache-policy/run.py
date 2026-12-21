#!/usr/bin/env python3
"""One modern native-versus-serialized RAM choice,using shared guarded machinery."""
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
OLD=runpy.run_path(str(ROOT/'experiments/streaming-coupled-cache/run.py'))
COMMON,BASE=OLD['COMMON'],OLD['BASE']
CHOICES=(('serialized',0),('serialized',16),('native',10),('native',16),('serialized',100),('native',100))
NUMERICAL='TestStreamingNativeCachePolicyProfile'
QUICK=OLD['QUICK'].replace('^TestStreaming(', '^TestStreaming(WorkspaceFlushCodec(CPU|GPUAdapter)?|')


def verify(rows):
    OLD['verify_rows'](rows,fields=(17,18),choices=CHOICES)
    assert all(r['workers']==4 and r['field_codec']=='native' and
               r['cpu_arithmetic']=='clmul' and r['taylor_snapshot']=='union' for r in rows)
    for s in (17,18):
        for backend in ('cpu','cuda'):
            group=[r for r in rows if r['s']==s and r['backend']==backend]
            serial=next(r for r in group if (r['format'],r['coverage_percent'])==('serialized',16))
            native=next(r for r in group if (r['format'],r['coverage_percent'])==('native',10))
            assert serial['cache_bytes']==native['cache_bytes']==3355440
    return rows


def summarize(rows,labels=None):
    verify(rows)
    return OLD['summarize'](rows)


COMMON['workload'].__globals__.update(verify=verify,QUICK=QUICK,
    NUMERICAL=NUMERICAL,NUMERICAL_SECONDS=600,LABEL='native-cache-policy')
BASE['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    env.update(PIR_COUPLED_CPU_ARITHMETIC='clmul',PIR_COUPLED_FIELD_CODEC='native',
               PIR_COUPLED_TAYLOR_SNAPSHOT='union',PIR_COUPLED_WORKERS='4',
               CGO_CXXFLAGS='-O2 -g -DLIFTRS_FIELD_SHORTCUTS=0 -DLIFTRS_PRODUCT_BITS=4 -DLIFTRS_FIELD_CLMUL=0')
    record['CGO_CXXFLAGS']=env['CGO_CXXFLAGS']
    COMMON['workload'](run,source,cache,out,record,env,go)
    record['scope']='Current-codec/native-flush,clmul/union,4 native workers,s17/s18 synthetic five-FFT coefficient domains2^22. CPU/GPU equalRAM3,355,440bytes(serialized16/native10%),equalcoverage16%,fullserialized/native and zero-cache control. Final flush/fsync included;setup/oracle separate. Warm HPC NFS,not full encoding,local cache curve or actual whole-domain vector geometry.'


if __name__=='__main__':
    COMMON['CHECK'](QUICK,OLD['ORDINARY'],NUMERICAL)
    BASE['main'](workload)
