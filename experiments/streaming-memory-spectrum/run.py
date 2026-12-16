#!/usr/bin/env python3
"""CPU/GPU wide-field cache curve on a larger odd transform geometry."""
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
RESIDENT=runpy.run_path(str(ROOT/'experiments/streaming-resident-memory/run.py'))
COMMON,BASE=RESIDENT['COMMON'],RESIDENT['BASE']
QUICK='^TestStreaming(Range(Configuration|ConfigurationJSON|ModelComposition|ModelUnknown|ModelValidation|Traffic|TrafficLarge)|Resident(Extent|Failures|FlushError|Admission|PackedRegion)|PublicRecovery|CallbackProfile|MemorySpectrumAdmission)$'
ORDINARY=QUICK
NUMERICAL='TestStreamingMemorySpectrumProfile'


def verify(rows):
    return RESIDENT['verify_curve'](rows,s=18,dimension=25)


COMMON['workload'].__globals__.update(verify=verify,QUICK=QUICK,ORDINARY=ORDINARY,NUMERICAL=NUMERICAL,NUMERICAL_SECONDS=900,LABEL='memory-spectrum',BEFORE_NUMERICAL=None)
BASE['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    COMMON['workload'](run,source,cache,out,record,env,go)
    assert len(record['payloads'])==8
    assert sum(p['bytes']for p in record['payloads'].values())==1344<<20
    record['scope']='s18-field 2^25-point odd-domain CPU/GPU transform curve at0/40/80/160MiB serialized cache,4workers,1M-value tiles/vectors,f5,coalesced,byte fields,in-place. Includes preload/final flush/fsync;independent native oracle,inverse and identical logical I/O/device controls. No full encoding,global36,consumer GPU/SSD or complete-client latency claim. Configuration/model math checked on both backend plans;underlying numerical implementation unchanged.'


if __name__=='__main__':
    RESIDENT['CHECK'](QUICK,ORDINARY,NUMERICAL)
    BASE['main'](workload)
