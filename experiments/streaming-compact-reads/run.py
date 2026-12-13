#!/usr/bin/env python3
"""Four-way wide-field storage/read comparison using the admitted tile harness."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-taylor-sources/run.py'))
PROFILE=PREVIOUS['PROFILE']
BASE,CHECK=PREVIOUS['BASE'],PREVIOUS['CHECK']
EXPECTED=(('s18-native',18,5,0),('s18-byte',18,5,36))
QUICK=PREVIOUS['QUICK']
ORDINARY=PREVIOUS['ORDINARY']
NUMERICAL='TestStreamingCompactReadProfile'


def verify(rows):
    """Keep exact oracle/buffer checks and compare both independent switches."""
    assert len(rows)==4
    for mode,group in [('packed',rows[:2]),('coalesced',rows[2:])]:
        PROFILE['verify'](group,expected=EXPECTED,read_mode=mode,gpu_blocks=True)
        native,compact=group
        for key in ('input_sha256','forward_sha256','elements','width','tile_words'):
            assert native[key]==compact[key],key
        assert compact['storage_host_payload_bytes']-native['storage_host_payload_bytes']==8<<20
        for x,y in zip(native['samples'],compact['samples']):
            for key in ('backend','inverse','output_sha256','owned_device_bytes','gpu_tile_calls','gpu_H2D_payload_bytes','gpu_D2H_payload_bytes'):
                assert x[key]==y[key],key
            assert y['read_bytes']<x['read_bytes'] and y['write_bytes']<x['write_bytes']
    for a,b in zip(rows[:2],rows[2:]):
        assert b['storage_host_payload_bytes']-a['storage_host_payload_bytes']==8<<20
        for x,y in zip(a['samples'],b['samples']):
            for key in ('backend','inverse','output_sha256','owned_device_bytes','write_calls','write_bytes','gpu_tile_calls','gpu_H2D_payload_bytes','gpu_D2H_payload_bytes','callbacks'):
                if key=='callbacks':
                    for name in x[key]:
                        for field in ('calls','words','target_words'):assert x[key][name][field]==y[key][name][field]
                else:assert x[key]==y[key],key
            assert y['read_calls']<=x['read_calls'] and y['read_bytes']<=x['read_bytes']
    return rows


PREVIOUS['workload'].__globals__.update(verify=verify,NUMERICAL=NUMERICAL,LABEL='compact-reads')
BASE['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    PREVIOUS['workload'](run,source,cache,out,record,env,go)
    record['scope']='Four dimension22 s18-width configurations: native/five-byte temporary fields x packed/coalesced Taylor reads, CPU and explicit GPU-block hybrid, forward/inverse with resident scalar oracle. Fixed-order profiled warm HPC NFS, 1M-word tiles and batches; no full s17/s18 encoding, global36 geometry, laptop/SSD/network ETA or statistical speedup.'


if __name__=='__main__':
    CHECK(QUICK,ORDINARY,NUMERICAL)
    BASE['main'](workload)
