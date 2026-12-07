#!/usr/bin/env python3
"""One-GPU comparison using the shared guarded bounded-batch controller."""
import hashlib
import json
from pathlib import Path
import runpy
import shutil
import sys

ROOT=Path(__file__).resolve().parents[2]
HERE=Path(__file__).resolve().parent
BASE=runpy.run_path(str(ROOT/'experiments/streaming-batch-cpu/run.py'))
# Functions loaded by runpy retain their own module globals.
GLOBALS=BASE['main'].__globals__
GLOBALS['HERE']=HERE
GLOBALS['BUDGET']=dict(BASE['BUDGET'],GPUs=1)


def verify(path):
    rows=[json.loads(line)for line in path.read_text().splitlines()if line.startswith('{')]
    assert rows[-1]==dict(event='passed',cases=14)
    cases=[r for r in rows if r.get('event')=='verified']
    assert len(cases)==14 and {r['s']for r in cases}=={4,16,18}
    actual={(r['s'],r['dimension'],r['columns'])for r in cases}
    expected=[]
    for small in (False,True):
        expected.append({(s,d,columns)for s in (4,16,18)
                         for d in ((4,5,8)if s==4 else ((8,9)if small else (12,2*s)))
                         for columns in (False,True)})
    assert actual in expected
    for r in cases:
        assert r['full_oracle_match'] and r['inverse_matches']
        assert r['word_bytes']==(4 if r['s']<=16 else 8)
        split=r['dimension']//2
        assert r['length']==1<<((r['dimension']-split)if r['columns']else split)
        assert r['vectors']==min(4,(1<<r['dimension'])//r['length'])
        assert r['first']==(1<<r['dimension'])//r['length']-r['vectors']
        expected=r['vectors']*r['length']*r['word_bytes']
        assert r['parallel_owned_bytes']==r['original_owned_bytes']+expected
        assert r['parallel_owned_bytes']<=512<<20
        assert r['roundtrip_bytes']==2*expected
    return cases


def workload(run,source,cache,out,record,env,go):
    for executable in ('nvcc','compute-sanitizer','gprof'):
        assert shutil.which(executable), 'required executable missing:'+executable
    env['LIFTRS_CPU_PROGRESS']='1'
    fields=cache/'fields.bin';fixture=cache/'fields.test'
    run('fixture-build',[go,'test','-c','-o',fixture,'./encoding/liftrs-shared'],source,180)
    env['PIR_STREAM_GPU_FIELDS']=str(fields)
    run('fixtures',[fixture,'-test.run=^TestStreamingGPU(FieldFixtureRoundTrip|VectorFixtures)$','-test.cpuprofile='+str(out/'fixtures.pprof'),'-test.timeout=30s'],source,45)
    env.pop('PIR_STREAM_GPU_FIELDS')
    binary=cache/'gpu-check'
    run('cuda-build',['nvcc','-std=c++17','-O3','-lineinfo','-pg','-arch=sm_90','-Xcompiler=-pthread','experiments/streaming-batch-gpu/check.cu','-o',binary],source,180)
    # Both translation units instantiate the shared kernels; legacy symbols stay.
    legacy=cache/'legacy.o'
    run('legacy-compile',['nvcc','-std=c++17','-O3','-arch=sm_90','-c','encoding/liftrs-cuda/matrix.cu','-o',legacy],source,120)
    env['GMON_OUT_PREFIX']=str(cache/'native-profile')
    run('normal',[binary,fields],cache,480)
    record['normal']=verify(out/'normal.log')
    (out/'normal-results.json').write_text(json.dumps(record['normal'],indent=2)+'\n')
    profiles=list(cache.glob('native-profile.*'));assert len(profiles)==1
    run('native-profile',['gprof','-b',binary,profiles[0]],cache,30)
    # Component small-case run covers shared kernels at both widths and both axes.
    # Large wide vector sanitizer costs were high in earlier work; omit them here.
    run('memcheck',['compute-sanitizer','--tool','memcheck','--error-exitcode','97','--leak-check','full',binary,fields,'small'],cache,300)
    record['sanitized']=verify(out/'memcheck.log')
    text=(out/'memcheck.log').read_text()
    assert text.count('ERROR SUMMARY: 0 errors')==1
    assert text.count('LEAK SUMMARY: 0 bytes leaked in 0 allocations')==1
    record['binary_sha256']=hashlib.sha256(binary.read_bytes()).hexdigest()
    record['device_owned_cap_bytes']=512<<20
    record['scope']='CPU-polynomial oracle, legacy/parallel GPU vectors, exported optional ABI; complete calls include upload/download; no SSD/full encoder or consumer-GPU timing'


if __name__=='__main__':BASE['main'](workload)
