#!/usr/bin/env python3
"""Complete s16 GPU integration with explicit larger Taylor batches."""
from pathlib import Path
import runpy
import shutil

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-s16-gpu/run.py'))
CLI=PREVIOUS['CLI']
CONFIG=dict(PREVIOUS['CONFIG'],oracle_source=None,fixture_checks=None,
    reference_results='streaming-s16-gpu/runs/gpu-01/results.json',
    reference_results_sha256='8ac88cc5a38b1c9234ef1235a4fe8e6dc9edd410b0f45c242116ca5130b05dee',
    reference_job_id='94747',
    reference_profile_sha256='1c929e67358bd18c93820c1369a98eff78ec3e1ae46c4036e457c32f19e70724',
    reference_profile_kind='Historical seed71 input generation and code/oracle checks from94747; no current input/reference generation',
    schedules=[dict(PREVIOUS['CONFIG']['schedules'][0],prefix=label+'-',taylor_words=words)
        for label,words in [('small',1<<20),('large',1<<24)]])
CLI['workload'].__globals__['CONFIG']=CONFIG
CLI['BASE']['main'].__globals__['HERE']=HERE

def workload(run,source,cache,out,record,env,go):
    assert shutil.disk_usage(cache).free>=48<<30,'free cache space below approved cap'
    CLI['workload'](run,source,cache,out,record,env,go)
    record['scope']='Paired complete profiled s16 GPU streaming encodings with explicit TaylorWords=2^20 and2^24, legacy default retained. Sealed independently verified94747 input/oracle/profile reused, original code borrowed, full output and ordinary recovery checked. Same reviewed hardware/host/device/disk/time limits, single warm HPC NFS run versus historical baseline, no isolated/statistical/laptop/SSD/full s17-18 result.'

if __name__=='__main__':CLI['BASE']['main'](workload)
