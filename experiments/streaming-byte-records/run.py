#!/usr/bin/env python3
"""Isolate byte suffix records at unchanged chunk counts, tiles and arithmetic."""
import json
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-disk-scale/run.py'))
CLI=PREVIOUS['CLI']
CONFIG=dict(PREVIOUS['CONFIG'],schedules=[dict(prefix=label+'-',disk_mode='reuse',record_packing=packing,fuse_levels=10)for label,packing in [('native-a','native'),('byte-a','byte'),('byte-b','byte'),('native-b','native')]])
CLI['workload'].__globals__['CONFIG']=CONFIG
CLI['BASE']['main'].__globals__['HERE']=HERE


def verify_records(rows):
    assert len(rows)==4 and {(r['record_packing'],r['s'])for r in rows}=={(p,s)for p in ('native','byte')for s in (4,6)}
    for s in (4,6):
        hashes=set()
        for r in rows:
            if r['s']!=s:continue
            assert len(r['samples'])==2
            assert {a['backend']for a in r['samples']}=={'cpu','cuda-hybrid'}
            for a in r['samples']:
                assert a['oracle_matches'] and 0<=a['owned_device_bytes']<=512<<20
                plan=a['plan'];stats=a['stats'];output=stats['Output']
                assert output['SHA256']==stats['SHA256']==a['output_sha256']
                assert output['PeakWorkAndOutputBytes']<=plan['WorkspaceBytes']
                assert plan['Options']['Output']['RecordPacking']==r['record_packing']
                hashes.add(a['output_sha256'])
        assert len(hashes)==1
    return rows


def workload(run,source,cache,out,record,env,go):
    CLI['workload'](run,source,cache,out,record,env,go)
    env['CGO_ENABLED']='1';binary=cache/'byte-records.test'
    run('validation-build',[go,'test','-tags','liftrs_cpp,liftrs_cuda','-c','-o',binary,'./encoding/liftrs-shared'],source,420)
    data=cache/'genuine-small';data.mkdir()
    env.update(PIR_RECORDS_OUT=str(out),PIR_RECORDS_CACHE=str(data),PIR_GPU_PREPARATION_LIBRARY=str(cache/'libliftrs-cuda.so'))
    run('validation',[binary,'-test.run=^TestStreaming(ByteRecords.*|DiskReuse(Output|LegacyJSON|Capacity)|ClientCPU|PublicCPU|CanonicalFailures)$','-test.v','-test.timeout=600s','-test.cpuprofile='+str(out/'records.pprof')],source,615)
    record['record_cases']=verify_records(json.loads((out/'record-cases.json').read_text()))
    record['small_payloads']={}
    import hashlib
    for p in data.rglob('*'):
        if p.is_file():
            with p.open('rb')as f:digest=hashlib.file_digest(f,'sha256').hexdigest()
            record['small_payloads'][str(p)]=dict(bytes=p.stat().st_size,sha256=digest)
    env['CGO_ENABLED']='0'
    run('ordinary',[go,'test','./encoding/liftrs-shared','./cmd/pir-encode','-run','^Test(Streaming(ByteRecords.*|DiskReuseLegacyJSON)|ByteRecordsDryRun)$','-count=1','-timeout=90s'],source,180)
    run('records-profile',[go,'tool','pprof','-top','-nodecount=25',binary,out/'records.pprof'],source,60)
    record['scope']='Byte temporary records only, native extension slots unchanged. Complete s10 CPU/CUDA comparison at equal 512 records/chunk plus small genuine oracles, malformed codec/padding/prefix/coverage checks and ordinary recovery. Profiled warm HPC NFS; no full-size field-storage packing or physical peak result.'


if __name__=='__main__':CLI['BASE']['main'](workload)
