#!/usr/bin/env python3
"""CPU/GPU RAM-retention curve with fixed arithmetic,tiles and four workers."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
COMMON=runpy.run_path(str(ROOT/'experiments/streaming-taylor-sources/run.py'))
BASE,CHECK,PROFILE=COMMON['BASE'],COMMON['CHECK'],COMMON['PROFILE']
QUICK='^TestStreaming(Resident(Extent|Failures|FlushError|Admission|PackedRegion)|PublicResident|PublicRecovery|MemoryFixtureDirectory|FieldWordsIO|ByteFieldsView|CallbackProfile)$'
ORDINARY='^TestStreaming(Resident(Extent|Failures|FlushError|Admission|PackedRegion)|PublicResident|PublicRecovery|PublicPlan|VectorReadAhead(Errors|Plan)?)$'
NUMERICAL='TestStreamingResidentProfile'
CAPACITIES=(0,5<<20,10<<20,20<<20)


def verify(rows):
    return verify_curve(rows, s=18, dimension=22)


def verify_curve(rows, *, s, dimension):
    """Use the same numerical/I/O controls for either native field width."""
    extent = (1 << dimension) * ((2*s+7)//8)
    capacities = (0, extent//4, extent//2, extent)
    assert len(rows) == 4
    for row, capacity in zip(rows, capacities):
        PROFILE['verify']([row],expected=((f's{s}-byte',s,5,2*s),),read_mode='coalesced',gpu_blocks=True,dimension=dimension,resident_bytes=capacity)
        assert row['vector_words']==1<<20 and row['in_place']
        for sample in row['samples']:
            resident=sample.get('resident_io')
            if capacity==0:
                assert resident is None
                continue
            assert resident['ResidentBytes']==resident['LoadBytes']==resident['FlushBytes']==capacity
            assert resident['ReadBytes']==sample['read_bytes']-resident['CachedReadBytes']+resident['LoadBytes']
            assert resident['WriteBytes']==sample['write_bytes']-resident['CachedWriteBytes']+resident['FlushBytes']
            assert resident['CachedReadBytes']>0 and resident['CachedWriteBytes']>0
            assert resident['Load']>=0 and resident['Flush']>=0
            if capacity==extent:
                assert resident['ReadBytes']==resident['WriteBytes']==capacity
    for row in rows[1:]:
        for key in ('s','dimension','elements','width','stored_width','field_storage_bits','tile_words','vector_words','fused_levels','transpose_edge','input_sha256','forward_sha256'):
            assert row[key]==rows[0][key],key
        for x,y in zip(rows[0]['samples'],row['samples']):
            for key in ('backend','inverse','output_sha256','read_calls','write_calls','read_bytes','write_bytes','owned_device_bytes','gpu_tile_calls','gpu_H2D_payload_bytes','gpu_D2H_payload_bytes'):
                assert x[key]==y[key],key
            for name in x['callbacks']:
                for key in ('calls','words','target_words'):assert x['callbacks'][name][key]==y['callbacks'][name][key]
    return rows


def race_check(run,source,cache,out,record,env,go,binary):
    # New shared cache state is protected across read-ahead; check its ownership
    # and deferred-flush behavior independently of CUDA/native arithmetic.
    run('resident-race',[go,'test','-race','./encoding/liftrs-shared','-run','^TestStreamingResident(Extent|Failures|FlushError|PackedRegion)$','-count=1','-timeout=60s'],source,240)


COMMON['workload'].__globals__.update(verify=verify,QUICK=QUICK,ORDINARY=ORDINARY,NUMERICAL=NUMERICAL,LABEL='resident-memory',BEFORE_NUMERICAL=race_check)
BASE['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    COMMON['workload'](run,source,cache,out,record,env,go)
    assert len(record['payloads'])==8
    assert sum(p['bytes'] for p in record['payloads'].values())==168<<20
    record['scope']='RAM retention curve:0/5/10/20MiB serialized resident prefix inside the same s18-five-byte dimension22 CPU/GPU transform. Fixed8MiB storage/vector tiles,f5,edge512,4 workers,coalesced/in-place. ExtraRAM avoids backing-file traffic across stages;includes preload/flush,shared final cache,independent oracle/inverse and focused race checks. Not full encoding/global36,hard RSS admission or automatic fastest-policy validation.'


if __name__=='__main__':
    CHECK(QUICK,ORDINARY,NUMERICAL)
    BASE['main'](workload)
