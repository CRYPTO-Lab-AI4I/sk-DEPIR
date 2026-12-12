#!/usr/bin/env python3
"""Full s16 streaming: CPU/GPU fused blocks, small default Taylor batches."""
from pathlib import Path
import runpy
import shutil

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-s16-batches/run.py'))
CLI=PREVIOUS['CLI']
CONFIG=dict(PREVIOUS['CONFIG'],schedules=[dict(PREVIOUS['CONFIG']['schedules'][0],
    prefix=label+'-',taylor_words=1<<20,gpu_blocks=enabled)
    for label,enabled in [('cpu-blocks',False),('gpu-blocks',True)]])
CLI['workload'].__globals__['CONFIG']=CONFIG
CLI['BASE']['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    assert shutil.disk_usage(cache).free>=48<<30,'free cache space below approved cap'
    CLI['workload'](run,source,cache,out,record,env,go)
    record['scope']='Paired complete profiled s16 GPU streaming,CPU-fused versus explicitly GPU-fused Taylor blocks,current shared CLI/plugin,small2^20 snapshots/native fields/reuse/byte records. Sealed independently verified94747 input/oracle/profile reused,original public code borrowed;full output/commit/ordinary recovery and admitted memory/I/O/timings checked. Fixed-order warm HPC NFS,not statistical/laptop/SSD/consumer-GPU/full s17-18 result.'

if __name__=='__main__':CLI['BASE']['main'](workload)
