#!/usr/bin/env python3
"""Paired optional portable field shortcuts through the shared coupled executor."""
import hashlib
import json
from pathlib import Path
import runpy
import shutil
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
OLD=runpy.run_path(str(ROOT/'experiments/streaming-coupled-cache/run.py'))
COMMON,BASE=OLD['COMMON'],OLD['BASE']
NUMERICAL='TestStreamingArithmeticProfile'
VARIANTS=(('baseline','-DLIFTRS_FIELD_SHORTCUTS=0'),('candidate','-DLIFTRS_FIELD_SHORTCUTS=1'))
MODE_PREFLIGHT=None
MODE_ENV=None
NATIVE_CHECKS="^(TestBoundedCPUPointwise|TestWidePlan)$"


def verify_one(rows):
    assert len(rows)==8
    for s,part,percent in ((17,rows[:4],30),(18,rows[4:],16)):
        OLD['verify_rows'](part,fields=(s,),choices=(('serialized',0),('serialized',percent)))
    return rows


def verify(rows):
    assert len(rows)==16
    a,b=verify_one(rows[:8]),verify_one(rows[8:])
    for old,new in zip(a,b):
        for key in ('s','backend','format','coverage_percent','cache_bytes','coefficient_sha256','owned_device_bytes'):
            assert old[key]==new[key],key
        for key in ('ReadCalls','WriteCalls','ReadBytes','WriteBytes'):
            assert old['stats'][key]==new['stats'][key],key
    return rows


def summarize(rows,labels=None):
    verify(rows)
    return [dict(s=a['s'],backend=a['backend'],coverage_percent=a['coverage_percent'],baseline_seconds=a['seconds'],candidate_seconds=b['seconds'],change_percent=100*(b['seconds']/a['seconds']-1),baseline_setup_seconds=a['setup_seconds'],candidate_setup_seconds=b['setup_seconds'],extra_cache_bytes=b['cache_bytes']-a['cache_bytes'])for a,b in zip(rows[:8],rows[8:])]


COMMON['workload'].__globals__.update(verify=verify_one,NUMERICAL=NUMERICAL,NUMERICAL_SECONDS=450,LABEL='coupled-arithmetic')
BASE['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    rows=[];payloads={};record['versions']={}
    env['GOMAXPROCS']='4'
    for mode,defines in VARIANTS:
        subcache,subout=cache/mode,out/mode
        subcache.mkdir();subout.mkdir()
        if MODE_ENV is not None:env.update(MODE_ENV(mode))
        env.update(CGO_ENABLED='1',CGO_CXXFLAGS='-O2 -g '+defines)
        subrecord={}
        def prefixed(label,*args):return run(mode+'-'+label,*args)
        oracle=subcache/'arithmetic-check'
        prefixed('oracle-build',['g++','-std=c++17','-O2','-I',str(source),*defines.split(),'experiments/streaming-arithmetic/check.cpp','-o',oracle],source,30)
        prefixed('oracle',[oracle],source,15)
        if MODE_PREFLIGHT is not None:
            MODE_PREFLIGHT(prefixed,source,subcache,subout,subrecord,defines)
        prefixed('arithmetic-checks',[go,'test','-tags','liftrs_cpp','./encoding/liftrs-cpp','-run',NATIVE_CHECKS,'-count=1','-timeout=30s'],source,180)
        COMMON['workload'](prefixed,source,subcache,subout,subrecord,env,go)
        subrecord['CGO_CXXFLAGS']=env['CGO_CXXFLAGS']
        subrecord['runtime_cpu_arithmetic']=env.get('PIR_VECTOR_CPU_ARITHMETIC','')
        subrecord['scope']='Paired mode '+mode+',fixture '+COMMON['workload'].__globals__['NUMERICAL']+';see top-level scope/report for timing boundaries.'
        binary=subcache/(COMMON['workload'].__globals__['LABEL']+'.test')
        subrecord['binary_path']=str(binary)
        subrecord['binary_sha256']=hashlib.sha256(binary.read_bytes()).hexdigest()
        record['versions'][mode]=subrecord
        rows.extend(subrecord['cases']);payloads.update(subrecord['payloads'])
    record.update(cases=verify(rows),payloads=payloads,library=record['versions']['candidate']['library'])
    (out/'cases.json').write_text(json.dumps(rows,indent=2)+'\n')
    # Shared analyzer also checks a top-level profile;both originals are retained.
    shutil.copyfile(out/'candidate/cpu.pprof',out/'cpu.pprof')
    record['scope']='Paired baseline/candidate build option for algebraic zero/one base-field shortcuts and commutative fixed delta operand order;no new buffers/tables or ABI/layout/default change. Same real fields17/18,synthetic dense P/message/sparse G,five FFTs,zero and30%/16% serialized cache,CPU/GPU oracles/profiles/setup/I/O/device comparisons. Fixed build order,profiled warm HPC NFS,small geometry;not full encoding or consumer runtime.'


if __name__=='__main__':
    COMMON['CHECK'](OLD['QUICK'],OLD['ORDINARY'],NUMERICAL)
    BASE['main'](workload)
