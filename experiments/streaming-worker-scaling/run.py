#!/usr/bin/env python3
"""One4/8/16-worker decision using bounded coefficient and true-width callbacks."""
import json
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
OLD=runpy.run_path(str(ROOT/'experiments/streaming-native-cache-policy/run.py'))
COEFFICIENT=runpy.run_path(str(ROOT/'experiments/streaming-union-codec/run.py'))
GEOMETRY=runpy.run_path(str(ROOT/'experiments/streaming-vector-geometry/run.py'))
COMMON,BASE=OLD['COMMON'],OLD['BASE']
ORDINARY=COMMON['workload'].__globals__['ORDINARY']
WORKERS=(4,8,16)
NUMERICAL='TestStreamingWorkerScalingProfile'
QUICK=OLD['QUICK'].replace('^TestStreaming(', '^TestStreaming(LargerWorkerAdmission|CoupledWorkersPolicy|')


def verify(rows):
    assert len(rows)==24
    for i,workers in enumerate(WORKERS):
        group=COEFFICIENT['verify_one'](rows[8*i:8*(i+1)])
        for baseline,row in zip(rows[:8],group):
            assert row['workers']==workers and row['cpu_arithmetic']=='clmul'
            assert row['field_codec']=='native' and row['taylor_snapshot']=='union'
            for k in ('s','backend','format','coverage_percent','cache_bytes','coefficient_sha256','owned_device_bytes'):
                assert row[k]==baseline[k],k
            for k in ('ReadCalls','WriteCalls','ReadBytes','WriteBytes'):
                assert row['stats'][k]==baseline['stats'][k],k
    return rows


def verify_vectors(rows):
    assert len(rows)==24
    for i,workers in enumerate(WORKERS):
        group=GEOMETRY['verify_one'](rows[8*i:8*(i+1)],word_counts=(1<<23,))
        for baseline,row in zip(rows[:8],group):
            assert row['workers']==workers and row['cpu_arithmetic']=='clmul'
            assert not row.get('file_phase', False)
            for k in ('s','words','columns','first','count','input_sha256'):
                assert row[k]==baseline[k],k
            for a,b in zip(baseline['samples'],row['samples']):
                assert (a['backend'],a['inverse'],a['sha256'],a['owned_device_bytes'])==(b['backend'],b['inverse'],b['sha256'],b['owned_device_bytes'])
    return rows


def summarize(rows,labels=None):
    verify(rows)
    result=[]
    for row in rows:
        result.append(dict(
            s=row['s'], backend=row['backend'], workers=row['workers'],
            coverage_percent=row['coverage_percent'], seconds=row['seconds'],
            setup_seconds=row['setup_seconds'], cache_bytes=row['cache_bytes'],
            phases_seconds={key:row['stats'][key]/1e9 for key in
                            ('Taylor','Rows','Columns','Transpose','Pointwise')}))
    return result


COMMON['workload'].__globals__.update(verify=verify,QUICK=QUICK,
    NUMERICAL=NUMERICAL,NUMERICAL_SECONDS=600,LABEL='worker-scaling')
BASE['main'].__globals__.update(HERE=HERE,
    BUDGET=dict(BASE['main'].__globals__['BUDGET'],cpus=16))


def workload(run,source,cache,out,record,env,go):
    COMMON['CHECK'](QUICK,ORDINARY,NUMERICAL)
    env.update(PIR_COUPLED_CPU_ARITHMETIC='clmul',PIR_VECTOR_CPU_ARITHMETIC='clmul',
               PIR_COUPLED_FIELD_CODEC='native',PIR_COUPLED_TAYLOR_SNAPSHOT='union',
               CGO_CXXFLAGS='-O2 -g -DLIFTRS_FIELD_SHORTCUTS=0 -DLIFTRS_PRODUCT_BITS=4 -DLIFTRS_FIELD_CLMUL=0')
    record['CGO_CXXFLAGS']=env['CGO_CXXFLAGS']
    COMMON['workload'](run,source,cache,out,record,env,go)
    record['vector_cases']=verify_vectors(json.loads((out/'vectors/cases.json').read_text()))
    record['scope']='4/8/16 native workers within fixed16-core allocation/GOMAXPROCS4,CPU/GPU,s17/s18. Complete synthetic2^22 coefficient operators at zero/serialized30% or16% cache,plus actual-domain row/column vector callbacks,64MiB batches,both affine origins,directions and independent Go Horner/full hashes. One build;no full database,local storage curve or automatic worker prices.'


if __name__=='__main__':
    COMMON['CHECK'](QUICK,ORDINARY,NUMERICAL)
    BASE['main'](workload)
