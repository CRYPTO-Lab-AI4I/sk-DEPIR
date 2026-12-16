#!/usr/bin/env python3
"""Bounded real CPU/GPU execution selected by explicit RAM budgets."""
import hashlib
import json
from pathlib import Path
import runpy
import subprocess

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-range-client/run.py'))
BASE,LOCAL=PREVIOUS['BASE'],PREVIOUS['LOCAL']
ANCHORS=ROOT/'experiments/streaming-http-input/runs/http-01/http-cases.json'
ANCHOR_SHA='0bb745a98bc0d899a97540bd5ef310f9817ca6ea648cf0c71ea94ddaa40de73d'
ANCHOR_REV='8216005524e7ae57bd39880947d490205f621aa1'


def verify_ranges(rows,local):
    assert len(rows)==4
    digest=local[0]['Initial']['SHA256']
    for row,(backend,capacity)in zip(rows,[(b,c)for b in ('cpu','cuda')for c in ('low','high')]):
        assert (row['backend'],row['capacity'])==(backend,capacity)
        selection=row['result'];r=selection['Result'];p=r['Plan'];o=p['Numerical']['Options'];s=selection['Selection'];b=s['Budget']
        assert o['Backend']==backend and o['ResidentFormat']==('serialized'if capacity=='low'else'native')
        assert p['HostBytes']+b['TransportBytes']+b['Memory']['HeadroomBytes']<=b['Memory']['TotalBytes']
        assert p['LocalFileBytes']<=b['LocalFileBytes']
        assert p['CodeChunkBytes']==37 and p['MessageChunkBytes']==17
        assert s['Calibrated']==(1 if capacity=='low'else 2) and s['Estimate']['Seconds']>0
        assert r['Committed'] and r['Commit']['OutputSHA256']==digest
        assert r['BackendOwnedDeviceBytes']<=p['Numerical']['DeviceBytes']<=512<<20
        if backend=='cpu':assert r['BackendOwnedDeviceBytes']==0
        assert 0<r['InputFetchSeconds'] and r['InputFetchSeconds']+r['ProvisionalWriteSeconds']+r['CommitSeconds']<=r['TotalSeconds']
        assert selection['TotalSeconds']>=r['TotalSeconds']
    return rows


# Frozen snapshots contain build inputs, not historical result JSON. Keep this
# allowlist self-contained: repository replay tests run separately with their data.
QUICK='^TestStreaming(Range(Reader|Plan|PrefixAdmission|FieldAndUpload|MemoryRanking|PolicyErrors)|PipelineNativeMemoryExtent|HTTP(Ranges|Failures|DeadlineAndRedirect|BodyDeadline)|Memory(Plans|PlansSaturate|RetentionPlans)|Runtime(ModelComposition|ModelValidation|IndependentPhases|ExactAnchor|Ranking|Admission|ModelErrors)|PublicRecovery)$'
RACE='^TestStreaming(RangeReader|RangeMemoryRanking|RangePolicyErrors|PipelineNativeMemoryExtent|HTTP(Ranges|Failures|DeadlineAndRedirect|BodyDeadline))$'
PREVIOUS['workload'].__globals__.update(QUICK=QUICK,RACE=RACE,RANGE_TEST='TestStreamingRangeBudgetIntegration',RANGE_CASE_FILE='budget-cases.json',RANGE_SECONDS=240,verify_ranges=verify_ranges)
BASE['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    assert hashlib.sha256(ANCHORS.read_bytes()).hexdigest()==ANCHOR_SHA
    # The replay is limited to the same numerical implementation, parameters,
    # four workers and H200 loopback shape. Changed Go admission/counters do not
    # establish new performance; unsupported candidates remain uncalibrated.
    checked=[]
    for parent in ('encoding/liftrs-cpp','encoding/liftrs-cuda'):
        for path in (source/parent).rglob('*'):
            if path.is_file() and path.suffix in ('.cpp','.cc','.h','.hpp','.cu'):
                relative=str(path.relative_to(source))
                old=subprocess.check_output(['git','show',ANCHOR_REV+':'+relative],cwd=ROOT)
                assert hashlib.sha256(old).digest()==hashlib.sha256(path.read_bytes()).digest(),relative
                checked.append(relative)
    record['cost_anchors']=dict(path=str(ANCHORS),sha256=ANCHOR_SHA,revision=ANCHOR_REV,numerical_sources_checked=checked,scope='Profiled single-sample s6 loopback API totals; replay only, not a general model or timing assertion.')
    env['PIR_RANGE_COST_ANCHORS']=str(ANCHORS)
    PREVIOUS['workload'](run,source,cache,out,record,env,go)
    record['scope']='Actual RAM-selected CPU/GPU s6 HTTP-input encoding at low/high budgets,independent output oracle and unchanged local fresh/recovery. Replays two retained cost anchors per backend; unknown schedules rejected. Fetch/write/commit timings recorded. No full-size benchmark,cloud upload protocol,consumer-network ETA or default promotion.'


if __name__=='__main__':BASE['main'](workload)
