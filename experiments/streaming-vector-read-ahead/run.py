#!/usr/bin/env python3
"""Synchronous versus one-batch read-ahead, with an explicit two-tile host ledger."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-taylor-sources/run.py'))
BASE,CHECK,PROFILE=PREVIOUS['BASE'],PREVIOUS['CHECK'],PREVIOUS['PROFILE']
EXPECTED=(('s16-native',16,8,0),('s18-byte',18,5,36))
QUICK='^TestStreaming(VectorReadAhead(Errors|Plan)?|CoalescedTaylor|CoalescedAdmission|NativeIO(Errors)?|CallbackProfile)$'
ORDINARY='^TestStreaming(VectorReadAhead(Errors|Plan)?|CoalescedTaylor|CoalescedAdmission|NativeIO(Errors)?)$'
NUMERICAL='TestStreamingVectorReadAheadProfile'


def verify(rows):
    assert len(rows)==4
    for ahead,group in [(False,rows[:2]),(True,rows[2:])]:
        PROFILE['verify'](group,expected=EXPECTED,read_mode='coalesced',gpu_blocks=True,vector_read_ahead=ahead)
    for a,b in zip(rows[:2],rows[2:]):
        assert b['storage_host_payload_bytes']-a['storage_host_payload_bytes']==2*a['tile_words']*a['width']
        for k in ('label','s','dimension','elements','width','stored_width','field_storage_bits','tile_words','fused_levels','transpose_edge','input_sha256','forward_sha256','taylor_scratch_bytes'):
            assert a[k]==b[k],k
        for x,y in zip(a['samples'],b['samples']):
            for k in ('backend','inverse','output_sha256','owned_device_bytes','read_calls','write_calls','read_bytes','write_bytes','gpu_tile_calls','gpu_H2D_payload_bytes','gpu_D2H_payload_bytes'):
                assert x[k]==y[k],k
            for name in x['callbacks']:
                for k in ('calls','words','target_words'):assert x['callbacks'][name][k]==y['callbacks'][name][k]
    return rows


def before_numerical(run,source,cache,out,record,env,go,binary):
    # Ordinary Go-only race validation; no CUDA build tags or GPU calls.
    run('read-ahead-race',[go,'test','-race','./encoding/liftrs-shared','-run','^TestStreamingVectorReadAhead(Errors|Plan)?$','-count=1','-timeout=60s'],source,240)


PREVIOUS['workload'].__globals__.update(verify=verify,QUICK=QUICK,ORDINARY=ORDINARY,NUMERICAL=NUMERICAL,LABEL='vector-read-ahead',BEFORE_NUMERICAL=before_numerical)
BASE['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    PREVIOUS['workload'](run,source,cache,out,record,env,go)
    record['scope']='Synchronous versus one-future-vector-batch read-ahead inside16 complete dimension22 CPU-only/GPU-block hybrid forward/inverse transforms,s16-native/s18-five-byte,coalesced reads,scalar vector layout/full snapshot clearing. Adds one word tile and independent raw reader tile,8/16 MiB host;no new GPU bytes/file traffic/computation. Focused race,error/join/overlap/plan checks. Fixed-order profiled warm HPC NFS,no full-size/statistical/consumer-hardware speedup;default remains synchronous.'


if __name__=='__main__':
    CHECK(QUICK,ORDINARY,NUMERICAL)
    BASE['main'](workload)
