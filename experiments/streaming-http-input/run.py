#!/usr/bin/env python3
"""CPU/GPU verified HTTP input plus controlled chunk-size transport measurements."""
import hashlib
import json
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-range-client/run.py'))
BASE=PREVIOUS['BASE']
LOCAL=PREVIOUS['LOCAL']
CHECK_RANGE=PREVIOUS['verify_ranges']


def verify_ranges(rows,local):
    CHECK_RANGE(rows,local)
    assert all(r['http_inputs']for r in rows)
    return rows


def verify_transport(rows):
    assert len(rows)==6
    for r,(chunk,delay)in zip(rows,[(c,d)for c in (64<<10,1<<20,4<<20)for d in (0,1000)]):
        assert (r['chunk_bytes'],r['delay_per_request_microseconds'])==(chunk,delay)
        n=64<<20;assert r['bytes']==n and r['seconds']>0 and r['manifest_generation_seconds']>0
        assert r['HTTP_requests']==r['source']['FetchCalls']==n//chunk
        assert r['source']['FetchedBytes']==n and r['source']['ResidentBytes']==chunk+32*(n//chunk)
        assert 0<r['MiB_per_second'] and abs(r['MiB_per_second']-(n/(1<<20)/r['seconds']))<1e-6
    assert len({r['SHA256']for r in rows})==1
    return rows


PREVIOUS['workload'].__globals__.update(QUICK='^TestStreaming(HTTP(Ranges|Failures|DeadlineAndRedirect|BodyDeadline)|RangeReader|RangePlan|RangePrefixAdmission|RangeFieldAndUpload|PackedMessage(|Mutation)|PublicRecovery)$',RACE='^TestStreaming(HTTP(Ranges|Failures|DeadlineAndRedirect|BodyDeadline)|RangeReader|RangePrefixAdmission|PackedMessage(|Mutation))$',RANGE_TEST='TestStreamingHTTPClientIntegration',RANGE_CASE_FILE='http-cases.json',RANGE_SECONDS=360,verify_ranges=verify_ranges)
BASE['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    PREVIOUS['workload'](run,source,cache,out,record,env,go)
    # Completed local/HTTP outputs are sealed before the independent transport probe.
    record['http_status']='passed'
    (out/'results.json').write_text(json.dumps(record,indent=2)+'\n')
    env['PIR_HTTP_MICRO']='1'
    binary=cache/'range-client.test'
    run('http-transport',[binary,'-test.run=^TestStreamingHTTPTransportProfile$','-test.v','-test.timeout=120s','-test.cpuprofile='+str(out/'transport.pprof')],source,135)
    record['transport_cases']=verify_transport(json.loads((out/'transport-cases.json').read_text()))
    manifests=list(out.glob('manifest-*.json'));assert len(manifests)==3
    record['transport_manifests']={str(p):dict(bytes=p.stat().st_size,sha256=hashlib.sha256(p.read_bytes()).hexdigest())for p in manifests}
    run('transport-profile',[go,'tool','pprof','-top','-nodecount=25',binary,out/'transport.pprof'],source,60)
    record['scope']='Small genuine s6 CPU/GPU encoding through real loopback HTTP verified ranges,local fresh/recovery regression and corruption/write/ambiguous-commit faults;upload interface remains generic. Separate64-MiB synthetic transfer compares64-KiB/1-MiB/4-MiB chunks and0/1-ms server delay,with chunk+whole hashing. No external service/cloud credentials,network bandwidth measurement,full-size ETA or storage-specific upload protocol.'


if __name__=='__main__':BASE['main'](workload)
