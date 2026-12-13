#!/usr/bin/env python3
"""Full-clear versus padding-only snapshots in matched CPU/GPU transforms."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
LAYOUT=runpy.run_path(str(ROOT/'experiments/streaming-native-layout/run.py'))
PREVIOUS=LAYOUT['PREVIOUS']
BASE,CHECK=LAYOUT['BASE'],LAYOUT['CHECK']
QUICK='^TestStreaming(SnapshotPadding|CoalescedTaylor|CoalescedAdmission|NativeIO(Errors)?|CallbackProfile)$'
ORDINARY='^TestStreaming(SnapshotPadding|CoalescedTaylor|CoalescedAdmission|NativeIO(Errors)?)$'
NUMERICAL='TestStreamingSnapshotClearProfile'


def verify(rows):
    return LAYOUT['verify'](rows,flag='selective_clear')


PREVIOUS['workload'].__globals__.update(verify=verify,QUICK=QUICK,ORDINARY=ORDINARY,NUMERICAL=NUMERICAL,LABEL='snapshot-padding',BEFORE_NUMERICAL=None)
BASE['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    PREVIOUS['workload'](run,source,cache,out,record,env,go)
    record['scope']='Full-clear versus selective single-client file-snapshot padding initialization inside dimension22 CPU-only/GPU-block hybrid forward/inverse transforms,s16-native/s18-five-byte,coalesced reads. Same scalar vector layout,arithmetic,principal buffers,file/GPU traffic. Poisoned buffer/padding and distributed fallback tests. Fixed-order profiled warm HPC NFS,no full-size/statistical/consumer-hardware claim;production option remains false.'


if __name__=='__main__':
    CHECK(QUICK,ORDINARY,NUMERICAL)
    BASE['main'](workload)
