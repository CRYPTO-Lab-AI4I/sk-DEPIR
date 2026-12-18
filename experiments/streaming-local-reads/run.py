#!/usr/bin/env python3
"""Compare1/4/16 in-flight row reads at actual s17/s18 compact stride."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
OLD=runpy.run_path(str(ROOT/'experiments/streaming-local-stride/run.py'))
BASE=OLD['BASE']


def verify(rows):
    assert len(rows)==12
    expected=[(s,mode,n)for s in (17,18)for mode in ('warm','advised-eviction')for n in (1,4,16)]
    assert [(r['s'],r['mode'],r['readers'])for r in rows]==expected
    for n in (1,4,16):
        part=[r for r in rows if r['readers']==n]
        OLD['verify'](part)
        assert all(r['read_staging_bytes']==n*2048*5 for r in part)
    return rows


OLD['workload'].__globals__.update(verify=verify,NUMERICAL='TestStreamingStridedReadersProfile',
    CHECKS='^TestStreamingStrided(Local|Readers)CPU$',BINARY='local-reads.test')
BASE['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    OLD['workload'](run,source,cache,out,record,env,go)
    record['scope']=('Twelve actual s17/s18 row-stride warm/advised-eviction tile-pair cases with '
        '1/4/16 in-flight row reads. Same four-core allocation,zero GPUs;I/O concurrency is not CPU '
        'worker count. Disjoint destination rows/per-reader conversion storage,barrier before '
        'transpose/write,joined error paths. One2.5GiB sparse band reused after capture,480MiB '
        'active payloads retained. Pure experimental helper,no production algorithm/default '
        'or GPU backend change;not cold-device/full-matrix/consumer calibration.')


if __name__=='__main__':BASE['main'](workload)
