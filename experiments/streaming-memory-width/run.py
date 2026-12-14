#!/usr/bin/env python3
"""Wide s18-field complete CPU/GPU transforms at64/128MiB tiles, four workers."""
import json
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
COMMON=runpy.run_path(str(ROOT/'experiments/streaming-taylor-sources/run.py'))
BASE,CHECK,PROFILE=COMMON['BASE'],COMMON['CHECK'],COMMON['PROFILE']
QUICK='^TestStreaming(MemoryFixtureDirectory|CoalescedTaylor|CoalescedAdmission|NativeIO(Errors)?|CallbackProfile)$'
ORDINARY='^TestStreaming(MemoryPlans.*|PublicPlan|PublicBackendAdmission|CoalescedAdmission)$'
NUMERICAL='TestStreamingMemoryWidthProfile'


def verify(rows):
    assert len(rows)==3
    for row,(label,tile,fused) in zip(rows,[('baseline',64<<20,5),('tile',128<<20,5),('fused',128<<20,6)]):
        PROFILE['verify']([row],expected=(('s18-byte',18,fused,36),),tile_words=tile//8,read_mode='coalesced',gpu_blocks=True,dimension=25)
        assert row['memory_schedule']==label and row['synthetic_cache_reused'] and row['in_place'] and row['transpose_edge']==2048
        assert row['elements']*row['width']>tile  # Neither schedule fits the full domain.
    for row in rows[1:]:
        for k in ('s','dimension','elements','width','stored_width','field_storage_bits','input_sha256','forward_sha256','transpose_edge'):
            assert row[k]==rows[0][k],k
        for x,y in zip(rows[0]['samples'],row['samples']):
            for k in ('backend','inverse','output_sha256'):
                assert x[k]==y[k],k
    return rows


COMMON['workload'].__globals__.update(verify=verify,QUICK=QUICK,ORDINARY=ORDINARY,NUMERICAL=NUMERICAL,LABEL='memory-width',BEFORE_NUMERICAL=None)
BASE['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    COMMON['workload'](run,source,cache,out,record,env,go)
    assert len(record['payloads'])==8
    assert sum(p['bytes'] for p in record['payloads'].values())==1344<<20
    record['scope']='Three complete s18-five-byte dimension25 CPU/GPU-block hybrid forward/inverse cases:64MiB/f5,128MiB/f5,128MiB/f6,four workers,edge2048,coalesced,in-place. Identical synthetic inputs/oracles and final cache reused;all per-case checks saved. Not full encoding/global36 geometry/runtime bounds or default promotion.'


if __name__=='__main__':
    CHECK(QUICK,ORDINARY,NUMERICAL)
    BASE['main'](workload)
