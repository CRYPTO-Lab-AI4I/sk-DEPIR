#!/usr/bin/env python3
"""Keep64MiB vector batches while growing storage/fusion tiles to128MiB."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-memory-width/run.py'))
COMMON=PREVIOUS['COMMON']
BASE,CHECK,PROFILE=PREVIOUS['BASE'],PREVIOUS['CHECK'],PREVIOUS['PROFILE']
QUICK='^TestStreaming(VectorBatchLimit|VectorReadAhead(Errors|Plan)?|MemoryFixtureDirectory|PublicVectorWords|SpectrumRows.*|CoalescedAdmission|CallbackProfile)$'
ORDINARY='^TestStreaming(VectorBatchLimit|VectorReadAhead(Errors|Plan)?|PublicVectorWords|PublicRecovery|MemoryPlans.*|SpectrumRows.*)$'
NUMERICAL='TestStreamingMemoryVectorProfile'


def verify(rows):
    assert len(rows)==3
    for row,(label,tile,fused,limit) in zip(rows,[('baseline',64<<20,5,0),('large',128<<20,6,0),('limited',128<<20,6,8<<20)]):
        PROFILE['verify']([row],expected=(('s18-byte',18,fused,36),),tile_words=tile//8,read_mode='coalesced',gpu_blocks=True,dimension=25)
        assert row['memory_schedule']==label and row['vector_words']==limit and row['in_place'] and row['synthetic_cache_reused']
        assert row['transpose_edge']==2048
    for row in rows[1:]:
        for k in ('s','dimension','elements','width','stored_width','field_storage_bits','input_sha256','forward_sha256'):
            assert row[k]==rows[0][k],k
        for x,y in zip(rows[0]['samples'],row['samples']):
            for k in ('backend','inverse','output_sha256'):
                assert x[k]==y[k],k
    for x,y,z in zip(rows[0]['samples'],rows[1]['samples'],rows[2]['samples']):
        for k in ('read_calls','write_calls','read_bytes','write_bytes','owned_device_bytes','gpu_H2D_payload_bytes','gpu_D2H_payload_bytes'):
            assert y[k]==z[k],k
        assert z['callbacks']['vectors']['calls']==x['callbacks']['vectors']['calls']==2*y['callbacks']['vectors']['calls']
        for callback in y['callbacks']:
            for k in ('words','target_words'):
                assert y['callbacks'][callback][k]==z['callbacks'][callback][k],(callback,k)
            if callback!='vectors':assert y['callbacks'][callback]['calls']==z['callbacks'][callback]['calls']
    assert rows[1]['storage_host_payload_bytes']==rows[2]['storage_host_payload_bytes']
    return rows


COMMON['workload'].__globals__.update(verify=verify,QUICK=QUICK,ORDINARY=ORDINARY,NUMERICAL=NUMERICAL,LABEL='vector-limit',BEFORE_NUMERICAL=None)
BASE['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    PREVIOUS['workload'](run,source,cache,out,record,env,go)
    record['scope']='s18 five-byte dimension25 complete CPU/GPU transforms:64MiB/f5,128MiB/f6,128MiB/f6 with64MiB vector compute batches. Same storage I/O/fusion and numerical words for final pair;only vector call/packing granularity differs. Four workers,identical synthetic cache,scalar layout/full clear/synchronous I/O. Not full encoding/global36/default promotion.'


if __name__=='__main__':
    CHECK(QUICK,ORDINARY,NUMERICAL)
    BASE['main'](workload)
